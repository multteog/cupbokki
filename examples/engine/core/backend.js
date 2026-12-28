// backend.js: the contract between a simulation and everything else, a helper that
// builds a WebAssembly backend from a description, and the switcher that moves the
// running scene from one backend to the other. No DOM use: also runs in Node.
//
// ── The backend contract ────────────────────────────────────────────────────────
//
//   backend = {
//     name: 'wasm' | 'js',
//     initialize(configuration),   // build the scene from scratch; deterministic in
//                                  // configuration (count, seed, example fields)
//     step(deltaSeconds),          // advance one fixed step; the only timed call
//     buffers: { <name>: TypedArray },   // backend-owned arrays the renderer reads
//                                  // directly. Read `backend.buffers.<name>` again
//                                  // every frame and after every step: a WASM view
//                                  // is replaced when the memory grows.
//     counts: { <name>: number },  // live element counts for the buffers
//     values: { <label>: number }, // optional numbers for the status panel
//     stateBufferNames: string[],  // the buffers that together ARE the simulation
//                                  // state; same names, types and layouts in both
//     exportState(),               // → { buffers: { <name>: TypedArray }, scalars: {} }
//                                  // may return live views: use before the next call
//     importState(state),          // copy a state in (after initialize with the same
//                                  // configuration), then rebuild anything derived
//     dispose(),
//   }
//
// Both backends of an example hold their state in typed arrays of the same layout,
// so switching is a plain copy and rendering never looks at which backend is active.

import { MemoryViewSet } from './wasm_loader.js';

export const BACKEND_WASM = 'wasm';
export const BACKEND_JS = 'js';

/**
 * Copies the named state buffers of one backend into another one.
 * Lengths may differ by padding; the shorter length is copied.
 *
 * @param {Record<string, any>} sourceBuffers
 * @param {Record<string, any>} targetBuffers
 * @param {string[]} names
 */
export function copyBuffers(sourceBuffers, targetBuffers, names) {
  for (const name of names) {
    const source = sourceBuffers[name];
    const target = targetBuffers[name];
    if (source === undefined || target === undefined) {
      throw new Error(`state buffer "${name}" is missing in one backend`);
    }
    if (source.length <= target.length) {
      target.set(source);
    } else {
      target.set(source.subarray(0, target.length));
    }
  }
}

/**
 * Builds the `buffers` / `counts` style objects: every property is a getter, so a
 * reader always sees the current value without the backend copying anything.
 *
 * @param {Record<string, () => any>} getters
 * @returns {Record<string, any>}
 */
export function createLiveObject(getters) {
  const result = {};
  for (const [name, getter] of Object.entries(getters)) {
    Object.defineProperty(result, name, { get: getter, enumerable: true });
  }
  return result;
}

/**
 * @typedef {Object} WasmBufferDescription
 * @property {any} type typed-array constructor, e.g. Float32Array
 * @property {(exports: any, configuration: any) => number} address byte address in linear memory
 * @property {(exports: any, configuration: any) => number} length element count (capacity)
 */

/**
 * @typedef {Object} WasmBackendDescription
 * @property {import('./wasm_loader.js').WasmModule} module the loaded scene.wasm
 * @property {(exports: any, configuration: any, module: any) => void} initialize calls the module's own setup export
 * @property {(exports: any, deltaSeconds: number) => void} step calls the module's step export
 * @property {Record<string, WasmBufferDescription>} buffers views onto linear memory
 * @property {Record<string, (exports: any) => number>} [counts]
 * @property {Record<string, (exports: any) => number>} [values]
 * @property {string[]} stateBufferNames
 * @property {(exports: any) => Record<string, number>} [exportScalars] state that is not in a buffer
 * @property {(exports: any, scalars: Record<string, number>) => void} [importScalars]
 * @property {(exports: any) => void} [afterImport] rebuild derived data after a state was copied in
 */

/**
 * Builds a backend that follows the contract on top of a loaded WebAssembly module.
 * The buffers are views onto `memory.buffer`; they are re-created when the memory
 * grows and after every initialize.
 *
 * @param {WasmBackendDescription} description
 * @returns {any} a backend
 */
