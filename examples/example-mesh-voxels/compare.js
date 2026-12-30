import { sceneDefinition as scene, start } from './scene.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';

// Non-indexed input: three vertices × three 32-bit coordinates per triangle.
// Payload rate includes transform, grid clear, overlap tests and writes in time.
export const bandwidth = (n, ms) => (36 * n) / (ms * 1e6);

export async function compare(bytes, n, warmup = 12, steps = 50, trial = 0) {
  const engines = [
    scene.createJsBackend(),
    scene.createWasmBackend(await loadWasmModule(bytes)),
    scene.createWasmBackend(await loadWasmModule(bytes)),
  ];
  const results = ['JS', 'Wasm', 'Wasm SIMD'].map((name) => ({ name, samples: [] }));
  engines.forEach((b, i) => b.initialize({ count: n, vector: i === 2 }));
  for (let i = 0; i < warmup + steps; i++) {
    for (let j = 0; j < 3; j++) {
      // All six permutations per six steps, including both directions.
      const offset = i + trial;
      const k = (offset + (offset % 2 ? 2 : 1) * j) % 3,
        b = engines[k];
      const t = performance.now();
      b.step();
      const ms = performance.now() - t;
      if (i >= warmup) results[k].samples.push(ms);
    }
    const [a, b, c] = engines.map((e) => e.buffers.data);
    for (let p = 0; p < start; p++)
      if (a[p] !== b[p] || a[p] !== c[p]) throw Error('Grid mismatch at step ' + i + ', word ' + p);
  }
  return results.map(({ name, samples }) => {
    samples.sort((a, b) => a - b);
    const ms = (samples[(steps - 1) >> 1] + samples[steps >> 1]) / 2;
    return { name, ms, gbps: bandwidth(n, ms) };
  });
}
