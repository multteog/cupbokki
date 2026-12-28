// segment_grid2.js: the mirror of segment_grid2.bokki; a grid is an object with the same index arrays and the same packed copy of the segments; a cell tests only its own segments, one at a time.
// The build repeats the single-precision cell arithmetic of the WebAssembly side; the walk is plain double precision.
import { intersectBox } from '../../common/geometry/ray2.js';

const fround = Math.fround;
let visitedCells = 0;
let lastDistance = 0;

export function getVisitedCells() {
    return visitedCells;
}

export function resetCounters() {
    visitedCells = 0;
}

export function hitDistance() {
    return lastDistance;
}

export function createSegmentGrid() {
    return {
        originX: 0,
        originY: 0,
        cellSize: 1,
        inverseCellSize: 1,
        columns: 0,
        rows: 0,
        cellStart: new Uint32Array(1),
        cellItems: new Uint32Array(4),
        packed: new Float32Array(16),
        packedStride: 4,
        itemCount: 0,
    };
}

function cellOf(position, origin, inverseCellSize, limit) {
    const cell = Math.floor(fround(fround(position - origin) * inverseCellSize));
    if (cell < 0) {
        return 0;
    }
    if (cell >= limit) {
        return limit - 1;
    }
    return cell;
}

function visitSegments(grid, set, store) {
    const { cellStart, cellItems, columns, rows, originX, originY, inverseCellSize } = grid;
    for (let segment = 0; segment < set.count; segment += 1) {
        const startX = set.startX[segment];
        const startY = set.startY[segment];
        const endX = fround(startX + set.deltaX[segment]);
        const endY = fround(startY + set.deltaY[segment]);
        const firstColumn = cellOf(Math.min(startX, endX), originX, inverseCellSize, columns);
        const lastColumn = cellOf(Math.max(startX, endX), originX, inverseCellSize, columns);
        const firstRow = cellOf(Math.min(startY, endY), originY, inverseCellSize, rows);
        const lastRow = cellOf(Math.max(startY, endY), originY, inverseCellSize, rows);
        for (let row = firstRow; row <= lastRow; row += 1) {
            for (let column = firstColumn; column <= lastColumn; column += 1) {
                const cell = row * columns + column;
                if (store) {
                    cellItems[cellStart[cell]] = segment;
                }
                cellStart[cell] += 1;
            }
        }
    }
}

export function build(grid, set, originX, originY, cellSize, columns, rows) {
    const cellCount = columns * rows;
    grid.originX = fround(originX);
    grid.originY = fround(originY);
    grid.cellSize = fround(cellSize);
    grid.inverseCellSize = fround(1 / grid.cellSize);
    grid.columns = columns;
    grid.rows = rows;
    grid.cellStart = new Uint32Array(cellCount + 1);
    const cellStart = grid.cellStart;
    visitSegments(grid, set, false);
    let total = 0;
    for (let cell = 0; cell < cellCount; cell += 1) {
        const held = cellStart[cell];
        cellStart[cell] = total;
        total += held;
    }
    cellStart[cellCount] = total;
    grid.itemCount = total;
    grid.cellItems = new Uint32Array(total + 4);
    visitSegments(grid, set, true);
    for (let cell = cellCount; cell > 0; cell -= 1) {
        cellStart[cell] = cellStart[cell - 1];
    }
    cellStart[0] = 0;
    const stride = (total + 4 + 3) & ~3;
    const packed = new Float32Array(stride * 4);
    grid.packed = packed;
    grid.packedStride = stride;
    for (let item = 0; item < total; item += 1) {
        const segment = grid.cellItems[item];
        packed[item] = set.startX[segment];
        packed[item + stride] = set.startY[segment];
        packed[item + stride * 2] = set.deltaX[segment];
        packed[item + stride * 3] = set.deltaY[segment];
    }
}

export function closestHit(grid, set, originX, originY, directionX, directionY, limit) {
    const cellSize = grid.cellSize;
    const columns = grid.columns;
    const rows = grid.rows;
    const localX = originX - grid.originX;
    const localY = originY - grid.originY;
    const width = columns * cellSize;
    const height = rows * cellSize;
    let entryX = localX;
    let entryY = localY;
    if (!(localX >= 0 && localX < width && localY >= 0 && localY < height)) {
        const entry = intersectBox(localX, localY, 1 / directionX, 1 / directionY, 0, 0, width, height);
        if (!(entry < limit)) {
            lastDistance = limit;
            return -1;
        }
        entryX = localX + directionX * entry;
        entryY = localY + directionY * entry;
    }
    let cellX = Math.min(columns - 1, Math.max(0, Math.floor(entryX * grid.inverseCellSize)));
    let cellY = Math.min(rows - 1, Math.max(0, Math.floor(entryY * grid.inverseCellSize)));
    let stepX = 1;
    let stepY = 1;
    let nextX = Infinity;
    let nextY = Infinity;
    let strideX = Infinity;
    let strideY = Infinity;
    if (directionX > 0) {
        strideX = cellSize / directionX;
        nextX = ((cellX + 1) * cellSize - localX) / directionX;
    } else if (directionX < 0) {
        stepX = -1;
        strideX = -cellSize / directionX;
        nextX = (cellX * cellSize - localX) / directionX;
    }
    if (directionY > 0) {
        strideY = cellSize / directionY;
        nextY = ((cellY + 1) * cellSize - localY) / directionY;
    } else if (directionY < 0) {
        stepY = -1;
        strideY = -cellSize / directionY;
        nextY = (cellY * cellSize - localY) / directionY;
    }
    const cellStart = grid.cellStart;
    const cellItems = grid.cellItems;
    const packed = grid.packed;
    const stride = grid.packedStride;
    let best = limit;
    let bestSegment = -1;
    let visited = 0;
    for (;;) {
        const cell = cellY * columns + cellX;
        const itemEnd = cellStart[cell + 1];
        visited += 1;
        for (let item = cellStart[cell]; item < itemEnd; item += 1) {
            const segmentX = packed[item + stride * 2];
            const segmentY = packed[item + stride * 3];
            const offsetX = packed[item] - originX;
            const offsetY = packed[item + stride] - originY;
            const inverse = 1 / (directionX * segmentY - directionY * segmentX);
            const distance = (offsetX * segmentY - offsetY * segmentX) * inverse;
            if (distance > 0 && distance < best) {
                const across = (offsetX * directionY - offsetY * directionX) * inverse;
                if (across >= 0 && across <= 1) {
                    best = distance;
                    bestSegment = cellItems[item];
                }
            }
        }
        if (nextX < nextY) {
            if (best <= nextX) {
                break;
            }
            cellX += stepX;
            if (cellX < 0 || cellX >= columns) {
                break;
            }
            nextX += strideX;
        } else {
            if (best <= nextY) {
                break;
            }
            cellY += stepY;
            if (cellY < 0 || cellY >= rows) {
                break;
            }
            nextY += strideY;
        }
    }
    visitedCells += visited;
    lastDistance = best;
    return bestSegment;
}

export function castRays(grid, set, count, originX, originY, directionX, directionY, limit, distances, identifiers) {
    for (let index = 0; index < count; index += 1) {
        identifiers[index] = closestHit(grid, set, originX[index], originY[index], directionX[index], directionY[index], limit);
        distances[index] = lastDistance;
    }
}
