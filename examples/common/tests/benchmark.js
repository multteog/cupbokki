// benchmark.js: times a few representative kernels in bokki (WebAssembly) and in JavaScript and prints a table.
// node examples/common/tests/benchmark.js [filter] [-- extra cupbokki arguments such as --inline-limit 256]
//
// Every kernel runs its whole loop inside one call, so the JavaScript-to-WebAssembly boundary is crossed once.
// Inputs are restored before every run; the time is the fastest of RUNS runs after WARMUPS untimed ones.
// "same" tells whether both backends produced the same result bits.
import { Inputs, instantiate } from "./support.js";
import * as simd from "../math/simd.js";
import * as matrix4 from "../math/matrix4.js";
import * as trigonometry from "../math/trigonometry.js";
import * as random from "../random/random.js";
import * as binaryHeap from "../collections/binary_heap.js";
import * as sort from "../collections/sort.js";
import * as uniformGrid2 from "../collections/uniform_grid2.js";
import * as uniformGrid3 from "../collections/uniform_grid3.js";
import * as ray3 from "../geometry/ray3.js";

const WARMUPS = 4;
const RUNS = 12;
const fround = Math.fround;

const separator = process.argv.indexOf("--");
const extraArguments = separator < 0 ? [] : process.argv.slice(separator + 1);
const filter = separator === 2 || process.argv.length < 3 ? "" : process.argv[2];

const wasm = instantiate("tests/benchmark.harness.bokki", {}, extraArguments);
const inputs = new Inputs(2026);

// Buffers exist twice with the same layout: in the WebAssembly memory and as plain typed arrays for JavaScript.
const pending = [];
function floats(count) {
    const entry = { address: wasm.allocateFloats(count) >>> 0, count, ViewType: Float32Array, inside: null, outside: new Float32Array(count) };
    pending.push(entry);
    return entry;
}
function unsigned(count) {
    const entry = { address: wasm.allocateUnsigned(count) >>> 0, count, ViewType: Uint32Array, inside: null, outside: new Uint32Array(count) };
    pending.push(entry);
    return entry;
}
// Views are made after the last allocation, because growing the memory detaches earlier ones.
function finishAllocation() {
    for (const entry of pending) {
        entry.inside = new entry.ViewType(wasm.memory.buffer, entry.address, entry.count);
    }
}
function load(entry, values) {
    entry.inside.set(values);
    entry.outside.set(values);
}
function sameBytes(entry) {
    const inside = new Uint8Array(entry.inside.buffer, entry.inside.byteOffset, entry.inside.byteLength);
    const outside = new Uint8Array(entry.outside.buffer, entry.outside.byteOffset, entry.outside.byteLength);
    for (let index = 0; index < inside.length; index += 1) {
        if (inside[index] !== outside[index]) {
            return false;
        }
    }
    return true;
}

const MILLION = 1000000;
const POINTS = 100000;

// ---- inputs ----
const realsA = inputs.fillReals(new Float32Array(MILLION), -1, 1);
const realsB = inputs.fillReals(new Float32Array(MILLION), -1, 1);
const realsC = inputs.fillReals(new Float32Array(MILLION), -1, 1);
const sortKeys = inputs.fillUnsigned(new Uint32Array(MILLION));
const sortValues = new Uint32Array(MILLION).map((unused, index) => index);
const floatKeys = inputs.fillReals(new Float32Array(MILLION), 0, 1000);

const arrayA = floats(MILLION);
const arrayB = floats(MILLION);
const arrayC = floats(MILLION);
const keys = unsigned(MILLION);
const values = unsigned(MILLION);
const scratchKeys = unsigned(MILLION);
const scratchValues = unsigned(MILLION);
const heapKeys = floats(MILLION);
const heapValues = unsigned(MILLION);

// 100k points, about 4 per cell in 2D (158 x 158 cells of size 1) and about 3 per cell in 3D (32 cubed cells of size 1).
const GRID2_SIDE = 158;
const GRID3_SIDE = 32;
const QUERY_LIMIT = 256;
const points2X = inputs.fillReals(new Float32Array(POINTS), 0, GRID2_SIDE);
const points2Y = inputs.fillReals(new Float32Array(POINTS), 0, GRID2_SIDE);
const points3X = inputs.fillReals(new Float32Array(POINTS), 0, GRID3_SIDE);
const points3Y = inputs.fillReals(new Float32Array(POINTS), 0, GRID3_SIDE);
const points3Z = inputs.fillReals(new Float32Array(POINTS), 0, GRID3_SIDE);
const pointsX = floats(POINTS);
const pointsY = floats(POINTS);
const pointsZ = floats(POINTS);
const cellStart = unsigned(GRID2_SIDE * GRID2_SIDE + GRID3_SIDE * GRID3_SIDE * GRID3_SIDE + 2);
const cellItems = unsigned(POINTS);
const itemCell = unsigned(POINTS);
const results = unsigned(QUERY_LIMIT);

