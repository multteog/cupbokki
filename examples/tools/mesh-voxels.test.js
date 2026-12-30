import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { groups, groupFor } from '../engine/core/groups.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as scene, start } from '../example-mesh-voxels/scene.js';
import { compare } from '../example-mesh-voxels/compare.js';

const bytes = readFileSync(new URL('../example-mesh-voxels/scene.wasm', import.meta.url));
test('three implementations agree across rotations including the largest mesh', async () => {
  for (const n of scene.counts) {
    const rows = await compare(bytes, n, 1, 4);
    assert.ok(rows.every((r) => r.ms > 0 && r.gbps > 0));
  }
});

test('rasterization covers a known triangle, rejects empty AABB corners and clears old cells', async () => {
  for (const mode of ['JS', 'Wasm', 'SIMD']) {
    const backend =
      mode === 'JS' ? scene.createJsBackend() : scene.createWasmBackend(await loadWasmModule(bytes));
    const n = scene.counts[0];
    backend.initialize({ count: n, vector: mode === 'SIMD' });
    const d = backend.buffers.data;
    d[8] = 0;
    d[9] = 0;
    // All vertices are in the z=64 slab. The hypotenuse is x+y=3.5 cells.
    const vertices = [8, 8, 8, 104, 8, 8, 8, 104, 8];
    for (let i = 0; i < 9; i++) d.fill(vertices[i], start + i * n, start + (i + 1) * n);
    backend.step();
    assert.equal(d[6], 10);
    const occupied = (x, y) => !!(d[16 + 64 * 512 + (64 + y) * 4 + 2] & (1 << x));
    for (let y = 0; y < 4; y++) for (let x = 0; x < 4; x++) assert.equal(occupied(x, y), x + y <= 3);
    d[2] += 8 * 32;
    backend.step();
    assert.equal(d[6], 10);
    assert.ok(!occupied(0, 0) && occupied(8, 0));
  }
});

test('SIMD matches scalar on clipped, degenerate and boundary-aligned triangles', async () => {
  const n = scene.counts[0];
  const reference = scene.createJsBackend();
  const simd = scene.createWasmBackend(await loadWasmModule(bytes));
  reference.initialize({ count: n });
  simd.initialize({ count: n, vector: true });
  const d = reference.buffers.data;
  let seed = 17;
  const random = () => (seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) >>> 16;
  for (let i = 0; i < n; i++) {
    for (let axis = 0; axis < 3; axis++) {
      const base = (random() % 133) * 32 - 2112;
      const offset = start + i + axis * n;
      d[offset] = base;
      d[offset + 3 * n] = base + (random() % 161) - 80;
      d[offset + 6 * n] = i % 7 === 0 ? base : base + (random() % 161) - 80;
    }
  }
  // Four lanes share a word, including bit 31 and its neighbor across the boundary.
  for (let i = 0; i < 4; i++) {
    for (let vertex = 0; vertex < 3; vertex++) {
      const offset = start + i + vertex * 3 * n;
      d[offset] = 32 * 32 - 3 + i + vertex;
      d[offset + n] = 0;
      d[offset + 2 * n] = 0;
    }
  }
  simd.buffers.data.set(d);
  for (const [angle, tilt, x] of [[0, 0, 2048], [1024, 1890, 32], [6000, 4096, 4050]]) {
    for (const backend of [reference, simd]) {
      backend.buffers.data.set([angle, 0, tilt], 7);
      backend.buffers.data[2] = x;
      backend.step();
    }
    assert.equal(simd.buffers.data[6], d[6]);
    assert.deepEqual(simd.buffers.data.subarray(16, start), d.subarray(16, start));
  }
});

test('each runnable scene belongs to exactly one gallery item', () => {
  const entries = JSON.parse(readFileSync(new URL('../examples.json', import.meta.url)));
  const grouped = groups.flatMap((g) => g.names);
  assert.equal(new Set(grouped).size, grouped.length);
  for (const name of grouped)
    assert.ok(
      entries.some((e) => e.name === name && e.hasPage),
      name,
    );
  assert.equal(new Set(entries.map((e) => groupFor(e.name) ?? e.name)).size, 22);
});
