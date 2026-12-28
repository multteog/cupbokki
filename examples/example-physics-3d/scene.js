// scene.js: the scene definition of the 3D physics example — how the yard is laid out, the JavaScript backend
// (engine/physics/*.js), the wrapper around scene.wasm, and what the benchmark compares. No DOM use.
//
// Both backends run the same engine: bodies in structure-of-arrays, one uniform grid as broadphase (a body is listed in
// every cell it overlaps), separating axes with face clipping for boxes, sequential impulses over contact rows. The
// initial state is built once here and copied into either backend, so both start from the same bits. Inside a step the
// JavaScript side computes in double precision and the WebAssembly side in single precision with f32x4 where the data
// is laid out for it; a pile of bodies is chaotic, so the agreement check compares the state after a few steps with a
// tolerance and, after a longer run, invariants: every body inside the yard, no NaN, the same mean height.
//
// The instance buffers of the renderer (boxes, spheres) are packed inside step by both backends.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { createRandom } from '../engine/core/random.js';
import * as bodies from '../engine/physics/body3d.js';
import * as physics from '../engine/physics/world3d.js';
import { compareResynchronizedStep } from '../engine/physics/resynchronized_step.js';
import * as instances from '../engine/physics/instances3d.js';

const SPAWN_SPACING = 1.6;
const SPAWN_JITTER = 0.15;
const SPAWN_FLOOR = 1.2;
const CELL_SIZE = 1.25;
const GRID_MARGIN = 2;
const AIR_DRAG = 0.5;
const SPIN_DRAG = 0.6;
const FRICTION = 0.5;
const RESTITUTION = 0.15;
const DENSITY = 1;
const HOT_COLOR = 0xfff6e0;
const INVERSE_SPEED_SCALE = 0.06;
const OBSTACLE_COLOR = 0xd9d4c7;
const SPHERE_COLORS = [[0x2f, 0x7f, 0xd0], [0x67, 0xc9, 0xc0]];
const BOX_COLORS = [[0xe9, 0xa2, 0x3b], [0xd6, 0x55, 0x45]];

/**
 * @param {number} count falling bodies
 * @returns {number} half the side of the square yard
 */
export function yardHalfSizeFor(count) {
  return Math.max(6, Math.round(0.24 * Math.sqrt(count) * 2) / 2);
}

/**
 * The static bodies of a yard: two ramps that lean toward the middle, a block, two domes.
 *
 * @param {number} halfSize
 * @returns {{ kind: number, position: number[], halfExtents: number[], quaternion: number[] }[]}
 */
export function obstaclesFor(halfSize) {
  const aboutZ = (angle) => [0, 0, Math.sin(angle / 2), Math.cos(angle / 2)];
  const aboutY = (angle) => [0, Math.sin(angle / 2), 0, Math.cos(angle / 2)];
  const box = (position, halfExtents, quaternion) => ({ kind: bodies.SHAPE_BOX, position, halfExtents, quaternion });
  const dome = (x, z, radius) => ({ kind: bodies.SHAPE_SPHERE, position: [x, 0, z], halfExtents: [radius, radius, radius], quaternion: [0, 0, 0, 1] });
  return [
    box([-0.55 * halfSize, 0.3 * halfSize, -0.25 * halfSize], [0.36 * halfSize, 0.2, 0.3 * halfSize], aboutZ(-0.6)),
    box([0.55 * halfSize, 0.3 * halfSize, 0.25 * halfSize], [0.36 * halfSize, 0.2, 0.3 * halfSize], aboutZ(0.6)),
    box([0, 0.14 * halfSize, 0], [0.14 * halfSize, 0.14 * halfSize, 0.14 * halfSize], aboutY(0.6)),
    dome(-0.45 * halfSize, 0.55 * halfSize, 0.32 * halfSize),
    dome(0.45 * halfSize, -0.55 * halfSize, 0.32 * halfSize),
  ];
}

function blend(colors, ratio) {
  const channel = (index) => Math.round(colors[0][index] + (colors[1][index] - colors[0][index]) * ratio);
  return channel(0) * 65536 + channel(1) * 256 + channel(2);
}

let cachedScene = null;

/**
 * Builds the initial state for a configuration: the obstacles, then `count` falling bodies on a jittered lattice above
 * the yard.
 *
 * @param {{ count: number, seed: number, boxFraction: number }} configuration
 * @returns {any} { key, halfSize, height, capacity, count, firstDynamic, grid, buffers }
 */
