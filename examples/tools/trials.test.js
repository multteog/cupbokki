import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { defaults, median, paired } from './trials.js';
import { engineOrder, measureThree } from '../engine/status/three_engines.js';
import { measureGroup } from '../engine/status/benchmark.js';

test('paired ratios preserve trial correspondence and slow runs', () => {
  const js = [20, 100, 12], wasm = [10, 50, 12];
  assert.notEqual(median(js) / median(wasm), 2);
  assert.deepEqual(paired(js, wasm), { ratio: 2, range: [1, 2] });
  assert.equal(median([9, 4, 5, 1]), 4.5);
  assert.throws(() => paired([], []));
  assert.throws(() => paired([2], [0]));
  assert.throws(() => paired([1], [1, 2]));
  assert.throws(() => paired([NaN], [2]));
});

test('matched trials alternate engines at every step and reverse the start', () => {
  const log = [];
  const engines = ['A','B'].map(name => ({ initialize() {}, step() { log.push(name); } }));
  for (const trial of [0, 1])
    measureGroup(engines, { count: 1 }, { trial, warmup: 2, steps: 20, deltaSeconds: 1 });
  assert.equal(log.join(''), 'ABBA'.repeat(11) + 'BAAB'.repeat(11));
});

test('published timings match built modules and every paired trial', () => {
  const data = JSON.parse(readFileSync(new URL('../results.json', import.meta.url)));
  for (const key of Object.keys(defaults)) assert.equal(data[key], defaults[key]);
  for (const entry of data.entries) {
    const bytes = readFileSync(new URL('../' + entry.example + '/scene.wasm', import.meta.url));
    assert.equal(createHash('sha256').update(bytes).digest('hex'), entry.sha256, entry.example);
    assert.equal(entry.activity.length, data.trials);
    const strict = entry.waitForIdle === true;
    if (strict) assert.ok(entry.activity.every(a => a.before <= 0.12));
    assert.ok(entry.activity.every(a => Number.isInteger(a.attempts) && a.attempts >= 1 && a.attempts <= (strict ? 1800 : 30)));
    assert.equal(entry.batchSteps, 1);
    assert.ok(entry.agreement.passed);
    for (const row of entry.counts) {
      for (const key of ['wasm', 'js']) {
        assert.equal(row.trials[key].length, data.trials);
        assert.equal(row[key].median, median(row.trials[key]));
      }
      const { ratio, range } = paired(row.trials.js, row.trials.wasm);
      assert.equal(row.ratio, ratio);
      assert.deepEqual(row.range, range);
    }
  }
});

test('published three-way comparisons use ratios from the same run', () => {
  const read = file => readFileSync(new URL('../../' + file, import.meta.url), 'utf8');
  const mesh = JSON.parse(read('docs/mesh-voxels.json'));
  const image = JSON.parse(read('docs/image-benchmark.json'));
  const lighting = JSON.parse(read('docs/lighting-motion.json'));
  for (const { rows, scalarOverSimd } of mesh.measurements) {
    for (const row of rows) {
      assert.equal(row.samples.length, defaults.trials);
      assert.equal(row.ms, median(row.samples));
    }
    assert.deepEqual(scalarOverSimd, paired(rows[1].samples, rows[2].samples));
  }
  for (const file of ['README.md', 'README.ko.md', 'README.ja.md', 'README.zh-CN.md']) {
    const text = read(file);
    for (const { js, scalar, simd, ms, scalarOverSimd } of image.measurements) {
      assert.deepEqual(ms, [js, scalar, simd].map(median));
      assert.deepEqual(scalarOverSimd, paired(scalar, simd));
      const cells = [...ms.map(x => x.toFixed(3)), scalarOverSimd.ratio.toFixed(2) + '×'];
      assert.ok(text.includes('| ' + cells.join(' | ') + ' |'), file);
    }
    const times = [lighting.wasm, lighting.js].map(t => median(t).toFixed(3) + ' ms');
    assert.ok(text.includes('| SDFGI | ' + times.join(' | ') + ' |'), file);
  }
});

test('every six consecutive three-engine steps cover all execution orders', () => {
  for (let trial = 0; trial < 6; trial++) {
    const orders = new Set();
    for (let step = trial; step < trial + 6; step++)
      orders.add([0, 1, 2].map(j => engineOrder(step, j)).join(''));
    assert.deepEqual(orders, new Set(['012', '021', '102', '120', '201', '210']));
  }
});

test('three-engine runs verify warm-ups without counting them as timings', async () => {
  const { sceneDefinition } = await import('../example-image/scene.js');
  const bytes = readFileSync(new URL('../example-image/scene.wasm', import.meta.url));
  const options = { count: 57600, warmup: 2, steps: 6, trial: 1 };
  let verified = 0;
  const { times } = await measureThree(sceneDefinition, bytes, options, ([js, scalar, simd], i) => {
    assert.equal(i, verified++);
    assert.notEqual(scalar.buffer, simd.buffer);
    assert.deepEqual(js, scalar);
    assert.deepEqual(js, simd);
  });
  assert.equal(verified, 8);
  assert.deepEqual(times.map(t => t.length), [6, 6, 6]);
});
