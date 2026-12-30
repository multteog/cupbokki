// Reproduce the README measurements with the same timing code as the example pages.
import { readFileSync } from 'node:fs';
import { cpus, release } from 'node:os';
import { join } from 'node:path';
import { loadSceneDefinition } from './benchmark_runner.js';
import { examplesFolder } from './paths.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { runBenchmark } from '../engine/status/benchmark.js';
import { defaults, median, activityTimer } from './trials.js';

const workloads = [
  ['fluid-2d', 16000],
  ['cloth-3d', 16384],
  ['physics-3d', 4000],
  ['crowd-2d', 20000, 'crossing-4'],
];
const options = { seed: 1, warmup: 50, steps: 200 };
const measurements = [];
const timestamp = new Date().toISOString();
for (const [scene, count, variant] of workloads) {
  const name = 'example-' + scene;
  const definition = await loadSceneDefinition(name);
  const bytes = readFileSync(join(examplesFolder, name, definition.wasmFile ?? 'scene.wasm'));
  const samples = [], activity = [];
  let result;
  for (let trial = 0; trial < defaults.trials; trial++) {
    const stop = activityTimer();
    const backend = definition.createWasmBackend(await loadWasmModule(bytes));
    try {
      result = await runBenchmark(definition, { wasm: backend }, { ...options, counts: [count], variant });
      const row = result.measurements[0];
      if (row.count !== count || row.wasm?.steps !== options.steps) {
        throw new Error('Unexpected workload for ' + name);
      }
      samples.push({ median: row.wasm.median, p95: row.wasm.p95 });
      activity.push(stop());
    } finally {
      backend.dispose();
    }
  }
  measurements.push({
    scene, variant: result.variant, count, unit: result.entityLabel, bytes: bytes.length,
    configuration: result.configuration, deltaSeconds: result.deltaSeconds, samples, activity,
    milliseconds: { median: median(samples.map(r => r.median)), p95: median(samples.map(r => r.p95)) },
  });
}
console.log(JSON.stringify({
  system: [process.platform, release(), process.arch].join(' '), cpu: cpus()[0].model.trim(),
  node: process.version, v8: process.versions.v8, ...options, trials: defaults.trials, timestamp, measurements,
}, null, 2));
