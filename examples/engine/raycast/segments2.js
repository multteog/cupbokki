// segments2.js: the mirror of segments2.bokki in plain double-precision JavaScript; a segment set is an object of six Float32Arrays.
// closestHit returns the segment index (-1 without a hit) and leaves the distance in hitDistance().
let testedSegments = 0;
let lastDistance = 0;

export function getTestedSegments() {
    return testedSegments;
}

export function resetCounters() {
    testedSegments = 0;
}

export function hitDistance() {
    return lastDistance;
}

export function createSegmentSet(capacity) {
    const padded = (capacity + 3 + 4) & ~3;
    return {
        startX: new Float32Array(padded),
        startY: new Float32Array(padded),
        deltaX: new Float32Array(padded),
        deltaY: new Float32Array(padded),
        normalX: new Float32Array(padded),
        normalY: new Float32Array(padded),
        count: 0,
        capacity,
    };
}

export function seal(set, count) {
    const end = (count + 3 + 4) & ~3;
    set.count = count;
    set.startX.fill(0, count, end);
    set.startY.fill(0, count, end);
    set.deltaX.fill(0, count, end);
    set.deltaY.fill(0, count, end);
    set.normalX.fill(0, count, end);
    set.normalY.fill(0, count, end);
    for (let index = 0; index < count; index += 1) {
        const acrossX = -set.deltaY[index];
        const acrossY = set.deltaX[index];
        const scale = 1 / Math.sqrt(acrossX * acrossX + acrossY * acrossY);
        set.normalX[index] = acrossX * scale;
        set.normalY[index] = acrossY * scale;
    }
}

export function closestHit(set, originX, originY, directionX, directionY, limit) {
    const startX = set.startX;
    const startY = set.startY;
    const deltaX = set.deltaX;
    const deltaY = set.deltaY;
    const count = set.count;
    let best = limit;
    let bestIndex = -1;
    for (let index = 0; index < count; index += 1) {
        const segmentX = deltaX[index];
        const segmentY = deltaY[index];
        const offsetX = startX[index] - originX;
        const offsetY = startY[index] - originY;
        const inverse = 1 / (directionX * segmentY - directionY * segmentX);
        const across = (offsetX * directionY - offsetY * directionX) * inverse;
        // Reject distant intersections on either side before the sign test.
        if (Math.abs(across) <= 1 && across >= 0) {
            const distance = (offsetX * segmentY - offsetY * segmentX) * inverse;
            if (distance > 0 && distance < best) {
                best = distance;
                bestIndex = index;
            }
        }
    }
    testedSegments += count;
    lastDistance = best;
    return bestIndex;
}

export function castRays(set, count, originX, originY, directionX, directionY, limit, distances, identifiers) {
    for (let index = 0; index < count; index += 1) {
        identifiers[index] = closestHit(set, originX[index], originY[index], directionX[index], directionY[index], limit);
        distances[index] = lastDistance;
    }
}

export function hitNormals(set, count, directionX, directionY, identifiers, normalX, normalY) {
    const segmentNormalX = set.normalX;
    const segmentNormalY = set.normalY;
    for (let index = 0; index < count; index += 1) {
        const identifier = identifiers[index];
        let acrossX = 0;
        let acrossY = 0;
        if (identifier >= 0) {
            acrossX = segmentNormalX[identifier];
            acrossY = segmentNormalY[identifier];
            if (acrossX * directionX[index] + acrossY * directionY[index] > 0) {
                acrossX = -acrossX;
                acrossY = -acrossY;
            }
        }
        normalX[index] = acrossX;
        normalY[index] = acrossY;
    }
}
