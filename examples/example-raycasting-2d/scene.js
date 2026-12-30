// scene.js: the scene definition of the 2D ray casting example — the map generator both backends share, the JavaScript
// backend, the wrapper around scene.wasm, and the agreement check. No DOM use.
//
// One step = move the lights, then cast raysPerLight rays in a full circle from every light against the walls and
// turn the hits into normals and one visibility polygon per light; a ray ends at `reach` when it meets no wall before.
// The entity count is the number of rays per step.
// How the rays find the walls is the mode: every segment (four at a time in WASM), a uniform grid walked cell by
// cell, a bounding volume hierarchy, or the tile map alone (which does not see the shapes).
//
// Fairness: the lights move with the same single-precision arithmetic on both sides, so every ray starts from the same
// bits; the ray casting itself is plain double-precision JavaScript. Hits therefore agree except where a ray passes
// within rounding of the end of a segment, which the agreement check counts.

import { BACKEND_JS, copyBuffers, createWasmBackend } from '../engine/core/backend.js';
import { createRandom } from '../engine/core/random.js';
import * as segments2 from '../engine/raycast/segments2.js';
import * as segmentGrid2 from '../engine/raycast/segment_grid2.js';
import * as hierarchy2 from '../engine/raycast/hierarchy2.js';
import * as tileMap from '../engine/raycast/tile_map.js';
import { fanPolygon, fanRays } from '../engine/raycast/visibility2.js';

const fround = Math.fround;
const LIGHT_FLOATS = 4;
const MAP_COLUMNS = 96;
const MAP_ROWS = 60;
const GRID_CELL_SIZE = 2;
const WALL_SHARE = 0.085;
const MISMATCH_SHARE_ALLOWED = 0.002;
const STATE_BUFFER_NAMES = ['lights'];

export const MODES = ['brute force', 'grid', 'hierarchy', 'tile map'];
const MODE_VARIANT_NAMES = ['brute-force', 'grid', 'hierarchy', 'tile-map'];
const STEP_LABELS = ['segments / ray', 'cells / ray', 'nodes / ray', 'tiles / ray'];

/** @type {Map<string, any>} */
const generatedScenes = new Map();

/**
 * Builds the map for a seed and a number of shapes: wall tiles, the segments around them, regular polygons, and
 * where the lights start. Cached, because both backends ask for the same one.
 *
 * @param {{ count: number, raysPerLight: number, shapes: number, seed: number }} configuration
 * @returns {{ columns: number, rows: number, tiles: Uint8Array, segmentCount: number, tileSegmentCount: number,
 *   startX: Float32Array, startY: Float32Array, deltaX: Float32Array, deltaY: Float32Array,
 *   lightCount: number, raysPerLight: number, lights: Float32Array, fanX: Float32Array, fanY: Float32Array }}
 */
