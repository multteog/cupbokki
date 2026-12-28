// indexed_heap.js: the mirror of indexed_heap.bokki; keys is a Float32Array, items and positions are Uint32Arrays.

export const ABSENT = 0xFFFFFFFF;

export class IndexedHeap {
    constructor() {
        this.keys = new Float32Array(0);
        this.items = new Uint32Array(0);
        this.positions = new Uint32Array(0);
        this.count = 0;
        this.capacity = 0;
        this.itemLimit = 0;
        this.lastKey = 0;
    }
}

export function initialize(heap, keys, items, positions, capacity, itemLimit) {
    heap.keys = keys;
    heap.items = items;
    heap.positions = positions;
    heap.count = 0;
    heap.capacity = capacity;
    heap.itemLimit = itemLimit;
    heap.lastKey = 0;
    positions.fill(ABSENT, 0, itemLimit);
}

export function clear(heap) {
    const items = heap.items;
    const positions = heap.positions;
    const held = heap.count;
    for (let slot = 0; slot < held; slot += 1) {
        positions[items[slot]] = ABSENT;
    }
    heap.count = 0;
}

export function count(heap) {
    return heap.count;
}

export function isEmpty(heap) {
    return heap.count === 0 ? 1 : 0;
}

export function contains(heap, item) {
    return heap.positions[item] !== ABSENT ? 1 : 0;
}

export function keyOf(heap, item) {
    return heap.keys[heap.positions[item]];
}

export function pushOrDecrease(heap, key, item) {
    const keys = heap.keys;
    const items = heap.items;
    const positions = heap.positions;
    let index = positions[item];
    let outcome = 2;
    if (index === ABSENT) {
        index = heap.count;
        if (index >= heap.capacity) {
            return 0;
        }
        heap.count = index + 1;
        outcome = 1;
    } else if (keys[index] <= key) {
        return 0;
    }
    while (index > 0) {
        const parent = (index - 1) >>> 1;
        const parentKey = keys[parent];
        if (parentKey <= key) {
            break;
        }
        const parentItem = items[parent];
        keys[index] = parentKey;
        items[index] = parentItem;
        positions[parentItem] = index;
        index = parent;
    }
    keys[index] = key;
    items[index] = item;
    positions[item] = index;
    return outcome;
}

export function pop(heap) {
    const keys = heap.keys;
    const items = heap.items;
    const positions = heap.positions;
    const top = items[0];
    heap.lastKey = keys[0];
    positions[top] = ABSENT;
    const remaining = heap.count - 1;
    heap.count = remaining;
    if (remaining === 0) {
        return top;
    }
    const key = keys[remaining];
    const item = items[remaining];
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
        const childItem = items[child];
        keys[index] = childKey;
        items[index] = childItem;
        positions[childItem] = index;
        index = child;
        child = index * 2 + 1;
    }
    keys[index] = key;
    items[index] = item;
    positions[item] = index;
    return top;
}

export function peek(heap) {
    return heap.items[0];
}

export function peekKey(heap) {
    return heap.keys[0];
}

export function lastKey(heap) {
    return heap.lastKey;
}
