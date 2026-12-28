// traversal3.js: the mirror of traversal3.bokki in plain double-precision JavaScript — one child box and one triangle at a time; the sign of the direction picks the near and the far plane of each box.
// closestHit returns the leaf slot (-1 without a hit) and leaves the distance in hitDistance(); a leaf tests only its own triangles.
import { NODE_WORDS } from './hierarchy3.js';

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

export function closestHit(hierarchy, originX, originY, originZ, directionX, directionY, directionZ, limit) {
    const nodes = hierarchy.nodes;
    const nodeWords = hierarchy.nodeWords;
    const packed = hierarchy.packed;
    const stride = hierarchy.packedStride;
    const inverseX = 1 / directionX;
    const inverseY = 1 / directionY;
    const inverseZ = 1 / directionZ;
    const nearX = directionX < 0 ? 2 : 0;
    const farX = 2 - nearX;
    const nearY = directionY < 0 ? 6 : 4;
    const farY = 10 - nearY;
    const nearZ = directionZ < 0 ? 10 : 8;
    const farZ = 18 - nearZ;
    let best = limit;
    let bestSlot = -1;
    let depth = 0;
    let visited = 0;
    let current = 0;
    for (;;) {
        if (current >= 0) {
            const node = current * NODE_WORDS;
            visited += 1;
            let entryLeft = (nodes[node + nearX] - originX) * inverseX;
            let leaveLeft = (nodes[node + farX] - originX) * inverseX;
            let entryRight = (nodes[node + nearX + 1] - originX) * inverseX;
            let leaveRight = (nodes[node + farX + 1] - originX) * inverseX;
            let near = (nodes[node + nearY] - originY) * inverseY;
            let far = (nodes[node + farY] - originY) * inverseY;
            if (near > entryLeft) { entryLeft = near; }
            if (far < leaveLeft) { leaveLeft = far; }
            near = (nodes[node + nearY + 1] - originY) * inverseY;
            far = (nodes[node + farY + 1] - originY) * inverseY;
            if (near > entryRight) { entryRight = near; }
            if (far < leaveRight) { leaveRight = far; }
            near = (nodes[node + nearZ] - originZ) * inverseZ;
            far = (nodes[node + farZ] - originZ) * inverseZ;
            if (near > entryLeft) { entryLeft = near; }
            if (far < leaveLeft) { leaveLeft = far; }
            near = (nodes[node + nearZ + 1] - originZ) * inverseZ;
            far = (nodes[node + farZ + 1] - originZ) * inverseZ;
            if (near > entryRight) { entryRight = near; }
            if (far < leaveRight) { leaveRight = far; }
            if (entryLeft < 0) { entryLeft = 0; }
            if (entryRight < 0) { entryRight = 0; }
            if (leaveLeft > best) { leaveLeft = best; }
            if (leaveRight > best) { leaveRight = best; }
            if (entryLeft <= leaveLeft) {
                if (entryRight <= leaveRight) {
                    if (entryLeft <= entryRight) {
                        pendingReference[depth] = nodeWords[node + 13];
                        pendingDistance[depth] = entryRight;
                        current = nodeWords[node + 12];
                    } else {
                        pendingReference[depth] = nodeWords[node + 12];
                        pendingDistance[depth] = entryLeft;
                        current = nodeWords[node + 13];
                    }
                    depth += 1;
                } else {
                    current = nodeWords[node + 12];
                }
                continue;
            }
            if (entryRight <= leaveRight) {
                current = nodeWords[node + 13];
                continue;
            }
        } else {
            const reference = ~current;
            const end = (reference >>> 3) + (reference & 7);
            for (let slot = reference >>> 3; slot < end; slot += 1) {
                const thirdX = packed[slot + stride * 6];
                const thirdY = packed[slot + stride * 7];
                const thirdZ = packed[slot + stride * 8];
                const acrossX = directionY * thirdZ - directionZ * thirdY;
                const acrossY = directionZ * thirdX - directionX * thirdZ;
                const acrossZ = directionX * thirdY - directionY * thirdX;
                const secondX = packed[slot + stride * 3];
                const secondY = packed[slot + stride * 4];
                const secondZ = packed[slot + stride * 5];
                const inverse = 1 / (secondX * acrossX + secondY * acrossY + secondZ * acrossZ);
                const offsetX = originX - packed[slot];
                const offsetY = originY - packed[slot + stride];
                const offsetZ = originZ - packed[slot + stride * 2];
                const weightSecond = (offsetX * acrossX + offsetY * acrossY + offsetZ * acrossZ) * inverse;
                if (!(weightSecond >= 0 && weightSecond <= 1)) {
                    continue;
                }
                const aroundX = offsetY * secondZ - offsetZ * secondY;
                const aroundY = offsetZ * secondX - offsetX * secondZ;
                const aroundZ = offsetX * secondY - offsetY * secondX;
                const weightThird = (directionX * aroundX + directionY * aroundY + directionZ * aroundZ) * inverse;
                if (!(weightThird >= 0 && weightSecond + weightThird <= 1)) {
                    continue;
                }
                const distance = (thirdX * aroundX + thirdY * aroundY + thirdZ * aroundZ) * inverse;
                if (distance > 0 && distance < best) {
                    best = distance;
                    bestSlot = slot;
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
    return bestSlot;
}

export function anyHit(hierarchy, originX, originY, originZ, directionX, directionY, directionZ, limit) {
    const nodes = hierarchy.nodes;
    const nodeWords = hierarchy.nodeWords;
    const packed = hierarchy.packed;
    const stride = hierarchy.packedStride;
    const inverseX = 1 / directionX;
    const inverseY = 1 / directionY;
    const inverseZ = 1 / directionZ;
    const nearX = directionX < 0 ? 2 : 0;
    const farX = 2 - nearX;
    const nearY = directionY < 0 ? 6 : 4;
    const farY = 10 - nearY;
    const nearZ = directionZ < 0 ? 10 : 8;
    const farZ = 18 - nearZ;
    let depth = 0;
    let visited = 0;
    let current = 0;
    let blocked = 0;
    search: for (;;) {
        if (current >= 0) {
            const node = current * NODE_WORDS;
            visited += 1;
            let entryLeft = (nodes[node + nearX] - originX) * inverseX;
            let leaveLeft = (nodes[node + farX] - originX) * inverseX;
            let entryRight = (nodes[node + nearX + 1] - originX) * inverseX;
            let leaveRight = (nodes[node + farX + 1] - originX) * inverseX;
            let near = (nodes[node + nearY] - originY) * inverseY;
            let far = (nodes[node + farY] - originY) * inverseY;
            if (near > entryLeft) { entryLeft = near; }
            if (far < leaveLeft) { leaveLeft = far; }
            near = (nodes[node + nearY + 1] - originY) * inverseY;
            far = (nodes[node + farY + 1] - originY) * inverseY;
            if (near > entryRight) { entryRight = near; }
            if (far < leaveRight) { leaveRight = far; }
            near = (nodes[node + nearZ] - originZ) * inverseZ;
            far = (nodes[node + farZ] - originZ) * inverseZ;
            if (near > entryLeft) { entryLeft = near; }
            if (far < leaveLeft) { leaveLeft = far; }
            near = (nodes[node + nearZ + 1] - originZ) * inverseZ;
            far = (nodes[node + farZ + 1] - originZ) * inverseZ;
            if (near > entryRight) { entryRight = near; }
            if (far < leaveRight) { leaveRight = far; }
            if (entryLeft < 0) { entryLeft = 0; }
            if (entryRight < 0) { entryRight = 0; }
            if (leaveLeft > limit) { leaveLeft = limit; }
            if (leaveRight > limit) { leaveRight = limit; }
            if (entryLeft <= leaveLeft) {
                if (entryRight <= leaveRight) {
                    pendingReference[depth] = nodeWords[node + 13];
                    depth += 1;
                }
                current = nodeWords[node + 12];
                continue;
            }
            if (entryRight <= leaveRight) {
                current = nodeWords[node + 13];
                continue;
            }
        } else {
            const reference = ~current;
            const end = (reference >>> 3) + (reference & 7);
            for (let slot = reference >>> 3; slot < end; slot += 1) {
                const thirdX = packed[slot + stride * 6];
                const thirdY = packed[slot + stride * 7];
                const thirdZ = packed[slot + stride * 8];
                const acrossX = directionY * thirdZ - directionZ * thirdY;
                const acrossY = directionZ * thirdX - directionX * thirdZ;
                const acrossZ = directionX * thirdY - directionY * thirdX;
                const secondX = packed[slot + stride * 3];
                const secondY = packed[slot + stride * 4];
                const secondZ = packed[slot + stride * 5];
                const inverse = 1 / (secondX * acrossX + secondY * acrossY + secondZ * acrossZ);
                const offsetX = originX - packed[slot];
                const offsetY = originY - packed[slot + stride];
                const offsetZ = originZ - packed[slot + stride * 2];
                const weightSecond = (offsetX * acrossX + offsetY * acrossY + offsetZ * acrossZ) * inverse;
                if (!(weightSecond >= 0 && weightSecond <= 1)) {
                    continue;
                }
                const aroundX = offsetY * secondZ - offsetZ * secondY;
                const aroundY = offsetZ * secondX - offsetX * secondZ;
                const aroundZ = offsetX * secondY - offsetY * secondX;
                const weightThird = (directionX * aroundX + directionY * aroundY + directionZ * aroundZ) * inverse;
                if (!(weightThird >= 0 && weightSecond + weightThird <= 1)) {
                    continue;
                }
                const distance = (thirdX * aroundX + thirdY * aroundY + thirdZ * aroundZ) * inverse;
                if (distance > 0 && distance < limit) {
                    blocked = 1;
                    break search;
                }
            }
        }
        if (depth === 0) {
            break;
        }
        depth -= 1;
        current = pendingReference[depth];
    }
    visitedNodes += visited;
    return blocked;
}

export function castRays(hierarchy, count, originX, originY, originZ, directionX, directionY, directionZ, limit, distances, triangles) {
    const order = hierarchy.order;
    for (let index = 0; index < count; index += 1) {
        const slot = closestHit(hierarchy, originX[index], originY[index], originZ[index],
                                directionX[index], directionY[index], directionZ[index], limit);
        distances[index] = lastDistance;
        triangles[index] = slot >= 0 ? order[slot] : -1;
    }
}
