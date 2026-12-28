// arena.test.js: the same allocation sequence in arena.bokki and arena.js gives the same offsets, and buffers reach JavaScript.
import { Inputs, instantiate } from "../support.js";
import * as arena from "../../memory/arena.js";

const POSITIONS = 0;
const INDICES = 1;
const FLAGS = 2;

export default function run(suite) {
    const wasm = instantiate("tests/memory/arena.harness.bokki");
    const heapStart = wasm.heapStart() >>> 0;
    suite.exact(heapStart % 16, 0, "the heap starts at a multiple of 16");

    // Offsets from the start of the heap agree with the JavaScript arena for a random sequence with marks and releases.
    const inputs = new Inputs(11);
    const mirror = arena.createArena(1 << 24);
    wasm.reset();
    const marks = [];
    for (let round = 0; round < 4000; round += 1) {
        const choice = inputs.below(10);
        if (choice < 7) {
            const alignment = 1 << inputs.below(7);
            const byteCount = inputs.below(3000);
            const zeroed = choice < 3;
            const expected = zeroed ? arena.allocateZeroed(mirror, byteCount, alignment) : arena.allocate(mirror, byteCount, alignment);
            const address = (zeroed ? wasm.allocateZeroed(byteCount, alignment) : wasm.allocate(byteCount, alignment)) >>> 0;
            suite.exact(address - heapStart, expected, "offset of a block");
            suite.exact(address % alignment, 0, "alignment of a block");
        } else if (choice < 9 || marks.length === 0) {
            marks.push([wasm.mark() >>> 0, arena.mark(mirror)]);
        } else {
            const [wasmMark, mirrorMark] = marks.pop();
            wasm.release(wasmMark);
            arena.release(mirror, mirrorMark);
        }
        suite.exact(wasm.used() >>> 0, arena.used(mirror), "used");
    }

    // Growth: a block far above the first size of the memory.
    wasm.reset();
    const before = wasm.memory.buffer.byteLength;
    const large = wasm.allocateZeroed(5 << 20, 16) >>> 0;
    suite.truthy(wasm.memory.buffer.byteLength >= large + (5 << 20), "the memory grew to hold the block");
    suite.truthy(wasm.memory.buffer.byteLength > before, "the memory is larger than before");
    suite.exact(wasm.capacity() >>> 0, wasm.memory.buffer.byteLength - heapStart, "capacity");

    // Reused memory comes back zeroed from allocateZeroed.
    new Uint8Array(wasm.memory.buffer, large, 4096).fill(0xAB);
    wasm.reset();
    const again = wasm.allocateZeroed(4096, 16) >>> 0;
    suite.exact(again, large, "reset gives the same address again");
    suite.truthy(new Uint8Array(wasm.memory.buffer, again, 4096).every((value) => value === 0), "zeroed after reuse");

    // Named buffers, as an example uses them.
    const count = 1000;
    wasm.initialize(count);
    const positions = arena.wasmBuffer(wasm, POSITIONS, Float32Array);
    const indices = arena.wasmBuffer(wasm, INDICES, Uint32Array);
    const flags = arena.wasmBuffer(wasm, FLAGS, Uint8Array);
    suite.exact(positions.length, count * 2, "length of positions");
    suite.exact(positions.byteOffset % 16, 0, "positions are aligned to 16");
    suite.exact(indices.byteOffset % 16, 0, "indices are aligned to 16");
    suite.exact(wasm.bufferAddress(9), 0, "an unused number has address 0");
    suite.exact(wasm.bufferAddress(1000), 0, "a number out of range has address 0");

    const mirrorArena = arena.createArena(1 << 16);
    const mirrorPositions = arena.allocateFloats(mirrorArena, count * 2);
    const mirrorIndices = arena.allocateUnsigned(mirrorArena, count);
    const mirrorFlags = arena.allocateBytes(mirrorArena, count);
    arena.register(mirrorArena, POSITIONS, mirrorPositions);
    arena.register(mirrorArena, INDICES, mirrorIndices);
    arena.register(mirrorArena, FLAGS, mirrorFlags);
    suite.exact(arena.bufferAddress(mirrorArena, INDICES), indices.byteOffset - heapStart, "same offset in both backends");
    suite.exact(arena.bufferLength(mirrorArena, FLAGS), wasm.bufferLength(FLAGS), "same length in both backends");

    // A backend switch copies the state across.
    arena.copyBuffers(mirrorArena.buffers, [positions, indices, flags], [POSITIONS, INDICES, FLAGS]);
    for (let index = 0; index < count; index += 97) {
        suite.exact(mirrorPositions[index * 2 + 1], index * 0.5, "copied position");
        suite.exact(mirrorIndices[index], index * 3, "copied index");
        suite.exact(mirrorFlags[index], index & 0xFF, "copied flag");
    }
    mirrorPositions[5] = 123.5;
    arena.copyBuffer(positions, mirrorPositions);
    suite.exact(positions[5], 123.5, "copied back");
}
