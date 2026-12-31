import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { DEFAULT_VARIANT_NAME, resolveVariant } from '../../examples/engine/core/backend.js';
import { listBenchmarkNames, loadSceneDefinition } from '../../examples/tools/benchmark_runner.js';
import { documents } from './macos-readmes.mjs';

const read = path => readFileSync(path, 'utf8');
const readmes = documents.map(file => [file, read(file)]);
const { modules, timings } = JSON.parse(read('docs/loop-benchmarks.json'));
const { measurements } = JSON.parse(read('docs/benchmarks.json'));
const number = n => n.toLocaleString('en-US');

function median(samples) {
  const sorted = samples.toSorted((a, b) => a - b);
  const mid = Math.floor(sorted.length / 2);
  return sorted.length % 2 ? sorted[mid] : (sorted[mid - 1] + sorted[mid]) / 2;
}

test('gallery links open the documented language and ratios use the default variant', async () => {
  const { entries } = JSON.parse(read('examples/results.json'));
  const names = listBenchmarkNames();
  const gallery = new Map();
  for (const name of names) {
    const scene = resolveVariant(await loadSceneDefinition(name));
    const variant = scene.variant ?? DEFAULT_VARIANT_NAME;
    const entry = entries.find(e => e.example === name && e.variant === variant);
    assert.ok(entry, name + '/' + variant);
    const ratios = entry.counts.map(c => c.ratio);
    const range = [Math.min(...ratios), Math.max(...ratios)].map(v => v.toFixed(2)).join('–');
    gallery.set(name, range + '×');
  }
  for (const [file, text] of readmes) {
    const lang = file.split('.')[1] === 'md' ? 'en' : file.split('.')[1];
    assert.ok(text.includes('](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=' + lang + ')'), file + '/voxel-ao');
    const rows = text.split(/\r?\n/).filter(l => l.startsWith('| <a ') && l.includes('/scene.bokki'));
    assert.equal(rows.length, gallery.size, file);
    for (const [name, range] of gallery) {
      const row = rows.find(l => l.includes('](examples/' + name + '/scene.bokki)'));
      const url = 'https://multteog.github.io/cupbokki/' + name + '/index.html?lang=' + lang;
      assert.ok(row?.includes('href="' + url + '"') && row.includes('](' + url + ')'), file + '/' + name);
      assert.equal(row.split('|').at(-3).trim(), range, file + '/' + name);
    }
  }
});

test('published module sizes match the gallery across variants and benchmarks', () => {
  const { entries } = JSON.parse(read('examples/results.json'));
  const binaries = new Map();
  for (const { example, wasmBytes, sha256 } of entries) {
    const module = { wasmBytes, sha256 };
    if (binaries.has(example)) assert.deepEqual(module, binaries.get(example), example);
    binaries.set(example, module);
  }
  const mesh = JSON.parse(read('docs/mesh-voxels.json'));
  assert.deepEqual(binaries.get('example-mesh-voxels'), { wasmBytes: mesh.wasmBytes, sha256: mesh.sha256 });
  for (const { scene, bytes } of measurements) {
    assert.equal(binaries.get('example-' + scene).wasmBytes, bytes, scene);
  }
  const total = [...binaries.values()].reduce((n, b) => n + b.wasmBytes, 0);
  for (const [file, text] of readmes) {
    assert.ok(text.includes(' ms | ' + number(total) + ' | '), file + '/total');
    const description = text.split(/\r?\n/).find(l => l.includes('SIMD') && l.includes('×**'));
    assert.ok(description?.includes(number(mesh.wasmBytes)), file + '/mesh');
  }
});

test('download links and installation commands use the CLI version', () => {
  const tag = 'v' + read('cupbokki.go').match(/^const version = "([^"]+)"/m)[1];
  const repo = 'github.com/multteog/cupbokki';
  for (const [file, text] of readmes) {
    for (const binary of ['cupbokki', 'cupbokki.exe', 'cupbokki-linux-arm64', 'SHA256SUMS']) {
      assert.ok(text.includes('https://' + repo + '/releases/download/' + tag + '/' + binary + ')'), file + '/' + binary);
    }
    assert.ok(text.includes('go install ' + repo + '/command/cupbokki@' + tag), file);
  }
});

