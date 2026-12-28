// visibility2.js: the mirror of visibility2.bokki; every array is a Float32Array and positions in them are element indices.
export function fanRays(pointX, pointY, fanX, fanY, count, originX, originY, directionX, directionY, first) {
    originX.fill(pointX, first, first + count);
    originY.fill(pointY, first, first + count);
    for (let index = 0; index < count; index += 1) {
        directionX[first + index] = fanX[index];
        directionY[first + index] = fanY[index];
    }
}

export function fanPolygon(pointX, pointY, fanX, fanY, distances, first, count, points, firstFloat) {
    points[firstFloat] = pointX;
    points[firstFloat + 1] = pointY;
    for (let index = 0; index < count; index += 1) {
        const reach = distances[first + index];
        points[firstFloat + index * 2 + 2] = pointX + fanX[index] * reach;
        points[firstFloat + index * 2 + 3] = pointY + fanY[index] * reach;
    }
}
