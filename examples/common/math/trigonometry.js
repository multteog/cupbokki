// trigonometry.js: the mirror of trigonometry.bokki; a line by line port of the f64 polynomials of the standard
// math.bokki, so every function returns the same bits as the WebAssembly one for every f32 argument.
const fround = Math.fround;

const LARGEST_FINITE = 3.4028234663852886e38;
const TWO_POWER_MINUS_64 = 5.4210108624275222e-20;
const PI = 3.1415926535897931;
const PI_OVER_2 = 1.5707963267948966;
const PI_OVER_4 = 7.8539816339744828e-1;
const TWO_OVER_PI = 6.3661977236758138e-1;
const MEDIUM_ARGUMENT_LIMIT = 1.647099e6;
const PI_OVER_2_FIRST = 1.5707963267341256;
const PI_OVER_2_FIRST_TAIL = 6.0771005065061922e-11;
const TANGENT_OF_PI_OVER_8 = 4.1421356237309503e-1;
const TANGENT_OF_3_PI_OVER_8 = 2.4142135623730949;

const SINE_0 = -1.6666666666663507e-1;
const SINE_1 = 8.3333333308378034e-3;
const SINE_2 = -1.9841266685730635e-4;
const SINE_3 = 2.7555921930501319e-6;
const SINE_4 = -2.4799330661612361e-8;

const COSINE_0 = -4.9999999999959016e-1;
const COSINE_1 = 4.1666666634282486e-2;
const COSINE_2 = -1.3888884792563401e-3;
const COSINE_3 = 2.4799772932402087e-5;
const COSINE_4 = -2.7228978057892405e-7;

const ARCTANGENT_0 = -3.333333333143475e-1;
const ARCTANGENT_1 = 1.999999891439741e-1;
const ARCTANGENT_2 = -1.4285612288525043e-1;
const ARCTANGENT_3 = 1.1107488939626638e-1;
const ARCTANGENT_4 = -9.0289065019335105e-2;
const ARCTANGENT_5 = 7.134888129300343e-2;
const ARCTANGENT_6 = -4.0423018719291465e-2;

const ARCSINE_0 = 1.6666666665495072e-1;
const ARCSINE_1 = 7.5000005988306875e-2;
const ARCSINE_2 = 4.4642358484621614e-2;
const ARCSINE_3 = 3.0397634126586581e-2;
const ARCSINE_4 = 2.2132443743544172e-2;
const ARCSINE_5 = 1.9306259870973008e-2;
const ARCSINE_6 = 5.4431885946542025e-3;
const ARCSINE_7 = 2.9305235249921679e-2;

// The binary digits of 2/pi after 64 zero bits; used only above MEDIUM_ARGUMENT_LIMIT, where 64-bit integers are needed.
const TWO_OVER_PI_DIGITS = [0x0000000000000000n, 0xA2F9836E4E441529n, 0xFC2757D1F534DDC0n, 0xDB6295993C439041n, 0xFE5163ABDEBBC561n];
const MASK_64 = 0xFFFFFFFFFFFFFFFFn;
const bitsView = new DataView(new ArrayBuffer(8));

// The remainder of the last reduction; the quadrant is the return value of reduce.
let reducedRemainder = 0;

// Rounds to the nearest integer, a tie to the even one, as f64.nearest does.
function nearest(value) {
    const rounded = Math.round(value);
    if (rounded - value === 0.5 && rounded % 2 !== 0) {
        return rounded - 1;
    }
    return rounded;
}

function reduceLarge(x) {
    bitsView.setFloat64(0, x);
    const bits = bitsView.getBigUint64(0) & 0x7FFFFFFFFFFFFFFFn;
    const significand = ((bits & 0x000FFFFFFFFFFFFFn) | 0x0010000000000000n) >> 29n;
    const firstDigit = Number(bits >> 52n) - 984;
    const digitIndex = firstDigit >>> 6;
    const shift = BigInt(firstDigit & 63);
    let upper = TWO_OVER_PI_DIGITS[digitIndex];
    let lower = TWO_OVER_PI_DIGITS[digitIndex + 1];
    if (shift !== 0n) {
        const opposite = 64n - shift;
        upper = ((upper << shift) | (lower >> opposite)) & MASK_64;
        lower = ((lower << shift) | (TWO_OVER_PI_DIGITS[digitIndex + 2] >> opposite)) & MASK_64;
    }
    const partLow = (significand * (lower & 0xFFFFFFFFn)) & MASK_64;
    const partHigh = (significand * (lower >> 32n)) & MASK_64;
    const productLower = (partLow + (partHigh << 32n)) & MASK_64;
    let productUpper = (significand * upper + (partHigh >> 32n)) & MASK_64;
    if (productLower < partLow) {
        productUpper = (productUpper + 1n) & MASK_64;
    }
    const fractionUpper = ((productUpper << 2n) | (productLower >> 62n)) & MASK_64;
    const fractionLower = (productLower << 2n) & MASK_64;
    const quadrant = Number(productUpper >> 62n) + Number(fractionUpper >> 63n);
    const fraction = (Number(BigInt.asIntN(64, fractionUpper)) + Number(fractionLower) * TWO_POWER_MINUS_64) * TWO_POWER_MINUS_64;
    const remainder = fraction * PI_OVER_2;
    if (x < 0) {
        reducedRemainder = -remainder;
        return (0 - quadrant) & 3;
    }
    reducedRemainder = remainder;
    return quadrant & 3;
}

