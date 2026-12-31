# Using a CUPBOKKI module from JavaScript

This document describes what a module compiled from bokki script looks like from the host:
how to instantiate it in a browser or in Node.js, what it exports and imports, how every bokki
type crosses the boundary, how to pass arrays and strings through the linear memory, what a trap
does, and which WebAssembly features the engine needs.

The language itself is described in [language.md](language.md), the standard modules in
[standard-library.md](standard-library.md), the command line in
[command-line.md](command-line.md).

Every `bokki` block below is compiled by the test suite, and every `js check` block is executed
in Node.js against the module compiled from the `bokki run` block before it. Inside a `js check`
block these names exist: `bytes` (the `.wasm` file as a `Buffer`), `compiled`
(`WebAssembly.Module`), `instance` (`WebAssembly.Instance`), `exports` (`instance.exports`) and
`assert` (Node's `assert` module). A `js imports` block is the import object the instance was
created with. Plain `js` and `html` blocks are not executed by the tests.

## Contents

- [Generated bindings](#generated-bindings)

1. [Build and instantiate](#1-build-and-instantiate)
2. [What a module exports](#2-what-a-module-exports)
3. [How types cross the boundary](#3-how-types-cross-the-boundary)
4. [The memory](#4-the-memory)
5. [Passing arrays and strings](#5-passing-arrays-and-strings)
6. [Host imports](#6-host-imports)
7. [Function values and the table](#7-function-values-and-the-table)
8. [Traps](#8-traps)
9. [Required WebAssembly features](#9-required-webassembly-features)
10. [Complete example](#10-complete-example)
11. [Checklist](#11-checklist)

## Generated bindings

The compiler can also write a standard ES module for the browser and Node.js. For example,
save this as `physics.bokki`:

```bokki
export void update(f32[] positions, f32[] velocities, f32 delta) {
    u32 i = 0;
    while (i < positions.length && i < velocities.length) {
        positions[i] += velocities[i] * delta;
        i += 1;
    }
}
```

```sh
cupbokki physics.bokki --js
```

Keep `physics.mjs` beside `physics.wasm`. Use `--typescript` to also generate
`physics.d.ts` and `physics.d.mts` (including the declarations for a NodeNext
`.mjs` import). Both switches leave the Wasm bytes unchanged. No npm package is needed.

```js
import { createPhysics } from "./physics.mjs";

const physics = await createPhysics();
const positions = Float32Array.of(1, 2);
const velocities = Float32Array.of(4, 6);
physics.update(positions, velocities, 0.5);
console.log([...positions]); // [3, 5]
```

The default export and the named `create` work for every filename. The example alias
`createPhysics` comes from the Wasm filename. Each call creates an independent instance.
Pass `{imports}` to supply the Wasm imports described in [section 6](#6-host-imports).
By default the loader resolves the binary relative to the ES module using `fetch`
or Node's file reader for a file URL. To supply your own binary, pass
`{source: bytes}`, `{source: compiledModule}` or `{source: url}`.

Each exported function is available as `physics.functions[name]`. The shortcut
`physics[name]` also works except for `then` and the helper names `functions`,
`instance`, `memory`, `view` and `setScratch`. For direct calls to the raw ABI
use `physics.instance.exports`.

| Bokki type | Arguments to a generated function | Result |
| --- | --- | --- |
| `i32`, `u32`, `f32`, `f64`, function reference | Number | Number, unsigned for `u32` and table indices |
| `i64`, `u64` | BigInt | BigInt, unsigned for `u64` |
| Pointer | Byte address or matching typed array | Unsigned byte address |
| Slice | `[byteAddress, elementCount]` or matching typed array | `[byteAddress, elementCount]` |
| Value structure | Flat tuple of numeric fields, in declaration order as in [section 3](#3-how-types-cross-the-boundary) | Flat tuple, even for one field |

For example, `f32*` accepts a `Float32Array`, `u8[]` a `Uint8Array` and `u64[]`
a `BigUint64Array`. For pointers or slices of structures and vectors supply addresses
and counts explicitly. A raw pointer never carries a length. Validate any accompanying
count against the array capacity before calling the function.

### Memory ownership

- **External arrays** are copied into temporary linear memory and back on a successful
  call. Overlapping views of the same buffer keep their overlap. The temporary addresses
  (including addresses returned by the call) can be reused on the next such call.
  Never retain these pointers or free them. A nested call that needs the same temporary
  space throws.
- By default the helper grows memory in 64 KiB pages on demand and reuses the region.
  If your sources reference `memory.heap()` (including through a library), reserve a
  dedicated block with your allocator and call `physics.setScratch(address, byteLength)`
  first. Use a nonzero multiple of 8 for the address. Keep the whole block live,
  separate from all direct inputs and outputs. This also works for a fixed memory limit.
  A supplied region is never enlarged implicitly.
- **Direct views** avoid copies. Use `physics.view(Float32Array, byteAddress, length)`
  over a buffer owned by the module. Each call uses the current `physics.memory.buffer`.
  Refresh views after any call that may grow memory and refresh addresses after
  reallocation. If a mix of direct and external arrays would grow the temporary region,
  reserve space beforehand or use only direct views.
- When a function traps or a host callback throws, the wrapper restores the exported
  stack pointer when present and rethrows the error. Direct writes and changes to
  globals remain visible. No results are copied to external arrays on a trap.
  Recreate the instance when its state is no longer usable. See [section 8](#8-traps).

### Debugging a generated module

Add `--debug` to `--js` or `--typescript` for source locations. Debug bindings check
the binary against the embedded map with Web Crypto. In browsers use HTTPS or localhost.
Load bytes or a URL, including the default sibling file. A precompiled
`WebAssembly.Module` cannot provide the original bytes for that check.
When the engine includes the Wasm function index and byte offset in the stack trace,
the wrapper adds `error.bokki` to a Wasm trap. Check whether it exists before using it:

```js
try {
  physics.update(positions, velocities, 0.5);
} catch (error) {
  if (error?.bokki) {
    const {file, line, column, function: name, trap} = error.bokki;
    console.error(file, line, column, name, trap);
  }
  throw error;
}
```

## 1. Build and instantiate

```sh
cupbokki kernel.bokki            # writes kernel.wasm beside the source
```

One input file gives one module. Everything the file imports from other `.bokki` files is
linked into the same module. With the default settings the Wasm file is the only output.

Browser, when the server sends `Content-Type: application/wasm`:

```js
const { instance } = await WebAssembly.instantiateStreaming(fetch("kernel.wasm"), importObject);
const exports = instance.exports;
```

Browser, any content type (this also works from an `ArrayBuffer` obtained in any other way):

```js
const response = await fetch("kernel.wasm");
const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), importObject);
```

Node.js:

```js
import fs from "node:fs";
const { instance } = await WebAssembly.instantiate(fs.readFileSync("kernel.wasm"), importObject);
```

`importObject` may be left out when the module has no host imports
([section 6](#6-host-imports)). A module has no start function: nothing runs at instantiation,
global variables simply hold their initial values. If the program needs set-up code, export a
function for it and call it once.

```bokki run
u32 counter = 100;

export u32 next() {
    counter += 1;
    return counter;
}
```

```js check
// The asynchronous API, exactly as a page or a Node script uses it.
async function main() {
    const { instance: fresh } = await WebAssembly.instantiate(bytes, {});
    assert.strictEqual(fresh.exports.next(), 101);
    assert.strictEqual(fresh.exports.next(), 102);
}
main().catch((failure) => { console.error(failure); process.exit(1); });

// Each instance has its own globals and its own memory.
const other = new WebAssembly.Instance(compiled, {});
assert.strictEqual(other.exports.next(), 101);
```

## 2. What a module exports

- Every function marked `export` **in the entry file** (the file given on the command line),
  under its own name.
- The linear memory, always under the name `memory`.
- The function table under the name `table`, only when the program uses function values
  ([section 7](#7-function-values-and-the-table)).
- The stack pointer under the name `stack_pointer`, a mutable `i32` global
  (`WebAssembly.Global`), only when some function of the output keeps data on the memory
  stack: a local array, a structure with an array, or a local whose address is taken. It
  exists so that the host can put the stack back after a trap ([section 8](#8-traps)). A
  module without such functions has no such export.

Nothing else is exported: no other global and no function of an imported file. An exported
function cannot have the name `table` or `stack_pointer` when the module makes that export
(error B0411). `export`
in an imported file makes a name visible to other bokki files only. To offer an imported
function to the host, wrap it in an exported function of the entry file.

```bokki file=geometry.bokki
export f64 area(f64 width, f64 height) {
    return width * height;
}
```

```bokki run
import geometry "geometry.bokki";

export f64 squareArea(f64 side) {
    return geometry.area(side, side);
}

f64 unused(f64 x) {
    return x * 2.0;
}
```

```js check
assert.deepStrictEqual(Object.keys(exports).sort(), ["memory", "squareArea"]);
assert.ok(exports.memory instanceof WebAssembly.Memory);
assert.strictEqual(exports.squareArea(3), 9);
```

Functions, global variables, string literals and host imports that cannot be reached from an
exported function of the entry file are not in the output at all.

## 3. How types cross the boundary

| bokki type | WebAssembly | JavaScript value |
| --- | --- | --- |
| `i32` | `i32` | Number. An argument is converted with ToInt32 (wraps modulo 2^32). |
| `u32` | `i32` | Number. **Results arrive signed**: a value above 2147483647 is negative. Write `value >>> 0`. Arguments may be given either way. |
| `T*` (any pointer) | `i32` | Number, an address in bytes. Like `u32`: use `>>> 0` on results. `null` is `0`. |
| `i64`, `u64` | `i64` | BigInt. A Number argument throws `TypeError`. **`u64` results arrive signed**: write `BigInt.asUintN(64, value)`. |
| `f32` | `f32` | Number. An argument is rounded to the nearest `f32` (`Math.fround`). |
| `f64` | `f64` | Number. |
| `T[]` (slice) | two `i32` | Parameter: **two arguments**, address then length. Result: **an array** `[address, length]`. The length counts elements, not bytes. |
| value struct | one value per field | Parameter: one argument per field in declaration order (a nested struct or slice field is flattened in place). Result: an array of the field values; a struct with one field gives the bare value. |
| a function type | `i32` | Number: the index of the function in `exports.table`; `0` is `null`. `exports.table.get(index)` is the callable function ([section 7](#7-function-values-and-the-table)). |
| `void` result | no result | `undefined`. |
| `i8 u8 i16 u16` | — | Cannot be a parameter or a result (`B0202`). They exist only in memory; read them through a typed-array view. |
| `v128` and the lane types | `v128` | Cannot cross: compile error `B0229`. Pass a pointer, or the lanes one by one. |
| arrays, structs with an array field | — | Cannot be passed by value (`B0202`). Pass a pointer. |

The same table holds in both directions: for the parameters and results of exported functions,
and for the parameters and results of host functions ([section 6](#6-host-imports)). JavaScript
does not check the number of arguments: missing arguments are `undefined`, which becomes `0` for
`i32`, `NaN` for `f32`/`f64` and a `TypeError` for `i64`; extra arguments are ignored.

```bokki run
struct Vec2 {
    f32 x;
    f32 y;
}

struct Wrapped {
    f64 value;
}

export u32 largeUnsigned() {
    return 4000000000;
}

export u64 largeUnsigned64() {
    return 0xFFFFFFFFFFFFFFFF;
}

export i64 addWide(i64 left, i64 right) {
    return left + right;
}

export f32 half(f32 x) {
    return x * 0.5;
}

export u32 length(u8[] text) {
    return text.length;
}

// A slice result: the part of text after the first `count` bytes. Nothing is copied.
export u8[] skip(u8[] text, u32 count) {
    return slice(text.address + count, text.length - count);
}

export Vec2 add(Vec2 a, Vec2 b) {
    return Vec2.make(a.x + b.x, a.y + b.y);
}

export Wrapped wrap(f64 value) {
    return Wrapped.make(value);
}

export u32 isNull(u8* pointer) {
    return cast(u32, pointer == null);
}
```

```js check
// u32 and u64 results are signed on the JavaScript side.
assert.strictEqual(exports.largeUnsigned(), -294967296);
assert.strictEqual(exports.largeUnsigned() >>> 0, 4000000000);
assert.strictEqual(exports.largeUnsigned64(), -1n);
assert.strictEqual(BigInt.asUintN(64, exports.largeUnsigned64()), 0xFFFFFFFFFFFFFFFFn);

// i64 is BigInt in both directions.
assert.strictEqual(exports.addWide(2n ** 40n, 1n), 1099511627777n);
assert.throws(() => exports.addWide(1, 2), TypeError);

// f32 arguments are rounded to f32 first.
assert.strictEqual(exports.half(0.1), Math.fround(0.1) / 2);

// A slice parameter is two arguments; a slice result is an array of two numbers.
assert.strictEqual(exports.length(1024, 5), 5);
assert.deepStrictEqual(exports.skip(1024, 10, 4), [1028, 6]);

// A value struct is one argument per field; the result is an array of the fields.
assert.deepStrictEqual(exports.add(1, 2, 10, 20), [11, 22]);
assert.strictEqual(exports.wrap(1.5), 1.5);

assert.strictEqual(exports.isNull(0), 1);
```

A vector in an exported signature is rejected at compile time:

```bokki error=B0229
export f32x4 twice(f32x4 value) {
    return value + value;
}
```

```text diagnostic
error[B0229]: the result of the exported function 'twice' has the vector type f32x4
error[B0229]: the parameter 'value' of the exported function 'twice' has the vector type f32x4
help: a vector cannot cross the boundary of the module; pass a pointer to it or its lanes
```

Pass a pointer instead; the host sees 16 bytes of memory per vector:

```bokki run
export void twice(f32* values) {
    f32x4.store(values, f32x4.load(values) + f32x4.load(values));
}
```

```js check
const lanes = new Float32Array(exports.memory.buffer, 1024, 4);
lanes.set([1, 2, 3, 4]);
exports.twice(1024);
assert.deepStrictEqual(Array.from(lanes), [2, 4, 6, 8]);
```

## 4. The memory

`exports.memory` is a `WebAssembly.Memory`; `exports.memory.buffer` is its `ArrayBuffer`. All
multi-byte values are little-endian. The module lays the memory out as follows (addresses grow
to the right):

```text
0        16                      S                       H = memory.heap()        memory.size() * 65536
| guard  | stack (grows down)    | static data           | heap (grows up)        |
```

| Region | Content |
| --- | --- |
| guard, `0`–`15` | Never used by the compiler, so that `null` (address 0) points at nothing useful. Reading or writing through `null` is **not** a trap; it reads or writes these bytes. |
| stack | Local arrays, local structs that have an array field, and local variables whose address is taken with `&`. Everything else lives in WebAssembly locals and never touches memory. `S` is `--stack-size` (default 65536; the 16 guard bytes are part of it) rounded up to a multiple of 16. |
| static data | String literals (identical contents are stored once), global arrays and structs, global variables whose address is taken. Only what reachable code uses. |
| heap | Starts at the first multiple of 16 after the static data. The address is the value of `memory.heap()`. The language does not manage it; the standard modules `allocator` and `heap` hand it out ([standard-library.md](standard-library.md)). The host may also use it directly if the module does not. |

Sizes:

- The initial size is the smallest number of 64 KiB pages that holds the stack and the static
  data, at least 1. The heap may therefore start exactly at the end of the memory, with zero bytes
  available until the memory grows. `--memory-pages N` sets a larger initial size.
- The memory grows when bokki code calls `memory.grow(pages)` (the `heap` module does that when
  it runs out) or when the host calls `exports.memory.grow(pages)`. Without `--memory-limit` the
  module declares no maximum and the engine decides how far it can grow (at most 65536 pages,
  4 GiB). `--memory-limit N` declares a maximum of `N` pages.
- A failed `memory.grow` returns `-1` to bokki code and nothing traps; `heap.allocate` then
  returns `null`. A failed `exports.memory.grow` throws `RangeError` in JavaScript.

```bokki run memory-pages=3 memory-limit=4
u8[] greeting = "hello";

export u8* heapStart() {
    return memory.heap();
}

export u32 pages() {
    return memory.size();
}

export i32 grow(u32 pageCount) {
    return memory.grow(pageCount);
}

export u8* greetingAddress() {
    return greeting.address;
}
```

```js check
assert.strictEqual(exports.pages(), 3);
assert.strictEqual(exports.memory.buffer.byteLength, 3 * 65536);
// Default stack size 65536: static data starts there, the heap follows it.
assert.strictEqual(exports.greetingAddress(), 65536);
assert.strictEqual(exports.heapStart(), 65552);
assert.strictEqual(exports.heapStart() % 16, 0);
assert.strictEqual(exports.grow(1), 3);      // the previous size
assert.strictEqual(exports.grow(1), -1);     // the limit of 4 pages is reached
assert.strictEqual(exports.pages(), 4);
assert.throws(() => exports.memory.grow(1), RangeError);
```

### Views are detached when the memory grows

A typed array or `DataView` over `exports.memory.buffer` is valid only until the memory grows.
Growing replaces the buffer: the old `ArrayBuffer` is detached, every view over it gets length
0, reads give `undefined`, writes are silently lost, and constructing a new view on the old
buffer throws `TypeError`. **No exception is thrown at the moment a stale view is used.**

Rule: create views after the last call that can allocate, and never keep one across a call into
the module that may grow the memory (anything that reaches `heap.allocate` or `memory.grow`).
Creating a view is cheap; do it at the point of use.

```bokki run
import heap "heap.bokki";

export u8* allocate(u32 byteCount) {
    return heap.allocate(byteCount, 16);
}
```

```js check
const before = new Uint8Array(exports.memory.buffer);
const oldBuffer = exports.memory.buffer;
assert.strictEqual(before.length, 65536);

const address = exports.allocate(200000) >>> 0;   // grows the memory
assert.notStrictEqual(address, 0);

// The old view is dead, and nothing announces it.
assert.strictEqual(before.length, 0);
assert.strictEqual(oldBuffer.byteLength, 0);
before[0] = 7;
assert.strictEqual(before[0], undefined);
assert.throws(() => new Uint8Array(oldBuffer, 0, 4), TypeError);

// A fresh view sees the grown memory.
const after = new Uint8Array(exports.memory.buffer);
assert.notStrictEqual(exports.memory.buffer, oldBuffer);
assert.ok(after.length >= address + 200000);
```

### Alignment of views

`Float32Array`, `Int32Array`, `Float64Array`, `BigInt64Array` and the other multi-byte views
require a byte offset that is a multiple of their element size, or the constructor throws
`RangeError`. Allocate with a sufficient alignment (`heap.allocate(byteCount, 8)` or `16`), or
read unaligned data with a `DataView` (pass `true` for little-endian). bokki code itself has no
such requirement: loads and stores work at any address.

## 5. Passing arrays and strings

Only numbers cross the boundary. To hand an array or a string to the module, the host needs
memory inside the module: export an allocation function, write the bytes into that memory
through a view, and pass the address and the length. The usual pattern exports a thin wrapper
around the standard `heap` module:

```bokki run
import heap "heap.bokki";

// 16 is enough alignment for every typed array and for vectors.
export u8* allocate(u32 byteCount) {
    return heap.allocate(byteCount, 16);
}

// Gives back everything allocated so far (heap is a bump allocator).
export void release() {
    heap.reset();
}

export f64 sum(f64[] values) {
    f64 total = 0.0;
    u32 index = 0;
    while (index < values.length) {
        total += values[index];
        index += 1;
    }
    return total;
}

// Works in place: the host reads the result from the same memory.
export void scale(f32* values, u32 count, f32 factor) {
    u32 index = 0;
    while (index < count) {
        values[index] = values[index] * factor;
        index += 1;
    }
}

export u32 countByte(u8[] text, u32 value) {
    u32 count = 0;
    u32 index = 0;
    while (index < text.length) {
        if (text[index] == value) {
            count += 1;
        }
        index += 1;
    }
    return count;
}

// Returns a part of the argument: a slice result is an (address, length) pair, no copy.
export u8[] firstWord(u8[] text) {
    u32 index = 0;
    while (index < text.length && text[index] != ' ') {
        index += 1;
    }
    return slice(text.address, index);
}

// Writes ASCII upper case into memory the module allocates and returns it.
export u8[] upperCase(u8[] text) {
    u8* target = heap.allocate(text.length, 1);
    if (target == null) {
        return slice(target, 0);
    }
    u32 index = 0;
    while (index < text.length) {
        u32 byte = text[index];
        if (byte >= 'a' && byte <= 'z') {
            byte -= 32;
        }
        target[index] = byte;
        index += 1;
    }
    return slice(target, text.length);
}
```

```js check
const encoder = new TextEncoder();
const decoder = new TextDecoder();

// Copies a typed array into the module; returns the address.
function copyIn(source) {
    const address = exports.allocate(source.byteLength) >>> 0;
    if (address === 0) throw new Error("out of memory");
    new Uint8Array(exports.memory.buffer, address, source.byteLength)
        .set(new Uint8Array(source.buffer, source.byteOffset, source.byteLength));
    return address;
}

// Copies a string into the module as UTF-8; returns [address, byteLength].
function stringIn(text) {
    const encoded = encoder.encode(text);
    return [copyIn(encoded), encoded.length];
}

// Reads UTF-8 from the module. The view is created here, after every allocation.
function stringOut(address, length) {
    return decoder.decode(new Uint8Array(exports.memory.buffer, address >>> 0, length >>> 0));
}

// An array of f64 in: a slice parameter takes (address, element count).
const numbers = new Float64Array([1.5, 2.5, 4]);
assert.strictEqual(exports.sum(copyIn(numbers), numbers.length), 8);

// An array of f32 in, the result out of the same memory.
const samples = new Float32Array([1, 2, 3]);
const samplesAddress = copyIn(samples);
exports.scale(samplesAddress, samples.length, 0.5);
const scaled = new Float32Array(exports.memory.buffer, samplesAddress, samples.length);
assert.deepStrictEqual(Array.from(scaled), [0.5, 1, 1.5]);

// A string in. The length is in bytes: "가" is three bytes of UTF-8.
const [textAddress, textLength] = stringIn("가 b b");
assert.strictEqual(textLength, 7);
assert.strictEqual(exports.countByte(textAddress, textLength, "b".charCodeAt(0)), 2);

// A string out: a slice result is an array [address, length].
assert.strictEqual(stringOut(...exports.firstWord(...stringIn("hello wasm"))), "hello");
assert.strictEqual(stringOut(...exports.upperCase(...stringIn("hello wasm"))), "HELLO WASM");

// The empty string works: an allocation of 0 bytes returns a valid address.
assert.strictEqual(stringOut(...exports.upperCase(...stringIn(""))), "");

// Give everything back when the work is done (for example once per frame).
exports.release();
```

Notes:

- bokki strings are `u8[]` slices of UTF-8 bytes **without** a terminating zero byte. `.length`
  counts bytes. `TextEncoder`/`TextDecoder` are the matching JavaScript tools.
- Slice indexing is not bounds-checked. If the host passes a wrong length, the module reads or
  writes neighbouring memory without any error (or traps only if the address leaves the memory).
- `heap.allocate` returns `null` (`0`) when the memory cannot grow; check it on the JavaScript
  side as above, or in bokki.
- `heap` only moves upward; `heap.reset()` releases everything at once. Addresses handed out
  before `reset` must not be used afterwards. For other allocation patterns see
  [standard-library.md](standard-library.md).
- A module that does not import `heap` can still receive data: the host can write to any address
  from `memory.heap()` upward, after growing the memory with `exports.memory.grow` if needed.
  Export a function that returns `memory.heap()` to learn the address. Do not mix this with the
  `heap` module in one program; both would use the same bytes.
- Reading a struct from memory: fields lie in declaration order, each at the next multiple of
  its own alignment (`i8 u8` 1, `i16 u16` 2, `i32 u32 f32`, pointers and slices 4,
  `i64 u64 f64` 8, vectors 16); the struct size is rounded up to its largest alignment. A slice
  field is 8 bytes: address, then length. Use a `DataView` or export accessor functions.

## 6. Host imports

A host import block declares functions the host provides. The string is the WebAssembly import
module name, each prototype name is the field name:

```bokki run
import env "env" {
    void log(u8[] message);
    f64 now();
    u64 randomBits();
    u8[] userName();
    void unusedHostFunction(i32 value);
}

u8[32] nameBuffer;

// The host calls this from inside userName() to get memory to write into.
export u8* nameStorage() {
    return nameBuffer;
}

export f64 run() {
    env.log("started");
    env.log(env.userName());
    u64 bits = env.randomBits();
    if (bits == 0xFFFFFFFFFFFFFFFF) {
        env.log("all bits set");
    }
    return env.now();
}
```

```js imports
{
    env: {
        // void log(u8[] message): a slice parameter arrives as two numbers.
        log(address, length) {
            const view = new Uint8Array(instance.exports.memory.buffer, address >>> 0, length >>> 0);
            (globalThis.logged ??= []).push(new TextDecoder().decode(view));
        },
        // f64 now()
        now() {
            return 1234.5;
        },
        // u64 randomBits(): an i64 result must be a BigInt.
        randomBits() {
            return 0xFFFFFFFFFFFFFFFFn;
        },
        // u8[] userName(): a slice result is returned as an array [address, length].
        // The host function calls back into the module to find memory for the bytes.
        userName() {
            const encoded = new TextEncoder().encode("Ada");
            const address = instance.exports.nameStorage() >>> 0;
            new Uint8Array(instance.exports.memory.buffer, address, encoded.length).set(encoded);
            return [address, encoded.length];
        },
    },
}
```

```js check
assert.strictEqual(exports.run(), 1234.5);
assert.deepStrictEqual(globalThis.logged, ["started", "Ada", "all bits set"]);

// Only the host functions that reachable code calls are imported.
const imported = WebAssembly.Module.imports(compiled).map((entry) => entry.module + "." + entry.name);
assert.deepStrictEqual(imported, ["env.log", "env.now", "env.randomBits", "env.userName"]);
```

Rules:

- The import object must hold a function for every import of the compiled module, or
  instantiation throws `LinkError` (`TypeError` when a whole import module such as `env` is
  missing). A host function that no reachable code calls is not imported
  (`unusedHostFunction` above), so it need not be supplied; supplying extra entries is harmless.
  `WebAssembly.Module.imports(module)` lists what a compiled module needs.
- Only functions can be imported. There are no imported globals, memories or tables; the module
  always defines and exports its own memory (and its own function table, when it has one).
- Parameters and results follow the table in [section 3](#3-how-types-cross-the-boundary). A
  host function whose bokki result is a slice or a value struct with several fields must return
  an array (any iterable) with exactly that many values; a result of type `i64`/`u64` must be a
  BigInt. Returning something else throws `TypeError` inside the call.
- A host function may call exported functions of the same instance (re-entrancy is allowed).
  Refer to the instance lazily, as above: the import object is created before the instance
  exists, but the functions run later.
- A view created inside a host function is subject to the same rule as everywhere: create it
  when needed, do not keep it across calls that may grow the memory.
- An exception thrown by a host function propagates through the bokki frames to the JavaScript
  caller of the exported function. bokki code cannot catch it, and stack frames it had taken in
  the linear memory are not released (see [section 8](#8-traps)).
- A slice or pointer given to a host function points into memory that the module may reuse
  later (stack memory of the caller, heap memory before a `reset`). Copy what must outlive the
  call.

## 7. Function values and the table

A bokki program can hold functions in variables: a **function type** is declared with
`function i32 Compare(i32 left, i32 right);` and its values are the functions with that
signature ([language.md](language.md#17-function-types-and-function-values)). Such a value is
a number: the index of the function in the module's one function table.

- A module that takes or calls a function value exports the table as **`table`**
  (`exports.table`, a `WebAssembly.Table`). A module without function values has no such
  export.
- A parameter or result of a function type is an `i32` at the boundary: a Number. `0` is
  `null`. Like every number from the module it is only meaningful for the instance it came
  from.
- **`exports.table.get(index)`** is the function itself — an ordinary callable JavaScript
  function with the parameters and results of [section 3](#3-how-types-cross-the-boundary).
  `get(0)` is `null`.
- The indexes are decided by the compiler. Do not write them into JavaScript as literal
  numbers: get them from an exported function that returns the value.
- The table has a fixed size: `table.grow` throws. A plain JavaScript function cannot be stored
  in it. To give the program a host function as a value, declare it in an import block; in bokki
  `alias.name` is then a function value like any other.
- Treat the table as read-only. (`table.set(index, exportedFunction)` is possible for
  WebAssembly functions and replaces what every bokki value with that number calls; a function
  of the wrong signature there makes the call trap.)
- Calling a function value that is `null`, or through a function type its function does not
  have, traps ([section 8](#8-traps)).

```bokki run
import host "env" {
    void forEachSample(Visitor visitor);       // the host calls the visitor once per sample
}

function i32 Compare(i32 left, i32 right);
function void Visitor(f64 sample);

i32 ascending(i32 left, i32 right) { return left - right; }
i32 descending(i32 left, i32 right) { return right - left; }

export Compare orderAscending() { return ascending; }
export Compare orderDescending() { return descending; }

// The host passes back a number it got from orderAscending or orderDescending.
export i32 largestFirst(i32 left, i32 right, Compare compare) {
    if (compare == null) {
        return left;
    }
    return i32.select(left, right, compare(left, right) > 0);
}

f64 total = 0.0;

void addSample(f64 sample) { total += sample; }

export f64 sumOfSamples() {
    total = 0.0;
    host.forEachSample(addSample);             // a bokki function handed to the host
    return total;
}
```

```js imports
{ env: {
    forEachSample: (visitor) => {
        const visit = globalThis.instanceExports.table.get(visitor);    // number -> function
        for (const sample of [0.5, 1.5, 2.0]) { visit(sample); }
    },
} }
```

```js check
globalThis.instanceExports = exports;                       // host functions find the instance lazily
assert.ok(exports.table instanceof WebAssembly.Table);

const ascending = exports.orderAscending();                 // a small number, never 0
const descending = exports.orderDescending();
assert.ok(ascending > 0 && descending > 0 && ascending !== descending);
assert.strictEqual(exports.largestFirst(3, 8, ascending), 8);
assert.strictEqual(exports.largestFirst(3, 8, descending), 3);
assert.strictEqual(exports.largestFirst(3, 8, 0), 3);       // null

// The value is callable from JavaScript directly.
assert.strictEqual(exports.table.get(ascending)(10, 4), 6);
assert.strictEqual(exports.table.get(0), null);

assert.strictEqual(exports.sumOfSamples(), 4);
```

## 8. Traps

A trap stops the running export call and surfaces in JavaScript as a
`WebAssembly.RuntimeError`. bokki code traps in these cases:

| Cause | V8 message (engine-specific) |
| --- | --- |
| `unreachable()` | `unreachable` |
| Calling a function value that is `null`, or whose function has another signature than the function type of the call | `function signature mismatch` or `null function or function signature mismatch` |
| Calling a function value whose number is not in the table | `table index is out of bounds` |
| Stack overflow detected by the frame check of a function that keeps data on the memory stack | `unreachable` |
| Integer `/` or `%` by zero | `divide by zero`, `remainder by zero` |
| Signed `/` of the smallest value by `-1` | `divide result unrepresentable` |
| A load or store, `memory.copy` or `memory.fill` outside the memory | `memory access out of bounds` |
| Recursion deeper than the engine's own call stack (functions without a memory frame) | `RangeError: Maximum call stack size exceeded` (not a `RuntimeError`) |

These do **not** trap: integer overflow (wraps), `cast` from a real to an integer
(saturates; NaN gives 0), real division by zero (infinity or NaN), dereferencing `null` (reads
the guard bytes), an index outside a slice or an array (reads or writes whatever is there), and
a failed `memory.grow` (returns `-1`).

### After a trap: restore the stack pointer, or discard the instance

The instance object stays callable after a trap, but its state is whatever the interrupted code
left behind: half-updated globals and heap data, and — specific to this compiler — **stack
frames in the linear memory that were never released**. A function that keeps data on the
memory stack lowers the stack pointer on entry and raises it on return; a trap (or an exception
from a host function) skips the return. Each such trap leaks the frames that were active, and
after a stack-overflow trap the stack pointer stays at the bottom, so every later call of a
function with a frame traps immediately.

There are two ways to go on:

1. **Restore the stack pointer.** Read `exports.stack_pointer.value` before the call and
   write it back when the call throws. This undoes the leak completely and costs nothing.
   Save and restore, rather than writing a fixed "top" value: it is then also right when a host
   function that was called by the module calls back into it. What the interrupted code left in
   globals and heap data stays as it is; that is the program's own state to judge.
2. **Discard the instance** and create a new one from the same `WebAssembly.Module`
   (compilation is not repeated). Everything starts clean, and the program state is lost.

```js
function guarded(exports, call) {
  const pointer = exports.stack_pointer;          // undefined when the module has no frames
  const saved = pointer ? pointer.value : 0;
  try {
    return call();
  } catch (error) {
    if (pointer) pointer.value = saved;
    throw error;
  }
}
```

```bokki run
// A local array puts this function's frame (256 bytes) on the memory stack.
export i32 depthSum(i32 depth) {
    i32[60] scratch;
    scratch[0] = depth;
    if (depth == 0) {
        return 0;
    }
    return depthSum(depth - 1) + scratch[0];
}

export i32 quotient(i32 left, i32 right) {
    return left / right;
}
```

```js check
assert.strictEqual(exports.depthSum(10), 55);

// Division by zero: a RuntimeError; this function has no memory frame, so nothing leaks.
assert.throws(() => exports.quotient(1, 0), WebAssembly.RuntimeError);
assert.strictEqual(exports.quotient(6, 3), 2);

// 300 frames of 256 bytes do not fit the default stack of 65536 bytes.
assert.throws(() => exports.depthSum(300), WebAssembly.RuntimeError);

// The frames of the interrupted calls were not released: the stack is still full.
assert.throws(() => exports.depthSum(10), WebAssembly.RuntimeError);
assert.throws(() => exports.depthSum(0), WebAssembly.RuntimeError);

// Way 2: a new instance of the same compiled module starts clean.
const fresh = new WebAssembly.Instance(compiled, {}).exports;
assert.strictEqual(fresh.depthSum(10), 55);

// Way 1: save the stack pointer before the call, write it back after the trap.
assert.ok(fresh.stack_pointer instanceof WebAssembly.Global);
const saved = fresh.stack_pointer.value;
assert.throws(() => fresh.depthSum(300), WebAssembly.RuntimeError);
assert.throws(() => fresh.depthSum(10), WebAssembly.RuntimeError);      // still full
fresh.stack_pointer.value = saved;
assert.strictEqual(fresh.depthSum(10), 55);                             // usable again
```

An exception thrown by a host function passes through the module in the same way and needs the
same treatment. If the stack is too small for the program, raise it with `--stack-size`.

## 9. Required WebAssembly features

The output is a WebAssembly 1.0 module plus the following post-1.0 features. Which ones a given
module uses depends on the source:

| Feature | Used when | Chrome | Firefox | Safari |
| --- | --- | --- | --- | --- |
| Bulk memory (`memory.copy`, `memory.fill`) | `memory.copy`/`memory.fill` are called; a local array or a local struct with an array field exists (it is zeroed with `memory.fill`); a struct that lives in memory is assigned as a whole | 75 | 79 | 15 |
| Saturating float-to-int (`trunc_sat`) | any `cast` from `f32`/`f64` to an integer type | 75 | 64 | 15 |
| Multi-value | a function reachable from an export returns a slice or a value struct with more than one field (exported, internal or host function) | 85 | 78 | 13.1 |
| Fixed-width SIMD | a vector type (`v128`, `f32x4`, …) is used | 91 | 89 | 16.4 |
| Relaxed SIMD | a `relaxed_…` built-in is used; needs `--feature relaxed-simd` at compile time | 114 | 145 | not confirmed |
| JS BigInt ↔ `i64` | an exported or host function has an `i64`/`u64` parameter or result | 85 | 78 | 14.1 |

Not used by the output: sign-extension instructions, mutable-global imports or exports,
reference types, tables, tail calls, exceptions, threads, memory64, multiple memories. A start
function is never emitted.

The version numbers were written from memory of the public feature tables (webassembly.org,
MDN). They were **not** looked up again and **not** tested for this document: check them against
a current table before relying on one, or use the feature detection below. The Safari version
for relaxed SIMD is unknown. The examples of this document were run on Node.js 26 (V8) only.
The standard modules use only bulk memory, saturating conversion and multi-value, except
the `…Vector` functions of `bytes`, which use SIMD.

### Feature detection

`WebAssembly.validate` on a tiny module that uses one feature tells whether the engine accepts
it. The byte arrays below were produced with `cupbokki` from the WAT in the comments.

```bokki run
export i32 placeholder() {
    return 0;
}
```

```js check
const featureModules = {
    // (module (memory 1) (func i32.const 0 i32.const 0 i32.const 0 memory.fill))
    bulkMemory: [0, 97, 115, 109, 1, 0, 0, 0, 1, 4, 1, 96, 0, 0, 3, 2, 1, 0, 5, 3, 1, 0, 1, 10, 13, 1, 11, 0, 65, 0, 65, 0, 65, 0, 252, 11, 0, 11],
    // (module (func (param f32) (result i32) local.get 0 i32.trunc_sat_f32_s))
    saturatingConversion: [0, 97, 115, 109, 1, 0, 0, 0, 1, 6, 1, 96, 1, 125, 1, 127, 3, 2, 1, 0, 10, 8, 1, 6, 0, 32, 0, 252, 0, 11],
    // (module (func (result i32 i32) i32.const 0 i32.const 0))
    multiValue: [0, 97, 115, 109, 1, 0, 0, 0, 1, 6, 1, 96, 0, 2, 127, 127, 3, 2, 1, 0, 10, 8, 1, 6, 0, 65, 0, 65, 0, 11],
    // (module (func (result v128) i32.const 0 i8x16.splat))
    simd: [0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 123, 3, 2, 1, 0, 10, 8, 1, 6, 0, 65, 0, 253, 15, 11],
    // (module (func (param v128) (result v128) local.get 0 local.get 0 i8x16.relaxed_swizzle))
    relaxedSimd: [0, 97, 115, 109, 1, 0, 0, 0, 1, 6, 1, 96, 1, 123, 1, 123, 3, 2, 1, 0, 10, 11, 1, 9, 0, 32, 0, 32, 0, 253, 128, 2, 11],
};

function detectFeatures() {
    const supported = {};
    for (const [name, moduleBytes] of Object.entries(featureModules)) {
        supported[name] = WebAssembly.validate(new Uint8Array(moduleBytes));
    }
    return supported;
}

const supported = detectFeatures();
assert.deepStrictEqual(Object.keys(supported), ["bulkMemory", "saturatingConversion", "multiValue", "simd", "relaxedSimd"]);
// Node.js 26 (V8) has all five.
assert.ok(supported.bulkMemory && supported.saturatingConversion && supported.multiValue && supported.simd);
assert.strictEqual(typeof supported.relaxedSimd, "boolean");

// A feature the engine lacks makes validation fail instead of throwing.
assert.strictEqual(WebAssembly.validate(new Uint8Array([0, 97, 115, 109, 1, 0, 0, 0, 255])), false);
```

To support engines without SIMD, compile two modules (one written with vector types, one
without) and load the one `detectFeatures().simd` allows. Results of relaxed SIMD instructions
may differ between engines and CPUs by design; do not use them where bit-identical results
matter.

## 10. Complete example

Three files. Build with `cupbokki stats.bokki` (writes `stats.wasm`), put the three files and
`stats.wasm` in one folder and serve the folder with any static file server
(`fetch` does not work from `file://` URLs).

`stats.bokki`:

```bokki run
import heap "heap.bokki";

import env "env" {
    void report(u8[] label, f64 value);
}

export u8* allocate(u32 byteCount) {
    return heap.allocate(byteCount, 16);
}

export void release() {
    heap.reset();
}

// Mean of the values; also reports the smallest and the largest to the host.
export f64 mean(f64[] values) {
    if (values.length == 0) {
        return 0.0;
    }
    f64 total = 0.0;
    f64 smallest = values[0];
    f64 largest = values[0];
    u32 index = 0;
    while (index < values.length) {
        f64 value = values[index];
        total += value;
        smallest = f64.min(smallest, value);
        largest = f64.max(largest, value);
        index += 1;
    }
    env.report("min", smallest);
    env.report("max", largest);
    return total / cast(f64, values.length);
}

// Reverses the bytes of text in place.
export void reverseBytes(u8[] text) {
    if (text.length < 2) {
        return;
    }
    u32 low = 0;
    u32 high = text.length - 1;
    while (low < high) {
        u32 kept = text[low];
        text[low] = text[high];
        text[high] = kept;
        low += 1;
        high -= 1;
    }
}
```

The test suite runs this module in Node.js with the same import object and the same two wrapper
functions that `main.js` below uses (only `fetch` is replaced by the already loaded module):

```js imports
{
    env: {
        report(address, length, value) {
            const view = new Uint8Array(instance.exports.memory.buffer, address >>> 0, length >>> 0);
            (globalThis.reports ??= []).push(new TextDecoder().decode(view) + " = " + value);
        },
    },
}
```

```js check
const decoder = new TextDecoder();
const encoder = new TextEncoder();

function allocate(byteCount) {
    const address = exports.allocate(byteCount) >>> 0;
    if (address === 0) throw new Error("the module is out of memory");
    return address;
}

function mean(numbers) {
    const address = allocate(numbers.length * 8);
    new Float64Array(exports.memory.buffer, address, numbers.length).set(numbers);
    const result = exports.mean(address, numbers.length);
    exports.release();
    return result;
}

function reverse(text) {
    const encoded = encoder.encode(text);
    const address = allocate(encoded.length);
    new Uint8Array(exports.memory.buffer, address, encoded.length).set(encoded);
    exports.reverseBytes(address, encoded.length);
    const result = decoder.decode(new Uint8Array(exports.memory.buffer, address, encoded.length));
    exports.release();
    return result;
}

assert.strictEqual(mean([3, 1, 4, 1, 5, 9, 2, 6]), 3.875);
assert.deepStrictEqual(globalThis.reports, ["min = 1", "max = 9"]);
assert.strictEqual(reverse("bokki"), "ikkob");
assert.strictEqual(reverse(""), "");
assert.strictEqual(mean([]), 0);
// A large input makes the heap grow the memory; the wrappers create their views afterwards.
const many = new Array(100000).fill(2);
assert.strictEqual(mean(many), 2);
```

`main.js` (an ES module; `loadStats` takes the URL of the `.wasm` file and a callback):

```js
export async function loadStats(url, onReport) {
    const decoder = new TextDecoder();
    const encoder = new TextEncoder();
    let exports = null;

    const importObject = {
        env: {
            report(address, length, value) {
                const view = new Uint8Array(exports.memory.buffer, address >>> 0, length >>> 0);
                onReport(decoder.decode(view), value);
            },
        },
    };

    const response = await fetch(url);
    const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), importObject);
    exports = instance.exports;

    function allocate(byteCount) {
        const address = exports.allocate(byteCount) >>> 0;
        if (address === 0) throw new Error("the module is out of memory");
        return address;
    }

    return {
        mean(numbers) {
            const address = allocate(numbers.length * 8);
            new Float64Array(exports.memory.buffer, address, numbers.length).set(numbers);
            const result = exports.mean(address, numbers.length);
            exports.release();
            return result;
        },
        reverse(text) {
            const encoded = encoder.encode(text);
            const address = allocate(encoded.length);
            new Uint8Array(exports.memory.buffer, address, encoded.length).set(encoded);
            exports.reverseBytes(address, encoded.length);
            const result = decoder.decode(new Uint8Array(exports.memory.buffer, address, encoded.length));
            exports.release();
            return result;
        },
    };
}
```

`index.html`:

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>stats.bokki</title>
</head>
<body>
<pre id="output">loading…</pre>
<script type="module">
import { loadStats } from "./main.js";

const lines = [];
const stats = await loadStats("stats.wasm", (label, value) => lines.push(label + " = " + value));
lines.push("mean = " + stats.mean([3, 1, 4, 1, 5, 9, 2, 6]));
lines.push("reverse = " + stats.reverse("bokki"));
document.getElementById("output").textContent = lines.join("\n");
</script>
</body>
</html>
```

The page shows (checked by serving the four files from a local static server and opening the
page in a Chromium-based browser):

```text
min = 1
max = 9
mean = 3.875
reverse = ikkob
```

## 11. Checklist

- Instantiate with an import object that has every host function the module imports.
- Call only functions exported by the entry file; read memory through `exports.memory.buffer`.
- `>>> 0` on every `u32` and pointer result; `BigInt.asUintN(64, …)` on every `u64` result;
  BigInt arguments for `i64`/`u64`.
- A slice is two arguments going in and an array of two coming out; lengths count elements.
- Strings are UTF-8 bytes without a terminator: `TextEncoder` in, `TextDecoder` out.
- Create typed-array views after the last allocation and never keep them across calls that may
  grow the memory.
- Multi-byte views need aligned addresses: allocate with alignment 8 or 16.
- Check for a `null` (`0`) address from `heap.allocate`.
- A function value is a number: call it with `exports.table.get(number)(…)`, pass it back as
  the number, never invent one.
- After a `WebAssembly.RuntimeError`, throw the instance away and create a new one.
- Nothing is bounds-checked: wrong lengths corrupt memory silently.
