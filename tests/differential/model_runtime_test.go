package differential

// modelRuntime is the JavaScript every model program runs on: the operators, conversions and
// built-in functions of bokki script written with JavaScript numbers and BigInt, and a memory
// made of separate objects so that an access outside its object is found at once.
//
// Representation of values: i32 is a number in the signed range, u32 a number from 0 to
// 2^32-1, i64 and u64 are BigInt in their own range, f32 is a number that Math.fround leaves
// unchanged, f64 a number. A pointer is a Pointer or null, a slice a Slice, a value structure
// a plain object, a vector a Uint8Array of 16 bytes that is never changed in place.
const modelRuntime = `'use strict';
class Trap extends Error { constructor(kind) { super(kind); this.kind = kind; } }
class ModelError extends Error {}
class MemoryObject {
  constructor(size) { this.bytes = new Uint8Array(size); this.view = new DataView(this.bytes.buffer); }
}
class Pointer { constructor(object, offset) { this.object = object; this.offset = offset; } }
class Slice { constructor(pointer, length) { this.pointer = pointer; this.length = length; } }

function makeRuntime(log) {
  const R = {};
  const f = Math.fround;
  const I = (value) => BigInt.asIntN(64, value);
  const U = (value) => BigInt.asUintN(64, value);
  const scratch = new DataView(new ArrayBuffer(8));

  R.Trap = Trap;
  // 32-bit integers.
  R.add_i32 = (a, b) => (a + b) | 0;
  R.sub_i32 = (a, b) => (a - b) | 0;
  R.mul_i32 = (a, b) => Math.imul(a, b);
  R.div_i32 = (a, b) => {
    if (b === 0) throw new Trap('divide by zero');
    if (a === -2147483648 && b === -1) throw new Trap('divide result unrepresentable');
    return (a / b) | 0;
  };
  R.rem_i32 = (a, b) => { if (b === 0) throw new Trap('remainder by zero'); return (a % b) | 0; };
  R.and_i32 = (a, b) => a & b;
  R.or_i32 = (a, b) => a | b;
  R.xor_i32 = (a, b) => a ^ b;
  R.shl_i32 = (a, b) => a << (b & 31);
  R.shr_i32 = (a, b) => a >> (b & 31);
  R.neg_i32 = (a) => (-a) | 0;
  R.not_i32 = (a) => ~a;
  R.add_u32 = (a, b) => (a + b) >>> 0;
  R.sub_u32 = (a, b) => (a - b) >>> 0;
  R.mul_u32 = (a, b) => Math.imul(a, b) >>> 0;
  R.div_u32 = (a, b) => { if (b === 0) throw new Trap('divide by zero'); return Math.floor(a / b) >>> 0; };
  R.rem_u32 = (a, b) => { if (b === 0) throw new Trap('remainder by zero'); return (a % b) >>> 0; };
  R.and_u32 = (a, b) => (a & b) >>> 0;
  R.or_u32 = (a, b) => (a | b) >>> 0;
  R.xor_u32 = (a, b) => (a ^ b) >>> 0;
  R.shl_u32 = (a, b) => (a << (b & 31)) >>> 0;
  R.shr_u32 = (a, b) => a >>> (b & 31);
  R.not_u32 = (a) => (~a) >>> 0;
  // 64-bit integers.
  R.add_i64 = (a, b) => I(a + b);
  R.sub_i64 = (a, b) => I(a - b);
  R.mul_i64 = (a, b) => I(a * b);
  R.div_i64 = (a, b) => {
    if (b === 0n) throw new Trap('divide by zero');
    if (a === -9223372036854775808n && b === -1n) throw new Trap('divide result unrepresentable');
    return a / b;
  };
  R.rem_i64 = (a, b) => { if (b === 0n) throw new Trap('remainder by zero'); return a % b; };
  R.and_i64 = (a, b) => a & b;
  R.or_i64 = (a, b) => a | b;
  R.xor_i64 = (a, b) => a ^ b;
  R.shl_i64 = (a, b) => I(a << (b & 63n));
  R.shr_i64 = (a, b) => a >> (b & 63n);
  R.neg_i64 = (a) => I(-a);
  R.not_i64 = (a) => ~a;
  R.add_u64 = (a, b) => U(a + b);
  R.sub_u64 = (a, b) => U(a - b);
  R.mul_u64 = (a, b) => U(a * b);
  R.div_u64 = (a, b) => { if (b === 0n) throw new Trap('divide by zero'); return a / b; };
  R.rem_u64 = (a, b) => { if (b === 0n) throw new Trap('remainder by zero'); return a % b; };
  R.and_u64 = (a, b) => a & b;
  R.or_u64 = (a, b) => a | b;
  R.xor_u64 = (a, b) => a ^ b;
  R.shl_u64 = (a, b) => U(a << (b & 63n));
  R.shr_u64 = (a, b) => a >> (b & 63n);
  R.not_u64 = (a) => U(~a);
  // Reals.
  R.add_f32 = (a, b) => f(a + b);
  R.sub_f32 = (a, b) => f(a - b);
  R.mul_f32 = (a, b) => f(a * b);
  R.div_f32 = (a, b) => f(a / b);
  R.neg_f32 = (a) => -a;
  R.add_f64 = (a, b) => a + b;
  R.sub_f64 = (a, b) => a - b;
  R.mul_f64 = (a, b) => a * b;
  R.div_f64 = (a, b) => a / b;
  R.neg_f64 = (a) => -a;
  // Comparisons work on every representation.
  R.eq = (a, b) => (a === b ? 1 : 0);
  R.ne = (a, b) => (a !== b ? 1 : 0);
  R.lt = (a, b) => (a < b ? 1 : 0);
  R.le = (a, b) => (a <= b ? 1 : 0);
  R.gt = (a, b) => (a > b ? 1 : 0);
  R.ge = (a, b) => (a >= b ? 1 : 0);
  // Integer built-in functions.
  const ctz32 = (a) => (a === 0 ? 32 : 31 - Math.clz32(a & -a));
  const popcnt32 = (a) => { let count = 0; let rest = a >>> 0; while (rest !== 0) { count += rest & 1; rest >>>= 1; } return count; };
  const rotl32 = (a, b) => { const count = b & 31; return (a << count) | (a >>> ((32 - count) & 31)); };
  const rotr32 = (a, b) => { const count = b & 31; return (a >>> count) | (a << ((32 - count) & 31)); };
  R.clz_i32 = (a) => Math.clz32(a);
  R.ctz_i32 = ctz32;
  R.popcnt_i32 = popcnt32;
  R.rotl_i32 = (a, b) => rotl32(a, b) | 0;
  R.rotr_i32 = (a, b) => rotr32(a, b) | 0;
  R.clz_u32 = (a) => Math.clz32(a);
  R.ctz_u32 = ctz32;
  R.popcnt_u32 = popcnt32;
  R.rotl_u32 = (a, b) => rotl32(a, b) >>> 0;
  R.rotr_u32 = (a, b) => rotr32(a, b) >>> 0;
  const clz64 = (a) => { const bits = U(a); const high = Number(bits >> 32n); return BigInt(high !== 0 ? Math.clz32(high) : 32 + Math.clz32(Number(bits & 0xFFFFFFFFn))); };
  const ctz64 = (a) => { const bits = U(a); const low = Number(bits & 0xFFFFFFFFn); return BigInt(low !== 0 ? ctz32(low) : 32 + ctz32(Number(bits >> 32n))); };
  const popcnt64 = (a) => { const bits = U(a); return BigInt(popcnt32(Number(bits >> 32n)) + popcnt32(Number(bits & 0xFFFFFFFFn))); };
  const rotl64 = (a, b) => { const bits = U(a); const count = U(b) & 63n; return U((bits << count) | (bits >> ((64n - count) & 63n))); };
  const rotr64 = (a, b) => { const bits = U(a); const count = U(b) & 63n; return U((bits >> count) | (bits << ((64n - count) & 63n))); };
  R.clz_i64 = clz64; R.ctz_i64 = ctz64; R.popcnt_i64 = popcnt64;
  R.clz_u64 = clz64; R.ctz_u64 = ctz64; R.popcnt_u64 = popcnt64;
  R.rotl_i64 = (a, b) => I(rotl64(a, b));
  R.rotr_i64 = (a, b) => I(rotr64(a, b));
  R.rotl_u64 = rotl64;
  R.rotr_u64 = rotr64;
  for (const type of ['i32', 'u32', 'i64', 'u64']) {
    R['min_' + type] = (a, b) => (a < b ? a : b);
    R['max_' + type] = (a, b) => (a > b ? a : b);
  }
  for (const type of ['i32', 'u32', 'i64', 'u64', 'f32', 'f64']) {
    R['select_' + type] = (whenTrue, whenFalse, condition) => (condition !== 0 ? whenTrue : whenFalse);
  }
  // Real built-in functions.
  const nearest = (a) => {
    if (!Number.isFinite(a) || a === 0) return a;
    if (Math.abs(a - Math.trunc(a)) === 0.5) return 2 * Math.round(a / 2);
    return Math.round(a);
  };
  const copysign = (a, b) => ((b < 0 || Object.is(b, -0)) ? -Math.abs(a) : Math.abs(a));
  for (const type of ['f32', 'f64']) {
    const round = type === 'f32' ? f : (a) => a;
    R['abs_' + type] = Math.abs;
    R['sqrt_' + type] = (a) => round(Math.sqrt(a));
    R['ceil_' + type] = Math.ceil;
    R['floor_' + type] = Math.floor;
    R['trunc_' + type] = Math.trunc;
    R['nearest_' + type] = nearest;
    R['min_' + type] = (a, b) => Math.min(a, b);
    R['max_' + type] = (a, b) => Math.max(a, b);
    R['copysign_' + type] = copysign;
  }
  // Reinterpretation. The names read target_from_source.
  R.reinterpret_f32_i32 = (a) => { scratch.setInt32(0, a); return scratch.getFloat32(0); };
  R.reinterpret_f32_u32 = (a) => { scratch.setUint32(0, a); return scratch.getFloat32(0); };
  R.reinterpret_i32_f32 = (a) => { scratch.setFloat32(0, a); return scratch.getInt32(0); };
  R.reinterpret_u32_f32 = (a) => { scratch.setFloat32(0, a); return scratch.getUint32(0); };
  R.reinterpret_f64_i64 = (a) => { scratch.setBigInt64(0, a); return scratch.getFloat64(0); };
  R.reinterpret_f64_u64 = (a) => { scratch.setBigUint64(0, a); return scratch.getFloat64(0); };
  R.reinterpret_i64_f64 = (a) => { scratch.setFloat64(0, a); return scratch.getBigInt64(0); };
  R.reinterpret_u64_f64 = (a) => { scratch.setFloat64(0, a); return scratch.getBigUint64(0); };
  // Conversions. The names read cast_source_target.
  const identity = (a) => a;
  // A BigInt as a double that rounds to the right single: the low bits are folded into one
  // sticky bit first, so that rounding twice cannot differ from rounding once.
  const wideToDouble = (a) => {
    const negative = a < 0n;
    let magnitude = negative ? -a : a;
    let shift = 0n;
    const length = magnitude.toString(2).length;
    if (length > 53) {
      shift = BigInt(length - 53);
      const dropped = magnitude & ((1n << shift) - 1n);
      magnitude >>= shift;
      if (dropped !== 0n) magnitude |= 1n;
    }
    const result = Number(magnitude) * Math.pow(2, Number(shift));
    return negative ? -result : result;
  };
  const toI32 = { i32: identity, u32: (a) => a | 0, i64: (a) => Number(BigInt.asIntN(32, a)), u64: (a) => Number(BigInt.asIntN(32, a)),
    real: (a) => (Number.isNaN(a) ? 0 : a <= -2147483648 ? -2147483648 : a >= 2147483647 ? 2147483647 : Math.trunc(a) | 0) };
  const toU32 = { i32: (a) => a >>> 0, u32: identity, i64: (a) => Number(BigInt.asUintN(32, a)), u64: (a) => Number(BigInt.asUintN(32, a)),
    real: (a) => (Number.isNaN(a) || a <= 0 ? 0 : a >= 4294967295 ? 4294967295 : Math.trunc(a) >>> 0) };
  const toI64 = { i32: (a) => BigInt(a), u32: (a) => BigInt(a), i64: identity, u64: I,
    real: (a) => (Number.isNaN(a) ? 0n : a >= 9223372036854775808 ? 9223372036854775807n : a <= -9223372036854775808 ? -9223372036854775808n : BigInt(Math.trunc(a))) };
  const toU64 = { i32: (a) => U(BigInt(a)), u32: (a) => BigInt(a), i64: U, u64: identity,
    real: (a) => (Number.isNaN(a) || a < 1 ? 0n : a >= 18446744073709551616 ? 18446744073709551615n : BigInt(Math.trunc(a))) };
  const toF32 = { i32: f, u32: f, i64: (a) => f(wideToDouble(a)), u64: (a) => f(wideToDouble(a)), f32: identity, f64: f };
  const toF64 = { i32: identity, u32: identity, i64: Number, u64: Number, f32: identity, f64: identity };
  const targets = { i32: toI32, u32: toU32, i64: toI64, u64: toU64, f32: toF32, f64: toF64 };
  for (const target of Object.keys(targets)) {
    for (const source of Object.keys(targets)) {
      R['cast_' + source + '_' + target] = targets[target][source] || targets[target].real;
    }
  }

  // Memory.
  const sizes = { i8: 1, u8: 1, i16: 2, u16: 2, i32: 4, u32: 4, i64: 8, u64: 8, f32: 4, f64: 8, v128: 16 };
  const check = (pointer, size) => {
    if (pointer === null) throw new ModelError('the model follows a null pointer');
    if (pointer.offset < 0 || pointer.offset + size > pointer.object.bytes.length) {
      throw new ModelError('the model accesses ' + size + ' bytes at ' + pointer.offset + ' of an object of ' + pointer.object.bytes.length);
    }
  };
  R.allocate = (size) => new Pointer(new MemoryObject(size), 0);
  R.offset = (pointer, bytes) => {
    if (pointer === null) throw new ModelError('the model moves a null pointer');
    return new Pointer(pointer.object, pointer.offset + bytes);
  };
  R.structure = (size, fields) => ({ size: size, fields: fields });
  R.load = (pointer, type) => {
    if (typeof type !== 'string') {
      const value = {};
      for (const [name, fieldType, offset] of type.fields) value[name] = R.load(R.offset(pointer, offset), fieldType);
      return value;
    }
    check(pointer, sizes[type]);
    const view = pointer.object.view;
    const offset = pointer.offset;
    switch (type) {
      case 'i8': return view.getInt8(offset);
      case 'u8': return view.getUint8(offset);
      case 'i16': return view.getInt16(offset, true);
      case 'u16': return view.getUint16(offset, true);
      case 'i32': return view.getInt32(offset, true);
      case 'u32': return view.getUint32(offset, true);
      case 'i64': return view.getBigInt64(offset, true);
      case 'u64': return view.getBigUint64(offset, true);
      case 'f32': return view.getFloat32(offset, true);
      case 'f64': return view.getFloat64(offset, true);
      case 'v128': return pointer.object.bytes.slice(offset, offset + 16);
    }
    throw new ModelError('unknown type ' + type);
  };
  R.store = (pointer, type, value) => {
    if (typeof type !== 'string') {
      for (const [name, fieldType, offset] of type.fields) R.store(R.offset(pointer, offset), fieldType, value[name]);
      return;
    }
    check(pointer, sizes[type]);
    const view = pointer.object.view;
    const offset = pointer.offset;
    switch (type) {
      case 'i8': view.setInt8(offset, value); return;
      case 'u8': view.setUint8(offset, value); return;
      case 'i16': view.setInt16(offset, value, true); return;
      case 'u16': view.setUint16(offset, value, true); return;
      case 'i32': view.setInt32(offset, value, true); return;
      case 'u32': view.setUint32(offset, value, true); return;
      case 'i64': view.setBigInt64(offset, value, true); return;
      case 'u64': view.setBigUint64(offset, value, true); return;
      case 'f32': view.setFloat32(offset, value, true); return;
      case 'f64': view.setFloat64(offset, value, true); return;
      case 'v128': pointer.object.bytes.set(value, offset); return;
    }
    throw new ModelError('unknown type ' + type);
  };
  R.zero = (type) => {
    if (typeof type !== 'string') {
      const value = {};
      for (const [name, fieldType] of type.fields) value[name] = R.zero(fieldType);
      return value;
    }
    if (type === 'i64' || type === 'u64') return 0n;
    if (type === 'v128') return new Uint8Array(16);
    return 0;
  };
  // wrap gives the value a small integer field holds after value was stored into it.
  R.wrap = (type, value) => {
    switch (type) {
      case 'i8': return (value << 24) >> 24;
      case 'u8': return value & 0xFF;
      case 'i16': return (value << 16) >> 16;
      case 'u16': return value & 0xFFFF;
    }
    return value;
  };
  R.clone = (value) => {
    if (value === null || typeof value !== 'object' || value.constructor !== Object) return value;
    const copy = {};
    for (const name of Object.keys(value)) copy[name] = R.clone(value[name]);
    return copy;
  };
  R.copy = (target, source, count) => {
    check(target, count);
    check(source, count);
    const bytes = source.object.bytes.slice(source.offset, source.offset + count);
    target.object.bytes.set(bytes, target.offset);
  };
  R.fill = (target, value, count) => {
    check(target, count);
    target.object.bytes.fill(value & 0xFF, target.offset, target.offset + count);
  };
  R.slice = (pointer, length) => new Slice(pointer, length);
  R.bytes = (list) => { const pointer = R.allocate(list.length); pointer.object.bytes.set(list); return pointer; };
  // step counts loop passes and calls, so that a model that would never end is stopped.
  let steps = 0;
  R.step = () => { steps++; if (steps > 2000000) throw new ModelError('the model does not end'); };
  R.pointerEqual = (a, b) => {
    if (a === null || b === null) return a === b ? 1 : 0;
    return a.object === b.object && a.offset === b.offset ? 1 : 0;
  };
  R.pointerOrder = (a, b) => {
    if (a === null || b === null || a.object !== b.object) throw new ModelError('the model orders unrelated pointers');
    return a.offset - b.offset;
  };
  // Helper functions of the runtime module.
  R.bits32 = (a) => (Number.isNaN(a) ? 0x7FC00000 : R.reinterpret_u32_f32(a));
  R.bits64 = (a) => (Number.isNaN(a) ? 0x7FF8000000000000n : R.reinterpret_u64_f64(a));
  R.clean32 = (a) => (Number.isNaN(a) ? 1 : a);
  R.clean64 = (a) => (Number.isNaN(a) ? 1 : a);
  // Host functions. The same two functions are the imports of the WebAssembly module.
  R.log = (tag, value) => { log.push('L' + tag + ':' + value); };
  R.tick = (tag) => { log.push('T' + tag); return (Math.imul(tag, 7) + 3) | 0; };
  installVectors(R, sizes);
  return R;
}
`

