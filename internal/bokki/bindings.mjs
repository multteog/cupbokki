// Static runtime appended after the ABI table. All state belongs to one instance.
const debugHooks = null;
const arrays = {
  i8: Int8Array, u8: Uint8Array, i16: Int16Array, u16: Uint16Array,
  i32: Int32Array, u32: Uint32Array, f32: Float32Array, f64: Float64Array,
  i64: BigInt64Array, u64: BigUint64Array,
};

async function load(source, imports) {
  if (source === undefined) source = new URL("./" + encodeURIComponent(abi.file), import.meta.url);
  if (typeof source === "string" || source instanceof URL) {
    const url = new URL(source, import.meta.url);
    if (url.protocol === "file:") {
      const {readFile} = await import("node:fs/promises");
      source = await readFile(url);
    } else {
      const response = await fetch(url);
      if (!response.ok) throw new Error("Wasm fetch failed: " + response.status);
      source = await response.arrayBuffer();
    }
  }
  if (debugHooks) await debugHooks.verify(source);
  const result = await WebAssembly.instantiate(source, imports);
  return result.instance ?? result;
}

function unsigned(n) {
  if (!Number.isInteger(n) || n < 0 || n > 0xffffffff) throw new RangeError("Expected a u32");
  return n;
}

function scalar(kind, value) {
  if (kind === "i64" || kind === "u64") {
    if (typeof value !== "bigint") throw new TypeError("Expected bigint for " + kind);
  } else if (typeof value !== "number") {
    throw new TypeError("Expected number for " + kind);
  }
  // A small field passed by value occupies a full i32 at the ABI boundary.
  if (kind === "i8") return value << 24 >> 24;
  if (kind === "u8") return value & 255;
  if (kind === "i16") return value << 16 >> 16;
  if (kind === "u16") return value & 65535;
  return value;
}

function output(kind, value) {
  if (kind.startsWith(":")) {
    if (kind === ":") return [];
    const fields = kind.slice(1).split(",");
    const parts = fields.length === 1 ? [value] : value;
    return fields.map((field, i) => output(field, parts[i]));
  }
  if (kind.startsWith("[]")) return [value[0] >>> 0, value[1] >>> 0];
  if (kind.startsWith("*") || kind === "u32" || kind === "u16" || kind === "u8") return value >>> 0;
  if (kind === "u64") return BigInt.asUintN(64, value);
  return value;
}

// Pack intersecting views together. Staging two overlapping subarrays in
// independent regions would change both pointer aliasing and copy-back order.
function pack(copies, args) {
  const buffers = new Map();
  for (const copy of copies) {
    const buffer = copy.view.buffer;
    if (!buffers.has(buffer)) buffers.set(buffer, []);
    buffers.get(buffer).push(copy);
  }
  let cursor = 0;
  for (const group of buffers.values()) {
    group.sort((a, b) => a.view.byteOffset - b.view.byteOffset);
    let end = -1, delta = 0;
    for (const {view, index} of group) {
      if (view.byteOffset > end) {
        // Preserve the low three address bits for mixed-width aliases.
        delta = Math.ceil(cursor / 8) * 8 - Math.floor(view.byteOffset / 8) * 8;
      }
      end = Math.max(end, view.byteOffset + view.byteLength);
      args[index] = delta + view.byteOffset;
      cursor = Math.max(cursor, delta + end, args[index] + 1);
    }
  }
  return cursor;
}

export async function create({source, imports = {}} = {}) {
  const instance = await load(source, imports);
  const {memory, stack_pointer: stack} = instance.exports;
  if (!(memory instanceof WebAssembly.Memory)) throw new TypeError("Missing Wasm memory");
  let scratch = 0, capacity = 0, reserved = false, busy = false;

  function setScratch(address, byteLength) {
    if (busy) throw new Error("Scratch space is in use");
    if (!unsigned(address) || address % 8 || address + unsigned(byteLength) > memory.buffer.byteLength) {
      throw new RangeError("Expected an aligned scratch region in Wasm memory");
    }
    scratch = address;
    capacity = byteLength;
    reserved = true;
  }

  function stage(copies, args, direct) {
    const size = pack(copies, args);
    if (size > capacity) {
      if (reserved || abi.usesHeap) throw new RangeError("Reserve space with setScratch before passing external arrays");
      if (direct) throw new RangeError("Cannot grow scratch space while borrowing Wasm views");
      const start = memory.buffer.byteLength;
      const next = scratch && scratch + capacity === start ? scratch : start || 16;
      const pages = Math.ceil((next + size - start) / 65536);
      memory.grow(pages);
      scratch = next;
      capacity = memory.buffer.byteLength - scratch;
    }
    for (const {view, index} of copies) {
      args[index] += scratch;
      new Uint8Array(memory.buffer, args[index], view.byteLength)
        .set(new Uint8Array(view.buffer, view.byteOffset, view.byteLength));
    }
  }

  function invoke(fn, params, result, values) {
    if (values.length !== params.length) throw new TypeError("Expected " + params.length + " arguments");
    const args = [], copies = [];
    let direct = false;
    for (let i = 0; i < params.length; i++) {
      const type = params[i], value = values[i];
      if (type.startsWith(":")) {
        const fields = type === ":" ? [] : type.slice(1).split(",");
        if (!Array.isArray(value) || value.length !== fields.length) throw new TypeError("Expected flattened structure fields");
        fields.forEach((field, j) => args.push(scalar(field, value[j])));
        continue;
      }
      const slice = type.startsWith("[]");
      if (!slice && !type.startsWith("*")) {
        args.push(scalar(type, value));
        continue;
      }
      if (slice && Array.isArray(value) && value.length === 2) {
        args.push(unsigned(value[0]), unsigned(value[1]));
      } else if (!slice && typeof value === "number") {
        args.push(unsigned(value));
      } else {
        const ArrayType = arrays[type.slice(slice ? 2 : 1)];
        if (!ArrayType || !(value instanceof ArrayType)) throw new TypeError("Expected address or matching typed array for " + type);
        if (value.buffer === memory.buffer) {
          direct = true;
          args.push(value.byteOffset);
        } else {
          copies.push({view: value, index: args.length});
          args.push(0);
        }
        if (slice) args.push(value.length);
      }
    }

    if (copies.length) {
      if (busy) throw new Error("Reentrant call would overwrite scratch space");
      stage(copies, args, direct);
      busy = true;
    }
    const saved = stack instanceof WebAssembly.Global ? stack.value : undefined;
    try {
      const value = fn(...args);
      for (const {view, index} of copies) {
        new Uint8Array(view.buffer, view.byteOffset, view.byteLength)
          .set(new Uint8Array(memory.buffer, args[index], view.byteLength));
      }
      return output(result, value);
    } catch (error) {
      // The stack can be restored. Other Wasm writes cannot be rolled back.
      if (saved !== undefined) stack.value = saved;
      if (debugHooks) debugHooks.annotate(error);
      throw error;
    } finally {
      if (copies.length) busy = false;
    }
  }

  const functions = Object.create(null);
  const api = Object.assign(Object.create(null), {
    functions, instance, memory,
    view(type, address, length) {
      return new type(memory.buffer, unsigned(address), unsigned(length));
    },
    setScratch,
  });
  for (const {name, params, result} of abi.functions) {
    const fn = instance.exports[name];
    if (typeof fn !== "function") throw new TypeError("Missing Wasm export " + name);
    functions[name] = (...args) => invoke(fn, params, result, args);
    // Exposing "then" here would turn the return value into a thenable.
    if (name !== "then" && !(name in api)) api[name] = functions[name];
  }
  return api;
}

export default create;
