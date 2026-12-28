// sort.test.js: sort.bokki against sort.js bit for bit (keys and values), and against Array.prototype.sort.
import { Inputs, instantiate, reserve } from "../support.js";
import * as sort from "../../collections/sort.js";

const BASE = 1 << 20;
const MAXIMUM = 20000;
const KEYS = BASE;
const VALUES = KEYS + MAXIMUM * 4;
const SCRATCH_KEYS = VALUES + MAXIMUM * 4;
const SCRATCH_VALUES = SCRATCH_KEYS + MAXIMUM * 4;

function isAscending(keys) {
    for (let index = 1; index < keys.length; index += 1) {
        if (keys[index - 1] > keys[index]) {
            return false;
        }
    }
    return true;
}

// A stable sort leaves the values of equal keys in ascending order when the values start as 0, 1, 2 …
function isStable(keys, values) {
    for (let index = 1; index < keys.length; index += 1) {
        if (keys[index - 1] === keys[index] && values[index - 1] > values[index]) {
            return false;
        }
    }
    return true;
}

export default function run(suite) {
    const wasm = instantiate("collections/sort.bokki");
    reserve(wasm.memory, SCRATCH_VALUES + MAXIMUM * 4);
    const buffer = wasm.memory.buffer;
    const inputs = new Inputs(14);
    const scratchKeys = new Uint32Array(MAXIMUM);
    const scratchValues = new Uint32Array(MAXIMUM);

    for (const count of [0, 1, 2, 3, 15, 16, 17, 33, 100, 1000, MAXIMUM]) {
        for (const keyLimit of [0, 7, 1000]) {
            const memoryKeys = new Uint32Array(buffer, KEYS, count);
            const memoryFloats = new Float32Array(buffer, KEYS, count);
            const memoryValues = new Uint32Array(buffer, VALUES, count);
            const keys = new Uint32Array(count);
            const floats = new Float32Array(keys.buffer);
            const values = new Uint32Array(count);
            const startKeys = new Uint32Array(count);
            const fill = (asFloats) => {
                for (let index = 0; index < count; index += 1) {
                    if (asFloats) {
                        floats[index] = keyLimit === 0 ? inputs.real(-1000, 1000) : inputs.below(keyLimit) - (keyLimit >> 1);
                    } else {
                        keys[index] = keyLimit === 0 ? inputs.unsigned() : inputs.below(keyLimit);
                    }
                    values[index] = index;
                }
                startKeys.set(keys);
                memoryKeys.set(keys);
                memoryValues.set(values);
            };
            const permutes = (label) => {
                let matches = true;
                for (let index = 0; index < count; index += 1) {
                    matches = matches && startKeys[memoryValues[index]] === memoryKeys[index];
                }
                suite.truthy(matches, `${label} keeps pairs together`);
            };

            fill(false);
            wasm.radixSort(KEYS, VALUES, SCRATCH_KEYS, SCRATCH_VALUES, count);
            sort.radixSort(keys, values, scratchKeys, scratchValues, count);
            suite.exactList(memoryKeys, keys, "radixSort keys");
            suite.exactList(memoryValues, values, "radixSort values");
            suite.truthy(isAscending(memoryKeys) && isStable(memoryKeys, memoryValues), "radixSort ascending and stable");
            permutes("radixSort");

            fill(true);
            if (count > 4 && keyLimit === 0) {
                floats.set([-0, 0, Infinity, -Infinity], 0);
                startKeys.set(keys);
                memoryKeys.set(keys);
            }
            wasm.radixSortFloat(KEYS, VALUES, SCRATCH_KEYS, SCRATCH_VALUES, count);
            sort.radixSortFloat(keys, values, scratchKeys, scratchValues, count);
            suite.exactList(memoryKeys, keys, "radixSortFloat keys");
            suite.exactList(memoryValues, values, "radixSortFloat values");
            suite.truthy(isAscending(memoryFloats) && isStable(memoryFloats, memoryValues), "radixSortFloat ascending and stable");
            suite.exactList(memoryFloats, Float32Array.from(new Float32Array(startKeys.buffer)).sort(), "radixSortFloat reference");
            permutes("radixSortFloat");

            fill(true);
            wasm.quickSortFloat(KEYS, VALUES, count);
            sort.quickSortFloat(floats, values, count);
            suite.exactList(memoryKeys, keys, "quickSortFloat keys");
            suite.exactList(memoryValues, values, "quickSortFloat values");
            suite.truthy(isAscending(memoryFloats), "quickSortFloat ascending");
            permutes("quickSortFloat");

            if (count <= 1000) {
                fill(false);
                wasm.insertionSortUnsigned(KEYS, VALUES, count);
                sort.insertionSortUnsigned(keys, values, count);
                suite.exactList(memoryKeys, keys, "insertionSortUnsigned keys");
                suite.exactList(memoryValues, values, "insertionSortUnsigned values");
                suite.truthy(isAscending(memoryKeys) && isStable(memoryKeys, memoryValues), "insertionSortUnsigned ascending and stable");
                fill(true);
                wasm.insertionSortFloat(KEYS, VALUES, count);
                sort.insertionSortFloat(floats, values, count);
                suite.exactList(memoryKeys, keys, "insertionSortFloat keys");
                suite.exactList(memoryValues, values, "insertionSortFloat values");
                suite.truthy(isAscending(memoryFloats) && isStable(memoryFloats, memoryValues), "insertionSortFloat ascending and stable");
            }
        }
    }
}
