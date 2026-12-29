import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { Fluid2, initialize, step } from '../engine/fluid/fluid2d.js';

test('fluid neighbor runs match all pairs across grid edges, empty cells and SIMD tails', async () => {
  const bytes = readFileSync(new URL('../example-fluid-2d/scene.wasm', import.meta.url));
  const { exports: wasm } = await loadWasmModule(bytes);
  for (const [width, height, count] of [[1, 1, 31], [1, 7, 13], [8, 1, 11], [6, 9, 5], [5, 4, 49]]) {
    const js = new Fluid2();
    initialize(js, count, width, height);
    js.gravityY = 0;
    js.substeps = js.iterations = 1;
    wasm.initialize(count, width, height);
    wasm.setGravity(0, 0);
    wasm.setSolver(1, 1, 0.05);
    const view = address => new Float32Array(wasm.memory.buffer, address, count);
    // Alternate a single packed cell and a spread of particles on the same scratch storage.
    for (const spread of [true, false, true]) {
      for (let i = 0; i < count; i++) {
        js.positionX[i] = spread ? (1 + (i * 7) % (4 * width - 1)) / 4 : 0.5;
        js.positionY[i] = spread ? (1 + (i * 11) % (4 * height - 1)) / 4 : 0.5;
      }
      js.velocityX.fill(0);
      js.velocityY.fill(0);
      view(wasm.getPositionX()).set(js.positionX.subarray(0, count));
      view(wasm.getPositionY()).set(js.positionY.subarray(0, count));
      view(wasm.getVelocityX()).fill(0);
      view(wasm.getVelocityY()).fill(0);
      let pairs = 0;
      for (let i = 0; i < count; i++) {
        for (let j = 0; j < i; j++) {
          const dx = js.positionX[i] - js.positionX[j];
          const dy = js.positionY[i] - js.positionY[j];
          if (dx * dx + dy * dy < 1) pairs++;
        }
      }
      step(js, 1 / 60);
      wasm.step(1 / 60);
      assert.equal(js.pairCount, pairs);
      assert.equal(wasm.getPairCount(), pairs);
    }
  }
});
