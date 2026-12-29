import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { createConfiguration, resolveVariant } from '../engine/core/backend.js';
import { measureBackend } from '../engine/status/benchmark.js';

async function pair(key, variant, extra = {}) {
  const path = new URL('../example-' + key + '/', import.meta.url);
  const { sceneDefinition } = await import(new URL('scene.js', path));
  const scene = resolveVariant(sceneDefinition, variant);
  const config = createConfiguration(scene, { count: scene.counts[0], ...extra });
  const wasm = scene.createWasmBackend(await loadWasmModule(readFileSync(new URL('scene.wasm', path))));
  const js = scene.createJsBackend();
  wasm.initialize(config);
  js.initialize(config);
  const n = config.count,
    a = wasm.buffers.data,
    b = js.buffers.data;
  assert.deepEqual(a, b);
  function advance(steps = 1, epsilon = 0) {
    for (let i = 0; i < steps; i++) {
      wasm.step();
      js.step();
    }
    for (let i = 0; i < a.length; i++) {
      if (!Number.isFinite(a[i]) || !(Math.abs(a[i] - b[i]) <= epsilon))
        assert.fail(key + ' mismatch at ' + i + ' ' + a[i] + ' vs ' + b[i]);
    }
  }
  return { a, b, n, advance, config, wasm, js };
}
test('all image filters match JS and preserve the one-pixel border', async () => {
  const scalar = await pair('image', 'scalar'),
    simd = await pair('image', 'simd');
  for (let filter = 0; filter < 4; filter++) {
    for (const p of [scalar, simd]) {
      p.a[1] = p.b[1] = filter;
      p.a[2] = p.b[2] = 1.37;
      p.advance(1, 0.001);
      const end = 4 + 4 * p.n;
      assert.deepEqual(p.a.slice(4, 4 + 4 * p.a[0]), p.a.slice(end, end + 4 * p.a[0]));
      assert.notDeepEqual(p.a.slice(4, end), p.a.slice(end));
    }
    assert.deepEqual(scalar.a, simd.a);
  }
});
test('Mandelbrot origin stays bounded and Julia responds to its parameter', async () => {
  const { a, b, n, advance } = await pair('fractal');
  a[1] = b[1] = 0;
  advance();
  const center = 8 + n / 2 + a[0] / 2;
  assert.equal(a[center], 96);
  a[5] = b[5] = 1;
  a[6] = b[6] = 1;
  advance();
  assert.ok(a[center] < 96);
});
test('reaction diffusion and smoke evolve and survive an engine switch', async () => {
  for (const key of ['reaction', 'smoke']) {
    const { a, b, advance, wasm, js } = await pair(key);
    const before = a.slice();
    advance(20);
    assert.notDeepEqual(a, before);
    b.fill(0);
    js.importState(wasm.exportState());
    advance();
    a.fill(0);
    wasm.importState(js.exportState());
    advance();
  }
});
test('rasterizer moves shadows while camera depth is unchanged', async () => {
  const { a, b, n, advance } = await pair('rasterizer');
  advance();
  let before = a.slice();
  assert.ok(a[32 + n + n / 2 + a[0] / 2] < 5);
  a[5] = b[5] = 0.6;
  advance();
  assert.deepEqual(before.slice(32 + n, 32 + n * 2), a.slice(32 + n, 32 + n * 2));
  assert.notDeepEqual(before.slice(32 + 2 * n, 32 + 5 * n), a.slice(32 + 2 * n, 32 + 5 * n));
});
test('XOR classifier reduces mean square loss with one and two hidden layers', async () => {
  for (const layers of [1, 2]) {
    const { a, advance } = await pair('neural', undefined, { layers });
    advance();
    let initial = a[3];
    advance(40);
    assert.ok(a[3] < initial);
  }
});
test('FFT separates a known two-tone signal at bins 32 and 93', async () => {
  const { a, n, advance } = await pair('fft');
  advance();
  for (let i = 0; i < n / 2; i++) {
    const amplitude = (Math.hypot(a[4 + 3 * n + i], a[4 + 4 * n + i]) * 2) / n;
    assert.ok(Math.abs(amplitude - (i === 32 ? 0.7 : i === 93 ? 0.3 : 0)) < 1e-10);
  }
});
test('both codecs restore constant, periodic and random inputs exactly', async () => {
  for (const codec of ['rle', 'lz']) {
    const { a, b, n, advance } = await pair('compression', codec);
    for (const input of [() => 0, (i) => i % 17, (i) => Math.floor(256 * Math.abs(Math.sin(i * i))) & 255]) {
      for (let i = 0; i < n; i++) a[4 + i] = b[4 + i] = input(i);
      advance();
      assert.equal(a[2], n);
      assert.ok(a[1] <= 2 * n);
      assert.deepEqual(a.slice(4, 4 + n), a.slice(4 + 3 * n, 4 + 4 * n));
    }
  }
});
test('unsigned sorts agree with the platform sort including duplicate keys', async () => {
  for (const method of ['radix', 'merge']) {
    const { a, b, n, advance } = await pair('sorting', method);
    a.set([0xffffffff, 0, 0x80000000, 0], 4);
    b.set(a);
    advance();
    assert.deepEqual(a.slice(a[1], a[1] + n), a.slice(4, 4 + n).sort());
  }
});
test('a solid chunk emits exactly the six external sides', async () => {
  const { a, b, advance } = await pair('voxels');
  const w = a[0],
    h = a[1];
  a.fill(h, 8, 8 + w * w);
  b.set(a);
  advance();
  assert.equal(a[3], 2 * w * w + 4 * w * h);
});
test('benchmark reports tail latency, throughput and allocated Wasm pages', async () => {
  const { config, wasm } = await pair('fft');
  const r = measureBackend(wasm, config, { warmup: 2, steps: 12, deltaSeconds: 1 / 60 });
  assert.ok(r.p99 >= r.p95 && r.p95 >= r.median);
  assert.equal(r.unitsPerSecond, Math.round((config.count * 1000) / r.median));
  assert.equal(r.memoryBytes, wasm.module.memory.buffer.byteLength);
});

test('published compute examples record comparable medians and tail latency', () => {
  const { entries } = JSON.parse(readFileSync(new URL('../results.json', import.meta.url)));
  const rows = entries.filter((entry) =>
    ["image","fractal","reaction","rasterizer","neural","fft","compression","sorting","voxels","smoke"].includes(entry.example.slice(8)),
  );
  assert.equal(rows.length, 13);
  const scalar = rows.find((row) => row.variant === 'scalar');
  for (const entry of rows) {
    assert.ok(entry.agreement.passed);
    for (const row of entry.counts) {
      for (const time of [row.js, row.wasm]) {
        assert.ok(time.median > 0 && time.p99 >= time.p95 && time.p95 >= time.median);
        assert.equal(time.unitsPerSecond, Math.round((1000 * row.count) / time.median));
      }
      assert.ok(row.wasm.memoryBytes > 0 && row.wasm.memoryBytes % 65536 === 0);
      if (entry.variant === 'simd') {
        const match = scalar.counts.find((c) => c.count === row.count);
        assert.equal(row.scalarOverSimd, match.wasm.median / row.wasm.median);
      }
    }
  }
});
