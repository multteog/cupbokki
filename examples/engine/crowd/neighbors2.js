// neighbors2.js: the mirror of neighbors2.bokki — the nearest few agents of every agent over a common uniform grid; candidates are visited in the same order.

import * as uniformGrid from '../../common/collections/uniform_grid2.js';

export const FAR_AWAY = 1.0e18;
export const PADDING = 4;

export function gatherPadded(cells, source, target) {
  uniformGrid.gather(cells, source, target);
  target.fill(FAR_AWAY, cells.itemCount, cells.itemCount + PADDING);
}

// Keep the indices for all agents, but reuse limit distances for each insertion sort.
export function buildNearest(cells, sortedX, sortedY, radius, limit, neighborCount, neighborIndex, listDistance) {
  const total = cells.itemCount;
  const columns = cells.columns;
  const cellStart = cells.cellStart;
  const cellItems = cells.cellItems;
  const originX = cells.originX;
  const originY = cells.originY;
  const inverseCellSize = cells.inverseCellSize;
  const lastColumnLimit = columns - 1;
  const lastRowLimit = cells.rows - 1;
  const radiusSquared = radius * radius;
  let examined = 0;
  for (let slot = 0; slot < total; slot += 1) {
    const agent = cellItems[slot];
    const x = sortedX[slot];
    const y = sortedY[slot];
    const firstColumn = Math.min(Math.max((x - radius - originX) * inverseCellSize, 0), lastColumnLimit) | 0;
    const lastColumn = Math.min(Math.max((x + radius - originX) * inverseCellSize, 0), lastColumnLimit) | 0;
    const firstRow = Math.min(Math.max((y - radius - originY) * inverseCellSize, 0), lastRowLimit) | 0;
    const lastRow = Math.min(Math.max((y + radius - originY) * inverseCellSize, 0), lastRowLimit) | 0;
    const base = agent * limit;
    let held = 0;
    for (let row = firstRow; row <= lastRow; row += 1) {
      const begin = cellStart[row * columns + firstColumn];
      const end = cellStart[row * columns + lastColumn + 1];
      examined += end - begin;
      for (let cursor = begin; cursor < end; cursor += 1) {
        const offsetX = sortedX[cursor] - x;
        const offsetY = sortedY[cursor] - y;
        const distanceSquared = offsetX * offsetX + offsetY * offsetY;
        if (distanceSquared < radiusSquared && cursor !== slot && limit !== 0) {
          let place = held;
          if (held < limit) {
            held += 1;
          } else if (distanceSquared < listDistance[limit - 1]) {
            place = limit - 1;
          } else {
            continue;
          }
          while (place > 0 && listDistance[place - 1] > distanceSquared) {
            listDistance[place] = listDistance[place - 1];
            neighborIndex[base + place] = neighborIndex[base + place - 1];
            place -= 1;
          }
          listDistance[place] = distanceSquared;
          neighborIndex[base + place] = cellItems[cursor];
        }
      }
    }
    neighborCount[agent] = held;
  }
  return examined;
}
