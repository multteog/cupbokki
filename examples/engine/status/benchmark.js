// benchmark.js: the measurement core. Steps backends without rendering, summarizes
// the step times and checks that both backends compute the same thing. No DOM use:
// the browser page (benchmark_page.js) and tools/bench.js (Node) both call it.
//
// Timer resolution. performance.now() is deliberately coarse in browsers: 100 µs
// in Chrome and 1 ms in Firefox unless the page is cross-origin isolated (then
// 5 µs / 20 µs). tools/serve.js sends the isolation headers. Because of this the
// mean uses elapsed time across short batches. Individual quantiles remain
// limited by the timer resolution. Alternate which engine runs first to
// reduce bias from CPU frequency changes and background activity.

import { BACKEND_JS, BACKEND_WASM, DEFAULT_VARIANT_NAME, createConfiguration, resolveVariant } from '../core/backend.js';

export const DEFAULT_WARMUP_STEPS = 60;
export const DEFAULT_TIMED_STEPS = 300;

/**
 * @param {Float64Array} sorted ascending
 * @param {number} fraction 0…1
 * @returns {number}
 */
function quantile(sorted, fraction) {
  if (sorted.length === 0) {
    return 0;
  }
  const position = (sorted.length - 1) * fraction;
  const lower = Math.floor(position);
  const upper = Math.min(sorted.length - 1, lower + 1);
  return sorted[lower] + (sorted[upper] - sorted[lower]) * (position - lower);
}

/**
 * Summarizes step times.
 *
 * @param {Float64Array} samples milliseconds per step
 * @param {number} totalMilliseconds wall time around all steps
 * @returns {{ steps: number, mean: number, median: number, p95: number, p99: number, minimum: number, maximum: number, total: number }}
 */
export function summarizeSamples(samples, totalMilliseconds) {
  const sorted = Float64Array.from(samples).sort();
  return {
    steps: samples.length,
    mean: samples.length > 0 ? totalMilliseconds / samples.length : 0,
    median: quantile(sorted, 0.5),
    p95: quantile(sorted, 0.95),
    p99: quantile(sorted, 0.99),
    minimum: sorted.length > 0 ? sorted[0] : 0,
    maximum: sorted.length > 0 ? sorted[sorted.length - 1] : 0,
    total: totalMilliseconds,
  };
}

/**
 * Initializes a backend and measures its step time.
 *
 * @param {any} backend
 * @param {any} configuration
 * @param {{ warmup: number, steps: number, deltaSeconds: number }} options
 * @returns {{ steps: number, mean: number, median: number, p95: number, p99: number, minimum: number, maximum: number, total: number, unitsPerSecond: number|null, memoryBytes: number|null }}
 */
export function measureBackend(backend, configuration, options) {
  return measureGroup([backend], configuration, options)[0];
}

const batchSize = steps => steps >= 20 ? 10 : 1;

// Keep the clocks outside the engine switch. Both engines see the same step
// indices within each batch and retain their own state throughout the run.
export function measureGroup(engines, configuration, options) {
  const samples = engines.map(() => new Float64Array(options.steps));
  const totals = engines.map(() => 0);
  for (const backend of engines) { backend.initialize(configuration); }
  const batch = options.trial == null ? batchSize(options.steps) : 1;
  const run = (steps, timed) => {
    for (let first = 0, round = 0; first < steps; first += batch, round++) {
      const end = Math.min(first + batch, steps);
      for (let j = 0; j < engines.length; j++) {
        const index = ((options.trial ?? 0) + round + j) % engines.length;
        const backend = engines[index];
        if (!timed) {
          for (let i = first; i < end; i++) { backend.step(options.deltaSeconds); }
          continue;
        }
        const times = samples[index];
        const start = performance.now();
        let before = start;
        for (let i = first; i < end; i++) {
          backend.step(options.deltaSeconds);
          const after = performance.now();
          times[i] = after - before;
          before = after;
        }
        totals[index] += before - start;
      }
    }
  };
  run(options.warmup, false);
  run(options.steps, true);
  return engines.map((backend, index) => {
    const result = summarizeSamples(samples[index], totals[index]);
    return {
      ...result,
      unitsPerSecond: result.median > 0 ? Math.round(configuration.count * 1000 / result.median) : null,
      memoryBytes: backend.module?.memoryBytes?.() ?? null,
    };
  });
}

