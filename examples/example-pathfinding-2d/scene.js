// scene.js: the scene definition of the 2D pathfinding example — the JavaScript backend, the wrapper around scene.wasm,
// and the parts both share: the map, its navigation mesh, the first positions of the agents, editing the map. No DOM use.
//
// The workload is a fixed number of path queries per step (the entity count). Agents take turns: each query plans the
// way of the agent that has waited longest, from where it stands to its goal, and an agent that has arrived is given a
// new random goal first. Three searches answer the same queries: A* over the cells, jump point search over the cells —
// both followed by line-of-sight string pulling — and A* over the navigation mesh followed by the funnel algorithm.
//
// The two backends agree bit for bit. Grid costs are integers; the mesh search, the funnel and the walking use f64
// arithmetic in the same order on values read from f32 arrays — the natural arithmetic of JavaScript, and the same
// instructions in WebAssembly — so no Math.fround is needed in a hot path and the agreement check compares with tolerance 0.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { createRandom } from '../engine/core/random.js';
import * as random from '../common/random/random.js';
import * as agentsModule from '../engine/navigation/agents.js';
import * as funnelModule from '../engine/navigation/funnel.js';
import * as gridQuery from '../engine/navigation/grid_query.js';
import * as gridSearch from '../engine/navigation/grid_search.js';
import { generateMap } from '../engine/navigation/map_generator.js';
import { buildMesh, mergeFreeCells } from '../engine/navigation/mesh_builder.js';
import * as meshSearch from '../engine/navigation/mesh_search.js';
import { copyMeshIntoModule } from '../engine/navigation/mesh_transfer.js';
import * as navigationMesh from '../engine/navigation/navigation_mesh.js';
import * as trafficModule from '../engine/navigation/traffic.js';

export const MAP_SIZE = 256;
export const WAYPOINT_LIMIT = 24;
export const MODES = ['grid', 'jump', 'mesh'];
export const MODE_LABELS = { grid: 'grid A*', jump: 'jump point search', mesh: 'nav-mesh + funnel' };
export const MODE_DEFAULT_COUNTS = { grid: 32, jump: 128, mesh: 512 };
export const MODE_BENCHMARK_COUNTS = { grid: [16, 32, 64, 128], jump: [64, 128, 256, 512], mesh: [256, 512, 1024, 2048] };
const MINIMUM_AGENT_COUNT = 2048;
const AGENTS_PER_QUERY = 4;
const CIRCLE_FLOATS = 4;
const POSITION_FLOATS = agentsModule.POSITION_FLOATS;
const PORTAL_MARGIN = 0.3;
const AGENT_RADIUS = 0.6;
const WAITING_COLOR = 0x8a8a8a;
const PALETTE = [0xf26522, 0x42a5f5, 0xfbc02d, 0x4ece44, 0xa855f7, 0xf4807f, 0x26a69a, 0xff9d6a];
const MINIMUM_SPEED = 5;
const MAXIMUM_SPEED = 9;

const BUFFER_CELLS = 0;
const BUFFER_POSITIONS = 1;
const BUFFER_GOALS = 2;
const BUFFER_SPEEDS = 3;
const BUFFER_WAYPOINTS = 4;
const BUFFER_WAYPOINT_COUNTS = 5;
const BUFFER_WAYPOINT_CURSORS = 6;
const BUFFER_STATES = 7;
const BUFFER_GENERATOR = 8;
const BUFFER_CIRCLES = 9;
const BUFFER_MESH_FIRST = 10;
const STATE_BUFFER_NAMES = [
  'cells', 'positions', 'goals', 'speeds', 'waypoints', 'waypointCounts', 'waypointCursors', 'states', 'generator',
];

/**
 * @param {number} count path queries per step
 * @returns {number} agents on the map: enough that every one waits a few steps for its turn
 */
export function agentCountFor(count) {
  return Math.max(MINIMUM_AGENT_COUNT, count * AGENTS_PER_QUERY);
}

/**
 * @param {Uint8Array} cells
 * @returns {any} the navigation mesh of a map, with the rectangles it was built from
 */
function buildMapMesh(cells) {
  return buildMesh({ width: MAP_SIZE, height: MAP_SIZE, rectangles: mergeFreeCells(cells, MAP_SIZE, MAP_SIZE) });
}

