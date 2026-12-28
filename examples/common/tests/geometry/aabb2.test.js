// aabb2.test.js: aabb2.bokki against aabb2.js bit for bit, and against the definitions computed in f64.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import { LatticeInputs, SpecialInputs, reals } from "./shared.js";
import * as aabb2 from "../../geometry/aabb2.js";

const TABLE = [
    ["fromPoints", 4, 4], ["fromCircle", 3, 4], ["fromCenter", 4, 4], ["overlaps", 8, 1], ["containsPoint", 6, 1],
    ["containsBox", 8, 1], ["merge", 8, 4], ["includePoint", 6, 4], ["expand", 5, 4], ["center", 4, 2],
    ["halfExtent", 4, 2], ["area", 4, 1], ["perimeter", 4, 1], ["closestPoint", 6, 2], ["distanceSquared", 6, 1],
];

export default function run(suite) {
    const wasm = instantiate("geometry/aabb2.bokki");
    suite.exact(wasm.overlaps(0, 0, 1, 1, 1, 1, 2, 2), 1, "touching boxes overlap");
    suite.exact(wasm.overlaps(0, 0, 1, 1, 1.5, 0, 2, 1), 0, "separate boxes");
    suite.exact(wasm.area(1, 2, 4, 6), 12, "area");
    suite.exact(wasm.perimeter(1, 2, 4, 6), 14, "perimeter");
    suite.exactList(asList(wasm.center(1, 2, 4, 6)), [2.5, 4], "center");
    suite.exact(wasm.distanceSquared(0, 0, 1, 1, 4, 5), 25, "distanceSquared");

    const memory = new Float32Array(wasm.memory.buffer);
    memory.set([1, 2, 3, 4], 64);
    suite.exactList(asList(wasm.load(256)), [1, 2, 3, 4], "load");
    wasm.store(272, 5, 6, 7, 8);
    suite.exactList(memory.subarray(68, 72), [5, 6, 7, 8], "store");

    compareRealFunctions(suite, wasm, aabb2, TABLE, new Inputs(11), 3000);
    compareRealFunctions(suite, wasm, aabb2, TABLE, new LatticeInputs(12), 1000);
    compareRealFunctions(suite, wasm, aabb2, TABLE, new SpecialInputs(13), 1000);

    const inputs = new Inputs(14);
    for (let round = 0; round < 2000; round += 1) {
        const left = asList(wasm.fromPoints(...reals(inputs, 4, -10, 10)));
        const right = asList(wasm.fromPoints(...reals(inputs, 4, -10, 10)));
        const expected = left[0] <= right[2] && right[0] <= left[2] && left[1] <= right[3] && right[1] <= left[3];
        suite.exact(wasm.overlaps(...left, ...right), expected ? 1 : 0, "overlaps by definition");
        const merged = asList(wasm.merge(...left, ...right));
        suite.exact(wasm.containsBox(...merged, ...left) & wasm.containsBox(...merged, ...right), 1, "merge holds both");
        const point = reals(inputs, 2, -12, 12);
        const nearest = asList(wasm.closestPoint(...left, ...point));
        suite.exact(wasm.containsPoint(...left, ...nearest), 1, "closestPoint is in the box");
        const squared = (point[0] - nearest[0]) ** 2 + (point[1] - nearest[1]) ** 2;
        suite.close(wasm.distanceSquared(...left, ...point), squared, 1e-5, "distanceSquared");
        suite.exact(wasm.containsPoint(...left, ...point), squared === 0 ? 1 : 0, "containsPoint");
    }
}
