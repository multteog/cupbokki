// tile_map.js: the mirror of tile_map.bokki in plain double-precision JavaScript; a map is an object with a Uint8Array of tiles.
// closestHit returns the identifier (tile index × 2 + side, -1 without a hit) and leaves the distance in hitDistance().
let visitedTiles = 0;
let lastDistance = 0;

export function getVisitedTiles() {
    return visitedTiles;
}

export function resetCounters() {
    visitedTiles = 0;
}

export function hitDistance() {
    return lastDistance;
}

export function createTileMap(columns, rows, originX, originY, tileSize) {
    return { tiles: new Uint8Array(columns * rows), columns, rows, originX, originY, tileSize };
}

export function isSolid(map, x, y) {
    const column = Math.floor(Math.fround(Math.fround(x - map.originX) / map.tileSize));
    const row = Math.floor(Math.fround(Math.fround(y - map.originY) / map.tileSize));
    if (!(column >= 0 && column < map.columns && row >= 0 && row < map.rows)) {
        return 1;
    }
    return map.tiles[row * map.columns + column] !== 0 ? 1 : 0;
}

export function closestHit(map, originX, originY, directionX, directionY, limit) {
    const tiles = map.tiles;
    const columns = map.columns;
    const rows = map.rows;
    const tileSize = map.tileSize;
    const localX = originX - map.originX;
    const localY = originY - map.originY;
    let tileX = Math.max(0, Math.trunc(localX / tileSize));
    let tileY = Math.max(0, Math.trunc(localY / tileSize));
    if (!(tileX < columns && tileY < rows)) {
        lastDistance = limit;
        return -1;
    }
    let tile = tileY * columns + tileX;
    if (tiles[tile] !== 0) {
        lastDistance = 0;
        return tile * 2;
    }
    let stepX = 1;
    let stepY = 1;
    let nextX = Infinity;
    let nextY = Infinity;
    let strideX = Infinity;
    let strideY = Infinity;
    if (directionX > 0) {
        strideX = tileSize / directionX;
        nextX = ((tileX + 1) * tileSize - localX) / directionX;
    } else if (directionX < 0) {
        stepX = -1;
        strideX = -tileSize / directionX;
        nextX = (tileX * tileSize - localX) / directionX;
    }
    if (directionY > 0) {
        strideY = tileSize / directionY;
        nextY = ((tileY + 1) * tileSize - localY) / directionY;
    } else if (directionY < 0) {
        stepY = -1;
        strideY = -tileSize / directionY;
        nextY = (tileY * tileSize - localY) / directionY;
    }
    let distance = limit;
    let identifier = -1;
    let visited = 1;
    for (;;) {
        let reached = nextX;
        let side = 0;
        if (nextX < nextY) {
            tileX += stepX;
            nextX += strideX;
        } else {
            reached = nextY;
            side = 1;
            tileY += stepY;
            nextY += strideY;
        }
        if (!(reached < limit) || tileX < 0 || tileX >= columns || tileY < 0 || tileY >= rows) {
            break;
        }
        visited += 1;
        tile = tileY * columns + tileX;
        if (tiles[tile] !== 0) {
            distance = reached;
            identifier = tile * 2 + side;
            break;
        }
    }
    visitedTiles += visited;
    lastDistance = distance;
    return identifier;
}

export function castRays(map, count, originX, originY, directionX, directionY, limit, distances, identifiers) {
    for (let index = 0; index < count; index += 1) {
        identifiers[index] = closestHit(map, originX[index], originY[index], directionX[index], directionY[index], limit);
        distances[index] = lastDistance;
    }
}

export function hitNormals(count, directionX, directionY, identifiers, normalX, normalY) {
    for (let index = 0; index < count; index += 1) {
        const identifier = identifiers[index];
        let acrossX = 0;
        let acrossY = 0;
        if (identifier >= 0) {
            if ((identifier & 1) === 0) {
                acrossX = directionX[index] > 0 || Object.is(directionX[index], 0) ? -1 : 1;
            } else {
                acrossY = directionY[index] > 0 || Object.is(directionY[index], 0) ? -1 : 1;
            }
        }
        normalX[index] = acrossX;
        normalY[index] = acrossY;
    }
}
