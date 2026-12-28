// flock3_host.js: what a scene.js needs to present a flock (flock3) as a backend — the buffer descriptions of the WASM side and the status values.
//
// A scene.bokki that uses crowd/flock3.bokki exports getBoidPositionX … getBoidVelocityZ, getObstacles, getPredators,
// getColors, getFlockParameters, getBoidCount, getBoidCapacity, getSolids, getFlockPairsExamined, getFlockNeighborLinks and
// getFrightened.

import { OBSTACLE_FLOATS } from './boids3.js';
import {
  BOID_BUFFER_NAMES, COLOR_COUNT, MAXIMUM_OBSTACLES, MAXIMUM_PREDATORS, PARAMETER_COUNT, SOLID_FLOATS,
} from './flock3.js';

/**
 * The buffer descriptions of a flock for createWasmBackend.
 *
 * @returns {Record<string, import('../core/backend.js').WasmBufferDescription>}
 */
export function describeWasmBuffers() {
  const descriptions = {};
  for (const name of BOID_BUFFER_NAMES) {
    const getter = `getBoid${name[0].toUpperCase()}${name.slice(1)}`;
    descriptions[name] = {
      type: Float32Array,
      address: (exports) => exports[getter](),
      length: (exports) => exports.getBoidCapacity(),
    };
  }
  descriptions.obstacles = {
    type: Float32Array,
    address: (exports) => exports.getObstacles(),
    length: () => MAXIMUM_OBSTACLES * OBSTACLE_FLOATS,
  };
  descriptions.predators = {
    type: Float32Array,
    address: (exports) => exports.getPredators(),
    length: () => MAXIMUM_PREDATORS * 6,
  };
  descriptions.colors = {
    type: Float32Array,
    address: (exports) => exports.getColors(),
    length: () => COLOR_COUNT,
  };
  descriptions.parameters = {
    type: Float32Array,
    address: (exports) => exports.getFlockParameters(),
    length: () => PARAMETER_COUNT,
  };
  descriptions.solids = {
    type: Float32Array,
    address: (exports) => exports.getSolids(),
    length: (exports) => exports.getBoidCapacity() * SOLID_FLOATS,
  };
  return descriptions;
}

/** @returns {Record<string, (exports: any) => number>} the status values of the WASM side */
export function describeWasmValues() {
  return {
    'neighbor pairs': (exports) => exports.getFlockPairsExamined() >>> 0,
    'average neighbors': (exports) => (exports.getFlockNeighborLinks() >>> 0) / Math.max(1, exports.getBoidCount() >>> 0),
    frightened: (exports) => exports.getFrightened() >>> 0,
  };
}

/**
 * The same status values for a JavaScript flock.
 *
 * @param {any} flock from createFlock
 * @returns {Record<string, number>} live getters
 */
export function createJsValues(flock) {
  return {
    get 'neighbor pairs'() { return flock.pairsExamined; },
    get 'average neighbors'() { return flock.neighborLinks / Math.max(1, flock.boidCount); },
    get frightened() { return flock.frightened; },
  };
}
