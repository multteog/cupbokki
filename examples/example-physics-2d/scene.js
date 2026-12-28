// scene.js: the scene definition of the 2D physics example — how the container is laid out, the JavaScript backend
// (engine/physics/*.js), the wrapper around scene.wasm, and what the benchmark compares. No DOM use.
//
// Both backends run the same engine: bodies in structure-of-arrays, one uniform grid as broadphase (a body is listed in
// every cell it overlaps), separating-axis narrowphase, sequential impulses. The initial state is built once here and
// copied into either backend, so both start from the same bits. Inside a step the JavaScript side computes in double
// precision and the WebAssembly side in single precision, four lanes at a time where the data allows; a pile of bodies
// is chaotic, so the agreement check compares the state after a few steps with a tolerance and, after a longer run,
// invariants: every body inside the container, no NaN, the same height of the center of mass.
//
// The instance buffers of the renderer (rectangles, circles) are packed inside step by both backends, from the
// structure-of-arrays state: the two layouts cannot share one array, and the color depends on the speed anyway.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { createRandom } from '../engine/core/random.js';
import * as bodies from '../engine/physics/body2d.js';
import * as physics from '../engine/physics/world2d.js';
import { compareResynchronizedStep } from '../engine/physics/resynchronized_step.js';
import * as instances from '../engine/physics/instances2d.js';
import * as interaction from '../engine/physics/interaction2d.js';

const MINIMUM_RADIUS = 0.12;
const RADIUS_SPREAD = 9;
const SIZE_CLASS_LIMITS = [0.3, 0.6, MINIMUM_RADIUS * (1 + RADIUS_SPREAD)];
const SPAWN_GAP = 0.06;
const CELL_SIZE = 1;
const GRID_MARGIN = 4;
const AIR_DRAG = 0.4;
const FRICTION = 0.4;
const RESTITUTION = 0.1;
const DENSITY = 1;
const PADDLE = 0;
const PARK_X = 0;
const PARK_Y = -1000;
const HOT_COLOR = 0xfff3d6;
const INVERSE_SPEED_SCALE = 0.05;
const PADDLE_MAXIMUM_SPEED = 120;
const BURST_SPEED = 14;
const PADDLE_COLOR = 0xf4f1e8;
const OBSTACLE_COLOR = 0x6b7482;
const CIRCLE_COLORS = [[0x3a, 0x7c, 0xc2], [0x86, 0xd6, 0xc8]];
const BOX_COLORS = [[0xe0, 0x9a, 0x3e], [0xc9, 0x4f, 0x4a]];

/**
 * @param {number} count falling bodies
 * @returns {number} the inner width of the container
 */
export function containerWidthFor(count) {
  return Math.max(40, Math.round(Math.sqrt(5 * count)));
}

/**
 * The static bodies inside a container of a given width.
 *
 * @param {number} width
 * @returns {{ kind: number, x: number, y: number, halfWidth: number, halfHeight: number, angle: number }[]}
 */
function obstaclesFor(width) {
  const ramp = (x, y, angle) => ({ kind: bodies.SHAPE_BOX, x: x * width, y: y * width, halfWidth: 0.11 * width, halfHeight: 0.006 * width + 0.3, angle });
  const peg = (x, y) => ({ kind: bodies.SHAPE_CIRCLE, x: x * width, y: y * width, halfWidth: 0.012 * width + 0.4, halfHeight: 0.012 * width + 0.4, angle: 0 });
  return [
    ramp(-0.27, 0.085, -0.38), ramp(0.27, 0.085, 0.38),
    peg(0, 0.13), peg(-0.09, 0.05), peg(0.09, 0.05), peg(-0.42, 0.17), peg(0.42, 0.17),
  ];
}

function blend(colors, ratio) {
  const channel = (index) => Math.round(colors[0][index] + (colors[1][index] - colors[0][index]) * ratio);
  return channel(0) * 65536 + channel(1) * 256 + channel(2);
}

let cachedScene = null;

/**
 * Builds the initial state for a configuration: body 0 is the paddle, then the obstacles, then `count` falling bodies
 * laid out in rows above the floor without touching each other.
 *
 * @param {{ count: number, seed: number, boxFraction: number }} configuration
 * @returns {any} { key, width, height, capacity, count, firstDynamic, grid: { originX, originY, cellSize, columns, rows }, buffers }
 */
