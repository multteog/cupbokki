// build.js: compiles the bokki script of every example to WebAssembly and writes
// examples.json, the list examples/index.html shows: per example its title, the
// description and the computation line from its index.html (<title>,
// <meta name="description">, <meta name="computation">), and from its scene.js the
// entity label, the default count and the declared variants.
//
//   node examples/tools/build.js              every example
//   node examples/tools/build.js physics-2d   only examples whose folder name contains a given word
//
// Convention: every *.bokki file directly inside an example folder is an entry file
// and becomes a .wasm of the same name beside it (scene.bokki → scene.wasm). Modules
// that are only imported live in a subfolder of the example, in examples/common/ or in
// examples/engine/. The compiler looks for an import first in the importing file's
// folder, then in examples/common/, then in examples/engine/, then among the standard
// modules built into it (heap.bokki, text.bokki, math.bokki, math64.bokki). So:
//
//   import vector2 "math/vector2.bokki";        // examples/common/math/vector2.bokki
//   import world   "physics/world2d.bokki";     // examples/engine/physics/world2d.bokki
//   import heap    "heap.bokki";                // the standard bump allocator
//
// Compiler options of one example: an optional build.json in its folder,
//
//   { "flags": ["--inline-limit", "256"] }
//
// whose flags are passed to the compiler for every entry file of that example (after
// the common options, before CUPBOKKI_FLAGS).
//
// Environment: CUPBOKKI = path of the compiler (default ../cupbokki.exe on Windows,
// "cupbokki" elsewhere); CUPBOKKI_FLAGS = extra options, e.g. "--names".

