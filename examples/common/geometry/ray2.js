// ray2.js: the mirror of ray2.bokki; a point or direction is two numbers, a box four, vector results go to (output, offset).
// Every intersect function returns the ray parameter of the nearest hit or Infinity. Arguments must be f32 values for results to match bit for bit.
const fround = Math.fround;

export function pointAt(output, offset, originX, originY, directionX, directionY, distance) {
    output[offset] = originX + fround(directionX * distance);
    output[offset + 1] = originY + fround(directionY * distance);
}

export function inverseDirection(output, offset, directionX, directionY) {
    output[offset] = 1 / directionX;
    output[offset + 1] = 1 / directionY;
}

export function intersectSegment(originX, originY, directionX, directionY, startX, startY, endX, endY) {
    const segmentX = fround(endX - startX);
    const segmentY = fround(endY - startY);
    const denominator = fround(fround(directionX * segmentY) - fround(directionY * segmentX));
    if (denominator === 0) {
        return Infinity;
    }
    const offsetX = fround(startX - originX);
    const offsetY = fround(startY - originY);
    const along = fround(fround(fround(offsetX * segmentY) - fround(offsetY * segmentX)) / denominator);
    const across = fround(fround(fround(offsetX * directionY) - fround(offsetY * directionX)) / denominator);
    if (along >= 0 && across >= 0 && across <= 1) {
        return along;
    }
    return Infinity;
}

export function intersectCircle(originX, originY, directionX, directionY, middleX, middleY, radius) {
    const offsetX = fround(originX - middleX);
    const offsetY = fround(originY - middleY);
    const squared = fround(fround(directionX * directionX) + fround(directionY * directionY));
    const half = fround(fround(offsetX * directionX) + fround(offsetY * directionY));
    const inside = fround(fround(fround(offsetX * offsetX) + fround(offsetY * offsetY)) - fround(radius * radius));
    const discriminant = fround(fround(half * half) - fround(squared * inside));
    if (!(discriminant >= 0)) {
        return Infinity;
    }
    const root = fround(Math.sqrt(discriminant));
    const near = fround(fround(-half - root) / squared);
    if (near >= 0) {
        return near;
    }
    const far = fround(fround(root - half) / squared);
    if (far >= 0) {
        return far;
    }
    return Infinity;
}

export function intersectBox(originX, originY, inverseX, inverseY, minimumX, minimumY, maximumX, maximumY) {
    const firstX = fround(fround(minimumX - originX) * inverseX);
    const secondX = fround(fround(maximumX - originX) * inverseX);
    const firstY = fround(fround(minimumY - originY) * inverseY);
    const secondY = fround(fround(maximumY - originY) * inverseY);
    const near = Math.max(Math.max(Math.min(firstX, secondX), Math.min(firstY, secondY)), 0);
    const far = Math.min(Math.max(firstX, secondX), Math.max(firstY, secondY));
    if (near <= far) {
        return near;
    }
    return Infinity;
}

export function overlapsBox(originX, originY, inverseX, inverseY, minimumX, minimumY, maximumX, maximumY, limit) {
    const firstX = fround(fround(minimumX - originX) * inverseX);
    const secondX = fround(fround(maximumX - originX) * inverseX);
    const firstY = fround(fround(minimumY - originY) * inverseY);
    const secondY = fround(fround(maximumY - originY) * inverseY);
    const near = Math.max(Math.max(Math.min(firstX, secondX), Math.min(firstY, secondY)), 0);
    const far = Math.min(Math.min(Math.max(firstX, secondX), Math.max(firstY, secondY)), limit);
    return near <= far ? 1 : 0;
}
