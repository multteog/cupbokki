// node examples/tools/benchmark_refit.mjs previous.wasm current.wasm
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createConfiguration, resolveVariant } from '../engine/core/backend.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { loadSceneDefinition } from './benchmark_runner.js';

const files = process.argv.slice(2);
assert.equal(files.length, 2, 'provide previous and current ray casting modules');
const programs = files.map(file => readFileSync(file));
const scene = await loadSceneDefinition('example-raycasting-3d');
const warmup = 24, steps = 80, trials = 5;

function median(values) {
  const sorted = values.toSorted((a, b) => a - b);
  return (sorted[Math.floor((sorted.length - 1) / 2)] + sorted[Math.floor(sorted.length / 2)]) / 2;
}

function summarize(rows) {
  return Object.fromEntries(Object.keys(rows[0]).map(key => [key, median(rows.map(row => row[key]))]));
}

function shareEdge(vertices, a, b) {
  if (a < 0 || b < 0) return false;
  let shared = 0;
  for (let i = a * 9; i < a * 9 + 9; i += 3) {
    for (let j = b * 9; j < b * 9 + 9; j += 3) {
      if (vertices[i] === vertices[j] && vertices[i + 1] === vertices[j + 1] && vertices[i + 2] === vertices[j + 2]) {
        shared++;
        break;
      }
    }
  }
  return shared >= 2;
}

function compare(first, second, differences) {
  assert.deepEqual(first.exportState(), second.exportState());
  const a = first.buffers, b = second.buffers;
  assert.deepEqual(a.vertices, b.vertices);
  for (let i = 0; i < a.pixels.length; i++) {
    const left = a.pixelTriangle[i], right = b.pixelTriangle[i];
    if (left !== right) {
      assert.ok(shareEdge(a.vertices, left, right), 'hit changed across unrelated triangles at pixel ' + i);
      differences.edgeHits++;
    }
    if (a.pixels[i] !== b.pixels[i]) {
      assert.notEqual(left, right, 'color changed on the same triangle at pixel ' + i);
      differences.colors++;
    }
  }
}

// Measure the first build on freshly placed vertices. Module loading, allocation,
// object placement and the first render are outside the timed interval.
async function firstBuilds(config, count) {
  const times = [[], []];
  for (let trial = -2; trial < count; trial++) {
    for (let j = 0; j < 2; j++) {
      const i = (trial + 2 + j) % 2;
      const module = await loadWasmModule(programs[i]);
      const { buildHierarchy } = module.exports;
      module.exports = { ...module.exports, buildHierarchy() {
        const start = performance.now();
        buildHierarchy();
        const elapsed = performance.now() - start;
        if (trial >= 0) times[i].push(elapsed);
      } };
      const engine = scene.createWasmBackend(module);
      engine.initialize(config);
      engine.dispose?.();
    }
  }
  for (const samples of times) assert.equal(samples.length, count);
  return times;
}

async function run(variant) {
  const def = resolveVariant(scene, variant);
  const config = createConfiguration(def, { count: 32400, seed: 1 });
  // Sub-millisecond builds can vary substantially across fresh instances.
  // Retain the paired samples so the spread is visible alongside the median.
  const initialSamples = await firstBuilds(config, variant === 'moving-4k' ? 101 : 11);
  const initial = initialSamples.map(median);
  const results = [[], []];
  const differences = { edgeHits: 0, colors: 0 };
  for (let trial = 0; trial < trials; trial++) {
    const modules = await Promise.all(programs.map(bytes => loadWasmModule(bytes)));
    const sameTopology = typeof modules[0].exports.refitHierarchy === 'function';
    assert.equal(typeof modules[1].exports.refitHierarchy, 'function');
    const engines = modules.map(module => scene.createWasmBackend(module));
    const samples = [[], []];
    for (const engine of engines) engine.initialize(config);
    if (sameTopology) compare(...engines, differences);
    for (let step = -warmup; step < steps; step++) {
      for (let j = 0; j < 2; j++) {
        const i = (trial + step + warmup + j) % 2;
        const engine = engines[i];
        const start = performance.now();
        engine.step(def.fixedDeltaSeconds);
        const total = performance.now() - start;
        if (step < 0) continue;
        const values = engine.values;
        samples[i].push({ build: values['build ms'], trace: values['trace ms'], total, nodes: values['nodes / ray'] });
      }
      if (trial === 0) compare(...engines, differences);
    }
    if (sameTopology) assert.deepEqual(differences, { edgeHits: 0, colors: 0 });
    for (const [i, engine] of engines.entries()) {
      results[i].push(summarize(samples[i]));
      engine.dispose?.();
    }
  }
  return { variant, initial, initialSamples, differences, medians: results.map(summarize), results };
}

const measurements = [];
for (const variant of ['moving-256k', 'moving-64k', 'moving', 'moving-4k', 'still-256k', 'still']) {
  measurements.push(await run(variant));
  console.error(variant, measurements.at(-1).initial, measurements.at(-1).medians);
}
console.log(JSON.stringify({ node: process.version, bytes: programs.map(p => p.length),
  warmup, steps, trials, measurements }, null, 2));
