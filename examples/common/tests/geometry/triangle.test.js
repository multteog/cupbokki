// triangle.test.js: triangle.bokki against triangle.js bit for bit, and against f64 references and sampled minima.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import { LatticeInputs, SpecialInputs, cross3, dot3, reals, subtract3 } from "./shared.js";
import * as triangle from "../../geometry/triangle.js";

const TABLE = [
    ["signedArea", 6, 1], ["containsPoint", 8, 1], ["barycentric", 8, 3], ["normal", 9, 3], ["unitNormal", 9, 3],
    ["area", 9, 1], ["closestPoint", 12, 3],
];
const SAMPLES = 16;

export default function run(suite) {
    const wasm = instantiate("geometry/triangle.bokki");
    suite.exact(wasm.signedArea(0, 0, 2, 0, 0, 2), 2, "counterclockwise area");
    suite.exact(wasm.signedArea(0, 0, 0, 2, 2, 0), -2, "clockwise area");
    suite.exact(wasm.containsPoint(0, 0, 2, 0, 0, 2, 0.5, 0.5), 1, "inside");
    suite.exact(wasm.containsPoint(0, 0, 0, 2, 2, 0, 0.5, 0.5), 1, "inside, clockwise");
    suite.exact(wasm.containsPoint(0, 0, 2, 0, 0, 2, 1, 1), 1, "on the border");
    suite.exact(wasm.containsPoint(0, 0, 2, 0, 0, 2, 2, 2), 0, "outside");
    suite.exactList(asList(wasm.barycentric(0, 0, 4, 0, 0, 4, 1, 2)), [0.25, 0.25, 0.5], "barycentric");
    suite.exactList(asList(wasm.normal(0, 0, 0, 1, 0, 0, 0, 1, 0)), [0, 0, 1], "normal");
    suite.exactList(asList(wasm.unitNormal(0, 0, 0, 3, 0, 0, 0, 3, 0)), [0, 0, 1], "unitNormal");
    suite.exactList(asList(wasm.unitNormal(0, 0, 0, 1, 0, 0, 2, 0, 0)), [0, 0, 0], "unitNormal without area");
    suite.exact(wasm.area(0, 0, 0, 3, 0, 0, 0, 4, 0), 6, "area");
    suite.exactList(asList(wasm.closestPoint(0, 0, 0, 4, 0, 0, 0, 4, 0, 1, 1, 5)), [1, 1, 0], "closestPoint over the face");
    suite.exactList(asList(wasm.closestPoint(0, 0, 0, 4, 0, 0, 0, 4, 0, -1, -1, 5)), [0, 0, 0], "closestPoint over a corner");
    suite.exactList(asList(wasm.closestPoint(0, 0, 0, 4, 0, 0, 0, 4, 0, 2, -3, 1)), [2, 0, 0], "closestPoint over an edge");
    suite.exactList(asList(wasm.closestPoint(0, 0, 0, 4, 0, 0, 0, 4, 0, 4, 4, 1)), [2, 2, 0], "closestPoint over the long edge");

    compareRealFunctions(suite, wasm, triangle, TABLE, new Inputs(71), 4000);
    compareRealFunctions(suite, wasm, triangle, TABLE, new LatticeInputs(72), 3000);
    compareRealFunctions(suite, wasm, triangle, TABLE, new SpecialInputs(73), 1000);

    const inputs = new Inputs(74);
    for (let round = 0; round < 2000; round += 1) {
        const corners = reals(inputs, 6, -10, 10);
        const weightSecond = inputs.real(-0.5, 1.2);
        const weightThird = inputs.real(-0.5, 1.2);
        const point = [0, 1].map((axis) => corners[axis] + (corners[2 + axis] - corners[axis]) * weightSecond + (corners[4 + axis] - corners[axis]) * weightThird);
        const doubled = (corners[2] - corners[0]) * (corners[5] - corners[1]) - (corners[3] - corners[1]) * (corners[4] - corners[0]);
        suite.close(wasm.signedArea(...corners), doubled / 2, 1e-4, "signedArea");
        if (Math.abs(doubled) > 4) {
            const margin = 0.02;
            if (weightSecond > margin && weightThird > margin && weightSecond + weightThird < 1 - margin) {
                suite.exact(wasm.containsPoint(...corners, ...point), 1, "built point inside");
            } else if (weightSecond < -margin || weightThird < -margin || weightSecond + weightThird > 1 + margin) {
                suite.exact(wasm.containsPoint(...corners, ...point), 0, "built point outside");
            }
            suite.closeList(asList(wasm.barycentric(...corners, ...point)), [1 - weightSecond - weightThird, weightSecond, weightThird], 2e-3, "barycentric");
        }

        const first = reals(inputs, 3, -10, 10);
        const second = reals(inputs, 3, -10, 10);
        const third = reals(inputs, 3, -10, 10);
        const reference = cross3(subtract3(second, first), subtract3(third, first));
        suite.closeList(asList(wasm.normal(...first, ...second, ...third)), reference, 1e-4, "normal");
        suite.close(wasm.area(...first, ...second, ...third), Math.hypot(...reference) / 2, 1e-4, "area");
        const unit = asList(wasm.unitNormal(...first, ...second, ...third));
        suite.close(Math.hypot(...unit), 1, 1e-5, "unitNormal has length one");

        const apart = reals(inputs, 3, -15, 15);
        const nearest = asList(wasm.closestPoint(...first, ...second, ...third, ...apart));
        const found = Math.hypot(...subtract3(apart, nearest));
        let sampled = Infinity;
        for (let row = 0; row <= SAMPLES; row += 1) {
            for (let column = 0; column + row <= SAMPLES; column += 1) {
                const sample = [0, 1, 2].map((axis) => first[axis] + (second[axis] - first[axis]) * (row / SAMPLES) + (third[axis] - first[axis]) * (column / SAMPLES));
                sampled = Math.min(sampled, Math.hypot(...subtract3(apart, sample)));
            }
        }
        suite.truthy(found <= sampled + 1e-3, "no sampled point of the triangle is nearer");
        if (Math.hypot(...reference) > 4) {
            const offset = subtract3(nearest, first);
            suite.close(dot3(offset, reference) / Math.hypot(...reference), 0, 1e-3, "closestPoint lies in the plane");
            const edgeSecond = subtract3(second, first);
            const edgeThird = subtract3(third, first);
            const lengthSquared = dot3(reference, reference);
            const nearestSecond = dot3(cross3(offset, edgeThird), reference) / lengthSquared;
            const nearestThird = dot3(cross3(edgeSecond, offset), reference) / lengthSquared;
            suite.truthy(nearestSecond > -1e-3 && nearestThird > -1e-3 && nearestSecond + nearestThird < 1 + 1e-3, "closestPoint lies in the triangle");
        }
    }
}
