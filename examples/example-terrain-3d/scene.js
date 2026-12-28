// scene.js: the scene definition of the 3D terrain example — a box of fractal gradient noise, regenerated and meshed every
// step while the noise scrolls ("flying") and morphs, on engine/terrain in both languages. No DOM use.
//
// The whole scene is a function of three offsets, so they are the only state. WebAssembly evaluates the noise in single
// precision, four samples per f32x4, JavaScript in double precision, so the field agrees within a tolerance. A sample
// closer to zero than that difference could fall on the other side in one backend and change the mesh; with the seed of
// the agreement check none does, and the vertex and index counts and every index are equal.

import { BACKEND_JS, createWasmBackend } from '../engine/core/backend.js';
import * as scalarField from '../engine/terrain/scalar_field.js';
import * as surfaceNets from '../engine/terrain/surface_nets.js';

const round = Math.fround;
const WORLD_SIZE = 48;
const HEIGHT_SHARE = 0.5;
const DEFAULT_CONTROLS = Object.freeze({
  frequency: 0.07,
  octaves: 4,
  threshold: 0,
  verticalFalloff: 0.085,
  flightSpeedX: 3,
  flightSpeedZ: 1.2,
  morphSpeed: 0.6,
});

/**
 * @param {number} count samples of the whole field
 * @returns {{ sizeX: number, sizeY: number, sizeZ: number, cellSize: number }} a box twice as wide as high, sizes multiples of 4
 */
function dimensionsFor(count) {
  const side = Math.max(16, Math.round(Math.cbrt(count / HEIGHT_SHARE) / 4) * 4);
  return { sizeX: side, sizeY: side * HEIGHT_SHARE, sizeZ: side, cellSize: round(WORLD_SIZE / (side - 1)) };
}

/**
 * @typedef {typeof DEFAULT_CONTROLS} TerrainControls
 */

/**
 * @returns {any} a backend (see engine/core/backend.js) with applyControls(controls)
 */
function createJsBackend() {
  const field = new scalarField.ScalarField();
  const parameters = new scalarField.FractalParameters();
  const mesh = new surfaceNets.SurfaceMesh();
  let controls = DEFAULT_CONTROLS;
  let colorScale = 1;
  let evaluationCount = 0;
  let noiseMilliseconds = 0;
  let meshMilliseconds = 0;

  const applyShape = () => {
    parameters.frequency = round(controls.frequency);
    parameters.octaves = controls.octaves;
    parameters.threshold = round(controls.threshold);
    parameters.verticalFalloff = round(controls.verticalFalloff);
  };
  const generate = () => {
    const start = performance.now();
    evaluationCount = scalarField.fillFractal(field, parameters);
    const middle = performance.now();
    surfaceNets.build(mesh, field, colorScale);
    noiseMilliseconds = middle - start;
    meshMilliseconds = performance.now() - middle;
  };

  return {
    name: BACKEND_JS,
    buffers: {
      get field() { return field.values; },
      get vertices() { return mesh.vertices; },
      get colors() { return mesh.colors; },
      get indices() { return mesh.indices; },
    },
    counts: {
      get vertices() { return mesh.vertexCount; },
      get indices() { return mesh.indexCount; },
    },
    values: {
      get 'noise evaluations'() { return evaluationCount; },
      get vertices() { return mesh.vertexCount; },
      get triangles() { return mesh.indexCount / 3; },
      get 'noise ms'() { return noiseMilliseconds; },
      get 'meshing ms'() { return meshMilliseconds; },
    },
    stateBufferNames: [],

    initialize(configuration) {
      const dimensions = dimensionsFor(configuration.count);
      const sampleCount = dimensions.sizeX * dimensions.sizeY * dimensions.sizeZ;
      Object.assign(field, dimensions);
      field.values = new Float32Array(sampleCount);
      surfaceNets.initialize(mesh, sampleCount);
      parameters.offsetX = 0;
      parameters.offsetY = 0;
      parameters.offsetZ = 0;
      parameters.seed = configuration.seed >>> 0;
      colorScale = round(surfaceNets.PALETTE_SIZE / round((dimensions.sizeY - 1) * dimensions.cellSize));
      applyShape();
      generate();
    },

    step(deltaSeconds) {
      const delta = round(deltaSeconds);
      parameters.offsetX = round(parameters.offsetX + round(round(controls.flightSpeedX) * delta));
      parameters.offsetZ = round(parameters.offsetZ + round(round(controls.flightSpeedZ) * delta));
      parameters.offsetY = round(parameters.offsetY + round(round(controls.morphSpeed) * delta));
      generate();
    },

    /** @param {TerrainControls} newControls */
    applyControls(newControls) {
      controls = newControls;
      applyShape();
    },

    exportState() {
      return { buffers: {}, scalars: { offsetX: parameters.offsetX, offsetY: parameters.offsetY, offsetZ: parameters.offsetZ } };
    },

    importState(state) {
      parameters.offsetX = round(state.scalars.offsetX);
      parameters.offsetY = round(state.scalars.offsetY);
      parameters.offsetZ = round(state.scalars.offsetZ);
      generate();
    },

    dispose() {},
  };
}

