import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { createConfiguration, resolveVariant } from '../engine/core/backend.js';
import { measureBackend, runBenchmark } from '../engine/status/benchmark.js';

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
      const row = p.a[0] * 4;
      for (let i = 0; i < 4 * p.n; i++) {
        if (i < row || i >= 4 * p.n - row || i % row < 4 || i % row >= row - 4) {
          assert.equal(p.a[end + i], p.a[4 + i], 'border channel ' + i);
        }
      }
      assert.notDeepEqual(p.a.slice(4, end), p.a.slice(end));
    }
    assert.deepEqual(scalar.a, simd.a);
  }
});
test('image window resets at odd row widths and skips images without an interior', async () => {
  const scalar = await pair('image', 'scalar');
  const simd = await pair('image', 'simd');
  for (const [width, height] of [[1, 5], [5, 2], [3, 3], [7, 5]]) {
    const count = width * height;
    const end = 4 + count * 4;
    for (const filter of [0, 1, 2, 3]) {
      for (const p of [scalar, simd]) {
        for (const backend of [p.wasm, p.js]) {
          backend.initialize({ ...p.config, count });
          const data = backend.buffers.data;
          data.set([width, filter, 0.75]);
          data.fill(-1, end);
          backend.step();
          for (let i = 0; i < count; i++) {
            const border = i < width || i >= count - width || i % width === 0 || i % width === width - 1;
            for (let channel = 0; channel < 4; channel++) {
              assert.equal(data[end + 4 * i + channel] === -1, border);
            }
          }
        }
        const reference = p.js.buffers.data;
        assert.ok(p.wasm.buffers.data.every((x, i) => Math.abs(x - reference[i]) < 0.001));
      }
      assert.deepEqual(scalar.wasm.buffers.data, simd.wasm.buffers.data);
    }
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
test('FFT reuses the output planes across different inputs and stage counts', async () => {
  for (const count of [2048, 8192, 32768]) {
    const { a, b, n, advance } = await pair('fft', undefined, { count });
    assert.equal(n, count);
    for (const position of [count - 1, 0, count >> 1]) {
      a.fill(0, 4, 4 + count);
      b.fill(0, 4, 4 + count);
      a[4 + position] = b[4 + position] = 1;
      advance();
      for (let i = 0; i < count; i++) {
        const angle = -2 * Math.PI * ((i * position) % count) / count;
        assert.ok(Math.abs(a[4 + 3 * count + i] - Math.cos(angle)) < 1e-10);
        assert.ok(Math.abs(a[4 + 4 * count + i] - Math.sin(angle)) < 1e-10);
      }
    }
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
test('LZ keeps the 16-bit distance limit and expands overlapping matches in order', async () => {
  const { a, b, n, advance } = await pair('compression', 'lz', { count: 262144 });
  const end = 4 + n;
  for (const distance of [65535, 65536]) {
    a.fill(7, 4, end);
    a.set([41, 42, 43], end - 3 - distance);
    a.set([41, 42, 43], end - 3);
    b.set(a);
    advance();
    const expected = distance === 65535 ? [3, 255, 255] : [0, 41, 0, 42, 0, 43];
    const tail = end + a[1];
    assert.deepEqual([...a.slice(tail - expected.length, tail)], expected);
    assert.deepEqual(a.slice(4 + 3 * n, 4 + 4 * n), a.slice(4, end));
  }
  // Every match at distance two needs bytes from the current match.
  for (let i = 4; i < end; i++) a[i] = b[i] = i & 1;
  advance();
  assert.deepEqual([...a.slice(end, end + 7)], [0, 0, 0, 1, 255, 2, 0]);
  assert.deepEqual(a.slice(4 + 3 * n, 4 + 4 * n), a.slice(4, end));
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
    [
      'image',
      'fractal',
      'reaction',
      'rasterizer',
      'neural',
      'fft',
      'compression',
      'sorting',
      'voxels',
      'smoke',
    ].includes(entry.example.slice(8)),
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

// Independent scalar oracles catch shared errors in both accelerated implementations.
test('fractal lanes match direct iteration at every pixel, including near boundaries', async () => {
  const views = [
    [-0.58, 0, 3.6, 96, 0],
    [-0.75, 0, 1e-9, 512, 0],
    [0.25, 1e-8, 1e-5, 128, 0],
    [-1.25, 0, 0.025, 256, 0],
    [-0.743643887037151, 0.13182590420533, 1e-7, 512, 0],
    [0, 0, 3.6, 96, 1, -0.79, 0.15],
    [0.1, -0.27, 1.4, 64, 1, 0.285, -0.01],
  ];
  for (const count of [14400, 57600, 129600, 230400, 518400]) {
    const { a, b, n, advance } = await pair('fractal', undefined, { count });
    const w = a[0];
    assert.equal(w % 2, 0);
    for (const view of count === 14400 ? views : views.slice(0, 1)) {
      a.set(view, 1);
      b.set(view, 1);
      advance();
      for (let i = 0; i < n; ++i) {
        const u = a[1] + ((i % w) / w - 0.5) * a[3];
        const v = a[2] + (Math.floor(i / w) / w - 0.28125) * a[3];
        let x = a[5] ? u : 0;
        let y = a[5] ? v : 0;
        const re = a[5] ? a[6] : u;
        const im = a[5] ? a[7] : v;
        let k = 0;
        while (k < a[4] && x * x + y * y < 4) {
          const next = x * x - y * y + re;
          y = 2 * x * y + im;
          x = next;
          k++;
        }
        if (k !== a[8 + i]) assert.fail(`pixel ${i} of ${n} at ${view}: expected ${k}, got ${a[8 + i]}`);
      }
    }
  }
});

test('voxel faces follow grid boundaries, even for odd widths and clipped layers', async () => {
  for (const count of [8192, 32768, 110592, 262144]) {
    const { a, b, n, advance } = await pair('voxels', undefined, { count });
    const w = a[0],
      plane = w * w,
      base = 8 + plane;
    for (const terrain of ['initial', 'solid', 'edited', 'empty']) {
      if (terrain !== 'initial') {
        for (let i = 0; i < plane; i++) {
          a[8 + i] = terrain === 'solid' ? w : terrain === 'empty' ? 0 : (((i * 13) % 31) * w) / 90;
        }
      }
      // Poison the face buffer so a missing neighbor can never pass as an empty cell.
      a.fill(-1, base + n);
      b.set(a);
      advance();
      let faces = 0;
      const emit = (i, side) => {
        assert.equal(a[base + n + faces], i * 8 + side);
        faces++;
      };
      for (let i = 0; i < n; ++i) {
        const x = i % w,
          y = Math.floor(i / w) % w,
          z = Math.floor(i / plane);
        const solid = z < a[8 + (i % plane)] * a[2];
        assert.equal(a[base + i], Number(solid));
        if (!solid) continue;
        if (x === w - 1 || i + 1 >= n || !a[base + i + 1]) emit(i, 0);
        if (y === w - 1 || i + w >= n || !a[base + i + w]) emit(i, 1);
        if (i + plane >= n || !a[base + i + plane]) emit(i, 2);
        if (x === 0 || !a[base + i - 1]) emit(i, 3);
        if (y === 0 || !a[base + i - w]) emit(i, 4);
        if (z === 0 || !a[base + i - plane]) emit(i, 5);
      }
      assert.equal(a[3], faces);
      assert.equal(a[base + n + faces], -1);
    }
  }
});

test('timed batches alternate the first engine, retaining all steps and independent states', async () => {
  const calls = [];
  function make(id) {
    let steps = 0;
    return {
      initialize() {
        steps = 0;
      },
      step() {
        calls.push(id + steps++);
      },
    };
  }
  const result = await runBenchmark(
    { name: 'paired', counts: [1], defaultCount: 1 },
    { js: make('j'), wasm: make('w') },
    { warmup: 3, steps: 23 },
  );
  assert.equal(result.batchSteps, 10);
  assert.equal(calls.length, 52);
  assert.deepEqual(
    [0, 3, 6, 16, 26, 36, 46, 49].map((i) => calls[i]),
    ['w0', 'j0', 'w3', 'j3', 'j13', 'w13', 'w23', 'j23'],
  );
  for (const key of ['js', 'wasm']) assert.equal(result.measurements[0][key].steps, 23);
});
