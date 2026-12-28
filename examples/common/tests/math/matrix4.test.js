// matrix4.test.js: matrix4.bokki against matrix4.js bit for bit through memory, and against f64 reference arithmetic.
import { Inputs, asList, instantiate, reserve } from "../support.js";
import * as matrix4 from "../../math/matrix4.js";
import * as quaternion from "../../math/quaternion.js";

const BASE = 65536 + 1024 + 4;
const SLOTS = 9;
const SLOT_FLOATS = 16;
const ROUNDS = 2000;
const IDENTITY = [1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1];

// The base address is deliberately not a multiple of 16: matrices need no alignment.
function slotAddress(slot) {
    return BASE + slot * SLOT_FLOATS * 4;
}

function slotIndex(slot) {
    return slotAddress(slot) >> 2;
}

function multiplyReference(left, right) {
    const product = new Array(16);
    for (let column = 0; column < 4; column += 1) {
        for (let row = 0; row < 4; row += 1) {
            let sum = 0;
            for (let inner = 0; inner < 4; inner += 1) {
                sum += left[inner * 4 + row] * right[column * 4 + inner];
            }
            product[column * 4 + row] = sum;
        }
    }
    return product;
}

export default function run(suite) {
    const wasm = instantiate("math/matrix4.bokki");
    reserve(wasm.memory, 3 * 65536);
    const memory = new Float32Array(wasm.memory.buffer);
    const mirror = new Float32Array(memory.length);
    const inputs = new Inputs(8);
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
        return Array.from(memory.subarray(slotIndex(slot), slotIndex(slot) + 16));
    }

    wasm.identity(slotAddress(0));
    suite.exactList(matrixAt(0), IDENTITY, "identity");
    suite.exact(wasm.determinant(slotAddress(0)), 1, "determinant of identity");
    memory.set([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16], slotIndex(1));
    wasm.transpose(slotAddress(2), slotAddress(1));
    suite.exactList(matrixAt(2), [1, 5, 9, 13, 2, 6, 10, 14, 3, 7, 11, 15, 4, 8, 12, 16], "transpose");
    suite.exactList(asList(wasm.transformPoint(slotAddress(1), 0, 0, 0)), [13, 14, 15], "transformPoint of the origin is the translation");
    suite.exactList(asList(wasm.transform(slotAddress(1), 0, 1, 0, 0)), [5, 6, 7, 8], "transform picks the second column");
    suite.exact(wasm.inverse(slotAddress(3), slotAddress(1)), 0, "inverse of a singular matrix fails");
    wasm.multiply(slotAddress(3), slotAddress(1), slotAddress(0));
    suite.exactList(matrixAt(3), matrixAt(1), "matrix times identity");

    for (let round = 0; round < ROUNDS; round += 1) {
        randomize(-4, 4);
        const left = matrixAt(0);
        const right = matrixAt(1);

        wasm.multiply(slotAddress(2), slotAddress(0), slotAddress(1));
        matrix4.multiply(mirror, slotIndex(2), mirror, slotIndex(0), mirror, slotIndex(1));
        suite.closeList(matrixAt(2), multiplyReference(left, right), 1e-4, "multiply against f64");
        wasm.multiply(slotAddress(0), slotAddress(0), slotAddress(1));
        matrix4.multiply(mirror, slotIndex(0), mirror, slotIndex(0), mirror, slotIndex(1));
        suite.exactList(matrixAt(0), matrixAt(2), "multiply into left");
        wasm.multiply(slotAddress(1), slotAddress(3), slotAddress(1));
        matrix4.multiply(mirror, slotIndex(1), mirror, slotIndex(3), mirror, slotIndex(1));

        wasm.copy(slotAddress(4), slotAddress(3));
        matrix4.copy(mirror, slotIndex(4), mirror, slotIndex(3));
        wasm.transpose(slotAddress(4), slotAddress(4));
        matrix4.transpose(mirror, slotIndex(4), mirror, slotIndex(4));
        suite.exact(matrix4.determinant(mirror, slotIndex(3)), wasm.determinant(slotAddress(3)), "determinant");

        const original = matrixAt(3);
        const succeeded = wasm.inverse(slotAddress(5), slotAddress(3));
        suite.exact(matrix4.inverse(mirror, slotIndex(5), mirror, slotIndex(3)), succeeded, "inverse result");
        if (succeeded === 1 && Math.abs(wasm.determinant(slotAddress(3))) > 4) {
            suite.closeList(multiplyReference(original, matrixAt(5)), IDENTITY, 5e-3, "matrix times inverse");
        }
        wasm.inverse(slotAddress(3), slotAddress(3));
        matrix4.inverse(mirror, slotIndex(3), mirror, slotIndex(3));

        const value = [inputs.real(-5, 5), inputs.real(-5, 5), inputs.real(-5, 5), inputs.real(-5, 5)];
        for (const name of ["transformPoint", "transformDirection"]) {
            matrix4[name](output, 0, mirror, slotIndex(6), value[0], value[1], value[2]);
            suite.exactList(output.subarray(0, 3), asList(wasm[name](slotAddress(6), value[0], value[1], value[2])), name);
        }
        matrix4.transform(output, 0, mirror, slotIndex(6), ...value);
        suite.exactList(output, asList(wasm.transform(slotAddress(6), ...value)), "transform");

        quaternion.normalize(output, 0, inputs.real(-1, 1), inputs.real(-1, 1), inputs.real(-1, 1), inputs.real(-1, 1));
        const rotation = Array.from(output);
        const translation = [inputs.real(-9, 9), inputs.real(-9, 9), inputs.real(-9, 9)];
        const scaling = [inputs.real(0.5, 3), inputs.real(0.5, 3), inputs.real(0.5, 3)];
        wasm.fromRotationTranslation(slotAddress(6), ...rotation, ...translation);
        matrix4.fromRotationTranslation(mirror, slotIndex(6), ...rotation, ...translation);
        quaternion.rotate(output, 0, ...rotation, value[0], value[1], value[2]);
        const moved = [output[0] + translation[0], output[1] + translation[1], output[2] + translation[2]];
        suite.closeList(asList(wasm.transformPoint(slotAddress(6), value[0], value[1], value[2])), moved, 3e-5, "fromRotationTranslation agrees with rotate");

        wasm.fromTranslationRotationScale(slotAddress(7), ...translation, ...rotation, ...scaling);
        matrix4.fromTranslationRotationScale(mirror, slotIndex(7), ...translation, ...rotation, ...scaling);
        quaternion.rotate(output, 0, ...rotation, value[0] * scaling[0], value[1] * scaling[1], value[2] * scaling[2]);
        const placed = [output[0] + translation[0], output[1] + translation[1], output[2] + translation[2]];
        suite.closeList(asList(wasm.transformPoint(slotAddress(7), value[0], value[1], value[2])), placed, 5e-5, "fromTranslationRotationScale");

        suite.exact(matrix4.inverseAffine(mirror, slotIndex(8), mirror, slotIndex(7)), wasm.inverseAffine(slotAddress(8), slotAddress(7)), "inverseAffine result");
        suite.closeList(multiplyReference(matrixAt(7), matrixAt(8)), IDENTITY, 1e-4, "transform times inverseAffine");
        wasm.inverse(slotAddress(7), slotAddress(7));
        matrix4.inverse(mirror, slotIndex(7), mirror, slotIndex(7));
        suite.closeList(matrixAt(7), matrixAt(8), 1e-4, "inverse agrees with inverseAffine");
        wasm.inverseAffine(slotAddress(6), slotAddress(6));
        matrix4.inverseAffine(mirror, slotIndex(6), mirror, slotIndex(6));
        compareMemory("memory after round");
    }
}
