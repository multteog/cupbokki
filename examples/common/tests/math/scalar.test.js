// scalar.test.js: scalar.bokki against scalar.js and against plain reference arithmetic.
import { Inputs, instantiate } from "../support.js";
import * as scalar from "../../math/scalar.js";

const ROUNDS = 4000;

export default function run(suite) {
    const wasm = instantiate("math/scalar.bokki");
    const inputs = new Inputs(1);

    suite.exact(wasm.clamp(5, 0, 1), 1, "clamp high");
    suite.exact(wasm.lerp(2, 4, 0.5), 3, "lerp middle");
    suite.exact(wasm.modulo(-1, 3), 2, "modulo of a negative");
    suite.exact(wasm.sign(-0.5), -1, "sign");
    suite.exact(wasm.nextPowerOfTwo(17), 32, "nextPowerOfTwo");
    suite.exact(wasm.alignUp(17, 16), 32, "alignUp");
    suite.close(wasm.wrapAngle(7), 7 - 2 * Math.PI, 1e-6, "wrapAngle");
    suite.close(wasm.smoothstep(0, 1, 0.25), 0.15625, 1e-6, "smoothstep");

    const realFunctions = [
        ["clamp", 3], ["saturate", 1], ["lerp", 3], ["inverseLerp", 3], ["remap", 5], ["smoothstep", 3], ["sign", 1],
        ["square", 1], ["fraction", 1], ["modulo", 2], ["wrapAngle", 1], ["moveToward", 3], ["approximatelyEqual", 3],
        ["toRadians", 1], ["toDegrees", 1],
    ];
    for (const [name, argumentCount] of realFunctions) {
        for (let round = 0; round < ROUNDS; round += 1) {
            const values = [];
            for (let index = 0; index < argumentCount; index += 1) {
                values.push(inputs.real(-20, 20));
            }
            suite.exact(scalar[name](...values), wasm[name](...values), name);
        }
    }
    for (let round = 0; round < ROUNDS; round += 1) {
        const positive = inputs.real(0.001, 1000);
        suite.exact(scalar.inverseSquareRoot(positive), wasm.inverseSquareRoot(positive), "inverseSquareRoot");
    }

    const unsignedFunctions = [["minimumUnsigned", 2], ["maximumUnsigned", 2], ["clampUnsigned", 3], ["isPowerOfTwo", 1]];
    const signedFunctions = [["minimumSigned", 2], ["maximumSigned", 2], ["clampSigned", 3], ["absoluteSigned", 1]];
    for (let round = 0; round < ROUNDS; round += 1) {
        for (const [name, argumentCount] of unsignedFunctions) {
            const values = [];
            for (let index = 0; index < argumentCount; index += 1) {
                values.push(inputs.unsigned() >>> inputs.below(32));
            }
            suite.exact(scalar[name](...values) >>> 0, wasm[name](...values) >>> 0, name);
        }
        for (const [name, argumentCount] of signedFunctions) {
            const values = [];
            for (let index = 0; index < argumentCount; index += 1) {
                values.push((inputs.unsigned() >> inputs.below(32)) | 0);
            }
            suite.exact(scalar[name](...values), wasm[name](...values), name);
        }
        const value = inputs.unsigned() >>> (1 + inputs.below(31));
        suite.exact(scalar.nextPowerOfTwo(value), wasm.nextPowerOfTwo(value) >>> 0, "nextPowerOfTwo");
        const alignment = 1 << inputs.below(12);
        suite.exact(scalar.alignUp(value, alignment), wasm.alignUp(value, alignment) >>> 0, "alignUp");
    }
}
