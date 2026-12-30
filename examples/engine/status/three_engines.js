import { loadWasmModule } from '../core/wasm_loader.js';

// Cycle through all six orders. Each engine goes first twice per cycle.
export function engineOrder(step, position) {
  return (step + (step % 2 ? 2 : 1) * position) % 3;
}

// Keep initialization and output checks outside each timed step. Independent
// Wasm memories let the verifier compare scalar and SIMD state directly.
export async function measureThree(scene, bytes, { count, warmup, steps, trial }, checkStep) {
  const engines = [
    scene.createJsBackend(),
    scene.createWasmBackend(await loadWasmModule(bytes)),
    scene.createWasmBackend(await loadWasmModule(bytes)),
  ];
  engines.forEach((engine, index) => engine.initialize({ count, vector: index === 2 }));
  const times = [[], [], []];
  const buffers = engines.map(engine => engine.buffers.data);
  for (let i = 0; i < warmup + steps; i++) {
    for (let j = 0; j < engines.length; j++) {
      const k = engineOrder(i + trial, j);
      const engine = engines[k];
      const start = performance.now();
      engine.step();
      const ms = performance.now() - start;
      if (i >= warmup) times[k].push(ms);
    }
    checkStep?.(buffers, i);
  }
  return { times, buffers };
}
