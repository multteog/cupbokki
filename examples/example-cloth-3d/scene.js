// scene.js: the scene definition of the 3D cloth example — one cloth held by its four corners above a resting and a
// circling sphere, in a gusting wind, on engine/cloth in both languages. No DOM use.
//
// Both backends lay the cloth out with the same single-precision arithmetic and one JavaScript function pins the corners in
// either one's buffers. The step is single precision in WebAssembly and double precision in JavaScript, with the constraints
// solved in the same order, so the buffers are compared after a few steps with a tolerance; over a longer run only
// invariants are compared: no particle below the ground or far away, and the same mean height.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import * as trigonometry from '../common/math/trigonometry.js';
import * as clothModule from '../engine/cloth/cloth.js';
import * as mesh from '../engine/cloth/mesh.js';

const round = Math.fround;
const CLOTH_SIZE = 10;
const CLOTH_HEIGHT = 7;
const PIN_INSET = 0.07;
const STRETCH_COLOR_SCALE = 150;
const SPHERE_FLOATS = 12;
const SPHERE_COUNT = 2;
const RESTING_SPHERE = [0, 1.6, 0, 1.6];
const CIRCLING_RADIUS = round(1.7);
const CIRCLING_HEIGHT = round(5.0);
const CIRCLING_ORBIT = round(2.6);
const CIRCLING_RATE = round(0.7);
const GUST_RATE = round(1.1);
const WIND_DIRECTION = [round(0.8), round(0.25), round(0.55)];
const SPHERE_COLORS = [0x6fb1f0, 0x8fd694];
const STATE_BUFFER_NAMES = ['positionX', 'positionY', 'positionZ', 'previousX', 'previousY', 'previousZ', 'inverseMass'];
const INVARIANT_STEPS = 180;

/**
 * @param {number} count particles
 * @returns {number} particles along one side of the square cloth
 */
function sideFor(count) {
  return Math.max(8, Math.round(Math.sqrt(count)));
}

/**
 * @param {number} side
 * @returns {number[]} the particle indices of the four corner patches, each side / 32 particles square
 */
function cornerIndices(side) {
  const patch = Math.max(1, side >> 5);
  const indices = [];
  for (let row = 0; row < patch; row += 1) {
    for (let column = 0; column < patch; column += 1) {
      const farRow = side - 1 - row;
      const farColumn = side - 1 - column;
      indices.push(row * side + column, row * side + farColumn, farRow * side + column, farRow * side + farColumn);
    }
  }
  return indices;
}

/**
 * Pins the four corner patches a little inward of where the flat cloth has them, so the cloth hangs slack.
 *
 * @param {Record<string, Float32Array>} buffers
 * @param {number} side
 */
function pinCorners(buffers, side) {
  for (const index of cornerIndices(side)) {
    buffers.positionX[index] *= 1 - PIN_INSET;
    buffers.positionZ[index] *= 1 - PIN_INSET;
    buffers.previousX[index] = buffers.positionX[index];
    buffers.previousZ[index] = buffers.positionZ[index];
    buffers.inverseMass[index] = 0;
  }
}

/**
 * Lets the corners go (or holds them where they are now).
 *
 * @param {any} backend
 * @param {boolean} pinned
 */
function setCornersPinned(backend, pinned) {
  const side = sideFor(backend.counts.particles);
  for (const index of cornerIndices(side)) {
    backend.buffers.inverseMass[index] = pinned ? 0 : 1;
  }
}

/**
 * @typedef {Object} ClothControls
 * @property {number} substeps
 * @property {number} iterations
 * @property {number} windStrength
 */

/**
 * @returns {any} a backend (see engine/core/backend.js) with applyControls(controls)
 */