// harnessScript runs every program of a batch: the model first, then each binary, and prints
// one line of JSON for each program that names the differences.
const harnessScript = `
import fileSystem from 'node:fs';
const manifest = JSON.parse(fileSystem.readFileSync('manifest.json', 'utf8'));

// flatten lists the scalars of a value in the order they cross the module boundary.
function flatten(value) {
  if (value !== null && typeof value === 'object' && value.constructor === Object) return Object.values(value).flatMap(flatten);
  return value === undefined ? [] : [value];
}

// normalize brings what an export returns into the representation of the model.
function normalize(kind, value) {
  switch (kind) {
    case 'i32': case 'i8': case 'i16': return value | 0;
    case 'u32': case 'u8': case 'u16': return value >>> 0;
    case 'i64': return BigInt.asIntN(64, value);
    case 'u64': return BigInt.asUintN(64, value);
  }
  return Number.isNaN(value) ? 'NaN' : Object.is(value, -0) ? '-0' : value;
}

function describeCall(kinds, compute) {
  try {
    return flatten(compute()).map((value, index) => String(normalize(kinds[index], value))).join(' ');
  } catch (failure) {
    if (failure instanceof Trap) return 'trap:' + failure.kind;
    if (failure instanceof WebAssembly.RuntimeError) return 'trap:' + failure.message;
    throw failure;
  }
}

function observeModel(text) {
  const log = [];
  const R = makeRuntime(log);
  const model = new Function('R', text)(R);
  let outcome;
  try {
    outcome = 'value:' + BigInt.asUintN(64, model.run());
  } catch (failure) {
    if (!(failure instanceof Trap)) throw failure;
    outcome = 'trap:' + failure.kind;
  }
  // The exports are called after run, until one traps. Nothing is called after a trap: the
  // instance has lost stack memory then.
  const calls = [];
  if (outcome.startsWith('value:')) {
    for (const [name, values, compute, kinds] of model.calls) {
      const result = describeCall(kinds, compute);
      calls.push([name, values, kinds, result]);
      if (result.startsWith('trap:')) break;
    }
  }
  return { outcome: outcome, calls: calls, log: log.join(','), checksum: String(model.checksum()), objects: model.objects };
}

function compareCells(name, cells, modelBytes, memory, address, differences) {
  const view = new DataView(memory.buffer);
  const modelView = new DataView(modelBytes.buffer, modelBytes.byteOffset, modelBytes.byteLength);
  for (let index = 0; index < cells.length; index += 2) {
    const offset = cells[index];
    const kind = cells[index + 1];
    if (kind === 14) {
      const expected = modelView.getFloat32(offset, true);
      const actual = view.getFloat32(address + offset, true);
      if (!(Number.isNaN(expected) && Number.isNaN(actual)) && !Object.is(expected, actual)) differences.push(name + '+' + offset + ': f32 ' + actual + ', the model has ' + expected);
      continue;
    }
    if (kind === 18) {
      const expected = modelView.getFloat64(offset, true);
      const actual = view.getFloat64(address + offset, true);
      if (!(Number.isNaN(expected) && Number.isNaN(actual)) && !Object.is(expected, actual)) differences.push(name + '+' + offset + ': f64 ' + actual + ', the model has ' + expected);
      continue;
    }
    for (let byte = 0; byte < kind; byte++) {
      const expected = modelBytes[offset + byte];
      const actual = view.getUint8(address + offset + byte);
      if (expected !== actual) {
        differences.push(name + '+' + (offset + byte) + ': byte ' + actual + ', the model has ' + expected);
        break;
      }
    }
  }
}

function observeBinary(bytes, expected) {
  const differences = [];
  const log = [];
  const R = makeRuntime(log);
  const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes), { env: { log: R.log, tick: R.tick } });
  const exports = instance.exports;
  const addresses = expected.objects.map(([name]) => exports['address_' + name]() >>> 0);
  let outcome;
  try {
    outcome = 'value:' + BigInt.asUintN(64, exports.run());
  } catch (failure) {
    if (failure instanceof WebAssembly.RuntimeError) outcome = 'trap:' + failure.message;
    else outcome = 'error:' + failure;
  }
  if (outcome !== expected.outcome) differences.push('run gives ' + outcome + ', the model ' + expected.outcome);
  if (outcome === expected.outcome) {
    for (const [name, values, kinds, wanted] of expected.calls) {
      const found = describeCall(kinds, () => {
        const result = exports[name](...values().flatMap(flatten));
        return Array.isArray(result) ? Object.assign({}, result) : result;
      });
      if (found !== wanted) differences.push('the export ' + name + ' gives ' + found + ', the model ' + wanted);
    }
  }
  const joined = log.join(',');
  if (joined !== expected.log) {
    const actualEntries = log;
    const expectedEntries = expected.log === '' ? [] : expected.log.split(',');
    let first = 0;
    while (first < actualEntries.length && first < expectedEntries.length && actualEntries[first] === expectedEntries[first]) first++;
    differences.push('host call ' + first + ' is ' + actualEntries[first] + ', the model has ' + expectedEntries[first] + ' (' + actualEntries.length + ' and ' + expectedEntries.length + ' calls)');
  }
  const checksum = String(BigInt.asUintN(64, exports.checksumNow()));
  if (checksum !== expected.checksum) differences.push('the checksum is ' + checksum + ', the model has ' + expected.checksum);
  expected.objects.forEach(([name, pointer, cells], index) => {
    compareCells(name, cells, pointer.object.bytes, exports.memory, addresses[index], differences);
  });
  return differences.slice(0, 6);
}

for (const entry of manifest.programs) {
  const result = { name: entry.name, failures: [] };
  let expected = null;
  try {
    expected = observeModel(fileSystem.readFileSync(entry.model, 'utf8'));
  } catch (failure) {
    result.modelError = String(failure && failure.stack ? failure.stack.split('\n').slice(0, 4).join(' | ') : failure);
  }
  if (expected !== null) {
    result.outcome = expected.outcome;
    for (const binary of entry.binaries) {
      let differences;
      try {
        differences = observeBinary(fileSystem.readFileSync(binary), expected);
      } catch (failure) {
        differences = ['the engine refuses the module: ' + failure];
      }
      if (differences.length !== 0) result.failures.push({ binary: binary, differences: differences });
    }
  }
  console.log(JSON.stringify(result));
}
`
