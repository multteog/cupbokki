import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { Cloth, initialize, step } from '../engine/cloth/cloth.js';
import { writeVertices } from '../engine/cloth/mesh.js';

async function loadCloth() {
  const file = new URL('../example-cloth-3d/scene.wasm', import.meta.url);
  return loadWasmModule(readFileSync(file));
}

test('cloth ground contact moves only free particles in a mixed SIMD group', async () => {
  const { exports: api, memory } = await loadCloth();
  const cloth = new Cloth();
  const side = 9, count = side * side;
  initialize(cloth, side, side, 1, -4, -1, -4);
  api.initialize(side, side - 1, -1);
  const masses = new Float32Array(memory.buffer, api.getInverseMass(), count);
  for (const i of [0, 2, count - 1]) masses[i] = cloth.inverseMass[i] = 0;
  // With no displacement or elapsed time only the ground changes the height.
  cloth.substeps = cloth.iterations = 1;
  api.setControls(1, 1, 0);
  step(cloth, 0);
  api.step(0);
  const heights = new Float32Array(memory.buffer, api.getPositionY(), count);
  for (let i = 0; i < count; i++) {
    const expected = masses[i] === 0 ? -1 : Math.fround(cloth.groundHeight);
    assert.equal(heights[i], expected);
    assert.equal(cloth.positionY[i], expected);
  }
});

test('cloth stretch colors cover only complete quads for every SIMD tail length', async () => {
  const { exports: api, memory } = await loadCloth();
  for (const side of [8, 9, 10, 11]) {
    const count = side * side;
    const cloth = new Cloth();
    initialize(cloth, side, side, 1, 0, 1, 0);
    api.initialize(side, side - 1, 1);
    const y = new Float32Array(memory.buffer, api.getPositionY(), count);
    const colors = new Float32Array(memory.buffer, api.getColors(), count);
    const expected = new Float32Array(count).fill(-1);
    colors.fill(-1);
    for (let i = 0; i < count; i++) y[i] = cloth.positionY[i] = (i % 7) * 0.25;
    writeVertices(cloth, new Float32Array(count * 3), expected, 150);
    api.refreshOutputs();
    assert.deepEqual(colors, expected);
  }
});
