// scene.js: the scene definition of the 2D crowd example — the JavaScript backend, the wrapper around scene.wasm and the benchmark description. No DOM use.
//
// Both backends run engine/crowd/planar_crowd (bokki and JavaScript) on the same buffers; scenarios.js writes the
// initial state into either. The step is natural double-precision JavaScript on one side and single-precision SIMD
// on the other, and a crowd is chaotic, so the agreement check compares a short run with a tolerance and the two
// integer-exact results: the flow fields and the number of agents.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { CIRCLE_FLOATS, PALETTE_SIZE, writeCircles } from '../engine/crowd/appearance.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';
import * as host from '../engine/crowd/planar_crowd_host.js';
import {
  FIELD_COUNT, NEIGHBORS_PER_AGENT, SCENARIO_LABELS, SCENARIO_NAMES, SEARCH_DISTANCE, arenaFor, buildScenario,
} from './scenarios.js';

const STATE_BUFFER_NAMES = [...crowdModule.STATE_BUFFER_NAMES, 'palette'];

/**
 * The JavaScript backend.
 *
 * @returns {any} a backend (see engine/core/backend.js)
 */
function createJsBackend() {
  const crowd = crowdModule.createPlanarCrowd();
  const buffers = { circles: new Float32Array(0), palette: new Float32Array(PALETTE_SIZE) };
  const refreshCircles = () => {
    writeCircles(buffers.circles, crowd.positionX, crowd.positionY, crowd.velocityX, crowd.velocityY, crowd.radii,
      crowd.groups, crowd.states, buffers.palette, crowd.parameters[crowdModule.COLOR_MODE] | 0,
      1 / crowd.parameters[crowdModule.TOP_SPEED], crowd.agentCount);
  };
  const publishBuffers = () => {
    for (const name of crowdModule.STATE_BUFFER_NAMES) {
      buffers[name] = crowd[name];
    }
    buffers.integration = crowd.integration;
    buffers.clearance = crowd.clearance;
  };

  const backend = {
    name: BACKEND_JS,
    buffers,
    counts: {
      get circles() { return crowd.agentCount; },
    },
    values: host.createJsValues(crowd),
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      const arena = arenaFor(configuration);
      crowd.allocate(configuration.count, arena.originX, arena.originY, arena.cellSize, arena.columns, arena.rows,
        FIELD_COUNT, SEARCH_DISTANCE, NEIGHBORS_PER_AGENT);
      buffers.circles = new Float32Array(configuration.count * CIRCLE_FLOATS);
      publishBuffers();
      buildScenario(buffers, configuration);
      backend.rebuild();
    },

    step(deltaSeconds) {
      crowd.step(deltaSeconds);
      refreshCircles();
    },

    /** After the host wrote walls, goals or parameters: derives the fields and the circles again. */
    rebuild() {
      crowd.rebuildFields();
      refreshCircles();
    },
    refreshCircles,

    exportState() {
      return { buffers, scalars: host.exportJsScalars(crowd) };
    },

    importState(state) {
      copyBuffers(state.buffers, buffers, STATE_BUFFER_NAMES);
      host.importJsScalars(crowd, state.scalars ?? {});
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
  const backend = createWasmBackend({
    module,
    buffers: {
      ...host.describeWasmBuffers(),
      circles: {
        type: Float32Array,
        address: (exports) => exports.getCircles(),
        length: (exports) => exports.getAgentCount() * CIRCLE_FLOATS,
      },
    },
    counts: {
      circles: (exports) => exports.getAgentCount(),
    },
    values: host.describeWasmValues(),
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(exports, configuration) {
      const arena = arenaFor(configuration);
      exports.allocate(configuration.count, arena.originX, arena.originY, arena.cellSize, arena.columns, arena.rows,
        FIELD_COUNT, SEARCH_DISTANCE, NEIGHBORS_PER_AGENT);
    },
    step(exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: host.exportWasmScalars,
    importScalars: host.importWasmScalars,
    afterImport(exports) {
      exports.rebuild();
    },
  });
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    buildScenario(backend.buffers, configuration);
    module.exports.rebuild();
  };
  backend.rebuild = () => module.exports.rebuild();
  backend.refreshCircles = () => module.exports.refreshCircles();
  return backend;
}

/**
 * The share of agents whose position differs by more than a tolerance, and what both backends must agree on exactly.
 */
function compareCrowds(first, second) {
  const count = first.counts.circles;
  const tolerance = 0.02;
  let apart = 0;
  let finite = true;
  for (let agent = 0; agent < count; agent += 1) {
    const offsetX = first.buffers.positionX[agent] - second.buffers.positionX[agent];
    const offsetY = first.buffers.positionY[agent] - second.buffers.positionY[agent];
    if (!(Math.abs(offsetX) <= tolerance && Math.abs(offsetY) <= tolerance)) {
      apart += 1;
    }
    finite = finite && Number.isFinite(first.buffers.positionX[agent]) && Number.isFinite(second.buffers.positionX[agent]);
  }
  const pairsFirst = first.values['neighbor pairs'];
  const pairsSecond = second.values['neighbor pairs'];
  const pairsClose = Math.abs(pairsFirst - pairsSecond) <= Math.max(pairsFirst, pairsSecond) * 0.001;
  return {
    passed: finite && apart <= count * 0.002 && pairsClose,
    agentsApart: apart,
    neighborPairs: [pairsFirst, pairsSecond],
    fieldCells: [first.values['field cells updated'], second.values['field cells updated']],
  };
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-crowd-2d',
  title: 'Crowd 2D · flow fields and ORCA',
  entityLabel: 'agents',
  counts: [2000, 5000, 10000, 20000, 40000, 80000],
  defaultCount: 20000,
  benchmarkCounts: [5000, 20000, 80000],
  fixedDeltaSeconds: 1 / 60,
  configuration: { scenario: SCENARIO_NAMES[0] },
  variantLabel: 'scenario',
  variants: Object.fromEntries(SCENARIO_NAMES.map((name) => [name, { label: SCENARIO_LABELS[name], configuration: { scenario: name } }])),
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  // Flow fields are computed with the same single-precision sums on both sides and must be equal bit for bit.
  // Agent motion is compared after a few steps: later, a neighbor that is in range for one backend and just out
  // of range for the other makes single agents take different sides, which is chaos and not an error.
  agreement: {
    count: 5000,
    steps: 30,
    buffers: {
      integration: { absoluteTolerance: 0, relativeTolerance: 0 },
      positionX: { absoluteTolerance: 2e-3, relativeTolerance: 1e-4 },
      positionY: { absoluteTolerance: 2e-3, relativeTolerance: 1e-4 },
    },
    compare: compareCrowds,
  },
};
