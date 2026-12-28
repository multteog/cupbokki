// vector3.js: the mirror of vector3.bokki; a vector parameter is three numbers, a vector result goes to (output, offset).
// Arguments must be f32 values (read from a Float32Array or rounded with Math.fround) for results to match bit for bit.
const fround = Math.fround;

export function zero(output, offset) {
    output[offset] = 0;
    output[offset + 1] = 0;
    output[offset + 2] = 0;
}

export function add(output, offset, leftX, leftY, leftZ, rightX, rightY, rightZ) {
    output[offset] = leftX + rightX;
    output[offset + 1] = leftY + rightY;
    output[offset + 2] = leftZ + rightZ;
}

export function subtract(output, offset, leftX, leftY, leftZ, rightX, rightY, rightZ) {
    output[offset] = leftX - rightX;
    output[offset + 1] = leftY - rightY;
    output[offset + 2] = leftZ - rightZ;
}

export function multiply(output, offset, leftX, leftY, leftZ, rightX, rightY, rightZ) {
    output[offset] = leftX * rightX;
    output[offset + 1] = leftY * rightY;
    output[offset + 2] = leftZ * rightZ;
}

export function scale(output, offset, valueX, valueY, valueZ, factor) {
    output[offset] = valueX * factor;
    output[offset + 1] = valueY * factor;
    output[offset + 2] = valueZ * factor;
}

export function negate(output, offset, valueX, valueY, valueZ) {
    output[offset] = -valueX;
    output[offset + 1] = -valueY;
    output[offset + 2] = -valueZ;
}

export function addScaled(output, offset, startX, startY, startZ, directionX, directionY, directionZ, factor) {
    output[offset] = startX + fround(directionX * factor);
    output[offset + 1] = startY + fround(directionY * factor);
    output[offset + 2] = startZ + fround(directionZ * factor);
}

export function lerp(output, offset, fromX, fromY, fromZ, toX, toY, toZ, ratio) {
    output[offset] = fromX + fround(fround(toX - fromX) * ratio);
    output[offset + 1] = fromY + fround(fround(toY - fromY) * ratio);
    output[offset + 2] = fromZ + fround(fround(toZ - fromZ) * ratio);
}

export function minimum(output, offset, leftX, leftY, leftZ, rightX, rightY, rightZ) {
    output[offset] = Math.min(leftX, rightX);
    output[offset + 1] = Math.min(leftY, rightY);
    output[offset + 2] = Math.min(leftZ, rightZ);
}

export function maximum(output, offset, leftX, leftY, leftZ, rightX, rightY, rightZ) {
    output[offset] = Math.max(leftX, rightX);
    output[offset + 1] = Math.max(leftY, rightY);
    output[offset + 2] = Math.max(leftZ, rightZ);
}

export function dot(leftX, leftY, leftZ, rightX, rightY, rightZ) {
    return fround(fround(fround(leftX * rightX) + fround(leftY * rightY)) + fround(leftZ * rightZ));
}

export function cross(output, offset, leftX, leftY, leftZ, rightX, rightY, rightZ) {
    const resultX = fround(leftY * rightZ) - fround(leftZ * rightY);
    const resultY = fround(leftZ * rightX) - fround(leftX * rightZ);
    const resultZ = fround(leftX * rightY) - fround(leftY * rightX);
    output[offset] = resultX;
    output[offset + 1] = resultY;
    output[offset + 2] = resultZ;
}

export function lengthSquared(valueX, valueY, valueZ) {
    return fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ));
}

export function length(valueX, valueY, valueZ) {
    return fround(Math.sqrt(fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ))));
}

export function distanceSquared(leftX, leftY, leftZ, rightX, rightY, rightZ) {
    const differenceX = fround(leftX - rightX);
    const differenceY = fround(leftY - rightY);
    const differenceZ = fround(leftZ - rightZ);
    return fround(fround(fround(differenceX * differenceX) + fround(differenceY * differenceY)) + fround(differenceZ * differenceZ));
}

export function distance(leftX, leftY, leftZ, rightX, rightY, rightZ) {
    const differenceX = fround(leftX - rightX);
    const differenceY = fround(leftY - rightY);
    const differenceZ = fround(leftZ - rightZ);
    return fround(Math.sqrt(fround(fround(fround(differenceX * differenceX) + fround(differenceY * differenceY)) + fround(differenceZ * differenceZ))));
}

export function normalize(output, offset, valueX, valueY, valueZ) {
    const magnitude = fround(Math.sqrt(fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ))));
    if (magnitude > 0) {
        const inverse = fround(1 / magnitude);
        output[offset] = valueX * inverse;
        output[offset + 1] = valueY * inverse;
        output[offset + 2] = valueZ * inverse;
    } else {
        output[offset] = 0;
        output[offset + 1] = 0;
        output[offset + 2] = 0;
    }
}

export function clampLength(output, offset, valueX, valueY, valueZ, maximumLength) {
    const squared = fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ));
    if (squared > fround(maximumLength * maximumLength)) {
        const factor = fround(maximumLength / fround(Math.sqrt(squared)));
        output[offset] = valueX * factor;
        output[offset + 1] = valueY * factor;
        output[offset + 2] = valueZ * factor;
    } else {
        output[offset] = valueX;
        output[offset + 1] = valueY;
        output[offset + 2] = valueZ;
    }
}

export function reflect(output, offset, valueX, valueY, valueZ, normalX, normalY, normalZ) {
    const twice = fround(2 * fround(fround(fround(valueX * normalX) + fround(valueY * normalY)) + fround(valueZ * normalZ)));
    output[offset] = valueX - fround(twice * normalX);
    output[offset + 1] = valueY - fround(twice * normalY);
    output[offset + 2] = valueZ - fround(twice * normalZ);
}

export function project(output, offset, valueX, valueY, valueZ, axisX, axisY, axisZ) {
    const amount = fround(fround(fround(valueX * axisX) + fround(valueY * axisY)) + fround(valueZ * axisZ));
    output[offset] = axisX * amount;
    output[offset + 1] = axisY * amount;
    output[offset + 2] = axisZ * amount;
}