// Returns the quadrant (0 to 3) and leaves the remainder in reducedRemainder.
function reduce(x) {
    if (Math.abs(x) < MEDIUM_ARGUMENT_LIMIT) {
        const count = nearest(x * TWO_OVER_PI);
        reducedRemainder = (x - count * PI_OVER_2_FIRST) - count * PI_OVER_2_FIRST_TAIL;
        return count & 3;
    }
    return reduceLarge(x);
}

function sineKernel(x) {
    const square = x * x;
    return x * (1 + square * (SINE_0 + square * (SINE_1 + square * (SINE_2 + square * (SINE_3 + square * SINE_4)))));
}

function cosineKernel(x) {
    const square = x * x;
    return 1 + square * (COSINE_0 + square * (COSINE_1 + square * (COSINE_2 + square * (COSINE_3 + square * COSINE_4))));
}

export function sin(angle) {
    const magnitude = Math.abs(angle);
    if (magnitude <= PI_OVER_4) {
        return fround(sineKernel(angle));
    }
    if (!(magnitude <= LARGEST_FINITE)) {
        return NaN;
    }
    const quadrant = reduce(angle);
    let result = (quadrant & 1) === 0 ? sineKernel(reducedRemainder) : cosineKernel(reducedRemainder);
    if (quadrant >= 2) {
        result = -result;
    }
    return fround(result);
}

export function cos(angle) {
    const magnitude = Math.abs(angle);
    if (magnitude <= PI_OVER_4) {
        return fround(cosineKernel(angle));
    }
    if (!(magnitude <= LARGEST_FINITE)) {
        return NaN;
    }
    const quadrant = reduce(angle);
    let result = (quadrant & 1) === 0 ? cosineKernel(reducedRemainder) : sineKernel(reducedRemainder);
    if (quadrant === 1 || quadrant === 2) {
        result = -result;
    }
    return fround(result);
}

export function tan(angle) {
    const magnitude = Math.abs(angle);
    if (magnitude <= PI_OVER_4) {
        return fround(sineKernel(angle) / cosineKernel(angle));
    }
    if (!(magnitude <= LARGEST_FINITE)) {
        return NaN;
    }
    const quadrant = reduce(angle);
    if ((quadrant & 1) === 0) {
        return fround(sineKernel(reducedRemainder) / cosineKernel(reducedRemainder));
    }
    return fround(-cosineKernel(reducedRemainder) / sineKernel(reducedRemainder));
}

function arcsineKernel(x) {
    const square = x * x;
    return x * (1 + square * (ARCSINE_0 + square * (ARCSINE_1 + square * (ARCSINE_2 + square * (ARCSINE_3 + square * (ARCSINE_4 + square * (ARCSINE_5 + square * (ARCSINE_6 + square * ARCSINE_7))))))));
}

function copySign(magnitude, signSource) {
    const size = Math.abs(magnitude);
    return signSource < 0 || Object.is(signSource, -0) ? -size : size;
}

export function asin(value) {
    const magnitude = Math.abs(value);
    if (magnitude <= 0.5) {
        return fround(arcsineKernel(value));
    }
    if (!(magnitude <= 1)) {
        return NaN;
    }
    const result = PI_OVER_2 - 2 * arcsineKernel(Math.sqrt((1 - magnitude) * 0.5));
    return fround(copySign(result, value));
}

export function acos(value) {
    const magnitude = Math.abs(value);
    if (magnitude <= 0.5) {
        return fround(PI_OVER_2 - arcsineKernel(value));
    }
    if (!(magnitude <= 1)) {
        return NaN;
    }
    const halfAngle = arcsineKernel(Math.sqrt((1 - magnitude) * 0.5));
    if (value < 0) {
        return fround(PI - 2 * halfAngle);
    }
    return fround(2 * halfAngle);
}

function arctangentOfMagnitude(magnitude) {
    let reference = 0;
    let argument = magnitude;
    if (magnitude > TANGENT_OF_PI_OVER_8) {
        if (magnitude < TANGENT_OF_3_PI_OVER_8) {
            reference = PI_OVER_4;
            argument = (magnitude - 1) / (magnitude + 1);
        } else {
            reference = PI_OVER_2;
            argument = -1 / magnitude;
        }
    }
    const square = argument * argument;
    const series = ARCTANGENT_0 + square * (ARCTANGENT_1 + square * (ARCTANGENT_2 + square * (ARCTANGENT_3 + square * (ARCTANGENT_4 + square * (ARCTANGENT_5 + square * ARCTANGENT_6)))));
    return reference + argument * (1 + square * series);
}

export function atan(value) {
    return fround(copySign(arctangentOfMagnitude(Math.abs(value)), value));
}

export function atan2(y, x) {
    if (x !== x || y !== y) {
        return NaN;
    }
    const magnitudeX = Math.abs(x);
    const magnitudeY = Math.abs(y);
    const isNegativeX = x < 0 || Object.is(x, -0);
    let angle = 0;
    if (magnitudeX === Infinity && magnitudeY === Infinity) {
        angle = PI_OVER_4;
    } else if (magnitudeY !== 0) {
        angle = arctangentOfMagnitude(magnitudeY / magnitudeX);
    }
    if (isNegativeX) {
        angle = PI - angle;
    }
    return fround(copySign(angle, y));
}

export function fromAngle(output, offset, angle) {
    output[offset] = cos(angle);
    output[offset + 1] = sin(angle);
}

export function toAngle(cosine, sine) {
    return atan2(sine, cosine);
}

export function combine(output, offset, firstCosine, firstSine, secondCosine, secondSine) {
    const cosine = fround(firstCosine * secondCosine) - fround(firstSine * secondSine);
    const sine = fround(firstSine * secondCosine) + fround(firstCosine * secondSine);
    output[offset] = cosine;
    output[offset + 1] = sine;
}
