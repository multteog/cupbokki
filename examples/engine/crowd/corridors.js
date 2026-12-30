import { GridSearch, initialize, findPath } from '../navigation/grid_search.js';
import { WALL } from './flow_field.js';

// Plan one corridor per destination when the map or goals change. The
// shared flow field then accounts for local density and dynamic avoidance.
// The grid search needs a closed border and uses zero for blocked cells.
export function planCorridors(buffers, arena) {
  const { columns, rows, originX, originY, cellSize } = arena;
  const { goals, baseCosts, routes, positionX, positionY } = buffers;
  const size = columns * rows;
  const cells = baseCosts.map(cost => cost === WALL ? 0 : cost);
  const search = new GridSearch();
  initialize(search, cells, columns, rows);
  const mask = new Uint8Array(size);
  for (let field = 0; field < goals.length / size; field++) {
    const agent = routes.indexOf(field);
    if (agent < 0) continue;
    const x = Math.floor((positionX[agent] - originX) / cellSize);
    const y = Math.floor((positionY[agent] - originY) / cellSize);
    const start = y * columns + x;
    if (!cells[start]) continue;
    const layer = goals.subarray(field * size, (field + 1) * size);
    let end = -1;
    let best = Infinity;
    for (let i = 0; i < size; i++) {
      if (!layer[i] || !cells[i]) continue;
      const distance = (x - i % columns) ** 2 + (y - Math.floor(i / columns)) ** 2;
      if (distance < best) {
        end = i;
        best = distance;
      }
    }
    if (end < 0) continue;
    const length = findPath(search, start, end);
    for (let i = 0; i < length; i++) mask[search.path[i]] = 1;
  }
  // Prefer the paths without blocking alternative routes or flattening slopes.
  if (mask.includes(1)) {
    for (let i = 0; i < size; i++) {
      if (!mask[i] && cells[i]) baseCosts[i] = Math.min(WALL - 1, cells[i] + 1);
    }
  }
  buffers.corridors = mask;
  return mask;
}
