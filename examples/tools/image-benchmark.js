// Same input in each plane. Time all three engines together to compare SIMD.
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { sceneDefinition as scene } from '../example-image/scene.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { defaults, activityTimer, median, paired } from './trials.js';

const bytes = readFileSync(new URL('../example-image/scene.wasm', import.meta.url));
const timestamp = new Date().toISOString();
const measurements = [];
const { trials, warmup, steps } = defaults;
for (const count of scene.benchmarkCounts) {
  const samples = [[], [], []], activity = [];
  for (let trial = 0; trial < trials; trial++) {
    const stop = activityTimer();
    const engines = [
      scene.createJsBackend(),
      scene.createWasmBackend(await loadWasmModule(bytes)),
      scene.createWasmBackend(await loadWasmModule(bytes)),
    ];
    engines.forEach((engine, k) => engine.initialize({ count, vector: k === 2 }));
    const times = [[], [], []];
    for (let i = 0; i < warmup + steps; i++) {
      const offset = i + trial;
      for (let j = 0; j < 3; j++) {
        const k = (offset + (offset % 2 ? 2 : 1) * j) % 3;
        const start = performance.now();
        engines[k].step();
        const ms = performance.now() - start;
        if (i >= warmup) times[k].push(ms);
      }
    }
    const buffers = engines.map(e => e.buffers.data);
    for (const b of buffers.slice(1)) {
      assert.ok(Buffer.compare(Buffer.from(b.buffer, b.byteOffset, b.byteLength),
        Buffer.from(buffers[0].buffer)) === 0, 'Image mismatch');
    }
    times.forEach((t, k) => samples[k].push(median(t)));
    activity.push(stop());
  }
  const [js, scalar, simd] = samples;
  measurements.push({ count, js, scalar, simd, ms: samples.map(median),
    scalarOverSimd: paired(scalar, simd), activity });
}
console.log(JSON.stringify({ timestamp, node: process.version, trials, warmup, steps, measurements }, null, 2));
