// Only the current view and controls cross the worker boundary. Each engine
// rebuilds all depth, material and colour buffers from the same immutable mesh.
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as scene } from './scene.js';

let engines, size;
self.onmessage = async ({ data: { count, controls, revision } }) => {
  try {
    if (!engines) {
      const response = await fetch(new URL('scene.wasm', import.meta.url));
      if (!response.ok) throw Error('HTTP ' + response.status);
      const module = await loadWasmModule(await response.arrayBuffer());
      engines = [scene.createJsBackend(), scene.createWasmBackend(module)];
    }
    const warmup = count !== size;
    for (const engine of engines) {
      if (warmup) engine.initialize({ count });
      engine.buffers.data.set(controls);
    }
    // Minimize cold-start effects without delaying later snapshots.
    if (warmup) {
      for (let i = 0; i < 3; i++) {
        for (const engine of engines) engine.step();
      }
    }
    size = count;
    const samples = { js: [], wasm: [] };
    // Balance first/second position within each snapshot, even during a drag.
    for (let round = 0; round < 4; round++) {
      for (const engine of round % 2 ? [engines[1], engines[0]] : engines) {
        const start = performance.now();
        engine.step();
        samples[engine.name].push(performance.now() - start);
      }
    }
    const median = (values) => {
      values.sort((a, b) => a - b);
      return (values[1] + values[2]) / 2;
    };
    self.postMessage({ revision, js: median(samples.js), wasm: median(samples.wasm) });
  } catch (error) {
    self.postMessage({ revision, error: String(error) });
  }
};
