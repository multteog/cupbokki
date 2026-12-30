// benchmark_runner.js: what bench.js and collect.js share — loading an example's
// scene.js and scene.wasm in Node, running the measurement core
// (engine/status/benchmark.js) on it, and printing a result.

import { existsSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { DEFAULT_VARIANT_NAME, createSceneBackends, listVariantNames } from '../engine/core/backend.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { formatBenchmarkTable, runBenchmark } from '../engine/status/benchmark.js';
import { examplesFolder, listExampleNames } from './paths.js';

/**
 * @param {string[]} filters words; an example is listed when its folder name contains one of them (all when empty)
 * @returns {string[]} names of the examples that have a scene.js
 */
export function listBenchmarkNames(filters = []) {
  return listExampleNames().filter((name) =>
    (filters.length === 0 || filters.some((filter) => name.includes(filter)))
    && existsSync(join(examplesFolder, name, 'scene.js')));
}

/**
 * Imports the scene definition of an example.
 *
 * @param {string} name folder name
 * @returns {Promise<import('../engine/core/backend.js').SceneDefinition>}
 */
export async function loadSceneDefinition(name) {
  const { sceneDefinition } = await import(pathToFileURL(join(examplesFolder, name, 'scene.js')).href);
  return sceneDefinition;
}

/**
 * @param {import('../engine/core/backend.js').SceneDefinition} definition
 * @returns {string[]} the declared variants, or ['default'] for a scene without variants
 */
export function variantNamesOf(definition) {
  const names = listVariantNames(definition);
  return names.length > 0 ? names : [DEFAULT_VARIANT_NAME];
}

/**
 * Creates fresh backends of an example (a new WebAssembly instance every time) and
 * runs its benchmark in one variant.
 *
 * @param {string} name folder name
 * @param {{ variant?: string, set?: Record<string, any>, counts?: number[], steps?: number, warmup?: number,
 *   trial?: number, seed?: number, agreement?: boolean }} [options] as for runBenchmark
 * @param {Uint8Array} [wasmBytes] optional module snapshot shared by repeated trials
 * @returns {Promise<{ result: any, errors: Record<string, string>, wasmBytes: number }>}
 */
export async function benchmarkExample(name, options = {}, wasmBytes) {
  const folder = join(examplesFolder, name);
  const definition = await loadSceneDefinition(name);
  const wasmPath = join(folder, definition.wasmFile ?? 'scene.wasm');
  const { backends, errors } = await createSceneBackends(definition, () => {
    if (wasmBytes) return loadWasmModule(wasmBytes);
    if (!existsSync(wasmPath)) {
      throw new Error(`${wasmPath} is missing; run node examples/tools/build.js`);
    }
    return loadWasmModule(readFileSync(wasmPath));
  });
  const variant = options.variant === DEFAULT_VARIANT_NAME && listVariantNames(definition).length === 0
    ? undefined : options.variant;
  let result;
  try {
    result = await runBenchmark(definition, backends, { ...options, variant });
  } finally {
    for (const backend of Object.values(backends)) backend.dispose?.();
  }
  return { result, errors, wasmBytes: wasmBytes?.length ?? (existsSync(wasmPath) ? statSync(wasmPath).size : 0) };
}

/**
 * @param {{ header: string[], rows: string[][] }} table
 * @returns {string} the table as right-aligned text columns
 */
export function renderTable(table) {
  const widths = table.header.map((cell, column) =>
    Math.max(cell.length, ...table.rows.map((row) => row[column].length)));
  const renderRow = (cells) => cells.map((cell, column) => cell.padStart(widths[column])).join('  ');
  return [renderRow(table.header), ...table.rows.map(renderRow)].join('\n');
}

/**
 * @param {any} agreement the agreement part of a benchmark result
 * @returns {string} some lines of text
 */
export function describeAgreement(agreement) {
  if (!agreement) {
    return 'agreement: not checked';
  }
  const lines = [`agreement after ${agreement.steps} steps with ${agreement.count}: ${agreement.passed ? 'PASSED' : 'FAILED'}`];
  for (const [name, buffer] of Object.entries(agreement.final.buffers)) {
    lines.push(`  ${name.padEnd(16)} max abs ${buffer.maximumAbsolute.toExponential(2)}  max rel above abs tolerance ${buffer.maximumRelative.toExponential(2)}  mismatches ${buffer.mismatches}/${buffer.compared}`);
  }
  if (agreement.invariants) {
    lines.push(`  invariants: ${JSON.stringify(agreement.invariants)}`);
  }
  return lines.join('\n');
}

/**
 * @param {any} result a benchmark result
 * @returns {string} heading, table and agreement as text
 */
export function describeResult(result) {
  return [
    `\n${result.example} [${result.variant}] — ${result.title}  (${result.steps} steps after ${result.warmup} warmup)  ${JSON.stringify(result.configuration)}`,
    renderTable(formatBenchmarkTable(result)),
    describeAgreement(result.agreement),
  ].join('\n');
}
