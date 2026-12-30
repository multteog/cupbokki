// Run after build.js. Redirect stdout to save the complete measurement.
import { readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { cpus, release } from 'node:os';
import { bandwidth, compare } from '../example-mesh-voxels/compare.js';
import { sceneDefinition } from '../example-mesh-voxels/scene.js';
import { activityTimer, defaults, median, paired } from './trials.js';

const bytes = readFileSync(new URL('../example-mesh-voxels/scene.wasm', import.meta.url));
const { trials } = defaults;
const warmup = 30, steps = 60;
const measurements = [];
const timestamp = new Date().toISOString();
for (const count of sceneDefinition.counts) {
  const runs = [], activity = [];
  for (let trial = 0; trial < trials; trial++) {
    const stop = activityTimer();
    runs.push(await compare(bytes, count, warmup, steps, trial));
    activity.push(stop());
  }
  const rows = runs[0].map(({ name }, index) => {
    const samples = runs.map(run => run[index].ms);
    const ms = median(samples);
    return { name, ms, gbps: bandwidth(count, ms), samples };
  });
  const scalarOverSimd = paired(rows[1].samples, rows[2].samples);
  measurements.push({ count, rows, scalarOverSimd, activity });
}
console.log(JSON.stringify({
  timestamp, node: process.version, v8: process.versions.v8, flags: process.execArgv,
  platform: process.platform, release: release(), arch: process.arch, cpu: cpus()[0].model.trim(),
  wasmBytes: bytes.length, sha256: createHash('sha256').update(bytes).digest('hex'),
  warmup, steps, trials, measurements,
}, null, 2));
