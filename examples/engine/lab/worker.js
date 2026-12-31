// Benchmark away from the UI thread, especially for the 4K filter workload.
import { createSceneBackends } from '../core/backend.js';
import { loadWasmModule } from '../core/wasm_loader.js';
import { runBenchmark } from '../status/benchmark.js';

self.onmessage = async ({ data: { sceneUrl, options } }) => {
  try {
    const { sceneDefinition } = await import(sceneUrl);
    let wasmBytes = 0;
    const { backends, errors } = await createSceneBackends(sceneDefinition, async () => {
      const response = await fetch(new URL('scene.wasm', sceneUrl));
      if (!response.ok) throw new Error('HTTP ' + response.status);
      const bytes = await response.arrayBuffer();
      wasmBytes = bytes.byteLength;
      return loadWasmModule(bytes);
    });
    // Limit the default interactive wait on costly image and lighting passes. Explicit URL options always win.
    if (sceneDefinition.name === 'example-image' || sceneDefinition.name === 'example-rasterizer') {
      options.steps ??= 12;
      options.warmup ??= 3;
    }
    const result = await runBenchmark(sceneDefinition, backends, options, (message, sample) =>
      self.postMessage({ message, sample }),
    );
    result.wasmBytes = wasmBytes;
    self.postMessage({ result, errors });
  } catch (error) {
    self.postMessage({ failure: String(error) });
  }
};
