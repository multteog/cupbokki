// uniform_grid2.js: the mirror of uniform_grid2.bokki; positions are Float32Arrays, cellStart, cellItems and itemCell Uint32Arrays.
const fround = Math.fround;

export class UniformGrid2 {
    constructor() {
        this.originX = 0;
        this.originY = 0;
        this.inverseCellSize = 1;
        this.columns = 0;
        this.rows = 0;
        this.cellCount = 0;
        this.capacity = 0;
        this.itemCount = 0;
        this.cellStart = new Uint32Array(0);
        this.cellItems = new Uint32Array(0);
        this.itemCell = new Uint32Array(0);
    }
}

export function initialize(grid, originX, originY, cellSize, columns, rows, cellStart, cellItems, itemCell, capacity) {
    grid.originX = fround(originX);
    grid.originY = fround(originY);
    grid.inverseCellSize = fround(1 / fround(cellSize));
    grid.columns = columns;
    grid.rows = rows;
    grid.cellCount = columns * rows;
    grid.capacity = capacity;
    grid.itemCount = 0;
    grid.cellStart = cellStart;
    grid.cellItems = cellItems;
    grid.itemCell = itemCell;
    cellStart.fill(0, 0, columns * rows + 1);
}

export function build(grid, positionsX, positionsY, count) {
    const total = count > grid.capacity ? grid.capacity : count;
    const columns = grid.columns;
    const cellCount = grid.cellCount;
    const cellStart = grid.cellStart;
    const cellItems = grid.cellItems;
    const itemCell = grid.itemCell;
    const originX = grid.originX;
    const originY = grid.originY;
    const inverseCellSize = grid.inverseCellSize;
    const lastColumn = columns - 1;
    const lastRow = grid.rows - 1;
    grid.itemCount = total;
    cellStart.fill(0, 0, cellCount + 1);

    for (let index = 0; index < total; index += 1) {
        const column = Math.min(Math.max(fround(fround(positionsX[index] - originX) * inverseCellSize), 0), lastColumn);
        const row = Math.min(Math.max(fround(fround(positionsY[index] - originY) * inverseCellSize), 0), lastRow);
        const cell = (row | 0) * columns + (column | 0);
        itemCell[index] = cell;
        cellStart[cell] += 1;
    }
    let running = 0;
    for (let cell = 0; cell < cellCount; cell += 1) {
        running += cellStart[cell];
        cellStart[cell] = running;
    }
    cellStart[cellCount] = running;
    for (let index = total - 1; index >= 0; index -= 1) {
        const cell = itemCell[index];
        const slot = cellStart[cell] - 1;
        cellStart[cell] = slot;
        cellItems[slot] = index;
    }
}

export function cellColumn(grid, x) {
    return Math.min(Math.max(fround(fround(x - grid.originX) * grid.inverseCellSize), 0), grid.columns - 1) | 0;
}

export function cellRow(grid, y) {
    return Math.min(Math.max(fround(fround(y - grid.originY) * grid.inverseCellSize), 0), grid.rows - 1) | 0;
}

export function cellIndex(grid, column, row) {
    return row * grid.columns + column;
}

export function cellOf(grid, x, y) {
    return cellRow(grid, y) * grid.columns + cellColumn(grid, x);
}

export function cellBegin(grid, cell) {
    return grid.cellStart[cell];
}

export function cellEnd(grid, cell) {
    return grid.cellStart[cell + 1];
}

export function cellItem(grid, slot) {
    return grid.cellItems[slot];
}

export function queryCircle(grid, x, y, radius, positionsX, positionsY, results, limit) {
    const firstColumn = cellColumn(grid, fround(x - radius));
    const lastColumn = cellColumn(grid, fround(x + radius));
    const lastRow = cellRow(grid, fround(y + radius));
    const columns = grid.columns;
    const cellStart = grid.cellStart;
    const cellItems = grid.cellItems;
    const radiusSquared = fround(radius * radius);
    let found = 0;
    for (let row = cellRow(grid, fround(y - radius)); row <= lastRow; row += 1) {
        const end = cellStart[row * columns + lastColumn + 1];
        for (let slot = cellStart[row * columns + firstColumn]; slot < end; slot += 1) {
            const item = cellItems[slot];
            const differenceX = fround(positionsX[item] - x);
            const differenceY = fround(positionsY[item] - y);
            if (fround(fround(differenceX * differenceX) + fround(differenceY * differenceY)) <= radiusSquared) {
                if (found >= limit) {
                    return found;
                }
                results[found] = item;
                found += 1;
            }
        }
    }
    return found;
}

export function queryBox(grid, minimumX, minimumY, maximumX, maximumY, positionsX, positionsY, results, limit) {
    const firstColumn = cellColumn(grid, minimumX);
    const lastColumn = cellColumn(grid, maximumX);
    const lastRow = cellRow(grid, maximumY);
    const columns = grid.columns;
    const cellStart = grid.cellStart;
    const cellItems = grid.cellItems;
    let found = 0;
    for (let row = cellRow(grid, minimumY); row <= lastRow; row += 1) {
        const end = cellStart[row * columns + lastColumn + 1];
        for (let slot = cellStart[row * columns + firstColumn]; slot < end; slot += 1) {
            const item = cellItems[slot];
            const itemX = positionsX[item];
            const itemY = positionsY[item];
            if (itemX >= minimumX && itemX <= maximumX && itemY >= minimumY && itemY <= maximumY) {
                if (found >= limit) {
                    return found;
                }
                results[found] = item;
                found += 1;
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
