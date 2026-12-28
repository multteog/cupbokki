// planar_crowd_host.js: what a scene.js needs to present a planar crowd as a backend — the buffer descriptions of the WASM side, the scalars that travel with the state, and the status values.
//
// A scene.bokki that uses crowd/planar_crowd.bokki exports the getters named in WASM_GETTERS plus getAgentCount,
// getCapacity, getCellCount, getFieldCount, getStepIndex, setStepIndex, getFieldCursor, setFieldCursor, getArrivals,
// setArrivals, getPairsExamined, getNeighborLinks, getCellsUpdated, getWallContacts and rebuild.

import { PALETTE_SIZE } from './appearance.js';
import {
  AGENT_FLOAT_BUFFER_NAMES, AGENT_UNSIGNED_BUFFER_NAMES, PARAMETER_COUNT,
} from './planar_crowd.js';

const WASM_GETTERS = {
  positionX: 'getPositionX',
  positionY: 'getPositionY',
  velocityX: 'getVelocityX',
  velocityY: 'getVelocityY',
  goalX: 'getGoalX',
  goalY: 'getGoalY',
  homeX: 'getHomeX',
  homeY: 'getHomeY',
  wanderX: 'getWanderX',
  wanderY: 'getWanderY',
  radii: 'getRadii',
  maximumSpeeds: 'getMaximumSpeeds',
  stateTimers: 'getStateTimers',
  groups: 'getGroups',
  routes: 'getRoutes',
  states: 'getStates',
};

/**
 * The buffer descriptions of a planar crowd for createWasmBackend.
 *
 * @returns {Record<string, import('../core/backend.js').WasmBufferDescription>}
 */
export function describeWasmBuffers() {
  const descriptions = {};
  for (const name of AGENT_FLOAT_BUFFER_NAMES) {
    descriptions[name] = {
      type: Float32Array,
      address: (exports) => exports[WASM_GETTERS[name]](),
      length: (exports) => exports.getCapacity(),
    };
  }
  for (const name of AGENT_UNSIGNED_BUFFER_NAMES) {
    descriptions[name] = {
      type: Uint32Array,
      address: (exports) => exports[WASM_GETTERS[name]](),
      length: (exports) => exports.getCapacity(),
    };
  }
  descriptions.baseCosts = {
    type: Uint8Array,
    address: (exports) => exports.getBaseCosts(),
    length: (exports) => exports.getCellCount(),
  };
  descriptions.goals = {
    type: Uint8Array,
    address: (exports) => exports.getGoals(),
    length: (exports) => exports.getCellCount() * exports.getFieldCount(),
  };
  descriptions.parameters = {
    type: Float32Array,
    address: (exports) => exports.getParameters(),
    length: () => PARAMETER_COUNT,
  };
  descriptions.palette = {
    type: Float32Array,
    address: (exports) => exports.getPalette(),
    length: () => PALETTE_SIZE,
  };
  descriptions.integration = {
    type: Float32Array,
    address: (exports) => exports.getIntegration(),
    length: (exports) => exports.getCellCount() * exports.getFieldCount(),
  };
  descriptions.clearance = {
    type: Float32Array,
    address: (exports) => exports.getClearance(),
    length: (exports) => exports.getCellCount(),
  };
  return descriptions;
}

/** @returns {Record<string, (exports: any) => number>} the status values of the WASM side */
export function describeWasmValues() {
  return {
    'neighbor pairs': (exports) => exports.getPairsExamined() >>> 0,
    'average neighbors': (exports) => (exports.getNeighborLinks() >>> 0) / Math.max(1, exports.getAgentCount() >>> 0),
    'field cells updated': (exports) => exports.getCellsUpdated() >>> 0,
    'wall contacts': (exports) => exports.getWallContacts() >>> 0,
    arrivals: (exports) => exports.getArrivals() >>> 0,
  };
}

/**
 * The same status values for a JavaScript crowd.
 *
 * @param {any} crowd from createPlanarCrowd
 * @returns {Record<string, number>} live getters
 */
export function createJsValues(crowd) {
  return {
    get 'neighbor pairs'() { return crowd.pairsExamined; },
    get 'average neighbors'() { return crowd.neighborLinks / Math.max(1, crowd.agentCount); },
    get 'field cells updated'() { return crowd.cellsUpdated; },
    get 'wall contacts'() { return crowd.wallContacts; },
    get arrivals() { return crowd.arrivals; },
  };
}

/** @param {any} exports @returns {Record<string, number>} */
export function exportWasmScalars(exports) {
  return {
    stepIndex: exports.getStepIndex() >>> 0,
    fieldCursor: exports.getFieldCursor() >>> 0,
    arrivals: exports.getArrivals() >>> 0,
  };
}

/** @param {any} exports @param {Record<string, number>} scalars */
export function importWasmScalars(exports, scalars) {
  exports.setStepIndex(scalars.stepIndex ?? 0);
  exports.setFieldCursor(scalars.fieldCursor ?? 0);
  exports.setArrivals(scalars.arrivals ?? 0);
}

/** @param {any} crowd @returns {Record<string, number>} */
export function exportJsScalars(crowd) {
  return { stepIndex: crowd.stepIndex, fieldCursor: crowd.fieldCursor, arrivals: crowd.arrivals };
}

/** @param {any} crowd @param {Record<string, number>} scalars */
export function importJsScalars(crowd, scalars) {
  crowd.stepIndex = scalars.stepIndex ?? 0;
  crowd.fieldCursor = scalars.fieldCursor ?? 0;
  crowd.arrivals = scalars.arrivals ?? 0;
}
