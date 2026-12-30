// hierarchy3.js: the mirror of hierarchy3.bokki — the same arrays, the same layouts, the same tree; a hierarchy is an object of typed arrays.
// The decisions of the build (bins, costs) repeat the single-precision arithmetic of the WebAssembly side with Math.fround.
const fround = Math.fround;

export const NODE_WORDS = 16;
export const TRIANGLE_FLOATS = 9;
export const BOUNDS_FLOATS = 8;
export const CENTER_FLOATS = 4;
export const PACKED_ARRAYS = 9;
export const LEAF_TRIANGLES = 4;

const BIN_COUNT = 8;
const ALL_BINS = 24;
const BIN_SCALE = fround(7.992);
const HALVING_DEPTH = 40;
const TASK_WORDS = 4;

const binMinimum = new Float32Array(ALL_BINS * 4);
const binMaximum = new Float32Array(ALL_BINS * 4);
const binCount = new Uint32Array(ALL_BINS);
const suffixArea = new Float32Array(BIN_COUNT);
const suffixCount = new Uint32Array(BIN_COUNT);
const splitOrigin = new Float32Array(4);
const splitScale = new Float32Array(4);
const tasks = new Uint32Array(512);
const sideBounds = new Float32Array(12);

export function createHierarchy(triangleCapacity) {
    const nodeCapacity = Math.max(1, triangleCapacity);
    const nodes = new Float32Array(nodeCapacity * NODE_WORDS);
    // Keep four guard slots for the last leaf. An odd multiple of 128
    // bytes keeps the nine planes at the same line offset while avoiding
    // a power-of-two stride for large arrays. Padding costs at most 63
    // extra floats per plane.
    const packedStride = ((triangleCapacity + 4 + 31) & ~31) | 32;
    return {
        vertices: new Float32Array(triangleCapacity * TRIANGLE_FLOATS + 4),
        triangleCapacity,
        triangleCount: 0,
        bounds: new Float32Array(triangleCapacity * BOUNDS_FLOATS + 4),
        order: new Uint32Array(triangleCapacity + 4),
        nodes,
        nodeWords: new Int32Array(nodes.buffer),
        nodeCount: 0,
        packed: new Float32Array(packedStride * PACKED_ARRAYS),
        packedStride,
        deepestLevel: 0,
    };
}

// Build borrows packed storage until the final partition. Never write centers during refit.
function computeBounds(hierarchy, staticCount, centers) {
    const { vertices, bounds, triangleCount } = hierarchy;
    for (let triangle = staticCount; triangle < triangleCount; triangle += 1) {
        const vertex = triangle * TRIANGLE_FLOATS;
        const box = triangle * BOUNDS_FLOATS;
        const center = triangle * CENTER_FLOATS;
        for (let axis = 0; axis < 3; axis += 1) {
            const first = vertices[vertex + axis];
            const second = vertices[vertex + 3 + axis];
            const third = vertices[vertex + 6 + axis];
            const lowest = Math.min(first, second, third);
            const highest = Math.max(first, second, third);
            bounds[box + axis] = lowest;
            bounds[box + 4 + axis] = highest;
            if (centers) centers[center + axis] = lowest + highest;
        }
    }
}

function halfArea(lowestX, lowestY, lowestZ, highestX, highestY, highestZ) {
    const extentX = fround(highestX - lowestX);
    const extentY = fround(highestY - lowestY);
    const extentZ = fround(highestZ - lowestZ);
    return fround(fround(fround(extentX * extentY) + fround(extentY * extentZ)) + fround(extentZ * extentX));
}

function leafReference(firstSlot, count) {
    return ~((firstSlot << 3) | count);
}

function pushTask(taskCount, node, first, count, level) {
    const task = taskCount * TASK_WORDS;
    tasks[task] = node;
    tasks[task + 1] = first;
    tasks[task + 2] = count;
    tasks[task + 3] = level;
}

function growBin(bin, lowestX, lowestY, lowestZ, highestX, highestY, highestZ) {
    const entry = bin * 4;
    binCount[bin] += 1;
    if (lowestX < binMinimum[entry]) { binMinimum[entry] = lowestX; }
    if (lowestY < binMinimum[entry + 1]) { binMinimum[entry + 1] = lowestY; }
    if (lowestZ < binMinimum[entry + 2]) { binMinimum[entry + 2] = lowestZ; }
    if (highestX > binMaximum[entry]) { binMaximum[entry] = highestX; }
    if (highestY > binMaximum[entry + 1]) { binMaximum[entry + 1] = highestY; }
    if (highestZ > binMaximum[entry + 2]) { binMaximum[entry + 2] = highestZ; }
}

