// scene.js: the scene definition of the 2D fluid example — a dam break in a box, on engine/fluid in both languages. No DOM use.
//
// Both backends start from the same bits (one JavaScript function writes the initial block into either one's buffers).
// The step is single precision with four-lane sums in WebAssembly and double precision with running sums in JavaScript,
// and a fluid is chaotic, so the buffers are compared after a few steps with a tolerance; over a longer run only
// invariants are compared: every particle finite and inside the box, and the same height of the center of mass.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { createRandom } from '../engine/core/random.js';
import * as appearance2d from '../engine/fluid/appearance2d.js';
import * as fluid2d from '../engine/fluid/fluid2d.js';

const CIRCLE_RADIUS = 0.3;
const SPEED_COLOR_SCALE = 0.5;
const FILL_FRACTION = 0.4;
const BLOCK_WIDTH_FRACTION = 0.5;
const ASPECT_RATIO = 2;
const JITTER = 0.02;
const STATE_BUFFER_NAMES = ['positionX', 'positionY', 'velocityX', 'velocityY'];
const INVARIANT_STEPS = 240;

/**
 * @param {number} count
 * @returns {{ width: number, height: number }} the box that the fluid fills to FILL_FRACTION at rest
 */
function containerFor(count) {
  const area = (count * fluid2d.REST_SPACING * fluid2d.REST_SPACING) / FILL_FRACTION;
  const height = Math.ceil(Math.sqrt(area / ASPECT_RATIO));
  return { width: height * ASPECT_RATIO, height };
}

/**
 * Writes the dam: a block of particles at rest spacing against the left wall.
 *
 * @param {Record<string, Float32Array>} buffers
 * @param {{ count: number, seed: number }} configuration
 */
function fillInitialState(buffers, configuration) {
  const { positionX, positionY, velocityX, velocityY } = buffers;
  const { count } = configuration;
  const { width } = containerFor(count);
  const random = createRandom(configuration.seed);
  const spacing = fluid2d.REST_SPACING;
  const perRow = Math.max(1, Math.floor((width * BLOCK_WIDTH_FRACTION) / spacing));
  for (let index = 0; index < count; index += 1) {
    positionX[index] = spacing * (0.6 + (index % perRow)) + random.range(-JITTER, JITTER);
    positionY[index] = spacing * (0.6 + Math.floor(index / perRow)) + random.range(-JITTER, JITTER);
    velocityX[index] = 0;
    velocityY[index] = 0;
  }
}

/**
 * @typedef {Object} FluidControls
 * @property {number} gravityX
 * @property {number} gravityY
 * @property {number} substeps
 * @property {number} iterations
 * @property {number} viscosity
 * @property {boolean} pointerActive
 * @property {number} pointerX
 * @property {number} pointerY
 * @property {number} pointerVelocityX
 * @property {number} pointerVelocityY
 */

/**
 * @returns {any} a backend (see engine/core/backend.js) with applyControls(controls)
 */
function createJsBackend() {
  let fluid = new fluid2d.Fluid2();
  let circles = new Float32Array(0);
  const refreshCircles = () => appearance2d.writeCircles(fluid, circles, CIRCLE_RADIUS, SPEED_COLOR_SCALE);

  return {
    name: BACKEND_JS,
    buffers: {
      get positionX() { return fluid.positionX; },
      get positionY() { return fluid.positionY; },
      get velocityX() { return fluid.velocityX; },
      get velocityY() { return fluid.velocityY; },
      get circles() { return circles; },
    },
    counts: {
      get circles() { return fluid.count; },
    },
    values: {
      get 'neighbor pairs'() { return fluid.pairCount; },
      get substeps() { return fluid.substeps; },
      get iterations() { return fluid.iterations; },
    },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      const { width, height } = containerFor(configuration.count);
      fluid = new fluid2d.Fluid2();
      fluid2d.initialize(fluid, configuration.count, width, height);
      circles = new Float32Array(configuration.count * appearance2d.CIRCLE_FLOATS);
      fillInitialState(this.buffers, configuration);
      refreshCircles();
    },

    step(deltaSeconds) {
      fluid2d.step(fluid, deltaSeconds);
      refreshCircles();
    },

    /** @param {FluidControls} controls */
    applyControls(controls) {
      fluid.gravityX = controls.gravityX;
      fluid.gravityY = controls.gravityY;
      fluid.substeps = controls.substeps;
      fluid.iterations = controls.iterations;
      fluid.viscosity = controls.viscosity;
      fluid.pointerActive = controls.pointerActive ? 1 : 0;
      fluid.pointerX = controls.pointerX;
      fluid.pointerY = controls.pointerY;
      fluid.pointerVelocityX = controls.pointerVelocityX;
      fluid.pointerVelocityY = controls.pointerVelocityY;
    },

    exportState() {
      return { buffers: this.buffers, scalars: {} };
    },

    importState(state) {
      copyBuffers(state.buffers, this.buffers, STATE_BUFFER_NAMES);
      refreshCircles();
    },

    dispose() {},
  };
}

