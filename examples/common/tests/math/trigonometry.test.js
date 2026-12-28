// trigonometry.test.js: trigonometry.js gives the same bits as the standard math module, and both stay near Math.
import { Inputs, asList, instantiate } from "../support.js";
import * as trigonometry from "../../math/trigonometry.js";

const fround = Math.fround;
const ROUNDS = 20000;
const bitsView = new DataView(new ArrayBuffer(4));

function fromBits(bits) {
    bitsView.setUint32(0, bits);
    return bitsView.getFloat32(0);
}

export default function run(suite) {
    const wasm = instantiate("math/trigonometry.bokki");
    const inputs = new Inputs(5);
    const angleFunctions = ["sin", "cos", "tan"];
    const unitFunctions = ["asin", "acos"];

    suite.exact(wasm.sin(0), 0, "sin 0");
    suite.exact(wasm.cos(0), 1, "cos 0");
    suite.close(wasm.sin(1), Math.sin(1), 1e-7, "sin 1");
    suite.close(wasm.atan2(1, -1), 3 * Math.PI / 4, 1e-7, "atan2");
    suite.closeList(asList(wasm.fromAngle(2)), [Math.cos(2), Math.sin(2)], 1e-7, "fromAngle");

    const special = [0, -0, 1, -1, 0.5, -0.5, Infinity, -Infinity, NaN, fround(Math.PI / 4), fround(-Math.PI / 4),
        fround(1.647099e6), fround(1.6470991e6), fround(-1.647099e6), 3.4028234663852886e38, 1e-30, fround(1e30), fround(-1e30),
        1.401298464324817e-45, fround(0.41421357), fround(2.4142137)];
    for (let quarter = -64; quarter <= 64; quarter += 1) {
        const boundary = fround(quarter * Math.PI / 4);
        const bits = (bitsView.setFloat32(0, boundary), bitsView.getUint32(0));
        for (let step = -3; step <= 3; step += 1) {
            if (quarter !== 0) {
                special.push(fromBits(bits + step));
            }
        }
    }
    for (const value of special) {
        for (const name of [...angleFunctions, ...unitFunctions, "atan"]) {
            suite.exact(trigonometry[name](value), wasm[name](value), `${name}(${value})`);
        }
        for (const other of [0, -0, 1, -1, Infinity, -Infinity, NaN, 0.25]) {
            suite.exact(trigonometry.atan2(value, other), wasm.atan2(value, other), `atan2(${value}, ${other})`);
            suite.exact(trigonometry.atan2(other, value), wasm.atan2(other, value), `atan2(${other}, ${value})`);
        }
    }

    for (let round = 0; round < ROUNDS; round += 1) {
        const small = inputs.real(-7, 7);
        const medium = inputs.real(-50000, 50000);
        const anyBits = fromBits(inputs.unsigned());
        for (const name of angleFunctions) {
            suite.exact(trigonometry[name](small), wasm[name](small), `${name}(${small})`);
            suite.exact(trigonometry[name](medium), wasm[name](medium), `${name}(${medium})`);
            suite.exact(trigonometry[name](anyBits), wasm[name](anyBits), `${name}(${anyBits})`);
        }
        const unit = inputs.real(-1.01, 1.01);
        for (const name of unitFunctions) {
            suite.exact(trigonometry[name](unit), wasm[name](unit), `${name}(${unit})`);
        }
        suite.exact(trigonometry.atan(medium), wasm.atan(medium), `atan(${medium})`);
        suite.exact(trigonometry.atan(anyBits), wasm.atan(anyBits), `atan(${anyBits})`);
        const y = inputs.real(-100, 100);
        const x = inputs.real(-100, 100);
        suite.exact(trigonometry.atan2(y, x), wasm.atan2(y, x), `atan2(${y}, ${x})`);
        suite.exact(trigonometry.atan2(anyBits, x), wasm.atan2(anyBits, x), `atan2(${anyBits}, ${x})`);

        const output = new Float32Array(2);
        trigonometry.fromAngle(output, 0, small);
        suite.exactList(output, asList(wasm.fromAngle(small)), "fromAngle");
        suite.exact(trigonometry.toAngle(output[0], output[1]), wasm.toAngle(output[0], output[1]), "toAngle");
        const second = [fround(Math.cos(medium)), fround(Math.sin(medium))];
        const expected = asList(wasm.combine(output[0], output[1], second[0], second[1]));
        trigonometry.combine(output, 0, output[0], output[1], second[0], second[1]);
        suite.exactList(output, expected, "combine");

        suite.close(wasm.sin(small), Math.sin(small), 1e-6, "sin near Math.sin");
        suite.close(wasm.cos(small), Math.cos(small), 1e-6, "cos near Math.cos");
        suite.close(wasm.atan2(y, x), Math.atan2(y, x), 1e-6, "atan2 near Math.atan2");
    }
}
