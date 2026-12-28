// arena.js: the mirror of arena.bokki for the JavaScript backend — one ArrayBuffer, bump allocation with marks, named buffers — and helpers that make views of a WebAssembly memory.
//
// The JavaScript backend keeps its state in typed-array views of one ArrayBuffer, allocated in the same order and with the
// same alignment as the bokki side, so every buffer has the same element layout in both backends and can be copied across
// with copyBuffers when the backend is switched.

export const BUFFER_LIMIT = 64;
const BUFFER_ALIGNMENT = 16;

export class Arena {
    constructor(byteCapacity) {
        this.storage = new ArrayBuffer(byteCapacity);
        this.next = 0;
        this.buffers = new Array(BUFFER_LIMIT).fill(null);
    }
}

export function createArena(byteCapacity) {
    return new Arena(byteCapacity);
}

// The byte offset of the block inside arena.storage. Throws when the arena is full: its size is fixed at creation.
export function allocate(arena, byteCount, alignment) {
    const start = (arena.next + alignment - 1) & ~(alignment - 1);
    const end = start + byteCount;
    if (end > arena.storage.byteLength) {
        throw new RangeError(`arena is full: ${end} bytes needed, ${arena.storage.byteLength} available`);
    }
    arena.next = end;
    return start;
}

export function allocateZeroed(arena, byteCount, alignment) {
    const start = allocate(arena, byteCount, alignment);
    new Uint8Array(arena.storage, start, byteCount).fill(0);
    return start;
}

export function allocateFloats(arena, count) {
    return new Float32Array(arena.storage, allocateZeroed(arena, count * 4, BUFFER_ALIGNMENT), count);
}

export function allocateUnsigned(arena, count) {
    return new Uint32Array(arena.storage, allocateZeroed(arena, count * 4, BUFFER_ALIGNMENT), count);
}

export function allocateBytes(arena, count) {
    return new Uint8Array(arena.storage, allocateZeroed(arena, count, BUFFER_ALIGNMENT), count);
}

export function mark(arena) {
    return arena.next;
}

export function release(arena, position) {
    arena.next = position;
}

export function reset(arena) {
    arena.next = 0;
    arena.buffers.fill(null);
}

export function used(arena) {
    return arena.next;
}

export function capacity(arena) {
    return arena.storage.byteLength;
}

// Names a typed-array view with a number below BUFFER_LIMIT.
export function register(arena, identifier, view) {
    if (identifier >= BUFFER_LIMIT) {
        throw new RangeError(`buffer number ${identifier} is not below ${BUFFER_LIMIT}`);
    }
    arena.buffers[identifier] = view;
}

export function buffer(arena, identifier) {
    return arena.buffers[identifier];
}

export function bufferAddress(arena, identifier) {
    const view = arena.buffers[identifier];
    return view === null ? 0 : view.byteOffset;
}

export function bufferLength(arena, identifier) {
    const view = arena.buffers[identifier];
    return view === null ? 0 : view.length;
}

// A view of a buffer that a WebAssembly instance registered. exports must hold memory, bufferAddress and bufferLength;
// ViewType is the typed-array class of the elements. Make the views again after anything that may grow the memory.
export function wasmBuffer(exports, identifier, ViewType) {
    const address = exports.bufferAddress(identifier) >>> 0;
    const length = exports.bufferLength(identifier) >>> 0;
    return new ViewType(exports.memory.buffer, address, length);
}

// Copies the bytes of one view over another of the same byte length; used to carry the state across a backend switch.
export function copyBuffer(target, source) {
    new Uint8Array(target.buffer, target.byteOffset, target.byteLength)
        .set(new Uint8Array(source.buffer, source.byteOffset, source.byteLength));
}

// Copies every listed buffer from one set of views to another; both are arrays indexed by buffer number.
export function copyBuffers(targets, sources, identifiers) {
    for (const identifier of identifiers) {
        copyBuffer(targets[identifier], sources[identifier]);
    }
}