// 1000 rays against 1000 triangles: rays start in front of a slab of random triangles and point into it.
const RAYS = 1000;
const TRIANGLES = 1000;
const rayValues = new Float32Array(RAYS * 6);
for (let index = 0; index < RAYS; index += 1) {
    rayValues.set([inputs.real(-5, 5), inputs.real(-5, 5), -20, inputs.real(-0.2, 0.2), inputs.real(-0.2, 0.2), 1], index * 6);
}
const triangleValues = new Float32Array(TRIANGLES * 9);
for (let index = 0; index < TRIANGLES; index += 1) {
    const middle = [inputs.real(-6, 6), inputs.real(-6, 6), inputs.real(-5, 5)];
    for (let corner = 0; corner < 3; corner += 1) {
        triangleValues.set(middle.map((value) => fround(value + inputs.real(-1, 1))), index * 9 + corner * 3);
    }
}
const rays = floats(RAYS * 6);
const triangles = floats(TRIANGLES * 9);

// 100k matrices close to the identity, so a long product stays finite.
const MATRICES = 100000;
const matrixValues = new Float32Array(MATRICES * 16);
for (let index = 0; index < MATRICES; index += 1) {
    for (let element = 0; element < 16; element += 1) {
        matrixValues[index * 16 + element] = (element % 5 === 0 ? 1 : 0) + inputs.real(-0.001, 0.001);
    }
}
const matrices = floats(MATRICES * 16);
const accumulator = floats(16);
const angles = inputs.fillReals(new Float32Array(MILLION), -100, 100);
finishAllocation();
load(rays, rayValues);
load(triangles, triangleValues);
load(matrices, matrixValues);

// ---- JavaScript kernels that have no single module function ----
function addScaledNatural(target, source, factor, count) {
    for (let index = 0; index < count; index += 1) {
        target[index] += source[index] * factor;
    }
}

function dotNatural(left, right, count) {
    let total = 0;
    for (let index = 0; index < count; index += 1) {
        total += left[index] * right[index];
    }
    return total;
}

const jsHeap = new binaryHeap.BinaryHeap();
function heapPushPop(keyList, count, heapKeyStorage, heapValueStorage) {
    binaryHeap.initialize(jsHeap, heapKeyStorage, heapValueStorage, count);
    for (let index = 0; index < count; index += 1) {
        binaryHeap.push(jsHeap, keyList[index], index);
    }
    let checksum = 0;
    while (!binaryHeap.isEmpty(jsHeap)) {
        checksum = (Math.imul(checksum, 31) + binaryHeap.pop(jsHeap)) | 0;
    }
    return checksum;
}

const jsGrid2 = new uniformGrid2.UniformGrid2();
function gridBuild2(positionsX, positionsY, count) {
    uniformGrid2.initialize(jsGrid2, 0, 0, 1, GRID2_SIDE, GRID2_SIDE, cellStart.outside, cellItems.outside, itemCell.outside, count);
    uniformGrid2.build(jsGrid2, positionsX, positionsY, count);
}
function gridNeighbors2(positionsX, positionsY, count, radius) {
    gridBuild2(positionsX, positionsY, count);
    let total = 0;
    for (let index = 0; index < count; index += 1) {
        total += uniformGrid2.queryCircle(jsGrid2, positionsX[index], positionsY[index], radius, positionsX, positionsY, results.outside, QUERY_LIMIT);
    }
    return total;
}

const jsGrid3 = new uniformGrid3.UniformGrid3();
function gridNeighbors3(positionsX, positionsY, positionsZ, count, radius) {
    uniformGrid3.initialize(jsGrid3, 0, 0, 0, 1, GRID3_SIDE, GRID3_SIDE, GRID3_SIDE, cellStart.outside, cellItems.outside, itemCell.outside, count);
    uniformGrid3.build(jsGrid3, positionsX, positionsY, positionsZ, count);
    let total = 0;
    for (let index = 0; index < count; index += 1) {
        total += uniformGrid3.querySphere(jsGrid3, positionsX[index], positionsY[index], positionsZ[index], radius,
            positionsX, positionsY, positionsZ, results.outside, QUERY_LIMIT);
    }
    return total;
}

