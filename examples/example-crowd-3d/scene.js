// scene.js: the scene definition of the 3D crowd example — the JavaScript backend, the wrapper around scene.wasm and the benchmark description. No DOM use.
//
// Two scenarios share the page. "flock" runs engine/crowd/flock3 (boids in space, SIMD sums over grid neighbors),
// "terrain" runs engine/crowd/planar_crowd on a height field (flow fields and ORCA in the ground plane). A backend
// holds both worlds and publishes the buffers of the active one; the buffers of the other have length 0.
// Initial state is written by scenarios.js for either backend. Steps are double-precision JavaScript against
// single-precision SIMD, and flocks and crowds are chaotic: the agreement check compares a short run with a tolerance.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { PALETTE_SIZE } from '../engine/crowd/appearance.js';
import * as flockModule from '../engine/crowd/flock3.js';
import * as flockHost from '../engine/crowd/flock3_host.js';
import { SOLID_FLOATS, writeWalkers } from '../engine/crowd/height_field.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';
import * as crowdHost from '../engine/crowd/planar_crowd_host.js';
import {
  FIELD_COUNT, FLOCK_SEARCH_DISTANCE, NEIGHBORS_PER_AGENT, SCENARIO_FLOCK, SCENARIO_LABELS, SCENARIO_TERRAIN, TERRAIN_SEARCH_DISTANCE,
  buildFlock, buildTerrain, flockBounds, terrainArena,
} from './scenarios.js';

const MODE_FLOCK = 0;
const HEAD_COLOR = 0xe8cdae;
const STATE_BUFFER_NAMES = [...new Set([...flockModule.STATE_BUFFER_NAMES, ...crowdModule.STATE_BUFFER_NAMES, 'heights', 'palette'])];
const DERIVED_NAMES = ['solids', 'bodies', 'heads', 'integration', 'clearance'];
const EMPTY_FLOATS = new Float32Array(0);
const EMPTY_UNSIGNED = new Uint32Array(0);
const EMPTY_BYTES = new Uint8Array(0);

/** An empty array of the type a buffer has. */
function emptyBufferFor(name) {
  if (crowdModule.AGENT_UNSIGNED_BUFFER_NAMES.includes(name)) {
    return EMPTY_UNSIGNED;
  }
  return name === 'baseCosts' || name === 'goals' ? EMPTY_BYTES : EMPTY_FLOATS;
}

/**
 * The JavaScript backend.
 *
 * @returns {any} a backend (see engine/core/backend.js)
 */
