// node examples/tools/mesh-pair.js first.wasm second.wasm [--fixed]
// Both modules must implement the same mesh layout and produce identical grids.
import { readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { cpus } from 'node:os';
import { sceneDefinition as scene, start } from '../example-mesh-voxels/scene.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { activityTimer, median, paired } from './trials.js';

const paths = process.argv.slice(2, 4);
if (paths.length !== 2) throw Error('Supply two mesh modules');
const files = paths.map(path => readFileSync(path));
const fixed = process.argv.includes('--fixed');
const count = scene.counts.at(-1);
const warmup = 12, steps = 50, trials = 8;
const activity = [], samples = [[], []];
for (let trial = 0; trial < trials; trial++) {
  const stop = activityTimer();
  const engines = await Promise.all(files.map(async bytes =>
    scene.createWasmBackend(await loadWasmModule(bytes))));
  for (const engine of engines) {
    engine.initialize({ count, vector: true });
    if (fixed) {
      // Hold the orientation at the midpoint of the measured segment.
      engine.buffers.data[7] = (warmup + steps / 2) * engine.buffers.data[8];
      engine.buffers.data[8] = 0;
    }
  }
  const times = [[], []];
  const [a, b] = engines.map(engine => engine.buffers.data);
  for (let step = 0; step < warmup + steps; step++) {
    for (let j = 0; j < 2; j++) {
      const k = (trial + step + j) % 2;
      const t = performance.now();
      engines[k].step();
      const ms = performance.now() - t;
      if (step >= warmup) times[k].push(ms);
    }
    for (let p = 0; p < start; p++)
      if (a[p] !== b[p]) throw Error('Mismatch at step ' + step + ', word ' + p);
  }
  times.forEach((t, k) => samples[k].push(median(t)));
  activity.push(stop());
}
console.log(JSON.stringify({
  node: process.version, cpu: cpus()[0].model.trim(), fixed, count, warmup, steps, trials,
  sha256: files.map(bytes => createHash('sha256').update(bytes).digest('hex')),
  samples, ms: samples.map(median), ...paired(...samples), activity,
}, null, 2));
