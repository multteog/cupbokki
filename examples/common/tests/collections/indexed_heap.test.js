// indexed_heap.test.js: indexed_heap.bokki against indexed_heap.js step by step, and against a map searched for its minimum.
import { Inputs, instantiate, reserve } from "../support.js";
import * as indexedHeap from "../../collections/indexed_heap.js";

const HEADER = 1 << 20;
const CAPACITY = 300;
const ITEM_LIMIT = 500;
const KEYS = HEADER + 64;
const ITEMS = KEYS + CAPACITY * 4;
const POSITIONS = ITEMS + CAPACITY * 4;

export default function run(suite) {
    const wasm = instantiate("collections/indexed_heap.bokki");
    reserve(wasm.memory, POSITIONS + ITEM_LIMIT * 4);
    const buffer = wasm.memory.buffer;
    const inputs = new Inputs(19);
    const mirror = new indexedHeap.IndexedHeap();
    indexedHeap.initialize(mirror, new Float32Array(CAPACITY), new Uint32Array(CAPACITY), new Uint32Array(ITEM_LIMIT), CAPACITY, ITEM_LIMIT);
    wasm.initialize(HEADER, KEYS, ITEMS, POSITIONS, CAPACITY, ITEM_LIMIT);
    const header = new Uint32Array(buffer, HEADER, 7);
    suite.exactList(Array.from(header.subarray(0, 6)), [KEYS, ITEMS, POSITIONS, 0, CAPACITY, ITEM_LIMIT], "header layout");
    const reference = new Map();

    for (let round = 0; round < 40000; round += 1) {
        suite.exact(wasm.count(HEADER), reference.size, "count");
        suite.exact(indexedHeap.count(mirror), reference.size, "mirror count");
        const action = inputs.below(100);
        if (action < 35 && reference.size > 0) {
            let smallest = Infinity;
            for (const key of reference.values()) {
                smallest = Math.min(smallest, key);
            }
            suite.exact(wasm.peekKey(HEADER), smallest, "peekKey is the minimum");
            suite.exact(wasm.peek(HEADER) >>> 0, indexedHeap.peek(mirror), "peek");
            const item = wasm.pop(HEADER) >>> 0;
            suite.exact(item, indexedHeap.pop(mirror), "pop");
            suite.exact(wasm.lastKey(HEADER), smallest, "lastKey");
            suite.exact(indexedHeap.lastKey(mirror), smallest, "mirror lastKey");
            suite.exact(reference.get(item), smallest, "popped item had the minimum key");
            reference.delete(item);
        } else if (action < 99) {
            const item = inputs.below(ITEM_LIMIT);
            const key = inputs.below(200);
            let expected = 0;
            if (!reference.has(item)) {
                expected = reference.size < CAPACITY ? 1 : 0;
            } else if (key < reference.get(item)) {
                expected = 2;
            }
            if (expected !== 0) {
                reference.set(item, key);
            }
            suite.exact(wasm.pushOrDecrease(HEADER, key, item), expected, "pushOrDecrease");
            suite.exact(indexedHeap.pushOrDecrease(mirror, key, item), expected, "mirror pushOrDecrease");
            suite.exact(wasm.contains(HEADER, item), reference.has(item) ? 1 : 0, "contains");
            if (reference.has(item)) {
                suite.exact(wasm.keyOf(HEADER, item), reference.get(item), "keyOf");
                suite.exact(indexedHeap.keyOf(mirror, item), reference.get(item), "mirror keyOf");
            }
        } else {
            wasm.clear(HEADER);
            indexedHeap.clear(mirror);
            reference.clear();
            suite.exactList(new Uint32Array(buffer, POSITIONS, ITEM_LIMIT), mirror.positions, "positions after clear");
        }
    }
    suite.exactList(new Uint32Array(buffer, POSITIONS, ITEM_LIMIT), mirror.positions, "positions");
    suite.exactList(new Uint32Array(buffer, ITEMS, mirror.count), mirror.items.subarray(0, mirror.count), "items");
}