function createJsBackend() {
  const flock = flockModule.createFlock();
  const crowd = crowdModule.createPlanarCrowd();
  const flockValues = flockHost.createJsValues(flock);
  const crowdValues = crowdHost.createJsValues(crowd);
  let isFlock = true;
  let heights = EMPTY_FLOATS;
  let palette = new Float32Array(PALETTE_SIZE);
  const buffers = {};

  const refresh = () => {
    if (isFlock) {
      flock.refreshSolids();
    } else {
      writeWalkers(buffers.bodies, buffers.heads, crowd.layout, heights, crowd.positionX, crowd.positionY, crowd.velocityX,
        crowd.velocityY, crowd.radii, crowd.groups, crowd.states, palette, crowd.parameters[crowdModule.COLOR_MODE] | 0,
        1 / crowd.parameters[crowdModule.TOP_SPEED], HEAD_COLOR, crowd.agentCount);
    }
  };

  const backend = {
    name: BACKEND_JS,
    buffers,
    counts: {
      get boids() { return isFlock ? flock.boidCount : 0; },
      get walkers() { return isFlock ? 0 : crowd.agentCount; },
    },
    values: {
      get 'neighbor pairs'() { return (isFlock ? flockValues : crowdValues)['neighbor pairs']; },
      get 'average neighbors'() { return (isFlock ? flockValues : crowdValues)['average neighbors']; },
      get frightened() { return isFlock ? flock.frightened : 0; },
      get 'field cells updated'() { return isFlock ? 0 : crowd.cellsUpdated; },
      get arrivals() { return isFlock ? 0 : crowd.arrivals; },
    },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      isFlock = configuration.scenario !== SCENARIO_TERRAIN;
      for (const name of [...STATE_BUFFER_NAMES, ...DERIVED_NAMES]) {
        buffers[name] = emptyBufferFor(name);
      }
      if (isFlock) {
        const { low, high } = flockBounds(configuration.count);
        flock.allocate(configuration.count, low[0], low[1], low[2], high[0], high[1], high[2], FLOCK_SEARCH_DISTANCE);
        for (const name of flockModule.STATE_BUFFER_NAMES) {
          buffers[name] = flock[name];
        }
        buffers.solids = flock.solids;
        buildFlock(buffers, configuration);
      } else {
        const arena = terrainArena(configuration.count);
        crowd.allocate(configuration.count, arena.originX, arena.originY, arena.cellSize, arena.columns, arena.rows,
          FIELD_COUNT, TERRAIN_SEARCH_DISTANCE, NEIGHBORS_PER_AGENT);
        heights = new Float32Array((arena.columns + 1) * (arena.rows + 1));
        palette = new Float32Array(PALETTE_SIZE);
        for (const name of crowdModule.STATE_BUFFER_NAMES) {
          buffers[name] = crowd[name];
        }
        buffers.heights = heights;
        buffers.palette = palette;
        buffers.integration = crowd.integration;
        buffers.clearance = crowd.clearance;
        buffers.bodies = new Float32Array(configuration.count * SOLID_FLOATS);
        buffers.heads = new Float32Array(configuration.count * SOLID_FLOATS);
        buildTerrain(buffers, configuration);
      }
      backend.rebuild();
    },

    step(deltaSeconds) {
      if (isFlock) {
        flock.step(deltaSeconds);
      } else {
        crowd.step(deltaSeconds);
        refresh();
      }
    },

    /** After the host wrote a state or parameters: derives fields and instances again. */
    rebuild() {
      if (isFlock) {
        flock.parkUnused();
      } else {
        crowd.rebuildFields();
      }
      refresh();
    },
    refresh,

    exportState() {
      return { buffers, scalars: isFlock ? {} : crowdHost.exportJsScalars(crowd) };
    },

    importState(state) {
      copyBuffers(state.buffers, buffers, STATE_BUFFER_NAMES);
      if (!isFlock) {
        crowdHost.importJsScalars(crowd, state.scalars ?? {});
      }
      backend.rebuild();
    },

    dispose() {},
  };
  return backend;
}

/**
 * Wraps scene.wasm as a backend.
 *
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend
 */
