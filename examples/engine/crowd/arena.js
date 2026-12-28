// arena.js: host-side scene building for planar crowds — the arena's cost grid (walls, pillars, rooms, goals), agent placement and the palette; written into the state buffers of either backend.

import { packColor } from '../core/color.js';
import { GROUP_COLORS, SPEED_COLORS, STATE_COLORS } from './appearance.js';
import { WALL } from './flow_field.js';

export const OPEN = 1;

const GROUP_PALETTE = [0x4aa3ff, 0xff8a3d, 0x5fd38a, 0xe0569c, 0xf2d04a, 0x9a7bff, 0x4fd6d6, 0xd9d9d9];
const STATE_PALETTE = [0x8a929e, 0x4aa3ff, 0x5fd38a, 0xff4d4d];

/**
 * @typedef {Object} Arena
 * @property {number} columns
 * @property {number} rows
 * @property {number} cellSize
 * @property {number} originX world x of the lower left corner
 * @property {number} originY
 */

/**
 * A square arena centered on the origin.
 *
 * @param {number} cellsPerSide
 * @param {number} cellSize
 * @returns {Arena}
 */
export function createSquareArena(cellsPerSide, cellSize) {
  const half = (cellsPerSide * cellSize) / 2;
  return { columns: cellsPerSide, rows: cellsPerSide, cellSize, originX: -half, originY: -half };
}

/**
 * Opens every cell and walls the border, which the crowd modules require.
 *
 * @param {Uint8Array} baseCosts
 * @param {Arena} arena
 */
export function clearArena(baseCosts, arena) {
  const { columns, rows } = arena;
  baseCosts.fill(OPEN, 0, columns * rows);
  for (let column = 0; column < columns; column += 1) {
    baseCosts[column] = WALL;
    baseCosts[(rows - 1) * columns + column] = WALL;
  }
  for (let row = 0; row < rows; row += 1) {
    baseCosts[row * columns] = WALL;
    baseCosts[row * columns + columns - 1] = WALL;
  }
}

/**
 * Sets the cells of a rectangle (cell coordinates, borders included, clipped to the inside of the grid).
 *
 * @param {Uint8Array} cells one byte per cell, or one layer of goals
 * @param {Arena} arena
 * @param {number} firstColumn
 * @param {number} firstRow
 * @param {number} lastColumn
 * @param {number} lastRow
 * @param {number} value
 */
export function paintRectangle(cells, arena, firstColumn, firstRow, lastColumn, lastRow, value) {
  const { columns, rows } = arena;
  for (let row = Math.max(1, firstRow); row <= Math.min(rows - 2, lastRow); row += 1) {
    for (let column = Math.max(1, firstColumn); column <= Math.min(columns - 2, lastColumn); column += 1) {
      cells[row * columns + column] = value;
    }
  }
}

/**
 * Sets the cells whose centers lie in a disc given in cell coordinates.
 *
 * @param {Uint8Array} cells
 * @param {Arena} arena
 * @param {number} centerColumn
 * @param {number} centerRow
 * @param {number} radiusCells
 * @param {number} value
 * @param {Uint8Array | null} [unless] cells that are walls here are left alone
 */
export function paintDisc(cells, arena, centerColumn, centerRow, radiusCells, value, unless = null) {
  const { columns, rows } = arena;
  const reach = Math.ceil(radiusCells);
  for (let row = Math.max(1, Math.floor(centerRow) - reach); row <= Math.min(rows - 2, Math.floor(centerRow) + reach); row += 1) {
    for (let column = Math.max(1, Math.floor(centerColumn) - reach); column <= Math.min(columns - 2, Math.floor(centerColumn) + reach); column += 1) {
      const offsetX = column + 0.5 - centerColumn;
      const offsetY = row + 0.5 - centerRow;
      const cell = row * columns + column;
      if (offsetX * offsetX + offsetY * offsetY <= radiusCells * radiusCells && !(unless && unless[cell] === WALL)) {
        cells[cell] = value;
      }
    }
  }
}

/**
 * @param {Arena} arena
 * @param {number} x
 * @param {number} y
 * @returns {{ column: number, row: number }} fractional cell coordinates of a world position
 */
export function toCellCoordinates(arena, x, y) {
  return { column: (x - arena.originX) / arena.cellSize, row: (y - arena.originY) / arena.cellSize };
}

/**
 * Whether a circle around a world position stays clear of walls (it tests the cell and its eight neighbors).
 *
 * @param {Uint8Array} baseCosts
 * @param {Arena} arena
 * @param {number} x
 * @param {number} y
 * @returns {boolean}
 */
