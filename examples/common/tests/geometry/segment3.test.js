// segment3.test.js: segment3.bokki against segment3.js bit for bit, and against f64 references and sampled minima.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import { LatticeInputs, SpecialInputs, reals } from "./shared.js";
import * as segment3 from "../../geometry/segment3.js";

const TABLE = [
    ["closestParameter", 9, 1], ["closestPoint", 9, 3], ["distanceSquared", 9, 1], ["closestBetween", 12, 2],
    ["distanceSquaredBetween", 12, 1],
];
const SAMPLES = 24;

function pointOn(start, end, ratio) {
    return [start[0] + (end[0] - start[0]) * ratio, start[1] + (end[1] - start[1]) * ratio, start[2] + (end[2] - start[2]) * ratio];
}

function distance(left, right) {
    return Math.hypot(left[0] - right[0], left[1] - right[1], left[2] - right[2]);
}

export default function run(suite) {
    const wasm = instantiate("geometry/segment3.bokki");
    suite.exactList(asList(wasm.closestPoint(0, 0, 0, 4, 0, 0, 1, 3, 0)), [1, 0, 0], "closestPoint");
    suite.exact(wasm.distanceSquared(0, 0, 0, 4, 0, 0, 7, 4, 0), 25, "distanceSquared past the end");
    suite.exactList(asList(wasm.closestBetween(-1, 0, 0, 1, 0, 0, 0, -1, 1, 0, 1, 1)), [0.5, 0.5], "crossed segments");
    suite.exact(wasm.distanceSquaredBetween(-1, 0, 0, 1, 0, 0, 0, -1, 1, 0, 1, 1), 1, "crossed segments distance");
    suite.exactList(asList(wasm.closestBetween(0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1)), [0, 0], "two points");
    suite.exact(wasm.distanceSquaredBetween(0, 0, 0, 1, 0, 0, 0, 2, 0, 1, 2, 0), 4, "parallel segments");

    compareRealFunctions(suite, wasm, segment3, TABLE, new Inputs(41), 4000);
    compareRealFunctions(suite, wasm, segment3, TABLE, new LatticeInputs(42), 2000);
    compareRealFunctions(suite, wasm, segment3, TABLE, new SpecialInputs(43), 1000);

    const inputs = new Inputs(44);
    for (let round = 0; round < 2000; round += 1) {
        const firstStart = reals(inputs, 3, -10, 10);
        const firstEnd = reals(inputs, 3, -10, 10);
        const secondStart = reals(inputs, 3, -10, 10);
        const secondEnd = reals(inputs, 3, -10, 10);
        const found = Math.sqrt(wasm.distanceSquaredBetween(...firstStart, ...firstEnd, ...secondStart, ...secondEnd));
        const [firstRatio, secondRatio] = asList(wasm.closestBetween(...firstStart, ...firstEnd, ...secondStart, ...secondEnd));
        suite.close(found, distance(pointOn(firstStart, firstEnd, firstRatio), pointOn(secondStart, secondEnd, secondRatio)), 1e-4, "distance agrees with the parameters");
        let sampled = Infinity;
        for (let sample = 0; sample <= SAMPLES; sample += 1) {
            const onFirst = pointOn(firstStart, firstEnd, sample / SAMPLES);
            for (let other = 0; other <= SAMPLES; other += 1) {
                sampled = Math.min(sampled, distance(onFirst, pointOn(secondStart, secondEnd, other / SAMPLES)));
            }
        }
        suite.truthy(found <= sampled + 1e-3, "no sampled pair is nearer");
        suite.truthy(found >= sampled - 1.5, "the sampled minimum is near the result");

        const pointFound = Math.sqrt(wasm.distanceSquared(...firstStart, ...firstEnd, ...secondStart));
        const direction = [firstEnd[0] - firstStart[0], firstEnd[1] - firstStart[1], firstEnd[2] - firstStart[2]];
        const squared = direction[0] ** 2 + direction[1] ** 2 + direction[2] ** 2;
        const along = ((secondStart[0] - firstStart[0]) * direction[0] + (secondStart[1] - firstStart[1]) * direction[1] + (secondStart[2] - firstStart[2]) * direction[2]) / squared;
        suite.close(pointFound, distance(secondStart, pointOn(firstStart, firstEnd, Math.min(Math.max(along, 0), 1))), 1e-4, "point distance");
    }
}
