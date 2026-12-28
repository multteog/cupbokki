// bitset.js: the mirror of bitset.bokki; words is a Uint32Array of wordCount(bitCount) elements.

export function wordCount(bitCount) {
    return (bitCount + 31) >>> 5;
}

export function clearAll(words, bitCount) {
    words.fill(0, 0, (bitCount + 31) >>> 5);
}

export function setAll(words, bitCount) {
    const fullWords = bitCount >>> 5;
    words.fill(0xFFFFFFFF, 0, fullWords);
    const rest = bitCount & 31;
    if (rest !== 0) {
        words[fullWords] = (1 << rest) - 1;
    }
}

export function set(words, index) {
    words[index >>> 5] |= 1 << (index & 31);
}

export function clear(words, index) {
    words[index >>> 5] &= ~(1 << (index & 31));
}

export function toggle(words, index) {
    words[index >>> 5] ^= 1 << (index & 31);
}

export function test(words, index) {
    return (words[index >>> 5] >>> (index & 31)) & 1;
}

export function countOnes(words, bitCount) {
    const last = (bitCount + 31) >>> 5;
    let total = 0;
    for (let index = 0; index < last; index += 1) {
        let word = words[index];
        word = word - ((word >>> 1) & 0x55555555);
        word = (word & 0x33333333) + ((word >>> 2) & 0x33333333);
        total += Math.imul((word + (word >>> 4)) & 0x0F0F0F0F, 0x01010101) >>> 24;
    }
    return total;
}

export function findNextSet(words, bitCount, from) {
    if (from >= bitCount) {
        return bitCount;
    }
    const last = (bitCount + 31) >>> 5;
    let wordIndex = from >>> 5;
    let word = words[wordIndex] & (0xFFFFFFFF << (from & 31));
    while (word === 0) {
        wordIndex += 1;
        if (wordIndex >= last) {
            return bitCount;
        }
        word = words[wordIndex];
    }
    return (wordIndex << 5) + (31 - Math.clz32(word & -word));
}

export function unionInto(target, source, bitCount) {
    const last = (bitCount + 31) >>> 5;
    for (let index = 0; index < last; index += 1) {
        target[index] |= source[index];
    }
}

export function intersectInto(target, source, bitCount) {
    const last = (bitCount + 31) >>> 5;
    for (let index = 0; index < last; index += 1) {
        target[index] &= source[index];
    }
}
