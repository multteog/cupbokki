// Run from the current checkout. The optional third argument selects a
// previous checkout so changes to kernels are included in the comparison.
// Use the same JS harness, input and export checks for both builds.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { cpus, tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { gzipSync } from 'node:zlib';
import { createConfiguration, resolveVariant } from '../../examples/engine/core/backend.js';
import { loadWasmModule } from '../../examples/engine/core/wasm_loader.js';
import { measureGroup } from '../../examples/engine/status/benchmark.js';
import { listBenchmarkNames, loadSceneDefinition, variantNamesOf } from '../../examples/tools/benchmark_runner.js';
import { checkSceneOutputs } from './scene-outputs.mjs';

import { checkRecordLayouts } from './record-layouts.mjs';
import { selectBuild } from '../../examples/tools/select.mjs';
import { trainScene } from './profile.mjs';

const select = process.argv.slice(2).find(x => x.startsWith('--select='));
const args = process.argv.slice(2).filter(x => x !== select);
const pgo = args.includes('--pgo');
const smoke = args.includes('--smoke');
// Compare both optimization levels at the middle gallery workload.
const paired = args.includes('--paired');
if (select && (!paired || !pgo || !select.slice(9))) throw Error('Use --paired --pgo --select=directory');
if (paired && smoke) throw Error('Choose --paired or --smoke');
const [before, after, reference = '.'] = args.filter(arg => arg !== '--smoke' && arg !== '--paired' && arg !== '--pgo');
if (!after) throw Error('Expected reference and current compiler paths');
const profiles = {
  before: [before], after: [after],
  ...(paired ? {} : {shrinkBefore: [before, '--shrink'], shrink: [after, '--shrink']}),
  loopsBefore: [before, '--optimize', '2'], loops: [after, '--optimize', '2'],
  ...(pgo ? {guidedBefore: [before, '--optimize', '2'], guided: [after, '--optimize', '2']} : {}),
  ...(paired ? {} : {
    safeBefore: [before, '--safe', '--optimize', '2'], safe: [after, '--safe', '--optimize', '2'],
  }),
};
const keys = Object.keys(profiles);
const options = paired ? {warmup: 20, steps: 32, trials: 6}
  : smoke ? {warmup: 1, steps: 3, trials: 1} : {warmup: 30, steps: 80, trials: 3};
