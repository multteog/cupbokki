// Focused workloads for the level 2 layout passes. With one compiler,
// check results against level 1. With two, compare the two level 2 builds.
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {mkdtempSync, readFileSync, rmSync, writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join, resolve} from 'node:path';
import {gzipSync} from 'node:zlib';

const compilers = process.argv.slice(2,4);
assert.ok(compilers.length === 1 || compilers.length === 2);
const check = compilers.length === 1;
const n = check ? 131 : 262144;
const side = check ? 33 : Number(process.argv[4] ?? 2048);
assert.ok(Number.isInteger(side) && side > 0 && side <= 4096);
const base = 65536;
const cases = [
  ['soa', `
    struct Particle { f32 x; f32 y; }
    export void norm(f32* dst, Particle* particles, u32 n) {
      u32 i = 0;
      while (i < n) {
        dst[i] = particles[i].x * particles[i].x + particles[i].y * particles[i].y;
        i += 1;
      }
    }`, e => () => e.norm(base + n*8, base, n)],
  ['distributed', `
    export u32 motion(f32* x, f32* y, f32* vx, f32* vy, u32 i, u32 n, f32 dt) {
      while (i < n) {
        x[i] += vx[i] * dt;
        y[i] += vy[i] * dt;
        i += 1;
      }
      return i;
    }`, e => () => e.motion(base, base+n*4, base+n*8, base+n*12, 0, n, 1/60)],
  ['interchanged', `
    export i32 sum(i32* a, u32 rows, u32 cols) {
      u32 x=0; i32 s=0;
      while (x<cols) {
        u32 y=0;
        while (y<rows) {s+=a[y*cols+x]; y+=1;}
        x+=1;
      }
      return s;
    }`, e => () => e.sum(base, side, side)],
];

const dir = mkdtempSync(join(tmpdir(), 'cupbokki-layout-'));
const input = join(dir, 'kernel.bokki'), output = join(dir, 'kernel.wasm');
function build(key, index, makeRun) {
  const pages = 1 + Math.ceil((key === 'interchanged' ? side*side*4 : n*16)/65536);
  const report = execFileSync(resolve(compilers[index] ?? compilers[0]), [input,
    '--optimize', check && !index ? '1' : '2', '--validate', '--opt-report',
    '--memory-pages', String(pages), '--output', output], {encoding:'utf8'});
  const loops = report.trim().split(/\r?\n/).filter(Boolean).map(line => JSON.parse(line));
  if (index) assert.ok(loops.some(d => d[key]), key + ' was not applied');
  const bytes = readFileSync(output);
  const e = new WebAssembly.Instance(new WebAssembly.Module(bytes)).exports;
  const values = new Float32Array(e.memory.buffer, base);
  for (let i=0; i<values.length; i++) values[i] = ((i*31)%997-498)/97;
  return {run: makeRun(e), memory:Buffer.from(e.memory.buffer), bytes:bytes.length,
    gzip:gzipSync(bytes, {level:9}).length, times:[]};
}

try {
  for (const [key, source, makeRun] of cases) {
    writeFileSync(input, source);
    const arms = [0,1].map(i=>build(key,i,makeRun));
    const batch = key === 'interchanged' ? 1 : 20;
    for (let i=0; i<(check ? 2 : 40); i++) assert.equal(arms[0].run(), arms[1].run());
    assert.ok(arms[0].memory.equals(arms[1].memory), key);
    if (!check) {
      for (let trial=0;trial<16;trial++) {
        const results = [];
        for (const arm of trial%2 ? arms.toReversed() : arms) {
          let result;
          const start = performance.now();
          for (let j=0;j<batch;j++) result = arm.run();
          arm.times.push((performance.now()-start)/batch);
          results.push(result);
        }
        assert.equal(results[0],results[1]);
      }
      assert.ok(arms[0].memory.equals(arms[1].memory),key);
    }
    console.log(JSON.stringify({key, elements:key==='interchanged'?side*side:n,
      arms:arms.map(({bytes,gzip,times})=>({bytes,gzip,times}))}));
  }
} finally {
  rmSync(dir,{recursive:true,force:true});
}
