// hierarchy2.js: the mirror of hierarchy2.bokki — the same arrays, layouts and tree; the walk is plain double-precision
// JavaScript, one child box and one segment at a time. closestHit returns the segment index and leaves the distance in hitDistance().
const fround = Math.fround;

export const NODE_WORDS = 12;
export const LEAF_SEGMENTS = 4;
const BOUNDS_FLOATS = 4;
const CENTER_FLOATS = 2;
const PACKED_ARRAYS = 4;
const TASK_WORDS = 3;

const tasks = new Uint32Array(384);
const pendingReference = new Int32Array(128);
const pendingDistance = new Float64Array(128);
let visitedNodes = 0;
let lastDistance = 0;

export function getVisitedNodes() {
    return visitedNodes;
}

export function resetCounters() {
    visitedNodes = 0;
}

export function hitDistance() {
    return lastDistance;
}

export function createHierarchy(segmentCapacity) {
    const nodes = new Float32Array(Math.max(1, segmentCapacity) * NODE_WORDS);
    const packedStride = (segmentCapacity + 4 + 3) & ~3;
    return {
        segmentCapacity,
        segmentCount: 0,
        bounds: new Float32Array(segmentCapacity * BOUNDS_FLOATS + 4),
        centers: new Float32Array(segmentCapacity * CENTER_FLOATS + 4),
        order: new Uint32Array(segmentCapacity + 4),
        nodes,
        nodeWords: new Int32Array(nodes.buffer),
        nodeCount: 0,
        packed: new Float32Array(packedStride * PACKED_ARRAYS),
        packedStride,
    };
}

function leafReference(firstSlot, count) {
    return ~((firstSlot << 3) | count);
}

function writeChildBounds(hierarchy, node, side, first, end) {
    const { bounds, order, nodes } = hierarchy;
    let lowestX = Infinity;
    let lowestY = Infinity;
    let highestX = -Infinity;
    let highestY = -Infinity;
    for (let slot = first; slot < end; slot += 1) {
        const box = order[slot] * BOUNDS_FLOATS;
        lowestX = Math.min(lowestX, bounds[box]);
        lowestY = Math.min(lowestY, bounds[box + 1]);
        highestX = Math.max(highestX, bounds[box + 2]);
        highestY = Math.max(highestY, bounds[box + 3]);
    }
    nodes[node + side] = lowestX;
    nodes[node + side + 2] = highestX;
    nodes[node + side + 4] = lowestY;
    nodes[node + side + 6] = highestY;
}

function splitNode(hierarchy, taskCount, nodeIndex, first, count) {
    const { centers, order, nodeWords } = hierarchy;
    const end = first + count;
    let lowestX = Infinity;
    let lowestY = Infinity;
    let highestX = -Infinity;
    let highestY = -Infinity;
    for (let slot = first; slot < end; slot += 1) {
        const center = order[slot] * CENTER_FLOATS;
        lowestX = Math.min(lowestX, centers[center]);
        lowestY = Math.min(lowestY, centers[center + 1]);
        highestX = Math.max(highestX, centers[center]);
        highestY = Math.max(highestY, centers[center + 1]);
    }
    let axis = 0;
    let border = fround(fround(lowestX + highestX) * 0.5);
    if (fround(highestY - lowestY) > fround(highestX - lowestX)) {
        axis = 1;
        border = fround(fround(lowestY + highestY) * 0.5);
    }
    let low = first;
    let high = end;
    while (low < high) {
        const segment = order[low];
        if (centers[segment * CENTER_FLOATS + axis] < border) {
            low += 1;
        } else {
            high -= 1;
            order[low] = order[high];
            order[high] = segment;
        }
    }
    let middle = low;
    if (middle === first || middle === end) {
        middle = first + (count >>> 1);
    }
    const node = nodeIndex * NODE_WORDS;
    writeChildBounds(hierarchy, node, 0, first, middle);
    writeChildBounds(hierarchy, node, 1, middle, end);
    nodeWords[node + 10] = 0;
    nodeWords[node + 11] = 0;
    let pending = taskCount;
    let sideFirst = first;
    let sideCount = middle - first;
    for (let side = 0; side < 2; side += 1) {
        if (sideCount <= LEAF_SEGMENTS) {
            nodeWords[node + 8 + side] = leafReference(sideFirst, sideCount);
        } else {
            const task = pending * TASK_WORDS;
            nodeWords[node + 8 + side] = hierarchy.nodeCount;
            tasks[task] = hierarchy.nodeCount;
            tasks[task + 1] = sideFirst;
            tasks[task + 2] = sideCount;
            hierarchy.nodeCount += 1;
            pending += 1;
        }
        sideFirst = middle;
        sideCount = end - middle;
    }
    return pending;
}