test('compile benchmark command is intact and sections occur once', () => {
  const detail = read('docs/loop-benchmarks.md');
  const headings = detail.match(/^## .+$/gm) ?? [];
  assert.equal(headings.length, new Set(headings).size);
  assert.ok(detail.includes("go test ./tests -run '^$' -bench '^BenchmarkCompileExamples' -benchmem"));
  assert.equal((detail.match(/^```/gm) ?? []).length % 2, 0);
});

// Recompute the published figures from the pinned samples, independently
// of the compiler under test and the speed of the runner.
test('Wasm comparison tables match the recorded sizes and trial medians', () => {
  const detail = read('docs/loop-benchmarks.md');
  for (const [profile, before, after] of [
    ['Default', 'before', 'after'],
    ['Shrink', 'shrinkBefore', 'shrink'],
    ['Loops', 'loopsBefore', 'loops'],
    ['Safe', 'safeBefore', 'safe'],
  ]) {
    const sum = (key, field) => modules.reduce((total, m) => total + m.sizes[key][field], 0);
    const oldSize = sum(before, 'bytes');
    const size = sum(after, 'bytes');
    const identical = modules.filter(m => m.sizes[after].unchanged).length;
    const ratios = timings.map(({samples}) => median(samples[before]) / median(samples[after]));
    const ratio = median(ratios).toFixed(3);
    const row = [profile, oldSize, size, sum(before, 'gzip'), sum(after, 'gzip'), ratio, identical];
    assert.ok(detail.includes('| ' + row.join(' | ') + ' |'), profile);
  }
});

test('default build tables match the recorded Wasm sizes and step timings', () => {
  for (const [file, text] of readmes) {
    const lines = text.split(/\r?\n/).filter(line => line.endsWith(' ms |'));
    for (const {scene, bytes, milliseconds} of measurements) {
      const row = lines.find(line => line.includes(`](examples/example-${scene}/scene.bokki) |`));
      const expected = [number(bytes), milliseconds.median.toFixed(3) + ' ms', milliseconds.p95.toFixed(3) + ' ms'];
      assert.ok(row?.endsWith(expected.join(' | ') + ' |'), `${file} / ${scene}`);
    }
  }
});

test('public READMEs report final mesh rates without revision comparisons', () => {
  const mesh = JSON.parse(read('docs/mesh-voxels.json'));
  assert.equal(mesh.measurements.length, 5);
  for (const [file,text] of readmes) {
    assert.doesNotMatch(text, /\x60[a-f0-9]{7,40}\x60|→/,file);
    for (const {count,rows} of mesh.measurements) {
      assert.deepEqual(rows.map(r=>r.name), ['JS','Wasm','Wasm SIMD']);
      const cells=rows.map(({ms,gbps})=>{
        assert.ok(Math.abs(gbps-count*36/(ms*1e6))<1e-9);
        return ms.toFixed(3)+' / '+gbps.toFixed(2);
      });
      assert.ok(text.includes('| '+number(count)+' | '+cells.join(' | ')+' |'),file);
    }
  }
});

test('image and moving light tables match the recorded samples', () => {
  const image = JSON.parse(read('docs/image-benchmark.json'));
  const light = JSON.parse(read('docs/lighting-motion.json'));
  const ms = times => median(times).toFixed(3);
  for (const [file, text] of readmes) {
    for (const { count, js, scalar, simd } of image.measurements) {
      const ratio = median(scalar.map((t, i) => t / simd[i])).toFixed(2);
      const row = [ms(js), ms(scalar), ms(simd), ratio + '×'].join(' | ');
      assert.ok(text.includes('| ' + row + ' |'), file + '/image/' + count);
    }
    assert.ok(text.includes('| SDFGI | ' + ms(light.wasm) + ' ms | ' + ms(light.js) + ' ms |'), file + '/sdfgi');
  }
});