export function buildScene(configuration) {
  const key = `${configuration.count}/${configuration.seed}/${configuration.boxFraction}`;
  if (cachedScene && cachedScene.key === key) {
    return cachedScene;
  }
  const random = createRandom(configuration.seed);
  const width = containerWidthFor(configuration.count);
  const obstacles = obstaclesFor(width);
  const firstDynamic = 1 + obstacles.length;
  const count = firstDynamic + configuration.count;
  const slots = bodies.slotsFor(count);
  const buffers = {};
  for (const name of bodies.STATE_BUFFER_NAMES) {
    buffers[name] = name === 'shapeKind' ? new Uint32Array(slots) : new Float32Array(slots);
  }
  const place = (index, kind, x, y, halfWidth, halfHeight, angle, density, color) => {
    buffers.shapeKind[index] = kind;
    buffers.positionX[index] = x;
    buffers.positionY[index] = y;
    buffers.halfWidth[index] = halfWidth;
    buffers.halfHeight[index] = halfHeight;
    buffers.angle[index] = angle;
    buffers.density[index] = density;
    buffers.friction[index] = FRICTION;
    buffers.restitution[index] = RESTITUTION;
    buffers.baseColor[index] = color;
  };
  const paddleRadius = Math.max(2.5, 0.025 * width);
  place(PADDLE, bodies.SHAPE_CIRCLE, PARK_X, PARK_Y, paddleRadius, paddleRadius, 0, 0, PADDLE_COLOR);
  const blocked = obstacles.map((obstacle, index) => {
    place(1 + index, obstacle.kind, obstacle.x, obstacle.y, obstacle.halfWidth, obstacle.halfHeight, obstacle.angle, 0, OBSTACLE_COLOR);
    const extentX = obstacle.kind === bodies.SHAPE_CIRCLE ? obstacle.halfWidth
      : Math.abs(Math.cos(obstacle.angle)) * obstacle.halfWidth + Math.abs(Math.sin(obstacle.angle)) * obstacle.halfHeight;
    const extentY = obstacle.kind === bodies.SHAPE_CIRCLE ? obstacle.halfWidth
      : Math.abs(Math.sin(obstacle.angle)) * obstacle.halfWidth + Math.abs(Math.cos(obstacle.angle)) * obstacle.halfHeight;
    return { minimumX: obstacle.x - extentX, maximumX: obstacle.x + extentX, minimumY: obstacle.y - extentY, maximumY: obstacle.y + extentY };
  });

  // One open row per size class; a row that is full moves to the next free height.
  const left = -width / 2 + SPAWN_GAP;
  const right = width / 2 - SPAWN_GAP;
  const rows = SIZE_CLASS_LIMITS.map(() => ({ cursor: right, base: 0 }));
  let nextBase = SPAWN_GAP;
  for (let index = firstDynamic; index < count; index += 1) {
    const size = random.next();
    const radius = MINIMUM_RADIUS * (1 + RADIUS_SPREAD * size * size * size);
    const isBox = random.next() < configuration.boxFraction;
    const halfWidth = isBox ? radius * random.range(0.7, 1.3) : radius;
    const halfHeight = isBox ? (radius * radius) / halfWidth : radius;
    const reach = Math.max(halfWidth, halfHeight);
    const sizeClass = SIZE_CLASS_LIMITS.findIndex((limit) => reach * 0.77 <= limit);
    const row = rows[sizeClass === -1 ? SIZE_CLASS_LIMITS.length - 1 : sizeClass];
    const rowHeight = 2 * SIZE_CLASS_LIMITS[SIZE_CLASS_LIMITS.length - 1 < sizeClass || sizeClass === -1 ? SIZE_CLASS_LIMITS.length - 1 : sizeClass] * 1.3 + SPAWN_GAP;
    let x = 0;
    for (;;) {
      if (row.cursor + 2 * halfWidth + SPAWN_GAP > right) {
        row.cursor = left;
        row.base = nextBase;
        nextBase += rowHeight;
      }
      x = row.cursor + halfWidth;
      const hit = blocked.find((box) => x + halfWidth > box.minimumX - SPAWN_GAP && x - halfWidth < box.maximumX + SPAWN_GAP
        && row.base + rowHeight > box.minimumY && row.base < box.maximumY);
      if (!hit) {
        break;
      }
      row.cursor = hit.maximumX + 2 * SPAWN_GAP;
    }
    row.cursor = x + halfWidth + SPAWN_GAP;
    const color = blend(isBox ? BOX_COLORS : CIRCLE_COLORS, Math.cbrt(size));
    place(index, isBox ? bodies.SHAPE_BOX : bodies.SHAPE_CIRCLE, x, row.base + rowHeight / 2, halfWidth, halfHeight, 0, DENSITY, color);
    buffers.velocityX[index] = random.range(-1.5, 1.5);
    buffers.velocityY[index] = random.range(-1.5, 0);
    buffers.angularVelocity[index] = isBox ? random.range(-1, 1) : 0;
  }
  const height = nextBase;
  cachedScene = {
    key,
    width,
    height,
    capacity: count,
    count,
    firstDynamic,
    grid: {
      originX: -width / 2 - GRID_MARGIN,
      originY: -GRID_MARGIN,
      cellSize: CELL_SIZE,
      columns: Math.ceil((width + 2 * GRID_MARGIN) / CELL_SIZE),
      rows: Math.ceil((height + 2 * GRID_MARGIN) / CELL_SIZE),
    },
    buffers,
  };
  return cachedScene;
}

