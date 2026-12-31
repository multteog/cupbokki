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
  assert.ok(html.includes(prefix + (folder === 'play' ? 'play/main.js' : 'engine/')));
  assert.ok(!html.includes('./engine/'),path);
  if (folder) { assert.ok(html.includes(prefix + folder + '/main.js')); }
  mkdirSync(join(site, folder), { recursive: true });
  writeFileSync(join(site, path), html);
}
function preview(id) {
  mkdirSync(join(site, 'previews'), {recursive:true});
  const file = id + '.png';
  copyFileSync(join(repositoryFolder, 'docs', 'screenshots', file), join(site, 'previews', file));
}
page();
preview('play');
page('play');
for (const asset of ['main.js', 'game.mjs', 'game.wasm']) copy(join('play', asset));
assert.ok(WebAssembly.validate(readFileSync(join(assets, 'play', 'game.wasm'))));
for (const path of ['paper-cup.svg', 'examples.json', 'results.json']) { copy(path, site); }
for (const folder of ['common', 'engine']) { copyModules(folder); }
const examples = JSON.parse(readFileSync(join(site, 'examples.json'), 'utf8'));
assert.equal(examples.length, 23);
for (const { name, hasPage } of examples) {
  assert.match(name, /^example-[a-z0-9-]+$/);
  assert.ok(hasPage);
  copyModules(name);
  page(name);
  preview(name.slice('example-'.length));
  copy(join(name, 'scene.wasm'));
  assert.ok(WebAssembly.validate(readFileSync(join(assets, name, 'scene.wasm'))), name);
  console.log(name);
}

// Keep published bookmarks working without shipping duplicate scene assets.
const redirects = {
  'pathfinding-2d': 'crowd-2d', 'pathfinding-3d': 'hills-3d', 'crowd-3d': 'hills-3d',
  template: 'physics-2d', 'template-3d': 'physics-3d', raytracing: 'pathtracing',
  vxgi: 'sdfgi', svogi: 'sdfgi', 'probe-gi': 'sdfgi',
};
for (const [from, to] of Object.entries(redirects)) {
  assert.ok(examples.some(scene => scene.name === 'example-' + to));
  const folder = join(site, 'example-' + from);
  mkdirSync(folder);
  const target = '../example-' + to + '/';
  writeFileSync(join(folder, 'index.html'), '<!doctype html><meta charset="utf-8">' +
    '<a href="' + target + '">CUPBOKKI</a><script>' +
    'const url=new URL("' + target + '",location.href);' +
    'url.search=location.search;url.searchParams.delete("variant");location.replace(url);</script>');
}