export function generateScene(configuration) {
  const raysPerLight = Math.max(8, configuration.raysPerLight & ~3);
  const lightCount = Math.max(1, Math.round(configuration.count / raysPerLight));
  const key = `${lightCount}/${raysPerLight}/${configuration.shapes}/${configuration.seed}`;
  const cached = generatedScenes.get(key);
  if (cached) {
    return cached;
  }
  const random = createRandom(configuration.seed);
  const columns = MAP_COLUMNS;
  const rows = MAP_ROWS;
  const tiles = new Uint8Array(columns * rows);
  for (let row = 0; row < rows; row += 1) {
    for (let column = 0; column < columns; column += 1) {
      if (row === 0 || column === 0 || row === rows - 1 || column === columns - 1) {
        tiles[row * columns + column] = 1;
      }
    }
  }
  let wallTiles = 0;
  while (wallTiles < columns * rows * WALL_SHARE) {
    const along = 2 + random.integer(6);
    const upright = random.next() < 0.5;
    const width = upright ? 1 : along;
    const height = upright ? along : 1;
    const left = 2 + random.integer(columns - 4 - width);
    const bottom = 2 + random.integer(rows - 4 - height);
    for (let row = bottom; row < bottom + height; row += 1) {
      for (let column = left; column < left + width; column += 1) {
        if (tiles[row * columns + column] === 0) {
          tiles[row * columns + column] = 1;
          wallTiles += 1;
        }
      }
    }
  }

  const segments = [];
  const isEmpty = (column, row) => column >= 0 && row >= 0 && column < columns && row < rows && tiles[row * columns + column] === 0;
  for (let row = 0; row < rows; row += 1) {
    for (let column = 0; column < columns; column += 1) {
      if (tiles[row * columns + column] === 0) {
        continue;
      }
      if (isEmpty(column - 1, row)) { segments.push(column, row, 0, 1); }
      if (isEmpty(column + 1, row)) { segments.push(column + 1, row, 0, 1); }
      if (isEmpty(column, row - 1)) { segments.push(column, row, 1, 0); }
      if (isEmpty(column, row + 1)) { segments.push(column, row + 1, 1, 0); }
    }
  }
  const tileSegmentCount = segments.length / 4;
  for (let shape = 0; shape < configuration.shapes; shape += 1) {
    const sides = 3 + random.integer(8);
    const radius = random.range(0.35, 1.3);
    const centerX = random.range(2 + radius, columns - 2 - radius);
    const centerY = random.range(2 + radius, rows - 2 - radius);
    const turn = random.range(0, 2 * Math.PI);
    for (let side = 0; side < sides; side += 1) {
      const fromAngle = turn + (side / sides) * 2 * Math.PI;
      const toAngle = turn + ((side + 1) / sides) * 2 * Math.PI;
      const fromX = centerX + radius * Math.cos(fromAngle);
      const fromY = centerY + radius * Math.sin(fromAngle);
      segments.push(fromX, fromY, centerX + radius * Math.cos(toAngle) - fromX, centerY + radius * Math.sin(toAngle) - fromY);
    }
  }
  const segmentCount = segments.length / 4;
  const startX = new Float32Array(segmentCount);
  const startY = new Float32Array(segmentCount);
  const deltaX = new Float32Array(segmentCount);
  const deltaY = new Float32Array(segmentCount);
  for (let segment = 0; segment < segmentCount; segment += 1) {
    startX[segment] = segments[segment * 4];
    startY[segment] = segments[segment * 4 + 1];
    deltaX[segment] = segments[segment * 4 + 2];
    deltaY[segment] = segments[segment * 4 + 3];
  }

  const fanX = new Float32Array(raysPerLight);
  const fanY = new Float32Array(raysPerLight);
  for (let ray = 0; ray < raysPerLight; ray += 1) {
    // Half a step off the axes, so no ray runs exactly along a tile border.
    const angle = ((ray + 0.5) / raysPerLight) * 2 * Math.PI;
    fanX[ray] = Math.cos(angle);
    fanY[ray] = Math.sin(angle);
  }
  const lights = new Float32Array(lightCount * LIGHT_FLOATS);
  for (let light = 0; light < lightCount; light += 1) {
    let x = 0;
    let y = 0;
    do {
      x = random.range(1.2, columns - 1.2);
      y = random.range(1.2, rows - 1.2);
    } while (tiles[Math.floor(y) * columns + Math.floor(x)] !== 0);
    const heading = random.range(0, 2 * Math.PI);
    const speed = random.range(2, 6);
    lights.set([x, y, speed * Math.cos(heading), speed * Math.sin(heading)], light * LIGHT_FLOATS);
  }
  const scene = {
    columns, rows, tiles, segmentCount, tileSegmentCount, startX, startY, deltaX, deltaY, lightCount, raysPerLight, lights, fanX, fanY,
  };
  generatedScenes.clear();
  generatedScenes.set(key, scene);
  return scene;
}

