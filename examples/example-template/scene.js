// scene.js: the scene definition of the template example — its JavaScript backend,
// the wrapper around scene.wasm, and what the benchmark needs to know. No DOM use,
// so tools/bench.js can import it in Node. Copy this file as the pattern.
//
// The simulation: gravity between every pair of particles in 2D, O(n²) per step.
// Buffer layouts are identical in both backends (see scene.bokki).

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { packColor } from '../engine/core/color.js';
import { createRandom } from '../engine/core/random.js';

const GRAVITY = 1.0;
const SOFTENING_SQUARED = 1.0;
const CIRCLE_FLOATS = 4;
const DISC_RADIUS = 100;
const CENTRAL_MASS = 500;
const DISC_MASS = 500;

const STATE_BUFFER_NAMES = ['positionX', 'positionY', 'velocityX', 'velocityY', 'mass'];

/**
 * @param {number} count
 * @returns {number} count rounded up to a multiple of 4 (the SIMD width)
 */
function capacityFor(count) {
  return (count + 3) & ~3;
}

/**
 * Writes the initial state — a rotating disc around a heavy center — into the
 * state buffers of either backend. One function for both, so they start equal.
 *
 * @param {Record<string, Float32Array>} buffers
 * @param {{ count: number, seed: number }} configuration
 */
function fillInitialState(buffers, configuration) {
  const { positionX, positionY, velocityX, velocityY, mass } = buffers;
  const random = createRandom(configuration.seed);
  const { count } = configuration;
  positionX[0] = 0;
  positionY[0] = 0;
  velocityX[0] = 0;
  velocityY[0] = 0;
  mass[0] = CENTRAL_MASS;
  const meanMass = DISC_MASS / Math.max(1, count - 1);
  for (let index = 1; index < count; index += 1) {
    const fraction = Math.sqrt(random.range(0.002, 1));
    const radius = DISC_RADIUS * fraction;
    const angle = random.range(0, 2 * Math.PI);
    const enclosedMass = CENTRAL_MASS + DISC_MASS * fraction * fraction;
    const speed = Math.sqrt((GRAVITY * enclosedMass * radius * radius) / Math.pow(radius * radius + SOFTENING_SQUARED, 1.5));
    positionX[index] = radius * Math.cos(angle);
    positionY[index] = radius * Math.sin(angle);
    velocityX[index] = -speed * Math.sin(angle) + random.range(-0.15, 0.15);
    velocityY[index] = speed * Math.cos(angle) + random.range(-0.15, 0.15);
    mass[index] = meanMass * random.range(0.25, 1.75);
  }
}

/**
 * Fills radius and color of the circle instances; both depend on the mass only.
 *
 * @param {Float32Array} circles x, y, radius, color per particle
 * @param {Float32Array} mass
 * @param {number} count
 */
function fillCircleAppearance(circles, mass, count) {
  const meanMass = DISC_MASS / Math.max(1, count - 1);
  const baseRadius = Math.min(1.2, 32 / Math.sqrt(count));
  for (let index = 0; index < count; index += 1) {
    const relative = mass[index] / meanMass;
    const isCenter = index === 0;
    const shade = isCenter ? 1 : 0.45 + 0.3 * Math.min(1.75, relative);
    circles[index * CIRCLE_FLOATS + 2] = isCenter ? 2.2 : baseRadius * (0.6 + 0.4 * Math.cbrt(relative));
    circles[index * CIRCLE_FLOATS + 3] = isCenter ? packColor(1.0, 0.72, 0.2) : packColor(shade * 0.75, shade * 0.86, shade);
  }
}

/**
 * The JavaScript backend: the same algorithm as scene.bokki, written the way one
 * writes fast JavaScript — typed arrays, locals hoisted out of the inner loop, no
 * allocation while stepping.
 *
 * @returns {any} a backend (see engine/core/backend.js)
 */