/**
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend with applyControls(controls)
 */
function createWasmSceneBackend(module) {
  const stateBuffer = (addressExport) => ({
    type: Float32Array,
    address: (exports) => exports[addressExport](),
    length: (exports) => exports.getCapacity(),
  });
  const backend = createWasmBackend({
    module,
    buffers: {
      positionX: stateBuffer('getPositionX'),
      positionY: stateBuffer('getPositionY'),
      velocityX: stateBuffer('getVelocityX'),
      velocityY: stateBuffer('getVelocityY'),
      circles: {
        type: Float32Array,
        address: (exports) => exports.getCircles(),
        length: (exports) => exports.getParticleCount() * appearance2d.CIRCLE_FLOATS,
      },
    },
    counts: {
      circles: (exports) => exports.getParticleCount(),
    },
    values: {
      'neighbor pairs': (exports) => exports.getPairCount() >>> 0,
      substeps: (exports) => exports.getSubsteps(),
      iterations: (exports) => exports.getIterations(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(exports, configuration) {
      const { width, height } = containerFor(configuration.count);
      exports.initialize(configuration.count, width, height);
    },
    step(exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    afterImport(exports) {
      exports.refreshCircles();
    },
  });
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    fillInitialState(backend.buffers, configuration);
    module.exports.refreshCircles();
  };
  /** @param {FluidControls} controls */
  backend.applyControls = (controls) => {
    const { exports } = module;
    exports.setGravity(controls.gravityX, controls.gravityY);
    exports.setSolver(controls.substeps, controls.iterations, controls.viscosity);
    exports.setPointer(controls.pointerActive ? 1 : 0, controls.pointerX, controls.pointerY,
      controls.pointerVelocityX, controls.pointerVelocityY);
  };
  return backend;
}

/**
 * @param {any} backend
 * @param {{ width: number, height: number }} container
 * @returns {{ inside: boolean, centerHeight: number }}
 */
function measure(backend, container) {
  const { positionX, positionY } = backend.buffers;
  const count = backend.counts.circles;
  let inside = true;
  let heightSum = 0;
  for (let index = 0; index < count; index += 1) {
    const x = positionX[index];
    const y = positionY[index];
    inside = inside && x >= 0 && x <= container.width && y >= 0 && y <= container.height;
    heightSum += y;
  }
  return { inside, centerHeight: heightSum / count };
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-fluid-2d',
  title: 'Fluid 2D · position-based particles',
  entityLabel: 'particles',
  counts: [2000, 4000, 8000, 16000, 32000, 64000, 128000],
  defaultCount: 16000,
  benchmarkCounts: [4000, 16000, 64000],
  fixedDeltaSeconds: 1 / 60,
  configuration: {},
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  containerFor,
  agreement: {
    count: 4000,
    steps: 8,
    buffers: {
      positionX: { absoluteTolerance: 2e-3, relativeTolerance: 1e-3 },
      positionY: { absoluteTolerance: 2e-3, relativeTolerance: 1e-3 },
    },
    compare(first, second) {
      for (let index = 0; index < INVARIANT_STEPS; index += 1) {
        first.step(1 / 60);
        second.step(1 / 60);
      }
      const container = containerFor(first.counts.circles);
      const firstMeasure = measure(first, container);
      const secondMeasure = measure(second, container);
      const heightDifference = Math.abs(firstMeasure.centerHeight - secondMeasure.centerHeight) / container.height;
      return {
        passed: firstMeasure.inside && secondMeasure.inside && heightDifference < 0.03,
        steps: INVARIANT_STEPS,
        centerHeights: [firstMeasure.centerHeight, secondMeasure.centerHeight],
        heightDifference,
      };
    },
  },
};
