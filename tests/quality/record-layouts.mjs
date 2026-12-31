import assert from 'node:assert/strict';
import { loadWasmModule } from '../../examples/engine/core/wasm_loader.js';

// Exercise non-gallery sizes and live parameter changes on the same instance.
// Compare the full arena, including scratch space used when switching backends.
export async function checkRecordLayouts(name, scene, programs) {
  if (!['example-neural', 'example-sorting', 'example-voxels'].includes(name)) return;
  for (const key of ['after', 'loops', 'safe', 'shrink', 'guided']) {
    if (!programs[key]) continue;
    const js = scene.createJsBackend();
    const wasm = scene.createWasmBackend(await loadWasmModule(programs[key]));
    function check(config, field, values) {
      for (const engine of [js, wasm]) engine.initialize({ seed: 17, ...config });
      for (const value of values) {
        for (const engine of [js, wasm]) {
          engine.buffers.data[field] = value;
          engine.step();
        }
        assert.deepEqual(wasm.buffers.data, js.buffers.data, [name, key, JSON.stringify(config), value].join('/'));
        if (name === 'example-sorting') {
          const d = wasm.buffers.data;
          assert.deepEqual(d.slice(d[1], d[1] + config.count), d.slice(4, 4 + config.count).sort());
        }
      }
    }
    if (name === 'example-neural') {
      for (const width of [1, 12, 31, 32]) {
        for (const layers of [1, 2]) check({ width, layers, count: 17 }, 1, [0.08, 0, 0.025]);
      }
    } else if (name === 'example-voxels') {
      // A shorter landscape must clear all cells above the first empty slice.
      check({ count: 8192 }, 2, [2, 0.25, 0, 1]);
    } else {
      for (const count of [1, 3, 16, 257]) check({ count, algorithm: 0 }, 0, [1, 0, 1]);
    }
  }
}