function fillBins(hierarchy, first, count) {
    const { bounds, packed: centers, order } = hierarchy;
    const assignments = hierarchy.triangleCount * CENTER_FLOATS;
    binCount.fill(0);
    binMinimum.fill(Infinity);
    binMaximum.fill(-Infinity);
    const originX = splitOrigin[0];
    const originY = splitOrigin[1];
    const originZ = splitOrigin[2];
    const scaleX = splitScale[0];
    const scaleY = splitScale[1];
    const scaleZ = splitScale[2];
    const end = first + count;
    for (let slot = first; slot < end; slot += 1) {
        const triangle = order[slot];
        const center = triangle * CENTER_FLOATS;
        const box = triangle * BOUNDS_FLOATS;
        const lowestX = bounds[box];
        const lowestY = bounds[box + 1];
        const lowestZ = bounds[box + 2];
        const highestX = bounds[box + 4];
        const highestY = bounds[box + 5];
        const highestZ = bounds[box + 6];
        const binX = fround(fround(centers[center] - originX) * scaleX) | 0;
        const binY = BIN_COUNT + (fround(fround(centers[center + 1] - originY) * scaleY) | 0);
        const binZ = BIN_COUNT * 2 + (fround(fround(centers[center + 2] - originZ) * scaleZ) | 0);
        const offset = assignments + slot * 4;
        hierarchy.packed[offset] = binX;
        hierarchy.packed[offset + 1] = binY - BIN_COUNT;
        hierarchy.packed[offset + 2] = binZ - BIN_COUNT * 2;
        growBin(binX, lowestX, lowestY, lowestZ, highestX, highestY, highestZ);
        growBin(binY, lowestX, lowestY, lowestZ, highestX, highestY, highestZ);
        growBin(binZ, lowestX, lowestY, lowestZ, highestX, highestY, highestZ);
    }
}

function findBestSplit() {
    let bestCost = Infinity;
    let bestSplit = 0;
    for (let axis = 0; axis < 3; axis += 1) {
        const base = axis * BIN_COUNT;
        let lowestX = Infinity;
        let lowestY = Infinity;
        let lowestZ = Infinity;
        let highestX = -Infinity;
        let highestY = -Infinity;
        let highestZ = -Infinity;
        let count = 0;
        for (let bin = BIN_COUNT - 1; bin >= 1; bin -= 1) {
            const entry = (base + bin) * 4;
            lowestX = Math.min(lowestX, binMinimum[entry]);
            lowestY = Math.min(lowestY, binMinimum[entry + 1]);
            lowestZ = Math.min(lowestZ, binMinimum[entry + 2]);
            highestX = Math.max(highestX, binMaximum[entry]);
            highestY = Math.max(highestY, binMaximum[entry + 1]);
            highestZ = Math.max(highestZ, binMaximum[entry + 2]);
            count += binCount[base + bin];
            suffixArea[bin] = halfArea(lowestX, lowestY, lowestZ, highestX, highestY, highestZ);
            suffixCount[bin] = count;
        }
        lowestX = Infinity;
        lowestY = Infinity;
        lowestZ = Infinity;
        highestX = -Infinity;
        highestY = -Infinity;
        highestZ = -Infinity;
        count = 0;
        for (let bin = 1; bin < BIN_COUNT; bin += 1) {
            const entry = (base + bin - 1) * 4;
            lowestX = Math.min(lowestX, binMinimum[entry]);
            lowestY = Math.min(lowestY, binMinimum[entry + 1]);
            lowestZ = Math.min(lowestZ, binMinimum[entry + 2]);
            highestX = Math.max(highestX, binMaximum[entry]);
            highestY = Math.max(highestY, binMaximum[entry + 1]);
            highestZ = Math.max(highestZ, binMaximum[entry + 2]);
            count += binCount[base + bin - 1];
            if (count > 0 && suffixCount[bin] > 0) {
                const cost = fround(fround(halfArea(lowestX, lowestY, lowestZ, highestX, highestY, highestZ) * count)
                                    + fround(suffixArea[bin] * suffixCount[bin]));
                if (cost < bestCost) {
                    bestCost = cost;
                    bestSplit = base + bin;
                }
            }
        }
    }
    return bestSplit;
}

function partitionByBin(hierarchy, first, count, axis, splitBin) {
    const { packed, order } = hierarchy;
    const bins = hierarchy.triangleCount * CENTER_FLOATS + axis;
    let low = first;
    let high = first + count;
    let source = low;
    while (low < high) {
        if (packed[bins + source * 4] < splitBin) {
            low += 1;
            source = low;
        } else {
            high -= 1;
            const triangle = order[low];
            order[low] = order[high];
            order[high] = triangle;
            // The triangle now at low came from high. Its bin stayed at high.
            source = high;
        }
    }
    return low;
}

