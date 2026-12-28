// terrain_generator.js: builds a terraced 3D terrain once, for both backends — platforms on platforms, ramps between the levels, blocks in the way.
//
// The terrain is a grid of tiles one world unit wide. Mesh x and y lie in the ground plane; the renderer's y is the height.
// A flat tile has a level (0 is the ground); a ramp is a rectangle of tiles that rises one level along its length.

import { createRandom } from '../core/random.js';
import { mergeFreeCells } from './mesh_builder.js';

export const LEVEL_HEIGHT = 2;
const RAMP_LENGTH = 5;
const PLATFORM_CLEARANCE = RAMP_LENGTH + 2;
const UPPER_INSET = RAMP_LENGTH + 1;
const SECTOR_TILES = 53;
const MINIMUM_PLATFORM_TILES = 30;
const KIND_FLAT = 0;
const KIND_RAMP = 1;
const KIND_BLOCK = 2;
const SIDES = [
  { outX: 0, outY: -1 }, { outX: 1, outY: 0 }, { outX: 0, outY: 1 }, { outX: -1, outY: 0 },
];

function createTerrain(width, height) {
  return {
    width,
    height,
    levelHeight: LEVEL_HEIGHT,
    levels: new Uint8Array(width * height),
    kinds: new Uint8Array(width * height),
    reserved: new Uint8Array(width * height),
    ramps: [],
    blocks: [],
    rectangles: [],
  };
}

function everyTile(terrain, firstX, firstY, endX, endY, test) {
  if (firstX < 0 || firstY < 0 || endX > terrain.width || endY > terrain.height) {
    return false;
  }
  for (let y = firstY; y < endY; y += 1) {
    for (let x = firstX; x < endX; x += 1) {
      if (!test(y * terrain.width + x)) {
        return false;
      }
    }
  }
  return true;
}

function forTiles(terrain, firstX, firstY, endX, endY, visit) {
  everyTile(terrain, Math.max(0, firstX), Math.max(0, firstY), Math.min(terrain.width, endX), Math.min(terrain.height, endY),
    (tile) => { visit(tile); return true; });
}

/**
 * Tries to lay a ramp outside one side of a platform, from the platform's level down to the level around it.
 */
function addRamp(terrain, random, platform, side) {
  const rampWidth = 2 + random.integer(2);
  const alongX = side.outX === 0;
  const span = alongX ? platform.endX - platform.firstX : platform.endY - platform.firstY;
  if (span < rampWidth + 2) {
    return false;
  }
  const start = 1 + random.integer(span - rampWidth - 1);
  const ramp = { firstX: 0, firstY: 0, endX: 0, endY: 0, heights: [0, 0, 0, 0] };
  if (alongX) {
    ramp.firstX = platform.firstX + start;
    ramp.endX = ramp.firstX + rampWidth;
    ramp.firstY = side.outY > 0 ? platform.endY : platform.firstY - RAMP_LENGTH;
    ramp.endY = ramp.firstY + RAMP_LENGTH;
  } else {
    ramp.firstY = platform.firstY + start;
    ramp.endY = ramp.firstY + rampWidth;
    ramp.firstX = side.outX > 0 ? platform.endX : platform.firstX - RAMP_LENGTH;
    ramp.endX = ramp.firstX + RAMP_LENGTH;
  }
  const lowLevel = platform.level - 1;
  const landing = {
    firstX: ramp.firstX + side.outX * (side.outX > 0 ? RAMP_LENGTH : 2),
    firstY: ramp.firstY + side.outY * (side.outY > 0 ? RAMP_LENGTH : 2),
    endX: ramp.endX + side.outX * (side.outX > 0 ? 2 : RAMP_LENGTH),
    endY: ramp.endY + side.outY * (side.outY > 0 ? 2 : RAMP_LENGTH),
  };
  const isOpenGround = (tile) => terrain.kinds[tile] === KIND_FLAT && terrain.levels[tile] === lowLevel && terrain.reserved[tile] === 0;
  const isGround = (tile) => terrain.kinds[tile] === KIND_FLAT && terrain.levels[tile] === lowLevel;
  if (!everyTile(terrain, ramp.firstX, ramp.firstY, ramp.endX, ramp.endY, isOpenGround)
    || !everyTile(terrain, landing.firstX, landing.firstY, landing.endX, landing.endY, isGround)) {
    return false;
  }
  const high = platform.level * LEVEL_HEIGHT;
  const low = lowLevel * LEVEL_HEIGHT;
  if (side.outY < 0) {
    ramp.heights = [low, low, high, high];
  } else if (side.outY > 0) {
    ramp.heights = [high, high, low, low];
  } else if (side.outX < 0) {
    ramp.heights = [low, high, high, low];
  } else {
    ramp.heights = [high, low, low, high];
  }
  forTiles(terrain, ramp.firstX, ramp.firstY, ramp.endX, ramp.endY, (tile) => {
    terrain.kinds[tile] = KIND_RAMP;
    terrain.reserved[tile] = 1;
  });
  forTiles(terrain, landing.firstX, landing.firstY, landing.endX, landing.endY, (tile) => { terrain.reserved[tile] = 1; });
  forTiles(terrain, ramp.firstX - side.outX * 2, ramp.firstY - side.outY * 2, ramp.endX - side.outX * 2, ramp.endY - side.outY * 2,
    (tile) => { terrain.reserved[tile] = 1; });
  terrain.ramps.push(ramp);
  return true;
}

