// grid_jump_point.js: the mirror of grid_jump_point.bokki — jump point search on the cells of a GridSearch, every free cell costing the same.

import { ABSENT, DIAGONAL_COST, NODE_FIELDS, STRAIGHT_COST, beginSearch, reconstruct, relax } from './grid_search.js';
import * as quadHeap from './quad_heap.js';

export function jumpStraight(cells, firstCell, step, side, goalCell) {
    let cell = firstCell;
    while (true) {
        if (cells[cell] === 0) {
            return ABSENT;
        }
        if (cell === goalCell) {
            return cell;
        }
        if (cells[cell - side] !== 0 && cells[cell - step - side] === 0) {
            return cell;
        }
        if (cells[cell + side] !== 0 && cells[cell - step + side] === 0) {
            return cell;
        }
        cell += step;
    }
}

export function jumpDiagonal(cells, firstCell, stepX, stepY, goalCell) {
    let cell = firstCell;
    while (true) {
        if (cells[cell] === 0) {
            return ABSENT;
        }
        if (cell === goalCell) {
            return cell;
        }
        if (jumpStraight(cells, cell + stepX, stepX, stepY, goalCell) !== ABSENT) {
            return cell;
        }
        if (jumpStraight(cells, cell + stepY, stepY, stepX, goalCell) !== ABSENT) {
            return cell;
        }
        if (cells[cell + stepX] === 0 || cells[cell + stepY] === 0) {
            return ABSENT;
        }
        cell += stepX + stepY;
    }
}

function gap(first, second) {
    return first < second ? second - first : first - second;
}

function reach(search, openState, current, jumpCell, stepCost, goalX, goalY) {
    if (jumpCell === ABSENT) {
        return;
    }
    const width = search.width;
    const nodes = search.nodes;
    const jumpY = (jumpCell / width) | 0;
    const jumpX = jumpCell - jumpY * width;
    const position = nodes[current * NODE_FIELDS + 3];
    let steps = gap(jumpX, position & 0xFFFF);
    if (steps === 0) {
        steps = gap(jumpY, position >>> 16);
    }
    relax(search.heap, nodes, openState, current, jumpCell, nodes[current * NODE_FIELDS] + steps * stepCost, jumpX, jumpY, goalX, goalY);
}

function sign(value) {
    return value > 0 ? 1 : (value < 0 ? -1 : 0);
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
        const position = nodes[node + 3];
        const parentPosition = nodes[nodes[node + 1] * NODE_FIELDS + 3];
        const directionX = sign((position & 0xFFFF) - (parentPosition & 0xFFFF));
        const directionY = sign((position >>> 16) - (parentPosition >>> 16));
        const stepY = directionY * width;
        if (directionX !== 0 && directionY !== 0) {
            const openX = cells[current + directionX] !== 0;
            const openY = cells[current + stepY] !== 0;
            if (openY) {
                reach(search, openState, current, jumpStraight(cells, current + stepY, stepY, 1, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openX) {
                reach(search, openState, current, jumpStraight(cells, current + directionX, directionX, width, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openX && openY) {
                reach(search, openState, current, jumpDiagonal(cells, current + directionX + stepY, directionX, stepY, goalCell), DIAGONAL_COST, goalX, goalY);
            }
        } else if (directionX !== 0) {
            const openAhead = cells[current + directionX] !== 0;
            const openBelow = cells[current + width] !== 0;
            const openAbove = cells[current - width] !== 0;
            if (openAhead) {
                reach(search, openState, current, jumpStraight(cells, current + directionX, directionX, width, goalCell), STRAIGHT_COST, goalX, goalY);
                if (openBelow) {
                    reach(search, openState, current, jumpDiagonal(cells, current + directionX + width, directionX, width, goalCell), DIAGONAL_COST, goalX, goalY);
                }
                if (openAbove) {
                    reach(search, openState, current, jumpDiagonal(cells, current + directionX - width, directionX, -width, goalCell), DIAGONAL_COST, goalX, goalY);
                }
            }
            if (openBelow) {
                reach(search, openState, current, jumpStraight(cells, current + width, width, 1, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openAbove) {
                reach(search, openState, current, jumpStraight(cells, current - width, -width, 1, goalCell), STRAIGHT_COST, goalX, goalY);
            }
        } else if (directionY !== 0) {
            const openAhead = cells[current + stepY] !== 0;
            const openRight = cells[current + 1] !== 0;
            const openLeft = cells[current - 1] !== 0;
            if (openAhead) {
                reach(search, openState, current, jumpStraight(cells, current + stepY, stepY, 1, goalCell), STRAIGHT_COST, goalX, goalY);
                if (openRight) {
                    reach(search, openState, current, jumpDiagonal(cells, current + stepY + 1, 1, stepY, goalCell), DIAGONAL_COST, goalX, goalY);
                }
                if (openLeft) {
                    reach(search, openState, current, jumpDiagonal(cells, current + stepY - 1, -1, stepY, goalCell), DIAGONAL_COST, goalX, goalY);
                }
            }
            if (openRight) {
                reach(search, openState, current, jumpStraight(cells, current + 1, 1, width, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openLeft) {
                reach(search, openState, current, jumpStraight(cells, current - 1, -1, width, goalCell), STRAIGHT_COST, goalX, goalY);
            }
        } else {
            const openWest = cells[current - 1] !== 0;
            const openEast = cells[current + 1] !== 0;
            const openNorth = cells[current - width] !== 0;
            const openSouth = cells[current + width] !== 0;
            if (openWest) {
                reach(search, openState, current, jumpStraight(cells, current - 1, -1, width, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openEast) {
                reach(search, openState, current, jumpStraight(cells, current + 1, 1, width, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openNorth) {
                reach(search, openState, current, jumpStraight(cells, current - width, -width, 1, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openSouth) {
                reach(search, openState, current, jumpStraight(cells, current + width, width, 1, goalCell), STRAIGHT_COST, goalX, goalY);
            }
            if (openWest && openNorth) {
                reach(search, openState, current, jumpDiagonal(cells, current - width - 1, -1, -width, goalCell), DIAGONAL_COST, goalX, goalY);
            }
            if (openEast && openNorth) {
                reach(search, openState, current, jumpDiagonal(cells, current - width + 1, 1, -width, goalCell), DIAGONAL_COST, goalX, goalY);
            }
            if (openWest && openSouth) {
                reach(search, openState, current, jumpDiagonal(cells, current + width - 1, -1, width, goalCell), DIAGONAL_COST, goalX, goalY);
            }
            if (openEast && openSouth) {
                reach(search, openState, current, jumpDiagonal(cells, current + width + 1, 1, width, goalCell), DIAGONAL_COST, goalX, goalY);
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
