// ray3.js: the mirror of ray3.bokki; a point or direction is three numbers, a box six, vector and Hit results go to (output, offset).
// Every intersect function returns the ray parameter of the nearest hit or Infinity. Arguments must be f32 values for results to match bit for bit.
const fround = Math.fround;
const PARALLEL_LIMIT = fround(1.0e-12);

function dot(leftX, leftY, leftZ, rightX, rightY, rightZ) {
    return fround(fround(fround(leftX * rightX) + fround(leftY * rightY)) + fround(leftZ * rightZ));
}

export function pointAt(output, offset, originX, originY, originZ, directionX, directionY, directionZ, distance) {
    output[offset] = originX + fround(directionX * distance);
    output[offset + 1] = originY + fround(directionY * distance);
    output[offset + 2] = originZ + fround(directionZ * distance);
}

export function inverseDirection(output, offset, directionX, directionY, directionZ) {
    output[offset] = 1 / directionX;
    output[offset + 1] = 1 / directionY;
    output[offset + 2] = 1 / directionZ;
}

export function intersectBox(originX, originY, originZ, inverseX, inverseY, inverseZ, minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ) {
    const firstX = fround(fround(minimumX - originX) * inverseX);
    const secondX = fround(fround(maximumX - originX) * inverseX);
    const firstY = fround(fround(minimumY - originY) * inverseY);
    const secondY = fround(fround(maximumY - originY) * inverseY);
    const firstZ = fround(fround(minimumZ - originZ) * inverseZ);
    const secondZ = fround(fround(maximumZ - originZ) * inverseZ);
    const near = Math.max(Math.max(Math.max(Math.min(firstX, secondX), Math.min(firstY, secondY)), Math.min(firstZ, secondZ)), 0);
    const far = Math.min(Math.min(Math.max(firstX, secondX), Math.max(firstY, secondY)), Math.max(firstZ, secondZ));
    if (near <= far) {
        return near;
    }
    return Infinity;
}

export function overlapsBox(originX, originY, originZ, inverseX, inverseY, inverseZ, minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ, limit) {
    const firstX = fround(fround(minimumX - originX) * inverseX);
    const secondX = fround(fround(maximumX - originX) * inverseX);
    const firstY = fround(fround(minimumY - originY) * inverseY);
    const secondY = fround(fround(maximumY - originY) * inverseY);
    const firstZ = fround(fround(minimumZ - originZ) * inverseZ);
    const secondZ = fround(fround(maximumZ - originZ) * inverseZ);
    const near = Math.max(Math.max(Math.max(Math.min(firstX, secondX), Math.min(firstY, secondY)), Math.min(firstZ, secondZ)), 0);
    const far = Math.min(Math.min(Math.min(Math.max(firstX, secondX), Math.max(firstY, secondY)), Math.max(firstZ, secondZ)), limit);
    return near <= far ? 1 : 0;
}

