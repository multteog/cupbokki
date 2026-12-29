// scene.js: the scene definition of the 3D ray casting example — the scene generator both backends share, the
// JavaScript backend, the wrapper around scene.wasm, and the agreement check. No DOM use.
//
// One step = move the objects, refit the bounding volume hierarchy (both only when the scene is
// dynamic), then trace width × height primary rays and one shadow ray for every lit hit. The entity count is the
// number of pixels; the triangle budget is a configuration field.
//
// Fairness: the build decisions are bit-identical on both sides (see engine/raycast/hierarchy3.js); moving the
// triangles and tracing are plain double-precision JavaScript. The backends therefore differ in the last bits of the
// moved vertices and in a few pixels along silhouettes and shadow edges, which the agreement check counts.

import { BACKEND_JS, createWasmBackend } from '../engine/core/backend.js';
import { createRandom } from '../engine/core/random.js';
import { cos, sin } from '../common/math/trigonometry.js';
import { TRIANGLE_FLOATS, build, createHierarchy, refit } from '../engine/raycast/hierarchy3.js';
import { getVisitedNodes, resetCounters } from '../engine/raycast/traversal3.js';
import { setLookAt } from '../engine/raycast/camera_rays.js';
import { createTracer, render, setLight } from '../engine/raycast/tracer.js';
import { copy, turnAndMove } from '../engine/raycast/triangle_transform.js';

const fround = Math.fround;
const OBJECT_FLOATS = 8;
const ORBIT_SPEED = fround(0.12);
const TERRAIN_HALF_SIZE = 40;
const TERRAIN_SHARE = 0.4;
const BOX_TRIANGLES = 12;
const LIGHT_TOWARD = [0.5, 0.82, 0.32];
const AMBIENT = 0.3;
const SKY_TOP = 0x4f86d1;
const SKY_BOTTOM = 0xd4e4f2;
const TERRAIN_COLORS = [0x8f9a6b, 0x86915f];
const OBJECT_COLORS = [0xd95b43, 0x4a90d9, 0xf1c40f, 0x53b86a, 0x9b6fd0, 0xe8e4da, 0xe08a3c];
const DEFAULT_VIEW = Object.freeze({
  yaw: 0, pitch: 0.5, distance: 96, targetX: 0, targetY: 1.5, targetZ: 0, tangentOfHalfAngle: Math.tan(Math.PI / 8),
});
const STATE_BUFFER_NAMES = [];
const MISMATCH_SHARE_ALLOWED = 0.005;
const CHANNEL_TOLERANCE = 2;

/**
 * @param {number} count pixels
 * @returns {{ width: number, height: number }} a 16:9 image of about that many pixels
 */
export function resolutionFor(count) {
  const height = Math.max(8, Math.round(Math.sqrt((count * 9) / 16)));
  return { width: Math.max(8, Math.round(count / height)), height };
}

/**
 * @param {number} x
 * @param {number} z
 * @returns {number} height of the terrain
 */
function terrainHeight(x, z) {
  return 1.7 * Math.sin(x * 0.085) * Math.cos(z * 0.105) + 0.7 * Math.sin(x * 0.21 + 1.3) * Math.sin(z * 0.17 + 0.4);
}

/**
 * Appends triangles to a growing scene.
 */
class TriangleWriter {
  /**
   * @param {number} capacity triangles
   */
  constructor(capacity) {
    this.vertices = new Float32Array(capacity * TRIANGLE_FLOATS);
    this.colors = new Uint32Array(capacity);
    this.count = 0;
  }

  /**
   * @param {number[]} first
   * @param {number[]} second
   * @param {number[]} third
   * @param {number} color 0xRRGGBB
   */
  add(first, second, third, color) {
    this.vertices.set(first, this.count * TRIANGLE_FLOATS);
    this.vertices.set(second, this.count * TRIANGLE_FLOATS + 3);
    this.vertices.set(third, this.count * TRIANGLE_FLOATS + 6);
    this.colors[this.count] = color;
    this.count += 1;
  }
}

