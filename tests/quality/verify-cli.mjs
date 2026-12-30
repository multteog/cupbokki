// Check the executable in isolation and bind the tested bytes to this revision.
import {collectCounters,serializeProfile} from './profile.mjs';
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
} finally {
  rmSync(folder,{recursive:true,force:true});
}
const {RUNNER_OS:os,RUNNER_ARCH:arch,TESTED_REVISION:revision} = process.env;
if (process.argv[3]) {
  assert.ok(os && arch && revision);
  writeFileSync(process.argv[3],JSON.stringify({os,arch,version,revision,
    sha256:createHash('sha256').update(readFileSync(cli)).digest('hex')}));
}
