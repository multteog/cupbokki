// segment3.js: the mirror of segment3.bokki; every point is three numbers, closestPoint and closestBetween write to (output, offset).
// Arguments must be f32 values for results to match bit for bit.
const fround = Math.fround;
const DEGENERATE_LIMIT = fround(1.0e-12);
const pair = new Float32Array(2);

function dot(leftX, leftY, leftZ, rightX, rightY, rightZ) {
    return fround(fround(fround(leftX * rightX) + fround(leftY * rightY)) + fround(leftZ * rightZ));
}

export function closestParameter(startX, startY, startZ, endX, endY, endZ, pointX, pointY, pointZ) {
    const directionX = fround(endX - startX);
    const directionY = fround(endY - startY);
    const directionZ = fround(endZ - startZ);
    const squared = dot(directionX, directionY, directionZ, directionX, directionY, directionZ);
    if (squared <= 0) {
        return 0;
    }
    const ratio = fround(dot(fround(pointX - startX), fround(pointY - startY), fround(pointZ - startZ), directionX, directionY, directionZ) / squared);
    return Math.min(Math.max(ratio, 0), 1);
}

export function closestPoint(output, offset, startX, startY, startZ, endX, endY, endZ, pointX, pointY, pointZ) {
    const ratio = closestParameter(startX, startY, startZ, endX, endY, endZ, pointX, pointY, pointZ);
    output[offset] = startX + fround(fround(endX - startX) * ratio);
    output[offset + 1] = startY + fround(fround(endY - startY) * ratio);
    output[offset + 2] = startZ + fround(fround(endZ - startZ) * ratio);
}

export function distanceSquared(startX, startY, startZ, endX, endY, endZ, pointX, pointY, pointZ) {
    const ratio = closestParameter(startX, startY, startZ, endX, endY, endZ, pointX, pointY, pointZ);
    const differenceX = fround(pointX - fround(startX + fround(fround(endX - startX) * ratio)));
    const differenceY = fround(pointY - fround(startY + fround(fround(endY - startY) * ratio)));
    const differenceZ = fround(pointZ - fround(startZ + fround(fround(endZ - startZ) * ratio)));
    return dot(differenceX, differenceY, differenceZ, differenceX, differenceY, differenceZ);
}

export function closestBetween(output, offset, firstStartX, firstStartY, firstStartZ, firstEndX, firstEndY, firstEndZ,
                               secondStartX, secondStartY, secondStartZ, secondEndX, secondEndY, secondEndZ) {
    const firstX = fround(firstEndX - firstStartX);
    const firstY = fround(firstEndY - firstStartY);
    const firstZ = fround(firstEndZ - firstStartZ);
    const secondX = fround(secondEndX - secondStartX);
    const secondY = fround(secondEndY - secondStartY);
    const secondZ = fround(secondEndZ - secondStartZ);
    const offsetX = fround(firstStartX - secondStartX);
    const offsetY = fround(firstStartY - secondStartY);
    const offsetZ = fround(firstStartZ - secondStartZ);
    const firstSquared = dot(firstX, firstY, firstZ, firstX, firstY, firstZ);
    const secondSquared = dot(secondX, secondY, secondZ, secondX, secondY, secondZ);
    const secondOffset = dot(secondX, secondY, secondZ, offsetX, offsetY, offsetZ);
    if (firstSquared <= DEGENERATE_LIMIT) {
        output[offset] = 0;
        output[offset + 1] = secondSquared <= DEGENERATE_LIMIT ? 0 : Math.min(Math.max(fround(secondOffset / secondSquared), 0), 1);
        return;
    }
    const firstOffset = dot(firstX, firstY, firstZ, offsetX, offsetY, offsetZ);
    if (secondSquared <= DEGENERATE_LIMIT) {
        output[offset] = Math.min(Math.max(fround(-firstOffset / firstSquared), 0), 1);
        output[offset + 1] = 0;
        return;
    }
    const mixed = dot(firstX, firstY, firstZ, secondX, secondY, secondZ);
    const denominator = fround(fround(firstSquared * secondSquared) - fround(mixed * mixed));
    let firstRatio = 0;
    if (denominator !== 0) {
        firstRatio = Math.min(Math.max(fround(fround(fround(mixed * secondOffset) - fround(firstOffset * secondSquared)) / denominator), 0), 1);
    }
    const secondRatio = fround(fround(fround(mixed * firstRatio) + secondOffset) / secondSquared);
    if (secondRatio < 0) {
        output[offset] = Math.min(Math.max(fround(-firstOffset / firstSquared), 0), 1);
        output[offset + 1] = 0;
    } else if (secondRatio > 1) {
        output[offset] = Math.min(Math.max(fround(fround(mixed - firstOffset) / firstSquared), 0), 1);
        output[offset + 1] = 1;
    } else {
        output[offset] = firstRatio;
        output[offset + 1] = secondRatio;
    }
}

export function distanceSquaredBetween(firstStartX, firstStartY, firstStartZ, firstEndX, firstEndY, firstEndZ,
                                       secondStartX, secondStartY, secondStartZ, secondEndX, secondEndY, secondEndZ) {
    closestBetween(pair, 0, firstStartX, firstStartY, firstStartZ, firstEndX, firstEndY, firstEndZ,
                   secondStartX, secondStartY, secondStartZ, secondEndX, secondEndY, secondEndZ);
    const firstRatio = pair[0];
    const secondRatio = pair[1];
    const differenceX = fround(fround(firstStartX + fround(fround(firstEndX - firstStartX) * firstRatio)) - fround(secondStartX + fround(fround(secondEndX - secondStartX) * secondRatio)));
    const differenceY = fround(fround(firstStartY + fround(fround(firstEndY - firstStartY) * firstRatio)) - fround(secondStartY + fround(fround(secondEndY - secondStartY) * secondRatio)));
    const differenceZ = fround(fround(firstStartZ + fround(fround(firstEndZ - firstStartZ) * firstRatio)) - fround(secondStartZ + fround(fround(secondEndZ - secondStartZ) * secondRatio)));
    return dot(differenceX, differenceY, differenceZ, differenceX, differenceY, differenceZ);
}
