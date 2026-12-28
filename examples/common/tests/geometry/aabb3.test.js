// aabb3.test.js: aabb3.bokki against aabb3.js bit for bit, and against the definitions computed in f64.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import { LatticeInputs, SpecialInputs, reals } from "./shared.js";
import * as aabb3 from "../../geometry/aabb3.js";

const TABLE = [
    ["fromPoints", 6, 6], ["fromSphere", 4, 6], ["fromCenter", 6, 6], ["overlaps", 12, 1], ["containsPoint", 9, 1],
    ["containsBox", 12, 1], ["merge", 12, 6], ["includePoint", 9, 6], ["expand", 7, 6], ["center", 6, 3],
    ["halfExtent", 6, 3], ["volume", 6, 1], ["surfaceArea", 6, 1], ["closestPoint", 9, 3], ["distanceSquared", 9, 1],
];

export default function run(suite) {
    const wasm = instantiate("geometry/aabb3.bokki");
    suite.exact(wasm.overlaps(0, 0, 0, 1, 1, 1, 1, 1, 1, 2, 2, 2), 1, "touching boxes overlap");
    suite.exact(wasm.overlaps(0, 0, 0, 1, 1, 1, 0, 0, 1.5, 1, 1, 2), 0, "separate boxes");
    suite.exact(wasm.volume(0, 0, 0, 2, 3, 4), 24, "volume");
    suite.exact(wasm.surfaceArea(0, 0, 0, 2, 3, 4), 52, "surfaceArea");
    suite.exactList(asList(wasm.center(0, 0, 0, 2, 3, 4)), [1, 1.5, 2], "center");

    const memory = new Float32Array(wasm.memory.buffer);
    memory.set([1, 2, 3, 4, 5, 6], 64);
    suite.exactList(asList(wasm.load(256)), [1, 2, 3, 4, 5, 6], "load");
    wasm.store(288, 6, 5, 4, 3, 2, 1);
    suite.exactList(memory.subarray(72, 78), [6, 5, 4, 3, 2, 1], "store");

    compareRealFunctions(suite, wasm, aabb3, TABLE, new Inputs(21), 3000);
    compareRealFunctions(suite, wasm, aabb3, TABLE, new LatticeInputs(22), 1000);
    compareRealFunctions(suite, wasm, aabb3, TABLE, new SpecialInputs(23), 1000);

    const inputs = new Inputs(24);
    for (let round = 0; round < 2000; round += 1) {
        const left = asList(wasm.fromPoints(...reals(inputs, 6, -10, 10)));
        const right = asList(wasm.fromPoints(...reals(inputs, 6, -10, 10)));
        const expected = left[0] <= right[3] && right[0] <= left[3] && left[1] <= right[4] && right[1] <= left[4]
            && left[2] <= right[5] && right[2] <= left[5];
        suite.exact(wasm.overlaps(...left, ...right), expected ? 1 : 0, "overlaps by definition");
        const merged = asList(wasm.merge(...left, ...right));
        suite.exact(wasm.containsBox(...merged, ...left) & wasm.containsBox(...merged, ...right), 1, "merge holds both");
        const point = reals(inputs, 3, -12, 12);
        const nearest = asList(wasm.closestPoint(...left, ...point));
        suite.exact(wasm.containsPoint(...left, ...nearest), 1, "closestPoint is in the box");
        const squared = (point[0] - nearest[0]) ** 2 + (point[1] - nearest[1]) ** 2 + (point[2] - nearest[2]) ** 2;
        suite.close(wasm.distanceSquared(...left, ...point), squared, 1e-5, "distanceSquared");
        suite.exact(wasm.containsPoint(...left, ...point), squared === 0 ? 1 : 0, "containsPoint");
    }
}