export function isOpenAround(baseCosts, arena, x, y) {
  const column = Math.floor((x - arena.originX) / arena.cellSize);
  const row = Math.floor((y - arena.originY) / arena.cellSize);
  if (column < 1 || row < 1 || column > arena.columns - 2 || row > arena.rows - 2) {
    return false;
  }
  for (let stepY = -1; stepY <= 1; stepY += 1) {
    for (let stepX = -1; stepX <= 1; stepX += 1) {
      if (baseCosts[(row + stepY) * arena.columns + column + stepX] === WALL) {
        return false;
      }
    }
  }
  return true;
}

/**
 * A lattice that lets every cell hold one agent, so that agents placed through it never overlap: spacing must be at
 * least two agent radii plus twice the jitter.
 *
 * @param {Arena} arena
 * @param {number} spacing
 * @param {number} jitter the farthest an agent may sit from the middle of its lattice cell, per axis
 * @returns {{ spacing: number, jitter: number, columns: number, taken: Uint8Array }}
 */
export function createOccupancy(arena, spacing, jitter) {
  const columns = Math.ceil((arena.columns * arena.cellSize) / spacing);
  const rows = Math.ceil((arena.rows * arena.cellSize) / spacing);
  return { spacing, jitter, columns, taken: new Uint8Array(columns * rows) };
}

/**
 * Draws positions from `sample` until one is clear of walls and its lattice cell is free; the result is the middle
 * of that lattice cell, moved by a random jitter.
 *
 * @param {Uint8Array} baseCosts
 * @param {Arena} arena
 * @param {ReturnType<typeof createOccupancy>} occupancy
 * @param {{ next: () => number }} random
 * @param {() => [number, number]} sample
 * @returns {[number, number]}
 */
export function findOpenPosition(baseCosts, arena, occupancy, random, sample) {
  const { spacing, jitter, columns, taken } = occupancy;
  for (let attempt = 0; attempt < 2000; attempt += 1) {
    const [sampleX, sampleY] = sample();
    const column = Math.floor((sampleX - arena.originX) / spacing);
    const row = Math.floor((sampleY - arena.originY) / spacing);
    const slot = row * columns + column;
    if (column < 0 || row < 0 || column >= columns || taken[slot] !== 0) {
      continue;
    }
    const x = arena.originX + (column + 0.5) * spacing + (random.next() * 2 - 1) * jitter;
    const y = arena.originY + (row + 0.5) * spacing + (random.next() * 2 - 1) * jitter;
    if (isOpenAround(baseCosts, arena, x, y)) {
      taken[slot] = 1;
      return [x, y];
    }
  }
  throw new Error('no free position found for an agent: the area it is placed in is full or walled up');
}

/**
 * Fills the palette the appearance module reads: group colors, state colors, the speed ramp.
 *
 * @param {Float32Array} palette
 */
export function fillPalette(palette) {
  for (let index = 0; index < GROUP_COLORS; index += 1) {
    palette[index] = GROUP_PALETTE[index % GROUP_PALETTE.length];
  }
  for (let index = 0; index < STATE_COLORS; index += 1) {
    palette[GROUP_COLORS + index] = STATE_PALETTE[index % STATE_PALETTE.length];
  }
  for (let index = 0; index < SPEED_COLORS; index += 1) {
    const share = index / (SPEED_COLORS - 1);
    palette[GROUP_COLORS + STATE_COLORS + index] = packColor(
      0.16 + 0.84 * Math.min(1, share * 1.6),
      0.24 + 0.66 * share,
      0.62 - 0.42 * share,
    );
  }
}

/**
 * Merges the cells of every row that pass a test into runs: rectangles one cell high that cover them.
 *
 * @param {Uint8Array} cells one byte per cell
 * @param {Arena} arena
 * @param {(value: number) => boolean} test
 * @returns {{ firstColumn: number, row: number, length: number }[]}
 */
export function cellRuns(cells, arena, test) {
  const runs = [];
  for (let row = 0; row < arena.rows; row += 1) {
    let column = 0;
    while (column < arena.columns) {
      if (test(cells[row * arena.columns + column])) {
        const firstColumn = column;
        while (column < arena.columns && test(cells[row * arena.columns + column])) {
          column += 1;
        }
        runs.push({ firstColumn, row, length: column - firstColumn });
      } else {
        column += 1;
      }
    }
  }
  return runs;
}

/**
 * Rectangle instances of the 2D renderer (centerX, centerY, halfWidth, halfHeight, rotation, color) for runs of cells.
 *
 * @param {{ firstColumn: number, row: number, length: number }[]} runs
 * @param {Arena} arena
 * @param {number} color 0xRRGGBB
 * @returns {Float32Array}
 */
export function runRectangles(runs, arena, color) {
  const rectangles = new Float32Array(runs.length * 6);
  runs.forEach((run, index) => {
    rectangles.set([
      arena.originX + (run.firstColumn + run.length / 2) * arena.cellSize,
      arena.originY + (run.row + 0.5) * arena.cellSize,
      (run.length * arena.cellSize) / 2,
      arena.cellSize / 2,
      0,
      color,
    ], index * 6);
  });
  return rectangles;
}
