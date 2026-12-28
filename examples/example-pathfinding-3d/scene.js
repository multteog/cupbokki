// scene.js: the scene definition of the 3D pathfinding example — the JavaScript backend, the wrapper around scene.wasm,
// and what both share: the terrain, its navigation mesh, the first positions of the agents. No DOM use.
//
// The workload is a fixed number of path queries per step (the entity count), served to the agents in turn: A* over
// the polygons of the mesh with costs measured along the slopes, then the funnel algorithm, then the points where the
// path crosses every polygon edge, so that it follows the ramps. An agent that has arrived gets a new random goal.
//
// The two backends agree bit for bit: search, funnel and walking use f64 arithmetic in the same order on values read
// from f32 arrays — plain JavaScript numbers on one side, f64 instructions on the other.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { createRandom } from '../engine/core/random.js';
import * as random from '../common/random/random.js';
import * as agentsModule from '../engine/navigation/agents.js';
import * as funnelModule from '../engine/navigation/funnel.js';
import { buildMesh } from '../engine/navigation/mesh_builder.js';
import * as meshSearch from '../engine/navigation/mesh_search.js';
import { copyMeshIntoModule } from '../engine/navigation/mesh_transfer.js';
import * as navigationMesh from '../engine/navigation/navigation_mesh.js';
import { generateTerrain } from '../engine/navigation/terrain_generator.js';
import * as trafficModule from '../engine/navigation/traffic.js';

export const TERRAIN_SIZE = 160;
export const WAYPOINT_LIMIT = 40;
export const AGENT_RADIUS = 0.5;
const MINIMUM_AGENT_COUNT = 2048;
const AGENTS_PER_QUERY = 4;
const SOLID_FLOATS = 12;
const POSITION_FLOATS = agentsModule.POSITION_FLOATS;
const PORTAL_MARGIN = 0.35;
const CLIMB_PENALTY = 0.75;
const WAITING_COLOR = 0x8a8a8a;
const PALETTE = [0xf26522, 0x2196f3, 0xfbc02d, 0x388e3c, 0x9c27b0, 0xe91e63, 0x009090, 0xff7043];
const MINIMUM_SPEED = 4;
const MAXIMUM_SPEED = 8;

const BUFFER_POSITIONS = 1;
const BUFFER_GOALS = 2;
const BUFFER_SPEEDS = 3;
const BUFFER_WAYPOINTS = 4;
const BUFFER_WAYPOINT_COUNTS = 5;
const BUFFER_WAYPOINT_CURSORS = 6;
const BUFFER_STATES = 7;
const BUFFER_GENERATOR = 8;
const BUFFER_SOLIDS = 9;
const BUFFER_MESH_FIRST = 10;
const STATE_BUFFER_NAMES = ['positions', 'goals', 'speeds', 'waypoints', 'waypointCounts', 'waypointCursors', 'states', 'generator'];

/**
 * @param {number} count path queries per step
 * @returns {number} agents on the terrain
 */
export function agentCountFor(count) {
  return Math.max(MINIMUM_AGENT_COUNT, count * AGENTS_PER_QUERY);
}

const worlds = new Map();

/**
 * The terrain and its mesh for a configuration; made once and shared by both backends and the page.
 *
 * @param {{ seed: number, density: number }} configuration
 * @returns {{ terrain: any, mesh: any }}
 */
export function worldFor(configuration) {
  const key = `${configuration.seed}:${configuration.density}`;
  let world = worlds.get(key);
  if (!world) {
    const terrain = generateTerrain({ width: TERRAIN_SIZE, height: TERRAIN_SIZE, seed: configuration.seed, density: configuration.density });
    world = { terrain, mesh: buildMesh({ width: TERRAIN_SIZE, height: TERRAIN_SIZE, rectangles: terrain.rectangles }) };
    worlds.clear();
    worlds.set(key, world);
  }
  return world;
}

/**
 * Writes the first position and the speed of every agent and the seed of the generator into the state buffers of
 * either backend, so both start from the same bits.
 *
 * @param {Record<string, any>} buffers
 * @param {{ seed: number }} configuration
 * @param {{ mesh: any }} world
 */