const worlds = new Map();

/**
 * The map and its mesh for a configuration; made once and shared by both backends.
 *
 * @param {{ seed: number, density: number }} configuration
 * @returns {{ map: { cells: Uint8Array, freeCount: number }, mesh: any }}
 */
function worldFor(configuration) {
  const key = `${configuration.seed}:${configuration.density}`;
  let world = worlds.get(key);
  if (!world) {
    const map = generateMap({ width: MAP_SIZE, height: MAP_SIZE, seed: configuration.seed, density: configuration.density });
    world = { map, mesh: buildMapMesh(map.cells) };
    worlds.clear();
    worlds.set(key, world);
  }
  return world;
}

/**
 * Writes the map, the first position and the speed of every agent and the seed of the generator into the state
 * buffers of either backend, so both start from the same bits.
 *
 * @param {Record<string, any>} buffers
 * @param {{ seed: number }} configuration
 * @param {{ map: { cells: Uint8Array } }} world
 */
function fillInitialState(buffers, configuration, world) {
  const { cells, positions, speeds, generator } = buffers;
  cells.set(world.map.cells);
  const setupRandom = createRandom(configuration.seed + 977);
  const agentCount = speeds.length;
  for (let agent = 0; agent < agentCount; agent += 1) {
    let cell = 0;
    while (cells[cell] === 0) {
      cell = setupRandom.integer(MAP_SIZE * MAP_SIZE);
    }
    positions[agent * POSITION_FLOATS] = (cell % MAP_SIZE) + 0.5;
    positions[agent * POSITION_FLOATS + 1] = Math.floor(cell / MAP_SIZE) + 0.5;
    positions[agent * POSITION_FLOATS + 2] = 0;
    speeds[agent] = setupRandom.range(MINIMUM_SPEED, MAXIMUM_SPEED);
  }
  random.seed(generator, configuration.seed);
}

/**
 * @param {Uint8Array} first
 * @param {Uint8Array} second
 * @returns {boolean}
 */
function haveSameCells(first, second) {
  for (let cell = 0; cell < first.length; cell += 1) {
    if (first[cell] !== second[cell]) {
      return false;
    }
  }
  return true;
}

/**
 * Adds what the page needs beyond the backend contract, the same for both backends because it works on the shared
 * state buffers: the current mesh (for drawing), painting walls, and one goal for everybody.
 *
 * @param {any} backend
 * @param {(mesh: any) => void} applyMesh gives a new mesh to the backend's searches
 */
function addMapMethods(backend, applyMesh) {
  backend.mesh = null;
  backend.meshVersion = 0;
  backend.mapIsDirty = false;

  backend.useMesh = (mesh) => {
    backend.mesh = mesh;
    backend.meshVersion += 1;
    backend.mapIsDirty = false;
    applyMesh(mesh);
  };

  /** Uses the world's mesh when the cells are still the generated ones, else builds a mesh from the cells. */
  backend.useMeshOfCells = (world) => {
    const cells = backend.buffers.cells;
    backend.useMesh(world && haveSameCells(cells, world.map.cells) ? world.mesh : buildMapMesh(cells));
  };

  /** Sets the cells within a radius of a point to wall (0) or free (1); the outer ring of the map stays wall. */
  backend.paint = (centerX, centerY, radius, value) => {
    const cells = backend.buffers.cells;
    const firstX = Math.max(1, Math.floor(centerX - radius));
    const lastX = Math.min(MAP_SIZE - 2, Math.floor(centerX + radius));
    const firstY = Math.max(1, Math.floor(centerY - radius));
    const lastY = Math.min(MAP_SIZE - 2, Math.floor(centerY + radius));
    for (let y = firstY; y <= lastY; y += 1) {
      for (let x = firstX; x <= lastX; x += 1) {
        const offsetX = x + 0.5 - centerX;
        const offsetY = y + 0.5 - centerY;
        if (offsetX * offsetX + offsetY * offsetY <= radius * radius && cells[y * MAP_SIZE + x] !== value) {
          cells[y * MAP_SIZE + x] = value;
          backend.mapIsDirty = true;
        }
      }
    }
  };

  /** After painting: builds the mesh of the changed map. Paths are planned again as the agents' turns come. */
  backend.commitMap = () => {
    if (backend.mapIsDirty) {
      backend.useMesh(buildMapMesh(backend.buffers.cells));
    }
  };

  /** Sends every agent to one point (a free cell); each one turns there at its next query. */
  backend.setCommonGoal = (x, y) => {
    const { cells, goals, states } = backend.buffers;
    const cellX = Math.floor(x);
    const cellY = Math.floor(y);
    if (cellX < 1 || cellY < 1 || cellX > MAP_SIZE - 2 || cellY > MAP_SIZE - 2 || cells[cellY * MAP_SIZE + cellX] === 0) {
      return false;
    }
    for (let agent = 0; agent < states.length; agent += 1) {
      goals[agent * POSITION_FLOATS] = cellX + 0.5;
      goals[agent * POSITION_FLOATS + 1] = cellY + 0.5;
      goals[agent * POSITION_FLOATS + 2] = 0;
      const state = states[agent] & agentsModule.STATE_MASK;
      states[agent] = state === agentsModule.STATE_NEEDS_GOAL ? agentsModule.STATE_NEEDS_PATH : state;
    }
    return true;
  };
}

