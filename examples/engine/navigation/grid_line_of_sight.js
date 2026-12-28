// grid_line_of_sight.js: the mirror of grid_line_of_sight.bokki — integer visibility between cell centers and string pulling of a cell path.

export function hasLineOfSight(cells, width, fromCell, toCell) {
    let x = fromCell % width;
    let y = (fromCell / width) | 0;
    const toX = toCell % width;
    const toY = (toCell / width) | 0;
    let distanceX = toX - x;
    let distanceY = toY - y;
    let stepX = 1;
    let stepY = width;
    if (distanceX < 0) {
        distanceX = -distanceX;
        stepX = -1;
    }
    if (distanceY < 0) {
        distanceY = -distanceY;
        stepY = -width;
    }
    let cell = fromCell;
    let remaining = distanceX + distanceY;
    let error = distanceX - distanceY;
    distanceX *= 2;
    distanceY *= 2;
    while (remaining > 0) {
        if (error > 0) {
            cell += stepX;
            error -= distanceY;
            remaining -= 1;
        } else if (error < 0) {
            cell += stepY;
            error += distanceX;
            remaining -= 1;
        } else {
            if (cells[cell + stepX] === 0 || cells[cell + stepY] === 0) {
                return 0;
            }
            cell += stepX + stepY;
            error += distanceX - distanceY;
            remaining -= 2;
        }
        if (cells[cell] === 0) {
            return 0;
        }
    }
    return 1;
}

export function smoothPath(cells, width, path, pathLength, output) {
    if (pathLength === 0) {
        return 0;
    }
    let anchor = path[0];
    let count = 1;
    output[0] = anchor;
    for (let index = 2; index < pathLength; index += 1) {
        if (hasLineOfSight(cells, width, anchor, path[index]) === 0) {
            anchor = path[index - 1];
            output[count] = anchor;
            count += 1;
        }
    }
    if (pathLength > 1) {
        output[count] = path[pathLength - 1];
        count += 1;
    }
    return count;
}
