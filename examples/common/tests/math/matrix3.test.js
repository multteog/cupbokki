// matrix3.test.js: matrix3.bokki against matrix3.js bit for bit through memory, and against f64 reference arithmetic.
import { Inputs, asList, instantiate, reserve } from "../support.js";
import * as matrix3 from "../../math/matrix3.js";
import * as quaternion from "../../math/quaternion.js";

const BASE = 65536 + 1024;
const SLOTS = 8;
const SLOT_FLOATS = 12;
const ROUNDS = 2000;

function slotAddress(slot) {
    return BASE + slot * SLOT_FLOATS * 4;
}

function slotIndex(slot) {
    return slotAddress(slot) >> 2;
}

function multiplyReference(left, right) {
    const product = new Array(9);
    for (let column = 0; column < 3; column += 1) {
        for (let row = 0; row < 3; row += 1) {
            let sum = 0;
            for (let inner = 0; inner < 3; inner += 1) {
                sum += left[inner * 3 + row] * right[column * 3 + inner];
            }
            product[column * 3 + row] = sum;
        }
    }
    return product;
}

export default function run(suite) {
    const wasm = instantiate("math/matrix3.bokki");
    reserve(wasm.memory, 3 * 65536);
    const memory = new Float32Array(wasm.memory.buffer);
    const mirror = new Float32Array(memory.length);
    const inputs = new Inputs(7);
    const first = slotIndex(0);
    const end = slotIndex(SLOTS);
    const output = new Float32Array(4);

    function randomize(low, high) {
        for (let index = first; index < end; index += 1) {
            memory[index] = inputs.real(low, high);
            mirror[index] = memory[index];
        }
    }
    function compareMemory(label) {
        suite.exactList(mirror.subarray(first, end), memory.subarray(first, end), label);
    }
    function matrixAt(slot) {
        return Array.from(memory.subarray(slotIndex(slot), slotIndex(slot) + 9));
    }

    wasm.identity(slotAddress(0));
    suite.exactList(matrixAt(0), [1, 0, 0, 0, 1, 0, 0, 0, 1], "identity");
    memory.set([1, 2, 3, 4, 5, 6, 7, 8, 10], slotIndex(1));
    suite.exact(wasm.determinant(slotAddress(1)), -3, "determinant");
    wasm.transpose(slotAddress(2), slotAddress(1));
    suite.exactList(matrixAt(2), [1, 4, 7, 2, 5, 8, 3, 6, 10], "transpose");
    suite.exactList(asList(wasm.transform(slotAddress(1), 1, 0, 0)), [1, 2, 3], "transform picks the first column");
    memory.fill(0, slotIndex(3), slotIndex(3) + 9);
    suite.exact(wasm.inverse(slotAddress(4), slotAddress(3)), 0, "inverse of zero fails");

    for (let round = 0; round < ROUNDS; round += 1) {
        randomize(-4, 4);
        const left = matrixAt(0);
        const right = matrixAt(1);

        wasm.multiply(slotAddress(2), slotAddress(0), slotAddress(1));
        matrix3.multiply(mirror, slotIndex(2), mirror, slotIndex(0), mirror, slotIndex(1));
        suite.closeList(matrixAt(2), multiplyReference(left, right), 1e-4, "multiply against f64");
        wasm.multiply(slotAddress(0), slotAddress(0), slotAddress(1));
        matrix3.multiply(mirror, slotIndex(0), mirror, slotIndex(0), mirror, slotIndex(1));
        suite.exactList(matrixAt(0), matrixAt(2), "multiply into left");
        wasm.multiply(slotAddress(1), slotAddress(3), slotAddress(1));
        matrix3.multiply(mirror, slotIndex(1), mirror, slotIndex(3), mirror, slotIndex(1));

        wasm.copy(slotAddress(4), slotAddress(3));
        matrix3.copy(mirror, slotIndex(4), mirror, slotIndex(3));
        wasm.transpose(slotAddress(4), slotAddress(4));
        matrix3.transpose(mirror, slotIndex(4), mirror, slotIndex(4));
        suite.exact(matrix3.determinant(mirror, slotIndex(3)), wasm.determinant(slotAddress(3)), "determinant");

        const original = matrixAt(3);
        const succeeded = wasm.inverse(slotAddress(5), slotAddress(3));
        suite.exact(matrix3.inverse(mirror, slotIndex(5), mirror, slotIndex(3)), succeeded, "inverse result");
        if (succeeded === 1 && Math.abs(wasm.determinant(slotAddress(3))) > 1) {
            suite.closeList(multiplyReference(original, matrixAt(5)), [1, 0, 0, 0, 1, 0, 0, 0, 1], 2e-3, "matrix times inverse");
        }
        wasm.inverse(slotAddress(3), slotAddress(3));
        matrix3.inverse(mirror, slotIndex(3), mirror, slotIndex(3));

        const value = [inputs.real(-5, 5), inputs.real(-5, 5), inputs.real(-5, 5)];
        for (const name of ["transform", "transformTranspose"]) {
            matrix3[name](output, 0, mirror, slotIndex(6), ...value);
            suite.exactList(output.subarray(0, 3), asList(wasm[name](slotAddress(6), ...value)), name);
        }
        for (const name of ["transformPoint", "transformDirection"]) {
            matrix3[name](output, 0, mirror, slotIndex(6), value[0], value[1]);
            suite.exactList(output.subarray(0, 2), asList(wasm[name](slotAddress(6), value[0], value[1])), name);
        }

        quaternion.normalize(output, 0, inputs.real(-1, 1), inputs.real(-1, 1), inputs.real(-1, 1), inputs.real(-1, 1));
        const rotation = Array.from(output);
        wasm.fromQuaternion(slotAddress(6), ...rotation);
        matrix3.fromQuaternion(mirror, slotIndex(6), ...rotation);
        quaternion.rotate(output, 0, ...rotation, ...value);
        suite.closeList(asList(wasm.transform(slotAddress(6), ...value)), Array.from(output.subarray(0, 3)), 2e-5, "fromQuaternion agrees with rotate");

        const turn = [Math.fround(Math.cos(value[0])), Math.fround(Math.sin(value[0]))];
        wasm.fromRotationTranslation(slotAddress(7), ...turn, value[1], value[2]);
        matrix3.fromRotationTranslation(mirror, slotIndex(7), ...turn, value[1], value[2]);
        suite.closeList(asList(wasm.transformPoint(slotAddress(7), 1, 0)), [turn[0] + value[1], turn[1] + value[2]], 1e-6, "2D transform of (1, 0)");
        compareMemory("memory after round");
    }
}
