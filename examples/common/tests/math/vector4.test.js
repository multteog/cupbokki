// vector4.test.js: vector4.bokki against vector4.js bit for bit, and a few values worked out by hand.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import * as vector4 from "../../math/vector4.js";

export default function run(suite) {
    const wasm = instantiate("math/vector4.bokki");
    suite.exactList(asList(wasm.add(1, 2, 3, 4, 5, 6, 7, 8)), [6, 8, 10, 12], "add");
    suite.exact(wasm.length(2, 4, 5, 6), 9, "length");
    suite.exact(wasm.dot(1, 2, 3, 4, 5, 6, 7, 8), 70, "dot");
    suite.exactList(asList(wasm.normalize(0, 0, 0, 0)), [0, 0, 0, 0], "normalize zero");

    const memory = new Float32Array(wasm.memory.buffer);
    memory.set([7, 8, 9, 10], 64);
    suite.exactList(asList(wasm.load(256)), [7, 8, 9, 10], "load");
    wasm.store(288, 1.5, 2.5, 3.5, 4.5);
    suite.exactList(memory.subarray(72, 76), [1.5, 2.5, 3.5, 4.5], "store");

    compareRealFunctions(suite, wasm, vector4, [
        ["add", 8, 4], ["subtract", 8, 4], ["multiply", 8, 4], ["scale", 5, 4], ["negate", 4, 4], ["addScaled", 9, 4],
        ["lerp", 9, 4], ["minimum", 8, 4], ["maximum", 8, 4], ["dot", 8, 1], ["lengthSquared", 4, 1], ["length", 4, 1],
        ["normalize", 4, 4],
    ], new Inputs(4), 3000);
}