function createJsBackend() {
  let count = 0;
  let capacity = 0;
  let pairCount = 0;
  const buffers = {
    positionX: new Float32Array(0),
    positionY: new Float32Array(0),
    velocityX: new Float32Array(0),
    velocityY: new Float32Array(0),
    mass: new Float32Array(0),
    circles: new Float32Array(0),
  };
  let accelerationX = new Float32Array(0);
  let accelerationY = new Float32Array(0);

  const writeCirclePositions = () => {
    const { positionX, positionY, circles } = buffers;
    for (let index = 0; index < count; index += 1) {
      circles[index * CIRCLE_FLOATS] = positionX[index];
      circles[index * CIRCLE_FLOATS + 1] = positionY[index];
    }
  };

  const backend = {
    name: BACKEND_JS,
    buffers,
    counts: {
      get circles() { return count; },
    },
    values: {
      get pairs() { return pairCount; },
    },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      count = configuration.count;
      capacity = capacityFor(count);
      for (const name of STATE_BUFFER_NAMES) {
        buffers[name] = new Float32Array(capacity);
      }
      buffers.circles = new Float32Array(count * CIRCLE_FLOATS);
      accelerationX = new Float32Array(capacity);
      accelerationY = new Float32Array(capacity);
      fillInitialState(buffers, configuration);
      fillCircleAppearance(buffers.circles, buffers.mass, count);
      writeCirclePositions();
    },

    step(deltaSeconds) {
      const { positionX, positionY, velocityX, velocityY, mass } = buffers;
      for (let first = 0; first < count; first += 1) {
        const firstX = positionX[first];
        const firstY = positionY[first];
        let sumX = 0;
        let sumY = 0;
        for (let second = 0; second < count; second += 1) {
          const deltaX = positionX[second] - firstX;
          const deltaY = positionY[second] - firstY;
          const distanceSquared = deltaX * deltaX + deltaY * deltaY + SOFTENING_SQUARED;
          const strength = mass[second] / (distanceSquared * Math.sqrt(distanceSquared));
          sumX += deltaX * strength;
          sumY += deltaY * strength;
        }
        accelerationX[first] = sumX * GRAVITY;
        accelerationY[first] = sumY * GRAVITY;
      }
      for (let index = 0; index < count; index += 1) {
        const newVelocityX = velocityX[index] + accelerationX[index] * deltaSeconds;
        const newVelocityY = velocityY[index] + accelerationY[index] * deltaSeconds;
        velocityX[index] = newVelocityX;
        velocityY[index] = newVelocityY;
        positionX[index] += newVelocityX * deltaSeconds;
        positionY[index] += newVelocityY * deltaSeconds;
      }
      writeCirclePositions();
      pairCount = count * count;
    },

    exportState() {
      return { buffers, scalars: {} };
    },

    importState(state) {
      copyBuffers(state.buffers, buffers, STATE_BUFFER_NAMES);
      fillCircleAppearance(buffers.circles, buffers.mass, count);
      writeCirclePositions();
    },

    dispose() {},
  };
  return backend;
}

/**
 * Wraps scene.wasm as a backend. The module owns every buffer; JavaScript sees
 * them as views onto its linear memory.
 *
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend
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
      mass: stateBuffer('getMass'),
      circles: {
        type: Float32Array,
        address: (exports) => exports.getCircles(),
        length: (exports) => exports.getParticleCount() * CIRCLE_FLOATS,
      },
    },
    counts: {
      circles: (exports) => exports.getParticleCount(),
    },
    values: {
      pairs: (exports) => exports.getPairCount(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(exports, configuration) {
      exports.allocate(configuration.count);
    },
    step(exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    afterImport(exports) {
      fillCircleAppearance(backend.buffers.circles, backend.buffers.mass, exports.getParticleCount());
      exports.refreshCircles();
    },
  });
  // The initial state is written by the shared JavaScript function, straight into
  // the module's memory, so both backends start from the same bits.
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    fillInitialState(backend.buffers, configuration);
    fillCircleAppearance(backend.buffers.circles, backend.buffers.mass, configuration.count);
    module.exports.refreshCircles();
  };
  return backend;
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-template',
  title: 'Template · N-body gravity 2D',
  entityLabel: 'particles',
  counts: [500, 1000, 2000, 4000, 8000],
  defaultCount: 2000,
  benchmarkCounts: [1000, 2000, 4000],
  fixedDeltaSeconds: 1 / 60,
  configuration: {},
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  // WASM sums four lanes in single precision, JavaScript sums one by one in double
  // precision, so results differ in the last bits and the difference grows slowly.
  agreement: {
    count: 1000,
    steps: 20,
    buffers: {
      positionX: { absoluteTolerance: 1e-4, relativeTolerance: 1e-4 },
      positionY: { absoluteTolerance: 1e-4, relativeTolerance: 1e-4 },
      velocityX: { absoluteTolerance: 1e-4, relativeTolerance: 1e-4 },
      velocityY: { absoluteTolerance: 1e-4, relativeTolerance: 1e-4 },
    },
  },
};
