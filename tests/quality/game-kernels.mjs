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
// A non-power-of-two width and complete four-lane batches.
const width = check ? 17 : 257, height = check ? 8 : 256;
const cells = width*height;
// Both layouts update the same two position components. The header
// lives below the arrays and is part of the full-memory comparison.
function particleBatch(e, columns) {
  const header = 1024;
  const words = new Uint32Array(e.memory.buffer, header, 5);
  words.set(columns ? [base,base+4*n,base+8*n,base+12*n,n] : [base,n]);
  const data = new Float32Array(e.memory.buffer, base, 4*n);
  for (let i=0; i<n; i++) for (let j=0; j<4; j++)
    data[columns ? j*n+i : 4*i+j] = ((i*31+j)%997-498)/97;
  return () => e.move(header, 1/60);
}

const cases = [
  ['records', `
    struct Particle { f32 x; f32 y; f32 vx; f32 vy; }
    struct Batch { Particle* items; u32 count; }
    export void move(Batch* b, f32 dt) {
      for (u32 i=0; i<b.count; i+=1) {
        Particle* p = b.items+i;
        p.x += p.vx*dt;
        p.y += p.vy*dt;
      }
    }`, e => particleBatch(e, false)],
  ['columns', `
    struct Batch { f32* x; f32* y; f32* vx; f32* vy; u32 count; }
    export void move(Batch* b, f32 dt) {
      for (u32 i=0; i<b.count; i+=1) {
        b.x[i] += b.vx[i]*dt;
        b.y[i] += b.vy[i]*dt;
      }
    }`, e => particleBatch(e, true)],
  ['energy', `
    export f32 energy(f32* a,f32* b,u32 n,f32 sum){
      u32 i=0;
      while(i<n){
        sum+=f32.sqrt(a[i]*a[i]+b[i]*b[i]);
        i+=1;
      }
      return sum;
    }`, e => () => e.energy(base,base+n*4,n,0)],
  ['interpolate', `
    export void blend(f32* dst,f32* a,f32* b,f32* c,f32* d,f32 x,f32 y,u32 n){
      u32 i=0;
      while(i<n){
        f32 lo=a[i]*(1.0-x)+b[i]*x;
        f32 hi=c[i]*(1.0-x)+d[i]*x;
        dst[i]=lo*(1.0-y)+hi*y;
        i+=1;
      }
    }`, e => () => e.blend(base+16*n,base,base+4*n,base+8*n,base+12*n,0.25,0.75,n)],
  ['streams', `
    export void integrate(f32* a,f32* b,f32* u,f32* v,u32 n){
      u32 i=0;
      while(i<n){
        f32 x=u[i]*2.0+v[i];
        f32 y=v[i]*3.0-u[i];
        a[i]=x+y;
        b[i]=x-y;
        i+=1;
      }
    }`, e => () => e.integrate(base,base+4*n,base+8*n,base+12*n,n)],
  ['rows', `
    export void tint(f32* dst, f32* src, u32 width, u32 height) {
      u32 y = 0;
      while (y < height) {
        u32 x = 0;
        while (x < width) {
          u32 k = y*width+x;
          dst[k] = src[k]*3.0+1.0;
          x += 1;
        }
        y += 1;
      }
    }`, e => () => e.tint(base+cells*4, base, width, height)],
  ['conditional', `
    export void threshold(f32* dst, f32* src, u32 n) {
      u32 i = 0;
      while (i < n) {
        if (src[i] > 0.0) { dst[i] = src[i]*2.0; }
        else { dst[i] = 1.0; }
        i += 1;
      }
    }`, e => () => e.threshold(base+n*4, base, n)],
  ['indexed', `
    export void shade(i32* dst, i32* table, u32* indices, u32 n) {
      u32 i = 0;
      while (i < n) {
        dst[i] = table[indices[i]&255]*3+2;
        i += 1;
      }
    }`, e => () => e.shade(base+n*4, base+n*8, base, n)],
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
  ['paired', `
    export void integrate(f32* v, f32* x, f32* a, u32 n, f32 dt) {
      u32 i=0;
      while (i<n) {
        v[i]+=a[i]*dt;
        x[i]+=v[i]*dt;
        i+=1;
      }
    }`, e => () => e.integrate(base, base+n*4, base+n*8, n, 1/60)],
  ['texture', `
    u32[${cells}] color;
    u32[${cells}] light;
    export void blend(u32 k) {
      u32 x=0;
      while (x<${width}) {
        u32 y=0;
        while (y<${height}) {
          color[y*${width}+x]+=light[y*${width}+x]*k;
          y+=1;
        }
        x+=1;
      }
    }`, e => () => e.blend(17)],
  ['weighted', `
    u32[${cells}] pixels;
    u32[${cells}] weights;
    export u32 weighted() {
      u32 x=0; u32 s=0;
      while (x<${width}) {
        u32 y=0;
        while (y<${height}) {
          s+=pixels[y*${width}+x]*weights[x+y*${width}];
          y+=1;
        }
        x+=1;
      }
      return s;
    }`, e => () => e.weighted()],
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
const plane = key => key === 'texture' || key === 'weighted' || key === 'rows';
function build(key, index, makeRun) {
  const pages = 1 + Math.ceil((key === 'interchanged' ? side*side*4 : plane(key) ? cells*8 : key === 'interpolate' ? n*20 : n*16)/65536);
  const report = execFileSync(resolve(compilers[index] ?? compilers[0]), [input,
    '--optimize', check && !index ? '1' : '2', '--validate', '--opt-report',
    '--memory-pages', String(pages), '--output', output], {encoding:'utf8'});
  const loops = report.trim().split(/\r?\n/).filter(Boolean).map(line => JSON.parse(line));
  if (index) assert.ok(loops.some(d => {
    if (key === 'records') return d.soa && d.vectorized;
    if (['columns', 'energy', 'streams', 'interpolate', 'rows', 'conditional', 'indexed'].includes(key)) return d.vectorized;
    if (plane(key)) return d.interchanged && d.vectorized;
    if (key === 'paired') return d.vectorized && !d.distributed;
    return d[key];
  }), key + ' was not applied');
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
    console.log(JSON.stringify({key, elements:key==='interchanged'?side*side:plane(key)?cells:n,
      arms:arms.map(({bytes,gzip,times})=>({bytes,gzip,times}))}));
  }
} finally {
  rmSync(dir,{recursive:true,force:true});
}