/**
 * The JavaScript backend: the same modules as scene.bokki imports, in JavaScript.
 *
 * @returns {any} a backend (see engine/core/backend.js)
 */
function createJsBackend() {
  const agents = new agentsModule.AgentSet();
  const generator = new Uint32Array(4);
  const grid = new gridSearch.GridSearch();
  const search = new meshSearch.MeshSearch();
  const funnel = new funnelModule.Funnel();
  const flow = new trafficModule.Traffic();
  let world = null;
  let cells = new Uint8Array(0);
  let circles = new Float32Array(0);
  let routePoints = new Float32Array(0);
  let queriesPerStep = 0;
  let mode = 'grid';
  let expandedCount = 0;

  const planOnGrid = (agent, useJumpPoints) => {
    const startPolygon = trafficModule.anchor(flow, agent);
    if (startPolygon === navigationMesh.ABSENT) {
      return;
    }
    trafficModule.ensureGoal(flow, agent, startPolygon);
    const position = agent * POSITION_FLOATS;
    const startCell = gridQuery.freeCellNear(cells, MAP_SIZE, agents.positions[position], agents.positions[position + 1]);
    if (startCell === gridSearch.ABSENT) {
      trafficModule.finishQuery(flow, agent, routePoints, 0, 0);
      return;
    }
    const goalCell = Math.trunc(agents.goals[position + 1]) * MAP_SIZE + Math.trunc(agents.goals[position]);
    const pointCount = gridQuery.findRoute(grid, startCell, goalCell, useJumpPoints, routePoints, WAYPOINT_LIMIT + 1);
    trafficModule.finishQuery(flow, agent, routePoints, pointCount, gridQuery.pathLength());
  };

  const writeCircles = () => {
    const count = agents.count;
    const positions = agents.positions;
    const states = agents.states;
    for (let agent = 0; agent < count; agent += 1) {
      const circle = agent * CIRCLE_FLOATS;
      circles[circle] = positions[agent * POSITION_FLOATS];
      circles[circle + 1] = positions[agent * POSITION_FLOATS + 1];
      circles[circle + 2] = AGENT_RADIUS;
      circles[circle + 3] = (states[agent] & agentsModule.STATE_MASK) === agentsModule.STATE_WALKING ? PALETTE[agent & 7] : WAITING_COLOR;
    }
  };

  const backend = {
    name: BACKEND_JS,
    buffers: {
      get cells() { return cells; },
      get positions() { return agents.positions; },
      get goals() { return agents.goals; },
      get speeds() { return agents.speeds; },
      get waypoints() { return agents.waypoints; },
      get waypointCounts() { return agents.waypointCounts; },
      get waypointCursors() { return agents.waypointCursors; },
      get states() { return agents.states; },
      get generator() { return generator; },
      get circles() { return circles; },
    },
    counts: {
      get circles() { return agents.count; },
    },
    values: {
      get queries() { return flow.queryCount; },
      get 'nodes expanded'() { return expandedCount; },
      get 'path length'() { return flow.pathLengthSum / Math.max(1, flow.queryCount - flow.failedCount); },
      get 'no path'() { return flow.failedCount; },
    },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      world = worldFor(configuration);
      const agentCount = agentCountFor(configuration.count);
      queriesPerStep = configuration.count;
      mode = configuration.mode;
      expandedCount = 0;
      cells = new Uint8Array(MAP_SIZE * MAP_SIZE);
      agentsModule.initialize(agents, agentCount, WAYPOINT_LIMIT);
      circles = new Float32Array(agentCount * CIRCLE_FLOATS);
      routePoints = new Float32Array((WAYPOINT_LIMIT + 1) * gridQuery.POINT_FLOATS);
      gridSearch.initialize(grid, cells, MAP_SIZE, MAP_SIZE);
      trafficModule.initialize(flow, world.mesh, agents, generator, MAP_SIZE, MAP_SIZE);
      fillInitialState(backend.buffers, configuration, world);
      backend.useMesh(world.mesh);
      writeCircles();
    },

    step(deltaSeconds) {
      trafficModule.beginStep(flow);
      grid.expandedCount = 0;
      search.expandedCount = 0;
      const queries = Math.min(queriesPerStep, agents.count);
      if (mode === 'mesh') {
        trafficModule.planBatchOnMesh(flow, search, funnel, queries, 0);
      } else {
        const useJumpPoints = mode === 'jump' ? 1 : 0;
        for (let served = 0; served < queries; served += 1) {
          planOnGrid(trafficModule.nextAgent(flow), useJumpPoints);
        }
      }
      expandedCount = grid.expandedCount + search.expandedCount;
      agentsModule.advance(agents, deltaSeconds, cells, MAP_SIZE);
      writeCircles();
    },

    exportState() {
      return { buffers: backend.buffers, scalars: { cursor: flow.cursor } };
    },

    importState(state) {
      copyBuffers(state.buffers, backend.buffers, STATE_BUFFER_NAMES);
      flow.cursor = state.scalars.cursor;
      backend.useMeshOfCells(world);
      writeCircles();
    },

    dispose() {},
  };
  addMapMethods(backend, (mesh) => {
    flow.mesh = mesh;
    meshSearch.initialize(search, mesh.polygonCount, 0, PORTAL_MARGIN);
    funnelModule.initialize(funnel, mesh.polygonCount);
  });
  return backend;
}

