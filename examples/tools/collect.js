// collect.js: measures every example in every variant it declares, one after the
// other, and writes examples/results.json — the numbers examples/index.html shows.
// It runs the same Node benchmark as bench.js (benchmark_runner.js → engine/status/
// benchmark.js), with matched repeats and alternating execution order.
//
//   node examples/tools/collect.js                      everything → examples/results.json
//   node examples/tools/collect.js crowd raycasting     examples whose name contains a word
//   node examples/tools/collect.js --trials 5 --steps 30 --warmup 18 --output file.json
//   node examples/tools/collect.js --merge              keep the entries of examples that are not measured now
//
// Nothing else heavy should run at the same time: the script looks at the processor
// load before it starts and prints a warning when the machine is busy; the measured
// share is written into the file as well. The exit code is 1 when an agreement check
// failed or a backend was missing.

import { createHash } from 'node:crypto';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { cpus, platform, release, totalmem } from 'node:os';
import { join } from 'node:path';
import { benchmarkExample, describeResult, listBenchmarkNames, loadSceneDefinition, variantNamesOf } from './benchmark_runner.js';
import { examplesFolder } from './paths.js';
import { defaults, combine, activityTimer } from './trials.js';
const LOAD_SAMPLE_MILLISECONDS = 1000;
const BUSY_SHARE_WARNING = 0.12;

// Wait before a trial, never select or discard timings based on the result.
// A bounded wait keeps busy hosts usable and leaves an explicit warning.
async function waitForIdle() {
  for (let attempt = 1; ; attempt++) {
    const share = await measureBusyShare(350);
    if (share <= BUSY_SHARE_WARNING || attempt === 30) {
      if (share > BUSY_SHARE_WARNING) console.warn('High load before trial:', share);
      return { before: Number(share.toFixed(3)), attempts: attempt };
    }
  }
}

/**
 * @param {string[]} parameters
 * @returns {{ filters: string[], trials: number, steps: number, warmup: number, outputPath: string, merge: boolean }}
 */
function parseParameters(parameters) {
  const options = { filters: [], ...defaults, outputPath: join(examplesFolder, 'results.json'), merge: false };
  for (let index = 0; index < parameters.length; index += 1) {
    const parameter = parameters[index];
    if (parameter === '--trials') {
      options.trials = Number(parameters[index += 1]);
    } else if (parameter === '--steps') {
      options.steps = Number(parameters[index += 1]);
    } else if (parameter === '--warmup') {
      options.warmup = Number(parameters[index += 1]);
    } else if (parameter === '--output') {
      options.outputPath = parameters[index += 1];
    } else if (parameter === '--merge') {
      options.merge = true;
    } else if (parameter.startsWith('--')) {
      console.error(`unknown option ${parameter}`);
      process.exit(2);
    } else {
      options.filters.push(parameter);
    }
  }
  for (const key of ['steps', 'warmup', 'trials']) {
    if (!Number.isSafeInteger(options[key]) || options[key] < (key === 'warmup' ? 0 : 1))
      throw Error('Invalid --' + key);
  }
  return options;
}

/**
 * Measures how busy the processors are: the share of time all cores together did
 * not spend idle during a short pause.
 *
 * @param {number} milliseconds how long to watch
 * @returns {Promise<number>} 0 (idle) … 1 (every core busy)
 */
async function measureBusyShare(milliseconds) {
  const read = () => cpus().reduce((sum, processor) => {
    const times = processor.times;
    return { idle: sum.idle + times.idle, total: sum.total + times.user + times.nice + times.sys + times.idle + times.irq };
  }, { idle: 0, total: 0 });
  const before = read();
  await new Promise((resolvePromise) => setTimeout(resolvePromise, milliseconds));
  const after = read();
  const total = after.total - before.total;
  return total > 0 ? 1 - (after.idle - before.idle) / total : 0;
}

/**
 * Reduces a benchmark result to what results.json keeps.
 *
 * @param {any} result from runBenchmark
 * @param {string} variantLabel
 * @param {number} wasmBytes size of scene.wasm
 * @returns {Record<string, any>}
 */
function summarizeResult(result, variantLabel, wasmBytes) {
  const summarize = (measurement) => (measurement
    ? { median: measurement.median, mean: measurement.mean, p95: measurement.p95,
        p99: measurement.p99, unitsPerSecond: measurement.unitsPerSecond, memoryBytes: measurement.memoryBytes } : null);
  return {
    example: result.example,
    title: result.title,
    variant: result.variant,
    variantLabel,
    entityLabel: result.entityLabel,
    configuration: result.configuration,
    wasmBytes,
    steps: result.steps,
    batchSteps: result.batchSteps,
    warmup: result.warmup,
    counts: result.measurements.map((row) => ({
      count: row.count,
      wasm: summarize(row.wasm),
      js: summarize(row.js),
      ratio: row.speedup ?? null,
      ratioOfMeans: row.speedupOfMeans ?? null,
    })),
    agreement: result.agreement
      ? { passed: result.agreement.passed, count: result.agreement.count, steps: result.agreement.steps }
      : null,
  };
}

