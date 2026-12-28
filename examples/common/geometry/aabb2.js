// aabb2.js: the mirror of aabb2.bokki; a box parameter is four numbers (minimumX, minimumY, maximumX, maximumY), a box or vector result goes to (output, offset).
// Arguments must be f32 values for results to match bit for bit.
const fround = Math.fround;

export function fromPoints(output, offset, firstX, firstY, secondX, secondY) {
    output[offset] = Math.min(firstX, secondX);
    output[offset + 1] = Math.min(firstY, secondY);
    output[offset + 2] = Math.max(firstX, secondX);
    output[offset + 3] = Math.max(firstY, secondY);
}

export function fromCircle(output, offset, middleX, middleY, radius) {
    output[offset] = middleX - radius;
    output[offset + 1] = middleY - radius;
    output[offset + 2] = middleX + radius;
    output[offset + 3] = middleY + radius;
}

export function fromCenter(output, offset, middleX, middleY, halfSizeX, halfSizeY) {
    output[offset] = middleX - halfSizeX;
    output[offset + 1] = middleY - halfSizeY;
    output[offset + 2] = middleX + halfSizeX;
    output[offset + 3] = middleY + halfSizeY;
}

export function overlaps(leftMinimumX, leftMinimumY, leftMaximumX, leftMaximumY, rightMinimumX, rightMinimumY, rightMaximumX, rightMaximumY) {
    return leftMinimumX <= rightMaximumX && rightMinimumX <= leftMaximumX && leftMinimumY <= rightMaximumY && rightMinimumY <= leftMaximumY ? 1 : 0;
}

export function containsPoint(minimumX, minimumY, maximumX, maximumY, pointX, pointY) {
    return pointX >= minimumX && pointX <= maximumX && pointY >= minimumY && pointY <= maximumY ? 1 : 0;
}

export function containsBox(outerMinimumX, outerMinimumY, outerMaximumX, outerMaximumY, innerMinimumX, innerMinimumY, innerMaximumX, innerMaximumY) {
    return innerMinimumX >= outerMinimumX && innerMaximumX <= outerMaximumX && innerMinimumY >= outerMinimumY && innerMaximumY <= outerMaximumY ? 1 : 0;
}

export function merge(output, offset, leftMinimumX, leftMinimumY, leftMaximumX, leftMaximumY, rightMinimumX, rightMinimumY, rightMaximumX, rightMaximumY) {
    output[offset] = Math.min(leftMinimumX, rightMinimumX);
    output[offset + 1] = Math.min(leftMinimumY, rightMinimumY);
    output[offset + 2] = Math.max(leftMaximumX, rightMaximumX);
    output[offset + 3] = Math.max(leftMaximumY, rightMaximumY);
}

export function includePoint(output, offset, minimumX, minimumY, maximumX, maximumY, pointX, pointY) {
    output[offset] = Math.min(minimumX, pointX);
    output[offset + 1] = Math.min(minimumY, pointY);
    output[offset + 2] = Math.max(maximumX, pointX);
    output[offset + 3] = Math.max(maximumY, pointY);
}

export function expand(output, offset, minimumX, minimumY, maximumX, maximumY, margin) {
    output[offset] = minimumX - margin;
    output[offset + 1] = minimumY - margin;
    output[offset + 2] = maximumX + margin;
    output[offset + 3] = maximumY + margin;
}

export function center(output, offset, minimumX, minimumY, maximumX, maximumY) {
    output[offset] = fround(minimumX + maximumX) * 0.5;
    output[offset + 1] = fround(minimumY + maximumY) * 0.5;
}

export function halfExtent(output, offset, minimumX, minimumY, maximumX, maximumY) {
    output[offset] = fround(maximumX - minimumX) * 0.5;
    output[offset + 1] = fround(maximumY - minimumY) * 0.5;
}

export function area(minimumX, minimumY, maximumX, maximumY) {
    return fround(fround(maximumX - minimumX) * fround(maximumY - minimumY));
}

export function perimeter(minimumX, minimumY, maximumX, maximumY) {
    return fround(2 * fround(fround(maximumX - minimumX) + fround(maximumY - minimumY)));
}

export function closestPoint(output, offset, minimumX, minimumY, maximumX, maximumY, pointX, pointY) {
    output[offset] = Math.min(Math.max(pointX, minimumX), maximumX);
    output[offset + 1] = Math.min(Math.max(pointY, minimumY), maximumY);
}

export function distanceSquared(minimumX, minimumY, maximumX, maximumY, pointX, pointY) {
    const differenceX = fround(pointX - Math.min(Math.max(pointX, minimumX), maximumX));
    const differenceY = fround(pointY - Math.min(Math.max(pointY, minimumY), maximumY));
    return fround(fround(differenceX * differenceX) + fround(differenceY * differenceY));
}
