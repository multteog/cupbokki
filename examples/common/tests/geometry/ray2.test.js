// ray2.test.js: ray2.bokki against ray2.js bit for bit, and against f64 references.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import { LatticeInputs, SpecialInputs, reals } from "./shared.js";
import * as ray2 from "../../geometry/ray2.js";

const TABLE = [
    ["pointAt", 5, 2], ["inverseDirection", 2, 2], ["intersectSegment", 8, 1], ["intersectCircle", 7, 1],
    ["intersectBox", 8, 1], ["overlapsBox", 9, 1],
];

export default function run(suite) {
    const wasm = instantiate("geometry/ray2.bokki");
    suite.exact(wasm.intersectSegment(0, 0, 1, 0, 3, -1, 3, 1), 3, "segment ahead");
    suite.exact(wasm.intersectSegment(0, 0, -1, 0, 3, -1, 3, 1), Infinity, "segment behind");
    suite.exact(wasm.intersectSegment(0, 0, 1, 0, 3, 1, 5, 1), Infinity, "parallel segment");
    suite.exact(wasm.intersectCircle(0, 0, 1, 0, 5, 0, 1), 4, "circle ahead");
    suite.exact(wasm.intersectCircle(5, 0, 1, 0, 5, 0, 1), 1, "from inside a circle");
    suite.exact(wasm.intersectCircle(0, 0, -1, 0, 5, 0, 1), Infinity, "circle behind");
    suite.exact(wasm.intersectCircle(0, 0, 2, 0, 5, 0, 1), 2, "direction of length two");
    suite.exact(wasm.intersectBox(0, 0.5, 1, Infinity, 2, 0, 3, 1), 2, "box ahead, direction along x");
    suite.exact(wasm.intersectBox(2.5, 0.5, 1, Infinity, 2, 0, 3, 1), 0, "from inside a box");
    suite.exact(wasm.intersectBox(0, 2, 1, Infinity, 2, 0, 3, 1), Infinity, "passing beside a box");
    suite.exact(wasm.intersectBox(0, 0, 1, Infinity, 2, 0, 3, 1), Infinity, "origin exactly on a side line");
    suite.exact(wasm.overlapsBox(0, 0.5, 1, Infinity, 2, 0, 3, 1, 1.5), 0, "box beyond the limit");
    suite.exact(wasm.overlapsBox(0, 0.5, 1, Infinity, 2, 0, 3, 1, 2), 1, "box at the limit");

    compareRealFunctions(suite, wasm, ray2, TABLE, new Inputs(51), 4000);
    compareRealFunctions(suite, wasm, ray2, TABLE, new LatticeInputs(52), 2000);
    compareRealFunctions(suite, wasm, ray2, TABLE, new SpecialInputs(53), 2000);

    const inputs = new Inputs(54);
    for (let round = 0; round < 3000; round += 1) {
        const [originX, originY, directionX, directionY] = reals(inputs, 4, -10, 10);

        const [middleX, middleY] = reals(inputs, 2, -10, 10);
        const radius = inputs.real(0.5, 6);
        const found = wasm.intersectCircle(originX, originY, directionX, directionY, middleX, middleY, radius);
        const squared = directionX ** 2 + directionY ** 2;
        const half = (originX - middleX) * directionX + (originY - middleY) * directionY;
        const discriminant = half * half - squared * ((originX - middleX) ** 2 + (originY - middleY) ** 2 - radius * radius);
        if (found !== Infinity) {
            const hitX = originX + directionX * found;
            const hitY = originY + directionY * found;
            suite.close(Math.hypot(hitX - middleX, hitY - middleY), radius, 2e-3, "circle hit lies on the circle");
        } else if (discriminant > 1e-2 * squared) {
            suite.truthy((Math.sqrt(discriminant) - half) / squared < 1e-3, "a clear circle hit is found");
        }

        const [inverseX, inverseY] = asList(wasm.inverseDirection(directionX, directionY));
        const [cornerX, cornerY, otherX, otherY] = reals(inputs, 4, -10, 10);
        const box = [Math.min(cornerX, otherX), Math.min(cornerY, otherY), Math.max(cornerX, otherX), Math.max(cornerY, otherY)];
        const entry = wasm.intersectBox(originX, originY, inverseX, inverseY, ...box);
        const nearX = Math.min((box[0] - originX) / directionX, (box[2] - originX) / directionX);
        const farX = Math.max((box[0] - originX) / directionX, (box[2] - originX) / directionX);
        const nearY = Math.min((box[1] - originY) / directionY, (box[3] - originY) / directionY);
        const farY = Math.max((box[1] - originY) / directionY, (box[3] - originY) / directionY);
        const near = Math.max(nearX, nearY, 0);
        const far = Math.min(farX, farY);
        if (Math.abs(far - near) > 1e-3 * Math.max(1, Math.abs(far))) {
            suite.exact(entry !== Infinity, near <= far, "box hit or miss");
            if (entry !== Infinity) {
                suite.close(entry, near, 1e-4, "box entry");
                suite.exact(wasm.overlapsBox(originX, originY, inverseX, inverseY, ...box, entry + 1), 1, "box within a longer limit");
                if (entry > 0.01) {
                    suite.exact(wasm.overlapsBox(originX, originY, inverseX, inverseY, ...box, entry * 0.5), 0, "box beyond a shorter limit");
                }
            }
        }

        const [startX, startY, endX, endY] = reals(inputs, 4, -10, 10);
        const along = wasm.intersectSegment(originX, originY, directionX, directionY, startX, startY, endX, endY);
        const denominator = directionX * (endY - startY) - directionY * (endX - startX);
        const referenceAlong = ((startX - originX) * (endY - startY) - (startY - originY) * (endX - startX)) / denominator;
        const referenceAcross = ((startX - originX) * directionY - (startY - originY) * directionX) / denominator;
        if (along !== Infinity) {
            suite.close(along, referenceAlong, 1e-3, "segment parameter");
        } else {
            suite.truthy(!(referenceAlong > 1e-3 && referenceAcross > 1e-3 && referenceAcross < 1 - 1e-3), "a clear segment hit is found");
        }
    }
}
