// bench.js: runs the benchmark of examples in Node, without a browser. It imports
// the example's scene.js and scene.wasm and calls the same measurement core as the
// ?bench=1 page (engine/status/benchmark.js).
//
//   node examples/tools/bench.js                         every example, default variant
//   node examples/tools/bench.js template physics-2d     examples whose name contains a word
//   node examples/tools/bench.js crowd-2d --variant evacuation     one declared variant
//   node examples/tools/bench.js crowd --all-variants    every declared variant
//   node examples/tools/bench.js --list-variants         what every example declares
//   node examples/tools/bench.js raycasting-2d --set raysPerLight=512 --set reach=12   configuration fields
//   node examples/tools/bench.js template --counts 1000,4000 --steps 200 --warmup 30 --seed 7
//   node examples/tools/bench.js --json results.json     also write all results to a file
//
// Node and Chrome share the V8 engine, so the numbers are close to the browser's, but
// the report's numbers should come from the browser page.

import { writeFileSync } from 'node:fs';
import { parseConfigurationValue } from '../engine/core/url_parameters.js';
import {
  benchmarkExample, describeResult, listBenchmarkNames, loadSceneDefinition, variantNamesOf,
} from './benchmark_runner.js';

/**
 * @param {string[]} parameters
 * @returns {{ filters: string[], options: Record<string, any>, jsonPath: string | null, allVariants: boolean, listVariants: boolean }}
 */
function parseParameters(parameters) {
  const filters = [];
  const options = { set: {} };
  let jsonPath = null;
  let allVariants = false;
  let listVariants = false;
  for (let index = 0; index < parameters.length; index += 1) {
    const parameter = parameters[index];
    const value = parameters[index + 1];
    if (parameter === '--counts') {
      options.counts = value.split(',').map(Number);
      index += 1;
    } else if (parameter === '--steps' || parameter === '--warmup' || parameter === '--seed') {
      options[parameter.slice(2)] = Number(value);
      index += 1;
    } else if (parameter === '--variant') {
      options.variant = value;
      index += 1;
    } else if (parameter === '--set') {
      const separator = value.indexOf('=');
      options.set[value.slice(0, separator)] = parseConfigurationValue(value.slice(separator + 1));
      index += 1;
    } else if (parameter === '--all-variants') {
      allVariants = true;
    } else if (parameter === '--list-variants') {
      listVariants = true;
    } else if (parameter === '--no-agreement') {
      options.agreement = false;
    } else if (parameter === '--json') {
      jsonPath = value;
      index += 1;
    } else if (parameter.startsWith('--')) {
      console.error(`unknown option ${parameter}`);
      process.exit(2);
    } else {
      filters.push(parameter);
    }
  }
  return { filters, options, jsonPath, allVariants, listVariants };
}

async function main() {
  const { filters, options, jsonPath, allVariants, listVariants } = parseParameters(process.argv.slice(2));
  const names = listBenchmarkNames(filters);
  if (names.length === 0) {
    console.error('no example with a scene.js matches');
    process.exit(2);
  }
  const results = [];
  let failed = false;
  for (const name of names) {
    const definition = await loadSceneDefinition(name);
    if (listVariants) {
      console.log(`${name}: ${variantNamesOf(definition).join(', ')}`);
      continue;
    }
    const variants = allVariants ? variantNamesOf(definition) : [options.variant];
    for (const variant of variants) {
      let outcome;
      try {
        outcome = await benchmarkExample(name, { ...options, variant });
      } catch (error) {
        console.error(`${name}: ${error.message}`);
        failed = true;
        continue;
      }
      for (const [backendName, message] of Object.entries(outcome.errors)) {
        console.error(`${name}: backend ${backendName} is not available: ${message}`);
        failed = true;
      }
      results.push(outcome.result);
      console.log(describeResult(outcome.result));
      if (outcome.result.agreement && !outcome.result.agreement.passed) {
        failed = true;
      }
    }
  }
  if (jsonPath) {
    writeFileSync(jsonPath, `${JSON.stringify(results, null, 2)}\n`);
  }
  process.exit(failed ? 1 : 0);
}

main();
