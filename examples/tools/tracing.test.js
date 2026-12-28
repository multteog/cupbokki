import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { BackendSwitcher, createConfiguration } from '../engine/core/backend.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as ray } from '../example-raytracing/scene.js';
import { sceneDefinition as path } from '../example-pathtracing/scene.js';

for (const scene of [ray, path]) {
  test(scene.name + ' preserves accumulated light and RNG across backend switches', async () => {
    const bytes = readFileSync(new URL('../' + scene.name + '/scene.wasm', import.meta.url));
    const wasm = scene.createWasmBackend(await loadWasmModule(bytes));
    const js = scene.createJsBackend();
    const reference = scene.createJsBackend();
    const pair = new BackendSwitcher({ wasm, js }, 'wasm');
    const config = createConfiguration(scene, { count: 9216, seed: 0xffffffff });
    pair.initialize(config);
    reference.initialize(config);
    for (let i = 0; i < 8; i++) {
      if (i === 2 || i === 5) { pair.toggle(); }
      pair.active.step();
      reference.step();
      assert.equal(pair.active.values.samples, i + 1);
      assert.deepEqual(pair.active.buffers.pixels, reference.buffers.pixels);
    }
    const image = pair.active.buffers.pixels;
    assert.ok(image.every(Number.isFinite) && image.some(x => x > 0));
    pair.initialize(config);
    assert.ok(pair.active.buffers.pixels.every(x => x === 0));
  });
}

test('indirect illumination changes the image', () => {
  const images = [ray, path].map(scene => {
    const backend = scene.createJsBackend();
    backend.initialize(createConfiguration(scene, { count: 9216 }));
    backend.step();
    return backend.buffers.pixels;
  });
  assert.ok(images[0].some((x, i) => Math.abs(x - images[1][i]) > 0.1));
});