export function createWasmBackend(description) {
  const { module } = description;
  const { exports } = module;
  const views = new MemoryViewSet(module);
  let configuration = null;

  const bufferGetters = {};
  for (const [name, buffer] of Object.entries(description.buffers)) {
    views.define(
      name,
      buffer.type,
      () => buffer.address(exports, configuration),
      () => buffer.length(exports, configuration),
    );
    bufferGetters[name] = () => views.get(name);
  }
  const countGetters = {};
  for (const [name, read] of Object.entries(description.counts ?? {})) {
    countGetters[name] = () => read(exports) >>> 0;
  }
  const valueGetters = {};
  for (const [name, read] of Object.entries(description.values ?? {})) {
    valueGetters[name] = () => read(exports);
  }

  const backend = {
    name: BACKEND_WASM,
    module,
    buffers: createLiveObject(bufferGetters),
    counts: createLiveObject(countGetters),
    values: createLiveObject(valueGetters),
    stateBufferNames: description.stateBufferNames,

    initialize(newConfiguration) {
      configuration = newConfiguration;
      description.initialize(exports, configuration, module);
      views.invalidate();
    },

    step(deltaSeconds) {
      description.step(exports, deltaSeconds);
    },

    exportState() {
      const buffers = {};
      for (const name of description.stateBufferNames) {
        buffers[name] = views.get(name);
      }
      const scalars = description.exportScalars ? description.exportScalars(exports) : {};
      return { buffers, scalars };
    },

    importState(state) {
      copyBuffers(state.buffers, backend.buffers, description.stateBufferNames);
      if (description.importScalars) {
        description.importScalars(exports, state.scalars ?? {});
      }
      if (description.afterImport) {
        description.afterImport(exports);
      }
    },

    dispose() {
      views.invalidate();
    },
  };
  return backend;
}

/**
 * Holds both backends of an example and moves the scene between them.
 * Only the active backend is stepped. The other one is brought up to date at
 * the moment of switching: initialize with the same configuration, then copy
 * the state across.
 */
export class BackendSwitcher {
  /**
   * @param {Record<string, any>} backends by name; an entry may be missing when a backend failed to load
   * @param {string} activeName
   */
  constructor(backends, activeName) {
    this.backends = backends;
    this.configuration = null;
    this.activeName = backends[activeName] ? activeName : Object.keys(backends)[0];
    if (this.activeName === undefined) {
      throw new Error('no backend is available');
    }
  }

  /**
   * @returns {any} the backend that is stepped and rendered
   */
  get active() {
    return this.backends[this.activeName];
  }

  /**
   * @returns {string[]} names of the backends that loaded
   */
  availableNames() {
    return Object.keys(this.backends).filter((name) => this.backends[name]);
  }

  /**
   * Builds the scene from scratch on the active backend.
   *
   * @param {any} configuration
   */
  initialize(configuration) {
    this.configuration = configuration;
    this.active.initialize(configuration);
  }

  /**
   * Makes another backend active and carries the running scene over.
   *
   * @param {string} name
   * @returns {boolean} false when that backend is not available or already active
   */
  switchTo(name) {
    const target = this.backends[name];
    if (!target || name === this.activeName) {
      return false;
    }
    const source = this.active;
    target.initialize(this.configuration);
    target.importState(source.exportState());
    this.activeName = name;
    return true;
  }

  /**
   * Switches to the next available backend.
   *
   * @returns {string} the name that is active afterwards
   */
  toggle() {
    const names = this.availableNames();
    const next = names[(names.indexOf(this.activeName) + 1) % names.length];
    this.switchTo(next);
    return this.activeName;
  }

  dispose() {
    for (const name of this.availableNames()) {
      this.backends[name].dispose();
    }
  }
}

/**
 * @typedef {Object} SceneVariant
 * A named configuration of a scene: what the panel's variant select, `?variant=name`
 * and `bench.js --variant name` choose.
 *
 * @property {string} [label] shown in the panel; default: the name
 * @property {Record<string, any>} [configuration] fields merged over the definition's configuration
 * @property {number} [defaultCount] entity count this variant starts with; default: the definition's
 * @property {number[]} [benchmarkCounts] counts the benchmark measures; default: the definition's
 * @property {Record<string, any> | null} [agreement] fields merged over the definition's agreement
 *   (count, steps, buffers, compare); null skips the check for this variant
 */

/**
 * @typedef {Object} SceneDefinition
 * What an example's scene.js exports as `sceneDefinition`. It is free of DOM use,
 * so the browser page, the benchmark page and tools/bench.js (Node) share it.
 *
 * @property {string} name folder name, e.g. "example-physics-2d"
 * @property {string} title shown in the status panel
 * @property {string} [entityLabel] what the count counts, e.g. "bodies"
 * @property {number[]} counts entity counts the panel offers
 * @property {number} defaultCount
 * @property {number[]} [benchmarkCounts] counts measured by ?bench=1; default: counts
 * @property {(count: number, configuration: Record<string, any>) => number} [snapCount] the nearest
 *   entity count the scene can really build (a square, a whole number of lights, …)
 * @property {number} [fixedDeltaSeconds] simulation step; default 1/60
 * @property {Record<string, any>} [configuration] example fields merged into every configuration
 * @property {Record<string, SceneVariant>} [variants] named configurations, in the order shown
 * @property {string} [defaultVariant] default: the first variant
 * @property {string} [variantLabel] what the variants are, e.g. "scenario"; default "variant"
 * @property {string} [variant] set by resolveVariant: the name of the variant this definition was resolved to
 * @property {string} [wasmFile] default "scene.wasm", beside scene.js
 * @property {() => any} createJsBackend
 * @property {(module: import('./wasm_loader.js').WasmModule) => any} createWasmBackend
 * @property {any} agreement see status/benchmark.js, checkAgreement
 */

