// Only advertise the release already selected in the download table.
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

export const documents = ['README.md', 'README.ko.md', 'README.ja.md', 'README.zh-CN.md'];
function target(arch) {
  assert.ok(['arm64','amd64'].includes(arch));
  const arm = arch === 'arm64';
  return {
    binary: 'cupbokki-macos-' + arch,
    label: arm ? 'macOS Apple Silicon (ARM64)' : 'macOS Intel',
    cpu: arm ? 0x0100000c : 0x01000007,
    row: arm ? /^\| macOS Apple Silicon .*$/m : /^\| macOS Intel .*$/m,
    block: arm ? /^\*\*macOS Apple Silicon [^\n]*\*\*\n\n```sh\n[^`]*```$/m
      : /^\*\*macOS Intel\*\*\n\n```sh\n[^`]*```$/m,
  };
}

export function verifyAssets(folder, arch = 'arm64') {
  const {binary, cpu, label} = target(arch);
  const bytes = readFileSync(join(folder, binary));
  const checksum = readFileSync(join(folder, binary + '.sha256'), 'utf8').trim();
  const digest = createHash('sha256').update(bytes).digest('hex');
  assert.equal(checksum, digest + '  ' + binary);
  assert.equal(bytes.readUInt32LE(0), 0xfeedfacf, 'Expected 64-bit Mach-O');
  assert.equal(bytes.readUInt32LE(4), cpu, 'Expected ' + label);
  assert.equal(bytes.readUInt32LE(12), 2, 'Expected executable');
}

export function update(text, tag, arch = 'arm64') {
  assert.match(tag, /^v[0-9][0-9a-zA-Z.+-]*$/);
  const root = 'https://github.com/multteog/cupbokki/releases/download/' + tag + '/';
  const linux = '| Linux x64 | [cupbokki](' + root + 'cupbokki) |';
  if (!text.includes(linux)) return null;
  const {binary, label, row: oldRow, block: oldBlock} = target(arch);
  const url = root + binary;
  const row = '| ' + label + ' | [' + binary + '](' + url + ') · [SHA-256](' + url + '.sha256) |';
  const commands = ['**' + label + '**', '', '```sh', 'shasum -a 256 -c ' + binary + '.sha256',
    'chmod +x ' + binary, './' + binary + ' speed.bokki', '```'].join('\n');
  const anchor = '**Linux**\n\n```sh\nchmod +x cupbokki\n./cupbokki speed.bokki\n```';
  assert.ok(text.includes(anchor), 'Missing Linux quick start');
  text = oldRow.test(text) ? text.replace(oldRow, row) : text.replace(linux, linux + '\n' + row);
  text = oldBlock.test(text) ? text.replace(oldBlock, commands) : text.replace(anchor, anchor + '\n\n' + commands);
  assert.equal(text.split(binary + ' speed.bokki').length, 2, 'Duplicate macOS example');
  assert.equal(text.split('[' + binary + '](').length, 2, 'Duplicate macOS link');
  return text;
}

export function plan(root, tag, arch = 'arm64') {
  const files = documents.map(name => {
    const path = join(root, name);
    const before = readFileSync(path, 'utf8').replaceAll('\r\n', '\n');
    return { path, before, after: update(before, tag, arch) };
  });
  if (files.every(file => file.after === null)) return [];
  assert.ok(files.every(file => file.after !== null), 'Download versions differ across translations');
  return files.filter(file => file.before !== file.after);
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  const [mode, tag, folder, arch] = process.argv.slice(2);
  if (mode === '--check') {
    const pending = ['arm64','amd64'].some(cpu => plan('.', tag, cpu).length);
    console.log(pending ? 'pending' : 'current');
  } else {
    assert.equal(mode, '--apply');
    verifyAssets(folder, arch);
    const changes = plan('.', tag, arch);
    for (const file of changes) writeFileSync(file.path, file.after);
  }
}
