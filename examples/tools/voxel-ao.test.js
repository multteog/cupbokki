import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as scene, fixed, live, output, setLight } from '../example-voxel-ao/scene.js';

const binary = readFileSync(new URL('../example-voxel-ao/scene.wasm', import.meta.url));
const bytes = d => Buffer.from(d.buffer, d.byteOffset, d.byteLength);

for (const count of scene.counts) {
  test('voxel AO and direct visibility at ' + count + ' directions', async () => {
    const js = scene.createJsBackend();
    const wasm = scene.createWasmBackend(await loadWasmModule(binary));
    for (const engine of [js, wasm]) engine.initialize({count});
    const data = js.buffers.data;
    const staticGrid = data.slice(fixed, live);
    const compare = () => {
      js.step();
      wasm.step();
      assert.ok(bytes(data).equals(bytes(wasm.buffers.data)));
      assert.ok(bytes(staticGrid).equals(bytes(data.subarray(fixed, live))));
      return data.slice(output, output + data[0] * 2);
    };
    const initial = compare();
    // The floor directly under the moving sphere sees less sky than a corner.
    const floor = 2 * (Math.round(51 * 86 / 70) * 87 + Math.round(19 * 86 / 70));
    assert.ok(initial[floor] < initial[0]);
    for (const engine of [js, wasm]) engine.buffers.data.set([59 * 16 + 3, 74 * 16, 0], 2);
    const moved = compare();
    assert.ok(moved[floor] > initial[floor]);
    assert.ok(moved.some((value, i) => i % 2 && value !== initial[i]));
    for (const engine of [js, wasm]) setLight(engine.buffers.data, count, 25);
    const relit = compare();
    assert.ok(relit.every((value, i) => i % 2 || value === moved[i]));
    assert.ok(relit.some((value, i) => i % 2 && value !== moved[i]));
  });
}
