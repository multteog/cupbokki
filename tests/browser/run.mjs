// Run the generated modules and their JS references in actual browser engines.
import { checkGallery } from './gallery.mjs';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readFileSync, mkdtempSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve, sep } from 'node:path';
import { chromium, firefox, webkit } from 'playwright';
import { listBenchmarkNames } from '../../examples/tools/benchmark_runner.js';

const names = listBenchmarkNames();
assert.equal(names.length,24);
const folder = mkdtempSync(join(tmpdir(),'cupbokki-engine-'));
const root = resolve('examples');
const probes = [];
try {
  writeFileSync(join(folder,'probe.bokki'),`export void mix(f32* a,u32 n,f32 x,f32 y){
    u32 i=0;while(i<n){a[i]=a[i]*(x*y);i+=1;}
  }
  export u32 dot(u32* x,u32* y,u32 n) {
    u32 s=17;u32 i=0;while(i<n){s+=x[i]*y[i];i+=1;}return s;
  }
  export void offset(u32* x,u32 base,u32 n){
    u32 i=0;while(i<n){x[base+i]=x[i]+1;i+=1;}
  }
  export void reset(u32* x,u32 n){
    u32 i=0;while(i<n){x[i]=0;i+=1;}
  }
  export void runFill(i32* x, u32 n, i32 v) {
    u32 j=0;while(n>0){x[j]=v;j+=1;n-=1;}
  }
  export void classify(i32* x,u32 n) {
    u32 j=0;while(j<n){x[j]=i32.select(i32.popcnt(x[j]),0,x[j]<0);j+=1;}
  }
  export void rows(i32* a,i32* b,u32 width,u32 height) {
    u32 y=0;while(y<height){
      u32 x=0;while(x<width){
        u32 k=y*width+x;
        if(b[k]>0){a[k]=b[k]*2;}else{a[k]=1;}
        x+=1;
      }
      y+=1;
    }
  }
  export void lookup(i32* a,i32* b,u32* indices,u32 n) {
    u32 i=0;while(i<n){a[i]=b[indices[i]&15]*3+2;i+=1;}
  }
  struct Particle { f32 x; f32 y; f32 vx; f32 vy; }
  struct Batch { Particle* items; u32 count; f32 damping; }
  export void motion(Batch* b,f32 dt){
    for(u32 i=0;i<b.count;i+=1){
      Particle* p=b.items+i;
      p.vx*=b.damping;
      p.vy*=b.damping;
      p.x+=p.vx*dt;
      p.y+=p.vy*dt;
    }
  }
  export void pack(i32* d, u32 j, i32 m) {
    d[j]=d[j]*m+1;
    d[j+1]=d[j+1]*m+1;
    d[j+2]=d[j+2]*m+1;
    d[j+3]=d[j+3]*m+1;
  }
  export f32 fixed(f32* p){return p[3];}
  export void scale(f32[] a,u32 n){u32 i=0;while(i<n){a[i]*=2.0;i+=1;}}
  export f32 splat(f32* p){f32x4 v=f32x4.load_splat(p+3);return v[0];}
  export void store(f32* p){f32x4.store(p+3,f32x4.splat(6.25));}
  export u32 first(u8[] text,u32 i){return text[i];}`);
  for (const safe of [false,true]) {
    const report = execFileSync(resolve(process.argv[2]),['probe.bokki','--optimize','2','--validate',
      '--opt-report',...(safe?['--safe']:[])],{cwd:folder,encoding:'utf8'});
    const decisions = report.trim().split(/\r?\n/).map(line => JSON.parse(line));
    for (const name of ['mix','scale']) {
      assert.equal(decisions.find(x => x.function === name)?.vectorized,true,name);
    }
    if (!safe) {
      for (const name of ['dot','offset','runFill','classify','rows','lookup','motion']) assert.ok(decisions.some(d=>d.function===name && d.vectorized),name);
      assert.ok(decisions.some(d=>d.function==='reset' && d.reason==='memory.fill'));
    }
    probes.push([...readFileSync(join(folder,'probe.wasm'))]);
  }
} finally {
  rmSync(folder,{recursive:true,force:true});
}
const engines = [chromium,firefox,webkit].filter(engine => !process.argv[3] || engine.name() === process.argv[3]);
assert.ok(engines.length);

