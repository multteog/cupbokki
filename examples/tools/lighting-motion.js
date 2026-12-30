// Timed steps include moving the box and rebuilding the scene.
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { moveBox } from '../engine/lighting/scene.js';
import { sceneDefinition as scene } from '../example-sdfgi/scene.js';
import { defaults, median, paired } from './trials.js';
import assert from 'node:assert/strict';

const bytes = readFileSync(new URL('../example-sdfgi/scene.wasm', import.meta.url));
const samples = [[], []];
const warmup = 50, steps = 200;
for (let trial = 0; trial < defaults.trials; trial++) {
  const engines = [scene.createWasmBackend(await loadWasmModule(bytes)), scene.createJsBackend()];
  for (const backend of engines) {
    backend.initialize({ count: 32, seed: 1 });
    backend.step();
  }
  const times = [[], []];
  for (let i = 0; i < warmup + steps; i++) {
    const x = 12 + 5 * Math.sin(0.21 * i), z = 20 + 2 * Math.cos(0.21 * i);
    for (let j = 0; j < 2; j++) {
      const k = (trial + i + j) % 2;
      const backend = engines[k];
      const start = performance.now();
      const moved = moveBox(backend.buffers.data, 2, x, z);
      backend.step();
      const elapsed = performance.now() - start;
      assert.ok(moved);
      if (i >= warmup) times[k].push(elapsed);
    }
  }
  const [wasm, js] = engines;
  assert.ok(wasm.buffers.data.every((v, i) => Number.isFinite(v) && v === js.buffers.data[i]));
  times.forEach((t, k) => samples[k].push(median(t)));
}
const [wasm, js] = samples;
console.log(JSON.stringify({ node: process.version, warmup, steps, wasm, js,
  wasmMs: median(wasm), jsMs: median(js), ...paired(js, wasm) }, null, 2));
