// noise3d.js: the mirror of noise3d.bokki — 3D gradient noise (Perlin's improved noise) with an arithmetic lattice hash; double precision.
//
// sample(x, y, z, seed)  one value, about -1.3 … 1.3
// addRow(target, offset, count, startX, stepX, y, z, amplitude, seed)   target[offset + i] += amplitude * sample(startX + i * stepX, y, z, seed)

const PRIME_X = 0x9e3779b1 | 0;
const PRIME_Y = 0x85ebca77 | 0;
const PRIME_Z = 0xc2b2ae3d | 0;
const MIXER = 0x27d4eb2f | 0;

// The gradients are the eight diagonals of a cube, by the low three bits of the hash: ±x ±y ±z.
const signX = new Float64Array([1, -1, 1, -1, 1, -1, 1, -1]);
const signY = new Float64Array([1, 1, -1, -1, 1, 1, -1, -1]);
const signZ = new Float64Array([1, 1, 1, 1, -1, -1, -1, -1]);

function mix(value) {
    let mixed = value ^ (value >>> 15);
    mixed = Math.imul(mixed, MIXER);
    return mixed ^ (mixed >>> 13);
}

function fade(fraction) {
    return fraction * fraction * fraction * (fraction * (fraction * 6 - 15) + 10);
}

function gradient(hash, x, y, z) {
    const direction = hash & 7;
    return signX[direction] * x + (signY[direction] * y + signZ[direction] * z);
}

export function sample(x, y, z, seed) {
    const floorX = Math.floor(x);
    const floorY = Math.floor(y);
    const floorZ = Math.floor(z);
    const fractionX = x - floorX;
    const fractionY = y - floorY;
    const fractionZ = z - floorZ;
    const hashX0 = Math.imul(floorX, PRIME_X);
    const hashX1 = (hashX0 + PRIME_X) | 0;
    const hashY0 = Math.imul(floorY, PRIME_Y);
    const hashY1 = (hashY0 + PRIME_Y) | 0;
    const hashZ0 = Math.imul(floorZ, PRIME_Z) ^ seed;
    const hashZ1 = (Math.imul(floorZ, PRIME_Z) + PRIME_Z) ^ seed;
    const fadeX = fade(fractionX);
    const fadeY = fade(fractionY);
    const fadeZ = fade(fractionZ);
    const near00 = gradient(mix(hashX0 ^ hashY0 ^ hashZ0), fractionX, fractionY, fractionZ);
    const far00 = gradient(mix(hashX1 ^ hashY0 ^ hashZ0), fractionX - 1, fractionY, fractionZ);
    const near10 = gradient(mix(hashX0 ^ hashY1 ^ hashZ0), fractionX, fractionY - 1, fractionZ);
    const far10 = gradient(mix(hashX1 ^ hashY1 ^ hashZ0), fractionX - 1, fractionY - 1, fractionZ);
    const near01 = gradient(mix(hashX0 ^ hashY0 ^ hashZ1), fractionX, fractionY, fractionZ - 1);
    const far01 = gradient(mix(hashX1 ^ hashY0 ^ hashZ1), fractionX - 1, fractionY, fractionZ - 1);
    const near11 = gradient(mix(hashX0 ^ hashY1 ^ hashZ1), fractionX, fractionY - 1, fractionZ - 1);
    const far11 = gradient(mix(hashX1 ^ hashY1 ^ hashZ1), fractionX - 1, fractionY - 1, fractionZ - 1);
    const along00 = near00 + (far00 - near00) * fadeX;
    const along10 = near10 + (far10 - near10) * fadeX;
    const along01 = near01 + (far01 - near01) * fadeX;
    const along11 = near11 + (far11 - near11) * fadeX;
    const lower = along00 + (along10 - along00) * fadeY;
    const upper = along01 + (along11 - along01) * fadeY;
    return lower + (upper - lower) * fadeZ;
}

export function addRow(target, offset, count, startX, stepX, y, z, amplitude, seed) {
    const floorY = Math.floor(y);
    const floorZ = Math.floor(z);
    const fractionY = y - floorY;
    const fractionZ = z - floorZ;
    const fractionY1 = fractionY - 1;
    const fractionZ1 = fractionZ - 1;
    const fadeY = fade(fractionY);
    const fadeZ = fade(fractionZ);
    const hashY0 = Math.imul(floorY, PRIME_Y);
    const hashY1 = (hashY0 + PRIME_Y) | 0;
    const hashZ0 = Math.imul(floorZ, PRIME_Z) ^ seed;
    const hashZ1 = (Math.imul(floorZ, PRIME_Z) + PRIME_Z) ^ seed;
    const corner00 = hashY0 ^ hashZ0;
    const corner10 = hashY1 ^ hashZ0;
    const corner01 = hashY0 ^ hashZ1;
    const corner11 = hashY1 ^ hashZ1;
    for (let index = 0; index < count; index += 1) {
        const x = startX + index * stepX;
        const floorX = Math.floor(x);
        const fractionX = x - floorX;
        const fractionX1 = fractionX - 1;
        const fadeX = fade(fractionX);
        const hashX0 = Math.imul(floorX, PRIME_X);
        const hashX1 = (hashX0 + PRIME_X) | 0;
        const near00 = gradient(mix(hashX0 ^ corner00), fractionX, fractionY, fractionZ);
        const far00 = gradient(mix(hashX1 ^ corner00), fractionX1, fractionY, fractionZ);
        const near10 = gradient(mix(hashX0 ^ corner10), fractionX, fractionY1, fractionZ);
        const far10 = gradient(mix(hashX1 ^ corner10), fractionX1, fractionY1, fractionZ);
        const near01 = gradient(mix(hashX0 ^ corner01), fractionX, fractionY, fractionZ1);
        const far01 = gradient(mix(hashX1 ^ corner01), fractionX1, fractionY, fractionZ1);
        const near11 = gradient(mix(hashX0 ^ corner11), fractionX, fractionY1, fractionZ1);
        const far11 = gradient(mix(hashX1 ^ corner11), fractionX1, fractionY1, fractionZ1);
        const along00 = near00 + (far00 - near00) * fadeX;
        const along10 = near10 + (far10 - near10) * fadeX;
        const along01 = near01 + (far01 - near01) * fadeX;
        const along11 = near11 + (far11 - near11) * fadeX;
        const lower = along00 + (along10 - along00) * fadeY;
        const upper = along01 + (along11 - along01) * fadeY;
        target[offset + index] += amplitude * (lower + (upper - lower) * fadeZ);
    }
}
