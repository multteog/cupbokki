// grid_search.js: the mirror of grid_search.bokki — A* over an 8-connected grid of weighted cells with integer costs.

import * as quadHeap from './quad_heap.js';

export const ABSENT = 0xFFFFFFFF;
export const STRAIGHT_COST = 70;
export const DIAGONAL_COST = 99;
export const NODE_FIELDS = 4;
const DIAGONAL_SAVING = 2 * STRAIGHT_COST - DIAGONAL_COST;
const GENERATION_LIMIT = 0x7FFFFFF0;
const PUSHES_PER_CELL = 8;

export class GridSearch {
    constructor() {
        this.cells = new Uint8Array(0);
        this.width = 0;
        this.height = 0;
        this.nodes = new Uint32Array(0);
        this.path = new Uint32Array(0);
        this.heap = new quadHeap.QuadHeap();
        this.generation = 0;
        this.pathCost = 0;
        this.expandedCount = 0;
    }
}

export function initialize(search, cells, width, height) {
    const cellCount = width * height;
    search.cells = cells;
    search.width = width;
    search.height = height;
    search.nodes = new Uint32Array(cellCount * NODE_FIELDS);
    search.path = new Uint32Array(cellCount);
    quadHeap.initialize(search.heap, cellCount * PUSHES_PER_CELL);
    search.generation = 0;
    search.pathCost = 0;
    search.expandedCount = 0;
}

export function beginSearch(search) {
    if (search.generation >= GENERATION_LIMIT) {
        search.nodes.fill(0);
        search.generation = 0;
    }
    search.generation += 1;
    quadHeap.clear(search.heap);
    return search.generation << 1;
}

export function estimate(fromX, fromY, toX, toY) {
    const distanceX = fromX < toX ? toX - fromX : fromX - toX;
    const distanceY = fromY < toY ? toY - fromY : fromY - toY;
    const shorter = distanceX < distanceY ? distanceX : distanceY;
    return STRAIGHT_COST * (distanceX + distanceY) - DIAGONAL_SAVING * shorter;
}

export function relax(heap, nodes, openState, current, neighbor, newCost, x, y, goalX, goalY) {
    const node = neighbor * NODE_FIELDS;
    const state = nodes[node + 2];
    if (state === (openState | 1)) {
        return;
    }
    if (state !== openState || newCost < nodes[node]) {
        nodes[node] = newCost;
        nodes[node + 1] = current;
        nodes[node + 2] = openState;
        nodes[node + 3] = x | (y << 16);
        quadHeap.push(heap, Math.fround(newCost + estimate(x, y, goalX, goalY)), neighbor);
    }
}

export function reconstruct(search, startCell, goalCell) {
    const nodes = search.nodes;
    const path = search.path;
    let length = 1;
    let cell = goalCell;
    while (cell !== startCell) {
        cell = nodes[cell * NODE_FIELDS + 1];
        length += 1;
    }
    let slot = length;
    cell = goalCell;
    while (slot > 0) {
        slot -= 1;
        path[slot] = cell;
        cell = nodes[cell * NODE_FIELDS + 1];
    }
    return length;
}

export function findPath(search, startCell, goalCell) {
    const cells = search.cells;
    const width = search.width;
    const nodes = search.nodes;
    const heap = search.heap;
    const openState = beginSearch(search);
    const closedState = openState | 1;
    const goalX = goalCell % width;
    const goalY = (goalCell / width) | 0;
    let expanded = 0;
    let found = false;

    relax(heap, nodes, openState, startCell, startCell, 0, startCell % width, (startCell / width) | 0, goalX, goalY);

    while (heap.count > 0) {
        const current = quadHeap.pop(heap);
        const node = current * NODE_FIELDS;
        if (nodes[node + 2] === closedState) {
            continue;
        }
        if (current === goalCell) {
            found = true;
            break;
        }
        nodes[node + 2] = closedState;
        expanded += 1;
        const cost = nodes[node];
        const x = nodes[node + 3] & 0xFFFF;
        const y = nodes[node + 3] >>> 16;
        const west = cells[current - 1];
        const east = cells[current + 1];
        const north = cells[current - width];
        const south = cells[current + width];
        if (west !== 0) {
            relax(heap, nodes, openState, current, current - 1, cost + STRAIGHT_COST * west, x - 1, y, goalX, goalY);
        }
        if (east !== 0) {
            relax(heap, nodes, openState, current, current + 1, cost + STRAIGHT_COST * east, x + 1, y, goalX, goalY);
        }
        if (north !== 0) {
            relax(heap, nodes, openState, current, current - width, cost + STRAIGHT_COST * north, x, y - 1, goalX, goalY);
        }
        if (south !== 0) {
            relax(heap, nodes, openState, current, current + width, cost + STRAIGHT_COST * south, x, y + 1, goalX, goalY);
        }
        if (west !== 0 && north !== 0) {
            const northWest = cells[current - width - 1];
            if (northWest !== 0) {
                relax(heap, nodes, openState, current, current - width - 1, cost + DIAGONAL_COST * northWest, x - 1, y - 1, goalX, goalY);
            }
        }
        if (east !== 0 && north !== 0) {
            const northEast = cells[current - width + 1];
            if (northEast !== 0) {
                relax(heap, nodes, openState, current, current - width + 1, cost + DIAGONAL_COST * northEast, x + 1, y - 1, goalX, goalY);
            }
        }
        if (west !== 0 && south !== 0) {
            const southWest = cells[current + width - 1];
            if (southWest !== 0) {
                relax(heap, nodes, openState, current, current + width - 1, cost + DIAGONAL_COST * southWest, x - 1, y + 1, goalX, goalY);
            }
        }
        if (east !== 0 && south !== 0) {
            const southEast = cells[current + width + 1];
            if (southEast !== 0) {
                relax(heap, nodes, openState, current, current + width + 1, cost + DIAGONAL_COST * southEast, x + 1, y + 1, goalX, goalY);
            }
        }
    }
    quadHeap.clear(heap);
    search.expandedCount += expanded;
    if (!found) {
        search.pathCost = 0;
        return 0;
    }
    search.pathCost = nodes[goalCell * NODE_FIELDS];
    return reconstruct(search, startCell, goalCell);
}