function fillInitialState(buffers, configuration, world) {
  const { positions, speeds, generator } = buffers;
  const setupRandom = createRandom(configuration.seed + 977);
  const agentCount = speeds.length;
  for (let agent = 0; agent < agentCount; agent += 1) {
    let polygon = navigationMesh.ABSENT;
    let x = 0;
    let y = 0;
    while (polygon === navigationMesh.ABSENT) {
      x = setupRandom.integer(TERRAIN_SIZE) + 0.5;
      y = setupRandom.integer(TERRAIN_SIZE) + 0.5;
      polygon = navigationMesh.locate(world.mesh, x, y, 0);
    }
    positions[agent * POSITION_FLOATS] = x;
    positions[agent * POSITION_FLOATS + 1] = y;
    positions[agent * POSITION_FLOATS + 2] = navigationMesh.heightAt(world.mesh, polygon, x, y);
    speeds[agent] = setupRandom.range(MINIMUM_SPEED, MAXIMUM_SPEED);
  }
  random.seed(generator, configuration.seed);
}

/**
 * Adds what the page needs beyond the backend contract; it works on the shared state buffers, so it is the same for
 * both backends.
 *
 * @param {any} backend
 */
function addPageMethods(backend) {
  backend.mesh = null;

  /** Sends every agent to one point of the ground plane; each one turns there at its next query. */
  backend.setCommonGoal = (x, y) => {
    const { goals, states } = backend.buffers;
    const polygon = navigationMesh.locate(backend.mesh, x, y, 0);
    if (polygon === navigationMesh.ABSENT) {
      return false;
    }
    const height = navigationMesh.heightAt(backend.mesh, polygon, x, y);
    for (let agent = 0; agent < states.length; agent += 1) {
      goals[agent * POSITION_FLOATS] = x;
      goals[agent * POSITION_FLOATS + 1] = y;
      goals[agent * POSITION_FLOATS + 2] = height;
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
  const search = new meshSearch.MeshSearch();
  const funnel = new funnelModule.Funnel();
  const flow = new trafficModule.Traffic();
  let solids = new Float32Array(0);
  let queriesPerStep = 0;

  const writeSolids = () => {
    const count = agents.count;
    const positions = agents.positions;
    const states = agents.states;
    for (let agent = 0; agent < count; agent += 1) {
      const solid = agent * SOLID_FLOATS;
      const position = agent * POSITION_FLOATS;
      solids[solid] = positions[position];
      solids[solid + 1] = positions[position + 2] + AGENT_RADIUS;
      solids[solid + 2] = positions[position + 1];
      solids[solid + 3] = (states[agent] & agentsModule.STATE_MASK) === agentsModule.STATE_WALKING ? PALETTE[agent & 7] : WAITING_COLOR;
      solids[solid + 4] = AGENT_RADIUS;
      solids[solid + 5] = AGENT_RADIUS;
      solids[solid + 6] = AGENT_RADIUS;
      solids[solid + 11] = 1;
    }
  };

  const backend = {
    name: BACKEND_JS,
    buffers: {
      get positions() { return agents.positions; },
      get goals() { return agents.goals; },
      get speeds() { return agents.speeds; },
      get waypoints() { return agents.waypoints; },
      get waypointCounts() { return agents.waypointCounts; },
      get waypointCursors() { return agents.waypointCursors; },
      get states() { return agents.states; },
      get generator() { return generator; },
      get solids() { return solids; },
    },
    counts: {
      get spheres() { return agents.count; },
    },
    values: {
      get queries() { return flow.queryCount; },
      get 'polygons expanded'() { return search.expandedCount; },
      get 'path length'() { return flow.pathLengthSum / Math.max(1, flow.queryCount - flow.failedCount); },
      get 'no path'() { return flow.failedCount; },
    },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      const world = worldFor(configuration);
      const agentCount = agentCountFor(configuration.count);
      queriesPerStep = configuration.count;
      backend.mesh = world.mesh;
      agentsModule.initialize(agents, agentCount, WAYPOINT_LIMIT);
      solids = new Float32Array(agentCount * SOLID_FLOATS);
      trafficModule.initialize(flow, world.mesh, agents, generator, TERRAIN_SIZE, TERRAIN_SIZE);
      meshSearch.initialize(search, world.mesh.polygonCount, CLIMB_PENALTY, PORTAL_MARGIN);
      funnelModule.initialize(funnel, world.mesh.polygonCount);
      fillInitialState(backend.buffers, configuration, world);
      writeSolids();
    },

    step(deltaSeconds) {
      trafficModule.beginStep(flow);
      search.expandedCount = 0;
      trafficModule.planBatchOnMesh(flow, search, funnel, Math.min(queriesPerStep, agents.count), 1);
      agentsModule.advance(agents, deltaSeconds, null, 0);
      writeSolids();
    },

    exportState() {
      return { buffers: backend.buffers, scalars: { cursor: flow.cursor } };
    },

    importState(state) {
      copyBuffers(state.buffers, backend.buffers, STATE_BUFFER_NAMES);
      flow.cursor = state.scalars.cursor;
      writeSolids();
    },

    dispose() {},
  };
  addPageMethods(backend);
  return backend;
}

/**
 * Wraps scene.wasm as a backend. The module owns every buffer; the mesh is copied into its memory.
 *
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend
 */
function createWasmSceneBackend(module) {
  const { exports } = module;
  const registered = (type, identifier) => ({
    type,
    address: () => exports.bufferAddress(identifier),
    length: () => exports.bufferLength(identifier),
  });
  const backend = createWasmBackend({
    module,
    buffers: {
      positions: registered(Float32Array, BUFFER_POSITIONS),
      goals: registered(Float32Array, BUFFER_GOALS),
      speeds: registered(Float32Array, BUFFER_SPEEDS),
      waypoints: registered(Float32Array, BUFFER_WAYPOINTS),
      waypointCounts: registered(Uint32Array, BUFFER_WAYPOINT_COUNTS),
      waypointCursors: registered(Uint32Array, BUFFER_WAYPOINT_CURSORS),
      states: registered(Uint32Array, BUFFER_STATES),
      generator: registered(Uint32Array, BUFFER_GENERATOR),
      solids: registered(Float32Array, BUFFER_SOLIDS),
    },
    counts: {
      spheres: () => exports.getAgentCount(),
    },
    values: {
      queries: () => exports.getQueryCount(),
      'polygons expanded': () => exports.getExpandedCount(),
      'path length': () => exports.getPathLengthSum() / Math.max(1, exports.getQueryCount() - exports.getFailedCount()),
      'no path': () => exports.getFailedCount(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(_, configuration) {
      exports.initialize(TERRAIN_SIZE, TERRAIN_SIZE, agentCountFor(configuration.count), configuration.count);
    },
    step(_, deltaSeconds) {
      exports.step(deltaSeconds);
    },
    exportScalars: () => ({ cursor: exports.getCursor() >>> 0 }),
    importScalars(_, scalars) {
      exports.setCursor(scalars.cursor);
    },
    afterImport() {
      exports.refreshInstances();
    },
  });
  addPageMethods(backend);
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    const world = worldFor(configuration);
    allocate(configuration);
    backend.mesh = world.mesh;
    copyMeshIntoModule(module, world.mesh, BUFFER_MESH_FIRST);
    fillInitialState(backend.buffers, configuration, world);
    exports.refreshInstances();
  };
  return backend;
}

const EXACT = { absoluteTolerance: 0, relativeTolerance: 0 };

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-pathfinding-3d',
  title: 'Pathfinding 3D · nav-mesh over terraces and ramps',
  entityLabel: 'queries / step',
  counts: [64, 128, 256, 512, 1024, 2048, 4096, 8192],
  defaultCount: 512,
  benchmarkCounts: [256, 512, 1024, 2048],
  fixedDeltaSeconds: 1 / 60,
  configuration: { density: 0.5 },
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  // Paths are compared exactly: the same waypoints, the same agents on the same spot, the same random numbers drawn.
  agreement: {
    count: 512,
    steps: 240,
    buffers: Object.fromEntries(STATE_BUFFER_NAMES.map((name) => [name, EXACT])),
    compare(first, second) {
      for (const backend of [first, second]) {
        backend.setCommonGoal(TERRAIN_SIZE / 2 + 0.5, TERRAIN_SIZE / 2 + 0.5);
      }
      let passed = true;
      for (let step = 0; step < 60; step += 1) {
        first.step(sceneDefinition.fixedDeltaSeconds);
        second.step(sceneDefinition.fixedDeltaSeconds);
        for (const label of ['queries', 'polygons expanded', 'path length', 'no path']) {
          passed = passed && first.values[label] === second.values[label];
        }
      }
      for (const name of STATE_BUFFER_NAMES) {
        const left = first.buffers[name];
        const right = second.buffers[name];
        for (let index = 0; index < left.length && passed; index += 1) {
          passed = left[index] === right[index];
        }
      }
      return { passed, commonGoalSteps: 60 };
    },
  },
};
