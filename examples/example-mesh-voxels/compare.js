import { sceneDefinition as scene, start } from './scene.js';
import { measureThree } from '../engine/status/three_engines.js';

// Non-indexed input: three vertices × three 32-bit coordinates per triangle.
// Payload rate includes transform, grid clear, overlap tests and writes in time.
export const bandwidth = (n, ms) => (36 * n) / (ms * 1e6);

export async function compare(bytes, n, warmup = 12, steps = 50, trial = 0) {
  const options = { count: n, warmup, steps, trial };
  const { times } = await measureThree(scene, bytes, options, ([a, b, c], i) => {
    for (let p = 0; p < start; p++)
      if (a[p] !== b[p] || a[p] !== c[p]) throw Error('Grid mismatch at step ' + i + ', word ' + p);
  });
  return ['JS', 'Wasm', 'Wasm SIMD'].map((name, index) => {
    const samples = times[index];
    samples.sort((a, b) => a - b);
    const ms = (samples[(steps - 1) >> 1] + samples[steps >> 1]) / 2;
    return { name, ms, gbps: bandwidth(n, ms) };
  });
}
