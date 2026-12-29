// Check the executable in isolation and bind the tested bytes to this revision.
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
} finally {
  rmSync(folder,{recursive:true,force:true});
}
const {RUNNER_OS:os,RUNNER_ARCH:arch,TESTED_REVISION:revision} = process.env;
if (process.argv[3]) {
  assert.ok(os && arch && revision);
  writeFileSync(process.argv[3],JSON.stringify({os,arch,version,revision,
    sha256:createHash('sha256').update(readFileSync(cli)).digest('hex')}));
}
