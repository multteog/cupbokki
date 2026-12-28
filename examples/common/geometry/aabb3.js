// aabb3.js: the mirror of aabb3.bokki; a box parameter is six numbers (lowest corner, then highest), a box or vector result goes to (output, offset).
// Arguments must be f32 values for results to match bit for bit.
const fround = Math.fround;

export function fromPoints(output, offset, firstX, firstY, firstZ, secondX, secondY, secondZ) {
    output[offset] = Math.min(firstX, secondX);
    output[offset + 1] = Math.min(firstY, secondY);
    output[offset + 2] = Math.min(firstZ, secondZ);
    output[offset + 3] = Math.max(firstX, secondX);
    output[offset + 4] = Math.max(firstY, secondY);
    output[offset + 5] = Math.max(firstZ, secondZ);
}

export function fromSphere(output, offset, middleX, middleY, middleZ, radius) {
    output[offset] = middleX - radius;
    output[offset + 1] = middleY - radius;
    output[offset + 2] = middleZ - radius;
    output[offset + 3] = middleX + radius;
    output[offset + 4] = middleY + radius;
    output[offset + 5] = middleZ + radius;
}

export function fromCenter(output, offset, middleX, middleY, middleZ, halfSizeX, halfSizeY, halfSizeZ) {
    output[offset] = middleX - halfSizeX;
    output[offset + 1] = middleY - halfSizeY;
    output[offset + 2] = middleZ - halfSizeZ;
    output[offset + 3] = middleX + halfSizeX;
    output[offset + 4] = middleY + halfSizeY;
    output[offset + 5] = middleZ + halfSizeZ;
}

export function overlaps(leftMinimumX, leftMinimumY, leftMinimumZ, leftMaximumX, leftMaximumY, leftMaximumZ,
                         rightMinimumX, rightMinimumY, rightMinimumZ, rightMaximumX, rightMaximumY, rightMaximumZ) {
    return leftMinimumX <= rightMaximumX && rightMinimumX <= leftMaximumX && leftMinimumY <= rightMaximumY && rightMinimumY <= leftMaximumY
        && leftMinimumZ <= rightMaximumZ && rightMinimumZ <= leftMaximumZ ? 1 : 0;
}

export function containsPoint(minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ, pointX, pointY, pointZ) {
    return pointX >= minimumX && pointX <= maximumX && pointY >= minimumY && pointY <= maximumY && pointZ >= minimumZ && pointZ <= maximumZ ? 1 : 0;
}

export function containsBox(outerMinimumX, outerMinimumY, outerMinimumZ, outerMaximumX, outerMaximumY, outerMaximumZ,
                            innerMinimumX, innerMinimumY, innerMinimumZ, innerMaximumX, innerMaximumY, innerMaximumZ) {
    return innerMinimumX >= outerMinimumX && innerMaximumX <= outerMaximumX && innerMinimumY >= outerMinimumY && innerMaximumY <= outerMaximumY
        && innerMinimumZ >= outerMinimumZ && innerMaximumZ <= outerMaximumZ ? 1 : 0;
}

export function merge(output, offset, leftMinimumX, leftMinimumY, leftMinimumZ, leftMaximumX, leftMaximumY, leftMaximumZ,
                      rightMinimumX, rightMinimumY, rightMinimumZ, rightMaximumX, rightMaximumY, rightMaximumZ) {
    output[offset] = Math.min(leftMinimumX, rightMinimumX);
    output[offset + 1] = Math.min(leftMinimumY, rightMinimumY);
    output[offset + 2] = Math.min(leftMinimumZ, rightMinimumZ);
    output[offset + 3] = Math.max(leftMaximumX, rightMaximumX);
    output[offset + 4] = Math.max(leftMaximumY, rightMaximumY);
    output[offset + 5] = Math.max(leftMaximumZ, rightMaximumZ);
}

export function includePoint(output, offset, minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ, pointX, pointY, pointZ) {
    output[offset] = Math.min(minimumX, pointX);
    output[offset + 1] = Math.min(minimumY, pointY);
    output[offset + 2] = Math.min(minimumZ, pointZ);
    output[offset + 3] = Math.max(maximumX, pointX);
    output[offset + 4] = Math.max(maximumY, pointY);
    output[offset + 5] = Math.max(maximumZ, pointZ);
}

export function expand(output, offset, minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ, margin) {
    output[offset] = minimumX - margin;
    output[offset + 1] = minimumY - margin;
    output[offset + 2] = minimumZ - margin;
    output[offset + 3] = maximumX + margin;
    output[offset + 4] = maximumY + margin;
    output[offset + 5] = maximumZ + margin;
}

export function center(output, offset, minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ) {
    output[offset] = fround(minimumX + maximumX) * 0.5;
    output[offset + 1] = fround(minimumY + maximumY) * 0.5;
    output[offset + 2] = fround(minimumZ + maximumZ) * 0.5;
}

export function halfExtent(output, offset, minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ) {
    output[offset] = fround(maximumX - minimumX) * 0.5;
    output[offset + 1] = fround(maximumY - minimumY) * 0.5;
    output[offset + 2] = fround(maximumZ - minimumZ) * 0.5;
}

export function volume(minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ) {
    return fround(fround(fround(maximumX - minimumX) * fround(maximumY - minimumY)) * fround(maximumZ - minimumZ));
}

export function surfaceArea(minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ) {
    const width = fround(maximumX - minimumX);
    const height = fround(maximumY - minimumY);
    const depth = fround(maximumZ - minimumZ);
    return fround(2 * fround(fround(fround(width * height) + fround(height * depth)) + fround(depth * width)));
}

export function closestPoint(output, offset, minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ, pointX, pointY, pointZ) {
    output[offset] = Math.min(Math.max(pointX, minimumX), maximumX);
    output[offset + 1] = Math.min(Math.max(pointY, minimumY), maximumY);
    output[offset + 2] = Math.min(Math.max(pointZ, minimumZ), maximumZ);
}

export function distanceSquared(minimumX, minimumY, minimumZ, maximumX, maximumY, maximumZ, pointX, pointY, pointZ) {
    const differenceX = fround(pointX - Math.min(Math.max(pointX, minimumX), maximumX));
    const differenceY = fround(pointY - Math.min(Math.max(pointY, minimumY), maximumY));
    const differenceZ = fround(pointZ - Math.min(Math.max(pointZ, minimumZ), maximumZ));
    return fround(fround(fround(differenceX * differenceX) + fround(differenceY * differenceY)) + fround(differenceZ * differenceZ));
}