/**
 * The interaction both backends offer beyond the contract.
 *
 * @typedef {Object} PhysicsSceneControls
 * @property {(x: number, y: number, pressed: boolean, timeStep: number) => void} setPointer
 * @property {(x: number, y: number, amount: number) => void} burst
 * @property {(iterations: number) => void} setIterations
 * @property {(gravity: number) => void} setGravity
 */

const BURST_SPACING = 0.9;

/**
 * @returns {any} the JavaScript backend (see engine/core/backend.js) with PhysicsSceneControls
 */
function createJsBackend() {
  let world = bodies.create(1, 0, 0, 1, 1, 1);
  let rectangleCount = 0;
  let firstDynamic = 1;
  let burstCursor = 0;
  const buffers = {};

  const refreshInstances = () => {
    rectangleCount = instances.pack(world, buffers.rectangles, buffers.circles, HOT_COLOR, INVERSE_SPEED_SCALE);
  };

  return {
    name: BACKEND_JS,
    buffers,
    counts: {
      get rectangles() { return rectangleCount; },
      get circles() { return world.count - rectangleCount; },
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
      world = bodies.create(scene.capacity, grid.originX, grid.originY, grid.cellSize, grid.columns, grid.rows);
      world.iterations = configuration.iterations;
      world.gravityY = -configuration.gravity;
      world.damping = AIR_DRAG;
      bodies.addPlane(world, 0, 1, 0);
      bodies.addPlane(world, 1, 0, -scene.width / 2);
      bodies.addPlane(world, -1, 0, -scene.width / 2);
      for (const name of bodies.STATE_BUFFER_NAMES) {
        buffers[name] = world[name];
      }
      buffers.rectangles = new Float32Array(scene.capacity * instances.RECTANGLE_FLOATS);
      buffers.circles = new Float32Array(scene.capacity * instances.CIRCLE_FLOATS);
      copyBuffers(scene.buffers, buffers, bodies.STATE_BUFFER_NAMES);
      world.count = scene.count;
      firstDynamic = scene.firstDynamic;
      burstCursor = 0;
      bodies.refreshMassProperties(world);
      refreshInstances();
    },

    step(deltaSeconds) {
      physics.step(world, deltaSeconds);
      refreshInstances();
    },

    setPointer(x, y, pressed, timeStep) {
      if (pressed) {
        if (world.positionY[PADDLE] === PARK_Y) {
          interaction.park(world, PADDLE, x, y);
        }
        interaction.follow(world, PADDLE, x, y, timeStep, PADDLE_MAXIMUM_SPEED);
      } else {
        interaction.park(world, PADDLE, PARK_X, PARK_Y);
      }
    },

    burst(x, y, amount) {
      const dynamicCount = world.count - firstDynamic;
      const moved = Math.min(amount, dynamicCount);
      if (burstCursor + moved > dynamicCount) {
        burstCursor = 0;
      }
      interaction.burst(world, firstDynamic + burstCursor, moved, x, y, BURST_SPACING, BURST_SPEED);
      burstCursor += moved;
    },

    setIterations(iterations) { world.iterations = iterations; },
    setGravity(gravity) { world.gravityY = -gravity; },
    kineticEnergy: () => physics.kineticEnergy(world),

    exportState() {
      return { buffers, scalars: { burstCursor, iterations: world.iterations, gravity: -world.gravityY } };
    },

    importState(state) {
      copyBuffers(state.buffers, buffers, bodies.STATE_BUFFER_NAMES);
      burstCursor = state.scalars.burstCursor;
      world.iterations = state.scalars.iterations;
      world.gravityY = -state.scalars.gravity;
      bodies.refreshMassProperties(world);
      refreshInstances();
    },

    dispose() {},
  };
}