// Grows the box at sideBounds[target … target + 5] (lowest xyz, highest xyz) by the boxes of the slots first … end − 1.
function mergeTriangleBoxes(hierarchy, first, end, target) {
    const { bounds, order } = hierarchy;
    for (let slot = first; slot < end; slot += 1) {
        const box = order[slot] * BOUNDS_FLOATS;
        for (let axis = 0; axis < 3; axis += 1) {
            sideBounds[target + axis] = Math.min(sideBounds[target + axis], bounds[box + axis]);
            sideBounds[target + 3 + axis] = Math.max(sideBounds[target + 3 + axis], bounds[box + 4 + axis]);
        }
    }
}

function mergeBins(firstBin, endBin, target) {
    for (let bin = firstBin; bin < endBin; bin += 1) {
        for (let axis = 0; axis < 3; axis += 1) {
            sideBounds[target + axis] = Math.min(sideBounds[target + axis], binMinimum[bin * 4 + axis]);
            sideBounds[target + 3 + axis] = Math.max(sideBounds[target + 3 + axis], binMaximum[bin * 4 + axis]);
        }
    }
}

function splitNode(hierarchy, taskCount, nodeIndex, first, count, level) {
    const { packed: centers, order, nodes, nodeWords } = hierarchy;
    const end = first + count;
    let lowestX = Infinity;
    let lowestY = Infinity;
    let lowestZ = Infinity;
    let highestX = -Infinity;
    let highestY = -Infinity;
    let highestZ = -Infinity;
    let lastTriangle = 0;
    for (let slot = first; slot < end; slot += 1) {
        lastTriangle = Math.max(lastTriangle, order[slot]);
        const center = order[slot] * CENTER_FLOATS;
        const x = centers[center];
        const y = centers[center + 1];
        const z = centers[center + 2];
        if (x < lowestX) { lowestX = x; }
        if (y < lowestY) { lowestY = y; }
        if (z < lowestZ) { lowestZ = z; }
        if (x > highestX) { highestX = x; }
        if (y > highestY) { highestY = y; }
        if (z > highestZ) { highestZ = z; }
    }
    let middle = first + (count >>> 1);
    let bestSplit = 0;
    if (level < HALVING_DEPTH) {
        const extentX = fround(highestX - lowestX);
        const extentY = fround(highestY - lowestY);
        const extentZ = fround(highestZ - lowestZ);
        splitOrigin[0] = lowestX;
        splitOrigin[1] = lowestY;
        splitOrigin[2] = lowestZ;
        splitScale[0] = extentX > 0 ? BIN_SCALE / extentX : 0;
        splitScale[1] = extentY > 0 ? BIN_SCALE / extentY : 0;
        splitScale[2] = extentZ > 0 ? BIN_SCALE / extentZ : 0;
        fillBins(hierarchy, first, count);
        bestSplit = findBestSplit();
        if (bestSplit !== 0) {
            middle = partitionByBin(hierarchy, first, count, bestSplit >>> 3, bestSplit & 7);
        }
    }
    sideBounds.fill(Infinity, 0, 3);
    sideBounds.fill(-Infinity, 3, 6);
    sideBounds.fill(Infinity, 6, 9);
    sideBounds.fill(-Infinity, 9, 12);
    if (bestSplit !== 0) {
        const base = bestSplit & ~7;
        mergeBins(base, bestSplit, 0);
        mergeBins(bestSplit, base + BIN_COUNT, 6);
    } else {
        mergeTriangleBoxes(hierarchy, first, middle, 0);
        mergeTriangleBoxes(hierarchy, middle, end, 6);
    }
    writeChildBounds(nodes, nodeIndex);
    const node = nodeIndex * NODE_WORDS;
    nodeWords[node + 14] = lastTriangle;
    nodeWords[node + 15] = 0;
    let pending = taskCount;
    const leftCount = middle - first;
    const rightCount = end - middle;
    if (leftCount <= LEAF_TRIANGLES) {
        nodeWords[node + 12] = leafReference(first, leftCount);
    } else {
        nodeWords[node + 12] = hierarchy.nodeCount;
        pushTask(pending, hierarchy.nodeCount, first, leftCount, level + 1);
        hierarchy.nodeCount += 1;
        pending += 1;
    }
    if (rightCount <= LEAF_TRIANGLES) {
        nodeWords[node + 13] = leafReference(middle, rightCount);
    } else {
        nodeWords[node + 13] = hierarchy.nodeCount;
        pushTask(pending, hierarchy.nodeCount, middle, rightCount, level + 1);
        hierarchy.nodeCount += 1;
        pending += 1;
    }
    if (level + 1 > hierarchy.deepestLevel) {
        hierarchy.deepestLevel = level + 1;
    }
    return pending;
}