export function build(hierarchy, set) {
    const count = set.count;
    const { bounds, centers, order, nodes, nodeWords, packed, packedStride: stride } = hierarchy;
    hierarchy.segmentCount = count;
    hierarchy.nodeCount = 1;
    for (let index = 0; index < count; index += 1) {
        const startX = set.startX[index];
        const startY = set.startY[index];
        const endX = fround(startX + set.deltaX[index]);
        const endY = fround(startY + set.deltaY[index]);
        const box = index * BOUNDS_FLOATS;
        bounds[box] = Math.min(startX, endX);
        bounds[box + 1] = Math.min(startY, endY);
        bounds[box + 2] = Math.max(startX, endX);
        bounds[box + 3] = Math.max(startY, endY);
        centers[index * CENTER_FLOATS] = bounds[box] + bounds[box + 2];
        centers[index * CENTER_FLOATS + 1] = bounds[box + 1] + bounds[box + 3];
        order[index] = index;
    }
    nodes.fill(0, 0, NODE_WORDS);
    if (count <= LEAF_SEGMENTS) {
        writeChildBounds(hierarchy, 0, 0, 0, count);
        nodeWords[8] = leafReference(0, count);
        nodeWords[9] = leafReference(0, 0);
        nodes[1] = Infinity;
        nodes[3] = -Infinity;
        nodes[5] = Infinity;
        nodes[7] = -Infinity;
    } else {
        tasks[0] = 0;
        tasks[1] = 0;
        tasks[2] = count;
        let taskCount = 1;
        while (taskCount > 0) {
            taskCount -= 1;
            const task = taskCount * TASK_WORDS;
            taskCount = splitNode(hierarchy, taskCount, tasks[task], tasks[task + 1], tasks[task + 2]);
        }
    }
    for (let slot = 0; slot < count; slot += 1) {
        const segment = order[slot];
        packed[slot] = set.startX[segment];
        packed[slot + stride] = set.startY[segment];
        packed[slot + stride * 2] = set.deltaX[segment];
        packed[slot + stride * 3] = set.deltaY[segment];
    }
    for (let array = 0; array < PACKED_ARRAYS; array += 1) {
        packed.fill(0, array * stride + count, array * stride + count + 4);
    }
}

export function closestHit(hierarchy, originX, originY, directionX, directionY, limit) {
    const nodes = hierarchy.nodes;
    const nodeWords = hierarchy.nodeWords;
    const packed = hierarchy.packed;
    const stride = hierarchy.packedStride;
    // Start with a non-parallel axis. A parallel ray on the second
    // axis can give 0 * Infinity, which the comparisons below ignore.
    const vertical = directionX === 0;
    const first = vertical ? 4 : 0;
    const second = 4 - first;
    const fromA = vertical ? originY : originX;
    const fromB = vertical ? originX : originY;
    const inverseA = 1 / (vertical ? directionY : directionX);
    const inverseB = 1 / (vertical ? directionX : directionY);
    // The min and max endpoints in each axis are two words apart.
    const nearA = first + (inverseA < 0 ? 2 : 0);
    const farA = nearA ^ 2;
    const nearB = second + (inverseB < 0 ? 2 : 0);
    const farB = nearB ^ 2;
    let best = limit;
    let bestSlot = -1;
    let depth = 0;
    let visited = 0;
    let current = 0;
    for (;;) {
        if (current >= 0) {
            const node = current * NODE_WORDS;
            visited += 1;
            let entryLeft = (nodes[node + nearA] - fromA) * inverseA;
            let leaveLeft = (nodes[node + farA] - fromA) * inverseA;
            let entryRight = (nodes[node + nearA + 1] - fromA) * inverseA;
            let leaveRight = (nodes[node + farA + 1] - fromA) * inverseA;
            let near = (nodes[node + nearB] - fromB) * inverseB;
            let far = (nodes[node + farB] - fromB) * inverseB;
            if (near > entryLeft) { entryLeft = near; }
            if (far < leaveLeft) { leaveLeft = far; }
            near = (nodes[node + nearB + 1] - fromB) * inverseB;
            far = (nodes[node + farB + 1] - fromB) * inverseB;
            if (near > entryRight) { entryRight = near; }
            if (far < leaveRight) { leaveRight = far; }
            entryLeft = Math.max(0, entryLeft);
            entryRight = Math.max(0, entryRight);
            leaveLeft = Math.min(best, leaveLeft);
            leaveRight = Math.min(best, leaveRight);
            if (entryLeft <= leaveLeft) {
                if (entryRight <= leaveRight) {
                    if (entryLeft <= entryRight) {
                        pendingReference[depth] = nodeWords[node + 9];
                        pendingDistance[depth] = entryRight;
                        current = nodeWords[node + 8];
                    } else {
                        pendingReference[depth] = nodeWords[node + 8];
                        pendingDistance[depth] = entryLeft;
                        current = nodeWords[node + 9];
                    }
                    depth += 1;
                } else {
                    current = nodeWords[node + 8];
                }
                continue;
            }
            if (entryRight <= leaveRight) {
                current = nodeWords[node + 9];
                continue;
            }
        } else {
            const reference = ~current;
            const end = (reference >>> 3) + (reference & 7);
            for (let slot = reference >>> 3; slot < end; slot += 1) {
                const segmentX = packed[slot + stride * 2];
                const segmentY = packed[slot + stride * 3];
                const offsetX = packed[slot] - originX;
                const offsetY = packed[slot + stride] - originY;
                const inverse = 1 / (directionX * segmentY - directionY * segmentX);
                const distance = (offsetX * segmentY - offsetY * segmentX) * inverse;
                if (distance > 0 && distance < best) {
                    const across = (offsetX * directionY - offsetY * directionX) * inverse;
                    if (across >= 0 && across <= 1) {
                        best = distance;
                        bestSlot = slot;
                    }
                }
            }
        }
        let found = false;
        while (depth > 0) {
            depth -= 1;
            if (pendingDistance[depth] < best) {
                current = pendingReference[depth];
                found = true;
                break;
            }
        }
        if (!found) {
            break;
        }
    }
    visitedNodes += visited;
    lastDistance = best;
    return bestSlot >= 0 ? hierarchy.order[bestSlot] : -1;
}

export function castRays(hierarchy, count, originX, originY, directionX, directionY, limit, distances, identifiers) {
    for (let index = 0; index < count; index += 1) {
        identifiers[index] = closestHit(hierarchy, originX[index], originY[index], directionX[index], directionY[index], limit);
        distances[index] = lastDistance;
    }
}
