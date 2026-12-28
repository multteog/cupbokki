// vector2.test.js: vector2.bokki against vector2.js bit for bit, and a few values worked out by hand.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import * as vector2 from "../../math/vector2.js";

export default function run(suite) {
    const wasm = instantiate("math/vector2.bokki");
    suite.exactList(asList(wasm.add(1, 2, 3, 4)), [4, 6], "add");
    suite.exact(wasm.length(3, 4), 5, "length");
    suite.exact(wasm.cross(1, 0, 0, 1), 1, "cross");
    suite.exactList(asList(wasm.perpendicular(1, 0)), [-0, 1], "perpendicular");
    suite.exactList(asList(wasm.normalize(0, 0)), [0, 0], "normalize zero");
    suite.exactList(asList(wasm.reflect(1, -1, 0, 1)), [1, 1], "reflect");
    suite.closeList(asList(wasm.rotate(1, 0, Math.cos(1), Math.sin(1))), [Math.cos(1), Math.sin(1)], 1e-6, "rotate");

    const memory = new Float32Array(wasm.memory.buffer);
    memory.set([7, 8, 9, 10], 64);
    suite.exactList(asList(wasm.load(256)), [7, 8], "load");
    wasm.store(272, 1.5, 2.5);
    suite.exactList(memory.subarray(68, 70), [1.5, 2.5], "store");
    suite.exactList(asList(wasm.loadSplit(256, 264, 1)), [8, 10], "loadSplit");

    compareRealFunctions(suite, wasm, vector2, [
        ["add", 4, 2], ["subtract", 4, 2], ["multiply", 4, 2], ["scale", 3, 2], ["negate", 2, 2], ["addScaled", 5, 2],
        ["lerp", 5, 2], ["minimum", 4, 2], ["maximum", 4, 2], ["dot", 4, 1], ["cross", 4, 1], ["crossScalar", 3, 2],
        ["crossVector", 3, 2], ["lengthSquared", 2, 1], ["length", 2, 1], ["distanceSquared", 4, 1], ["distance", 4, 1],
        ["normalize", 2, 2], ["clampLength", 3, 2], ["perpendicular", 2, 2], ["rotate", 4, 2], ["reflect", 4, 2],
        ["project", 4, 2],
    ], new Inputs(2), 3000);
}