function rayTriangles(rayList, rayCount, triangleList, triangleCount) {
    let total = 0;
    for (let rayIndex = 0; rayIndex < rayCount; rayIndex += 1) {
        const ray = rayIndex * 6;
        const originX = rayList[ray];
        const originY = rayList[ray + 1];
        const originZ = rayList[ray + 2];
        const directionX = rayList[ray + 3];
        const directionY = rayList[ray + 4];
        const directionZ = rayList[ray + 5];
        let nearest = Infinity;
        for (let triangleIndex = 0; triangleIndex < triangleCount; triangleIndex += 1) {
            const corner = triangleIndex * 9;
            nearest = Math.min(nearest, ray3.intersectTriangle(originX, originY, originZ, directionX, directionY, directionZ,
                triangleList[corner], triangleList[corner + 1], triangleList[corner + 2],
                triangleList[corner + 3], triangleList[corner + 4], triangleList[corner + 5],
                triangleList[corner + 6], triangleList[corner + 7], triangleList[corner + 8]));
        }
        if (nearest < Infinity) {
            total = fround(total + nearest);
        }
    }
    return total;
}

// The same Möller–Trumbore loop as a JavaScript programmer writes it without thinking about f32: double arithmetic, no Math.fround.
function rayTrianglesNatural(rayList, rayCount, triangleList, triangleCount) {
    let total = 0;
    for (let rayIndex = 0; rayIndex < rayCount; rayIndex += 1) {
        const ray = rayIndex * 6;
        const originX = rayList[ray];
        const originY = rayList[ray + 1];
        const originZ = rayList[ray + 2];
        const directionX = rayList[ray + 3];
        const directionY = rayList[ray + 4];
        const directionZ = rayList[ray + 5];
        let nearest = Infinity;
        for (let triangleIndex = 0; triangleIndex < triangleCount; triangleIndex += 1) {
            const corner = triangleIndex * 9;
            const firstX = triangleList[corner];
            const firstY = triangleList[corner + 1];
            const firstZ = triangleList[corner + 2];
            const edgeOneX = triangleList[corner + 3] - firstX;
            const edgeOneY = triangleList[corner + 4] - firstY;
            const edgeOneZ = triangleList[corner + 5] - firstZ;
            const edgeTwoX = triangleList[corner + 6] - firstX;
            const edgeTwoY = triangleList[corner + 7] - firstY;
            const edgeTwoZ = triangleList[corner + 8] - firstZ;
            const crossX = directionY * edgeTwoZ - directionZ * edgeTwoY;
            const crossY = directionZ * edgeTwoX - directionX * edgeTwoZ;
            const crossZ = directionX * edgeTwoY - directionY * edgeTwoX;
            const determinant = edgeOneX * crossX + edgeOneY * crossY + edgeOneZ * crossZ;
            if (Math.abs(determinant) <= 1e-12) {
                continue;
            }
            const inverse = 1 / determinant;
            const offsetX = originX - firstX;
            const offsetY = originY - firstY;
            const offsetZ = originZ - firstZ;
            const u = (offsetX * crossX + offsetY * crossY + offsetZ * crossZ) * inverse;
            if (u < 0 || u > 1) {
                continue;
            }
            const secondCrossX = offsetY * edgeOneZ - offsetZ * edgeOneY;
            const secondCrossY = offsetZ * edgeOneX - offsetX * edgeOneZ;
            const secondCrossZ = offsetX * edgeOneY - offsetY * edgeOneX;
            const v = (directionX * secondCrossX + directionY * secondCrossY + directionZ * secondCrossZ) * inverse;
            if (v < 0 || u + v > 1) {
                continue;
            }
            const distance = (edgeTwoX * secondCrossX + edgeTwoY * secondCrossY + edgeTwoZ * secondCrossZ) * inverse;
            if (distance >= 0 && distance < nearest) {
                nearest = distance;
            }
        }
        if (nearest < Infinity) {
            total += nearest;
        }
    }
    return total;
}

function matrixChain(accumulatorView, matrixList, count) {
    for (let index = 0; index < count; index += 1) {
        matrix4.multiply(accumulatorView, 0, accumulatorView, 0, matrixList, index * 16);
    }
}

function sineSum(angleList, count) {
    let total = 0;
    for (let index = 0; index < count; index += 1) {
        total = fround(total + trigonometry.sin(angleList[index]));
    }
    return total;
}

function sineSumNatural(angleList, count) {
    let total = 0;
    for (let index = 0; index < count; index += 1) {
        total += Math.sin(angleList[index]);
    }
    return total;
}

const jsGenerator = new Uint32Array(4);
function randomFill(seedValue, target, count) {
    random.seed(jsGenerator, seedValue);
    random.fillFloats(jsGenerator, target, count, 0, 1);
}

