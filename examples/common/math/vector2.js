// vector2.js: the mirror of vector2.bokki; a vector parameter is two numbers, a vector result goes to (output, offset).
// Arguments must be f32 values (read from a Float32Array or rounded with Math.fround) for results to match bit for bit.
const fround = Math.fround;

export function zero(output, offset) {
    output[offset] = 0;
    output[offset + 1] = 0;
}

export function add(output, offset, leftX, leftY, rightX, rightY) {
    output[offset] = leftX + rightX;
    output[offset + 1] = leftY + rightY;
}

export function subtract(output, offset, leftX, leftY, rightX, rightY) {
    output[offset] = leftX - rightX;
    output[offset + 1] = leftY - rightY;
}

export function multiply(output, offset, leftX, leftY, rightX, rightY) {
    output[offset] = leftX * rightX;
    output[offset + 1] = leftY * rightY;
}

export function scale(output, offset, valueX, valueY, factor) {
    output[offset] = valueX * factor;
    output[offset + 1] = valueY * factor;
}

export function negate(output, offset, valueX, valueY) {
    output[offset] = -valueX;
    output[offset + 1] = -valueY;
}

export function addScaled(output, offset, startX, startY, directionX, directionY, factor) {
    output[offset] = startX + fround(directionX * factor);
    output[offset + 1] = startY + fround(directionY * factor);
}

export function lerp(output, offset, fromX, fromY, toX, toY, ratio) {
    output[offset] = fromX + fround(fround(toX - fromX) * ratio);
    output[offset + 1] = fromY + fround(fround(toY - fromY) * ratio);
}

export function minimum(output, offset, leftX, leftY, rightX, rightY) {
    output[offset] = Math.min(leftX, rightX);
    output[offset + 1] = Math.min(leftY, rightY);
}

export function maximum(output, offset, leftX, leftY, rightX, rightY) {
    output[offset] = Math.max(leftX, rightX);
    output[offset + 1] = Math.max(leftY, rightY);
}

export function dot(leftX, leftY, rightX, rightY) {
    return fround(fround(leftX * rightX) + fround(leftY * rightY));
}

export function cross(leftX, leftY, rightX, rightY) {
    return fround(fround(leftX * rightY) - fround(leftY * rightX));
}

export function crossScalar(output, offset, factor, valueX, valueY) {
    output[offset] = -factor * valueY;
    output[offset + 1] = factor * valueX;
}

export function crossVector(output, offset, valueX, valueY, factor) {
    output[offset] = factor * valueY;
    output[offset + 1] = -factor * valueX;
}

export function lengthSquared(valueX, valueY) {
    return fround(fround(valueX * valueX) + fround(valueY * valueY));
}

export function length(valueX, valueY) {
    return fround(Math.sqrt(fround(fround(valueX * valueX) + fround(valueY * valueY))));
}

export function distanceSquared(leftX, leftY, rightX, rightY) {
    const differenceX = fround(leftX - rightX);
    const differenceY = fround(leftY - rightY);
    return fround(fround(differenceX * differenceX) + fround(differenceY * differenceY));
}

export function distance(leftX, leftY, rightX, rightY) {
    const differenceX = fround(leftX - rightX);
    const differenceY = fround(leftY - rightY);
    return fround(Math.sqrt(fround(fround(differenceX * differenceX) + fround(differenceY * differenceY))));
}

export function normalize(output, offset, valueX, valueY) {
    const magnitude = fround(Math.sqrt(fround(fround(valueX * valueX) + fround(valueY * valueY))));
    if (magnitude > 0) {
        const inverse = fround(1 / magnitude);
        output[offset] = valueX * inverse;
        output[offset + 1] = valueY * inverse;
    } else {
        output[offset] = 0;
        output[offset + 1] = 0;
    }
}

export function clampLength(output, offset, valueX, valueY, maximumLength) {
    const squared = fround(fround(valueX * valueX) + fround(valueY * valueY));
    if (squared > fround(maximumLength * maximumLength)) {
        const factor = fround(maximumLength / fround(Math.sqrt(squared)));
        output[offset] = valueX * factor;
        output[offset + 1] = valueY * factor;
    } else {
        output[offset] = valueX;
        output[offset + 1] = valueY;
    }
}

export function perpendicular(output, offset, valueX, valueY) {
    output[offset] = -valueY;
    output[offset + 1] = valueX;
}

export function rotate(output, offset, valueX, valueY, cosine, sine) {
    output[offset] = fround(valueX * cosine) - fround(valueY * sine);
    output[offset + 1] = fround(valueX * sine) + fround(valueY * cosine);
}

export function reflect(output, offset, valueX, valueY, normalX, normalY) {
    const twice = fround(2 * fround(fround(valueX * normalX) + fround(valueY * normalY)));
    output[offset] = valueX - fround(twice * normalX);
    output[offset + 1] = valueY - fround(twice * normalY);
}

export function project(output, offset, valueX, valueY, axisX, axisY) {
    const amount = fround(fround(valueX * axisX) + fround(valueY * axisY));
    output[offset] = axisX * amount;
    output[offset + 1] = axisY * amount;
}