/**
 * @param {TriangleWriter} writer
 * @param {number} cells quads along one side
 */
function addTerrain(writer, cells) {
  const step = (2 * TERRAIN_HALF_SIZE) / cells;
  const corner = (column, row) => {
    const x = -TERRAIN_HALF_SIZE + column * step;
    const z = -TERRAIN_HALF_SIZE + row * step;
    return [x, terrainHeight(x, z), z];
  };
  for (let row = 0; row < cells; row += 1) {
    for (let column = 0; column < cells; column += 1) {
      const color = TERRAIN_COLORS[(row + column) & 1];
      writer.add(corner(column, row), corner(column, row + 1), corner(column + 1, row), color);
      writer.add(corner(column + 1, row), corner(column, row + 1), corner(column + 1, row + 1), color);
    }
  }
}

/**
 * @param {TriangleWriter} writer
 * @param {number} halfX
 * @param {number} halfY
 * @param {number} halfZ
 * @param {number} color
 */
function addBox(writer, halfX, halfY, halfZ, color) {
  const corner = (index) => [index & 1 ? halfX : -halfX, index & 2 ? halfY : -halfY, index & 4 ? halfZ : -halfZ];
  const faces = [[0, 2, 3, 1], [4, 5, 7, 6], [0, 1, 5, 4], [2, 6, 7, 3], [0, 4, 6, 2], [1, 3, 7, 5]];
  for (const [first, second, third, fourth] of faces) {
    writer.add(corner(first), corner(second), corner(third), color);
    writer.add(corner(first), corner(third), corner(fourth), color);
  }
}

/**
 * A sphere of `rings` latitude bands and twice as many sectors: 4 × rings × (rings − 1) triangles.
 *
 * @param {TriangleWriter} writer
 * @param {number} radius
 * @param {number} rings
 * @param {number} color
 */
function addSphere(writer, radius, rings, color) {
  const sectors = rings * 2;
  const point = (ring, sector) => {
    const polar = (ring / rings) * Math.PI;
    const around = (sector / sectors) * 2 * Math.PI;
    return [radius * Math.sin(polar) * Math.cos(around), radius * Math.cos(polar), radius * Math.sin(polar) * Math.sin(around)];
  };
  for (let ring = 0; ring < rings; ring += 1) {
    for (let sector = 0; sector < sectors; sector += 1) {
      if (ring > 0) {
        writer.add(point(ring, sector), point(ring + 1, sector), point(ring, sector + 1), color);
      }
      if (ring < rings - 1) {
        writer.add(point(ring, sector + 1), point(ring + 1, sector), point(ring + 1, sector + 1), color);
      }
    }
  }
}

/** @type {Map<string, any>} */
const generatedScenes = new Map();

/**
 * Builds the scene for a triangle budget and a seed: a terrain, boxes and spheres on a jittered grid. Cached, because
 * both backends ask for the same one.
 *
 * @param {{ triangles: number, seed: number }} configuration
 * @returns {{ triangleCount: number, terrainTriangleCount: number, objectCount: number, baseVertices: Float32Array,
 *   triangleColor: Uint32Array, objects: Float32Array, objectRanges: Uint32Array }}
 */