const IDENTITY = [1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1];
const NEIGHBOR_RADIUS = 1;

// ---- the table: name, restore inputs, WebAssembly run, JavaScript run, natural JavaScript run or null, compare ----
const kernels = [
    {
        name: "simd.addScaled, 1M f32",
        prepare() { load(arrayA, realsA); load(arrayB, realsB); },
        wasm: () => wasm.addScaled(arrayA.address, arrayB.address, 0.5, MILLION),
        mirror: () => simd.addScaled(arrayA.outside, arrayB.outside, 0.5, MILLION),
        natural: () => addScaledNatural(arrayA.outside, arrayB.outside, 0.5, MILLION),
        same: () => sameBytes(arrayA),
    },
    {
        name: "addScaled without f32x4, 1M f32",
        prepare() { load(arrayA, realsA); load(arrayB, realsB); },
        wasm: () => wasm.addScaledScalar(arrayA.address, arrayB.address, 0.5, MILLION),
        mirror: () => simd.addScaled(arrayA.outside, arrayB.outside, 0.5, MILLION),
        natural: null,
        same: () => sameBytes(arrayA),
    },
    {
        name: "simd.dot, 1M f32",
        prepare() { load(arrayA, realsA); load(arrayB, realsB); },
        wasm: () => wasm.dot(arrayA.address, arrayB.address, MILLION),
        mirror: () => simd.dot(arrayA.outside, arrayB.outside, MILLION),
        natural: () => dotNatural(arrayA.outside, arrayB.outside, MILLION),
        same: null,
    },
    {
        name: "simd.integrate, 1M f32",
        prepare() { load(arrayA, realsA); load(arrayB, realsB); load(arrayC, realsC); },
        wasm: () => wasm.integrate(arrayA.address, arrayB.address, arrayC.address, 0.016, MILLION),
        mirror: () => simd.integrate(arrayA.outside, arrayB.outside, arrayC.outside, 0.016, MILLION),
        natural: null,
        same: () => sameBytes(arrayA) && sameBytes(arrayB),
    },
    {
        name: "sort.radixSort, 1M u32 + payload",
        prepare() { load(keys, sortKeys); load(values, sortValues); },
        wasm: () => wasm.radixSort(keys.address, values.address, scratchKeys.address, scratchValues.address, MILLION),
        mirror: () => sort.radixSort(keys.outside, values.outside, scratchKeys.outside, scratchValues.outside, MILLION),
        natural: null,
        same: () => sameBytes(keys) && sameBytes(values),
    },
    {
        name: "sort.quickSortFloat, 1M f32 + payload",
        prepare() { load(arrayA, floatKeys); load(values, sortValues); },
        wasm: () => wasm.quickSortFloat(arrayA.address, values.address, MILLION),
        mirror: () => sort.quickSortFloat(arrayA.outside, values.outside, MILLION),
        natural: null,
        same: () => sameBytes(arrayA) && sameBytes(values),
    },
    {
        name: "binaryHeap push 1M, pop 1M",
        prepare() { load(arrayA, floatKeys); },
        wasm: () => wasm.heapPushPop(arrayA.address, MILLION, heapKeys.address, heapValues.address),
        mirror: () => heapPushPop(arrayA.outside, MILLION, heapKeys.outside, heapValues.outside),
        natural: null,
        same: null,
    },
    {
        name: "uniformGrid2.build, 100k points",
        prepare() { load(pointsX, points2X); load(pointsY, points2Y); },
        wasm: () => wasm.gridBuild2(pointsX.address, pointsY.address, POINTS, 1, GRID2_SIDE, GRID2_SIDE, cellStart.address, cellItems.address, itemCell.address),
        mirror: () => gridBuild2(pointsX.outside, pointsY.outside, POINTS),
        natural: null,
        same: () => sameBytes(cellItems),
    },
    {
        name: "uniformGrid2 build + 100k queryCircle",
        prepare() { load(pointsX, points2X); load(pointsY, points2Y); },
        wasm: () => wasm.gridNeighbors2(pointsX.address, pointsY.address, POINTS, 1, GRID2_SIDE, GRID2_SIDE, NEIGHBOR_RADIUS,
            cellStart.address, cellItems.address, itemCell.address, results.address, QUERY_LIMIT),
        mirror: () => gridNeighbors2(pointsX.outside, pointsY.outside, POINTS, NEIGHBOR_RADIUS),
        natural: null,
        same: null,
    },
    {
        name: "uniformGrid3 build + 100k querySphere",
        prepare() { load(pointsX, points3X); load(pointsY, points3Y); load(pointsZ, points3Z); },
        wasm: () => wasm.gridNeighbors3(pointsX.address, pointsY.address, pointsZ.address, POINTS, 1, GRID3_SIDE, NEIGHBOR_RADIUS,
            cellStart.address, cellItems.address, itemCell.address, results.address, QUERY_LIMIT),
        mirror: () => gridNeighbors3(pointsX.outside, pointsY.outside, pointsZ.outside, POINTS, NEIGHBOR_RADIUS),
        natural: null,
        same: null,
    },
    {
        name: "ray3.intersectTriangle, 1000 x 1000",
        prepare() {},
        wasm: () => wasm.rayTriangles(rays.address, RAYS, triangles.address, TRIANGLES),
        mirror: () => rayTriangles(rays.outside, RAYS, triangles.outside, TRIANGLES),
        natural: () => rayTrianglesNatural(rays.outside, RAYS, triangles.outside, TRIANGLES),
        same: null,
    },
    {
        name: "matrix4.multiply chain, 100k",
        prepare() { load(accumulator, IDENTITY); },
        wasm: () => wasm.matrixChain(accumulator.address, matrices.address, MATRICES),
        mirror: () => matrixChain(accumulator.outside, matrices.outside, MATRICES),
        natural: null,
        same: () => sameBytes(accumulator),
    },
    {
        name: "trigonometry.sin sum, 1M",
        prepare() { load(arrayA, angles); },
        wasm: () => wasm.sineSum(arrayA.address, MILLION),
        mirror: () => sineSum(arrayA.outside, MILLION),
        natural: () => sineSumNatural(arrayA.outside, MILLION),
        same: null,
    },
    {
        name: "random.fillFloats, 1M",
        prepare() {},
        wasm: () => wasm.randomFill(99, arrayA.address, MILLION),
        mirror: () => randomFill(99, arrayA.outside, MILLION),
        natural: null,
        same: () => sameBytes(arrayA),
    },
];