function addPlatform(terrain, random, platform) {
  forTiles(terrain, platform.firstX, platform.firstY, platform.endX, platform.endY, (tile) => { terrain.levels[tile] = platform.level; });
  const firstSide = random.integer(SIDES.length);
  let rampCount = 0;
  for (let turn = 0; turn < SIDES.length; turn += 1) {
    const side = SIDES[(firstSide + turn) % SIDES.length];
    const wanted = rampCount === 0 || random.next() < 0.55;
    for (let attempt = 0; wanted && attempt < 6; attempt += 1) {
      if (addRamp(terrain, random, platform, side)) {
        rampCount += 1;
        break;
      }
    }
  }
  const sizeX = platform.endX - platform.firstX;
  const sizeY = platform.endY - platform.firstY;
  if (platform.level < 3 && sizeX >= 2 * UPPER_INSET + 5 && sizeY >= 2 * UPPER_INSET + 5 && random.next() < 0.9) {
    const insetX = UPPER_INSET + random.integer(Math.max(1, Math.floor((sizeX - 2 * UPPER_INSET - 4) / 4)));
    const insetY = UPPER_INSET + random.integer(Math.max(1, Math.floor((sizeY - 2 * UPPER_INSET - 4) / 4)));
    addPlatform(terrain, random, {
      firstX: platform.firstX + insetX, firstY: platform.firstY + insetY,
      endX: platform.endX - insetX, endY: platform.endY - insetY, level: platform.level + 1,
    });
  }
}

/**
 * @param {{ width: number, height: number, seed: number, density: number }} options size in tiles; density 0 … 1 scales the number of blocks
 * @returns {any} the terrain: levels, kinds, ramps, blocks and the rectangles mesh_builder.buildMesh wants
 */
export function generateTerrain(options) {
  const { width, height, seed } = options;
  const density = Math.max(0, Math.min(1, options.density));
  const random = createRandom(seed * 104729 + 71);
  const terrain = createTerrain(width, height);

  const sectorsX = Math.max(1, Math.round(width / SECTOR_TILES));
  const sectorsY = Math.max(1, Math.round(height / SECTOR_TILES));
  const sectorSizeX = Math.floor(width / sectorsX);
  const sectorSizeY = Math.floor(height / sectorsY);
  for (let sectorY = 0; sectorY < sectorsY; sectorY += 1) {
    for (let sectorX = 0; sectorX < sectorsX; sectorX += 1) {
      if (random.next() < 0.12) {
        continue;
      }
      const sizeX = MINIMUM_PLATFORM_TILES + random.integer(sectorSizeX - 2 * PLATFORM_CLEARANCE - MINIMUM_PLATFORM_TILES + 1);
      const sizeY = MINIMUM_PLATFORM_TILES + random.integer(sectorSizeY - 2 * PLATFORM_CLEARANCE - MINIMUM_PLATFORM_TILES + 1);
      const firstX = sectorX * sectorSizeX + PLATFORM_CLEARANCE + random.integer(sectorSizeX - 2 * PLATFORM_CLEARANCE - sizeX + 1);
      const firstY = sectorY * sectorSizeY + PLATFORM_CLEARANCE + random.integer(sectorSizeY - 2 * PLATFORM_CLEARANCE - sizeY + 1);
      addPlatform(terrain, random, { firstX, firstY, endX: firstX + sizeX, endY: firstY + sizeY, level: 1 });
    }
  }

  const blockAttempts = Math.round(width * height * (0.002 + 0.016 * density));
  for (let attempt = 0; attempt < blockAttempts; attempt += 1) {
    const sizeX = 1 + random.integer(3);
    const sizeY = 1 + random.integer(3);
    const firstX = random.integer(width - sizeX);
    const firstY = random.integer(height - sizeY);
    const level = terrain.levels[firstY * width + firstX];
    const isFree = everyTile(terrain, firstX, firstY, firstX + sizeX, firstY + sizeY,
      (tile) => terrain.kinds[tile] === KIND_FLAT && terrain.reserved[tile] === 0 && terrain.levels[tile] === level);
    if (isFree) {
      forTiles(terrain, firstX, firstY, firstX + sizeX, firstY + sizeY, (tile) => { terrain.kinds[tile] = KIND_BLOCK; });
      terrain.blocks.push({ firstX, firstY, endX: firstX + sizeX, endY: firstY + sizeY, level, tall: 0.8 + 1.6 * random.next() });
    }
  }

  const flatKeys = new Uint8Array(width * height);
  for (let tile = 0; tile < flatKeys.length; tile += 1) {
    flatKeys[tile] = terrain.kinds[tile] === KIND_FLAT ? terrain.levels[tile] + 1 : 0;
  }
  terrain.rectangles = mergeFreeCells(flatKeys, width, height);
  for (const rectangle of terrain.rectangles) {
    rectangle.heights.fill((rectangle.value - 1) * LEVEL_HEIGHT);
    rectangle.level = rectangle.value - 1;
  }
  for (const ramp of terrain.ramps) {
    terrain.rectangles.push({ ...ramp, value: 0, level: -1 });
  }
  return terrain;
}