/**
 * Compares two typed arrays element by element. An element agrees when its
 * absolute difference is within absoluteTolerance OR its relative difference
 * (against the larger magnitude) is within relativeTolerance. NaN never agrees
 * with a number; NaN agrees with NaN.
 *
 * @param {ArrayLike<number>} left
 * @param {ArrayLike<number>} right
 * @param {number} length elements to compare
 * @param {number} absoluteTolerance
 * @param {number} relativeTolerance
 * @returns {{ compared: number, maximumAbsolute: number, maximumRelative: number, mismatches: number, firstMismatch: number }}
 */
export function compareArrays(left, right, length, absoluteTolerance, relativeTolerance) {
  let maximumAbsolute = 0;
  let maximumRelative = 0;
  let mismatches = 0;
  let firstMismatch = -1;
  for (let index = 0; index < length; index += 1) {
    const leftValue = left[index];
    const rightValue = right[index];
    if (leftValue === rightValue) {
      continue;
    }
    const leftIsNumber = leftValue === leftValue;
    const rightIsNumber = rightValue === rightValue;
    if (!leftIsNumber && !rightIsNumber) {
      continue;
    }
    let agrees = false;
    if (leftIsNumber && rightIsNumber) {
      const absolute = Math.abs(leftValue - rightValue);
      const scale = Math.max(Math.abs(leftValue), Math.abs(rightValue));
      const relative = scale > 0 ? absolute / scale : 0;
      if (absolute > maximumAbsolute) { maximumAbsolute = absolute; }
      agrees = absolute <= absoluteTolerance || relative <= relativeTolerance;
      // The relative maximum only counts elements the absolute tolerance did not already accept.
      if (absolute > absoluteTolerance && relative > maximumRelative) { maximumRelative = relative; }
    } else {
      maximumAbsolute = Infinity;
      maximumRelative = Infinity;
    }
    if (!agrees) {
      mismatches += 1;
      if (firstMismatch < 0) { firstMismatch = index; }
    }
  }
  return { compared: length, maximumAbsolute, maximumRelative, mismatches, firstMismatch };
}

/**
 * @typedef {Object} AgreementDescription
 * The scene's statement of what "both backends compute the same" means.
 *
 * @property {number} [count] entity count for the check; default: the smallest benchmark count
 * @property {number} steps steps to run before comparing. Chaotic simulations use few steps.
 * @property {Record<string, { absoluteTolerance?: number, relativeTolerance?: number,
 *   length?: (backend: any) => number }>} [buffers] buffers to compare, with tolerances
 *   (defaults 1e-5 absolute, 1e-4 relative) and the number of meaningful elements
 *   (default: the shorter buffer)
 * @property {(first: any, second: any) => { passed: boolean, details?: any }} [compare]
 *   extra check on invariants (energy, counts, path lengths) for scenes whose buffers diverge
 */

/**
 * Compares the buffers named in the agreement description.
 *
 * @param {any} first backend
 * @param {any} second backend
 * @param {AgreementDescription} agreement
 * @returns {{ passed: boolean, buffers: Record<string, any> }}
 */
