// Run from the repository root with two standalone compilers. Both see
// exactly the same scenes and library files, including the per-scene flags.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { cpus, tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { gzipSync } from 'node:zlib';
import { createConfiguration, resolveVariant } from '../../examples/engine/core/backend.js';
import { loadWasmModule } from '../../examples/engine/core/wasm_loader.js';
import { measureGroup } from '../../examples/engine/status/benchmark.js';
import { listBenchmarkNames, loadSceneDefinition, variantNamesOf } from '../../examples/tools/benchmark_runner.js';

const [before, after, mode] = process.argv.slice(2);
if (!after) throw Error('Expected reference and current compiler paths');
const smoke = mode === '--smoke';
const profiles = {
  before: [before], after: [after], shrink: [after, '--shrink'],
  loopsBefore: [before, '--optimize', '2'], loops: [after, '--optimize', '2'],
  safeBefore: [before, '--safe', '--optimize', '2'], safe: [after, '--safe', '--optimize', '2'],
};
const keys = Object.keys(profiles);
const options = smoke ? {warmup: 1, steps: 3, trials: 1} : {warmup: 30, steps: 80, trials: 3};
const dir = mkdtempSync(join(tmpdir(), 'cupbokki-examples-'));
const modules = [], timings = [];
try {
  for (const name of listBenchmarkNames()) {
    const root = join('examples', name);
    const file = join(root, 'build.json');
    const flags = existsSync(file) ? JSON.parse(readFileSync(file)).flags : [];
    const programs = {}, sizes = {};
    for (const [key, [cli, ...args]] of Object.entries(profiles)) {
      const output = join(dir, key + '.wasm');
      const report = execFileSync(resolve(cli), [join(root, 'scene.bokki'), '--validate',
        '--library', 'examples/common', '--library', 'examples/engine', ...flags, ...args,
        '--opt-report', '--output', output], {encoding: 'utf8'});
      const loops = report.trim().split(/\r?\n/).filter(Boolean).map(line => JSON.parse(line));
      const bytes = readFileSync(output);
      assert.ok(WebAssembly.validate(bytes));
      programs[key] = bytes;
      sizes[key] = {bytes: bytes.length, gzip: gzipSync(bytes, {level: 9}).length,
        vectorized: loops.filter(x => x.vectorized).length};
    }
    modules.push({name, sizes});
    const scene = await loadSceneDefinition(name);
    for (const variant of variantNamesOf(scene)) {
      const def = resolveVariant(scene, variant);
      const counts = def.benchmarkCounts ?? def.counts;
      for (const count of new Set(smoke ? [counts[0], counts.at(-1)] : [counts[0]])) {
        const config = createConfiguration(def, {count, seed: 1});
        const samples = Object.fromEntries(keys.map(key => [key, []]));
        for (let trial = 0; trial < options.trials; trial++) {
          const order = keys.slice(trial*2).concat(keys.slice(0, trial*2));
          const engines = await Promise.all(order.map(async key =>
            scene.createWasmBackend(await loadWasmModule(programs[key]))));
          try {
            const times = measureGroup(engines, config, {...options, deltaSeconds: def.fixedDeltaSeconds ?? 1/60});
            const reference = engines[order.indexOf('before')].exportState();
            for (const [i, key] of order.entries()) {
              assert.deepStrictEqual(engines[i].exportState(), reference, [name, variant, count, key].join('/'));
              samples[key].push(times[i].median);
            }
          } finally {
            for (const engine of engines) engine.dispose?.();
          }
        }
        timings.push({name, variant, count, samples});
      }
    }
    console.error(name);
  }
  console.log(JSON.stringify({cpu: cpus()[0].model.trim(), node: process.version,
    platform: process.platform, arch: process.arch, ...options, modules, timings}, null, 2));
} finally {
  rmSync(dir, {recursive: true, force: true});
}
