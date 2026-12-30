import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createConfiguration, resolveVariant } from '../engine/core/backend.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { build, createHierarchy, refit, NODE_WORDS } from '../engine/raycast/hierarchy3.js';
import { setLookAt } from '../engine/raycast/camera_rays.js';
import { createTracer, render } from '../engine/raycast/tracer.js';
import { sceneDefinition as scene } from '../example-raycasting-3d/scene.js';

test('packed leaf planes keep SIMD padding across stride boundaries', () => {
  for (const count of [0, 1, 27, 28, 29, 31, 32, 63, 64, 92, 93, 4096]) {
    const {packedStride, packed} = createHierarchy(count);
    assert.equal(packedStride % 64, 32);
    assert.ok(packedStride >= count + 4 && packedStride < count + 68);
    assert.equal(packed.length, 9 * packedStride);
  }
});

test('refit preserves slots, updates packed edges and encloses every leaf exactly', () => {
  for (const count of [0, 1, 4, 5, 117]) {
    const h = createHierarchy(count);
    const { vertices, order, nodes, nodeWords, packed, packedStride } = h;
    for (let i = 0; i < count * 9; i++) vertices[i] = Math.sin(i);
    build(h, count);
    const original = order.slice();
    const prefix = Math.floor(count / 3);
    for (const [scale, fixed] of [[50, prefix], [1, count], [0, prefix], [-2, 0], [3, Math.max(0, count - 1)]]) {
      for (let i = fixed * 9; i < count * 9; i++) vertices[i] = scale * Math.cos(i);
      refit(h, fixed);
      assert.deepEqual(order, original);
      for (let slot = 0; slot < count; slot++) {
        const v = order[slot] * 9;
        for (let j = 0; j < 9; j++) {
          const expected = vertices[v + j] - (j < 3 ? 0 : vertices[v + j % 3]);
          assert.equal(packed[j * packedStride + slot], Math.fround(expected));
        }
      }
      function check(child) {
        if (child < 0) {
          const first = ~child >>> 3;
          return Array.from(order.slice(first, first + (~child & 7)));
        }
        const offset = child * NODE_WORDS;
        const subtree = [0, 1].flatMap(side => {
          const ids = check(nodeWords[offset + 12 + side]);
          for (let axis = 0; axis < 3; axis++) {
            const coords = ids.flatMap(id => [0, 3, 6].map(k => vertices[id * 9 + k + axis]));
            const box = offset + axis * 4 + side;
            assert.ok(nodes[box] === Math.min(...coords));
            assert.ok(nodes[box + 2] === Math.max(...coords));
          }
          return ids;
        });
        assert.equal(nodeWords[offset + 14], Math.max(...subtree));
        return subtree;
      }
      if (count > 4) assert.deepEqual(check(0), Array.from(order.slice(0, count)));
    }
  }
});

test('an unaligned row returns original triangle IDs and clears misses after refit', () => {
  const h = createHierarchy(5);
  const tracer = createTracer(7, 1);
  const colors = new Uint32Array(5).fill(0xffffff);
  setLookAt(tracer.camera, 0, 0, 1, 0, 0, 0, 0.5, 7, 1);
  for (let i = 0; i < 5; i++) {
    const x = 2 - i;
    h.vertices.set([x - 0.4, -1, 0, x + 0.4, -1, 0, x, 1, 0], i * 9);
  }
  build(h, 5);
  assert.ok(h.order.subarray(0, 5).some((id, i) => id !== i));
  render(tracer, h, colors);
  assert.deepEqual([...tracer.pixelTriangle], [-1, 4, 3, 2, 1, 0, -1]);
  for (let i = 0; i < 9; i += 3) h.vertices[i] += 1;
  refit(h, 0);
  render(tracer, h, colors);
  assert.deepEqual([...tracer.pixelTriangle], [-1, 4, 3, 2, 1, -1, 0]);
});

test('moving ray caster keeps topology through time jumps and restores the exact frame', async () => {
  const bytes = readFileSync(new URL('../example-raycasting-3d/scene.wasm', import.meta.url));
  const module = await loadWasmModule(bytes);
  assert.equal(typeof module.exports.refitHierarchy, 'function');
  const wasm = scene.createWasmBackend(module);
  const js = scene.createJsBackend();
  for (const variant of ['moving-4k', 'moving-64k', 'still']) {
    const config = createConfiguration(resolveVariant(scene, variant), { count: 14400, seed: 7 });
    for (const e of [js, wasm]) e.initialize(config);
    const nodes = module.exports.getNodeCount();
    for (const delta of [1 / 60, 1, 10, 60, 300]) {
      for (const e of [js, wasm]) e.step(delta);
      assert.equal(module.exports.getNodeCount(), nodes);
      const result = scene.agreement.compare(js, wasm);
      assert.ok(result.passed, JSON.stringify(result));
    }
    for (const e of [js, wasm]) {
      const state = e.exportState();
      const pixels = e.buffers.pixels.slice();
      const hits = e.buffers.pixelTriangle.slice();
      e.step(2);
      e.importState(state);
      assert.deepEqual(e.buffers.pixels, pixels);
      assert.deepEqual(e.buffers.pixelTriangle, hits);
    }
  }
});
