import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import * as body2 from '../engine/physics/body2d.js';
import * as body3 from '../engine/physics/body3d.js';
import { findPairs as pairs2 } from '../engine/physics/broadphase2d.js';
import { findPairs as pairs3 } from '../engine/physics/broadphase3d.js';
import { collidePairs } from '../engine/physics/narrowphase3d.js';

for (const dim of [2, 3]) {
  test(dim + 'D proxies keep stable cell order and never emit a partial body', () => {
    const world = dim === 2 ? body2.create(3, 0, 0, 1, 2, 2) : body3.create(3, 0, 0, 0, 1, 2, 2, 2);
    const findPairs = dim === 2 ? pairs2 : pairs3;
    const { grid, cells, inverseMass, pairs, slotBody } = world;
    world.count = 3;
    inverseMass[1] = 1;
    const range = dim === 2 ? [0, 0, 1, 1] : [0, 0, 0, 0, 1, 1, 1, 0];
    for (let i = 0; i < 3; i++) cells.set(range, i * range.length);
    findPairs(world);
    assert.equal(world.proxyCount, 3 * grid.cellCount);
    assert.equal(grid.itemCount, world.proxyCount);
    for (let cell = 0; cell < grid.cellCount; cell++) {
      const start = grid.cellStart[cell];
      assert.equal(start, 3 * cell);
      assert.deepEqual([...slotBody.subarray(start, start + 3)], [0, 1, 2]);
      for (let i = 0; i < 3; i++) {
        const proxy = grid.cellItems[start + i];
        assert.equal(grid.itemCell[proxy], cell);
        assert.equal(world.proxyBody[proxy], i);
      }
    }
    assert.deepEqual([...pairs.subarray(0, 2 * world.pairCount)], [0, 1, 1, 2]);
    world.proxyCapacity = grid.cellCount * 3 - 1;
    findPairs(world);
    assert.equal(grid.itemCount, grid.cellCount * 2);
    assert.equal(world.pairCount, 1);
    world.count = 0;
    findPairs(world);
    assert.equal(world.pairCount, 0);
    assert.ok(grid.cellStart.every(x => x === 0));
  });
}

test('box contacts match the scalar reference for parallel, tilted and separated boxes', async () => {
  const bytes = readFileSync(new URL('../example-physics-3d/scene.wasm', import.meta.url));
  const { exports: wasm } = await loadWasmModule(bytes);
  const config = [2, -4, -4, -4, 1, 8, 8, 8];
  const world = body3.create(...config);
  world.count = 2;
  world.shapeKind.fill(body3.SHAPE_BOX);
  world.density.fill(1);
  world.quaternionW[0] = 1;
  world.halfExtentX.set([1, 0.8]);
  world.halfExtentY.set([0.6, 0.45]);
  world.halfExtentZ.set([0.4, 0.65]);
  body3.refreshMassProperties(world);
  wasm.initialize(...config);
  wasm.setGravity(0);
  const fields = body3.STATE_BUFFER_NAMES.map((name, i) =>
    new world[name].constructor(wasm.memory.buffer, wasm.bufferAddress(i), 2));
  const counts = new Set();
  for (let i = 0; i < 128; i++) {
    const angle = i * 0.073;
    const s = Math.sin(angle) / Math.sqrt(14);
    world.quaternionX[1] = s;
    world.quaternionY[1] = 2 * s;
    world.quaternionZ[1] = 3 * s;
    world.quaternionW[1] = Math.cos(angle);
    world.positionX[1] = Math.cos(i * 0.41) * 1.5;
    world.positionY[1] = Math.sin(i * 0.73) * 1.2;
    world.positionZ[1] = Math.sin(i * 0.51) * 1.3;
    body3.refreshTransforms(world);
    pairs3(world);
    world.contactCount = 0;
    collidePairs(world);
    counts.add(world.contactCount);
    fields.forEach((view, k) => view.set(world[body3.STATE_BUFFER_NAMES[k]].subarray(0, 2)));
    wasm.finishSetup(2);
    wasm.step(1 / 60);
    assert.equal(wasm.getPairCount(), world.pairCount, 'pair ' + i);
    assert.equal(wasm.getContactCount(), world.contactCount, 'contacts ' + i);
  }
  for (const count of [0, 1, 4]) assert.ok(counts.has(count));
});