if (select) mkdirSync(select.slice(9));
const dir = mkdtempSync(join(tmpdir(), 'cupbokki-examples-'));
const modules = [], timings = [];
try {
  for (const name of listBenchmarkNames()) {
    // New examples have no historical source. Compare compilers on the same input.
    const baseline = existsSync(join(reference, 'examples', name, 'scene.bokki')) ? reference : '.';
    const scene = await loadSceneDefinition(name);
    const programs = {}, sizes = {};
    for (const [key, [cli, ...args]] of Object.entries(profiles)) {
      const examples = join(key === 'before' || key.endsWith('Before') ? baseline : '.', 'examples');
      const root = join(examples, name);
      const file = join(root, 'build.json');
      const defaults = existsSync(file) ? JSON.parse(readFileSync(file)).flags : [];
      if (args.includes('--optimize') && defaults.includes('--optimize')) defaults.splice(defaults.indexOf('--optimize'), 2);
      // PGO requires automatic inlining. An explicit size profile already adds --shrink.
      const flags = defaults.filter(flag => flag !== '--shrink' ||
        (!key.startsWith('guided') && !args.includes('--shrink')));
      const output = join(dir, key + '.wasm');
      const input = [join(root, 'scene.bokki'), '--validate',
        '--library', join(examples, 'common'), '--library', join(examples, 'engine'), ...flags];
      if (key.startsWith('guided')) {
        const profile = join(dir, 'counts.json');
        execFileSync(resolve(cli), [...input, '--optimize', '2', '--profile-generate', '--output', output]);
        const counts = await trainScene(scene, readFileSync(output));
        writeFileSync(profile, counts);
        if (key === 'guided' && process.env.CUPBOKKI_BENCH_PROFILES) {
          writeFileSync(join(process.env.CUPBOKKI_BENCH_PROFILES, name + '.json'), counts, {flag:'wx'});
        }
        args.push('--profile-use', profile);
      }
      const report = execFileSync(resolve(cli), [...input, ...args,
        '--opt-report', '--output', output], {encoding: 'utf8'});
      const loops = report.trim().split(/\r?\n/).filter(Boolean).map(line => JSON.parse(line));
      if (key === 'after' && (name === 'example-crowd-2d' || name === 'example-hills-3d')) {
        assert.ok(loops.some(loop => loop.function === 'movement2.advance' && loop.vectorized),
          name + ': expected the position update to use SIMD in the gallery build');
      }
      const bytes = readFileSync(output);
      assert.ok(WebAssembly.validate(bytes));
      programs[key] = bytes;
      sizes[key] = {bytes: bytes.length, gzip: gzipSync(bytes, {level: 9}).length,
        vectorized: loops.filter(x => x.vectorized).length,
        soa: loops.filter(x => x.soa).length, distributed: loops.filter(x => x.distributed).length,
        interchanged: loops.filter(x => x.interchanged).length};
      if (key !== 'before' && !key.endsWith('Before')) {
        sizes[key].unchanged = bytes.equals(programs[key === 'after' ? 'before' : key + 'Before']);
      }
    }
    modules.push({name, sizes});
    if (smoke) await checkRecordLayouts(name, scene, programs);
    for (const variant of variantNamesOf(scene)) {
      const def = resolveVariant(scene, variant);
      const counts = def.benchmarkCounts ?? def.counts;
      for (const count of new Set(paired ? [counts[1]] : smoke ? [counts[0], counts.at(-1)] : [counts[0]])) {
        const config = createConfiguration(def, {count, seed: 1});
        const series = () => Object.fromEntries(keys.map(key => [key, []]));
        const samples = series(), p95 = series(), p99 = series(), memoryBytes = series();
        for (let trial = 0; trial < options.trials; trial++) {
          const start = paired ? 0 : (trial * 3) % keys.length;
          const order = keys.slice(start).concat(keys.slice(0, start));
          if (trial % 2) order.reverse();
          const engines = await Promise.all(order.map(async key =>
            scene.createWasmBackend(await loadWasmModule(programs[key]))));
          try {
            // Warm up very short culling steps past the initial JIT tiers.
            const warmup = paired && name === 'example-culling' ? 600 : options.warmup;
            const times = measureGroup(engines, config, {...options, warmup, trial: paired ? trial : 0,
              deltaSeconds: def.fixedDeltaSeconds ?? 1/60});
            const original = engines[order.indexOf('before')];
            for (const [i, key] of order.entries()) {
              const label = [name, variant, count, key].join('/');
              if (engines[i] !== original) checkSceneOutputs(name, original, engines[i], label);
              samples[key].push(times[i].median);
              p95[key].push(times[i].p95);
              p99[key].push(times[i].p99);
              memoryBytes[key].push(times[i].memoryBytes);
            }
          } finally {
            for (const engine of engines) engine.dispose?.();
          }
        }
        timings.push({name, variant, count, samples, p95, p99, memoryBytes});
      }
    }
    if (select) {
      const candidates = ['after', 'loops', 'guided'].filter((key, i, keys) =>
        !keys.slice(0, i).some(prev => programs[prev].equals(programs[key])));
      const choice = selectBuild(sizes, timings.filter(t => t.name === name), candidates);
      modules.at(-1).choice = choice;
      writeFileSync(join(select.slice(9), name + '.wasm'), programs[choice.selected], {flag:'wx'});
    }
    console.error(name);
  }
  console.log(JSON.stringify({cpu: cpus()[0].model.trim(), node: process.version,
    platform: process.platform, arch: process.arch, ...options, modules, timings}, null, 2));
} finally {
  rmSync(dir, {recursive: true, force: true});
}
