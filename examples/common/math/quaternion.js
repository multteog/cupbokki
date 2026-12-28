// quaternion.js: the mirror of quaternion.bokki; a quaternion or vector parameter is its numbers in order, a
// quaternion or vector result goes to (output, offset). Arguments must be f32 values for results to match bit for bit.
import { cos, sin } from "./trigonometry.js";

const fround = Math.fround;

export function identity(output, offset) {
    output[offset] = 0;
    output[offset + 1] = 0;
    output[offset + 2] = 0;
    output[offset + 3] = 1;
}

export function fromAxisAngle(output, offset, axisX, axisY, axisZ, angle) {
    const half = fround(angle * 0.5);
    const sine = sin(half);
    output[offset] = axisX * sine;
    output[offset + 1] = axisY * sine;
    output[offset + 2] = axisZ * sine;
    output[offset + 3] = cos(half);
}

export function multiply(output, offset, leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    const resultX = fround(fround(fround(leftW * rightX) + fround(leftX * rightW)) + fround(leftY * rightZ)) - fround(leftZ * rightY);
    const resultY = fround(fround(fround(leftW * rightY) - fround(leftX * rightZ)) + fround(leftY * rightW)) + fround(leftZ * rightX);
    const resultZ = fround(fround(fround(leftW * rightZ) + fround(leftX * rightY)) - fround(leftY * rightX)) + fround(leftZ * rightW);
    const resultW = fround(fround(fround(leftW * rightW) - fround(leftX * rightX)) - fround(leftY * rightY)) - fround(leftZ * rightZ);
    output[offset] = resultX;
    output[offset + 1] = resultY;
    output[offset + 2] = resultZ;
    output[offset + 3] = resultW;
}

export function conjugate(output, offset, valueX, valueY, valueZ, valueW) {
    output[offset] = -valueX;
    output[offset + 1] = -valueY;
    output[offset + 2] = -valueZ;
    output[offset + 3] = valueW;
}

export function dot(leftX, leftY, leftZ, leftW, rightX, rightY, rightZ, rightW) {
    return fround(fround(fround(fround(leftX * rightX) + fround(leftY * rightY)) + fround(leftZ * rightZ)) + fround(leftW * rightW));
}

export function normalize(output, offset, valueX, valueY, valueZ, valueW) {
    const squared = fround(fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ)) + fround(valueW * valueW));
    const magnitude = fround(Math.sqrt(squared));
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
        output[offset + 3] = 1;
    }
}

export function nlerp(output, offset, fromX, fromY, fromZ, fromW, toX, toY, toZ, toW, ratio) {
    const toward = dot(fromX, fromY, fromZ, fromW, toX, toY, toZ, toW) < 0 ? -ratio : ratio;
    const keep = fround(1 - ratio);
    normalize(output, offset,
        fround(fround(fromX * keep) + fround(toX * toward)),
        fround(fround(fromY * keep) + fround(toY * toward)),
        fround(fround(fromZ * keep) + fround(toZ * toward)),
        fround(fround(fromW * keep) + fround(toW * toward)));
}

export function rotate(output, offset, rotationX, rotationY, rotationZ, rotationW, valueX, valueY, valueZ) {
    const twiceX = fround(2 * fround(fround(rotationY * valueZ) - fround(rotationZ * valueY)));
    const twiceY = fround(2 * fround(fround(rotationZ * valueX) - fround(rotationX * valueZ)));
    const twiceZ = fround(2 * fround(fround(rotationX * valueY) - fround(rotationY * valueX)));
    const resultX = fround(valueX + fround(rotationW * twiceX)) + fround(fround(rotationY * twiceZ) - fround(rotationZ * twiceY));
    const resultY = fround(valueY + fround(rotationW * twiceY)) + fround(fround(rotationZ * twiceX) - fround(rotationX * twiceZ));
    const resultZ = fround(valueZ + fround(rotationW * twiceZ)) + fround(fround(rotationX * twiceY) - fround(rotationY * twiceX));
    output[offset] = resultX;
    output[offset + 1] = resultY;
    output[offset + 2] = resultZ;
}

export function inverseRotate(output, offset, rotationX, rotationY, rotationZ, rotationW, valueX, valueY, valueZ) {
    const twiceX = fround(2 * fround(fround(rotationZ * valueY) - fround(rotationY * valueZ)));
    const twiceY = fround(2 * fround(fround(rotationX * valueZ) - fround(rotationZ * valueX)));
    const twiceZ = fround(2 * fround(fround(rotationY * valueX) - fround(rotationX * valueY)));
    const resultX = fround(valueX + fround(rotationW * twiceX)) + fround(fround(rotationZ * twiceY) - fround(rotationY * twiceZ));
    const resultY = fround(valueY + fround(rotationW * twiceY)) + fround(fround(rotationX * twiceZ) - fround(rotationZ * twiceX));
    const resultZ = fround(valueZ + fround(rotationW * twiceZ)) + fround(fround(rotationY * twiceX) - fround(rotationX * twiceY));
    output[offset] = resultX;
    output[offset + 1] = resultY;
    output[offset + 2] = resultZ;
}

export function integrate(output, offset, rotationX, rotationY, rotationZ, rotationW, angularVelocityX, angularVelocityY, angularVelocityZ, timeStep) {
    const half = fround(0.5 * timeStep);
    const changeX = fround(fround(fround(angularVelocityX * rotationW) + fround(angularVelocityY * rotationZ)) - fround(angularVelocityZ * rotationY));
    const changeY = fround(fround(fround(angularVelocityY * rotationW) + fround(angularVelocityZ * rotationX)) - fround(angularVelocityX * rotationZ));
    const changeZ = fround(fround(fround(angularVelocityZ * rotationW) + fround(angularVelocityX * rotationY)) - fround(angularVelocityY * rotationX));
    const changeW = fround(fround(fround(angularVelocityX * rotationX) + fround(angularVelocityY * rotationY)) + fround(angularVelocityZ * rotationZ));
    normalize(output, offset,
        fround(rotationX + fround(half * changeX)),
        fround(rotationY + fround(half * changeY)),
        fround(rotationZ + fround(half * changeZ)),
        fround(rotationW - fround(half * changeW)));
}