/**
 * @param {number} mode
 * @param {{ lights: number, segments: number, rays: number, traversalSteps: number, stepMilliseconds: number }} counters
 * @returns {Record<string, number | string>} what the status panel shows
 */
function statusValues(mode, counters) {
  return {
    lights: counters.lights,
    segments: counters.segments,
    'rays / step': counters.rays,
    'M rays / s': counters.stepMilliseconds > 0 ? Math.round(counters.rays / counters.stepMilliseconds) / 1000 : 0,
    'steps / ray': `${(counters.traversalSteps / Math.max(1, counters.rays)).toFixed(1)} ${STEP_LABELS[mode].split(' ')[0]}`,
  };
}

/**
 * The JavaScript backend.
 *
 * @returns {any} a backend (see engine/core/backend.js)
 */
function createJsBackend() {
  let scene = null;
  let mode = 1;
  let reach = 0;
  let lightCount = 0;
  let raysPerLight = 0;
  let rayCount = 0;
  let segments = segments2.createSegmentSet(0);
  const grid = segmentGrid2.createSegmentGrid();
  let hierarchy = hierarchy2.createHierarchy(0);
  let map = tileMap.createTileMap(1, 1, 0, 0, 1);
  let rayOriginX = new Float32Array(0);
  let rayOriginY = new Float32Array(0);
  let rayDirectionX = new Float32Array(0);
  let rayDirectionY = new Float32Array(0);
  let pointerX = 0;
  let pointerY = 0;
  let pointerActive = 0;
  const counters = { lights: 0, segments: 0, rays: 0, traversalSteps: 0, stepMilliseconds: 0 };
  const buffers = {
    lights: new Float32Array(0),
    hitDistance: new Float32Array(0),
    hitIdentifier: new Int32Array(0),
    hitNormalX: new Float32Array(0),
    hitNormalY: new Float32Array(0),
    polygons: new Float32Array(0),
  };

  const moveLights = (deltaSeconds) => {
    const lights = buffers.lights;
    for (let index = 0; index < lightCount; index += 1) {
      const light = index * LIGHT_FLOATS;
      const movedX = fround(lights[light] + fround(lights[light + 2] * deltaSeconds));
      if (tileMap.isSolid(map, movedX, lights[light + 1]) !== 0) {
        lights[light + 2] = -lights[light + 2];
      } else {
        lights[light] = movedX;
      }
      const movedY = fround(lights[light + 1] + fround(lights[light + 3] * deltaSeconds));
      if (tileMap.isSolid(map, lights[light], movedY) !== 0) {
        lights[light + 3] = -lights[light + 3];
      } else {
        lights[light + 1] = movedY;
      }
    }
    if (pointerActive !== 0 && lightCount > 0) {
      lights[0] = pointerX;
      lights[1] = pointerY;
    }
  };

  const castLights = () => {
    const { lights, hitDistance, hitIdentifier, hitNormalX, hitNormalY, polygons } = buffers;
    const { fanX, fanY } = scene;
    for (let index = 0; index < lightCount; index += 1) {
      fanRays(lights[index * LIGHT_FLOATS], lights[index * LIGHT_FLOATS + 1], fanX, fanY, raysPerLight,
        rayOriginX, rayOriginY, rayDirectionX, rayDirectionY, index * raysPerLight);
    }
    if (mode === 3) {
      tileMap.resetCounters();
      tileMap.castRays(map, rayCount, rayOriginX, rayOriginY, rayDirectionX, rayDirectionY, reach, hitDistance, hitIdentifier);
      tileMap.hitNormals(rayCount, rayDirectionX, rayDirectionY, hitIdentifier, hitNormalX, hitNormalY);
      counters.traversalSteps = tileMap.getVisitedTiles();
    } else {
      if (mode === 0) {
        segments2.resetCounters();
        segments2.castRays(segments, rayCount, rayOriginX, rayOriginY, rayDirectionX, rayDirectionY, reach, hitDistance, hitIdentifier);
        counters.traversalSteps = segments2.getTestedSegments();
      } else if (mode === 1) {
        segmentGrid2.resetCounters();
        segmentGrid2.castRays(grid, segments, rayCount, rayOriginX, rayOriginY, rayDirectionX, rayDirectionY, reach, hitDistance, hitIdentifier);
        counters.traversalSteps = segmentGrid2.getVisitedCells();
      } else {
        hierarchy2.resetCounters();
        hierarchy2.castRays(hierarchy, rayCount, rayOriginX, rayOriginY, rayDirectionX, rayDirectionY, reach, hitDistance, hitIdentifier);
        counters.traversalSteps = hierarchy2.getVisitedNodes();
      }
      segments2.hitNormals(segments, rayCount, rayDirectionX, rayDirectionY, hitIdentifier, hitNormalX, hitNormalY);
    }
    for (let index = 0; index < lightCount; index += 1) {
      fanPolygon(lights[index * LIGHT_FLOATS], lights[index * LIGHT_FLOATS + 1], fanX, fanY, hitDistance,
        index * raysPerLight, raysPerLight, polygons, index * (raysPerLight + 1) * 2);
    }
  };

  const backend = {
    name: BACKEND_JS,
    buffers,
    counts: {
      get lights() { return lightCount; },
      get raysPerLight() { return raysPerLight; },
    },
    get values() { return statusValues(mode, counters); },
    stateBufferNames: STATE_BUFFER_NAMES,

    initialize(configuration) {
      scene = generateScene(configuration);
      mode = configuration.mode;
      reach = fround(configuration.reach);
      lightCount = scene.lightCount;
      raysPerLight = scene.raysPerLight;
      rayCount = lightCount * raysPerLight;
      segments = segments2.createSegmentSet(scene.segmentCount);
      segments.startX.set(scene.startX);
      segments.startY.set(scene.startY);
      segments.deltaX.set(scene.deltaX);
      segments.deltaY.set(scene.deltaY);
      segments2.seal(segments, scene.segmentCount);
      segmentGrid2.build(grid, segments, 0, 0, GRID_CELL_SIZE, Math.ceil(scene.columns / GRID_CELL_SIZE), Math.ceil(scene.rows / GRID_CELL_SIZE));
      hierarchy = hierarchy2.createHierarchy(scene.segmentCount);
      hierarchy2.build(hierarchy, segments);
      map = tileMap.createTileMap(scene.columns, scene.rows, 0, 0, 1);
      map.tiles.set(scene.tiles);
      rayOriginX = new Float32Array(rayCount);
      rayOriginY = new Float32Array(rayCount);
      rayDirectionX = new Float32Array(rayCount);
      rayDirectionY = new Float32Array(rayCount);
      buffers.lights = Float32Array.from(scene.lights);
      buffers.hitDistance = new Float32Array(rayCount);
      buffers.hitIdentifier = new Int32Array(rayCount);
      buffers.hitNormalX = new Float32Array(rayCount);
      buffers.hitNormalY = new Float32Array(rayCount);
      buffers.polygons = new Float32Array(lightCount * (raysPerLight + 1) * 2 + 8);
      pointerActive = 0;
      counters.lights = lightCount;
      counters.segments = scene.segmentCount;
      counters.rays = rayCount;
      castLights();
    },

    step(deltaSeconds) {
      const start = performance.now();
      moveLights(fround(deltaSeconds));
      castLights();
      counters.stepMilliseconds = performance.now() - start;
    },

    /** Puts the first light under the pointer (world coordinates) while active is 1. */
    setPointer(x, y, active) {
      pointerX = fround(x);
      pointerY = fround(y);
      // Match the i32 conversion at the Wasm boundary for boolean input.
      pointerActive = active | 0;
    },

    exportState() {
      return { buffers, scalars: { pointerX, pointerY, pointerActive } };
    },

    importState(state) {
      copyBuffers(state.buffers, buffers, STATE_BUFFER_NAMES);
      backend.setPointer(state.scalars.pointerX, state.scalars.pointerY, state.scalars.pointerActive);
      castLights();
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
  const { exports } = module;
  let mode = 1;
  const counters = { lights: 0, segments: 0, rays: 0, traversalSteps: 0, stepMilliseconds: 0 };
  const rayCount = () => exports.getLightCount() * exports.getRaysPerLight();
  const floats = (addressExport, length) => ({ type: Float32Array, address: () => exports[addressExport](), length });
  const segmentCapacity = (_, configuration) => generateScene(configuration).segmentCount;

  const backend = createWasmBackend({
    module,
    buffers: {
      lights: floats('getLights', () => exports.getLightCount() * LIGHT_FLOATS),
      hitDistance: floats('getHitDistance', rayCount),
      hitIdentifier: { type: Int32Array, address: () => exports.getHitIdentifier(), length: rayCount },
      hitNormalX: floats('getHitNormalX', rayCount),
      hitNormalY: floats('getHitNormalY', rayCount),
      polygons: floats('getPolygons', () => exports.getLightCount() * (exports.getRaysPerLight() + 1) * 2 + 8),
      tiles: { type: Uint8Array, address: () => exports.getTiles(), length: () => MAP_COLUMNS * MAP_ROWS },
      segmentStartX: floats('getSegmentStartX', segmentCapacity),
      segmentStartY: floats('getSegmentStartY', segmentCapacity),
      segmentDeltaX: floats('getSegmentDeltaX', segmentCapacity),
      segmentDeltaY: floats('getSegmentDeltaY', segmentCapacity),
      fanX: floats('getFanX', () => exports.getRaysPerLight()),
      fanY: floats('getFanY', () => exports.getRaysPerLight()),
    },
    counts: {
      lights: () => exports.getLightCount(),
      raysPerLight: () => exports.getRaysPerLight(),
    },
    stateBufferNames: STATE_BUFFER_NAMES,
    initialize(_, configuration) {
      const scene = generateScene(configuration);
      mode = configuration.mode;
      exports.allocate(scene.lightCount, scene.raysPerLight, scene.segmentCount, scene.columns, scene.rows);
      exports.setMode(mode);
      counters.lights = scene.lightCount;
      counters.segments = scene.segmentCount;
      counters.rays = scene.lightCount * scene.raysPerLight;
    },
    step(_, deltaSeconds) {
      const start = performance.now();
      exports.step(deltaSeconds);
      counters.stepMilliseconds = performance.now() - start;
      counters.traversalSteps = exports.getTraversalSteps() >>> 0;
    },
    exportScalars: () => ({
      pointerX: exports.getPointerX(), pointerY: exports.getPointerY(), pointerActive: exports.getPointerActive(),
    }),
    importScalars(_, scalars) {
      exports.setPointer(scalars.pointerX, scalars.pointerY, scalars.pointerActive);
    },
    afterImport() {
      exports.castLights();
    },
  });

  // The generated map is copied into the module's memory once the buffers exist.
  const allocate = backend.initialize;
  backend.initialize = (configuration) => {
    allocate(configuration);
    const scene = generateScene(configuration);
    const { buffers } = backend;
    buffers.tiles.set(scene.tiles);
    buffers.segmentStartX.set(scene.startX);
    buffers.segmentStartY.set(scene.startY);
    buffers.segmentDeltaX.set(scene.deltaX);
    buffers.segmentDeltaY.set(scene.deltaY);
    buffers.fanX.set(scene.fanX);
    buffers.fanY.set(scene.fanY);
    buffers.lights.set(scene.lights);
    exports.prepare(scene.segmentCount, GRID_CELL_SIZE, Math.ceil(scene.columns / GRID_CELL_SIZE), Math.ceil(scene.rows / GRID_CELL_SIZE), configuration.reach);
    exports.castLights();
    counters.traversalSteps = exports.getTraversalSteps() >>> 0;
  };
  backend.setPointer = (x, y, active) => exports.setPointer(x, y, active);
  Object.defineProperty(backend, 'values', { get: () => statusValues(mode, counters), enumerable: true });
  return backend;
}

/**
 * Counts the rays whose hits differ: another wall, or the same wall at a distance further apart than rounding explains.
 *
 * @param {any} first backend
 * @param {any} second backend
 * @returns {{ passed: boolean, rays: number, differentWall: number, differentDistance: number, largestDifference: number }}
 */
function compareHits(first, second) {
  const firstIdentifier = first.buffers.hitIdentifier;
  const secondIdentifier = second.buffers.hitIdentifier;
  const firstDistance = first.buffers.hitDistance;
  const secondDistance = second.buffers.hitDistance;
  const rays = Math.min(firstIdentifier.length, secondIdentifier.length);
  let differentWall = 0;
  let differentDistance = 0;
  let largestDifference = 0;
  for (let ray = 0; ray < rays; ray += 1) {
    const difference = Math.abs(firstDistance[ray] - secondDistance[ray]);
    if (firstIdentifier[ray] !== secondIdentifier[ray]) {
      differentWall += 1;
    } else if (difference > largestDifference) {
      largestDifference = difference;
    }
    if (difference > 1e-3 + 1e-4 * Math.abs(firstDistance[ray])) {
      differentDistance += 1;
    }
  }
  const allowed = Math.ceil(rays * MISMATCH_SHARE_ALLOWED);
  return {
    passed: firstIdentifier.length === secondIdentifier.length && differentWall <= allowed && differentDistance <= allowed,
    rays,
    differentWall,
    differentDistance,
    largestDifference,
  };
}

/** @type {import('../engine/core/backend.js').SceneDefinition} */
export const sceneDefinition = {
  name: 'example-raycasting-2d',
  title: 'Ray casting 2D · visibility of many lights',
  entityLabel: 'rays',
  counts: [4096, 8192, 16384, 32768, 65536, 131072, 262144, 524288],
  defaultCount: 65536,
  benchmarkCounts: [32768, 131072, 524288],
  fixedDeltaSeconds: 1 / 60,
  configuration: { mode: 1, raysPerLight: 2048, shapes: 120, reach: 24 },
  // The number of rays is a whole number of lights.
  snapCount(count, configuration) {
    const raysPerLight = Math.max(8, configuration.raysPerLight & ~3);
    return Math.max(1, Math.round(count / raysPerLight)) * raysPerLight;
  },
  // One variant per way to find the walls a ray may meet.
  variantLabel: 'find walls by',
  defaultVariant: MODE_VARIANT_NAMES[1],
  variants: Object.fromEntries(MODES.map((label, mode) => [MODE_VARIANT_NAMES[mode], mode === 0
    // Brute force tests every ray against every segment: far fewer rays keep a step within a frame or two.
    ? { label, configuration: { mode }, defaultCount: 8192, benchmarkCounts: [8192, 16384, 32768], agreement: { count: 16384 } }
    : { label, configuration: { mode } }])),
  wasmFile: 'scene.wasm',
  createJsBackend,
  createWasmBackend: createWasmSceneBackend,
  modes: MODES,
  mapSize: [MAP_COLUMNS, MAP_ROWS],
  // The lights move identically, so they are compared exactly. The hits are compared ray by ray in compareHits: the
  // wall must be the same and the distance equal to rounding, except for 0.2 % of the rays (those that graze the end
  // of a segment, where single and double precision pick different neighbors); it reports how many differed.
  agreement: {
    count: 65536,
    steps: 30,
    buffers: {
      lights: { absoluteTolerance: 0, relativeTolerance: 0 },
    },
    compare: compareHits,
  },
};