/** The variant name reported for a scene that declares no variants. */
export const DEFAULT_VARIANT_NAME = 'default';

/**
 * @param {SceneDefinition} definition
 * @returns {string[]} the names of the declared variants, in order; empty when the scene declares none
 */
export function listVariantNames(definition) {
  return Object.keys(definition.variants ?? {});
}

/**
 * Applies a variant to a scene definition: its configuration, counts and agreement
 * settings replace the definition's. Everything that takes a definition (the page,
 * the benchmark, the agreement check) then works on the variant without knowing.
 *
 * @param {SceneDefinition} definition
 * @param {string} [variantName] default: definition.defaultVariant, else the first variant
 * @returns {SceneDefinition} a new definition with `variant` set; the definition itself when it has no variants
 */
export function resolveVariant(definition, variantName) {
  const names = listVariantNames(definition);
  if (names.length === 0) {
    if (variantName !== undefined && variantName !== DEFAULT_VARIANT_NAME) {
      throw new Error(`${definition.name} declares no variants, so there is no variant "${variantName}"`);
    }
    return definition;
  }
  const name = variantName ?? definition.defaultVariant ?? names[0];
  const variant = definition.variants[name];
  if (!variant) {
    throw new Error(`${definition.name} has no variant "${name}"; there are: ${names.join(', ')}`);
  }
  let agreement = definition.agreement;
  if (variant.agreement === null) {
    agreement = null;
  } else if (variant.agreement) {
    agreement = { ...(definition.agreement ?? {}), ...variant.agreement };
  }
  return {
    ...definition,
    variant: name,
    configuration: { ...(definition.configuration ?? {}), ...(variant.configuration ?? {}) },
    defaultCount: variant.defaultCount ?? definition.defaultCount,
    benchmarkCounts: variant.benchmarkCounts ?? definition.benchmarkCounts,
    agreement,
  };
}

/**
 * Finds the variant a configuration corresponds to: the first one whose own
 * configuration fields all have the same values in it.
 *
 * @param {SceneDefinition} definition
 * @param {Record<string, any>} configuration
 * @returns {string | null} null when no variant matches (the user changed a field by hand)
 */
export function matchVariant(definition, configuration) {
  for (const name of listVariantNames(definition)) {
    const fields = Object.entries(definition.variants[name].configuration ?? {});
    if (fields.every(([key, value]) => configuration[key] === value)) {
      return name;
    }
  }
  return null;
}

/**
 * The entity count a scene really builds for a requested count.
 *
 * @param {SceneDefinition} definition
 * @param {number} count
 * @param {Record<string, any>} configuration the other fields of the configuration
 * @returns {number}
 */
export function snapCount(definition, count, configuration) {
  return definition.snapCount ? definition.snapCount(count, configuration) : count;
}

/**
 * Builds the configuration object both backends are initialized with.
 *
 * @param {SceneDefinition} definition
 * @param {Record<string, any>} [overrides] count, seed and example fields; undefined values are ignored
 * @returns {Record<string, any>} frozen: backends must not change it
 */
export function createConfiguration(definition, overrides = {}) {
  const configuration = {
    seed: 1,
    ...(definition.configuration ?? {}),
    count: definition.defaultCount,
    ...Object.fromEntries(Object.entries(overrides).filter(([, value]) => value !== undefined)),
  };
  configuration.count = snapCount(definition, configuration.count, configuration);
  return Object.freeze(configuration);
}

/**
 * Creates both backends of a scene. A backend that cannot be created (scene.wasm
 * not built, no WebAssembly SIMD) is reported in `errors` and left out.
 *
 * @param {SceneDefinition} definition
 * @param {() => Promise<import('./wasm_loader.js').WasmModule>} loadModule
 * @returns {Promise<{ backends: Record<string, any>, errors: Record<string, string> }>}
 */
export async function createSceneBackends(definition, loadModule) {
  const backends = {};
  const errors = {};
  try {
    backends[BACKEND_WASM] = definition.createWasmBackend(await loadModule());
  } catch (error) {
    errors[BACKEND_WASM] = String(error && error.message ? error.message : error);
  }
  try {
    backends[BACKEND_JS] = definition.createJsBackend();
  } catch (error) {
    errors[BACKEND_JS] = String(error && error.message ? error.message : error);
  }
  return { backends, errors };
}
