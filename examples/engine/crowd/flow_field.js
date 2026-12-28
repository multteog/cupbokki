// flow_field.js: the mirror of flow_field.bokki — cost field, integration field by Dijkstra and direction field; integration fields are equal bit for bit.

import * as indexedHeap from '../../common/collections/indexed_heap.js';

const fround = Math.fround;

export const BLOCKED = 1.0e30;
export const UNREACHABLE = 1.0e30;
export const WALL = 255;
const DIAGONAL = fround(1.4142135);
const SMALLEST_SLOPE_SQUARED = 0.0000000001;
const BLOCKED_SINGLE = fround(BLOCKED);
const UNREACHABLE_SINGLE = fround(UNREACHABLE);

export class Layout {
  constructor(originX, originY, cellSize, columns, rows) {
    this.originX = fround(originX);
    this.originY = fround(originY);
    this.inverseCellSize = fround(1 / fround(cellSize));
    this.columns = columns;
    this.rows = rows;
  }
}

export function cellAt(layout, x, y) {
  const column = Math.min(Math.max(fround(fround(x - layout.originX) * layout.inverseCellSize), 0), layout.columns - 1) | 0;
  const row = Math.min(Math.max(fround(fround(y - layout.originY) * layout.inverseCellSize), 0), layout.rows - 1) | 0;
  return row * layout.columns + column;
}

export function countDensity(layout, positionX, positionY, count, density) {
  density.fill(0, 0, layout.columns * layout.rows);
  for (let index = 0; index < count; index += 1) {
    density[cellAt(layout, positionX[index], positionY[index])] += 1;
  }
}

export function buildCosts(costs, baseCosts, density, crowdingWeight, cellCount) {
  const weight = fround(crowdingWeight);
  for (let cell = 0; cell < cellCount; cell += 1) {
    const base = baseCosts[cell];
    let cost = BLOCKED;
    if (base !== WALL) {
      cost = density !== null ? base + fround(weight * density[cell]) : base;
    }
    costs[cell] = cost;
  }
}

function relax(frontier, integration, cell, candidate) {
  if (candidate < integration[cell]) {
    integration[cell] = candidate;
    indexedHeap.pushOrDecrease(frontier, candidate, cell);
  }
}

export function integrate(frontier, costs, goals, integration, columns, rows) {
  const cellCount = columns * rows;
  integration.fill(UNREACHABLE, 0, cellCount);
  indexedHeap.clear(frontier);
  for (let cell = 0; cell < cellCount; cell += 1) {
    if (goals[cell] !== 0) {
      integration[cell] = 0;
      indexedHeap.pushOrDecrease(frontier, 0, cell);
    }
  }
  const lastColumn = columns - 1;
  const lastRow = rows - 1;
  let reached = 0;
  while (frontier.count !== 0) {
    const current = indexedHeap.pop(frontier);
    const distance = frontier.lastKey;
    reached += 1;
    const column = current % columns;
    const row = (current - column) / columns;
    const left = column > 0 ? costs[current - 1] : BLOCKED_SINGLE;
    const right = column < lastColumn ? costs[current + 1] : BLOCKED_SINGLE;
    const below = row > 0 ? costs[current - columns] : BLOCKED_SINGLE;
    const above = row < lastRow ? costs[current + columns] : BLOCKED_SINGLE;
    if (left < BLOCKED_SINGLE) {
      relax(frontier, integration, current - 1, fround(distance + left));
    }
    if (right < BLOCKED_SINGLE) {
      relax(frontier, integration, current + 1, fround(distance + right));
    }
    if (below < BLOCKED_SINGLE) {
      relax(frontier, integration, current - columns, fround(distance + below));
      if (left < BLOCKED_SINGLE) {
        const belowLeft = costs[current - columns - 1];
        if (belowLeft < BLOCKED_SINGLE) {
          relax(frontier, integration, current - columns - 1, fround(distance + fround(belowLeft * DIAGONAL)));
        }
      }
      if (right < BLOCKED_SINGLE) {
        const belowRight = costs[current - columns + 1];
        if (belowRight < BLOCKED_SINGLE) {
          relax(frontier, integration, current - columns + 1, fround(distance + fround(belowRight * DIAGONAL)));
        }
      }
    }
    if (above < BLOCKED_SINGLE) {
      relax(frontier, integration, current + columns, fround(distance + above));
      if (left < BLOCKED_SINGLE) {
        const aboveLeft = costs[current + columns - 1];
        if (aboveLeft < BLOCKED_SINGLE) {
          relax(frontier, integration, current + columns - 1, fround(distance + fround(aboveLeft * DIAGONAL)));
        }
      }
      if (right < BLOCKED_SINGLE) {
        const aboveRight = costs[current + columns + 1];
        if (aboveRight < BLOCKED_SINGLE) {
          relax(frontier, integration, current + columns + 1, fround(distance + fround(aboveRight * DIAGONAL)));
        }
      }
    }
  }
  return reached;
}