export function intersectSphere(originX, originY, originZ, directionX, directionY, directionZ, middleX, middleY, middleZ, radius) {
    const offsetX = fround(originX - middleX);
    const offsetY = fround(originY - middleY);
    const offsetZ = fround(originZ - middleZ);
    const squared = dot(directionX, directionY, directionZ, directionX, directionY, directionZ);
    const half = dot(offsetX, offsetY, offsetZ, directionX, directionY, directionZ);
    const inside = fround(dot(offsetX, offsetY, offsetZ, offsetX, offsetY, offsetZ) - fround(radius * radius));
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

export function intersectPlane(originX, originY, originZ, directionX, directionY, directionZ, normalX, normalY, normalZ, offset) {
    const denominator = dot(normalX, normalY, normalZ, directionX, directionY, directionZ);
    if (denominator === 0) {
        return Infinity;
    }
    const distance = fround(fround(offset - dot(normalX, normalY, normalZ, originX, originY, originZ)) / denominator);
    if (distance >= 0) {
        return distance;
    }
    return Infinity;
}

export function intersectTriangle(originX, originY, originZ, directionX, directionY, directionZ,
                                  firstX, firstY, firstZ, secondX, secondY, secondZ, thirdX, thirdY, thirdZ) {
    const edgeSecondX = fround(secondX - firstX);
    const edgeSecondY = fround(secondY - firstY);
    const edgeSecondZ = fround(secondZ - firstZ);
    const edgeThirdX = fround(thirdX - firstX);
    const edgeThirdY = fround(thirdY - firstY);
    const edgeThirdZ = fround(thirdZ - firstZ);
    const perpendicularX = fround(fround(directionY * edgeThirdZ) - fround(directionZ * edgeThirdY));
    const perpendicularY = fround(fround(directionZ * edgeThirdX) - fround(directionX * edgeThirdZ));
    const perpendicularZ = fround(fround(directionX * edgeThirdY) - fround(directionY * edgeThirdX));
    const determinant = dot(edgeSecondX, edgeSecondY, edgeSecondZ, perpendicularX, perpendicularY, perpendicularZ);
    if (!(Math.abs(determinant) > PARALLEL_LIMIT)) {
        return Infinity;
    }
    const inverse = fround(1 / determinant);
    const offsetX = fround(originX - firstX);
    const offsetY = fround(originY - firstY);
    const offsetZ = fround(originZ - firstZ);
    const weightSecond = fround(dot(offsetX, offsetY, offsetZ, perpendicularX, perpendicularY, perpendicularZ) * inverse);
    if (!(weightSecond >= 0 && weightSecond <= 1)) {
        return Infinity;
    }
    const aroundX = fround(fround(offsetY * edgeSecondZ) - fround(offsetZ * edgeSecondY));
    const aroundY = fround(fround(offsetZ * edgeSecondX) - fround(offsetX * edgeSecondZ));
    const aroundZ = fround(fround(offsetX * edgeSecondY) - fround(offsetY * edgeSecondX));
    const weightThird = fround(dot(directionX, directionY, directionZ, aroundX, aroundY, aroundZ) * inverse);
    if (!(weightThird >= 0 && fround(weightSecond + weightThird) <= 1)) {
        return Infinity;
    }
    const distance = fround(dot(edgeThirdX, edgeThirdY, edgeThirdZ, aroundX, aroundY, aroundZ) * inverse);
    if (distance >= 0) {
        return distance;
    }
    return Infinity;
}

export function intersectTriangleHit(output, offset, originX, originY, originZ, directionX, directionY, directionZ,
                                     firstX, firstY, firstZ, secondX, secondY, secondZ, thirdX, thirdY, thirdZ) {
    output[offset] = Infinity;
    output[offset + 1] = 0;
    output[offset + 2] = 0;
    const edgeSecondX = fround(secondX - firstX);
    const edgeSecondY = fround(secondY - firstY);
    const edgeSecondZ = fround(secondZ - firstZ);
    const edgeThirdX = fround(thirdX - firstX);
    const edgeThirdY = fround(thirdY - firstY);
    const edgeThirdZ = fround(thirdZ - firstZ);
    const perpendicularX = fround(fround(directionY * edgeThirdZ) - fround(directionZ * edgeThirdY));
    const perpendicularY = fround(fround(directionZ * edgeThirdX) - fround(directionX * edgeThirdZ));
    const perpendicularZ = fround(fround(directionX * edgeThirdY) - fround(directionY * edgeThirdX));
    const determinant = dot(edgeSecondX, edgeSecondY, edgeSecondZ, perpendicularX, perpendicularY, perpendicularZ);
    if (!(Math.abs(determinant) > PARALLEL_LIMIT)) {
        return;
    }
    const inverse = fround(1 / determinant);
    const offsetX = fround(originX - firstX);
    const offsetY = fround(originY - firstY);
    const offsetZ = fround(originZ - firstZ);
    const weightSecond = fround(dot(offsetX, offsetY, offsetZ, perpendicularX, perpendicularY, perpendicularZ) * inverse);
    if (!(weightSecond >= 0 && weightSecond <= 1)) {
        return;
    }
    const aroundX = fround(fround(offsetY * edgeSecondZ) - fround(offsetZ * edgeSecondY));
    const aroundY = fround(fround(offsetZ * edgeSecondX) - fround(offsetX * edgeSecondZ));
    const aroundZ = fround(fround(offsetX * edgeSecondY) - fround(offsetY * edgeSecondX));
    const weightThird = fround(dot(directionX, directionY, directionZ, aroundX, aroundY, aroundZ) * inverse);
    if (!(weightThird >= 0 && fround(weightSecond + weightThird) <= 1)) {
        return;
    }
    const distance = fround(dot(edgeThirdX, edgeThirdY, edgeThirdZ, aroundX, aroundY, aroundZ) * inverse);
    if (distance >= 0) {
        output[offset] = distance;
        output[offset + 1] = weightSecond;
        output[offset + 2] = weightThird;
    }
}