/**
 * The heights of the four corners of a tile's surface, in the order (x y), (x+1 y), (x+1 y+1), (x y+1).
 * Tiles outside the terrain lie on the ground.
 */
function tileCornerHeights(terrain, rampOfTile, x, y) {
  if (x < 0 || y < 0 || x >= terrain.width || y >= terrain.height) {
    return [0, 0, 0, 0];
  }
  const tile = y * terrain.width + x;
  const ramp = rampOfTile[tile];
  if (!ramp) {
    const flat = terrain.levels[tile] * LEVEL_HEIGHT;
    return [flat, flat, flat, flat];
  }
  const at = (cornerX, cornerY) => {
    const alongX = (cornerX - ramp.firstX) / (ramp.endX - ramp.firstX);
    const alongY = (cornerY - ramp.firstY) / (ramp.endY - ramp.firstY);
    return ramp.heights[0] + (ramp.heights[1] - ramp.heights[0]) * alongX + (ramp.heights[3] - ramp.heights[0]) * alongY;
  };
  return [at(x, y), at(x + 1, y), at(x + 1, y + 1), at(x, y + 1)];
}

/**
 * The terrain as triangles for the renderer (x, height, y per vertex), one color per vertex: tops by level, ramps, cliffs.
 *
 * @param {any} terrain
 * @param {{ levels: number[], ramp: number, cliff: number }} palette colors as 0xRRGGBB
 * @returns {{ positions: Float32Array, colors: Float32Array, indices: Uint32Array, vertexCount: number, indexCount: number }}
 */
export function createTerrainGeometry(terrain, palette) {
  const positions = [];
  const colors = [];
  const indices = [];
  const addQuad = (corners, color) => {
    const first = positions.length / 3;
    for (const corner of corners) {
      positions.push(corner[0], corner[1], corner[2]);
      colors.push(color);
    }
    indices.push(first, first + 1, first + 2, first, first + 2, first + 3);
  };
  for (const rectangle of terrain.rectangles) {
    const { firstX, firstY, endX, endY, heights } = rectangle;
    const color = rectangle.level < 0 ? palette.ramp : palette.levels[Math.min(rectangle.level, palette.levels.length - 1)];
    addQuad([[firstX, heights[0], firstY], [endX, heights[1], firstY], [endX, heights[2], endY], [firstX, heights[3], endY]], color);
  }
  const rampOfTile = new Array(terrain.width * terrain.height).fill(null);
  for (const ramp of terrain.ramps) {
    forTiles(terrain, ramp.firstX, ramp.firstY, ramp.endX, ramp.endY, (tile) => { rampOfTile[tile] = ramp; });
  }
  const edges = [
    { corners: [0, 1], outX: 0, outY: -1, facing: [3, 2] },
    { corners: [1, 2], outX: 1, outY: 0, facing: [0, 3] },
    { corners: [2, 3], outX: 0, outY: 1, facing: [1, 0] },
    { corners: [3, 0], outX: -1, outY: 0, facing: [2, 1] },
  ];
  const cornerOffsets = [[0, 0], [1, 0], [1, 1], [0, 1]];
  for (let y = 0; y < terrain.height; y += 1) {
    for (let x = 0; x < terrain.width; x += 1) {
      const own = tileCornerHeights(terrain, rampOfTile, x, y);
      for (const edge of edges) {
        const other = tileCornerHeights(terrain, rampOfTile, x + edge.outX, y + edge.outY);
        const firstTop = own[edge.corners[0]];
        const secondTop = own[edge.corners[1]];
        const firstBottom = Math.min(firstTop, other[edge.facing[0]]);
        const secondBottom = Math.min(secondTop, other[edge.facing[1]]);
        if (firstTop - firstBottom < 1e-4 && secondTop - secondBottom < 1e-4) {
          continue;
        }
        const firstX = x + cornerOffsets[edge.corners[0]][0];
        const firstY = y + cornerOffsets[edge.corners[0]][1];
        const secondX = x + cornerOffsets[edge.corners[1]][0];
        const secondY = y + cornerOffsets[edge.corners[1]][1];
        addQuad([[firstX, firstTop, firstY], [secondX, secondTop, secondY], [secondX, secondBottom, secondY], [firstX, firstBottom, firstY]], palette.cliff);
      }
    }
  }
  return {
    positions: new Float32Array(positions),
    colors: new Float32Array(colors),
    indices: new Uint32Array(indices),
    vertexCount: positions.length / 3,
    indexCount: indices.length,
  };
}
