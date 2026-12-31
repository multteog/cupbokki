// Check the executable in isolation and bind the tested bytes to this revision.
import {collectCounters,serializeProfile} from './profile.mjs';
import {pathToFileURL} from 'node:url';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { resolve, join } from 'node:path';

const cli = resolve(process.argv[2]);
const folder = mkdtempSync(join(tmpdir(),'cupbokki-contract-'));
const run = (...args) => execFileSync(cli,args,{cwd:folder,encoding:'utf8'}).trim();
const version = readFileSync('cupbokki.go','utf8').match(/^const version = "([^"]+)"/m)[1];
try {
  assert.equal(run('--version'),'cupbokki '+version);
  // The released executable must be usable without a checkout or a package.
  writeFileSync(join(folder,'bounds.bokki'), [
    'export i32 item(i32 n) {',
    '    i32[3] list;',
    '    list[0]=42;',
    '    return list[n];',
    '}',
  ].join('\n'));
  writeFileSync(join(folder,'play.bokki'),`import bounds "bounds.bokki";
enum State { Idle, Moving = 3, Done }
struct Step { i32 offset; i32 ticks; }
export void move(i32[] x, State state) {
    Step step = {2, 1};
    for (u32 i=0; i<x.length; i+=1) {
        switch (state) {
            case State.Idle: continue;
            case State.Moving: x[i]+=step.offset; break;
            default: x[i]-=step.ticks;
        }
    }
}
export i32 item(i32 n){return bounds.item(n);}`);
  run('play.bokki','--validate','--debug','--typescript','--output','game.wasm');
  const load=ext=>readFileSync(join(folder,'game.'+ext));
  assert.deepEqual(load('d.ts'),load('d.mts'));
  const debug=JSON.parse(load('debug.json'));
  assert.equal(debug.sha256,createHash('sha256').update(load('wasm')).digest('hex'));
  const {createGame}=await import(pathToFileURL(join(folder,'game.mjs')));
  const game=await createGame();
  const x=new Int32Array([2,3,5]);
  for(const state of [0,3,4])game.move(x,state);
  assert.deepEqual([...x],[3,4,6]);
  const sp=game.instance.exports.stack_pointer;
  const first=sp.value;
  for (const [index,reason] of [[-1,'negative-index'],[3,'index-out-of-bounds']]) {
    assert.throws(()=>game.item(index),e=>e instanceof WebAssembly.RuntimeError &&
      e.bokki?.file.endsWith('bounds.bokki') && e.bokki.line===4 && e.bokki.trap===reason);
    assert.equal(sp.value,first);
    assert.equal(game.item(0),42);
  }
  await assert.rejects(createGame({source:new Uint8Array([0])}),/debug map/);
  writeFileSync(join(folder,'probe.bokki'),
    'export void add(i32* a,u32 n){u32 i=0;while(i<n){a[i]=a[i]+1;i+=1;}}');
  for (const flags of [[],['--shrink'],['--optimize','0'],['--optimize','1'],['--optimize','2'],['--safe','--optimize','2']]) {
    const report = JSON.parse(run('probe.bokki','--validate','--opt-report',...flags));
    assert.equal(report.vectorized,flags.includes('2'));
    const bytes = readFileSync(join(folder,'probe.wasm'));
    const {add,memory} = new WebAssembly.Instance(new WebAssembly.Module(bytes)).exports;
    add(1024,13);
    assert.deepEqual([...new Int32Array(memory.buffer,1024,14)],[...Array(13).fill(1),0]);
    if (flags.includes('--safe')) {
      add(0,0);
      assert.throws(()=>add(0,16),WebAssembly.RuntimeError);
      const last = memory.buffer.byteLength-12;
      assert.throws(()=>add(last,16),WebAssembly.RuntimeError);
      assert.deepEqual([...new Int32Array(memory.buffer,last,3)],[1,1,1]);
    }
  }
  // Verify training instrumentation, stable names, hot/cold decisions,
  // removal of counters and rejection of stale source data.
  const source = 'i32 mix(i32 x){return (x*31+1)^(x*17+5);}' +
    'export i32 apply(i32 x){return mix(x)+mix(x+2)+mix(x+3);}' +
    'export i32 other(i32 x){return x+2;}';
  const write = text => writeFileSync(join(folder,'profile.bokki'),text);
  write(source);
  const compile = (...flags) => {
    run('profile.bokki','--validate','--optimize','2',...flags);
    const bytes=readFileSync(join(folder,'profile.wasm'));
    return {bytes, e:new WebAssembly.Instance(new WebAssembly.Module(bytes)).exports};
  };
  const {e}=compile('--profile-generate');
  for(let i=0;i<150;i++)e.apply(i);
  const profile=collectCounters(e);
  assert.equal([...profile].find(([key])=>key.endsWith('.mix'))[1],450n);
  assert.deepEqual([...profile].filter(([k])=>k.includes('#call.')).map(([,v])=>v),[150n,150n,150n]);
  const save=()=>writeFileSync(join(folder,'profile.json'),serializeProfile(profile));
  save();
  const guided=compile('--profile-use','profile.json');
  assert.ok(!Object.keys(guided.e).some(k=>k.startsWith('cupbokki.profile.')));
  assert.equal(guided.e.apply(19),e.apply(19));
  for(const k of profile.keys())profile.set(k,k.endsWith('.other')?1000n:0n);
  save();
  const cold=compile('--profile-use','profile.json');
  assert.ok(!cold.bytes.equals(guided.bytes));
  assert.equal(cold.e.apply(19),guided.e.apply(19));
  write(source+'\n');
  assert.throws(()=>execFileSync(cli,['profile.bokki','--profile-use','profile.json'],
    {cwd:folder,stdio:'pipe'}),err=>err.status===1 && err.stderr.toString().includes('B0505'));

  // A single invocation can cover many iterations. Count the failed
  // final test too, then compare zero trips, wrapping arithmetic and tails.
  write('export u32 sum(u32 n){u32 i=0;u32 x=7;while(i<n){x=x*3+i;i+=1;}return x;}');
  const trained=compile('--profile-generate').e;
  trained.sum(300);
  const loops=collectCounters(trained);
  assert.equal([...loops].find(([k])=>k.includes('#entry:'))[1],1n);
  assert.equal([...loops].find(([k])=>k.includes('#header:'))[1],301n);
  const header=[...loops.keys()].find(k=>k.endsWith('#loops'));
  assert.equal(loops.get(header),301n);
  const build=()=>{
    writeFileSync(join(folder,'profile.json'),serializeProfile(loops));
    return compile('--profile-use','profile.json');
  };
  const taken=[...loops.keys()].find(k=>k.includes('#taken:'));
  assert.equal(loops.get(taken),300n);
  const rejectSites=()=>{
    writeFileSync(join(folder,'profile.json'),serializeProfile(loops));
    assert.throws(()=>execFileSync(cli,['profile.bokki','--profile-use','profile.json'],
      {cwd:folder,stdio:'pipe'}),err=>err.status===1 && err.stderr.toString().includes('B0505'));
  };
  loops.set(taken,302n);
  rejectSites();
  loops.delete(taken);
  rejectSites();
  loops.set(taken,300n);
  const hot=build();
  loops.delete(header);
  const legacy=build();
  assert.ok(!hot.bytes.equals(legacy.bytes));
  assert.ok(hot.bytes.length<=legacy.bytes.length+5);
  for(const n of [0,1,2,4,47,300,1025]){
    assert.equal(hot.e.sum(n),trained.sum(n));
    assert.equal(hot.e.sum(n),legacy.e.sum(n));
  }
  // Train on long matching ranges. A new input may hit
  // any lane, cross a page, have a zero trip count or trap.
  write('export u32 scan(u32* a,u32 n,u32 v){u32 i=0;while(i<n && a[i]==v){i+=1;}return i;}'+
    'export u32 pair(u32* a,u32* b,u32 n){u32 i=0;while(i<n && a[i]==b[i]){i+=1;}return i;}');
  const training=compile('--profile-generate').e;
  for(let k=0;k<100;k++){
    training.scan(1024,128,0);
    training.pair(1024,2048,128);
  }
  loops.clear();
  collectCounters(training,loops);
  const entry=[...loops.keys()].find(k=>k.includes('#entry:'));
  const visits=loops.get(entry);
  loops.set(entry,100000n);
  rejectSites();
  loops.set(entry,visits);
  const fast=build();
  const plain=compile();
  assert.ok(fast.bytes.includes(Buffer.from([0xfd,0x53])), 'expected vector equality scan');
  for(const {e:api} of [plain,fast]){
    const view=new DataView(api.memory.buffer);
    for(const n of [0,1,2,3,4,5,7,8,15,16,31,128]){
      for(let j=0;j<=n;j++){
        view.setUint32(1025+4*j,7,true);
        assert.equal(api.scan(1025,n,0),j);
        assert.equal(api.pair(1025,2048,n),j);
        view.setUint32(1025+4*j,0,true);
      }
    }
    assert.equal(api.scan(0xfffffff8,0,1),0);
    assert.throws(()=>api.scan(0xfffffff8,8,1),WebAssembly.RuntimeError);
    const end=view.byteLength;
    view.setUint32(end-4,1,true);
    assert.equal(api.scan(end-4,16,0),0);
    assert.equal(api.pair(1024,end-4,16),0);
    assert.equal(api.scan(end,0,0),0);
    assert.throws(()=>api.scan(end-4,16,1),WebAssembly.RuntimeError);
    assert.throws(()=>api.pair(end-4,end-4,16),WebAssembly.RuntimeError);
  }
  write('export u32 skip(u32 n){u32 i=0;while(i<n){i+=1;if(i==3){continue;}if(i==7){break;}}return i;}'+
    'export u32 nested(u32 n){u32 i=0;while(i<n){u32 j=0;while(j<i){j+=1;}i+=1;}return i;}');
  const control=compile('--profile-generate').e;
  for(let i=0;i<100;i++) control.skip(32);
  control.nested(200);
  loops.clear();
  collectCounters(control,loops);
  const checked=build();
  assert.equal(checked.e.skip(32),7);
  assert.equal(checked.e.nested(100),100);
  loops.delete([...loops.keys()].find(k=>k.endsWith('#loops')));
  writeFileSync(join(folder,'profile.json'),serializeProfile(loops));
  assert.throws(()=>execFileSync(cli,['profile.bokki','--profile-use','profile.json'],
    {cwd:folder,stdio:'pipe'}),err=>err.status===1 && err.stderr.toString().includes('B0505'));
} finally {
  rmSync(folder,{recursive:true,force:true});
}
const {RUNNER_OS:os,RUNNER_ARCH:arch,TESTED_REVISION:revision} = process.env;
if (process.argv[3]) {
  assert.ok(os && arch && revision);
  writeFileSync(process.argv[3],JSON.stringify({os,arch,version,revision,
    sha256:createHash('sha256').update(readFileSync(cli)).digest('hex')}));
}
