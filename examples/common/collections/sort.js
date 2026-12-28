// sort.js: the mirror of sort.bokki; keys are a Uint32Array or Float32Array, values and the scratch arrays a Uint32Array.
// radixSortFloat takes the keys as a Uint32Array view of the bits of the f32 keys (same buffer and offset as the Float32Array).

const SMALL_RANGE = 16;
const histogram = new Uint32Array(1024);
const pending = new Uint32Array(64);

export function radixSort(keys, values, scratchKeys, scratchValues, count) {
    histogram.fill(0);
    for (let index = 0; index < count; index += 1) {
        const key = keys[index];
        histogram[key & 255] += 1;
        histogram[256 + ((key >>> 8) & 255)] += 1;
        histogram[512 + ((key >>> 16) & 255)] += 1;
        histogram[768 + (key >>> 24)] += 1;
    }
    let total0 = 0;
    let total1 = 0;
    let total2 = 0;
    let total3 = 0;
    for (let index = 0; index < 256; index += 1) {
        let held = histogram[index];
        histogram[index] = total0;
        total0 += held;
        held = histogram[256 + index];
        histogram[256 + index] = total1;
        total1 += held;
        held = histogram[512 + index];
        histogram[512 + index] = total2;
        total2 += held;
        held = histogram[768 + index];
        histogram[768 + index] = total3;
        total3 += held;
    }
    scatter(keys, values, scratchKeys, scratchValues, count, 0, 0);
    scatter(scratchKeys, scratchValues, keys, values, count, 256, 8);
    scatter(keys, values, scratchKeys, scratchValues, count, 512, 16);
    scatter(scratchKeys, scratchValues, keys, values, count, 768, 24);
}

function scatter(fromKeys, fromValues, toKeys, toValues, count, offsets, shift) {
    for (let index = 0; index < count; index += 1) {
        const key = fromKeys[index];
        const offset = offsets + ((key >>> shift) & 255);
        const place = histogram[offset];
        histogram[offset] = place + 1;
        toKeys[place] = key;
        toValues[place] = fromValues[index];
    }
}

export function radixSortFloat(keyBits, values, scratchKeys, scratchValues, count) {
    for (let index = 0; index < count; index += 1) {
        const pattern = keyBits[index];
        keyBits[index] = pattern ^ ((pattern >> 31) | 0x80000000);
    }
    radixSort(keyBits, values, scratchKeys, scratchValues, count);
    for (let index = 0; index < count; index += 1) {
        const ordered = keyBits[index];
        keyBits[index] = ordered ^ (((ordered >>> 31) - 1) | 0x80000000);
    }
}

export function insertionSortUnsigned(keys, values, count) {
    for (let index = 1; index < count; index += 1) {
        const key = keys[index];
        const value = values[index];
        let hole = index;
        while (hole > 0) {
            const before = keys[hole - 1];
            if (before <= key) {
                break;
            }
            keys[hole] = before;
            values[hole] = values[hole - 1];
            hole -= 1;
        }
        keys[hole] = key;
        values[hole] = value;
    }
}

export function insertionSortFloat(keys, values, count) {
    insertionSortRange(keys, values, 0, count);
}

// Sorts the elements from first up to, not including, end.
function insertionSortRange(keys, values, first, end) {
    for (let index = first + 1; index < end; index += 1) {
        const key = keys[index];
        const value = values[index];
        let hole = index;
        while (hole > first) {
            const before = keys[hole - 1];
            if (before <= key) {
                break;
            }
            keys[hole] = before;
            values[hole] = values[hole - 1];
            hole -= 1;
        }
        keys[hole] = key;
        values[hole] = value;
    }
}

function exchange(keys, values, left, right) {
    const key = keys[left];
    keys[left] = keys[right];
    keys[right] = key;
    const value = values[left];
    values[left] = values[right];
    values[right] = value;
}

export function quickSortFloat(keys, values, count) {
    if (count < 2) {
        return;
    }
    let depth = 0;
    let low = 0;
    let high = count - 1;
    while (true) {
        if (high - low < SMALL_RANGE) {
            insertionSortRange(keys, values, low, high + 1);
            if (depth === 0) {
                break;
            }
            depth -= 2;
            low = pending[depth];
            high = pending[depth + 1];
            continue;
        }
        const middle = low + ((high - low) >>> 1);
        if (keys[middle] < keys[low]) {
            exchange(keys, values, middle, low);
        }
        if (keys[high] < keys[low]) {
            exchange(keys, values, high, low);
        }
        if (keys[high] < keys[middle]) {
            exchange(keys, values, high, middle);
        }
        const pivot = keys[middle];
        let left = low;
        let right = high;
        while (true) {
            while (keys[left] < pivot) {
                left += 1;
            }
            while (keys[right] > pivot) {
                right -= 1;
            }
            if (left >= right) {
                break;
            }
            exchange(keys, values, left, right);
            left += 1;
            right -= 1;
        }
        if (right - low < high - right) {
            pending[depth] = right + 1;
            pending[depth + 1] = high;
            high = right;
        } else {
            pending[depth] = low;
            pending[depth + 1] = right;
            low = right + 1;
        }
        depth += 2;
    }
}
