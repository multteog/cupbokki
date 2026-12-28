// binary_heap.js: the mirror of binary_heap.bokki; keys is a Float32Array and values a Uint32Array of capacity elements.

export class BinaryHeap {
    constructor() {
        this.keys = new Float32Array(0);
        this.values = new Uint32Array(0);
        this.count = 0;
        this.capacity = 0;
        this.lastKey = 0;
    }
}

export function initialize(heap, keys, values, capacity) {
    heap.keys = keys;
    heap.values = values;
    heap.count = 0;
    heap.capacity = capacity;
    heap.lastKey = 0;
}

export function clear(heap) {
    heap.count = 0;
}

export function count(heap) {
    return heap.count;
}

export function isEmpty(heap) {
    return heap.count === 0 ? 1 : 0;
}

export function isFull(heap) {
    return heap.count >= heap.capacity ? 1 : 0;
}

export function push(heap, key, value) {
    let index = heap.count;
    if (index >= heap.capacity) {
        return 0;
    }
    const keys = heap.keys;
    const values = heap.values;
    heap.count = index + 1;
    while (index > 0) {
        const parent = (index - 1) >>> 1;
        const parentKey = keys[parent];
        if (parentKey <= key) {
            break;
        }
        keys[index] = parentKey;
        values[index] = values[parent];
        index = parent;
    }
    keys[index] = key;
    values[index] = value;
    return 1;
}

export function pop(heap) {
    const keys = heap.keys;
    const values = heap.values;
    const top = values[0];
    heap.lastKey = keys[0];
    const remaining = heap.count - 1;
    heap.count = remaining;
    if (remaining === 0) {
        return top;
    }
    const key = keys[remaining];
    const value = values[remaining];
    let index = 0;
    let child = 1;
    while (child < remaining) {
        let childKey = keys[child];
        const sibling = child + 1;
        if (sibling < remaining) {
            const siblingKey = keys[sibling];
            if (siblingKey < childKey) {
                child = sibling;
                childKey = siblingKey;
            }
        }
        if (childKey >= key) {
            break;
        }
        keys[index] = childKey;
        values[index] = values[child];
        index = child;
        child = index * 2 + 1;
    }
    keys[index] = key;
    values[index] = value;
    return top;
}

export function peek(heap) {
    return heap.values[0];
}

export function peekKey(heap) {
    return heap.keys[0];
}

export function lastKey(heap) {
    return heap.lastKey;
}
