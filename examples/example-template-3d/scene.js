// scene.js: the scene definition of the 3D template — JavaScript backend, wrapper
// around scene.wasm, benchmark description. No DOM use.
//
// How the two backends are kept comparable — the pattern for scenes with events:
//   · Cold code (setup, launching a body) repeats the single-precision arithmetic
//     of scene.bokki exactly, with Math.fround around every operation, and both
//     sides draw random numbers from the same integer generator. So every body
//     starts from the same bits and is relaunched on the same step in both.
//   · Hot code (the step) is natural JavaScript in double precision. Math.fround
//     around every operation would make it bit-exact too, but measured here it
//     makes the JavaScript 1.5–4 times slower, which would flatter WASM.
//   The backends therefore differ in the last bits and the agreement check uses
//   a tolerance over a short run, plus an invariant (the number of launches).

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';

const SOLID_FLOATS = 12;
const MOTION_FLOATS = 8;
const round = Math.fround;
const GRAVITY = round(9.8);
const RESTITUTION = round(0.55);
const FRICTION = round(0.8);
const RANDOM_SCALE = 5.9604644775390625e-8;
const PALETTE = [0xd9a441, 0x4a90d9, 0xf1c40f, 0x4caf50, 0x9b59b6, 0xdddddd];
const STATE_BUFFER_NAMES = ['solids', 'motions'];

/**
 * @param {number} count
 * @returns {number} half the side of the arena that suits a body count
 */
function arenaHalfSizeFor(count) {
  return Math.max(6, Math.round(Math.sqrt(count) * 0.3));
}

/**
 * The JavaScript backend.
 *
 * @returns {any} a backend (see engine/core/backend.js)
 */
