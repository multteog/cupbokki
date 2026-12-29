// Compare two builds of the same scenes. Neither backend is JavaScript.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { cpus } from 'node:os';
import { join } from 'node:path';
import { createConfiguration, resolveVariant } from '../engine/core/backend.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { measureGroup } from '../engine/status/benchmark.js';
import { listBenchmarkNames, loadSceneDefinition, variantNamesOf } from './benchmark_runner.js';
import { examplesFolder } from './paths.js';

const baseline = process.argv[2];
if (!baseline) throw new Error('Usage: node examples/tools/compare.mjs <baseline-folder>');
const warmup = 50;
const steps = 200;
const rows = [];
const selected = process.argv.slice(3);
for (const name of listBenchmarkNames()) {
  if (selected.length && !selected.includes(name)) continue;
  const scene = await loadSceneDefinition(name);
  const before = readFileSync(join(baseline, name + '.wasm'));
  const after = readFileSync(join(examplesFolder, name, scene.wasmFile ?? 'scene.wasm'));
  for (const variant of variantNamesOf(scene)) {
    const definition = resolveVariant(scene, variant);
    const count = (definition.benchmarkCounts ?? definition.counts)[0];
    const configuration = createConfiguration(definition, { count, seed: 1 });
    const engines = await Promise.all([before, after].map(async bytes =>
      scene.createWasmBackend(await loadWasmModule(bytes))));
    const [a, b] = measureGroup(engines, configuration, {
      warmup, steps, deltaSeconds: definition.fixedDeltaSeconds ?? 1 / 60,
    });
    assert.deepStrictEqual(engines[0].exportState(), engines[1].exportState(), name + '/' + variant);
    for (const engine of engines) engine.dispose?.();
    rows.push({ name, variant, count: configuration.count, identical: before.equals(after),
      beforeBytes: before.length, afterBytes: after.length,
      beforeMs: a.median, afterMs: b.median, ratio: a.median / b.median });
    console.error(name, variant, (a.median / b.median).toFixed(3));
  }
}
assert.ok(rows.length, 'No examples selected');
console.log(JSON.stringify({ node: process.version, platform: process.platform, arch: process.arch,
  cpu: cpus()[0].model.trim(), warmup, steps, rows }, null, 2));