function createJsBackend() {
  let cloth = new clothModule.Cloth();
  let time = 0;
  let windStrength = round(6);
  let vertices = new Float32Array(0);
  let colors = new Float32Array(0);
  let indices = new Uint32Array(0);
  const spheres = new Float32Array(SPHERE_COUNT * SPHERE_FLOATS);

  const placeScene = () => {
    const angle = round(time * CIRCLING_RATE);
    clothModule.setSphere(cloth, 0, RESTING_SPHERE[0], RESTING_SPHERE[1], RESTING_SPHERE[2], RESTING_SPHERE[3]);
    clothModule.setSphere(cloth, 1, round(CIRCLING_ORBIT * trigonometry.cos(angle)), CIRCLING_HEIGHT,
      round(CIRCLING_ORBIT * trigonometry.sin(angle)), CIRCLING_RADIUS);
    cloth.sphereCount = SPHERE_COUNT;
    const gust = round(windStrength * round(0.65 + round(0.35 * trigonometry.sin(round(time * GUST_RATE)))));
    cloth.windX = round(WIND_DIRECTION[0] * gust);
    cloth.windY = round(WIND_DIRECTION[1] * gust);
    cloth.windZ = round(WIND_DIRECTION[2] * gust);
  };

  const refreshOutputs = () => {
    mesh.writeVertices(cloth, vertices, colors, STRETCH_COLOR_SCALE);
    for (let sphere = 0; sphere < SPHERE_COUNT; sphere += 1) {
      const instance = sphere * SPHERE_FLOATS;
      // Drawn a little smaller than they collide, so the cloth's flat triangles do not cut into them.
      const radius = cloth.sphereRadius[sphere] * 0.97;
      spheres[instance] = cloth.sphereX[sphere];
      spheres[instance + 1] = cloth.sphereY[sphere];
      spheres[instance + 2] = cloth.sphereZ[sphere];
      spheres[instance + 3] = SPHERE_COLORS[sphere];
      spheres[instance + 4] = radius;
      spheres[instance + 5] = radius;
      spheres[instance + 6] = radius;
      spheres[instance + 11] = 1;
    }
  };

  return {
    name: BACKEND_JS,
    buffers: {
      get positionX() { return cloth.positionX; },
      get positionY() { return cloth.positionY; },
      get positionZ() { return cloth.positionZ; },
      get previousX() { return cloth.previousX; },
      get previousY() { return cloth.previousY; },
      get previousZ() { return cloth.previousZ; },
      get inverseMass() { return cloth.inverseMass; },
      get vertices() { return vertices; },
      get colors() { return colors; },
      get indices() { return indices; },
      get spheres() { return spheres; },
    },
    counts: {
      get particles() { return cloth.count; },
      get indices() { return mesh.indexCount(cloth); },
      get spheres() { return SPHERE_COUNT; },
    },
    values: {
      get constraints() { return clothModule.constraintCount(cloth); },
      get iterations() { return cloth.substeps * cloth.iterations; },
    },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      const side = sideFor(configuration.count);
      cloth = new clothModule.Cloth();
      const half = round(CLOTH_SIZE / 2);
      clothModule.initialize(cloth, side, side, round(CLOTH_SIZE / (side - 1)), -half, CLOTH_HEIGHT, -half);
      pinCorners(this.buffers, side);
      time = 0;
      vertices = new Float32Array(cloth.count * 3);
      colors = new Float32Array(cloth.count);
      indices = new Uint32Array(mesh.indexCount(cloth));
      mesh.writeIndices(cloth, indices);
      placeScene();
      refreshOutputs();
    },

    step(deltaSeconds) {
      time = round(time + deltaSeconds);
      placeScene();
      clothModule.step(cloth, deltaSeconds);
      refreshOutputs();
    },

    /** @param {ClothControls} controls */
    applyControls(controls) {
      cloth.substeps = controls.substeps;
      cloth.iterations = controls.iterations;
      windStrength = round(controls.windStrength);
    },

    exportState() {
      return { buffers: this.buffers, scalars: { time } };
    },

    importState(state) {
      copyBuffers(state.buffers, this.buffers, STATE_BUFFER_NAMES);
      time = round(state.scalars.time);
      placeScene();
      refreshOutputs();
    },

    dispose() {},
  };
}

/**
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend with applyControls(controls)
 */
