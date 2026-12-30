// terrain.js: host-side terrain for crowds on uneven ground — heights from layered smooth noise with flat plazas, walking costs from the slope, and the mesh the 3D renderer draws.

import { packColor } from '../core/color.js';
import { WALL } from './flow_field.js';

/**
 * Smooth noise in [0, 1] from a lattice of random values, blended with a smoothstep.
 *
 * @param {number} seed
 * @returns {(x: number, y: number) => number}
 */
function createValueNoise(seed) {
  const latticeValue = (column, row) => {
    let mixed = (Math.imul(column, 0x9E3779B1) ^ Math.imul(row, 0x85EBCA77) ^ Math.imul(seed, 0xC2B2AE3D)) >>> 0;
    mixed = Math.imul(mixed ^ (mixed >>> 15), 0x2C1B3C6D) >>> 0;
    mixed = Math.imul(mixed ^ (mixed >>> 12), 0x297A2D39) >>> 0;
    return ((mixed ^ (mixed >>> 15)) >>> 0) / 4294967296;
  };
  return (x, y) => {
    const column = Math.floor(x);
    const row = Math.floor(y);
    const shareX = x - column;
    const shareY = y - row;
    const easeX = shareX * shareX * (3 - 2 * shareX);
    const easeY = shareY * shareY * (3 - 2 * shareY);
    const lower = latticeValue(column, row) + (latticeValue(column + 1, row) - latticeValue(column, row)) * easeX;
    const upper = latticeValue(column, row + 1) + (latticeValue(column + 1, row + 1) - latticeValue(column, row + 1)) * easeX;
    return lower + (upper - lower) * easeY;
  };
}

/**
 * Fills the corner heights of an arena: three octaves of smooth noise, pressed flat around the plazas.
 *
 * @param {Float32Array} heights (columns + 1) × (rows + 1)
 * @param {import('./arena.js').Arena} arena
 * @param {{ seed: number, amplitude: number, featureSize: number,
 *   plazas: { x: number, y: number, radius: number }[] }} options plazas in world coordinates of the plane
 */
export function fillHeights(heights, arena, options) {
  const noise = createValueNoise(options.seed);
  const { columns, rows, cellSize, originX, originY } = arena;
  for (let row = 0; row <= rows; row += 1) {
    for (let column = 0; column <= columns; column += 1) {
      const x = originX + column * cellSize;
      const y = originY + row * cellSize;
      const scaledX = x / options.featureSize;
      const scaledY = y / options.featureSize;
      let height = noise(scaledX, scaledY) + 0.45 * noise(scaledX * 2.3 + 17, scaledY * 2.3 + 5)
        + 0.18 * noise(scaledX * 5.1 + 3, scaledY * 5.1 + 29);
      height = Math.pow(height / 1.63, 1.6) * options.amplitude;
      let keep = 1;
      for (const plaza of options.plazas) {
        const distance = Math.hypot(x - plaza.x, y - plaza.y);
        const share = Math.min(1, Math.max(0, (distance - plaza.radius) / (plaza.radius * 0.8)));
        keep = Math.min(keep, share * share * (3 - 2 * share));
      }
      heights[row * (columns + 1) + column] = height * keep + options.amplitude * 0.12 * (1 - keep);
    }
  }
}

/**
 * The steepness of a cell: the largest height difference between two of its corners, per cell size.
 */
function slopeOfCell(heights, arena, column, row) {
  const corner = row * (arena.columns + 1) + column;
  const upper = corner + arena.columns + 1;
  const lowest = Math.min(heights[corner], heights[corner + 1], heights[upper], heights[upper + 1]);
  const highest = Math.max(heights[corner], heights[corner + 1], heights[upper], heights[upper + 1]);
  return (highest - lowest) / arena.cellSize;
}

/**
 * Writes walking costs from the terrain: 1 on level ground, more on slopes, WALL where it is too steep and on the border.
 *
 * @param {Uint8Array} baseCosts
 * @param {Float32Array} heights
 * @param {import('./arena.js').Arena} arena
 * @param {{ steepestSlope: number, costPerSlope: number }} options
 */
export function writeSlopeCosts(baseCosts, heights, arena, options) {
  const { columns, rows } = arena;
  for (let row = 0; row < rows; row += 1) {
    for (let column = 0; column < columns; column += 1) {
      const isBorder = row === 0 || column === 0 || row === rows - 1 || column === columns - 1;
      const slope = slopeOfCell(heights, arena, column, row);
      baseCosts[row * columns + column] = isBorder || slope > options.steepestSlope
        ? WALL : Math.min(254, Math.round(1 + slope * options.costPerSlope));
    }
  }
}

/**
 * The terrain as a triangle mesh for the 3D renderer: two triangles per cell with one color per cell — grass that
 * darkens with the slope, rock where nobody can walk, plaza stone where a goal lies.
 *
 * @param {Float32Array} heights
 * @param {Uint8Array} baseCosts
 * @param {Uint8Array} goals one byte per cell: nonzero where any route has a goal
 * @param {import('./arena.js').Arena} arena
 * @returns {{ positions: Float32Array, vertexCount: number, indices: Uint32Array, indexCount: number, colors: Float32Array }}
 */
export function createTerrainMesh(heights, baseCosts, goals, arena, corridors) {
  const { columns, rows, cellSize, originX, originY } = arena;
  // A triangle takes the color of its last vertex, so every cell gets four vertices of its own.
  const vertexCount = columns * rows * 4;
  const positions = new Float32Array(vertexCount * 3);
  const colors = new Float32Array(vertexCount);
  const indices = new Uint32Array(columns * rows * 6);
  for (let row = 0; row < rows; row += 1) {
    for (let column = 0; column < columns; column += 1) {
      const cell = row * columns + column;
      const corner = row * (columns + 1) + column;
      const upper = corner + columns + 1;
      const slope = slopeOfCell(heights, arena, column, row);
      let color = packColor(0.40 - 0.16 * Math.min(1, slope), 0.56 - 0.2 * Math.min(1, slope), 0.30 - 0.08 * Math.min(1, slope));
      if (baseCosts[cell] === WALL) {
        color = packColor(0.47, 0.455, 0.43);
      } else if (corridors?.[cell]) {
        color = packColor(0.96, 0.67, 0.34);
      } else if (goals[cell] !== 0) {
        color = packColor(0.80, 0.74, 0.58);
      }
      const vertex = cell * 4;
      const cornerHeights = [heights[corner], heights[corner + 1], heights[upper + 1], heights[upper]];
      const offsets = [[0, 0], [1, 0], [1, 1], [0, 1]];
      for (let part = 0; part < 4; part += 1) {
        positions[(vertex + part) * 3] = originX + (column + offsets[part][0]) * cellSize;
        positions[(vertex + part) * 3 + 1] = cornerHeights[part];
        positions[(vertex + part) * 3 + 2] = originY + (row + offsets[part][1]) * cellSize;
        colors[vertex + part] = color;
      }
      indices.set([vertex, vertex + 1, vertex + 2, vertex, vertex + 2, vertex + 3], cell * 6);
    }
  }
  return { positions, vertexCount, indices, indexCount: indices.length, colors };
}
