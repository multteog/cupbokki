// broadphase2d.js: the mirror of broadphase2d.bokki.

import * as uniformGrid from '../../common/collections/uniform_grid2.js';
import { BOUND_FLOATS } from './body2d.js';

function placeProxies(world) {
  const { grid, cellSize, cells, proxyX, proxyY, proxyBody, proxyCapacity, count } = world;
  const { originX, originY } = grid;
  let proxyCount = 0;
  for (let body = 0, cell = 0; body < count; body += 1, cell += BOUND_FLOATS) {
    const firstColumn = cells[cell];
    const firstRow = cells[cell + 1];
    const lastColumn = cells[cell + 2];
    const lastRow = cells[cell + 3];
    if (proxyCount + (lastColumn - firstColumn + 1) * (lastRow - firstRow + 1) > proxyCapacity) {
      break;
    }
    for (let row = firstRow; row <= lastRow; row += 1) {
      const centerY = originY + (row + 0.5) * cellSize;
      for (let column = firstColumn; column <= lastColumn; column += 1) {
        proxyX[proxyCount] = originX + (column + 0.5) * cellSize;
        proxyY[proxyCount] = centerY;
        proxyBody[proxyCount] = body;
        proxyCount += 1;
      }
    }
  }
  world.proxyCount = proxyCount;
}

export function findPairs(world) {
  placeProxies(world);
  const { grid, proxyCount, proxyBody, slotBody } = world;
  uniformGrid.build(grid, world.proxyX, world.proxyY, proxyCount);

  const { cellItems, cellStart, columns, rows } = grid;
  for (let slot = 0; slot < proxyCount; slot += 1) {
    slotBody[slot] = proxyBody[cellItems[slot]];
  }

  const { cells, bounds, inverseMass, pairs, pairCapacity } = world;
  let pairCount = 0;
  let cellNumber = 0;
  for (let row = 0; row < rows; row += 1) {
    for (let column = 0; column < columns; column += 1, cellNumber += 1) {
      const end = cellStart[cellNumber + 1];
      for (let first = cellStart[cellNumber]; first + 1 < end; first += 1) {
        const bodyA = slotBody[first];
        const boundA = bodyA * BOUND_FLOATS;
        const columnA = cells[boundA];
        const rowA = cells[boundA + 1];
        const minimumXA = bounds[boundA];
        const minimumYA = bounds[boundA + 1];
        const maximumXA = bounds[boundA + 2];
        const maximumYA = bounds[boundA + 3];
        const inverseMassA = inverseMass[bodyA];
        for (let second = first + 1; second < end; second += 1) {
          const bodyB = slotBody[second];
          const boundB = bodyB * BOUND_FLOATS;
          const columnB = cells[boundB];
          const rowB = cells[boundB + 1];
          if ((columnA > columnB ? columnA : columnB) !== column || (rowA > rowB ? rowA : rowB) !== row) {
            continue;
          }
          if (minimumXA > bounds[boundB + 2] || bounds[boundB] > maximumXA || minimumYA > bounds[boundB + 3] || bounds[boundB + 1] > maximumYA) {
            continue;
          }
          if (inverseMassA + inverseMass[bodyB] === 0 || pairCount >= pairCapacity) {
            continue;
          }
          pairs[pairCount * 2] = bodyA;
          pairs[pairCount * 2 + 1] = bodyB;
          pairCount += 1;
        }
      }
    }
  }
  world.pairCount = pairCount;
}
