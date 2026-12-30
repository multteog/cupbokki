// Only package executables with matching native test evidence.
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const [source, destination, revision, tag] = process.argv.slice(2);
assert.match(revision, /^[0-9a-f]{40}$/);
const version = readFileSync('cupbokki.go','utf8').match(/^const version = "([^"]+)"/m)[1];
assert.match(version, /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-rc\.[1-9]\d*|-dev)?$/);
if (tag) {
  assert.equal(tag, 'v'+version);
  assert.ok(!version.endsWith('-dev'), 'Development builds cannot be tagged for release');
}
const hash = bytes => createHash('sha256').update(bytes).digest('hex');
const files = new Map();
for (const [os, arch, name, asset] of [
  ['Linux', 'X64', 'cupbokki', 'cupbokki'],
  ['Linux', 'ARM64', 'cupbokki', 'cupbokki-linux-arm64'],
  ['Windows', 'X64', 'cupbokki.exe', 'cupbokki.exe'],
]) {
  const dir = join(source,'cupbokki-'+os+'-'+arch);
  const bytes = readFileSync(join(dir,name));
  const proof = JSON.parse(readFileSync(join(dir,'verified.json'),'utf8'));
  assert.deepEqual(proof, {os, arch, version, revision, sha256:hash(bytes)});
  if (os === 'Linux') {
    assert.equal(bytes.readUInt32BE(0),0x7f454c46);
    assert.equal(bytes.readUInt16LE(18),arch === 'ARM64' ? 183 : 62);
  } else {
    assert.equal(bytes.readUInt16LE(0),0x5a4d);
    const pe = bytes.readUInt32LE(60);
    assert.equal(bytes.readUInt32LE(pe),0x4550);
    assert.equal(bytes.readUInt16LE(pe+4),0x8664);
  }
  files.set(asset,bytes);
}
for (const file of ['LICENSE','THIRD_PARTY_NOTICES.md']) files.set(file,readFileSync(file));
files.set('build.json', Buffer.from(JSON.stringify({version,revision},null,2)+'\n'));
mkdirSync(destination);
let sums = '';
for (const [name,bytes] of files) {
  writeFileSync(join(destination,name),bytes,{mode:name.startsWith('cupbokki')?0o755:0o644});
  sums += hash(bytes)+'  '+name+'\n';
}
writeFileSync(join(destination,'SHA256SUMS'),sums);