function pointAtLowestNeighbor(integration, directionX, directionY, cell, columns, rows, limit) {
  const column = cell % columns;
  const row = (cell - column) / columns;
  let lowest = limit;
  let bestX = 0;
  let bestY = 0;
  for (let stepY = -1; stepY <= 1; stepY += 1) {
    for (let stepX = -1; stepX <= 1; stepX += 1) {
      const neighborColumn = column + stepX;
      const neighborRow = row + stepY;
      if (neighborColumn >= 0 && neighborRow >= 0 && neighborColumn < columns && neighborRow < rows) {
        const value = integration[neighborRow * columns + neighborColumn];
        if (value < lowest) {
          lowest = value;
          bestX = stepX;
          bestY = stepY;
        }
      }
    }
  }
  const squared = bestX * bestX + bestY * bestY;
  if (squared > 0) {
    const inverse = 1 / Math.sqrt(squared);
    bestX *= inverse;
    bestY *= inverse;
  }
  directionX[cell] = bestX;
  directionY[cell] = bestY;
}

export function directions(integration, directionX, directionY, columns, rows) {
  const cellCount = columns * rows;
  directionX.fill(0, 0, cellCount);
  directionY.fill(0, 0, cellCount);
  for (let row = 1; row + 1 < rows; row += 1) {
    const rowEnd = row * columns + columns - 1;
    for (let cell = row * columns + 1; cell < rowEnd; cell += 1) {
      const center = integration[cell];
      if (center < UNREACHABLE_SINGLE) {
        let left = integration[cell - 1];
        let right = integration[cell + 1];
        let below = integration[cell - columns];
        let above = integration[cell + columns];
        if (left >= UNREACHABLE_SINGLE) { left = center; }
        if (right >= UNREACHABLE_SINGLE) { right = center; }
        if (below >= UNREACHABLE_SINGLE) { below = center; }
        if (above >= UNREACHABLE_SINGLE) { above = center; }
        const slopeX = left - right;
        const slopeY = below - above;
        const squared = slopeX * slopeX + slopeY * slopeY;
        if (squared > SMALLEST_SLOPE_SQUARED) {
          const inverse = 1 / Math.sqrt(squared);
          directionX[cell] = slopeX * inverse;
          directionY[cell] = slopeY * inverse;
        }
      }
    }
  }
  for (let cell = 0; cell < cellCount; cell += 1) {
    const value = integration[cell];
    if (value >= UNREACHABLE_SINGLE) {
      pointAtLowestNeighbor(integration, directionX, directionY, cell, columns, rows, UNREACHABLE_SINGLE);
    } else if (value > 0 && directionX[cell] === 0 && directionY[cell] === 0) {
      pointAtLowestNeighbor(integration, directionX, directionY, cell, columns, rows, value);
    }
  }
}

export function sample(output, offset, layout, fieldX, fieldY, x, y) {
  const column = Math.min(Math.max((x - layout.originX) * layout.inverseCellSize - 0.5, 0), layout.columns - 1.001);
  const row = Math.min(Math.max((y - layout.originY) * layout.inverseCellSize - 0.5, 0), layout.rows - 1.001);
  const baseColumn = column | 0;
  const baseRow = row | 0;
  const shareX = column - baseColumn;
  const shareY = row - baseRow;
  const cell = baseRow * layout.columns + baseColumn;
  const upper = cell + layout.columns;
  const lowerLeft = (1 - shareX) * (1 - shareY);
  const lowerRight = shareX * (1 - shareY);
  const upperLeft = (1 - shareX) * shareY;
  const upperRight = shareX * shareY;
  output[offset] = fieldX[cell] * lowerLeft + fieldX[cell + 1] * lowerRight + fieldX[upper] * upperLeft + fieldX[upper + 1] * upperRight;
  output[offset + 1] = fieldY[cell] * lowerLeft + fieldY[cell + 1] * lowerRight + fieldY[upper] * upperLeft + fieldY[upper + 1] * upperRight;
}
