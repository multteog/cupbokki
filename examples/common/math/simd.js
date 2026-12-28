// simd.js: the mirror of simd.bokki — whole-array f32 kernels over Float32Array; JavaScript has no SIMD, so these are plain loops
// written in the same order of operations, which makes every result the same bit for bit. Scalar arguments are rounded to f32 on entry.
const fround = Math.fround;

export function fill(target, value, count) {
    target.fill(value, 0, count);
}

export function copy(target, source, count) {
    target.set(source.subarray(0, count));
}

export function add(target, left, right, count) {
    for (let index = 0; index < count; index += 1) {
        target[index] = left[index] + right[index];
    }
}

export function subtract(target, left, right, count) {
    for (let index = 0; index < count; index += 1) {
        target[index] = left[index] - right[index];
    }
}

export function multiply(target, left, right, count) {
    for (let index = 0; index < count; index += 1) {
        target[index] = left[index] * right[index];
    }
}

export function scale(target, source, factor, count) {
    factor = fround(factor);
    for (let index = 0; index < count; index += 1) {
        target[index] = source[index] * factor;
    }
}

export function addScaled(target, source, factor, count) {
    factor = fround(factor);
    for (let index = 0; index < count; index += 1) {
        target[index] = target[index] + fround(source[index] * factor);
    }
}

export function multiplyAdd(target, left, right, count) {
    for (let index = 0; index < count; index += 1) {
        target[index] = target[index] + fround(left[index] * right[index]);
    }
}

export function clamp(target, source, low, high, count) {
    low = fround(low);
    high = fround(high);
    for (let index = 0; index < count; index += 1) {
        target[index] = Math.min(Math.max(source[index], low), high);
    }
}

export function sum(source, count) {
    let first = 0;
    let second = 0;
    let third = 0;
    let fourth = 0;
    const vectorEnd = count & ~3;
    let index = 0;
    for (; index < vectorEnd; index += 4) {
        first = fround(first + source[index]);
        second = fround(second + source[index + 1]);
        third = fround(third + source[index + 2]);
        fourth = fround(fourth + source[index + 3]);
    }
    let total = fround(fround(first + second) + fround(third + fourth));
    for (; index < count; index += 1) {
        total = fround(total + source[index]);
    }
    return total;
}

export function dot(left, right, count) {
    let first = 0;
    let second = 0;
    let third = 0;
    let fourth = 0;
    const vectorEnd = count & ~3;
    let index = 0;
    for (; index < vectorEnd; index += 4) {
        first = fround(first + fround(left[index] * right[index]));
        second = fround(second + fround(left[index + 1] * right[index + 1]));
        third = fround(third + fround(left[index + 2] * right[index + 2]));
        fourth = fround(fourth + fround(left[index + 3] * right[index + 3]));
    }
    let total = fround(fround(first + second) + fround(third + fourth));
    for (; index < count; index += 1) {
        total = fround(total + fround(left[index] * right[index]));
    }
    return total;
}

export function sumOfSquares(source, count) {
    return dot(source, source, count);
}

export function minimumOf(source, count) {
    let lowest = Infinity;
    for (let index = 0; index < count; index += 1) {
        lowest = Math.min(lowest, source[index]);
    }
    return lowest;
}

export function maximumOf(source, count) {
    let highest = -Infinity;
    for (let index = 0; index < count; index += 1) {
        highest = Math.max(highest, source[index]);
    }
    return highest;
}

export function countBelow(source, limit, count) {
    limit = fround(limit);
    let found = 0;
    for (let index = 0; index < count; index += 1) {
        if (source[index] < limit) {
            found += 1;
        }
    }
    return found;
}

export function squaredDistances2(target, sourceX, sourceY, pointX, pointY, count) {
    pointX = fround(pointX);
    pointY = fround(pointY);
    for (let index = 0; index < count; index += 1) {
        const differenceX = fround(sourceX[index] - pointX);
        const differenceY = fround(sourceY[index] - pointY);
        target[index] = fround(differenceX * differenceX) + fround(differenceY * differenceY);
    }
}

export function squaredDistances3(target, sourceX, sourceY, sourceZ, pointX, pointY, pointZ, count) {
    pointX = fround(pointX);
    pointY = fround(pointY);
    pointZ = fround(pointZ);
    for (let index = 0; index < count; index += 1) {
        const differenceX = fround(sourceX[index] - pointX);
        const differenceY = fround(sourceY[index] - pointY);
        const differenceZ = fround(sourceZ[index] - pointZ);
        target[index] = fround(fround(differenceX * differenceX) + fround(differenceY * differenceY)) + fround(differenceZ * differenceZ);
    }
}

export function lengths2(target, sourceX, sourceY, count) {
    for (let index = 0; index < count; index += 1) {
        const valueX = sourceX[index];
        const valueY = sourceY[index];
        target[index] = Math.sqrt(fround(fround(valueX * valueX) + fround(valueY * valueY)));
    }
}

export function lengths3(target, sourceX, sourceY, sourceZ, count) {
    for (let index = 0; index < count; index += 1) {
        const valueX = sourceX[index];
        const valueY = sourceY[index];
        const valueZ = sourceZ[index];
        target[index] = Math.sqrt(fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ)));
    }
}

export function normalize2(valuesX, valuesY, count) {
    for (let index = 0; index < count; index += 1) {
        const valueX = valuesX[index];
        const valueY = valuesY[index];
        const magnitude = fround(Math.sqrt(fround(fround(valueX * valueX) + fround(valueY * valueY))));
        const inverse = magnitude > 0 ? fround(1 / magnitude) : 0;
        valuesX[index] = valueX * inverse;
        valuesY[index] = valueY * inverse;
    }
}

export function normalize3(valuesX, valuesY, valuesZ, count) {
    for (let index = 0; index < count; index += 1) {
        const valueX = valuesX[index];
        const valueY = valuesY[index];
        const valueZ = valuesZ[index];
        const magnitude = fround(Math.sqrt(fround(fround(fround(valueX * valueX) + fround(valueY * valueY)) + fround(valueZ * valueZ))));
        const inverse = magnitude > 0 ? fround(1 / magnitude) : 0;
        valuesX[index] = valueX * inverse;
        valuesY[index] = valueY * inverse;
        valuesZ[index] = valueZ * inverse;
    }
}

export function integrate(positions, velocities, accelerations, timeStep, count) {
    timeStep = fround(timeStep);
    for (let index = 0; index < count; index += 1) {
        const velocity = fround(velocities[index] + fround(accelerations[index] * timeStep));
        velocities[index] = velocity;
        positions[index] = positions[index] + fround(velocity * timeStep);
    }
}