export function generateScene(configuration) {
  const key = `${configuration.triangles}/${configuration.seed}`;
  const cached = generatedScenes.get(key);
  if (cached) {
    return cached;
  }
  const budget = Math.max(200, configuration.triangles);
  const random = createRandom(configuration.seed);
  const terrainCells = Math.max(4, Math.floor(Math.sqrt((budget * TERRAIN_SHARE) / 2)));
  const objectCount = Math.max(9, Math.min(400, Math.round(Math.sqrt(budget) * 0.45)));
  const boxCount = objectCount >> 1;
  const sphereCount = objectCount - boxCount;
  const sphereBudget = (budget - terrainCells * terrainCells * 2 - boxCount * BOX_TRIANGLES) / sphereCount;
  const rings = Math.max(3, Math.floor((1 + Math.sqrt(1 + Math.max(0, sphereBudget))) / 2));
  const writer = new TriangleWriter(terrainCells * terrainCells * 2 + boxCount * BOX_TRIANGLES + sphereCount * 4 * rings * (rings - 1));
  addTerrain(writer, terrainCells);
  const terrainTriangleCount = writer.count;

  const objects = new Float32Array(objectCount * OBJECT_FLOATS);
  const objectRanges = new Uint32Array(objectCount * 2);
  const side = Math.ceil(Math.sqrt(objectCount));
  const cell = (2 * TERRAIN_HALF_SIZE * 0.86) / side;
  for (let index = 0; index < objectCount; index += 1) {
    const reach = cell * random.range(0.2, 0.3);
    const centerX = (-side / 2 + (index % side) + 0.5 + random.range(-0.2, 0.2)) * cell;
    const centerZ = (-side / 2 + Math.floor(index / side) + 0.5 + random.range(-0.2, 0.2)) * cell;
    const color = OBJECT_COLORS[random.integer(OBJECT_COLORS.length)];
    const first = writer.count;
    let height = reach;
    if (index % 2 === 1) {
      height = reach * random.range(0.7, 1.6);
      addBox(writer, reach * random.range(0.6, 1), height, reach * random.range(0.6, 1), color);
    } else {
      addSphere(writer, reach, rings, color);
    }
    const bobHeight = random.range(0.15, 0.9);
    objects.set([
      centerX, terrainHeight(centerX, centerZ) + 1.9 + height + bobHeight, centerZ,
      random.range(-1.2, 1.2), bobHeight, random.range(0.6, 1.8), random.range(0, 6.28), 0,
    ], index * OBJECT_FLOATS);
    objectRanges[index * 2] = first;
    objectRanges[index * 2 + 1] = writer.count - first;
  }
  const scene = {
    triangleCount: writer.count,
    terrainTriangleCount,
    objectCount,
    baseVertices: writer.vertices.subarray(0, writer.count * TRIANGLE_FLOATS),
    triangleColor: writer.colors.subarray(0, writer.count),
    objects,
    objectRanges,
  };
  generatedScenes.clear();
  generatedScenes.set(key, scene);
  return scene;
}

/**
 * The numbers both backends show in the status panel, from the counters of one step.
 *
 * @param {{ triangles: number, nodes: number, pixels: number, shadowRays: number, visitedNodes: number,
 *   buildMilliseconds: number, traceMilliseconds: number }} counters
 * @returns {Record<string, number>}
 */
function statusValues(counters) {
  const rays = counters.pixels + counters.shadowRays;
  return {
    triangles: counters.triangles,
    'hierarchy nodes': counters.nodes,
    'rays / step': rays,
    'M rays / s': counters.traceMilliseconds > 0 ? Math.round(rays / counters.traceMilliseconds) / 1000 : 0,
    'nodes / ray': rays > 0 ? Math.round((counters.visitedNodes / rays) * 10) / 10 : 0,
    'build ms': Math.round(counters.buildMilliseconds * 100) / 100,
    'trace ms': Math.round(counters.traceMilliseconds * 100) / 100,
  };
}

/**
 * The JavaScript backend.
 *
 * @returns {any} a backend (see engine/core/backend.js)
 */
