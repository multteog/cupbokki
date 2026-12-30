// Same input in each plane. Time all three engines together to compare SIMD.
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { sceneDefinition as scene } from '../example-image/scene.js';
import { measureThree } from '../engine/status/three_engines.js';
import { defaults, activityTimer, median, paired } from './trials.js';

const bytes = readFileSync(new URL('../example-image/scene.wasm', import.meta.url));
const timestamp = new Date().toISOString();
const measurements = [];
const { trials, warmup, steps } = defaults;
for (const count of scene.benchmarkCounts) {
  const samples = [[], [], []], activity = [];
  for (let trial = 0; trial < trials; trial++) {
    const stop = activityTimer();
    const { times, buffers } = await measureThree(scene, bytes, { count, warmup, steps, trial });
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
