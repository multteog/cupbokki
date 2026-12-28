// Copy only runtime files, preserving relative imports in each standalone page.
import assert from 'node:assert/strict';
import { copyFileSync, mkdirSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { examplesFolder, repositoryFolder } from './paths.js';

const site = join(repositoryFolder, '_site');
mkdirSync(site);
function copy(path) {
  const output = join(site, path);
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
for (const path of ['index.html', 'paper-cup.svg', 'examples.json', 'results.json']) { copy(path); }
for (const folder of ['common', 'engine']) { copyModules(folder); }
const examples = JSON.parse(readFileSync(join(site, 'examples.json'), 'utf8'));
assert.equal(examples.length, 13);
for (const { name, hasPage } of examples) {
  assert.match(name, /^example-[a-z0-9-]+$/);
  assert.ok(hasPage);
  copyModules(name);
  copy(join(name, 'index.html'));
  copy(join(name, 'scene.wasm'));
  assert.ok(WebAssembly.validate(readFileSync(join(site, name, 'scene.wasm'))), name);
  console.log(name);
}