function createJsBackend() {
  let scene = generateScene({ triangles: 200, seed: 1 });
  let hierarchy = createHierarchy(0);
  let tracer = createTracer(8, 8);
  let dynamic = true;
  let sceneTime = 0;
  let orbitAngle = 0;
  let view = { ...DEFAULT_VIEW };
  const counters = { triangles: 0, nodes: 0, pixels: 0, shadowRays: 0, visitedNodes: 0, buildMilliseconds: 0, traceMilliseconds: 0 };
  const buffers = { pixels: tracer.pixels, pixelTriangle: tracer.pixelTriangle, vertices: hierarchy.vertices };

  const placeObjects = () => {
    const { objects, objectRanges, baseVertices } = scene;
    for (let index = 0; index < scene.objectCount; index += 1) {
      const object = index * OBJECT_FLOATS;
      const phase = objects[object + 6];
      const angle = fround(fround(objects[object + 3] * sceneTime) + phase);
      const lift = fround(objects[object + 4] * sin(fround(fround(objects[object + 5] * sceneTime) + phase)));
      turnAndMove(baseVertices, hierarchy.vertices, objectRanges[index * 2], objectRanges[index * 2 + 1],
        cos(angle), sin(angle), objects[object], fround(objects[object + 1] + lift), objects[object + 2]);
    }
  };

  const rebuild = () => {
    build(hierarchy, scene.triangleCount);
    counters.nodes = hierarchy.nodeCount;
  };

  const renderImage = () => {
    const yaw = fround(orbitAngle + view.yaw);
    const level = fround(cos(view.pitch) * view.distance);
    setLookAt(tracer.camera,
      fround(view.targetX + fround(sin(yaw) * level)),
      fround(view.targetY + fround(sin(view.pitch) * view.distance)),
      fround(view.targetZ + fround(cos(yaw) * level)),
      view.targetX, view.targetY, view.targetZ, view.tangentOfHalfAngle, tracer.width, tracer.height);
    resetCounters();
    render(tracer, hierarchy, scene.triangleColor);
    counters.visitedNodes = getVisitedNodes();
    counters.shadowRays = tracer.shadowRays;
  };

  const backend = {
    name: BACKEND_JS,
    buffers,
    counts: {
      get width() { return tracer.width; },
      get height() { return tracer.height; },
      get triangles() { return scene.triangleCount; },
    },
    get values() { return statusValues(counters); },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      scene = generateScene(configuration);
      dynamic = Boolean(configuration.dynamic);
      const { width, height } = resolutionFor(configuration.count);
      hierarchy = createHierarchy(scene.triangleCount);
      tracer = createTracer(width, height);
      setLight(tracer, ...LIGHT_TOWARD, AMBIENT, SKY_TOP, SKY_BOTTOM);
      buffers.pixels = tracer.pixels;
      buffers.pixelTriangle = tracer.pixelTriangle;
      buffers.vertices = hierarchy.vertices;
      sceneTime = 0;
      orbitAngle = 0;
      view = { ...DEFAULT_VIEW };
      counters.triangles = scene.triangleCount;
      counters.pixels = width * height;
      copy(scene.baseVertices, hierarchy.vertices, 0, scene.terrainTriangleCount);
      placeObjects();
      rebuild();
      renderImage();
    },

    step(deltaSeconds) {
      const delta = fround(deltaSeconds);
      orbitAngle = fround(orbitAngle + fround(delta * ORBIT_SPEED));
      const start = performance.now();
      if (dynamic) {
        sceneTime = fround(sceneTime + delta);
        placeObjects();
        refit(hierarchy, scene.terrainTriangleCount);
      }
      const built = performance.now();
      renderImage();
      counters.buildMilliseconds = built - start;
      counters.traceMilliseconds = performance.now() - built;
    },

    /** Sets the camera: angles in radians, yaw is added to the orbit. */
    setView(newView) {
      view = { ...view, ...newView };
      for (const name of Object.keys(view)) {
        view[name] = fround(view[name]);
      }
    },

    exportState() {
      return { buffers: {}, scalars: { sceneTime, orbitAngle, ...view } };
    },

    importState(state) {
      const { sceneTime: time, orbitAngle: angle, ...importedView } = state.scalars;
      sceneTime = fround(time);
      orbitAngle = fround(angle);
      backend.setView(importedView);
      placeObjects();
      refit(hierarchy, scene.terrainTriangleCount);
      renderImage();
    },

    dispose() {},
  };
  backend.setView({});
  return backend;
}

