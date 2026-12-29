import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import * as segments from '../engine/raycast/segments2.js';
import * as bvh from '../engine/raycast/hierarchy2.js';

const bruteForce = 0, hierarchy = 2;

async function caster(walls) {
  const bytes = readFileSync(new URL('../example-raycasting-2d/scene.wasm', import.meta.url));
  const { exports: api, memory } = await loadWasmModule(bytes);
  const set = segments.createSegmentSet(walls.length);
  const tree = bvh.createHierarchy(walls.length);
  api.allocate(1, 4, walls.length, 12, 12);
  const floats = (address, count) => new Float32Array(memory.buffer, address, count);
  for (const [column, key] of ['startX', 'startY', 'deltaX', 'deltaY'].entries()) {
    const values = walls.map(wall => wall[column]);
    set[key].set(values);
    const getter = 'getSegment' + key[0].toUpperCase() + key.slice(1);
    floats(api[getter](), walls.length).set(values);
  }
  segments.seal(set, walls.length);
  bvh.build(tree, set);
  return (mode, x, y, dx, dy, limit) => {
    api.prepare(walls.length, 1, 12, 12, limit);
    api.setMode(mode);
    floats(api.getLights(), 2).set([x, y]);
    floats(api.getFanX(), 4).set([dx, dx, -dx, -dx]);
    floats(api.getFanY(), 4).set([dy, dy, -dy, -dy]);
    api.castLights();
    const ids = new Int32Array(memory.buffer, api.getHitIdentifier(), 4);
    const distances = floats(api.getHitDistance(), 4);
    for (const i of [0, 1, 2, 3]) {
      const ray = [x, y, i < 2 ? dx : -dx, i < 2 ? dy : -dy, limit];
      const id = segments.closestHit(set, ...ray);
      assert.equal(ids[i], id);
      assert.equal(distances[i], segments.hitDistance());
      if (mode === hierarchy) {
        assert.equal(bvh.closestHit(tree, ...ray), id);
        assert.equal(bvh.hitDistance(), segments.hitDistance());
      }
    }
    return ids[0];
  };
}

test('parallel 2D rays include both slab faces for either sign of zero', async () => {
  // Force an internal split. Every child has the same two parallel faces.
  const positions = [4, 7, 8, 9, 10, 11];
  const vertical = await caster(positions.map(y => [2, y, 2, 0]));
  const horizontal = await caster(positions.map(x => [x, 2, 0, 2]));
  for (const zero of [0, -0]) {
    for (const side of [2, 4]) {
      assert.equal(vertical(hierarchy, side, 2, zero, 1, 3), 0);
      assert.equal(vertical(hierarchy, side, 6, zero, -1, 3), 0);
      assert.equal(horizontal(hierarchy, 2, side, 1, zero, 3), 0);
      assert.equal(horizontal(hierarchy, 6, side, -1, zero, 3), 0);
    }
    assert.equal(vertical(hierarchy, 1, 2, zero, 1, 3), -1);
    assert.equal(vertical(hierarchy, 2, 2, zero, 1, 2), -1);
  }
});

test('SIMD segment ties prefer the lowest ID across lanes and ignore padding', async () => {
  const cast = await caster([8, 4, 9, 7, 4].map(x => [x, 1, 0, 2]));
  assert.equal(cast(bruteForce, 2, 2, 1, 0, 10), 1);
  assert.equal(cast(bruteForce, 2, 2, 1, 0, 2), -1);
  assert.equal(cast(bruteForce, 2, 5, 1, 0, 10), -1);
});
