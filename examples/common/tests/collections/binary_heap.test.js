// binary_heap.test.js: binary_heap.bokki against binary_heap.js step by step, and against a sorted reference.
import { Inputs, instantiate, reserve } from "../support.js";
import * as binaryHeap from "../../collections/binary_heap.js";

const HEADER = 1 << 20;
const KEYS = HEADER + 64;
const CAPACITY = 4096;
const VALUES = KEYS + CAPACITY * 4;

export default function run(suite) {
    const wasm = instantiate("collections/binary_heap.bokki");
    reserve(wasm.memory, VALUES + CAPACITY * 4);
    const inputs = new Inputs(11);
    const mirror = new binaryHeap.BinaryHeap();
    binaryHeap.initialize(mirror, new Float32Array(CAPACITY), new Uint32Array(CAPACITY), CAPACITY);
    wasm.initialize(HEADER, KEYS, VALUES, CAPACITY);
    const header = new Uint32Array(wasm.memory.buffer, HEADER, 5);
    suite.exactList([header[0], header[1], header[2], header[3]], [KEYS, VALUES, 0, CAPACITY], "header layout");

    // Push everything, pop everything: the keys come out sorted.
    const reference = [];
    for (let index = 0; index < CAPACITY; index += 1) {
        const key = inputs.real(0, 100);
        reference.push(key);
        suite.exact(wasm.push(HEADER, key, index), 1, "push");
        binaryHeap.push(mirror, key, index);
    }
    suite.exact(wasm.push(HEADER, 1, 1), 0, "push when full");
    suite.exact(binaryHeap.push(mirror, 1, 1), 0, "mirror push when full");
    suite.exact(wasm.isFull(HEADER), 1, "isFull");
    reference.sort((left, right) => left - right);
    for (let index = 0; index < CAPACITY; index += 1) {
        suite.exact(wasm.peekKey(HEADER), reference[index], "peekKey sorted");
        suite.exact(wasm.pop(HEADER) >>> 0, binaryHeap.pop(mirror), "pop value");
        suite.exact(wasm.lastKey(HEADER), binaryHeap.lastKey(mirror), "lastKey");
    }
    suite.exact(wasm.isEmpty(HEADER), 1, "isEmpty");

    // Mixed pushes and pops with many equal keys: both must break ties the same way.
    for (let round = 0; round < 40000; round += 1) {
        const held = wasm.count(HEADER);
        suite.exact(held, binaryHeap.count(mirror), "count");
        if (held > 0 && (held === CAPACITY || inputs.below(100) < 45)) {
            suite.exact(wasm.peek(HEADER) >>> 0, binaryHeap.peek(mirror), "peek");
            suite.exact(wasm.pop(HEADER) >>> 0, binaryHeap.pop(mirror), "mixed pop");
            suite.exact(wasm.lastKey(HEADER), binaryHeap.lastKey(mirror), "mixed lastKey");
        } else {
            const key = inputs.below(50);
            const value = inputs.unsigned();
            suite.exact(wasm.push(HEADER, key, value), binaryHeap.push(mirror, key, value), "mixed push");
        }
    }
    wasm.clear(HEADER);
    suite.exact(wasm.count(HEADER), 0, "clear");
}