export function buildScene(configuration) {
  const key = `${configuration.count}/${configuration.seed}/${configuration.boxFraction}`;
  if (cachedScene && cachedScene.key === key) {
    return cachedScene;
  }
  const random = createRandom(configuration.seed);
  const halfSize = yardHalfSizeFor(configuration.count);
  const obstacles = obstaclesFor(halfSize);
  const firstDynamic = obstacles.length;
  const count = firstDynamic + configuration.count;
  const slots = bodies.slotsFor(count);
  const buffers = {};
  for (const name of bodies.STATE_BUFFER_NAMES) {
    buffers[name] = name === 'shapeKind' ? new Uint32Array(slots) : new Float32Array(slots);
  }
  const place = (index, kind, position, halfExtents, quaternion, density, color) => {
    buffers.shapeKind[index] = kind;
    buffers.positionX[index] = position[0];
    buffers.positionY[index] = position[1];
    buffers.positionZ[index] = position[2];
    buffers.halfExtentX[index] = halfExtents[0];
    buffers.halfExtentY[index] = halfExtents[1];
    buffers.halfExtentZ[index] = halfExtents[2];
    buffers.quaternionX[index] = quaternion[0];
    buffers.quaternionY[index] = quaternion[1];
    buffers.quaternionZ[index] = quaternion[2];
    buffers.quaternionW[index] = quaternion[3];
    buffers.density[index] = density;
    buffers.friction[index] = FRICTION;
    buffers.restitution[index] = RESTITUTION;
    buffers.baseColor[index] = color;
  };
  obstacles.forEach((obstacle, index) => {
    place(index, obstacle.kind, obstacle.position, obstacle.halfExtents, obstacle.quaternion, 0, OBSTACLE_COLOR);
  });

  const perSide = Math.max(1, Math.floor((2 * halfSize - 1.2) / SPAWN_SPACING));
  const start = -((perSide - 1) * SPAWN_SPACING) / 2;
  const obstacleTop = 0.55 * halfSize;
  let height = 0;
  for (let index = firstDynamic; index < count; index += 1) {
    const cell = index - firstDynamic;
    const layer = Math.floor(cell / (perSide * perSide));
    const row = Math.floor(cell / perSide) % perSide;
    const column = cell % perSide;
    const position = [
      start + column * SPAWN_SPACING + random.range(-SPAWN_JITTER, SPAWN_JITTER),
      obstacleTop + SPAWN_FLOOR + layer * SPAWN_SPACING + random.range(-SPAWN_JITTER, SPAWN_JITTER),
      start + row * SPAWN_SPACING + random.range(-SPAWN_JITTER, SPAWN_JITTER),
    ];
    height = Math.max(height, position[1]);
    const size = random.next();
    if (random.next() < configuration.boxFraction) {
      const halfExtents = [random.range(0.2, 0.5), random.range(0.2, 0.5), random.range(0.2, 0.5)];
      const raw = [random.range(-1, 1), random.range(-1, 1), random.range(-1, 1), random.range(-1, 1)];
      const length = Math.hypot(raw[0], raw[1], raw[2], raw[3]) || 1;
      place(index, bodies.SHAPE_BOX, position, halfExtents, raw.map((value) => value / length), DENSITY,
        blend(BOX_COLORS, (halfExtents[0] + halfExtents[1] + halfExtents[2] - 0.6) / 0.9));
    } else {
      const radius = 0.22 + 0.36 * size * size;
      place(index, bodies.SHAPE_SPHERE, position, [radius, radius, radius], [0, 0, 0, 1], DENSITY, blend(SPHERE_COLORS, size));
    }
    buffers.velocityX[index] = random.range(-1, 1);
    buffers.velocityY[index] = random.range(-2, 0);
    buffers.velocityZ[index] = random.range(-1, 1);
    buffers.angularVelocityX[index] = random.range(-2, 2);
    buffers.angularVelocityY[index] = random.range(-2, 2);
    buffers.angularVelocityZ[index] = random.range(-2, 2);
  }
  cachedScene = {
    key,
    halfSize,
    height,
    capacity: count,
    count,
    firstDynamic,
    grid: {
      originX: -halfSize - GRID_MARGIN,
      originY: -GRID_MARGIN,
      originZ: -halfSize - GRID_MARGIN,
      cellSize: CELL_SIZE,
      columns: Math.ceil((2 * halfSize + 2 * GRID_MARGIN) / CELL_SIZE),
      rows: Math.ceil((height + 2 * GRID_MARGIN + 1) / CELL_SIZE),
      layers: Math.ceil((2 * halfSize + 2 * GRID_MARGIN) / CELL_SIZE),
    },
    buffers,
  };
  return cachedScene;
}

/**
 * The floor and the four walls of a yard as planes: normal x, y, z and offset.
 *
 * @param {number} halfSize
 * @returns {number[][]}
 */
