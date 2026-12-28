// simd.test.js: every kernel of simd.bokki against simd.js bit for bit, for all lengths around the vector width, and against f64 sums.
import { Inputs, instantiate, reserve } from "../support.js";
import * as simd from "../../math/simd.js";

const CAPACITY = 1024;
const BASE = 1 << 16;
const ARRAY_BYTES = CAPACITY * 4 + 64;
const COUNTS = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 31, 100, 257, 1000, 1023];

export default function run(suite) {
    const wasm = instantiate("math/simd.bokki");
    reserve(wasm.memory, BASE + ARRAY_BYTES * 6);
    const inputs = new Inputs(5);
    // Four arrays in the memory at addresses that are deliberately not multiples of 16, and their JavaScript twins.
    const addresses = [0, 1, 2, 3].map((slot) => BASE + ARRAY_BYTES * slot + 4 * (slot + 1));
    const inside = addresses.map((address) => new Float32Array(wasm.memory.buffer, address, CAPACITY));
    const outside = addresses.map(() => new Float32Array(CAPACITY));

    function refill(low, high) {
        for (let slot = 0; slot < 4; slot += 1) {
            inputs.fillReals(outside[slot], low, high);
            inside[slot].set(outside[slot]);
        }
    }

    function compareArrays(label) {
        for (let slot = 0; slot < 4; slot += 1) {
            suite.exactList(inside[slot], outside[slot], `${label} array ${slot}`);
        }
    }

    const [a, b, c, d] = addresses;
    const [ja, jb, jc, jd] = outside;
    for (const count of COUNTS) {
        const factor = inputs.real(-3, 3);
        const steps = [
            ["fill", () => wasm.fill(a, factor, count), () => simd.fill(ja, factor, count)],
            ["copy", () => wasm.copy(a, b, count), () => simd.copy(ja, jb, count)],
            ["add", () => wasm.add(a, b, c, count), () => simd.add(ja, jb, jc, count)],
            ["add in place", () => wasm.add(a, a, c, count), () => simd.add(ja, ja, jc, count)],
            ["subtract", () => wasm.subtract(a, b, c, count), () => simd.subtract(ja, jb, jc, count)],
            ["multiply", () => wasm.multiply(a, b, c, count), () => simd.multiply(ja, jb, jc, count)],
            ["scale", () => wasm.scale(a, b, factor, count), () => simd.scale(ja, jb, factor, count)],
            ["addScaled", () => wasm.addScaled(a, b, factor, count), () => simd.addScaled(ja, jb, factor, count)],
            ["multiplyAdd", () => wasm.multiplyAdd(a, b, c, count), () => simd.multiplyAdd(ja, jb, jc, count)],
            ["clamp", () => wasm.clamp(a, b, -2, 3, count), () => simd.clamp(ja, jb, -2, 3, count)],
            ["squaredDistances2", () => wasm.squaredDistances2(a, b, c, factor, 1.5, count), () => simd.squaredDistances2(ja, jb, jc, factor, 1.5, count)],
            ["squaredDistances3", () => wasm.squaredDistances3(a, b, c, d, factor, 1.5, -2, count), () => simd.squaredDistances3(ja, jb, jc, jd, factor, 1.5, -2, count)],
            ["lengths2", () => wasm.lengths2(a, b, c, count), () => simd.lengths2(ja, jb, jc, count)],
            ["lengths3", () => wasm.lengths3(a, b, c, d, count), () => simd.lengths3(ja, jb, jc, jd, count)],
            ["normalize2", () => wasm.normalize2(a, b, count), () => simd.normalize2(ja, jb, count)],
            ["normalize3", () => wasm.normalize3(a, b, c, count), () => simd.normalize3(ja, jb, jc, count)],
            ["integrate", () => wasm.integrate(a, b, c, factor, count), () => simd.integrate(ja, jb, jc, factor, count)],
        ];
        for (const [label, runWasm, runMirror] of steps) {
            refill(-10, 10);
            if (label.startsWith("normalize") && count > 2) {
                // Vectors of length zero must stay zero in both.
                for (const slot of [0, 1, 2]) {
                    outside[slot][1] = 0;
                    inside[slot][1] = 0;
                    outside[slot][count - 1] = 0;
                    inside[slot][count - 1] = 0;
                }
            }
            runWasm();
            runMirror();
            compareArrays(`${label} count ${count}`);
        }

        refill(-10, 10);
        suite.exact(simd.sum(ja, count), wasm.sum(a, count), `sum ${count}`);
        suite.exact(simd.dot(ja, jb, count), wasm.dot(a, b, count), `dot ${count}`);
        suite.exact(simd.sumOfSquares(ja, count), wasm.sumOfSquares(a, count), `sumOfSquares ${count}`);
        suite.exact(simd.minimumOf(ja, count), wasm.minimumOf(a, count), `minimumOf ${count}`);
        suite.exact(simd.maximumOf(ja, count), wasm.maximumOf(a, count), `maximumOf ${count}`);
        suite.exact(simd.countBelow(ja, factor, count), wasm.countBelow(a, factor, count), `countBelow ${count}`);

        let referenceSum = 0;
        let referenceDot = 0;
        let referenceMinimum = Infinity;
        for (let index = 0; index < count; index += 1) {
            referenceSum += ja[index];
            referenceDot += ja[index] * jb[index];
            referenceMinimum = Math.min(referenceMinimum, ja[index]);
        }
        suite.close(wasm.sum(a, count), referenceSum, 1e-4, `sum against f64, count ${count}`);
        suite.close(wasm.dot(a, b, count), referenceDot, 1e-4, `dot against f64, count ${count}`);
        suite.exact(wasm.minimumOf(a, count), referenceMinimum, `minimumOf against a plain loop, count ${count}`);
    }

    // Signed zeros and NaN go through min and max the same way.
    refill(-1, 1);
    for (const [index, value] of [[3, -0], [4, 0], [9, NaN]]) {
        ja[index] = value;
        inside[0][index] = value;
    }
    for (const count of [4, 5, 8, 10, 16]) {
        suite.exact(simd.minimumOf(ja, count), wasm.minimumOf(a, count), `minimumOf with special values ${count}`);
        suite.exact(simd.maximumOf(ja, count), wasm.maximumOf(a, count), `maximumOf with special values ${count}`);
    }
}