function createJsBackend() {
  let boxCount = 0;
  let sphereCount = 0;
  let randomState = 1;
  let arenaHalfSize = 10;
  let launchCount = 0;
  const buffers = { solids: new Float32Array(0), motions: new Float32Array(0) };

  const nextRandom = () => {
    randomState = (Math.imul(randomState, 1664525) + 1013904223) >>> 0;
    return round((randomState >>> 8) * RANDOM_SCALE);
  };
  const centered = (range) => round(round(nextRandom() - 0.5) * range);

  const launch = (index, height) => {
    const { solids, motions } = buffers;
    const solid = index * SOLID_FLOATS;
    const motion = index * MOTION_FLOATS;
    solids[solid] = centered(arenaHalfSize);
    solids[solid + 1] = height;
    solids[solid + 2] = centered(arenaHalfSize);
    motions[motion] = centered(9);
    motions[motion + 1] = 7 + round(nextRandom() * 9);
    motions[motion + 2] = centered(9);
    motions[motion + 3] = 0;
    motions[motion + 4] = centered(8);
    motions[motion + 5] = centered(8);
    motions[motion + 6] = centered(8);
    motions[motion + 7] = 3 + round(nextRandom() * 5);
    launchCount += 1;
  };

  const boxSupport = (solids, solid) => {
    const x = solids[solid + 8];
    const y = solids[solid + 9];
    const z = solids[solid + 10];
    const w = solids[solid + 11];
    const rowX = 2 * (x * y + w * z);
    const rowY = 1 - 2 * (x * x + z * z);
    const rowZ = 2 * (y * z - w * x);
    return Math.abs(rowX) * solids[solid + 4] + Math.abs(rowY) * solids[solid + 5] + Math.abs(rowZ) * solids[solid + 6];
  };

  const spin = (solids, solid, motions, motion, deltaSeconds) => {
    const half = 0.5 * deltaSeconds;
    const x = solids[solid + 8];
    const y = solids[solid + 9];
    const z = solids[solid + 10];
    const w = solids[solid + 11];
    const angularX = motions[motion + 4];
    const angularY = motions[motion + 5];
    const angularZ = motions[motion + 6];
    const newX = x + half * (angularX * w + angularY * z - angularZ * y);
    const newY = y + half * (angularY * w + angularZ * x - angularX * z);
    const newZ = z + half * (angularZ * w + angularX * y - angularY * x);
    const newW = w - half * (angularX * x + angularY * y + angularZ * z);
    const inverseLength = 1 / Math.sqrt(newX * newX + newY * newY + newZ * newZ + newW * newW);
    solids[solid + 8] = newX * inverseLength;
    solids[solid + 9] = newY * inverseLength;
    solids[solid + 10] = newZ * inverseLength;
    solids[solid + 11] = newW * inverseLength;
  };

  const backend = {
    name: BACKEND_JS,
    buffers,
    counts: {
      get boxes() { return boxCount; },
      get spheres() { return sphereCount; },
    },
    values: {
      get launches() { return launchCount; },
    },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      const { count } = configuration;
      boxCount = count >>> 1;
      sphereCount = count - boxCount;
      arenaHalfSize = round(arenaHalfSizeFor(count));
      randomState = configuration.seed >>> 0;
      launchCount = 0;
      const solids = new Float32Array(count * SOLID_FLOATS);
      buffers.solids = solids;
      buffers.motions = new Float32Array(count * MOTION_FLOATS);
      for (let index = 0; index < count; index += 1) {
        const solid = index * SOLID_FLOATS;
        solids[solid + 3] = PALETTE[Math.trunc(round(nextRandom() * PALETTE.length))];
        if (index < boxCount) {
          solids[solid + 4] = round(0.22) + round(nextRandom() * round(0.38));
          solids[solid + 5] = round(0.22) + round(nextRandom() * round(0.38));
          solids[solid + 6] = round(0.22) + round(nextRandom() * round(0.38));
          solids[solid + 7] = Math.max(solids[solid + 4], solids[solid + 5], solids[solid + 6]);
        } else {
          const radius = round(0.25 + round(nextRandom() * round(0.3)));
          solids[solid + 4] = radius;
          solids[solid + 5] = radius;
          solids[solid + 6] = radius;
          solids[solid + 7] = radius;
        }
        solids[solid + 11] = 1;
        launch(index, round(round(0.6) + round(nextRandom() * 9)));
      }
    },

    step(deltaSeconds) {
      const { solids, motions } = buffers;
      const delta = round(deltaSeconds);
      const count = boxCount + sphereCount;
      const lowHeight = round(0.6);
      for (let index = 0; index < count; index += 1) {
        const solid = index * SOLID_FLOATS;
        const motion = index * MOTION_FLOATS;

        const velocityY = motions[motion + 1] - GRAVITY * delta;
        motions[motion + 1] = velocityY;
        solids[solid] += motions[motion] * delta;
        solids[solid + 1] += velocityY * delta;
        solids[solid + 2] += motions[motion + 2] * delta;

        spin(solids, solid, motions, motion, delta);

        const bound = solids[solid + 7];
        const support = index < boxCount ? boxSupport(solids, solid) : bound;
        if (solids[solid + 1] < support) {
          solids[solid + 1] = support;
          if (motions[motion + 1] < 0) {
            motions[motion + 1] = -motions[motion + 1] * RESTITUTION;
            motions[motion] *= FRICTION;
            motions[motion + 2] *= FRICTION;
            motions[motion + 4] *= FRICTION;
            motions[motion + 5] *= FRICTION;
            motions[motion + 6] *= FRICTION;
          }
        }
        const limit = arenaHalfSize - bound;
        if (solids[solid] > limit) {
          solids[solid] = limit;
          motions[motion] = -Math.abs(motions[motion]) * RESTITUTION;
        } else if (solids[solid] < -limit) {
          solids[solid] = -limit;
          motions[motion] = Math.abs(motions[motion]) * RESTITUTION;
        }
        if (solids[solid + 2] > limit) {
          solids[solid + 2] = limit;
          motions[motion + 2] = -Math.abs(motions[motion + 2]) * RESTITUTION;
        } else if (solids[solid + 2] < -limit) {
          solids[solid + 2] = -limit;
          motions[motion + 2] = Math.abs(motions[motion + 2]) * RESTITUTION;
        }

        motions[motion + 7] -= delta;
        if (motions[motion + 7] <= 0) {
          launch(index, lowHeight);
        }
      }
    },

    exportState() {
      return { buffers, scalars: { randomState, launchCount } };
    },

    importState(state) {
      copyBuffers(state.buffers, buffers, STATE_BUFFER_NAMES);
      randomState = state.scalars.randomState >>> 0;
      launchCount = state.scalars.launchCount;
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
  const total = (exports) => exports.getBoxCount() + exports.getSphereCount();
  return createWasmBackend({
    module,
    buffers: {
      solids: {
        type: Float32Array,
        address: (exports) => exports.getSolids(),
        length: (exports) => total(exports) * SOLID_FLOATS,
      },
      motions: {
        type: Float32Array,
        address: (exports) => exports.getMotions(),
        length: (exports) => total(exports) * MOTION_FLOATS,
      },
    },
    counts: {
      boxes: (exports) => exports.getBoxCount(),
      spheres: (exports) => exports.getSphereCount(),
    },
    values: {
      launches: (exports) => exports.getLaunchCount(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(exports, configuration) {
      exports.initialize(configuration.count, configuration.seed, arenaHalfSizeFor(configuration.count));
    },
    step(exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: (exports) => ({
      randomState: exports.getRandomState() >>> 0,
      launchCount: exports.getLaunchCount() >>> 0,
    }),
    importScalars(exports, scalars) {
      exports.setRandomState(scalars.randomState);
      exports.setLaunchCount(scalars.launchCount);
    },
  });
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-template-3d',
  title: 'Template 3D · bouncing solids',
  entityLabel: 'bodies',
  counts: [500, 1000, 2000, 4000, 8000, 16000, 32000],
  defaultCount: 4000,
  benchmarkCounts: [4000, 16000, 64000],
  fixedDeltaSeconds: 1 / 60,
  configuration: {},
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  arenaHalfSizeFor,
  agreement: {
    count: 2000,
    steps: 240,
    buffers: {
      solids: { absoluteTolerance: 1e-3, relativeTolerance: 1e-3 },
      motions: { absoluteTolerance: 1e-3, relativeTolerance: 1e-3 },
    },
    compare: (first, second) => ({
      passed: first.values.launches === second.values.launches,
      launches: [first.values.launches, second.values.launches],
    }),
  },
};
