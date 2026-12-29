import test from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { documents, plan, update, verifyAssets } from './macos-readmes.mjs';

const tag = readFileSync('README.md', 'utf8').match(/releases\/download\/(v[^/]+)\/cupbokki.exe/)[1];

test('all four download tables and quick starts update exactly once', () => {
  assert.equal(documents.length, 4);
  for (const file of documents) {
    const text = readFileSync(file, 'utf8').replaceAll('\r\n', '\n');
    const rendered = update(text, tag);
    assert.ok(rendered.includes('/download/' + tag + '/cupbokki-macos-arm64.sha256)'));
    assert.ok(rendered.includes('./cupbokki-macos-arm64 speed.bokki'));
    assert.ok(rendered.includes('shasum -a 256 -c cupbokki-macos-arm64.sha256'));
    const both = update(rendered, tag, 'amd64');
    assert.ok(both.includes('./cupbokki-macos-amd64 speed.bokki'));
    assert.ok(both.includes('./cupbokki-macos-arm64 speed.bokki'));
    assert.equal(update(both, tag, 'amd64'), both);
    assert.equal(update(both, tag, 'arm64'), both);
    assert.equal(update(rendered,tag),rendered);
    assert.equal(update(rendered,'v999.0.0-unrelated'),null);
    assert.throws(() => update(text, 'v1/../../other'));
  }
});

test('an interrupted update can resume without changing another version', t => {
  const dir = mkdtempSync(join(tmpdir(), 'cup-release-'));
  t.after(() => rmSync(dir,{recursive:true,force:true}));
  const text = '| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/' +
    tag + '/cupbokki) |\n\n**Linux**\n\n```sh\nchmod +x cupbokki\n./cupbokki speed.bokki\n```\n';
  for (const file of documents) writeFileSync(join(dir,file),text);
  const changes = plan(dir,tag);
  assert.equal(changes.length,4);
  writeFileSync(changes[0].path,changes[0].after);
  assert.equal(plan(dir,tag).length,3);
  for (const file of changes) writeFileSync(file.path,file.after);
  assert.equal(plan(dir,tag).length,0);
  writeFileSync(changes[0].path,text.replace(tag,'v0.0.0'));
  assert.throws(() => plan(dir,tag),/versions differ/);
});

test('reject missing, corrupted and Intel downloads', t => {
  const dir = mkdtempSync(join(tmpdir(),'cup-assets-'));
  t.after(() => rmSync(dir,{recursive:true,force:true}));
  const name = 'cupbokki-macos-arm64';
  const bytes = Buffer.alloc(32);
  bytes.writeUInt32LE(0xfeedfacf,0);
  bytes.writeUInt32LE(0x0100000c,4);
  bytes.writeUInt32LE(2,12);
  const save = () => {
    writeFileSync(join(dir,name),bytes);
    writeFileSync(join(dir,name+'.sha256'),createHash('sha256').update(bytes).digest('hex')+'  '+name+'\n');
  };
  assert.throws(() => verifyAssets(dir));
  save();
  verifyAssets(dir);
  bytes.writeUInt32LE(0x01000007,4);
  writeFileSync(join(dir,name),bytes);
  assert.throws(() => verifyAssets(dir));
  save();
  assert.throws(() => verifyAssets(dir),/Apple Silicon/);
  const intel = 'cupbokki-macos-amd64';
  writeFileSync(join(dir,intel),bytes);
  writeFileSync(join(dir,intel+'.sha256'),createHash('sha256').update(bytes).digest('hex')+'  '+intel+'\n');
  verifyAssets(dir,'amd64');
});
