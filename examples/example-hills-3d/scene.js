// One height field for navigation, pedestrian avoidance and a flock above the routes.
import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { PALETTE_SIZE } from '../engine/crowd/appearance.js';
import * as flockModule from '../engine/crowd/flock3.js';
import * as flockHost from '../engine/crowd/flock3_host.js';
import { SOLID_FLOATS, writeWalkers } from '../engine/crowd/height_field.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';
import * as crowdHost from '../engine/crowd/planar_crowd_host.js';
import {
  FIELD_COUNT, FLOCK_SEARCH_DISTANCE, NEIGHBORS_PER_AGENT, TERRAIN_SEARCH_DISTANCE,
  buildFlock, buildTerrain, flockBounds, terrainArena, population,
} from './scenarios.js';

const HEAD_COLOR = 0xe8cdae;
const air = name => 'air_' + name;
const stateBufferNames = [
  ...crowdModule.STATE_BUFFER_NAMES, 'heights', 'palette', ...flockModule.STATE_BUFFER_NAMES.map(air),
];

function populate(buffers, config) {
  const { walkers, birds } = population(config.count);
  buildTerrain(buffers, { ...config, count: walkers });
  const sky = Object.fromEntries(flockModule.STATE_BUFFER_NAMES.map(k => [k, buffers[air(k)]]));
  buildFlock(sky, { ...config, count: birds }, buffers, terrainArena(walkers));
}

function createJsBackend() {
  const crowd = crowdModule.createPlanarCrowd();
  const flock = flockModule.createFlock();
  const buffers = {};
  const values = crowdHost.createJsValues(crowd);
  Object.defineProperty(values, 'frightened', { enumerable: true, get: () => flock.frightened });
  function refreshWalkers() {
    writeWalkers(buffers.bodies, buffers.heads, crowd.layout, buffers.heights, crowd.positionX, crowd.positionY,
      crowd.velocityX, crowd.velocityY, crowd.radii, crowd.groups, crowd.states, buffers.palette,
      crowd.parameters[crowdModule.COLOR_MODE] | 0, 1 / crowd.parameters[crowdModule.TOP_SPEED],
      HEAD_COLOR, crowd.agentCount);
  }
  function refresh() {
    flock.refreshSolids();
    refreshWalkers();
  }
  function rebuild() {
    flock.parkUnused();
    crowd.rebuildFields();
    refresh();
  }
  return {
    name: BACKEND_JS, buffers, stateBufferNames, values, refresh, rebuild,
    counts: { get walkers() { return crowd.agentCount; }, get boids() { return flock.boidCount; } },
    initialize(config) {
      const { walkers, birds } = population(config.count);
      const arena = terrainArena(walkers);
      crowd.allocate(walkers, arena.originX, arena.originY, arena.cellSize, arena.columns, arena.rows,
        FIELD_COUNT, TERRAIN_SEARCH_DISTANCE, NEIGHBORS_PER_AGENT);
      const { low, high } = flockBounds(birds);
      flock.allocate(birds, ...low, ...high, FLOCK_SEARCH_DISTANCE);
      for (const k of crowdModule.STATE_BUFFER_NAMES) buffers[k] = crowd[k];
      for (const k of flockModule.STATE_BUFFER_NAMES) buffers[air(k)] = flock[k];
      buffers.air_solids = flock.solids;
      buffers.clearance = crowd.clearance;
      buffers.heights = new Float32Array((arena.columns + 1) * (arena.rows + 1));
      buffers.palette = new Float32Array(PALETTE_SIZE);
      buffers.bodies = new Float32Array(walkers * SOLID_FLOATS);
      buffers.heads = new Float32Array(walkers * SOLID_FLOATS);
      populate(buffers, config);
      rebuild();
    },
    step(dt) {
      crowd.step(dt);
      flock.step(dt);
      refreshWalkers();
    },
    exportState: () => ({ buffers, scalars: crowdHost.exportJsScalars(crowd) }),
    importState(state) {
      copyBuffers(state.buffers, buffers, stateBufferNames);
      crowdHost.importJsScalars(crowd, state.scalars);
      flock.parkUnused();
      crowd.restoreFields();
      refresh();
    },
    dispose() {},
  };
}

function createWasmSceneBackend(module) {
  const buffers = crowdHost.describeWasmBuffers();
  for (const [k, view] of Object.entries(flockHost.describeWasmBuffers())) buffers[air(k)] = view;
  for (const [name, getter] of [['bodies', 'getBodies'], ['heads', 'getHeads']]) {
    buffers[name] = {
      type: Float32Array, address: e => e[getter](), length: e => e.getAgentCount() * SOLID_FLOATS,
    };
  }
  buffers.heights = {
    type: Float32Array, address: e => e.getHeights(),
    length(e) {
      const arena = terrainArena(e.getAgentCount());
      return (arena.columns + 1) * (arena.rows + 1);
    },
  };
  const backend = createWasmBackend({
    module, buffers, stateBufferNames,
    counts: { boids: e => e.getBoidCount(), walkers: e => e.getAgentCount() },
    values: { ...crowdHost.describeWasmValues(), frightened: e => e.getFrightened() },
    initialize(e, config) {
      const { walkers, birds } = population(config.count);
      const arena = terrainArena(walkers);
      const { low, high } = flockBounds(birds);
      e.allocateTerrain(walkers, arena.originX, arena.originY, arena.cellSize, arena.columns, arena.rows,
        FIELD_COUNT, TERRAIN_SEARCH_DISTANCE, NEIGHBORS_PER_AGENT);
      e.allocateFlock(birds, ...low, ...high, FLOCK_SEARCH_DISTANCE);
    },
    step: (e, dt) => e.step(dt),
    exportScalars: crowdHost.exportWasmScalars,
    importScalars: crowdHost.importWasmScalars,
    afterImport: e => e.restore(),
  });
  const allocate = backend.initialize;
  backend.initialize = config => {
    allocate(config);
    populate(backend.buffers, config);
    module.exports.rebuild();
  };
  backend.rebuild = () => module.exports.rebuild();
  backend.refresh = () => module.exports.refresh();
  return backend;
}

export const sceneDefinition = {
  name: 'example-hills-3d',
  title: '3D hill navigation',
  entityLabel: 'agents',
  counts: [2000, 4000, 8000, 16000, 32000, 64000],
  defaultCount: 16000,
  benchmarkCounts: [4000, 16000, 64000],
  fixedDeltaSeconds: 1 / 60,
  configuration: { predators: 3 },
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  agreement: {
    count: 4000, steps: 10,
    buffers: Object.fromEntries(['positionX', 'positionY', 'air_positionX', 'air_positionY', 'air_positionZ']
      .map(name => [name, { absoluteTolerance: 0.005, relativeTolerance: 0.0001 }])),
  },
};
