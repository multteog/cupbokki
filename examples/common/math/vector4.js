// vector4.js: the mirror of vector4.bokki; a vector parameter is four numbers, a vector result goes to (output, offset).
// Arguments must be f32 values (read from a Float32Array or rounded with Math.fround) for results to match bit for bit.
const fround = Math.fround;

export function zero(output, offset) {
    output[offset] = 0;
    output[offset + 1] = 0;
    output[offset + 2] = 0;
    output[offset + 3] = 0;
}

export function add(output, offset, leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    output[offset] = leftX + rightX;
    output[offset + 1] = leftY + rightY;
    output[offset + 2] = leftZ + rightZ;
    output[offset + 3] = leftW + rightW;
}

export function subtract(output, offset, leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    output[offset] = leftX - rightX;
    output[offset + 1] = leftY - rightY;
    output[offset + 2] = leftZ - rightZ;
    output[offset + 3] = leftW - rightW;
}

export function multiply(output, offset, leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    output[offset] = leftX * rightX;
    output[offset + 1] = leftY * rightY;
    output[offset + 2] = leftZ * rightZ;
    output[offset + 3] = leftW * rightW;
}

export function scale(output, offset, valueX, valueY, valueZ, valueW, factor) {
    output[offset] = valueX * factor;
    output[offset + 1] = valueY * factor;
    output[offset + 2] = valueZ * factor;
    output[offset + 3] = valueW * factor;
}

export function negate(output, offset, valueX, valueY, valueZ, valueW) {
    output[offset] = -valueX;
    output[offset + 1] = -valueY;
    output[offset + 2] = -valueZ;
    output[offset + 3] = -valueW;
}

export function addScaled(output, offset, startX, startY, startZ, startW, directionX, directionY, directionZ, directionW, factor) {
    output[offset] = startX + fround(directionX * factor);
    output[offset + 1] = startY + fround(directionY * factor);
    output[offset + 2] = startZ + fround(directionZ * factor);
    output[offset + 3] = startW + fround(directionW * factor);
}

export function lerp(output, offset, fromX, fromY, fromZ, fromW, toX, toY, toZ, toW, ratio) {
    output[offset] = fromX + fround(fround(toX - fromX) * ratio);
    output[offset + 1] = fromY + fround(fround(toY - fromY) * ratio);
    output[offset + 2] = fromZ + fround(fround(toZ - fromZ) * ratio);
    output[offset + 3] = fromW + fround(fround(toW - fromW) * ratio);
}

export function minimum(output, offset, leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    output[offset] = Math.min(leftX, rightX);
    output[offset + 1] = Math.min(leftY, rightY);
    output[offset + 2] = Math.min(leftZ, rightZ);
    output[offset + 3] = Math.min(leftW, rightW);
}

export function maximum(output, offset, leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    output[offset] = Math.max(leftX, rightX);
    output[offset + 1] = Math.max(leftY, rightY);
    output[offset + 2] = Math.max(leftZ, rightZ);
    output[offset + 3] = Math.max(leftW, rightW);
}

export function dot(leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    return fround(fround(fround(fround(leftX * rightX) + fround(leftY * rightY)) + fround(leftZ * rightZ)) + fround(leftW * rightW));
}

export function lengthSquared(valueX, valueY, valueZ, valueW) {
    return fround(fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ)) + fround(valueW * valueW));
}

export function length(valueX, valueY, valueZ, valueW) {
    return fround(Math.sqrt(lengthSquared(valueX, valueY, valueZ, valueW)));
}

export function normalize(output, offset, valueX, valueY, valueZ, valueW) {
    const magnitude = fround(Math.sqrt(lengthSquared(valueX, valueY, valueZ, valueW)));
    if (magnitude > 0) {
        const inverse = fround(1 / magnitude);
        output[offset] = valueX * inverse;
        output[offset + 1] = valueY * inverse;
        output[offset + 2] = valueZ * inverse;
        output[offset + 3] = valueW * inverse;
    } else {
        output[offset] = 0;
        output[offset + 1] = 0;
        output[offset + 2] = 0;
        output[offset + 3] = 0;
    }
}
