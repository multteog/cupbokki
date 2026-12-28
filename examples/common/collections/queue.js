// queue.js: the mirror of queue.bokki; items is a Uint32Array whose length is a power of two.

export class Queue {
    constructor() {
        this.items = new Uint32Array(0);
        this.mask = 0;
        this.head = 0;
        this.count = 0;
    }
}

export function initialize(queue, items, capacity) {
    queue.items = items;
    queue.mask = capacity - 1;
    queue.head = 0;
    queue.count = 0;
}

export function clear(queue) {
    queue.head = 0;
    queue.count = 0;
}

export function count(queue) {
    return queue.count;
}

export function isEmpty(queue) {
    return queue.count === 0 ? 1 : 0;
}

export function isFull(queue) {
    return queue.count > queue.mask ? 1 : 0;
}

export function push(queue, value) {
    const held = queue.count;
    const mask = queue.mask;
    if (held > mask) {
        return 0;
    }
    queue.items[(queue.head + held) & mask] = value;
    queue.count = held + 1;
    return 1;
}

export function pop(queue) {
    const head = queue.head;
    queue.head = (head + 1) & queue.mask;
    queue.count -= 1;
    return queue.items[head];
}

export function peek(queue) {
    return queue.items[queue.head];
}