/**
 * Wraps scene.wasm as a backend with PhysicsSceneControls.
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
  descriptions.rectangles = {
    type: Float32Array,
    address: () => exports.getRectangles() >>> 0,
    length: () => (scene ? scene.capacity * instances.RECTANGLE_FLOATS : 0),
  };
  descriptions.circles = {
    type: Float32Array,
    address: () => exports.getCircles() >>> 0,
    length: () => (scene ? scene.capacity * instances.CIRCLE_FLOATS : 0),
  };
  const backend = createWasmBackend({
    module,
    buffers: descriptions,
    counts: {
      rectangles: () => exports.getRectangleCount(),
      circles: () => exports.getCircleCount(),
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
      exports.initialize(scene.capacity, grid.originX, grid.originY, grid.cellSize, grid.columns, grid.rows, AIR_DRAG);
      exports.setIterations(configuration.iterations);
      exports.setGravity(configuration.gravity);
      gravity = configuration.gravity;
      exports.addPlane(0, 1, 0);
      exports.addPlane(1, 0, -scene.width / 2);
      exports.addPlane(-1, 0, -scene.width / 2);
    },
    step(_exports, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: () => ({ burstCursor: exports.getBurstCursor() >>> 0, iterations: exports.getIterations() >>> 0, gravity }),
    importScalars(_exports, scalars) {
      exports.setBurstCursor(scalars.burstCursor);
      exports.setIterations(scalars.iterations);
      exports.setGravity(scalars.gravity);
      gravity = scalars.gravity;
    },
    afterImport() {
      exports.finishSetup(scene.count, scene.firstDynamic);
    },
  });
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    copyBuffers(scene.buffers, backend.buffers, bodies.STATE_BUFFER_NAMES);
    exports.finishSetup(scene.count, scene.firstDynamic);
  };
  backend.setPointer = (x, y, pressed, timeStep) => exports.setPointer(x, y, pressed ? 1 : 0, timeStep);
  backend.burst = (x, y, amount) => exports.burst(x, y, amount, BURST_SPACING);
  backend.setIterations = (iterations) => exports.setIterations(iterations);
  backend.setGravity = (value) => {
    gravity = value;
    exports.setGravity(value);
  };
  backend.kineticEnergy = () => exports.kineticEnergy();
  return backend;
}

const RESYNCHRONIZED_TOLERANCES = { positionX: 1e-3, positionY: 1e-3, angle: 5e-3, velocityX: 2e-2, velocityY: 2e-2, angularVelocity: 0.2 };
const RESYNCHRONIZED_MISMATCH_SHARE = 0.01;
const INVARIANT_STEPS = 240;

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
    const { positionX, positionY, velocityX, velocityY, angle, density } = backend.buffers;
    const count = backend.counts.bodies;
    const halfWidth = containerWidthFor(count) / 2 + 1;
    let inside = 0;
    let falling = 0;
    let heightSum = 0;
    let finite = true;
    for (let index = 0; index < count; index += 1) {
      if (density[index] === 0) {
        continue;
      }
      falling += 1;
      finite = finite && Number.isFinite(positionX[index] + positionY[index] + velocityX[index] + velocityY[index] + angle[index]);
      inside += Math.abs(positionX[index]) <= halfWidth && positionY[index] >= -1 ? 1 : 0;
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

const POSITION_TOLERANCE = { absoluteTolerance: 1e-2, relativeTolerance: 1e-3 };
const VELOCITY_TOLERANCE = { absoluteTolerance: 0.1, relativeTolerance: 1e-2 };

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-physics-2d',
  title: 'Physics 2D · circles and boxes',
  entityLabel: 'bodies',
  counts: [1000, 2000, 5000, 10000, 20000, 40000, 80000],
  defaultCount: 10000,
  benchmarkCounts: [2500, 10000, 40000],
  fixedDeltaSeconds: 1 / 60,
  configuration: { boxFraction: 0.5, iterations: 8, gravity: 9.8 },
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  agreement: {
    count: 4000,
    steps: 20,
    buffers: {
      positionX: POSITION_TOLERANCE,
      positionY: POSITION_TOLERANCE,
      angle: POSITION_TOLERANCE,
      velocityX: VELOCITY_TOLERANCE,
      velocityY: VELOCITY_TOLERANCE,
    },
    compare: compareInvariants,
  },
};
