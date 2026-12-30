// CPU motion benchmark. Both paths include scene preparation inside step.
// Run after examples/tools/build.js. Canvas drawing is timed separately.
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { moveBox } from '../engine/lighting/scene.js';
import assert from 'node:assert/strict';

for (const id of ['vxgi', 'svogi', 'sdfgi', 'probe-gi']) {
  const path = new URL('../example-' + id + '/', import.meta.url);
  const { sceneDefinition: scene } = await import(new URL('scene.js', path));
  const wasm = scene.createWasmBackend(await loadWasmModule(readFileSync(new URL('scene.wasm', path))));
  const js = scene.createJsBackend();
  for (const backend of [wasm, js]) {
    backend.initialize({ count: 32, seed: 1 });
    const d = backend.buffers.data;
    backend.step();
    const times = [];
    for (let i = 0; i < 250; i++) {
      const x = 12 + 5 * Math.sin(0.21 * i),
        z = 20 + 2 * Math.cos(0.21 * i);
      const start = performance.now();
      assert.ok(moveBox(d, 2, x, z));
      backend.step();
      const elapsed = performance.now() - start;
      if (i >= 50) times.push(elapsed);
    }
    times.sort((a, b) => a - b);
    console.log(
      id,
      backend.name,
      'median',
      ((times[99] + times[100]) / 2).toFixed(3),
      'p95',
      times[189].toFixed(3),
      'ms',
    );
  }
  assert.ok(wasm.buffers.data.every((v, i) => Number.isFinite(v) && v === js.buffers.data[i]));
}