async function main() {
  const options = parseParameters(process.argv.slice(2));
  const names = listBenchmarkNames(options.filters);
  if (names.length === 0) {
    console.error('no example with a scene.js matches');
    process.exit(2);
  }

  const busyShare = await measureBusyShare(LOAD_SAMPLE_MILLISECONDS);
  if (busyShare > BUSY_SHARE_WARNING) {
    console.warn(`WARNING: the machine is busy (${(busyShare * 100).toFixed(0)} % of all cores in use before the first measurement).`);
    console.warn('         Check trial ranges and repeat under low load before drawing conclusions.');
  } else {
    console.log(`machine is quiet (${(busyShare * 100).toFixed(0)} % of all cores in use)`);
  }

  const entries = [];
  let failed = false;
  const started = Date.now();
  for (const name of names) {
    const definition = await loadSceneDefinition(name);
    for (const variant of variantNamesOf(definition)) {
      const trials = [], activity = [];
      const timestamp = new Date().toISOString();
      const bytes = readFileSync(join(examplesFolder, name, definition.wasmFile ?? 'scene.wasm'));
      // Prime JIT compilation on a throwaway instance. Reset all measured
      // scenes so warm-up never shifts the measured animation window.
      const primeSteps = name === 'example-culling' ? 600 : 30;
      const firstCount = (definition.benchmarkCounts ?? definition.counts)[0];
      await benchmarkExample(name, {
        variant, counts: [firstCount], trial: 0, seed: 1, agreement: false, warmup: 0, steps: primeSteps,
      });
      for (let trial = 0; trial < options.trials; trial++) {
        const idle = await waitForIdle();
        const stop = activityTimer();
        let outcome;
        try {
          outcome = await benchmarkExample(name, { variant, trial, seed: 1, steps: options.steps, warmup: options.warmup });
        } catch (error) {
          console.error(`${name} [${variant}]: ${error.message}`);
          failed = true;
          continue;
        }
        for (const [backendName, message] of Object.entries(outcome.errors)) {
          console.error(`${name}: backend ${backendName} is not available: ${message}`);
          failed = true;
        }
        activity.push({ ...idle, ...stop() });
        console.log(describeResult(outcome.result));
        const variantLabel = (definition.variants ?? {})[variant]?.label ?? variant;
        trials.push(summarizeResult(outcome.result, variantLabel, outcome.wasmBytes));
        if (outcome.result.agreement && !outcome.result.agreement.passed) {
          failed = true;
        }
      }
      if (!failed) entries.push({
        ...combine(trials), primeSteps, activity, timestamp, seed: 1,
        sha256: createHash('sha256').update(bytes).digest('hex'),
      });
    }
  }
  if (failed) process.exit(1);

  let previous;
  let kept = [];
  if (options.merge && existsSync(options.outputPath)) {
    const measuredNow = new Set(names);
    const active = new Set(listBenchmarkNames());
    previous = JSON.parse(readFileSync(options.outputPath, 'utf8'));
    kept = previous.entries.filter((entry) => active.has(entry.example) && !measuredNow.has(entry.example));
  }
  // The two image variants use identical dimensions and input. Compare Wasm medians directly.
  const scalar = entries.find(e => e.example === 'example-image' && e.variant === 'scalar');
  const simd = entries.find(e => e.example === 'example-image' && e.variant === 'simd');
  if (scalar && simd) {
    for (const row of simd.counts) {
      const base = scalar.counts.find(c => c.count === row.count)?.wasm?.median;
      if (base && row.wasm?.median) { row.scalarOverSimd = base / row.wasm.median; }
    }
  }
  const processors = cpus();
  const record = {
    timestamp: new Date().toISOString(),
    node: process.version,
    arch: process.arch,
    flags: process.execArgv,
    trials: options.trials,
    busyShareAfter: Number((await measureBusyShare(LOAD_SAMPLE_MILLISECONDS)).toFixed(3)),
    v8: process.versions.v8,
    cpu: processors.length > 0 ? processors[0].model.trim() : 'unknown',
    logicalProcessors: processors.length,
    memoryGigabytes: Math.round(totalmem() / 2 ** 30),
    system: `${platform()} ${release()}`,
    busyShareBefore: Number(busyShare.toFixed(3)),
    steps: options.steps,
    warmup: options.warmup,
    seconds: Math.round((Date.now() - started) / 1000),
    entries: [...kept, ...entries].sort((left, right) => left.example.localeCompare(right.example)),
  };
  if (kept.length) {
    for (const key of ['node', 'arch', 'flags', 'v8', 'cpu', 'system', 'steps', 'warmup', 'trials']) {
      if (JSON.stringify(previous[key]) !== JSON.stringify(record[key]))
        throw Error('Cannot merge measurements with different ' + key);
    }
  }
  writeFileSync(options.outputPath, `${JSON.stringify(record, null, 2)}\n`);
  console.log(`\n${entries.length} variants of ${names.length} examples measured in ${record.seconds} s → ${options.outputPath}`);
  process.exit(failed ? 1 : 0);
}

main();
