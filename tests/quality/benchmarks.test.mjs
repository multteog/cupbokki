import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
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
