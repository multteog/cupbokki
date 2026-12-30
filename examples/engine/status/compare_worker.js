import { createSceneBackends } from '../core/backend.js';
import { loadWasmModule } from '../core/wasm_loader.js';
import { pairedSteps } from './paired.js';

self.onmessage = async ({ data: { sceneUrl, wasmUrl, config, dt } }) => {
  try {
    const { sceneDefinition } = await import(sceneUrl);
    const { backends, errors } = await createSceneBackends(sceneDefinition, () => loadWasmModule(wasmUrl));
    if (errors.wasm || errors.js) throw new Error(errors.wasm || errors.js);
    self.postMessage(pairedSteps(backends, config, dt));
  } catch (error) {
    self.postMessage({ failed: String(error) });
  }
};