/**
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend with applyControls(controls)
 */
function createWasmSceneBackend(module) {
  const { exports } = module;
  let noiseMilliseconds = 0;
  let meshMilliseconds = 0;
  const applyControls = (controls) => {
    exports.setShape(controls.frequency, controls.octaves, controls.threshold, controls.verticalFalloff);
    exports.setMotion(controls.flightSpeedX, controls.flightSpeedZ, controls.morphSpeed);
  };
  const generate = () => {
    const start = performance.now();
    exports.evaluateField();
    const middle = performance.now();
    exports.buildMesh();
    noiseMilliseconds = middle - start;
    meshMilliseconds = performance.now() - middle;
  };
  const backend = createWasmBackend({
    module,
    buffers: {
      field: { type: Float32Array, address: () => exports.getField(), length: () => exports.getSampleCount() },
      vertices: { type: Float32Array, address: () => exports.getVertices(), length: () => exports.getSampleCount() * 3 },
      colors: { type: Float32Array, address: () => exports.getColors(), length: () => exports.getSampleCount() },
      indices: { type: Uint32Array, address: () => exports.getIndices(), length: () => exports.getSampleCount() * 4 },
    },
    counts: {
      vertices: () => exports.getVertexCount(),
      indices: () => exports.getIndexCount(),
    },
    values: {
      'noise evaluations': () => exports.getEvaluationCount() >>> 0,
      vertices: () => exports.getVertexCount() >>> 0,
      triangles: () => (exports.getIndexCount() >>> 0) / 3,
      'noise ms': () => noiseMilliseconds,
      'meshing ms': () => meshMilliseconds,
    },
    stateBufferNames: [],
    initialize(_, configuration) {
      const { sizeX, sizeY, sizeZ, cellSize } = dimensionsFor(configuration.count);
      exports.initialize(sizeX, sizeY, sizeZ, cellSize, configuration.seed >>> 0);
      applyControls(DEFAULT_CONTROLS);
      generate();
    },
    step(_, deltaSeconds) {
      exports.advance(deltaSeconds);
      generate();
    },
    exportScalars: () => ({ offsetX: exports.getOffsetX(), offsetY: exports.getOffsetY(), offsetZ: exports.getOffsetZ() }),
    importScalars(_, scalars) {
      exports.setOffset(scalars.offsetX, scalars.offsetY, scalars.offsetZ);
    },
    afterImport: generate,
  });
  backend.applyControls = applyControls;
  return backend;
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-terrain-3d',
  title: 'Terrain 3D · fractal noise and surface nets',
  entityLabel: 'field samples',
  counts: [16384, 55296, 131072, 442368, 1048576, 2097152],
  defaultCount: 442368,
  benchmarkCounts: [131072, 442368, 1048576],
  fixedDeltaSeconds: 1 / 60,
  configuration: {},
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  // The field is a box of whole cells, twice as wide as high.
  snapCount(count) {
    const { sizeX, sizeY, sizeZ } = dimensionsFor(count);
    return sizeX * sizeY * sizeZ;
  },
  dimensionsFor,
  defaultControls: DEFAULT_CONTROLS,
  worldSize: WORLD_SIZE,
  agreement: {
    count: 131072,
    steps: 5,
    buffers: {
      field: { absoluteTolerance: 2e-5, relativeTolerance: 1e-4 },
      vertices: { absoluteTolerance: 5e-3, relativeTolerance: 1e-3, length: (backend) => backend.counts.vertices * 3 },
      colors: { absoluteTolerance: 0, relativeTolerance: 0, length: (backend) => backend.counts.vertices },
      indices: { absoluteTolerance: 0, relativeTolerance: 0, length: (backend) => backend.counts.indices },
    },
    compare: (first, second) => ({
      passed: first.counts.vertices === second.counts.vertices && first.counts.indices === second.counts.indices
        && first.values['noise evaluations'] === second.values['noise evaluations'] && first.counts.vertices > 0,
      vertices: [first.counts.vertices, second.counts.vertices],
      triangles: [first.counts.indices / 3, second.counts.indices / 3],
    }),
  },
};
