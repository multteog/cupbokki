// queue.test.js: queue.bokki against queue.js and against a plain array used as a queue.
import { Inputs, instantiate, reserve } from "../support.js";
import * as queue from "../../collections/queue.js";

const HEADER = 1 << 20;
const ITEMS = HEADER + 64;
const CAPACITY = 64;

export default function run(suite) {
    const wasm = instantiate("collections/queue.bokki");
    reserve(wasm.memory, ITEMS + CAPACITY * 4);
    const inputs = new Inputs(12);
    const mirror = new queue.Queue();
    queue.initialize(mirror, new Uint32Array(CAPACITY), CAPACITY);
    wasm.initialize(HEADER, ITEMS, CAPACITY);
    const reference = [];
    for (let round = 0; round < 30000; round += 1) {
        suite.exact(wasm.count(HEADER), reference.length, "count");
        suite.exact(queue.count(mirror), reference.length, "mirror count");
        suite.exact(wasm.isEmpty(HEADER), reference.length === 0 ? 1 : 0, "isEmpty");
        suite.exact(wasm.isFull(HEADER), queue.isFull(mirror), "isFull");
        if (reference.length > 0 && inputs.below(100) < 48) {
            const expected = reference.shift();
            suite.exact(wasm.peek(HEADER) >>> 0, expected, "peek");
            suite.exact(wasm.pop(HEADER) >>> 0, expected, "pop");
            suite.exact(queue.pop(mirror), expected, "mirror pop");
        } else {
            const value = inputs.unsigned();
            const accepted = reference.length < CAPACITY ? 1 : 0;
            if (accepted === 1) {
                reference.push(value);
            }
            suite.exact(wasm.push(HEADER, value), accepted, "push");
            suite.exact(queue.push(mirror, value), accepted, "mirror push");
        }
    }
    wasm.clear(HEADER);
    queue.clear(mirror);
    suite.exact(wasm.count(HEADER), 0, "clear");
}