function measure(kernel, run) {
    let fastest = Infinity;
    let result = 0;
    for (let round = 0; round < WARMUPS + RUNS; round += 1) {
        kernel.prepare();
        const start = performance.now();
        result = run();
        const elapsed = performance.now() - start;
        if (round >= WARMUPS && elapsed < fastest) {
            fastest = elapsed;
        }
    }
    return { fastest, result };
}

const rows = [];
for (const kernel of kernels) {
    if (!kernel.name.includes(filter)) {
        continue;
    }
    // The natural variant runs first: it leaves the buffers in a state that is not compared.
    const natural = kernel.natural === null ? null : measure(kernel, kernel.natural);
    const mirror = measure(kernel, kernel.mirror);
    const fromWasm = measure(kernel, kernel.wasm);
    let same = Object.is(mirror.result, fromWasm.result);
    if (kernel.same !== null) {
        // Both backends run once more from the same inputs, so that the buffers they leave behind can be compared.
        kernel.prepare();
        kernel.mirror();
        kernel.wasm();
        same = kernel.same();
    }
    rows.push({
        kernel: kernel.name,
        wasm: fromWasm.fastest.toFixed(2),
        js: mirror.fastest.toFixed(2),
        "js / wasm": (mirror.fastest / fromWasm.fastest).toFixed(2),
        "js natural": natural === null ? "" : natural.fastest.toFixed(2),
        "natural / wasm": natural === null ? "" : (natural.fastest / fromWasm.fastest).toFixed(2),
        same: same ? "yes" : "NO",
    });
}

console.log(`Node ${process.version}, ${process.platform} ${process.arch}; milliseconds, fastest of ${RUNS} runs after ${WARMUPS} warm-ups`);
console.log(`cupbokki arguments: ${extraArguments.length === 0 ? "(defaults)" : extraArguments.join(" ")}`);
console.log(`"js" is the bit-exact mirror in examples/common; "js natural" is the same kernel in double arithmetic without Math.fround.`);
const columns = ["kernel", "wasm", "js", "js / wasm", "js natural", "natural / wasm", "same"];
const widths = columns.map((column) => Math.max(column.length, ...rows.map((row) => row[column].length)));
const line = (cells) => cells.map((cell, index) => (index === 0 ? cell.padEnd(widths[index]) : cell.padStart(widths[index]))).join("  ");
console.log(line(columns));
console.log(widths.map((width) => "-".repeat(width)).join("  "));
for (const row of rows) {
    console.log(line(columns.map((column) => row[column])));
}
if (rows.some((row) => row.same === "NO")) {
    process.exitCode = 1;
}