function createWasmSceneBackend(module) {
  const particleBuffer = (addressExport) => ({
    type: Float32Array,
    address: (exports) => exports[addressExport](),
    length: (exports) => exports.getParticleCount(),
  });
  const backend = createWasmBackend({
    module,
    buffers: {
      positionX: particleBuffer('getPositionX'),
      positionY: particleBuffer('getPositionY'),
      positionZ: particleBuffer('getPositionZ'),
      previousX: particleBuffer('getPreviousX'),
      previousY: particleBuffer('getPreviousY'),
      previousZ: particleBuffer('getPreviousZ'),
      inverseMass: particleBuffer('getInverseMass'),
      vertices: {
        type: Float32Array,
        address: (exports) => exports.getVertices(),
        length: (exports) => exports.getParticleCount() * 3,
      },
      colors: particleBuffer('getColors'),
      indices: {
        type: Uint32Array,
        address: (exports) => exports.getIndices(),
        length: (exports) => exports.getIndexCount(),
      },
      spheres: {
        type: Float32Array,
        address: (exports) => exports.getSpheres(),
        length: () => SPHERE_COUNT * SPHERE_FLOATS,
      },
    },
    counts: {
      particles: (exports) => exports.getParticleCount(),
      indices: (exports) => exports.getIndexCount(),
      spheres: () => SPHERE_COUNT,
    },
    values: {
      constraints: (exports) => exports.getConstraintCount(),
      iterations: (exports) => exports.getIterationCount(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(exports, configuration) {
      const side = sideFor(configuration.count);
      exports.initialize(side, CLOTH_SIZE, CLOTH_HEIGHT);
    },
    step(exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: (exports) => ({ time: exports.getTime() }),
    importScalars(exports, scalars) {
      exports.setTime(scalars.time);
    },
    afterImport(exports) {
      exports.refreshOutputs();
    },
  });
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    pinCorners(backend.buffers, sideFor(configuration.count));
    module.exports.refreshOutputs();
  };
  /** @param {ClothControls} controls */
  backend.applyControls = (controls) => {
    module.exports.setControls(controls.substeps, controls.iterations, controls.windStrength);
  };
  return backend;
}

/**
 * @param {any} backend
 * @returns {{ bounded: boolean, meanHeight: number }}
 */
function measure(backend) {
  const { positionX, positionY, positionZ } = backend.buffers;
  const count = backend.counts.particles;
  let bounded = true;
  let heightSum = 0;
  for (let index = 0; index < count; index += 1) {
    const y = positionY[index];
    bounded = bounded && y >= 0 && y < 2 * CLOTH_HEIGHT && Math.abs(positionX[index]) < CLOTH_SIZE && Math.abs(positionZ[index]) < CLOTH_SIZE;
    heightSum += y;
  }
  return { bounded, meanHeight: heightSum / count };
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-cloth-3d',
  title: 'Cloth 3D · position-based constraints',
  entityLabel: 'particles',
  counts: [1024, 4096, 16384, 36864, 65536, 147456, 262144],
  defaultCount: 16384,
  benchmarkCounts: [4096, 16384, 65536],
  fixedDeltaSeconds: 1 / 60,
  configuration: {},
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  // The cloth is square: the count is a side squared.
  snapCount: (count) => sideFor(count) ** 2,
  sideFor,
  setCornersPinned,
  clothSize: CLOTH_SIZE,
  clothHeight: CLOTH_HEIGHT,
  agreement: {
    count: 4096,
    steps: 10,
    buffers: {
      positionX: { absoluteTolerance: 2e-3, relativeTolerance: 1e-3 },
      positionY: { absoluteTolerance: 2e-3, relativeTolerance: 1e-3 },
      positionZ: { absoluteTolerance: 2e-3, relativeTolerance: 1e-3 },
    },
    compare(first, second) {
      for (let index = 0; index < INVARIANT_STEPS; index += 1) {
        first.step(1 / 60);
        second.step(1 / 60);
      }
      const firstMeasure = measure(first);
      const secondMeasure = measure(second);
      const heightDifference = Math.abs(firstMeasure.meanHeight - secondMeasure.meanHeight);
      return {
        passed: firstMeasure.bounded && secondMeasure.bounded && heightDifference < 0.15
          && first.buffers.indices.length === second.buffers.indices.length,
        steps: INVARIANT_STEPS,
        meanHeights: [firstMeasure.meanHeight, secondMeasure.meanHeight],
        heightDifference,
      };
    },
  },
};
