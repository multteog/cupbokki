// Only the current view and controls cross the worker boundary. Each engine
// rebuilds all depth, material and colour buffers from the same immutable mesh.
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as scene } from './scene.js';

let engines,
  size,
  reverse = false;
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
      if (warmup) engine.step();
    }
    size = count;
    const samples = { js: [], wasm: [] };
    for (let round = 0; round < 3; round++) {
      reverse = !reverse;
      for (const engine of reverse ? [engines[1], engines[0]] : engines) {
        const start = performance.now();
        engine.step();
        samples[engine.name].push(performance.now() - start);
      }
    }
    const median = (values) => values.sort((a, b) => a - b)[1];
    self.postMessage({ revision, js: median(samples.js), wasm: median(samples.wasm) });
  } catch (error) {
    self.postMessage({ revision, error: String(error) });
  }
};
