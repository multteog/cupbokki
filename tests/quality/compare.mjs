// Compare against a pinned compiler on the same machine, with identical inputs.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir, cpus } from 'node:os';
import { join, resolve } from 'node:path';

const [reference, current] = process.argv.slice(2);
if (!current) throw Error('Usage: node tests/quality/compare.mjs reference-cli current-cli');
const compilers = [reference, current].map(path => resolve(path));
const folder = mkdtempSync(join(tmpdir(), 'cupbokki-compare-'));
const results = [];
const median = values => [...values].sort((a,b) => a-b)[Math.floor(values.length/2)];

function measure(name, run, limit) {
  const times = [[], []];
  for (let round = -3; round < 11; round++) {
    for (const i of (round % 2 ? [1,0] : [0,1])) {
      const start = performance.now();
      run(i);
      const duration = performance.now() - start;
      if (round >= 0) times[i].push(duration);
    }
  }
  const [before, after] = times.map(median);
  const ratio = after / before;
  const regressed = ratio > limit && times[1].filter((v,i) => v > times[0][i]*limit).length >= 8;
  results.push({name, before, after, ratio, limit, regressed, samplesMs: times});
  if (regressed) process.exitCode = 1;
}

function build(i, file, ...flags) {
  execFileSync(compilers[i], [file, '--validate', '--jobs', '1', ...flags, '--output', i+'.wasm'],
    { cwd: folder, timeout: 30000 });
}

try {
  const lines = code => Array.from({length: 1200}, (_, i) => code(i)).join('\n');
  writeFileSync(join(folder,'batch.wat'), '(module\n'+lines(i =>
    '(func $f'+i+' (param i32) (result i32) local.get 0 i32.const 3 i32.mul)')+'\n)');
  writeFileSync(join(folder,'batch.bokki'), lines(i =>
    'export i32 kernel'+i+'(i32 x){i32 y=0;while(x>0){y+=x;x-=1;}return y;}'));
  measure('assemble-wat', i => build(i,'batch.wat'), 1.30);
  measure('compile-bokki', i => build(i,'batch.bokki'), 1.30);
  measure('compile-loops', i => build(i,'batch.bokki','--optimize','2'), 1.30);
  writeFileSync(join(folder,'mix.bokki'), `export void mix(f32* dst, f32* x, f32* y, u32 n, f32 a, f32 b) {
    u32 i = 0;
    while (i < n) {
        dst[i] = x[i] * (a * b) + y[i];
        i += 1;
    }
}`);
  for (const level of ['1','2']) {
    const n = 65536;
    const engines = compilers.map((_,i) => {
      build(i,'mix.bokki','--optimize',level,'--memory-pages','16');
      const binary = readFileSync(join(folder,i+'.wasm'));
      const {mix,memory} = new WebAssembly.Instance(new WebAssembly.Module(binary)).exports;
      const data = new Float32Array(memory.buffer,0,3*n);
      for (let j=n;j<data.length;j++) data[j] = j % 113;
      return {data, step: () => mix(0,4*n,8*n,n,1.5,2)};
    });
    measure('wasm-mix-'+level, i => {
      for (let j=0;j<1000;j++) engines[i].step();
    }, 1.20);
    assert.deepEqual(engines[0].data,engines[1].data);
    const a = engines[1].data;
    for (let j=0;j<n;j++) assert.equal(a[j],a[n+j]*3+a[2*n+j]);
  }
  console.log(JSON.stringify({node:process.version, cpu:cpus()[0].model.trim(),
    platform:process.platform, revision:process.env.GITHUB_SHA, baseline:process.env.BASELINE, results},null,2));
} finally {
  rmSync(folder,{recursive:true,force:true});
}
