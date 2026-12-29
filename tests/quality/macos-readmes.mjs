// Only advertise the release already selected in the download table.
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

export const documents = ['README.md', 'README.ko.md', 'README.ja.md', 'README.zh-CN.md'];
const binary = 'cupbokki-macos-arm64';

export function verifyAssets(folder) {
  const bytes = readFileSync(join(folder, binary));
  const checksum = readFileSync(join(folder, binary + '.sha256'), 'utf8').trim();
  const digest = createHash('sha256').update(bytes).digest('hex');
  assert.equal(checksum, digest + '  ' + binary);
  assert.equal(bytes.readUInt32LE(0), 0xfeedfacf, 'Expected 64-bit Mach-O');
  assert.equal(bytes.readUInt32LE(4), 0x0100000c, 'Expected Apple Silicon');
  assert.equal(bytes.readUInt32LE(12), 2, 'Expected executable');
}

export function update(text, tag) {
  assert.match(tag, /^v[0-9][0-9a-zA-Z.+-]*$/);
  const root = 'https://github.com/multteog/cupbokki/releases/download/' + tag + '/';
  const linux = '| Linux x64 | [cupbokki](' + root + 'cupbokki) |';
  if (!text.includes(linux)) return null;
  const label = 'macOS Apple Silicon (ARM64)';
  const url = root + binary;
  const row = '| ' + label + ' | [' + binary + '](' + url + ') · [SHA-256](' + url + '.sha256) |';
  const commands = ['**' + label + '**', '', '```sh', 'shasum -a 256 -c ' + binary + '.sha256',
    'chmod +x ' + binary, './' + binary + ' speed.bokki', '```'].join('\n');
  const anchor = '**Linux**\n\n```sh\nchmod +x cupbokki\n./cupbokki speed.bokki\n```';
  assert.ok(text.includes(anchor), 'Missing Linux quick start');
  const oldRow = /^\| macOS Apple Silicon .*$/m;
  const oldBlock = /^\*\*macOS Apple Silicon [^\n]*\*\*\n\n```sh\n[^`]*```$/m;
  text = oldRow.test(text) ? text.replace(oldRow, row) : text.replace(linux, linux + '\n' + row);
  text = oldBlock.test(text) ? text.replace(oldBlock, commands) : text.replace(anchor, anchor + '\n\n' + commands);
  assert.equal(text.split(binary + ' speed.bokki').length, 2, 'Duplicate ARM64 example');
  assert.equal(text.split('[' + binary + '](').length, 2, 'Duplicate ARM64 link');
  return text;
}

export function plan(root, tag) {
  const files = documents.map(name => {
    const path = join(root, name);
    const before = readFileSync(path, 'utf8').replaceAll('\r\n', '\n');
    return { path, before, after: update(before, tag) };
  });
  if (files.every(file => file.after === null)) return [];
  assert.ok(files.every(file => file.after !== null), 'Download versions differ across translations');
  return files.filter(file => file.before !== file.after);
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  const [mode, tag, folder] = process.argv.slice(2);
  const changes = plan('.', tag);
  if (mode === '--check') {
    console.log(changes.length ? 'pending' : 'current');
  } else {
    assert.equal(mode, '--apply');
    verifyAssets(folder);
    for (const file of changes) writeFileSync(file.path, file.after);
  }
}