/**
 * Wraps scene.wasm as a backend. The module owns every buffer; the mesh is built here and copied into its memory.
 *
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend
 */
function createWasmSceneBackend(module) {
  const { exports } = module;
  let world = null;
  const registered = (type, identifier) => ({
    type,
    address: () => exports.bufferAddress(identifier),
    length: () => exports.bufferLength(identifier),
  });
  const backend = createWasmBackend({
    module,
    buffers: {
      cells: registered(Uint8Array, BUFFER_CELLS),
      positions: registered(Float32Array, BUFFER_POSITIONS),
      goals: registered(Float32Array, BUFFER_GOALS),
      speeds: registered(Float32Array, BUFFER_SPEEDS),
      waypoints: registered(Float32Array, BUFFER_WAYPOINTS),
      waypointCounts: registered(Uint32Array, BUFFER_WAYPOINT_COUNTS),
      waypointCursors: registered(Uint32Array, BUFFER_WAYPOINT_CURSORS),
      states: registered(Uint32Array, BUFFER_STATES),
      generator: registered(Uint32Array, BUFFER_GENERATOR),
      circles: registered(Float32Array, BUFFER_CIRCLES),
    },
    counts: {
      circles: () => exports.getAgentCount(),
    },
    values: {
      queries: () => exports.getQueryCount(),
      'nodes expanded': () => exports.getExpandedCount(),
      'path length': () => exports.getPathLengthSum() / Math.max(1, exports.getQueryCount() - exports.getFailedCount()),
      'no path': () => exports.getFailedCount(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(_, configuration) {
      exports.initialize(MAP_SIZE, MAP_SIZE, agentCountFor(configuration.count), configuration.count, MODES.indexOf(configuration.mode));
    },
    step(_, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: () => ({ cursor: exports.getCursor() >>> 0 }),
    importScalars(_, scalars) {
      exports.setCursor(scalars.cursor);
    },
    afterImport() {
      backend.useMeshOfCells(world);
      exports.refreshInstances();
    },
  });
  addMapMethods(backend, (mesh) => copyMeshIntoModule(module, mesh, BUFFER_MESH_FIRST));
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    world = worldFor(configuration);
    allocate(configuration);
    fillInitialState(backend.buffers, configuration, world);
    backend.useMesh(world.mesh);
    exports.refreshInstances();
  };
  return backend;
}

const EXACT = { absoluteTolerance: 0, relativeTolerance: 0 };
const AGREEMENT_BUFFERS = ['positions', 'goals', 'waypoints', 'waypointCounts', 'waypointCursors', 'states', 'generator'];
const AGREEMENT_STEPS = 90;

/**
 * Runs both backends side by side in one mode — with walls painted halfway through, so the rebuilt mesh, agents caught
 * in walls and goals that vanished are covered too — and compares every state buffer and every count bit for bit.
 *
 * @param {any} first
 * @param {any} second
 * @param {string} mode
 * @returns {{ passed: boolean, queries: number, expanded: number, pathLength: number }}
 */
function compareMode(first, second, mode) {
  const configuration = Object.freeze({ ...sceneDefinition.configuration, seed: 3, count: MODE_DEFAULT_COUNTS[mode], mode });
  first.initialize(configuration);
  second.initialize(configuration);
  second.importState(first.exportState());
  let passed = true;
  let queries = 0;
  let expanded = 0;
  let pathLength = 0;
  for (let step = 0; step < AGREEMENT_STEPS; step += 1) {
    if (step === AGREEMENT_STEPS / 3) {
      for (const backend of [first, second]) {
        backend.paint(70, 60, 9, 0);
        backend.paint(150, 170, 14, 0);
        backend.paint(100, 100, 6, 1);
        backend.commitMap();
        backend.setCommonGoal(40.5, 200.5);
      }
    }
    first.step(sceneDefinition.fixedDeltaSeconds);
    second.step(sceneDefinition.fixedDeltaSeconds);
    for (const label of ['queries', 'nodes expanded', 'path length', 'no path']) {
      passed = passed && first.values[label] === second.values[label];
    }
    queries += first.values.queries;
    expanded += first.values['nodes expanded'];
    pathLength += first.values['path length'];
  }
  for (const name of AGREEMENT_BUFFERS) {
    const left = first.buffers[name];
    const right = second.buffers[name];
    passed = passed && left.length === right.length;
    for (let index = 0; index < left.length && passed; index += 1) {
      passed = left[index] === right[index];
    }
  }
  return { passed, queries, expanded, pathLength: pathLength / AGREEMENT_STEPS };
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-pathfinding-2d',
  title: 'Pathfinding 2D · grid A*, jump points, nav-mesh',
  entityLabel: 'queries / step',
  counts: [8, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096],
  defaultCount: MODE_DEFAULT_COUNTS.grid,
  benchmarkCounts: MODE_BENCHMARK_COUNTS.grid,
  fixedDeltaSeconds: 1 / 60,
  configuration: { mode: 'grid', density: 0.5 },
  // One variant per search. Each compares its own mode bit for bit; the first one (what the benchmark runs when no
  // variant is named) compares all three.
  variantLabel: 'search',
  variants: Object.fromEntries(MODES.map((mode, index) => [mode, {
    label: MODE_LABELS[mode],
    configuration: { mode },
    defaultCount: MODE_DEFAULT_COUNTS[mode],
    benchmarkCounts: MODE_BENCHMARK_COUNTS[mode],
    agreement: index === 0 ? { count: MODE_DEFAULT_COUNTS[mode] } : {
      count: MODE_DEFAULT_COUNTS[mode],
      compare(first, second) {
        const result = compareMode(first, second, mode);
        return { passed: result.passed, [mode]: result };
      },
    },
  }])),
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  // Paths are compared exactly: the same waypoints, the same agents on the same spot, the same random numbers drawn.
  agreement: {
    count: MODE_DEFAULT_COUNTS.grid,
    steps: AGREEMENT_STEPS,
    buffers: Object.fromEntries(AGREEMENT_BUFFERS.map((name) => [name, EXACT])),
    compare(first, second) {
      const modes = Object.fromEntries(MODES.map((mode) => [mode, compareMode(first, second, mode)]));
      return { passed: MODES.every((mode) => modes[mode].passed), ...modes };
    },
  },
};
