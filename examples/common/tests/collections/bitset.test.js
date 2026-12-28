// bitset.test.js: bitset.bokki against bitset.js and against an array of booleans.
import { Inputs, instantiate, reserve } from "../support.js";
import * as bitset from "../../collections/bitset.js";

const WORDS = 1 << 20;
const OTHER = WORDS + 4096;

export default function run(suite) {
    const wasm = instantiate("collections/bitset.bokki");
    reserve(wasm.memory, OTHER + 4096);
    const inputs = new Inputs(13);
    for (const bitCount of [1, 31, 32, 33, 64, 1000, 4099]) {
        const wordTotal = bitset.wordCount(bitCount);
        suite.exact(wasm.wordCount(bitCount), wordTotal, "wordCount");
        const memoryWords = new Uint32Array(wasm.memory.buffer, WORDS, wordTotal);
        const memoryOther = new Uint32Array(wasm.memory.buffer, OTHER, wordTotal);
        const words = new Uint32Array(wordTotal);
        const other = new Uint32Array(wordTotal);
        const reference = new Array(bitCount).fill(false);

        wasm.setAll(WORDS, bitCount);
        bitset.setAll(words, bitCount);
        suite.exactList(memoryWords, words, "setAll");
        suite.exact(wasm.countOnes(WORDS, bitCount), bitCount, "countOnes after setAll");
        wasm.clearAll(WORDS, bitCount);
        bitset.clearAll(words, bitCount);
        suite.exact(wasm.countOnes(WORDS, bitCount), 0, "countOnes after clearAll");
        suite.exact(wasm.findNextSet(WORDS, bitCount, 0), bitCount, "findNextSet on empty");

        for (let round = 0; round < 3000; round += 1) {
            const index = inputs.below(bitCount);
            const action = inputs.below(3);
            if (action === 0) {
                wasm.set(WORDS, index);
                bitset.set(words, index);
                reference[index] = true;
            } else if (action === 1) {
                wasm.clear(WORDS, index);
                bitset.clear(words, index);
                reference[index] = false;
            } else {
                wasm.toggle(WORDS, index);
                bitset.toggle(words, index);
                reference[index] = !reference[index];
            }
            const probe = inputs.below(bitCount);
            suite.exact(wasm.test(WORDS, probe), reference[probe] ? 1 : 0, "test");
            suite.exact(bitset.test(words, probe), reference[probe] ? 1 : 0, "mirror test");
            let next = probe;
            while (next < bitCount && !reference[next]) {
                next += 1;
            }
            suite.exact(wasm.findNextSet(WORDS, bitCount, probe), next, "findNextSet");
            suite.exact(bitset.findNextSet(words, bitCount, probe), next, "mirror findNextSet");
        }
        suite.exactList(memoryWords, words, "words");
        const ones = reference.filter(Boolean).length;
        suite.exact(wasm.countOnes(WORDS, bitCount), ones, "countOnes");
        suite.exact(bitset.countOnes(words, bitCount), ones, "mirror countOnes");

        inputs.fillUnsigned(other);
        memoryOther.set(other);
        wasm.unionInto(WORDS, OTHER, bitCount);
        bitset.unionInto(words, other, bitCount);
        suite.exactList(memoryWords, words, "unionInto");
        inputs.fillUnsigned(other);
        memoryOther.set(other);
        wasm.intersectInto(WORDS, OTHER, bitCount);
        bitset.intersectInto(words, other, bitCount);
        suite.exactList(memoryWords, words, "intersectInto");
    }
}