function planesFor(halfSize) {
  return [[0, 1, 0, 0], [1, 0, 0, -halfSize], [-1, 0, 0, -halfSize], [0, 0, 1, -halfSize], [0, 0, -1, -halfSize]];
}

/**
 * @returns {any} the JavaScript backend (see engine/core/backend.js), with setIterations and setGravity
 */
function createJsBackend() {
  let world = bodies.create(1, 0, 0, 0, 1, 1, 1, 1);
  let boxCount = 0;
  const buffers = {};

  const refreshInstances = () => {
    boxCount = instances.pack(world, buffers.boxes, buffers.spheres, HOT_COLOR, INVERSE_SPEED_SCALE);
  };

  return {
    name: BACKEND_JS,
    buffers,
    counts: {
      get boxes() { return boxCount; },
      get spheres() { return world.count - boxCount; },
      get bodies() { return world.count; },
    },
    values: {
      get proxies() { return world.proxyCount; },
      get pairs() { return world.pairCount; },
      get contacts() { return world.contactCount; },
      get iterations() { return world.iterations; },
    },
    stateBufferNames: bodies.STATE_BUFFER_NAMES,

    initialize(configuration) {
      const scene = buildScene(configuration);
      const { grid } = scene;
      world = bodies.create(scene.capacity, grid.originX, grid.originY, grid.originZ, grid.cellSize, grid.columns, grid.rows, grid.layers);
      world.iterations = configuration.iterations;
      world.gravityY = -configuration.gravity;
      world.damping = AIR_DRAG;
      world.angularDamping = SPIN_DRAG;
      for (const plane of planesFor(scene.halfSize)) {
        bodies.addPlane(world, plane[0], plane[1], plane[2], plane[3]);
      }
      for (const name of bodies.STATE_BUFFER_NAMES) {
        buffers[name] = world[name];
      }
      buffers.boxes = new Float32Array(scene.capacity * instances.SOLID_FLOATS);
      buffers.spheres = new Float32Array(scene.capacity * instances.SOLID_FLOATS);
      copyBuffers(scene.buffers, buffers, bodies.STATE_BUFFER_NAMES);
      world.count = scene.count;
      bodies.refreshMassProperties(world);
      refreshInstances();
    },

    step(deltaSeconds) {
      physics.step(world, deltaSeconds);
      refreshInstances();
    },

    setIterations(iterations) { world.iterations = iterations; },
    setGravity(gravity) { world.gravityY = -gravity; },
    kineticEnergy: () => physics.kineticEnergy(world),

    exportState() {
      return { buffers, scalars: { iterations: world.iterations, gravity: -world.gravityY } };
    },

    importState(state) {
      copyBuffers(state.buffers, buffers, bodies.STATE_BUFFER_NAMES);
      world.iterations = state.scalars.iterations;
      world.gravityY = -state.scalars.gravity;
      bodies.refreshMassProperties(world);
      refreshInstances();
    },

    dispose() {},
  };
}

/**
 * Wraps scene.wasm as a backend, with setIterations and setGravity.
 *
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend
 */
function createWasmSceneBackend(module) {
  const { exports } = module;
  let scene = null;
  let gravity = 9.8;
  const descriptions = {};
  bodies.STATE_BUFFER_NAMES.forEach((name, identifier) => {
    descriptions[name] = {
      type: name === 'shapeKind' ? Uint32Array : Float32Array,
      address: () => exports.bufferAddress(identifier) >>> 0,
      length: () => exports.bufferLength(identifier) >>> 0,
    };
  });
  const solids = (addressExport) => ({
    type: Float32Array,
    address: () => exports[addressExport]() >>> 0,
    length: () => (scene ? scene.capacity * instances.SOLID_FLOATS : 0),
  });
  descriptions.boxes = solids('getBoxes');
  descriptions.spheres = solids('getSpheres');
  const backend = createWasmBackend({
    module,
    buffers: descriptions,
    counts: {
      boxes: () => exports.getBoxCount(),
      spheres: () => exports.getSphereCount(),
      bodies: () => exports.getBodyCount(),
    },
    values: {
      proxies: () => exports.getProxyCount() >>> 0,
      pairs: () => exports.getPairCount() >>> 0,
      contacts: () => exports.getContactCount() >>> 0,
      iterations: () => exports.getIterations() >>> 0,
    },
    stateBufferNames: bodies.STATE_BUFFER_NAMES,
    initialize(_exports, configuration) {
      scene = buildScene(configuration);
      const { grid } = scene;
      exports.initialize(scene.capacity, grid.originX, grid.originY, grid.originZ, grid.cellSize, grid.columns, grid.rows, grid.layers);
      exports.setDamping(AIR_DRAG, SPIN_DRAG);
      exports.setIterations(configuration.iterations);
      exports.setGravity(configuration.gravity);
      gravity = configuration.gravity;
      for (const plane of planesFor(scene.halfSize)) {
        exports.addPlane(plane[0], plane[1], plane[2], plane[3]);
      }
    },
    step(_exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: () => ({ iterations: exports.getIterations() >>> 0, gravity }),
    importScalars(_exports, scalars) {
      exports.setIterations(scalars.iterations);
      exports.setGravity(scalars.gravity);
      gravity = scalars.gravity;
    },
    afterImport() {
      exports.finishSetup(scene.count);
    },
  });
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    copyBuffers(scene.buffers, backend.buffers, bodies.STATE_BUFFER_NAMES);
    exports.finishSetup(scene.count);
  };
  backend.setIterations = (iterations) => exports.setIterations(iterations);
  backend.setGravity = (value) => {
    gravity = value;
    exports.setGravity(value);
  };
  backend.kineticEnergy = () => exports.kineticEnergy();
  return backend;
}

