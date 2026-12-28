// segment2.test.js: segment2.bokki against segment2.js bit for bit, and against f64 references.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import { LatticeInputs, SpecialInputs, reals } from "./shared.js";
import * as segment2 from "../../geometry/segment2.js";

const TABLE = [
    ["orientation", 6, 1], ["intersection", 8, 1], ["intersects", 8, 1], ["closestParameter", 6, 1],
    ["closestPoint", 6, 2], ["distanceSquared", 6, 1],
];

function referenceDistance(start, end, point) {
    const direction = [end[0] - start[0], end[1] - start[1]];
    const squared = direction[0] ** 2 + direction[1] ** 2;
    let ratio = squared > 0 ? ((point[0] - start[0]) * direction[0] + (point[1] - start[1]) * direction[1]) / squared : 0;
    ratio = Math.min(Math.max(ratio, 0), 1);
    return Math.hypot(point[0] - start[0] - direction[0] * ratio, point[1] - start[1] - direction[1] * ratio);
}

export default function run(suite) {
    const wasm = instantiate("geometry/segment2.bokki");
    suite.exact(wasm.intersection(0, 0, 2, 0, 1, -1, 1, 1), 0.5, "crossing in the middle");
    suite.exact(wasm.intersection(0, 0, 2, 0, 0, 1, 2, 1), Infinity, "parallel segments");
    suite.exact(wasm.intersection(0, 0, 2, 0, 1, 0, 3, 0), Infinity, "segments on one line");
    suite.exact(wasm.intersects(0, 0, 2, 0, 2, -1, 2, 1), 1, "touching at an end");
    suite.exact(wasm.intersects(0, 0, 2, 0, 3, -1, 3, 1), 0, "beyond the end");
    suite.exact(wasm.orientation(0, 0, 1, 0, 0, 1), 1, "left is positive");
    suite.exact(wasm.closestParameter(0, 0, 0, 0, 5, 5), 0, "segment without length");
    suite.exactList(asList(wasm.closestPoint(0, 0, 4, 0, 1, 3)), [1, 0], "closestPoint");
    suite.exact(wasm.distanceSquared(0, 0, 4, 0, 7, 4), 25, "distanceSquared past the end");

    compareRealFunctions(suite, wasm, segment2, TABLE, new Inputs(31), 4000);
    compareRealFunctions(suite, wasm, segment2, TABLE, new LatticeInputs(32), 2000);
    compareRealFunctions(suite, wasm, segment2, TABLE, new SpecialInputs(33), 1000);

    const inputs = new Inputs(34);
    for (let round = 0; round < 3000; round += 1) {
        const [startX, startY, endX, endY, otherStartX, otherStartY, otherEndX, otherEndY] = reals(inputs, 8, -10, 10);
        const along = wasm.intersection(startX, startY, endX, endY, otherStartX, otherStartY, otherEndX, otherEndY);
        const first = [endX - startX, endY - startY];
        const second = [otherEndX - otherStartX, otherEndY - otherStartY];
        const denominator = first[0] * second[1] - first[1] * second[0];
        const offset = [otherStartX - startX, otherStartY - startY];
        const referenceAlong = (offset[0] * second[1] - offset[1] * second[0]) / denominator;
        const referenceAcross = (offset[0] * first[1] - offset[1] * first[0]) / denominator;
        if (along !== Infinity) {
            const point = [startX + first[0] * along, startY + first[1] * along];
            suite.close(referenceDistance([otherStartX, otherStartY], [otherEndX, otherEndY], point), 0, 1e-3, "hit lies on the second segment");
            suite.close(along, referenceAlong, 1e-3, "parameter");
        } else {
            const margin = 1e-3;
            const clearlyInside = referenceAlong > margin && referenceAlong < 1 - margin && referenceAcross > margin && referenceAcross < 1 - margin;
            suite.truthy(!clearlyInside, "a clear crossing is found");
        }
        const point = reals(inputs, 2, -12, 12);
        suite.close(Math.sqrt(wasm.distanceSquared(startX, startY, endX, endY, ...point)), referenceDistance([startX, startY], [endX, endY], point), 1e-4, "distance");
    }
}