/**
 * Wraps scene.wasm as a backend.
 *
 * @param {import('../engine/core/wasm_loader.js').WasmModule} module
 * @returns {any} a backend
 */
function createWasmSceneBackend(module) {
  const { exports } = module;
  let dynamic = true;
  let view = { ...DEFAULT_VIEW };
  const counters = { triangles: 0, nodes: 0, pixels: 0, shadowRays: 0, visitedNodes: 0, buildMilliseconds: 0, traceMilliseconds: 0 };
  const pixelCount = () => exports.getWidth() * exports.getHeight();

  const applyView = () => {
    exports.setView(view.yaw, view.pitch, view.distance, view.targetX, view.targetY, view.targetZ, view.tangentOfHalfAngle);
  };
  const renderImage = () => {
    exports.renderImage();
    counters.visitedNodes = exports.getVisitedNodes() >>> 0;
    counters.shadowRays = exports.getShadowRays() >>> 0;
  };
  const rebuild = () => {
    exports.buildHierarchy();
    counters.nodes = exports.getNodeCount() >>> 0;
  };

  // State contains only time and the camera. Keep the original topology even
  // on import so resuming a frame preserves triangle order at shared edges.
  const update = () => {
    exports.placeObjects();
    if (exports.refitHierarchy) exports.refitHierarchy();
    else rebuild(); // Older comparison modules only export the full build.
  };

  const backend = createWasmBackend({
    module,
    buffers: {
      pixels: { type: Uint32Array, address: () => exports.getPixels(), length: pixelCount },
      pixelTriangle: { type: Int32Array, address: () => exports.getPixelTriangle(), length: pixelCount },
      vertices: { type: Float32Array, address: () => exports.getVertices(), length: () => exports.getTriangleCount() * TRIANGLE_FLOATS },
      baseVertices: { type: Float32Array, address: () => exports.getBaseVertices(), length: () => exports.getTriangleCount() * TRIANGLE_FLOATS },
      triangleColor: { type: Uint32Array, address: () => exports.getTriangleColor(), length: () => exports.getTriangleCount() },
      objects: { type: Float32Array, address: () => exports.getObjects(), length: () => exports.getObjectCount() * OBJECT_FLOATS },
      objectRanges: { type: Uint32Array, address: () => exports.getObjectRanges(), length: () => exports.getObjectCount() * 2 },
    },
    counts: {
      width: () => exports.getWidth(),
      height: () => exports.getHeight(),
      triangles: () => exports.getTriangleCount(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(_, configuration) {
      const scene = generateScene(configuration);
      const { width, height } = resolutionFor(configuration.count);
      dynamic = Boolean(configuration.dynamic);
      exports.allocate(scene.triangleCount, scene.objectCount, scene.terrainTriangleCount, width, height);
      exports.setLight(...LIGHT_TOWARD, AMBIENT, SKY_TOP, SKY_BOTTOM);
      view = { ...DEFAULT_VIEW };
      applyView();
      counters.triangles = scene.triangleCount;
      counters.pixels = width * height;
    },
    step(_, deltaSeconds) {
      exports.advance(deltaSeconds, dynamic ? 1 : 0);
      const start = performance.now();
      if (dynamic) {
        update();
      }
      const built = performance.now();
      renderImage();
      counters.buildMilliseconds = built - start;
      counters.traceMilliseconds = performance.now() - built;
    },
    exportScalars: () => ({ sceneTime: exports.getSceneTime(), orbitAngle: exports.getOrbitAngle(), ...view }),
    importScalars(_, scalars) {
      const { sceneTime, orbitAngle, ...importedView } = scalars;
      exports.setState(sceneTime, orbitAngle);
      view = { ...view, ...importedView };
      applyView();
    },
    afterImport() {
      update();
      renderImage();
    },
  });

  // The generated scene is copied into the module's memory once the buffers exist.
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    const scene = generateScene(configuration);
    backend.buffers.baseVertices.set(scene.baseVertices);
    backend.buffers.triangleColor.set(scene.triangleColor);
    backend.buffers.objects.set(scene.objects);
    backend.buffers.objectRanges.set(scene.objectRanges);
    exports.placeTriangles();
    rebuild();
    renderImage();
  };
  backend.setView = (newView) => {
    view = { ...view, ...newView };
    applyView();
  };
  Object.defineProperty(backend, 'values', { get: () => statusValues(counters), enumerable: true });
  return backend;
}

/**
 * Counts the pixels in which the two images differ: another triangle, or a color channel further apart than the
 * rounding of the shade explains.
 *
 * @param {any} first backend
 * @param {any} second backend
 * @returns {{ passed: boolean, pixels: number, differentTriangle: number, differentColor: number, nodes: number[] }}
 */
function compareImages(first, second) {
  const firstTriangles = first.buffers.pixelTriangle;
  const secondTriangles = second.buffers.pixelTriangle;
  const firstBytes = new Uint8Array(first.buffers.pixels.buffer, first.buffers.pixels.byteOffset, first.buffers.pixels.length * 4);
  const secondBytes = new Uint8Array(second.buffers.pixels.buffer, second.buffers.pixels.byteOffset, second.buffers.pixels.length * 4);
  const pixels = Math.min(firstTriangles.length, secondTriangles.length);
  let differentTriangle = 0;
  let differentColor = 0;
  for (let pixel = 0; pixel < pixels; pixel += 1) {
    if (firstTriangles[pixel] !== secondTriangles[pixel]) {
      differentTriangle += 1;
    }
    for (let channel = 0; channel < 3; channel += 1) {
      if (Math.abs(firstBytes[pixel * 4 + channel] - secondBytes[pixel * 4 + channel]) > CHANNEL_TOLERANCE) {
        differentColor += 1;
        break;
      }
    }
  }
  const allowed = Math.ceil(pixels * MISMATCH_SHARE_ALLOWED);
  return {
    passed: firstTriangles.length === secondTriangles.length && differentTriangle <= allowed && differentColor <= allowed,
    pixels,
    differentTriangle,
    differentColor,
    nodes: [first.values['hierarchy nodes'], second.values['hierarchy nodes']],
  };
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-raycasting-3d',
  title: 'Ray casting 3D · CPU ray tracer',
  entityLabel: 'pixels',
  counts: [14400, 32400, 57600, 129600, 230400, 518400],
  defaultCount: 129600,
  benchmarkCounts: [32400, 129600, 518400],
  fixedDeltaSeconds: 1 / 60,
  configuration: { triangles: 16000, dynamic: 1 },
  // The number of pixels is that of a 16:9 image.
  snapCount(count) {
    const { width, height } = resolutionFor(count);
    return width * height;
  },
  // Moving: the hierarchy is refitted every step. Still: it is built once and a step is tracing alone.
  variants: {
    moving: { label: 'moving · 16k', configuration: { dynamic: 1, triangles: 16000 } },
    still: { label: 'still · 16k', configuration: { dynamic: 0, triangles: 16000 } },
    'moving-4k': { label: 'moving · 4k', configuration: { dynamic: 1, triangles: 4000 } },
    'moving-64k': { label: 'moving · 64k', configuration: { dynamic: 1, triangles: 64000 } },
    'moving-256k': { label: 'moving · 256k', configuration: { dynamic: 1, triangles: 256000 } },
    'still-256k': { label: 'still · 256k', configuration: { dynamic: 0, triangles: 256000 } },
  },
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  triangleBudgets: [4000, 16000, 64000, 256000],
  defaultView: DEFAULT_VIEW,
  // The moved vertices agree to rounding; the images are compared pixel by pixel in compareImages, which allows
  // 0.5 % of the pixels (silhouettes, shadow edges) to differ and reports how many did.
  agreement: {
    count: 57600,
    steps: 4,
    buffers: {
      vertices: { absoluteTolerance: 1e-4, relativeTolerance: 1e-5 },
    },
    compare: compareImages,
  },
};
