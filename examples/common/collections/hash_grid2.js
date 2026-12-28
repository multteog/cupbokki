// hash_grid2.js: the mirror of hash_grid2.bokki; positions are Float32Arrays, cellStart, cellItems and itemCell Uint32Arrays.
const fround = Math.fround;
const HASH_X = 73856093;
const HASH_Y = 19349663;

export class HashGrid2 {
    constructor() {
        this.inverseCellSize = 1;
        this.mask = 0;
        this.capacity = 0;
        this.itemCount = 0;
        this.cellStart = new Uint32Array(0);
        this.cellItems = new Uint32Array(0);
        this.itemCell = new Uint32Array(0);
    }
}

export function initialize(grid, cellSize, tableSize, cellStart, cellItems, itemCell, capacity) {
    grid.inverseCellSize = fround(1 / fround(cellSize));
    grid.mask = tableSize - 1;
    grid.capacity = capacity;
    grid.itemCount = 0;
    grid.cellStart = cellStart;
    grid.cellItems = cellItems;
    grid.itemCell = itemCell;
    cellStart.fill(0, 0, tableSize + 1);
}

export function build(grid, positionsX, positionsY, count) {
    const total = count > grid.capacity ? grid.capacity : count;
    const mask = grid.mask;
    const bucketCount = mask + 1;
    const cellStart = grid.cellStart;
    const cellItems = grid.cellItems;
    const itemCell = grid.itemCell;
    const inverseCellSize = grid.inverseCellSize;
    grid.itemCount = total;
    cellStart.fill(0, 0, bucketCount + 1);

    for (let index = 0; index < total; index += 1) {
        const cellX = Math.floor(fround(positionsX[index] * inverseCellSize)) | 0;
        const cellY = Math.floor(fround(positionsY[index] * inverseCellSize)) | 0;
        const bucket = (Math.imul(cellX, HASH_X) ^ Math.imul(cellY, HASH_Y)) & mask;
        itemCell[index] = bucket;
        cellStart[bucket] += 1;
    }
    let running = 0;
    for (let bucket = 0; bucket < bucketCount; bucket += 1) {
        running += cellStart[bucket];
        cellStart[bucket] = running;
    }
    cellStart[bucketCount] = running;
    for (let index = total - 1; index >= 0; index -= 1) {
        const bucket = itemCell[index];
        const slot = cellStart[bucket] - 1;
        cellStart[bucket] = slot;
        cellItems[slot] = index;
    }
}

export function cellCoordinate(grid, position) {
    return Math.floor(fround(position * grid.inverseCellSize)) | 0;
}

export function bucketOf(grid, cellX, cellY) {
    return (Math.imul(cellX, HASH_X) ^ Math.imul(cellY, HASH_Y)) & grid.mask;
}

export function bucketBegin(grid, bucket) {
    return grid.cellStart[bucket];
}

export function bucketEnd(grid, bucket) {
    return grid.cellStart[bucket + 1];
}

export function cellItem(grid, slot) {
    return grid.cellItems[slot];
}

export function queryCircle(grid, x, y, radius, positionsX, positionsY, results, limit) {
    const inverseCellSize = grid.inverseCellSize;
    const mask = grid.mask;
    const cellStart = grid.cellStart;
    const cellItems = grid.cellItems;
    const firstX = Math.floor(fround(fround(x - radius) * inverseCellSize)) | 0;
    const lastX = Math.floor(fround(fround(x + radius) * inverseCellSize)) | 0;
    const lastY = Math.floor(fround(fround(y + radius) * inverseCellSize)) | 0;
    const radiusSquared = fround(radius * radius);
    let found = 0;
    for (let cellY = Math.floor(fround(fround(y - radius) * inverseCellSize)) | 0; cellY <= lastY; cellY += 1) {
        for (let cellX = firstX; cellX <= lastX; cellX += 1) {
            const bucket = (Math.imul(cellX, HASH_X) ^ Math.imul(cellY, HASH_Y)) & mask;
            const end = cellStart[bucket + 1];
            for (let slot = cellStart[bucket]; slot < end; slot += 1) {
                const item = cellItems[slot];
                const itemX = positionsX[item];
                const itemY = positionsY[item];
                const differenceX = fround(itemX - x);
                const differenceY = fround(itemY - y);
                if (fround(fround(differenceX * differenceX) + fround(differenceY * differenceY)) <= radiusSquared
                    && Math.floor(fround(itemX * inverseCellSize)) === cellX
                    && Math.floor(fround(itemY * inverseCellSize)) === cellY) {
                    if (found >= limit) {
                        return found;
                    }
                    results[found] = item;
                    found += 1;
                }
            }
        }
    }
    return found;
}

export function queryBox(grid, minimumX, minimumY, maximumX, maximumY, positionsX, positionsY, results, limit) {
    const inverseCellSize = grid.inverseCellSize;
    const mask = grid.mask;
    const cellStart = grid.cellStart;
    const cellItems = grid.cellItems;
    const firstX = Math.floor(fround(minimumX * inverseCellSize)) | 0;
    const lastX = Math.floor(fround(maximumX * inverseCellSize)) | 0;
    const lastY = Math.floor(fround(maximumY * inverseCellSize)) | 0;
    let found = 0;
    for (let cellY = Math.floor(fround(minimumY * inverseCellSize)) | 0; cellY <= lastY; cellY += 1) {
        for (let cellX = firstX; cellX <= lastX; cellX += 1) {
            const bucket = (Math.imul(cellX, HASH_X) ^ Math.imul(cellY, HASH_Y)) & mask;
            const end = cellStart[bucket + 1];
            for (let slot = cellStart[bucket]; slot < end; slot += 1) {
                const item = cellItems[slot];
                const itemX = positionsX[item];
                const itemY = positionsY[item];
                if (itemX >= minimumX && itemX <= maximumX && itemY >= minimumY && itemY <= maximumY
                    && Math.floor(fround(itemX * inverseCellSize)) === cellX
                    && Math.floor(fround(itemY * inverseCellSize)) === cellY) {
                    if (found >= limit) {
                        return found;
                    }
                    results[found] = item;
                    found += 1;
                }
            }
        }
    }
    return found;
}

export function gather(grid, source, target) {
    const cellItems = grid.cellItems;
    const total = grid.itemCount;
    for (let slot = 0; slot < total; slot += 1) {
        target[slot] = source[cellItems[slot]];
    }
}