function createWasmSceneBackend(module) {
  const isFlockMode = (exports) => exports.getMode() === MODE_FLOCK;
  const flockBuffers = flockHost.describeWasmBuffers();
  const crowdBuffers = crowdHost.describeWasmBuffers();
  /** A buffer that exists in one mode only has length 0 in the other; a shared name takes the active world's buffer. */
  const describe = (name) => {
    const ofFlock = flockBuffers[name];
    const ofCrowd = crowdBuffers[name];
    return {
      type: (ofFlock ?? ofCrowd).type,
      address: (exports) => {
        const description = isFlockMode(exports) ? ofFlock : ofCrowd;
        return description ? description.address(exports) : 0;
      },
      length: (exports) => {
        const description = isFlockMode(exports) ? ofFlock : ofCrowd;
        return description ? description.length(exports) : 0;
      },
    };
  };
  const buffers = {};
  for (const name of new Set([...Object.keys(flockBuffers), ...Object.keys(crowdBuffers)])) {
    buffers[name] = describe(name);
  }
  const walkerBuffer = (getter) => ({
    type: Float32Array,
    address: (exports) => (isFlockMode(exports) ? 0 : exports[getter]()),
    length: (exports) => (isFlockMode(exports) ? 0 : exports.getAgentCount() * SOLID_FLOATS),
  });
  buffers.bodies = walkerBuffer('getBodies');
  buffers.heads = walkerBuffer('getHeads');
  buffers.heights = {
    type: Float32Array,
    address: (exports) => (isFlockMode(exports) ? 0 : exports.getHeights()),
    length: (exports, configuration) => {
      const arena = terrainArena(configuration.count);
      return isFlockMode(exports) ? 0 : (arena.columns + 1) * (arena.rows + 1);
    },
  };
  const flockValues = flockHost.describeWasmValues();
  const crowdValues = crowdHost.describeWasmValues();

  const backend = createWasmBackend({
    module,
    buffers,
    counts: {
      boids: (exports) => (isFlockMode(exports) ? exports.getBoidCount() : 0),
      walkers: (exports) => (isFlockMode(exports) ? 0 : exports.getAgentCount()),
    },
    values: {
      'neighbor pairs': (exports) => (isFlockMode(exports) ? flockValues : crowdValues)['neighbor pairs'](exports),
      'average neighbors': (exports) => (isFlockMode(exports) ? flockValues : crowdValues)['average neighbors'](exports),
      frightened: (exports) => (isFlockMode(exports) ? exports.getFrightened() >>> 0 : 0),
      'field cells updated': (exports) => (isFlockMode(exports) ? 0 : exports.getCellsUpdated() >>> 0),
      arrivals: (exports) => (isFlockMode(exports) ? 0 : exports.getArrivals() >>> 0),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(exports, configuration) {
      if (configuration.scenario !== SCENARIO_TERRAIN) {
        const { low, high } = flockBounds(configuration.count);
        exports.allocateFlock(configuration.count, low[0], low[1], low[2], high[0], high[1], high[2], FLOCK_SEARCH_DISTANCE);
      } else {
        const arena = terrainArena(configuration.count);
        exports.allocateTerrain(configuration.count, arena.originX, arena.originY, arena.cellSize, arena.columns, arena.rows,
          FIELD_COUNT, TERRAIN_SEARCH_DISTANCE, NEIGHBORS_PER_AGENT);
      }
    },
    step(exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: (exports) => (isFlockMode(exports) ? {} : crowdHost.exportWasmScalars(exports)),
    importScalars(exports, scalars) {
      if (!isFlockMode(exports)) {
        crowdHost.importWasmScalars(exports, scalars);
      }
    },
    afterImport(exports) {
      exports.rebuild();
    },
  });
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    if (configuration.scenario !== SCENARIO_TERRAIN) {
      buildFlock(backend.buffers, configuration);
    } else {
      buildTerrain(backend.buffers, configuration);
    }
    module.exports.rebuild();
  };
  backend.rebuild = () => module.exports.rebuild();
  backend.refresh = () => module.exports.refresh();
  return backend;
}

/**
 * How far apart the two backends are after the short run: the share of agents beyond a tolerance, whether every
 * position is a number, and the neighbor statistics, which must nearly coincide.
 */
function compareWorlds(first, second) {
  const count = first.counts.boids + first.counts.walkers;
  const names = first.counts.boids > 0 ? ['positionX', 'positionY', 'positionZ'] : ['positionX', 'positionY'];
  const tolerance = 0.05;
  let apart = 0;
  let finite = true;
  for (let agent = 0; agent < count; agent += 1) {
    let close = true;
    for (const name of names) {
      const left = first.buffers[name][agent];
      const right = second.buffers[name][agent];
      finite = finite && Number.isFinite(left) && Number.isFinite(right);
      close = close && Math.abs(left - right) <= tolerance;
    }
    if (!close) {
      apart += 1;
    }
  }
  const pairsFirst = first.values['neighbor pairs'];
  const pairsSecond = second.values['neighbor pairs'];
  return {
    passed: finite && apart <= count * 0.002 && Math.abs(pairsFirst - pairsSecond) <= Math.max(pairsFirst, pairsSecond) * 0.002,
    agentsApart: apart,
    neighborPairs: [pairsFirst, pairsSecond],
  };
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-crowd-3d',
  title: 'Crowd 3D · flock and hill walkers',
  entityLabel: 'agents',
  counts: [2000, 4000, 8000, 16000, 32000, 64000],
  defaultCount: 16000,
  benchmarkCounts: [4000, 16000, 64000],
  fixedDeltaSeconds: 1 / 60,
  configuration: { scenario: SCENARIO_FLOCK, predators: 3 },
  variantLabel: 'scenario',
  variants: {
    [SCENARIO_FLOCK]: { label: SCENARIO_LABELS[SCENARIO_FLOCK], configuration: { scenario: SCENARIO_FLOCK } },
    [SCENARIO_TERRAIN]: { label: SCENARIO_LABELS[SCENARIO_TERRAIN], configuration: { scenario: SCENARIO_TERRAIN } },
  },
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  // WASM sums the boids rules in four single-precision lanes, JavaScript one neighbor after the other in double
  // precision; the difference grows with every step, so the run is short. A boid that sits exactly on the edge of a
  // neighborhood may count for one backend only, hence the small share of agents that may differ.
  agreement: {
    count: 4000,
    steps: 10,
    buffers: {
      positionX: { absoluteTolerance: 5e-3, relativeTolerance: 1e-4 },
      positionY: { absoluteTolerance: 5e-3, relativeTolerance: 1e-4 },
      positionZ: { absoluteTolerance: 5e-3, relativeTolerance: 1e-4 },
    },
    compare: compareWorlds,
  },
};