// Keep the deliberate end-of-memory fault separate from normal scene and
// slice checks. Linux headless Chromium can lose the renderer on this fault.
// Ask V8 to emit explicit bounds checks only for this isolated probe.
async function checkPartialWrite(engine) {
  const explicit = engine === chromium && process.platform === 'linux';
  console.log(engine.name(), 'linear memory boundary', explicit ? 'explicit bounds' : 'default bounds');
  const browser = await engine.launch({
    headless: true, args: explicit ? ['--js-flags=--wasm-enforce-bounds-checks'] : [],
  });
  try {
    const page = await browser.newPage();
    await page.evaluate(async bytes => {
      const {instance} = await WebAssembly.instantiate(new Uint8Array(bytes));
      const {memory, mix} = instance.exports;
      const last = memory.buffer.byteLength - 12;
      const tail = new Float32Array(memory.buffer, last, 3);
      tail.fill(2);
      try { mix(last, 8, 2, 3); throw Error('expected memory trap'); }
      catch (e) { if (!(e instanceof WebAssembly.RuntimeError)) throw e; }
      if (!tail.every(x => x === 12)) throw Error('partial write before checked trap');
    }, probes[1]);
    // Both the vector fallback and checked scalar version must finish
    // the first three writes before the fourth reaches the memory guard.
    for (const bytes of probes) {
      await page.evaluate(async bytes => {
        const {instance} = await WebAssembly.instantiate(new Uint8Array(bytes));
        const {memory, pack} = instance.exports;
        const tail = new Int32Array(memory.buffer, memory.buffer.byteLength - 12, 3);
        tail.fill(8);
        try { pack(tail.byteOffset, 0, 3); throw Error('expected SLP memory trap'); }
        catch (e) { if (!(e instanceof WebAssembly.RuntimeError)) throw e; }
        if (!tail.every(v => v === 25)) throw Error('partial SLP store on trap');
      }, bytes);
    }
  } finally {
    await browser.close();
  }
}