import { execFile } from 'node:child_process';
import { existsSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { pathToFileURL } from 'node:url';
import { compilerPath, examplesFolder, libraryFolders, listExampleNames } from './paths.js';

const INTERNAL_ERROR_EXIT_CODE = 4;
const RETRY_DELAY_MILLISECONDS = 2000;

/**
 * Runs the compiler once.
 *
 * @param {string[]} parameters
 * @returns {Promise<{ exitCode: number, output: string }>}
 */
function runCompiler(parameters) {
  return new Promise((resolvePromise) => {
    execFile(compilerPath(), parameters, { windowsHide: true }, (error, standardOutput, standardError) => {
      const exitCode = error ? (typeof error.code === 'number' ? error.code : -1) : 0;
      const launchFailure = error && typeof error.code !== 'number' ? `${error.message}\n` : '';
      resolvePromise({ exitCode, output: `${launchFailure}${standardOutput}${standardError}`.trim() });
    });
  });
}

/**
 * Reads the compiler flags an example asks for in its build.json.
 *
 * @param {string} folder the example folder
 * @returns {string[]} empty when there is no build.json
 */
function readExampleFlags(folder) {
  const settingsPath = join(folder, 'build.json');
  if (!existsSync(settingsPath)) {
    return [];
  }
  const settings = JSON.parse(readFileSync(settingsPath, 'utf8'));
  const flags = settings.flags ?? [];
  if (!Array.isArray(flags) || flags.some((flag) => typeof flag !== 'string')) {
    throw new Error(`${settingsPath}: "flags" must be a list of texts, e.g. ["--inline-limit", "256"]`);
  }
  return flags;
}

// Preserve each entry's own import root and adjacent output. A failed group
// is retried per file so independent builds still report their own status.
async function compileEntries(paths) {
  const shared = ['--validate'];
  for (const folder of libraryFolders) {
    if (existsSync(folder)) shared.push('--library', folder);
  }
  const groups = new Map();
  const extra = (process.env.CUPBOKKI_FLAGS ?? '').split(/\s+/).filter(Boolean);
  const level = extra.indexOf('--optimize');
  // Explicit options may already select size mode or require it to be off.
  const overrideShrink = extra.includes('--shrink') || extra.includes('--profile-use') ||
    (level >= 0 && extra[level + 1] === '0');
  const results = paths.map(entryPath => {
    const outputPath = entryPath.replace(/\.bokki$/, '.wasm');
    const result = { entryPath, outputPath, succeeded: false, bytes: 0, flags: [], output: '' };
    try {
      result.flags = readExampleFlags(dirname(entryPath));
      const configuredLevel = result.flags.indexOf('--optimize');
      if (level >= 0 && configuredLevel >= 0) result.flags.splice(configuredLevel, 2);
      if (overrideShrink) {
        result.flags = result.flags.filter(flag => flag !== '--shrink');
      }
      result.flags.push(...extra);
      const key = JSON.stringify(result.flags);
      if (!groups.has(key)) groups.set(key, []);
      groups.get(key).push(result);
    } catch (error) {
      result.output = error.message;
    }
    return result;
  });
  async function compile(group) {
    const parameters = [...group.map(item => item.entryPath), ...shared, ...group[0].flags];
    let result = await runCompiler(parameters);
    if (result.exitCode === INTERNAL_ERROR_EXIT_CODE || result.exitCode === -1) {
      await new Promise(resolve => setTimeout(resolve, RETRY_DELAY_MILLISECONDS));
      result = await runCompiler(parameters);
    }
    if (result.exitCode !== 0 && group.length > 1) {
      for (const item of group) await compile([item]);
      return;
    }
    group[0].output = result.output;
    for (const item of group) {
      item.succeeded = result.exitCode === 0;
      if (item.succeeded) item.bytes = statSync(item.outputPath).size;
    }
  }
  await Promise.all([...groups.values()].map(compile));
  return results;
}

/**
 * What scene.js says about an example: what its count counts, and its variants.
 *
 * @param {string} name
 * @returns {Promise<{ entityLabel: string, defaultCount: number | null, variantLabel: string,
 *   defaultVariant: string | null, variants: { name: string, label: string }[] }>}
 */
async function describeScene(name) {
  const scenePath = join(examplesFolder, name, 'scene.js');
  const empty = { entityLabel: 'entities', defaultCount: null, variantLabel: 'variant', defaultVariant: null, variants: [] };
  if (!existsSync(scenePath)) {
    return empty;
  }
  try {
    const { sceneDefinition } = await import(pathToFileURL(scenePath).href);
    return {
      entityLabel: sceneDefinition.entityLabel ?? 'entities',
      defaultCount: sceneDefinition.defaultCount ?? null,
      variantLabel: sceneDefinition.variantLabel ?? 'variant',
      defaultVariant: sceneDefinition.defaultVariant ?? Object.keys(sceneDefinition.variants ?? {})[0] ?? null,
      variants: Object.entries(sceneDefinition.variants ?? {}).map(([variantName, variant]) => ({
        name: variantName, label: variant.label ?? variantName,
      })),
    };
  } catch (error) {
    console.error(`${name}/scene.js cannot be read for examples.json: ${error.message}`);
    return empty;
  }
}

/**
 * Describes an example for examples.json: title, one-line description and
 * computation line from its index.html, the rest from its scene.js.
 *
 * @param {string} name
 * @returns {Promise<Record<string, any>>}
 */
async function describeExample(name) {
  const pagePath = join(examplesFolder, name, 'index.html');
  const scene = await describeScene(name);
  if (!existsSync(pagePath)) {
    return { name, title: name, description: '', computation: '', hasPage: false, ...scene };
  }
  const page = readFileSync(pagePath, 'utf8');
  const title = /<title>([^<]*)<\/title>/i.exec(page);
  const readMeta = (metaName) => {
    const match = new RegExp(`<meta\\s+name="${metaName}"\\s+content="([^"]*)"`, 'i').exec(page);
    return match ? match[1].trim() : '';
  };
  return {
    name,
    title: title ? title[1].trim() : name,
    description: readMeta('description'),
    computation: readMeta('computation'),
    hasPage: true,
    ...scene,
  };
}

async function main() {
  const filters = process.argv.slice(2);
  const allNames = listExampleNames();
  const names = allNames.filter((name) => filters.length === 0 || filters.some((filter) => name.includes(filter)));
  if (names.length === 0) {
    console.error(`no example matches ${filters.join(' ')}; there are: ${allNames.join(', ')}`);
    process.exit(2);
  }

  const entries = [];
  for (const name of names) {
    const folder = join(examplesFolder, name);
    for (const file of readdirSync(folder).sort()) {
      if (file.endsWith('.bokki')) {
        entries.push(join(folder, file));
      }
    }
  }

  // Run the retired lighting kernels only as numerical regression fixtures.
  if (!filters.length) {
    for (const id of ['vxgi', 'svogi', 'probe-gi']) {
      entries.push(join(examplesFolder, 'tools', 'fixtures', id, 'scene.bokki'));
    }
  }
  const results = await compileEntries(entries);
  let failures = 0;
  for (const result of results) {
    const shownPath = relative(examplesFolder, result.outputPath).replaceAll('\\', '/');
    if (result.succeeded) {
      console.log(`${shownPath.padEnd(48)} ${String(result.bytes).padStart(8)} bytes${result.flags.length > 0 ? `  (${result.flags.join(' ')})` : ''}`);
      if (result.output) {
        console.log(result.output);
      }
    } else {
      failures += 1;
      console.error(`${shownPath.padEnd(48)} FAILED`);
      console.error(result.output);
    }
  }

  const listPath = join(examplesFolder, 'examples.json');
  writeFileSync(listPath, `${JSON.stringify(await Promise.all(allNames.map(describeExample)), null, 2)}\n`);

  if (failures > 0) {
    console.error(`\n${failures} of ${results.length} entry files failed`);
    process.exit(1);
  }
  console.log(`\n${results.length} modules built, examples.json lists ${allNames.length} examples`);
}

main();
