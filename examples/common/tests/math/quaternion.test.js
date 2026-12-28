// quaternion.test.js: quaternion.bokki against quaternion.js bit for bit, and against rotations worked out in f64.
import { Inputs, asList, compareRealFunctions, instantiate } from "../support.js";
import * as quaternion from "../../math/quaternion.js";

export default function run(suite) {
    const wasm = instantiate("math/quaternion.bokki");
    suite.exactList(asList(wasm.identity()), [0, 0, 0, 1], "identity");
    suite.exactList(asList(wasm.multiply(0, 0, 0, 1, 1, 2, 3, 4)), [1, 2, 3, 4], "identity times q");
    suite.exactList(asList(wasm.normalize(0, 0, 0, 0)), [0, 0, 0, 1], "normalize zero");

    // A quarter turn about z takes x to y.
    const quarter = asList(wasm.fromAxisAngle(0, 0, 1, Math.PI / 2));
    suite.closeList(quarter, [0, 0, Math.SQRT1_2, Math.SQRT1_2], 1e-6, "fromAxisAngle");
    suite.closeList(asList(wasm.rotate(...quarter, 1, 0, 0)), [0, 1, 0], 1e-6, "rotate x to y");
    suite.closeList(asList(wasm.inverseRotate(...quarter, 0, 1, 0)), [1, 0, 0], 1e-6, "inverseRotate y to x");
    // Turning about z at one radian per second for many small steps reaches the same quaternion as fromAxisAngle.
    let current = [0, 0, 0, 1];
    for (let step = 0; step < 1000; step += 1) {
        current = asList(wasm.integrate(...current, 0, 0, 1, 0.001));
    }
    suite.closeList(current, asList(wasm.fromAxisAngle(0, 0, 1, 1)), 1e-4, "integrate");

    const inputs = new Inputs(6);
    const memory = new Float32Array(wasm.memory.buffer);
    memory.set([7, 8, 9, 10], 64);
    suite.exactList(asList(wasm.load(256)), [7, 8, 9, 10], "load");
    wasm.store(288, 1.5, 2.5, 3.5, 4.5);
    suite.exactList(memory.subarray(72, 76), [1.5, 2.5, 3.5, 4.5], "store");

    // rotate agrees with q v q* computed in f64, and inverseRotate undoes it.
    const output = new Float32Array(4);
    for (let round = 0; round < 2000; round += 1) {
        quaternion.normalize(output, 0, inputs.real(-1, 1), inputs.real(-1, 1), inputs.real(-1, 1), inputs.real(-1, 1));
        const [x, y, z, w] = output;
        const value = [inputs.real(-5, 5), inputs.real(-5, 5), inputs.real(-5, 5)];
        const rotated = asList(wasm.rotate(x, y, z, w, ...value));
        const expected = [
            (1 - 2 * (y * y + z * z)) * value[0] + 2 * (x * y - w * z) * value[1] + 2 * (x * z + w * y) * value[2],
            2 * (x * y + w * z) * value[0] + (1 - 2 * (x * x + z * z)) * value[1] + 2 * (y * z - w * x) * value[2],
            2 * (x * z - w * y) * value[0] + 2 * (y * z + w * x) * value[1] + (1 - 2 * (x * x + y * y)) * value[2],
        ];
        suite.closeList(rotated, expected, 2e-5, "rotate against matrix form");
        suite.closeList(asList(wasm.inverseRotate(x, y, z, w, ...rotated)), value, 2e-5, "inverseRotate undoes rotate");
    }

    compareRealFunctions(suite, wasm, quaternion, [
        ["identity", 0, 4], ["fromAxisAngle", 4, 4], ["multiply", 8, 4], ["conjugate", 4, 4], ["dot", 8, 1],
        ["normalize", 4, 4], ["nlerp", 9, 4], ["rotate", 7, 3], ["inverseRotate", 7, 3], ["integrate", 8, 4],
    ], inputs, 3000);
}
