// Copy only runtime files, preserving relative imports in each standalone page.
import assert from 'node:assert/strict';
import { copyFileSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { examplesFolder, repositoryFolder } from './paths.js';

const site = join(repositoryFolder, '_site');
mkdirSync(site);
// A cached module must never load a different build's Wasm memory layout.
// Relative imports and import.meta.url keep the entire graph under this prefix.
const version = process.env.GITHUB_SHA ?? 'local';
assert.match(version, /^(local|[a-f0-9]{40})$/);
const assets = join(site, 'assets', version);
function copy(path, root = assets) {
  const output = join(root, path);
  mkdirSync(dirname(output), { recursive: true });
  copyFileSync(join(examplesFolder, path), output);
}
function copyModules(folder) {
  for (const item of readdirSync(join(examplesFolder, folder), { withFileTypes: true })) {
    const path = join(folder, item.name);
    if (item.isDirectory() && item.name !== 'tests') { copyModules(path); }
    if (item.isFile() && /\.(js|css)$/.test(item.name)) { copy(path); }
  }
}
function page(folder = '') {
  const path = join(folder, 'index.html');
  const prefix = folder ? '../assets/' + version + '/' : './assets/' + version + '/';
  const html = readFileSync(join(examplesFolder, path), 'utf8')
    .replaceAll(folder ? '../engine/' : './engine/', prefix + 'engine/')
    .replace('src="./main.js"', `src="${prefix}${folder}/main.js"`);
  assert.ok(html.includes(prefix + 'engine/'));
  assert.ok(!html.includes('./engine/'),path);
  if (folder) { assert.ok(html.includes(prefix + folder + '/main.js')); }
  mkdirSync(join(site, folder), { recursive: true });
  writeFileSync(join(site, path), html);
}
page();
for (const path of ['paper-cup.svg', 'examples.json', 'results.json']) { copy(path, site); }
for (const folder of ['common', 'engine']) { copyModules(folder); }
const examples = JSON.parse(readFileSync(join(site, 'examples.json'), 'utf8'));
assert.equal(examples.length, 31);
for (const { name, hasPage } of examples) {
  assert.match(name, /^example-[a-z0-9-]+$/);
  assert.ok(hasPage);
  copyModules(name);
  page(name);
  copy(join(name, 'scene.wasm'));
  assert.ok(WebAssembly.validate(readFileSync(join(assets, name, 'scene.wasm'))), name);
  console.log(name);
}