function compareBackends(first, second, agreement) {
  const buffers = {};
  let passed = true;
  for (const [name, description] of Object.entries(agreement.buffers ?? {})) {
    const left = first.buffers[name];
    const right = second.buffers[name];
    const length = description.length
      ? Math.min(description.length(first), description.length(second))
      : Math.min(left.length, right.length);
    const result = compareArrays(
      left, right, length,
      description.absoluteTolerance ?? 1e-5,
      description.relativeTolerance ?? 1e-4,
    );
    result.passed = result.mismatches === 0;
    if (description.length && description.length(first) !== description.length(second)) {
      result.passed = false;
      result.lengthMismatch = [description.length(first), description.length(second)];
    }
    buffers[name] = result;
    passed = passed && result.passed;
  }
  return { passed, buffers };
}

/**
 * The agreement check: initialize both backends with the same configuration, compare
 * (the initial states should already be equal), copy the first backend's state into
 * the second one so that both start from the very same bits, step both, compare again.
 *
 * @param {any} first backend, normally WASM
 * @param {any} second backend, normally JS
 * @param {any} configuration
 * @param {AgreementDescription} agreement
 * @param {number} deltaSeconds
 * @returns {{ passed: boolean, count: number, steps: number, initial: any, final: any, invariants?: any }}
 */
export function checkAgreement(first, second, configuration, agreement, deltaSeconds) {
  first.initialize(configuration);
  second.initialize(configuration);
  const initial = compareBackends(first, second, agreement);
  second.importState(first.exportState());
  for (let index = 0; index < agreement.steps; index += 1) {
    first.step(deltaSeconds);
    second.step(deltaSeconds);
  }
  const final = compareBackends(first, second, agreement);
  const result = {
    passed: initial.passed && final.passed,
    count: configuration.count,
    steps: agreement.steps,
    initial,
    final,
  };
  if (agreement.compare) {
    result.invariants = agreement.compare(first, second);
    result.passed = result.passed && Boolean(result.invariants.passed);
  }
  return result;
}

/**
 * Runs the whole benchmark of one scene in one of its variants: for every entity
 * count and every backend the step times, then the agreement check.
 *
 * @param {import('../core/backend.js').SceneDefinition} baseDefinition
 * @param {Record<string, any>} backends by name
 * @param {{ variant?: string, set?: Record<string, any>, counts?: number[], steps?: number, warmup?: number,
 *   trial?: number, seed?: number, agreement?: boolean }} [options] variant: a name the scene declares (default: its default
 *   variant); set: configuration fields that override the variant's
 * @param {(message: string, sample?: {count: number, name: string}) => (void | Promise<void>)} [onProgress] awaited between measurements, so a page can repaint
 * @returns {Promise<any>} the result object (plain data, JSON-serializable)
 */
export async function runBenchmark(baseDefinition, backends, options = {}, onProgress = () => {}) {
  const definition = resolveVariant(baseDefinition, options.variant);
  const overrides = { ...(options.set ?? {}), seed: options.seed };
  const deltaSeconds = definition.fixedDeltaSeconds ?? 1 / 60;
  const counts = options.counts ?? definition.benchmarkCounts ?? definition.counts;
  const measureOptions = {
    trial: options.trial,
    warmup: options.warmup ?? DEFAULT_WARMUP_STEPS,
    steps: options.steps ?? DEFAULT_TIMED_STEPS,
    deltaSeconds,
  };
  const names = [BACKEND_WASM, BACKEND_JS].filter((name) => backends[name]);
  const result = {
    example: definition.name,
    variant: definition.variant ?? DEFAULT_VARIANT_NAME,
    title: definition.title,
    entityLabel: definition.entityLabel ?? 'entities',
    seed: options.seed ?? 1,
    warmup: measureOptions.warmup,
    steps: measureOptions.steps,
    batchSteps: options.trial != null ? 1 : batchSize(measureOptions.steps),
    deltaSeconds,
    timerResolution: estimateTimerResolution(),
    backends: names,
    measurements: [],
    agreement: null,
    configuration: null,
    environment: describeEnvironment(),
  };

  for (const count of counts) {
    const configuration = createConfiguration(definition, { ...overrides, count });
    const { count: builtCount, ...fields } = configuration;
    result.configuration = fields;
    const row = { count: builtCount };
    const label = names.join(' / ');
    await onProgress(`${definition.name} [${result.variant}]: ${builtCount} ${result.entityLabel}, ${label}`,
      { count: builtCount, name: label });
    const measurements = measureGroup(names.map(name => backends[name]), configuration, measureOptions);
    names.forEach((name, i) => { row[name] = measurements[i]; });
    if (row[BACKEND_WASM] && row[BACKEND_JS]) {
      // A short voxel step can fit inside a browser timer tick.
      row.speedup = Math.min(row[BACKEND_JS].median, row[BACKEND_WASM].median) > 0
        ? row[BACKEND_JS].median / row[BACKEND_WASM].median : null;
      row.speedupOfMeans = row[BACKEND_WASM].mean > 0 ? row[BACKEND_JS].mean / row[BACKEND_WASM].mean : 0;
    }
    result.measurements.push(row);
  }

  if (options.agreement !== false && definition.agreement && names.length === 2) {
    await onProgress(`${definition.name}: agreement check`);
    const count = definition.agreement.count ?? Math.min(...counts);
    const configuration = createConfiguration(definition, { ...overrides, count });
    result.agreement = checkAgreement(
      backends[BACKEND_WASM], backends[BACKEND_JS], configuration, definition.agreement, deltaSeconds,
    );
  }
  return result;
}