const RESYNCHRONIZED_TOLERANCES = { positionX: 1e-3, positionY: 1e-3, positionZ: 1e-3, velocityX: 2e-2, velocityY: 2e-2, velocityZ: 2e-2, quaternionW: 2e-3 };
const RESYNCHRONIZED_MISMATCH_SHARE = 0.01;
const INVARIANT_STEPS = 300;

/**
 * Runs both backends on and compares what must hold however the pile shuffles; then lets both take one step from the
 * same settled pile, where only a few bodies may differ by more than rounding.
 *
 * @param {any} first
 * @param {any} second
 * @returns {{ passed: boolean }} with the measured numbers
 */
function compareInvariants(first, second) {
  const measure = (backend) => {
    for (let step = 0; step < INVARIANT_STEPS; step += 1) {
      backend.step(1 / 60);
    }
    const { positionX, positionY, positionZ, velocityY, quaternionW, density } = backend.buffers;
    const count = backend.counts.bodies;
    const limit = yardHalfSizeFor(count) + 0.5;
    let inside = 0;
    let falling = 0;
    let heightSum = 0;
    let finite = true;
    for (let index = 0; index < count; index += 1) {
      if (density[index] === 0) {
        continue;
      }
      falling += 1;
      finite = finite && Number.isFinite(positionX[index] + positionY[index] + positionZ[index] + velocityY[index] + quaternionW[index]);
      inside += Math.abs(positionX[index]) <= limit && Math.abs(positionZ[index]) <= limit && positionY[index] >= -0.5 ? 1 : 0;
      heightSum += positionY[index];
    }
    return { finite, inside, falling, meanHeight: heightSum / falling, kineticEnergy: backend.kineticEnergy() };
  };
  const wasm = measure(first);
  const js = measure(second);
  const heightDifference = Math.abs(wasm.meanHeight - js.meanHeight) / Math.max(wasm.meanHeight, js.meanHeight);
  const pile = compareResynchronizedStep(first, second, 1 / 60, RESYNCHRONIZED_TOLERANCES);
  return {
    passed: wasm.finite && js.finite && wasm.inside === wasm.falling && js.inside === js.falling && heightDifference < 0.05
      && pile.mismatched <= RESYNCHRONIZED_MISMATCH_SHARE * pile.bodies,
    steps: INVARIANT_STEPS,
    wasm,
    js,
    heightDifference,
    oneStepFromTheSamePile: { ...pile, contacts: first.values.contacts },
  };
}

const POSITION_TOLERANCE = { absoluteTolerance: 5e-3, relativeTolerance: 1e-3 };
const VELOCITY_TOLERANCE = { absoluteTolerance: 5e-2, relativeTolerance: 1e-2 };

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-physics-3d',
  title: 'Physics 3D · spheres and boxes',
  entityLabel: 'bodies',
  counts: [500, 1000, 2000, 4000, 8000, 16000, 32000],
  defaultCount: 4000,
  benchmarkCounts: [2000, 8000, 32000],
  fixedDeltaSeconds: 1 / 60,
  configuration: { boxFraction: 0.5, iterations: 8, gravity: 9.8 },
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  agreement: {
    count: 2000,
    steps: 50,
    buffers: {
      positionX: POSITION_TOLERANCE,
      positionY: POSITION_TOLERANCE,
      positionZ: POSITION_TOLERANCE,
      velocityX: VELOCITY_TOLERANCE,
      velocityY: VELOCITY_TOLERANCE,
      velocityZ: VELOCITY_TOLERANCE,
    },
    compare: compareInvariants,
  },
};