for (const engine of engines) {
  await checkPartialWrite(engine);
  const browser = await engine.launch({headless:true});
  try {
    const page = await browser.newPage();
    await page.route('**/*', route => {
      const url = new URL(route.request().url());
      if (url.origin !== 'http://localhost') return route.abort();
      if (url.pathname === '/') return route.fulfill({contentType:'text/html',body:'<!doctype html><title>Wasm tests</title>'});
      if (/^\/previews\/[a-z0-9-]+\.png$/.test(url.pathname)) {
        return route.fulfill({path:resolve('docs/screenshots',url.pathname.slice(10))});
      }
      const path = resolve(root,'.'+url.pathname);
      if (!path.startsWith(root+sep) || !/\.(m?js|wasm|html|css|json|svg)$/.test(path)) return route.abort();
      if (path.endsWith('.mjs')) return route.fulfill({path,contentType:'text/javascript'});
      return route.fulfill({path});
    });
    await page.goto('http://localhost/');
    console.log(engine.name(), 'wrapping addresses, SIMD tails and checked indices');
    await page.evaluate(async probes => {
      for (const [i,bytes] of probes.entries()) {
        const {instance} = await WebAssembly.instantiate(new Uint8Array(bytes));
        const {memory,mix,first,fixed,splat,store} = instance.exports;
        const x = new Uint32Array(memory.buffer,2048,64);
        x.fill(3);
        const {dot,offset,reset} = instance.exports;
        if (dot(2048,2048,19)!==188) throw Error('integer reduction tail');
        offset(2048,1,19);
        if (x[19]!==22) throw Error('overlap fallback');
        offset(2048,32,19);
        if (x[50]!==22) throw Error('offset store');
        reset(2048,17);
        if (x[17]!==20 || x.slice(0,17).some(v=>v!==0)) throw Error('fill range');
        instance.exports.runFill(2048,19,-2);
        instance.exports.classify(2048,20);
        if (x.slice(0,19).some(v=>v!==31) || x[19]!==0) throw Error('countdown and lane selection');
        const {pack}=instance.exports;
        pack(2048,1,2);
        if (x[0]!==31 || x[5]!==31 || x.slice(1,5).some(v=>v!==63)) throw Error('SLP lanes');
        const table = new Int32Array(memory.buffer,3072,18);
        const indices = new Uint32Array(memory.buffer,4096,18);
        for (let j=0;j<18;j++) { table[j]=j-8; indices[j]=j*7; }
        instance.exports.rows(2048,3072,6,3);
        if (!table.every((v,j)=>x[j]===(v>0?v*2:1))) throw Error('conditional rows');
        instance.exports.lookup(2048,3072,4096,18);
        if (!indices.every((v,j)=>(x[j]|0)===table[v&15]*3+2)) throw Error('index stream');
        const batch = new Uint32Array(memory.buffer,5120,2);
        batch.set([6144,17]);
        new Float32Array(memory.buffer,5128,1)[0] = 0.5;
        const particles = new Float32Array(memory.buffer,6144,18*4);
        for (let j=0;j<18;j++) particles.set([j,-j,8,-4],j*4);
        instance.exports.motion(5120,0.25);
        for (let j=0;j<17;j++) {
          const expected = [j+1,-j-0.5,4,-2];
          if (!expected.every((v,k)=>particles[j*4+k]===v)) throw Error('record update');
        }
        if (particles[68]!==17) throw Error('record tail');
        store(-4);
        if (splat(-4)!==6.25 || new Float32Array(memory.buffer)[2]!==6.25 ||
            (!i && fixed(-4)!==6.25)) throw Error('wrapping address');
        const a = new Float32Array(memory.buffer,1024,14);
        a.fill(2);
        mix(1024,13,2,3);
        if (a[13] !== 2 || !a.slice(0,13).every(x => x === 12)) throw Error('tail');
        if (i) {
          mix(0,0,1,1);
          for (const fn of [()=>fixed(-4),()=>mix(0,5,1,1),()=>first(1024,1,1)]) {
            try { fn(); throw Error('expected trap'); }
            catch (e) { if (!(e instanceof WebAssembly.RuntimeError)) throw e; }
          }
          a.fill(2);
          try { instance.exports.scale(1024, 5, 12); throw Error('expected slice trap'); }
          catch (e) { if (!(e instanceof WebAssembly.RuntimeError)) throw e; }
          if (!a.every((x,j) => x === (j < 5 ? 4 : 2))) throw Error('partial slice write');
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
    assert.equal(checked,40);

    // An immediate switch while paused used to lose the outgoing timing and
    // leave the panel waiting for twenty live steps from each backend.
    await page.goto('http://localhost/example-mesh-voxels/index.html?lang=ko&paused=1');
    await page.waitForFunction(() => window.example !== undefined);
    async function waitForComparison() {
      // A click starts the job synchronously. Distinguish missed input,
      // cancellation and worker failure from a worker that never finishes.
      const started = await page.evaluate(() => window.example.comparison);
      assert.ok(started.pending || started.failed || started.wasm, engine.name() + ': comparison did not start');
      await page.waitForFunction(() => !window.example.comparison.pending, undefined,
        { timeout: 65000, polling: 50 }); // the application's own deadline is 60 s
      const result = await page.evaluate(() => window.example.comparison);
      assert.ok(!result.failed, engine.name() + ': ' + result.failed);
      assert.ok(result.wasm > 0 && result.js > 0, engine.name() + ': comparison cancelled');
      assert.match(await verdict.textContent(), /JS ÷ Wasm .*×/);
    }
    const verdict = page.locator('.status-verdict');
    await page.keyboard.press('b');
    await waitForComparison();
    assert.deepEqual(await page.evaluate(() => [window.example.switcher.activeName, window.example.state.stepIndex]), ['js', 0]);
    await page.evaluate(() => window.example.setVariant('simd'));
    assert.equal(await verdict.textContent(), '비교 (B)');
    await verdict.click();
    await waitForComparison();
    assert.deepEqual(await page.evaluate(() => [window.example.switcher.activeName, window.example.state.stepIndex]), ['js', 0]);
    // Some headless runners have no WebGL2. The CPU comparison above
    // runs on every engine, including those without a drawing context.
    if (await page.evaluate(() => !!document.createElement('canvas').getContext('webgl2'))) {
      await page.goto('http://localhost/example-voxel-ao/index.html?lang=ko&paused=1');
      await page.waitForFunction(() => window.example !== undefined);
      await page.keyboard.press('h');
      const box = await page.locator('canvas.scene').boundingBox();
      const scale = Math.min(box.width / 1.6, box.height);
      const x = box.x + box.width / 2 - 0.286 * scale;
      const y = box.y + box.height / 2 + 0.100 * scale;
      await page.mouse.move(x, y);
      await page.mouse.down();
      await page.mouse.move(x + 0.09 * scale, y);
      await page.mouse.up();
      const position = () => page.evaluate(() => [...window.example.backend.buffers.data.slice(2, 5)]);
      const moved = await position();
      assert.ok(moved[0] > 48 * 16 && moved[2] === 0);
      await page.keyboard.press('h');
      await page.keyboard.press('b');
      await waitForComparison();
      assert.deepEqual(await position(), moved);
    }
    await page.goto('http://localhost/example-rasterizer/index.html?lang=ko&paused=1&count=16384');
    await page.waitForFunction(() => /[0-9] ms · [0-9.]+×/.test(document.body.innerText));
    await page.keyboard.press('h');
    const area = await page.locator('canvas.scene').boundingBox();
    const side = Math.min(area.width, area.height);
    const cx = area.x + area.width/2, cy = area.y + area.height/2;
    const controls = () => page.evaluate(() => [...window.example.backend.buffers.data.slice(0, 25)]);
    const initial = await controls();
    assert.ok(initial[23] > 0 && initial[24] > 0);
    await page.mouse.move(cx - side*0.14, cy - side*0.05);
    await page.mouse.down();
    await page.mouse.move(cx - side*0.24, cy - side*0.05);
    await page.mouse.up();
    const dragged = await controls();
    assert.ok(dragged[21] < initial[21]);
    await page.mouse.move(cx + side*0.4, cy - side*0.4);
    await page.mouse.down();
    await page.mouse.move(cx + side*0.28, cy - side*0.37);
    await page.mouse.up();
    const orbited = await controls();
    assert.notEqual(orbited[1], dragged[1]);
    await page.keyboard.press('h');
    await page.keyboard.press('b');
    await waitForComparison();
    assert.deepEqual((await controls()).slice(17, 23), orbited.slice(17, 23));
    await checkGallery(page);
    console.log(engine.name(),browser.version(),names.length,'scenes',checked,'agreements, SIMD and safety probes passed');
  } finally {
    await browser.close();
  }
}
