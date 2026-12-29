import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as scene } from '../example-rasterizer/scene.js';

test('rasterizer keeps light and camera depth independent during orbit and relighting', async () => {
  const bytes = readFileSync(new URL('../example-rasterizer/scene.wasm', import.meta.url));
  const wasm = scene.createWasmBackend(await loadWasmModule(bytes));
  const js = scene.createJsBackend();
  const count = 128 * 128;
  for (const backend of [js, wasm]) backend.initialize({ count, seed: 1 });
  const data = wasm.buffers.data;
  const triangles = data.slice(32 + 5 * count);

  function render(yaw, pitch, light) {
    for (const backend of [js, wasm]) {
      backend.buffers.data.set([Math.sin(yaw), Math.cos(yaw), Math.sin(pitch),
        Math.cos(pitch), Math.sin(light), Math.cos(light)], 1);
      backend.step();
    }
    const reference = js.buffers.data;
    assert.equal(data.findIndex((x, i) => !Number.isFinite(x) || x !== reference[i]), -1);
    assert.ok(triangles.every((x, i) => x === data[32 + 5 * count + i]));
    return {
      shadow: data.slice(32, 32 + count),
      depth: data.slice(32 + count, 32 + 2 * count),
      rgb: data.slice(32 + 2 * count, 32 + 5 * count),
    };
  }

  const first = render(0, 0.1, 0);
  const orbit = render(-2.3, 1.4, 0);
  assert.ok(orbit.shadow.every((x, i) => x === first.shadow[i]));
  assert.ok(orbit.depth.some((depth, i) => depth !== first.depth[i]));
  const relit = render(-2.3, 1.4, 1.8);
  assert.ok(relit.depth.every((x, i) => x === orbit.depth[i]));
  assert.ok(relit.shadow.some((depth, i) => depth !== orbit.shadow[i]));
  assert.ok(relit.rgb.some((value, i) => value !== orbit.rgb[i]));
  const restored = render(0, 0.1, 0);
  for (const key of ['shadow', 'depth', 'rgb']) {
    assert.ok(restored[key].every((x, i) => x === first[key][i]), key);
  }
});
