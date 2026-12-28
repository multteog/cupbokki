// segment2.js: the mirror of segment2.bokki; every point is two numbers, closestPoint writes to (output, offset).
// Arguments must be f32 values for results to match bit for bit.
const fround = Math.fround;

export function orientation(startX, startY, endX, endY, pointX, pointY) {
    return fround(fround(fround(endX - startX) * fround(pointY - startY)) - fround(fround(endY - startY) * fround(pointX - startX)));
}

export function intersection(firstStartX, firstStartY, firstEndX, firstEndY, secondStartX, secondStartY, secondEndX, secondEndY) {
    const firstX = fround(firstEndX - firstStartX);
    const firstY = fround(firstEndY - firstStartY);
    const secondX = fround(secondEndX - secondStartX);
    const secondY = fround(secondEndY - secondStartY);
    const denominator = fround(fround(firstX * secondY) - fround(firstY * secondX));
    if (denominator === 0) {
        return Infinity;
    }
    const offsetX = fround(secondStartX - firstStartX);
    const offsetY = fround(secondStartY - firstStartY);
    const along = fround(fround(fround(offsetX * secondY) - fround(offsetY * secondX)) / denominator);
    const across = fround(fround(fround(offsetX * firstY) - fround(offsetY * firstX)) / denominator);
    if (along >= 0 && along <= 1 && across >= 0 && across <= 1) {
        return along;
    }
    return Infinity;
}

export function intersects(firstStartX, firstStartY, firstEndX, firstEndY, secondStartX, secondStartY, secondEndX, secondEndY) {
    return intersection(firstStartX, firstStartY, firstEndX, firstEndY, secondStartX, secondStartY, secondEndX, secondEndY) <= 1 ? 1 : 0;
}

export function closestParameter(startX, startY, endX, endY, pointX, pointY) {
    const directionX = fround(endX - startX);
    const directionY = fround(endY - startY);
    const squared = fround(fround(directionX * directionX) + fround(directionY * directionY));
    if (squared <= 0) {
        return 0;
    }
    const ratio = fround(fround(fround(fround(pointX - startX) * directionX) + fround(fround(pointY - startY) * directionY)) / squared);
    return Math.min(Math.max(ratio, 0), 1);
}

export function closestPoint(output, offset, startX, startY, endX, endY, pointX, pointY) {
    const ratio = closestParameter(startX, startY, endX, endY, pointX, pointY);
    output[offset] = startX + fround(fround(endX - startX) * ratio);
    output[offset + 1] = startY + fround(fround(endY - startY) * ratio);
}

export function distanceSquared(startX, startY, endX, endY, pointX, pointY) {
    const ratio = closestParameter(startX, startY, endX, endY, pointX, pointY);
    const differenceX = fround(pointX - fround(startX + fround(fround(endX - startX) * ratio)));
    const differenceY = fround(pointY - fround(startY + fround(fround(endY - startY) * ratio)));
    return fround(fround(differenceX * differenceX) + fround(differenceY * differenceY));
}
