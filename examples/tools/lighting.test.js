import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';

async function pair(id, count) {
  const path = new URL('../example-' + id + '/', import.meta.url);
  const { sceneDefinition: scene } = await import(new URL('scene.js', path));
  const js = scene.createJsBackend();
  const wasm = scene.createWasmBackend(await loadWasmModule(readFileSync(new URL('scene.wasm', path))));
  for (const backend of [js, wasm]) backend.initialize({ count, seed: 1 });
  return (input) => {
    for (const backend of [js, wasm]) {
      input(backend.buffers.data);
      backend.step();
    }
    const d = wasm.buffers.data;
    assert.ok(d.every((v, i) => Number.isFinite(v) && v === js.buffers.data[i]));
    return d;
  };
}

for (const id of ['vxgi', 'svogi', 'sdfgi', 'probe-gi']) {
  test(id + ' updates reflected light and matches a fresh trace after moving the lamp', async () => {
    const run = await pair(id, 32);
    const energy = (d) => {
      let sum = 0;
      for (let p = 128; p < d[4]; p += 16) sum += d[p + 13] + d[p + 14] + d[p + 15];
      return sum;
    };
    const initial = run(() => {});
    if (id === 'svogi') assert.ok(initial[5] - initial[4] < 32 ** 3);
    if (id === 'sdfgi') assert.ok(initial.subarray(initial[4], initial[5]).some((v) => v < 0));
    if (id === 'vxgi') {
      for (const base of [initial[4], initial[4] + 22820]) {
        const alpha = initial[base + 22819];
        assert.ok(alpha > 0 && alpha < 1);
      }
    }
    if (id === 'probe-gi') assert.equal(initial.length - initial[4], 512 * 18);
    const before = energy(initial);
    assert.ok(before > 0);
    const after = run((d) => d.set([6.5, 14, 28.5])).slice();
    assert.ok(energy(after) > 0 && Math.abs(energy(after) - before) > 1);
    assert.deepEqual(
      run((d) => {
        d[6] = 0;
      }),
      after,
    );
  });
}

test('culling preserves the nearest wall along every sampled view ray', async () => {
  const run = await pair('culling', 256);
  for (const angle of [0, 0.31, 1.57, 2.95, -1.2]) {
    const d = run((a) => a.set([0, -4, Math.sin(angle), Math.cos(angle), 0.85, 32, 1, 1, 1]));
    assert.ok(d[9] > 0 && d[10] > 0);
    for (let i = 0; i < 512; i++) {
      const slope = ((i + 0.5) / 256 - 1) * d[4],
        dx = d[2] + slope * d[3],
        dz = d[3] - slope * d[2];
      let best = d[5],
        hit = 0,
        mask = 0;
      for (let p = 528; p < d.length; p += 8) {
        const x = d[p] - d[0],
          z = d[p + 1] - d[1],
          r = d[p + 2];
        const a = x / dx - r / Math.abs(dx),
          b = z / dz - r / Math.abs(dz);
        const enter = Math.max(a, b),
          leave = Math.min(x / dx + r / Math.abs(dx), z / dz + r / Math.abs(dz));
        if (enter > 0.1 && enter < best && enter < leave) {
          best = enter;
          hit = p;
          mask = a > b ? (dx > 0 ? 8 : 2) : dz > 0 ? 1 : 4;
        }
      }
      if (hit) {
        assert.equal(d[hit + 7], 1);
        assert.ok(d[hit + 6] & mask);
      }
    }
  }
  const all = run((d) => d.set([0, 0, 0], 6));
  assert.deepEqual([...all.slice(9, 12)], [0, 0, 4 * 256]);
});
