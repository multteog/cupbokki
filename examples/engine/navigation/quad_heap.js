// quad_heap.js: the mirror of quad_heap.bokki — a minimum heap with four children per node; keys is a Float32Array, items a Uint32Array.

export class QuadHeap {
    constructor() {
        this.keys = new Float32Array(0);
        this.items = new Uint32Array(0);
        this.count = 0;
        this.capacity = 0;
        this.lastKey = 0;
    }
}

export function initialize(heap, capacity) {
    heap.keys = new Float32Array(capacity);
    heap.items = new Uint32Array(capacity);
    heap.count = 0;
    heap.capacity = capacity;
    heap.lastKey = 0;
}

export function clear(heap) {
    heap.count = 0;
}

export function push(heap, key, item) {
    let index = heap.count;
    if (index >= heap.capacity) {
        return 0;
    }
    const keys = heap.keys;
    const items = heap.items;
    heap.count = index + 1;
    while (index > 0) {
        const parent = (index - 1) >>> 2;
        const parentKey = keys[parent];
        if (parentKey <= key) {
            break;
        }
        keys[index] = parentKey;
        items[index] = items[parent];
        index = parent;
    }
    keys[index] = key;
    items[index] = item;
    return 1;
}

export function pop(heap) {
    const keys = heap.keys;
    const items = heap.items;
    const top = items[0];
    heap.lastKey = keys[0];
    const remaining = heap.count - 1;
    heap.count = remaining;
    if (remaining === 0) {
        return top;
    }
    const key = keys[remaining];
    const item = items[remaining];
    let index = 0;
    while (true) {
        const child = index * 4 + 1;
        if (child + 4 <= remaining) {
            let best = child;
            let bestKey = keys[child];
            const secondKey = keys[child + 1];
            if (secondKey < bestKey) {
                best = child + 1;
                bestKey = secondKey;
            }
            const thirdKey = keys[child + 2];
            if (thirdKey < bestKey) {
                best = child + 2;
                bestKey = thirdKey;
            }
            const fourthKey = keys[child + 3];
            if (fourthKey < bestKey) {
                best = child + 3;
                bestKey = fourthKey;
            }
            if (bestKey >= key) {
                break;
            }
            keys[index] = bestKey;
            items[index] = items[best];
            index = best;
            continue;
        }
        if (child < remaining) {
            let best = child;
            let bestKey = keys[child];
            for (let other = child + 1; other < remaining; other += 1) {
                const otherKey = keys[other];
                if (otherKey < bestKey) {
                    best = other;
                    bestKey = otherKey;
                }
            }
            if (bestKey < key) {
                keys[index] = bestKey;
                items[index] = items[best];
                index = best;
            }
        }
        break;
    }
    keys[index] = key;
    items[index] = item;
    return top;
}
