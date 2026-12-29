// Run the generated modules and their JS references in actual browser engines.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readFileSync, mkdtempSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve, sep } from 'node:path';
import { chromium, firefox, webkit } from 'playwright';
import { listBenchmarkNames } from '../../examples/tools/benchmark_runner.js';

const names = listBenchmarkNames();
assert.equal(names.length,25);
const folder = mkdtempSync(join(tmpdir(),'cupbokki-engine-'));
const root = resolve('examples');
const probes = [];
try {
  writeFileSync(join(folder,'probe.bokki'),`export void mix(f32* a,u32 n,f32 x,f32 y){
    u32 i=0;while(i<n){a[i]=a[i]*(x*y);i+=1;}
  }
  export f32 fixed(f32* p){return p[3];}
  export f32 splat(f32* p){f32x4 v=f32x4.load_splat(p+3);return v[0];}
  export void store(f32* p){f32x4.store(p+3,f32x4.splat(6.25));}
  export u32 first(u8[] text,u32 i){return text[i];}`);
  for (const safe of [false,true]) {
    const report = execFileSync(resolve(process.argv[2]),['probe.bokki','--optimize','2','--validate',
      '--opt-report',...(safe?['--safe']:[])],{cwd:folder,encoding:'utf8'});
    assert.equal(JSON.parse(report).vectorized,true);
    probes.push([...readFileSync(join(folder,'probe.wasm'))]);
  }
} finally {
  rmSync(folder,{recursive:true,force:true});
}
const engines = [chromium,firefox,webkit].filter(engine => !process.argv[3] || engine.name() === process.argv[3]);
assert.ok(engines.length);
for (const engine of engines) {
  const browser = await engine.launch({headless:true});
  try {
    const page = await browser.newPage();
    await page.route('**/*', route => {
      const url = new URL(route.request().url());
      if (url.origin !== 'http://localhost') return route.abort();
      if (url.pathname === '/') return route.fulfill({contentType:'text/html',body:'<!doctype html><title>Wasm tests</title>'});
      const path = resolve(root,'.'+url.pathname);
      if (!path.startsWith(root+sep) || !/\.(js|wasm)$/.test(path)) return route.abort();
      return route.fulfill({path,contentType:path.endsWith('.js')?'text/javascript':'application/wasm'});
    });
    await page.goto('http://localhost/');
    await page.evaluate(async probes => {
      for (const [i,bytes] of probes.entries()) {
        const {instance} = await WebAssembly.instantiate(new Uint8Array(bytes));
        const {memory,mix,first,fixed,splat,store} = instance.exports;
        store(-4);
        if (splat(-4)!==6.25 || new Float32Array(memory.buffer)[2]!==6.25 ||
            (!i && fixed(-4)!==6.25)) throw Error('wrapping address');
        const a = new Float32Array(memory.buffer,1024,14);
        a.fill(2);
        mix(1024,13,2,3);
        if (a[13] !== 2 || !a.slice(0,13).every(x => x === 12)) throw Error('tail');
        if (i) {
          const last = memory.buffer.byteLength-12;
          const tail = new Float32Array(memory.buffer,last,3);
          tail.fill(2);
          mix(0,0,1,1);
          for (const fn of [()=>fixed(-4),()=>mix(0,5,1,1),()=>first(1024,1,1),()=>mix(last,8,2,3)]) {
            try { fn(); throw Error('expected trap'); }
            catch (e) { if (!(e instanceof WebAssembly.RuntimeError)) throw e; }
          }
          if (!tail.every(x => x===12)) throw Error('partial write before checked trap');
        }
      }
    },probes);
    let checked = 0;
    for (const name of names) {
      console.log(engine.name(),name);
      checked += await page.evaluate(async name => {
        const {sceneDefinition:scene} = await import('/'+name+'/scene.js');
        const {createSceneBackends,listVariantNames,resolveVariant} = await import('/engine/core/backend.js');
        const {loadWasmModule} = await import('/engine/core/wasm_loader.js');
        const {runBenchmark} = await import('/engine/status/benchmark.js');
        const variants = listVariantNames(scene);
        if (!variants.length) variants.push(undefined);
        for (const variant of variants) {
          const def = resolveVariant(scene,variant);
          const {backends,errors} = await createSceneBackends(scene,()=>loadWasmModule('/'+name+'/scene.wasm'));
          if (!backends.wasm || !backends.js) throw Error(name+' '+JSON.stringify(errors));
          const count = def.agreement.count ?? Math.min(...(def.benchmarkCounts ?? def.counts));
          const result = await runBenchmark(scene,backends,{variant,counts:[count],warmup:0,steps:1});
          if (!result.agreement?.passed) throw Error(name+' '+variant+' '+JSON.stringify(result.agreement));
          for (const backend of Object.values(backends)) backend.dispose?.();
        }
        return variants.length;
      },name);
    }
    assert.equal(checked,43);
    console.log(engine.name(),browser.version(),names.length,'scenes',checked,'agreements, SIMD and safety probes passed');
  } finally {
    await browser.close();
  }
}
