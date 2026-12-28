// shared.js: input generators and f64 reference helpers that the geometry tests have in common.
import { Inputs } from "../support.js";

const SPECIAL_VALUES = [0, -0, 1, -1, 0.5, 2, -3, Infinity, -Infinity, NaN, 1e-20, -1e-20, 3.4028234663852886e38].map(Math.fround);

// Small whole numbers, so that parallel lines, touching boxes and points on borders come up all the time.
export class LatticeInputs extends Inputs {
    real() {
        return this.below(7) - 3;
    }
}

// Zeros of both signs, infinities, NaN and extremes mixed with ordinary numbers.
export class SpecialInputs extends Inputs {
    real(low, high) {
        if (this.below(3) === 0) {
            return super.real(low, high);
        }
        return SPECIAL_VALUES[this.below(SPECIAL_VALUES.length)];
    }
}

export function dot3(left, right) {
    return left[0] * right[0] + left[1] * right[1] + left[2] * right[2];
}

export function subtract3(left, right) {
    return [left[0] - right[0], left[1] - right[1], left[2] - right[2]];
}

export function cross3(left, right) {
    return [left[1] * right[2] - left[2] * right[1], left[2] * right[0] - left[0] * right[2], left[0] * right[1] - left[1] * right[0]];
}

export function reals(inputs, count, low, high) {
    const values = [];
    for (let index = 0; index < count; index += 1) {
        values.push(inputs.real(low, high));
    }
    return values;
}
