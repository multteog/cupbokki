// random.js: xoshiro128** — the mirror of random.bokki; the generator is a Uint32Array of four elements and gives the same sequence.
const fround = Math.fround;
const FLOAT_STEP = fround(0.000000059604645);

export const GENERATOR_BYTES = 16;

export function createGenerator(seedValue) {
    const generator = new Uint32Array(4);
    seed(generator, seedValue);
    return generator;
}

function mix(value) {
    let mixed = Math.imul(value ^ (value >>> 16), 0x85EBCA6B);
    mixed = Math.imul(mixed ^ (mixed >>> 13), 0xC2B2AE35);
    return mixed ^ (mixed >>> 16);
}

export function seed(generator, seedValue) {
    generator[0] = mix((seedValue + 0x9E3779B9) | 0);
    generator[1] = mix((seedValue + 0x3C6EF372) | 0);
    generator[2] = mix((seedValue + 0xDAA66D2B) | 0);
    generator[3] = mix((seedValue + 0x78DDE6E4) | 0) | 1;
}

export function nextUnsigned(generator) {
    const second = generator[1];
    const rotated = Math.imul(second, 5);
    const result = Math.imul((rotated << 7) | (rotated >>> 25), 9) >>> 0;
    const third = generator[2] ^ generator[0];
    const fourth = generator[3] ^ second;
    generator[1] = second ^ third;
    generator[0] ^= fourth;
    generator[2] = third ^ (second << 9);
    generator[3] = (fourth << 11) | (fourth >>> 21);
    return result;
}

export function below(generator, limit) {
    return nextUnsigned(generator) % limit;
}

export function nextFloat(generator) {
    return fround((nextUnsigned(generator) >>> 8) * FLOAT_STEP);
}

export function signedUnit(generator) {
    return fround(fround(nextFloat(generator) * 2) - 1);
}

export function range(generator, low, high) {
    return fround(low + fround(fround(high - low) * nextFloat(generator)));
}

export function pointInCircle(output, offset, generator) {
    let x = 0;
    let y = 0;
    while (true) {
        x = signedUnit(generator);
        y = signedUnit(generator);
        if (fround(fround(x * x) + fround(y * y)) <= 1) {
            break;
        }
    }
    output[offset] = x;
    output[offset + 1] = y;
}

export function direction2(output, offset, generator) {
    let x = 0;
    let y = 0;
    let squared = 0;
    while (true) {
        x = signedUnit(generator);
        y = signedUnit(generator);
        squared = fround(fround(x * x) + fround(y * y));
        if (squared <= 1 && squared > 0.00009999999747378752) {
            break;
        }
    }
    const inverse = fround(1 / fround(Math.sqrt(squared)));
    output[offset] = x * inverse;
    output[offset + 1] = y * inverse;
}

export function pointInSphere(output, offset, generator) {
    let x = 0;
    let y = 0;
    let z = 0;
    while (true) {
        x = signedUnit(generator);
        y = signedUnit(generator);
        z = signedUnit(generator);
        if (fround(fround(fround(x * x) + fround(y * y)) + fround(z * z)) <= 1) {
            break;
        }
    }
    output[offset] = x;
    output[offset + 1] = y;
    output[offset + 2] = z;
}

export function direction3(output, offset, generator) {
    let x = 0;
    let y = 0;
    let z = 0;
    let squared = 0;
    while (true) {
        x = signedUnit(generator);
        y = signedUnit(generator);
        z = signedUnit(generator);
        squared = fround(fround(fround(x * x) + fround(y * y)) + fround(z * z));
        if (squared <= 1 && squared > 0.00009999999747378752) {
            break;
        }
    }
    const inverse = fround(1 / fround(Math.sqrt(squared)));
    output[offset] = x * inverse;
    output[offset + 1] = y * inverse;
    output[offset + 2] = z * inverse;
}

export function fillFloats(generator, target, count, low, high) {
    const width = fround(high - low);
    for (let index = 0; index < count; index += 1) {
        target[index] = low + fround(width * nextFloat(generator));
    }
}

export function fillUnsigned(generator, target, count) {
    for (let index = 0; index < count; index += 1) {
        target[index] = nextUnsigned(generator);
    }
}
