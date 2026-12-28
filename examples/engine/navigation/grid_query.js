// grid_query.js: the mirror of grid_query.bokki — one path query on a grid: A* or jump point search, then string pulling.

import * as jumpPoint from './grid_jump_point.js';
import { smoothPath } from './grid_line_of_sight.js';
import * as gridSearch from './grid_search.js';

export const POINT_FLOATS = 3;
const WALL_PROBE = 0.001;
const NUDGE_X = [1, -1, 1, -1];
const NUDGE_Y = [1, 1, -1, -1];

let lastPathLength = 0;

export function pathLength() {
    return lastPathLength;
}

export function freeCellNear(cells, width, x, y) {
    let cell = Math.floor(y) * width + Math.floor(x);
    for (let nudge = 0; nudge < 4 && cells[cell] === 0; nudge += 1) {
        cell = Math.floor(y + NUDGE_Y[nudge] * WALL_PROBE) * width + Math.floor(x + NUDGE_X[nudge] * WALL_PROBE);
    }
    return cells[cell] === 0 ? gridSearch.ABSENT : cell;
}

export function findRoute(search, startCell, goalCell, useJumpPoints, points, pointLimit) {
    const width = search.width;
    const path = search.path;
    let length = 0;
    if (useJumpPoints !== 0) {
        length = jumpPoint.findPath(search, startCell, goalCell);
    } else {
        length = gridSearch.findPath(search, startCell, goalCell);
    }
    const count = smoothPath(search.cells, width, path, length, path);
    let total = 0;
    let previousX = 0;
    let previousY = 0;
    for (let index = 0; index < count; index += 1) {
        const cell = path[index];
        const x = (cell % width) + 0.5;
        const y = ((cell / width) | 0) + 0.5;
        if (index > 0) {
            const stepX = x - previousX;
            const stepY = y - previousY;
            total += Math.sqrt(stepX * stepX + stepY * stepY);
        }
        if (index < pointLimit) {
            points[index * POINT_FLOATS] = x;
            points[index * POINT_FLOATS + 1] = y;
            points[index * POINT_FLOATS + 2] = 0;
        }
        previousX = x;
        previousY = y;
    }
    lastPathLength = total;
    return count;
}

