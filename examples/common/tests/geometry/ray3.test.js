// ray3.test.js: ray3.bokki against ray3.js bit for bit, and against hits and misses built on purpose.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import { LatticeInputs, SpecialInputs, cross3, dot3, reals, subtract3 } from "./shared.js";
import * as ray3 from "../../geometry/ray3.js";

const TABLE = [
    ["pointAt", 7, 3], ["inverseDirection", 3, 3], ["intersectBox", 12, 1], ["overlapsBox", 13, 1],
    ["intersectSphere", 10, 1], ["intersectPlane", 10, 1], ["intersectTriangle", 15, 1], ["intersectTriangleHit", 15, 3],
];

export default function run(suite) {
    const wasm = instantiate("geometry/ray3.bokki");
    suite.exact(wasm.intersectBox(0, 0.5, 0.5, 1, Infinity, Infinity, 2, 0, 0, 3, 1, 1), 2, "box ahead");
    suite.exact(wasm.intersectBox(2.5, 0.5, 0.5, 1, Infinity, Infinity, 2, 0, 0, 3, 1, 1), 0, "from inside a box");
    suite.exact(wasm.intersectBox(0, 2, 0.5, 1, Infinity, Infinity, 2, 0, 0, 3, 1, 1), Infinity, "passing beside a box");
    suite.exact(wasm.intersectBox(4, 0.5, 0.5, 1, Infinity, Infinity, 2, 0, 0, 3, 1, 1), Infinity, "box behind");
    suite.exact(wasm.overlapsBox(0, 0.5, 0.5, 1, Infinity, Infinity, 2, 0, 0, 3, 1, 1, 1.5), 0, "box beyond the limit");
    suite.exact(wasm.intersectSphere(0, 0, 0, 0, 0, 1, 0, 0, 5, 1), 4, "sphere ahead");
    suite.exact(wasm.intersectSphere(0, 0, 5, 0, 0, 1, 0, 0, 5, 1), 1, "from inside a sphere");
    suite.exact(wasm.intersectPlane(0, 5, 0, 0, -1, 0, 0, 1, 0, 0), 5, "ground plane");
    suite.exact(wasm.intersectPlane(0, 5, 0, 1, 0, 0, 0, 1, 0, 0), Infinity, "parallel to a plane");
    suite.exactList(asList(wasm.intersectTriangleHit(0.25, 0.25, 1, 0, 0, -1, 0, 0, 0, 1, 0, 0, 0, 1, 0)), [1, 0.25, 0.25], "triangle from the front");
    suite.exact(wasm.intersectTriangle(0.25, 0.25, -1, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1, 0), 1, "triangle from the back");
    suite.exactList(asList(wasm.intersectTriangleHit(2, 2, 1, 0, 0, -1, 0, 0, 0, 1, 0, 0, 0, 1, 0)), [Infinity, 0, 0], "beside a triangle");
    suite.exact(wasm.intersectTriangle(0.25, 0.25, 1, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0), Infinity, "parallel to a triangle");

    compareRealFunctions(suite, wasm, ray3, TABLE, new Inputs(61), 4000);
    compareRealFunctions(suite, wasm, ray3, TABLE, new LatticeInputs(62), 3000);
    compareRealFunctions(suite, wasm, ray3, TABLE, new SpecialInputs(63), 2000);

    const inputs = new Inputs(64);
    let triangleHits = 0;
    for (let round = 0; round < 3000; round += 1) {
        const first = reals(inputs, 3, -10, 10);
        const second = reals(inputs, 3, -10, 10);
        const third = reals(inputs, 3, -10, 10);
        const origin = reals(inputs, 3, -10, 10);
        const weightSecond = inputs.real(-0.5, 1.2);
        const weightThird = inputs.real(-0.5, 1.2);
        const target = [0, 1, 2].map((axis) => first[axis] + (second[axis] - first[axis]) * weightSecond + (third[axis] - first[axis]) * weightThird);
        const stretch = inputs.real(0.2, 3);
        const direction = subtract3(target, origin).map((value) => Math.fround(value * stretch));
        const normal = cross3(subtract3(second, first), subtract3(third, first));
        const facing = Math.abs(dot3(normal, direction)) / (Math.hypot(...normal) * Math.hypot(...direction));
        const margin = 0.02;
        const inside = weightSecond > margin && weightThird > margin && weightSecond + weightThird < 1 - margin;
        const outside = weightSecond < -margin || weightThird < -margin || weightSecond + weightThird > 1 + margin;
        if (facing > 0.05 && Math.hypot(...normal) > 1) {
            const hit = asList(wasm.intersectTriangleHit(...origin, ...direction, ...first, ...second, ...third));
            const distance = wasm.intersectTriangle(...origin, ...direction, ...first, ...second, ...third);
            suite.exact(distance, hit[0], "both triangle functions give one distance");
            if (inside) {
                triangleHits += 1;
                suite.closeList(hit, [1 / stretch, weightSecond, weightThird], 2e-3, "built triangle hit");
            } else if (outside) {
                suite.exact(distance, Infinity, "built triangle miss");
            }
        }

        const middle = reals(inputs, 3, -10, 10);
        const radius = inputs.real(0.5, 6);
        const found = wasm.intersectSphere(...origin, ...direction, ...middle, radius);
        const offset = subtract3(origin, middle);
        const squared = dot3(direction, direction);
        const half = dot3(offset, direction);
        const discriminant = half * half - squared * (dot3(offset, offset) - radius * radius);
        if (found !== Infinity) {
            const point = [0, 1, 2].map((axis) => origin[axis] + direction[axis] * found);
            suite.close(Math.hypot(...subtract3(point, middle)), radius, 5e-3, "sphere hit lies on the sphere");
        } else if (discriminant > 1e-2 * squared) {
            suite.truthy((Math.sqrt(discriminant) - half) / squared < 1e-3, "a clear sphere hit is found");
        }

        const inverse = asList(wasm.inverseDirection(...direction));
        const corner = reals(inputs, 3, -10, 10);
        const other = reals(inputs, 3, -10, 10);
        const box = [0, 1, 2].map((axis) => Math.min(corner[axis], other[axis])).concat([0, 1, 2].map((axis) => Math.max(corner[axis], other[axis])));
        const entry = wasm.intersectBox(...origin, ...inverse, ...box);
        let near = 0;
        let far = Infinity;
        for (let axis = 0; axis < 3; axis += 1) {
            const low = (box[axis] - origin[axis]) / direction[axis];
            const high = (box[axis + 3] - origin[axis]) / direction[axis];
            near = Math.max(near, Math.min(low, high));
            far = Math.min(far, Math.max(low, high));
        }
        if (Math.abs(far - near) > 1e-3 * Math.max(1, Math.abs(far))) {
            suite.exact(entry !== Infinity, near <= far, "box hit or miss");
            if (entry !== Infinity) {
                suite.close(entry, near, 1e-4, "box entry");
                suite.exact(wasm.overlapsBox(...origin, ...inverse, ...box, entry + 1), 1, "box within a longer limit");
                if (entry > 0.01) {
                    suite.exact(wasm.overlapsBox(...origin, ...inverse, ...box, entry * 0.5), 0, "box beyond a shorter limit");
                }
            }
        }

        const planeOffset = inputs.real(-5, 5);
        const planeDistance = wasm.intersectPlane(...origin, ...direction, ...normal.map(Math.fround), planeOffset);
        const roundedNormal = normal.map(Math.fround);
        const reference = (planeOffset - dot3(roundedNormal, origin)) / dot3(roundedNormal, direction);
        if (Math.abs(reference) > 1e-3 && Math.abs(dot3(roundedNormal, direction)) > 1e-2 * Math.hypot(...roundedNormal) * Math.hypot(...direction)) {
            if (reference > 0) {
                suite.close(planeDistance, reference, 2e-3, "plane distance");
            } else {
                suite.exact(planeDistance, Infinity, "plane behind");
            }
        }
    }
    suite.truthy(triangleHits > 300, "enough built triangle hits");
}
