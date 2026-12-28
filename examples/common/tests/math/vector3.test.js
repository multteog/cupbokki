// vector3.test.js: vector3.bokki against vector3.js bit for bit, and a few values worked out by hand.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import * as vector3 from "../../math/vector3.js";

export default function run(suite) {
    const wasm = instantiate("math/vector3.bokki");
    suite.exactList(asList(wasm.add(1, 2, 3, 4, 5, 6)), [5, 7, 9], "add");
    suite.exact(wasm.length(2, 3, 6), 7, "length");
    suite.exactList(asList(wasm.cross(1, 0, 0, 0, 1, 0)), [0, 0, 1], "cross");
    suite.exactList(asList(wasm.normalize(0, 0, 0)), [0, 0, 0], "normalize zero");
    suite.exactList(asList(wasm.reflect(1, -1, 2, 0, 1, 0)), [1, 1, 2], "reflect");

    const memory = new Float32Array(wasm.memory.buffer);
    memory.set([7, 8, 9, 10, 11, 12], 64);
    suite.exactList(asList(wasm.load(256)), [7, 8, 9], "load");
    wasm.store(288, 1.5, 2.5, 3.5);
    suite.exactList(memory.subarray(72, 75), [1.5, 2.5, 3.5], "store");
    suite.exactList(asList(wasm.loadSplit(256, 264, 272, 1)), [8, 10, 12], "loadSplit");

    compareRealFunctions(suite, wasm, vector3, [
        ["add", 6, 3], ["subtract", 6, 3], ["multiply", 6, 3], ["scale", 4, 3], ["negate", 3, 3], ["addScaled", 7, 3],
        ["lerp", 7, 3], ["minimum", 6, 3], ["maximum", 6, 3], ["dot", 6, 1], ["cross", 6, 3], ["lengthSquared", 3, 1],
        ["length", 3, 1], ["distanceSquared", 6, 1], ["distance", 6, 1], ["normalize", 3, 3], ["clampLength", 4, 3],
        ["reflect", 6, 3], ["project", 6, 3],
    ], new Inputs(3), 3000);
}
