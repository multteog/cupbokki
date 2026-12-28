// scalar.js: small f32 and integer helpers; the mirror of scalar.bokki, bit for bit when the arguments are f32 values.
const fround = Math.fround;

export const PI = fround(3.1415927);
export const TWO_PI = fround(6.2831855);
export const HALF_PI = fround(1.5707964);
export const INVERSE_TWO_PI = fround(0.15915494);
export const DEGREES_TO_RADIANS = fround(0.017453292);
export const RADIANS_TO_DEGREES = fround(57.29578);
export const EPSILON = fround(0.000001);
export const LARGEST = fround(3.4028235e38);
export const INFINITY = Infinity;

export function clamp(value, low, high) {
    return Math.min(Math.max(value, low), high);
}

export function saturate(value) {
    return Math.min(Math.max(value, 0), 1);
}

export function lerp(from, to, ratio) {
    return fround(from + fround(fround(to - from) * ratio));
}

export function inverseLerp(from, to, value) {
    return fround(fround(value - from) / fround(to - from));
}

export function remap(value, fromLow, fromHigh, toLow, toHigh) {
    const ratio = fround(fround(value - fromLow) / fround(fromHigh - fromLow));
    return fround(toLow + fround(fround(toHigh - toLow) * ratio));
}

export function smoothstep(low, high, value) {
    const ratio = saturate(fround(fround(value - low) / fround(high - low)));
    return fround(fround(ratio * ratio) * fround(3 - fround(2 * ratio)));
}

export function sign(value) {
    if (value > 0) {
        return 1;
    }
    if (value < 0) {
        return -1;
    }
    return 0;
}

export function square(value) {
    return fround(value * value);
}

export function inverseSquareRoot(value) {
    return fround(1 / fround(Math.sqrt(value)));
}

export function fraction(value) {
    return fround(value - Math.floor(value));
}

export function modulo(value, divisor) {
    return fround(value - fround(divisor * Math.floor(fround(value / divisor))));
}

export function wrapAngle(angle) {
    return fround(angle - fround(TWO_PI * Math.floor(fround(fround(angle + PI) * INVERSE_TWO_PI))));
}

export function moveToward(current, target, maximumStep) {
    const difference = fround(target - current);
    if (Math.abs(difference) <= maximumStep) {
        return target;
    }
    const step = Math.abs(maximumStep);
    return fround(current + (difference < 0 || Object.is(difference, -0) ? -step : step));
}

export function approximatelyEqual(left, right, tolerance) {
    return Math.abs(fround(left - right)) <= tolerance ? 1 : 0;
}

export function toRadians(degrees) {
    return fround(degrees * DEGREES_TO_RADIANS);
}

export function toDegrees(radians) {
    return fround(radians * RADIANS_TO_DEGREES);
}

export function minimumUnsigned(left, right) {
    return left < right ? left : right;
}

export function maximumUnsigned(left, right) {
    return left > right ? left : right;
}

export function clampUnsigned(value, low, high) {
    return value < low ? low : value > high ? high : value;
}

export function minimumSigned(left, right) {
    return left < right ? left : right;
}

export function maximumSigned(left, right) {
    return left > right ? left : right;
}

export function clampSigned(value, low, high) {
    return value < low ? low : value > high ? high : value;
}

export function absoluteSigned(value) {
    const mask = value >> 31;
    return ((value ^ mask) - mask) | 0;
}

export function isPowerOfTwo(value) {
    return value !== 0 && (value & (value - 1)) === 0 ? 1 : 0;
}

export function nextPowerOfTwo(value) {
    if (value <= 1) {
        return 1;
    }
    return (1 << (32 - Math.clz32(value - 1))) >>> 0;
}

export function alignUp(value, alignment) {
    return ((value + alignment - 1) & ~(alignment - 1)) >>> 0;
}