/**
 * Finds the smallest step performance.now() takes right now.
 *
 * @returns {number} milliseconds
 */
export function estimateTimerResolution() {
  let smallest = Infinity;
  let previous = performance.now();
  for (let index = 0; index < 20000 && smallest > 0.0005; index += 1) {
    const now = performance.now();
    if (now > previous) {
      smallest = Math.min(smallest, now - previous);
      previous = now;
    }
  }
  return Number.isFinite(smallest) ? smallest : 0;
}

/**
 * @returns {{ userAgent: string, hardwareConcurrency: number, crossOriginIsolated: boolean }}
 */
function describeEnvironment() {
  const globalNavigator = typeof navigator !== 'undefined' ? navigator : undefined;
  return {
    userAgent: globalNavigator && globalNavigator.userAgent ? globalNavigator.userAgent
      : (typeof process !== 'undefined' ? `Node ${process.version}` : 'unknown'),
    hardwareConcurrency: globalNavigator && globalNavigator.hardwareConcurrency ? globalNavigator.hardwareConcurrency : 0,
    crossOriginIsolated: typeof crossOriginIsolated !== 'undefined' ? Boolean(crossOriginIsolated) : false,
  };
}

/**
 * Formats a benchmark result as rows of text cells, shared by the page and the Node tool.
 *
 * @param {any} result from runBenchmark
 * @returns {{ header: string[], rows: string[][] }}
 */
export function formatBenchmarkTable(result) {
  const header = [result.entityLabel];
  for (const name of result.backends) {
    header.push(`${name} median ms`, `${name} mean ms`, `${name} p95 ms`, `${name} p99 ms`, `${name} /s`);
    if (name === BACKEND_WASM) { header.push('Wasm KiB'); }
  }
  if (result.backends.length === 2) {
    header.push('js / wasm');
  }
  const rows = result.measurements.map((row) => {
    const cells = [String(row.count)];
    for (const name of result.backends) {
      cells.push(row[name].median.toFixed(3), row[name].mean.toFixed(3), row[name].p95.toFixed(3),
        row[name].p99.toFixed(3), String(row[name].unitsPerSecond ?? '—'));
      if (name === BACKEND_WASM) { cells.push(row[name].memoryBytes ? String(row[name].memoryBytes / 1024) : '—'); }
    }
    if (result.backends.length === 2) {
      cells.push(row.speedup == null ? '—' : `${row.speedup.toFixed(2)}×`);
    }
    return cells;
  });
  return { header, rows };
}