function packTriangles(hierarchy, staticCount = 0) {
    const { vertices, order, packed, packedStride: stride, triangleCount } = hierarchy;
    for (let slot = 0; slot < triangleCount; slot += 1) {
        if (order[slot] < staticCount) continue;
        const vertex = order[slot] * TRIANGLE_FLOATS;
        const cornerX = vertices[vertex];
        const cornerY = vertices[vertex + 1];
        const cornerZ = vertices[vertex + 2];
        packed[slot] = cornerX;
        packed[slot + stride] = cornerY;
        packed[slot + stride * 2] = cornerZ;
        packed[slot + stride * 3] = vertices[vertex + 3] - cornerX;
        packed[slot + stride * 4] = vertices[vertex + 4] - cornerY;
        packed[slot + stride * 5] = vertices[vertex + 5] - cornerZ;
        packed[slot + stride * 6] = vertices[vertex + 6] - cornerX;
        packed[slot + stride * 7] = vertices[vertex + 7] - cornerY;
        packed[slot + stride * 8] = vertices[vertex + 8] - cornerZ;
    }
    for (let array = 0; array < PACKED_ARRAYS; array += 1) {
        packed.fill(0, array * stride + triangleCount, array * stride + triangleCount + 4);
    }
}

export function build(hierarchy, triangleCount) {
    hierarchy.triangleCount = triangleCount;
    hierarchy.nodeCount = 1;
    hierarchy.deepestLevel = 0;
    computeBounds(hierarchy, 0, hierarchy.packed);
    const { order, nodes, nodeWords } = hierarchy;
    for (let index = 0; index < triangleCount; index += 1) {
        order[index] = index;
    }
    if (triangleCount <= LEAF_TRIANGLES) {
        nodes.fill(0, 0, NODE_WORDS);
        for (let axis = 0; axis < 3; axis += 1) {
            nodes[axis * 4] = -1.0e30;
            nodes[axis * 4 + 2] = 1.0e30;
        }
        nodeWords[12] = leafReference(0, triangleCount);
        nodeWords[13] = leafReference(0, 0);
    } else {
        pushTask(0, 0, 0, triangleCount, 0);
        let taskCount = 1;
        while (taskCount > 0) {
            taskCount -= 1;
            const task = taskCount * TASK_WORDS;
            taskCount = splitNode(hierarchy, taskCount, tasks[task], tasks[task + 1], tasks[task + 2], tasks[task + 3]);
        }
    }
    packTriangles(hierarchy);
}

function writeChildBounds(nodes, nodeIndex) {
    const node = nodeIndex * NODE_WORDS;
    for (let axis = 0; axis < 3; axis += 1) {
        nodes[node + axis * 4] = sideBounds[axis];
        nodes[node + axis * 4 + 1] = sideBounds[6 + axis];
        nodes[node + axis * 4 + 2] = sideBounds[3 + axis];
        nodes[node + axis * 4 + 3] = sideBounds[9 + axis];
    }
}

// The build allocates parents first, so a reverse walk sees updated children.
export function refit(hierarchy, staticCount = 0) {
    packTriangles(hierarchy, staticCount);
    const { triangleCount, nodeCount, nodes, nodeWords } = hierarchy;
    if (triangleCount <= LEAF_TRIANGLES) return;
    computeBounds(hierarchy, staticCount, null);
    for (let index = nodeCount - 1; index >= 0; index -= 1) {
        if (nodeWords[index * NODE_WORDS + 14] < staticCount) continue;
        for (let side = 0; side < 2; side += 1) {
            const child = nodeWords[index * NODE_WORDS + 12 + side];
            const target = side * 6;
            if (child >= 0) {
                for (let axis = 0; axis < 3; axis += 1) {
                    const offset = child * NODE_WORDS + axis * 4;
                    sideBounds[target + axis] = Math.min(nodes[offset], nodes[offset + 1]);
                    sideBounds[target + 3 + axis] = Math.max(nodes[offset + 2], nodes[offset + 3]);
                }
            } else {
                const first = ~child >>> 3;
                sideBounds.fill(Infinity, target, target + 3);
                sideBounds.fill(-Infinity, target + 3, target + 6);
                mergeTriangleBoxes(hierarchy, first, first + (~child & 7), target);
            }
        }
        writeChildBounds(nodes, index);
    }
}
