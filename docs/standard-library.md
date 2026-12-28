# Standard library

The standard modules are bokki script files built into the `cupbokki` executable. A program
imports one by its file name:

```bokki
import heap "heap.bokki";
import text "text.bokki";

export u32 firstComma(u8[] line) {
    return cast(u32, text.findByte(line, ','));
}

export u8* block(u32 byteCount) {
    return heap.allocate(byteCount, 8);
}
```

| Module | File | Content |
| --- | --- | --- |
| [`heap`](#heap) | `heap.bokki` | A bump allocator over the memory above `memory.heap()`: allocate, then give everything back at once. |
| [`allocator`](#allocator) | `allocator.bokki` | A general allocator with individual release (`malloc`, `free`, `realloc`, `calloc`, `aligned_alloc` of C). |
| [`pages`](#pages) | `pages.bokki` | The owner of the memory above `memory.heap()`, from which `heap` and `allocator` take theirs. For writing another allocator. |
| [`bytes`](#bytes) | `bytes.bokki` | Raw memory ranges: compare, search, count, swap, reverse, typed fills (`memcmp`, `memchr`, … of C). |
| [`text`](#text) | `text.bokki` | Byte strings (`u8[]`): comparison, search, splitting, case, trimming, UTF-8, C strings, number parsing and formatting. |
| [`sort`](#sort) | `sort.bokki` | Sorting and binary search for arrays of numbers. |
| [`random`](#random) | `random.bokki` | The PCG32 pseudo-random generator: integers, reals, ranges, Gaussian numbers, shuffling. |
| [`math`](#math) | `math.bokki` | `sin cos tan asin acos atan atan2 exp log pow fmod remainder cbrt exp2 expm1 log2 log10 log1p sinh cosh tanh asinh acosh atanh hypot powi` for `f32`. |
| [`math64`](#math64) | `math64.bokki` | The same twenty-six functions for `f64`. |

General facts, true for every module:

- **Import name.** The name after `import` is chosen by the importer (`import t "text.bokki";`
  makes `t.find`). A parameter or local variable of the importing file cannot have the same
  name as an import: with `import text "text.bokki";` no variable of that file may be called
  `text` (`B0410`). The examples below therefore never name a variable `text`, `bytes`, `sort`,
  `heap`, `allocator`, `pages`, `random` or `math`.
- **Lookup order.** An import path is looked for (1) in the folder of the importing file,
  (2) in the `--library` folders in the order given, (3) among the built-in standard modules.
  A file called `heap.bokki` beside the importing file therefore replaces the standard `heap`
  for that file.
- **Cost.** Only functions reachable from an exported function of the entry file are emitted.
  Importing a module adds nothing by itself; calling `text.equal` adds `text.equal` and what it
  calls, not the rest of `text`.
- **No host functions.** No standard module imports anything from the host, so results do not
  depend on the engine. The mathematical functions give the same bits everywhere.
- **No allocation.** Only `heap` and `allocator` hand out memory. Every other function that produces bytes
  writes them into a buffer the caller passes and returns the written part; when the buffer is
  too short it returns an empty slice (length 0) and the content of the buffer is unspecified.
- **No bounds checks.** Like the language, the modules trust the lengths and counts they are
  given.
- **Truth values** are `i32`: 1 or 0. **Positions** are byte positions; a search that finds
  nothing returns `-1` (`i32`), so texts and ranges searched this way must be shorter than
  2^31 bytes.
- Types of other modules are written with the import name: `text.ParsedReal`, `text.Token`.

Every `bokki` block in this document is compiled by the test suite and every `js check` block
is executed in Node.js against the `bokki run` block before it (`exports` is
`instance.exports`, `assert` is Node's `assert`). How slices, structures and 64-bit integers
look from JavaScript is described in [javascript-host.md](javascript-host.md); in short: a
`u8[]` parameter is two arguments (address, length), a slice or structure result is an array,
and `i64`/`u64` are BigInt.

---

## heap

```bokki
import heap "heap.bokki";

export u8* example() {
    return heap.allocate(64, 16);
}
```

A bump allocator for one run of memory from `memory.heap()` upward. `allocate` only moves a
pointer forward and grows the memory when it runs out; this module cannot free one block.
`reset` gives everything back at once. This fits work that is done in rounds (a frame, a
request, one call from the host): allocate freely during the round, `reset` at its end.
Programs that must free individual blocks use [`allocator`](#allocator).

The module keeps its state in globals. Everything in the program that imports `heap.bokki`
shares it.

**Together with `allocator`.** Both modules take their memory from [`pages`](#pages) and can
be used in one program. The run of `heap` is one piece: it starts at the first free address at
the time of the first `heap.allocate` and can grow only while nobody else has taken the memory
right above it. Once `allocator` has taken memory above the run, `heap.allocate` returns `null`
instead of growing, and keeps handing out what the run already holds. A program that uses both
therefore gives the run its largest size first: `heap.allocate(capacity, 1); heap.reset();`.

### `heap.allocate`

```text
u8* allocate(u32 byteCount, u32 alignment)
```

Returns the address of `byteCount` bytes that start at a multiple of `alignment`, or `null`.

- `alignment` must be a power of two (1, 2, 4, 8, 16, …). Anything else, including 0, returns
  `null`.
- When the block does not fit into the current memory, the memory is grown by exactly the
  missing number of 64 KiB pages with `memory.grow`. If that fails (the engine refuses, or the
  `--memory-limit` is reached) the result is `null` and nothing changes. The result is also
  `null` when the block does not fit into the run and another module has taken the memory
  above it (see above).
- A block may not end at or beyond address 4 GiB; such a request returns `null`.
- `byteCount` 0 is allowed: the result is a valid aligned address (not `null`) and no memory
  is taken.
- Memory from a first-time allocation is zero (fresh WebAssembly memory is zero). After
  `reset`, reused memory holds whatever was written before; clear it with `memory.fill` if
  needed.
- Cast the result to the pointer type needed: `cast(f32*, heap.allocate(count * size(f32), 4))`.
  Use an alignment of at least the element size when JavaScript will look at the block through
  a typed array, and 16 for vectors if aligned addresses are wanted (vector loads and stores
  work at any address).
- The multiplication `count * size(T)` wraps around on overflow like every `u32` arithmetic;
  check `count` before multiplying when it comes from outside.

### `heap.reset`

```text
void reset()
```

Makes the next allocation start at `memory.heap()` again. Every address handed out before is
free to be reused, so nothing obtained before the call may be used after it. The memory does not
shrink (WebAssembly memory never does).

```bokki run memory-limit=3
import heap "heap.bokki";

export u8* heapStart() {
    return memory.heap();
}

export u8* allocate(u32 byteCount, u32 alignment) {
    return heap.allocate(byteCount, alignment);
}

export void reset() {
    heap.reset();
}

export u32 pages() {
    return memory.size();
}

// The usual shape: a typed array of `count` elements, or a trap when memory is exhausted.
export f64* makeTable(u32 count) {
    u8* block = heap.allocate(count * size(f64), 8);
    if (block == null) {
        unreachable();
    }
    return cast(f64*, block);
}
```

```js check
const start = exports.heapStart();
assert.strictEqual(start % 16, 0);

// Blocks follow each other; each starts at a multiple of its alignment.
assert.strictEqual(exports.allocate(10, 1), start);
assert.strictEqual(exports.allocate(4, 4), start + 12);
assert.strictEqual(exports.allocate(1, 16), start + 16);
// A request of 0 bytes gives the current aligned position and takes nothing.
assert.strictEqual(exports.allocate(0, 1), start + 17);
assert.strictEqual(exports.allocate(0, 1), start + 17);

// The alignment has to be a power of two.
assert.strictEqual(exports.allocate(8, 0), 0);
assert.strictEqual(exports.allocate(8, 3), 0);
assert.strictEqual(exports.allocate(8, 24), 0);

// The memory grows by whole pages when needed ...
const before = exports.pages();
assert.notStrictEqual(exports.allocate(100000, 8), 0);
assert.ok(exports.pages() > before);
assert.strictEqual(exports.pages(), 3);
// ... and allocate returns null when it cannot grow (the module was built with a limit of 3 pages).
assert.strictEqual(exports.allocate(100000, 8), 0);
assert.strictEqual(exports.allocate(0xFFFFFFF0, 1), 0);
assert.strictEqual(exports.pages(), 3);

// reset starts over at the same address; the memory keeps its size.
exports.reset();
assert.strictEqual(exports.allocate(10, 1), start);
assert.strictEqual(exports.pages(), 3);

assert.strictEqual(exports.makeTable(4) % 8, 0);
assert.throws(() => exports.makeTable(100000), WebAssembly.RuntimeError);
```

---

## allocator

```bokki
import allocator "allocator.bokki";

struct Node {
    i32 value;
    Node* following;
}

export Node* makeNode(i32 value) {
    Node* node = cast(Node*, allocator.allocate(size(Node)));
    if (node == null) {
        unreachable();
    }
    node.value = value;
    node.following = null;
    return node;
}

export void dropNode(Node* node) {
    allocator.release(cast(u8*, node));
}
```

A general allocator: blocks of any size that are given back one at a time, in any order. It is
what `malloc`, `free`, `realloc`, `calloc` and `aligned_alloc` are in C:

| C | `allocator` |
| --- | --- |
| `malloc(n)` | `allocator.allocate(n)` |
| `free(p)` | `allocator.release(p)` |
| `realloc(p, n)` | `allocator.resize(p, n)` (but a size of 0 does not release) |
| `calloc(count, size)` | `allocator.allocateArray(count, size)` |
| `aligned_alloc(alignment, n)` | `allocator.allocateAligned(n, alignment)` (the size comes first) |
| `malloc_usable_size(p)` | `allocator.usableSize(p)` |

How it works, as far as a user needs to know:

- **Method.** Two-level segregated fit with boundary tags. `allocate`, `release` and a `resize`
  that does not move take a time that does not depend on the number of blocks (no loop over
  blocks); a `resize` that moves and the zeroing functions take time in proportion to the bytes.
- **Alignment.** Every address handed out is a multiple of 16, enough for every type of the
  language including `v128`.
- **Overhead.** Each block has a 4-byte header in front and its whole size is a multiple of 16,
  at least 16: a request of `n` bytes takes `n + 4` rounded up to a multiple of 16. A request
  for 1 to 12 bytes takes 16 bytes, 13 to 28 take 32, 1000 take 1008.
- **Reuse.** A released block is joined at once with free blocks on either side, and is handed
  out again by later requests. Releasing everything makes the memory one free block again.
- **Growth.** Memory is taken from [`pages`](#pages), which grows the WebAssembly memory with
  `memory.grow`, in steps that end at a 64 KiB page: as much as the request needs, and at least
  an eighth of what the allocator already holds. Memory is never given back to the engine
  (a WebAssembly memory cannot shrink); `bytesReserved` never becomes smaller.
- **Exhaustion.** When the memory cannot grow (the engine refuses or `--memory-limit` is
  reached) the allocating functions return `null`; they never trap. The largest request is
  0xF0000000 bytes; anything above returns `null`.
- **Misuse.** `release` and `resize` trap (`unreachable`) when the address cannot be a block
  in use: not a multiple of 16, outside the allocator's memory, already released (a double
  release), or with a header that was written over. This is a cheap plausibility check, not a
  guarantee: a block that was released and whose bytes were handed out again is not recognised,
  and writing beyond the end of a block destroys the header of the next block without notice
  until that block is released or [`allocator.check`](#allocatorcheck) is called. Writing to
  a block after its release destroys the links the allocator keeps in free blocks; a later
  call can then trap with a memory access out of bounds or hand out wrong addresses.
- **State** is kept in globals of the module, shared by everything in the program that
  imports `allocator.bokki`.
- **Code size.** The example module at the end of this section, which calls every function of
  the allocator, compiles to a `.wasm` file of about 2.8 KiB.
- **With `heap`.** Both can be used in one program; see [`heap`](#heap) for what that means for
  the bump allocator.

### `allocator.allocate`

```text
u8* allocate(u32 byteCount)
```

Returns the address of `byteCount` bytes, a multiple of 16, or `null` when the memory cannot
grow far enough or `byteCount` is above 0xF0000000. The bytes are **not cleared**: they are 0
in memory that was never used and hold old content in reused memory.

A request for 0 bytes returns a block of its own (not `null`), different from every other
block, which is released like any other.

### `allocator.allocateZeroed`

```text
u8* allocateZeroed(u32 byteCount)
```

Like [`allocator.allocate`](#allocatorallocate), with every byte of the block set to 0.

### `allocator.allocateArray`

```text
u8* allocateArray(u32 count, u32 elementBytes)
```

`count` elements of `elementBytes` bytes each, every byte 0. Unlike `allocate(count * size(T))`
it returns `null` when the product does not fit into 32 bits instead of wrapping around, so it
is the safe choice when `count` comes from outside.

### `allocator.allocateAligned`

```text
u8* allocateAligned(u32 byteCount, u32 alignment)
```

`byteCount` bytes at a multiple of `alignment`, which must be a power of two; anything else,
including 0, returns `null`. An alignment of 16 or less gives what `allocate` gives. The block
is released and resized like any other; a `resize` that has to move it keeps only the
alignment of 16.

### `allocator.release`

```text
void release(u8* block)
```

Gives a block back. `null` is allowed and does nothing. The block must not be used afterwards.
Traps when the address is not a block in use, which includes releasing the same block twice
(see *Misuse* above for the limits of that check).

### `allocator.resize`

```text
u8* resize(u8* block, u32 byteCount)
```

Changes the size of a block to `byteCount` bytes and returns its address. The address is the
old one when the block could shrink or grow where it is; otherwise a new block is allocated,
the bytes are copied and the old block is released, so **always continue with the returned
address**. The bytes up to the smaller of the old and the new size are kept; bytes gained are
not cleared.

- `resize(null, n)` is `allocate(n)`.
- When the result is `null` (the memory cannot grow or `byteCount` is above 0xF0000000) the
  old block is untouched and still in use. Do not overwrite the only copy of the old address
  with the result before testing it.
- `resize(block, 0)` shrinks the block to the smallest size and returns it; it does **not**
  release it (this differs from some C libraries).
- Traps like `release` when `block` is not a block in use.

### `allocator.usableSize`

```text
u32 usableSize(u8* block)
```

The number of bytes that may be used at `block`: what was asked for, or a little more because
of rounding (12 for a request of 1 to 12 bytes, 28 for 13 to 28, 108 for 100). 0 for `null`.
The address must be a block in use; for any other address the result is meaningless (this
function does not trap).

### `allocator.bytesInUse`

```text
u32 bytesInUse()
```

The bytes held by the blocks in use, headers and rounding included (16 after one
`allocate(10)`). It returns to its earlier value when blocks are released, which makes it a
simple leak test: compare it before and after a piece of work.

### `allocator.bytesReserved`

```text
u32 bytesReserved()
```

The bytes the allocator has taken from `pages` so far, 0 before the first allocation. It never
becomes smaller.

### `allocator.check`

```text
i32 check()
```

Walks all the allocator's memory and all its lists: 1 when every header, flag, link and count
agrees, 0 when something was written over or released wrongly. It takes time in proportion to
the number of blocks and is meant for tests and for hunting an error, for example after each
step of a suspect piece of code.

```bokki run memory-limit=64
import allocator "allocator.bokki";

export u8* allocate(u32 byteCount) {
    return allocator.allocate(byteCount);
}

export u8* allocateZeroed(u32 byteCount) {
    return allocator.allocateZeroed(byteCount);
}

export u8* allocateArray(u32 count, u32 elementBytes) {
    return allocator.allocateArray(count, elementBytes);
}

export u8* allocateAligned(u32 byteCount, u32 alignment) {
    return allocator.allocateAligned(byteCount, alignment);
}

export void release(u8* block) {
    allocator.release(block);
}

export u8* resize(u8* block, u32 byteCount) {
    return allocator.resize(block, byteCount);
}

export u32 usableSize(u8* block) {
    return allocator.usableSize(block);
}

export u32 bytesInUse() {
    return allocator.bytesInUse();
}

export u32 bytesReserved() {
    return allocator.bytesReserved();
}

export i32 check() {
    return allocator.check();
}

export u32 pages() {
    return memory.size();
}

// The usual shape of a growing array: double the capacity, keep the old block on failure.
struct Numbers {
    f64* items;
    u32 count;
    u32 capacity;
}

Numbers numbers;

export i32 append(f64 value) {
    if (numbers.count == numbers.capacity) {
        u32 capacity = numbers.capacity * 2;
        if (capacity == 0) {
            capacity = 4;
        }
        u8* grown = allocator.resize(cast(u8*, numbers.items), capacity * size(f64));
        if (grown == null) {
            return 0;
        }
        numbers.items = cast(f64*, grown);
        numbers.capacity = capacity;
    }
    numbers.items[numbers.count] = value;
    numbers.count += 1;
    return 1;
}

export f64 sum() {
    f64 total = 0.0;
    u32 index = 0;
    while (index < numbers.count) {
        total += numbers.items[index];
        index += 1;
    }
    return total;
}
```

```js check
const memory = () => new Uint8Array(exports.memory.buffer);
const address = (value) => value >>> 0;
const traps = (action) => assert.throws(action, WebAssembly.RuntimeError);

assert.strictEqual(exports.bytesReserved(), 0);
assert.strictEqual(exports.bytesInUse(), 0);
assert.strictEqual(exports.check(), 1);

// Addresses are multiples of 16; the size is rounded up to (multiple of 16) - 4.
const first = address(exports.allocate(10));
assert.strictEqual(first % 16, 0);
assert.strictEqual(exports.usableSize(first), 12);
assert.strictEqual(exports.bytesInUse(), 16);
assert.ok(exports.bytesReserved() > 0);
const second = address(exports.allocate(100));
assert.strictEqual(second, first + 16);
assert.strictEqual(exports.usableSize(second), 108);
assert.strictEqual(exports.bytesInUse(), 16 + 112);
for (const [request, usable] of [[1, 12], [12, 12], [13, 28], [28, 28], [29, 44], [1000, 1004]]) {
    const block = exports.allocate(request);
    assert.strictEqual(exports.usableSize(block), usable);
    exports.release(block);
}
assert.strictEqual(exports.usableSize(0), 0);

// A request for 0 bytes is a block of its own.
const empty = address(exports.allocate(0));
const empty2 = address(exports.allocate(0));
assert.ok(empty !== 0 && empty2 !== 0 && empty !== empty2);
exports.release(empty);
exports.release(empty2);

// A released block is handed out again; the count of bytes in use goes back.
exports.release(first);
assert.strictEqual(exports.bytesInUse(), 112);
assert.strictEqual(address(exports.allocate(10)), first);

// release(null) does nothing; a second release and a wrong address trap.
exports.release(0);
const doomed = address(exports.allocate(40));
exports.release(doomed);
traps(() => exports.release(doomed));
traps(() => exports.resize(doomed, 80));
traps(() => exports.release(second + 8));
traps(() => exports.release(second + 16));
traps(() => exports.release(4));
assert.strictEqual(exports.check(), 1);

// allocate does not clear reused memory; allocateZeroed and allocateArray do.
const dirty = address(exports.allocate(64));
memory().fill(0xAA, dirty, dirty + 64);
exports.release(dirty);
const cleared = address(exports.allocateZeroed(64));
assert.strictEqual(cleared, dirty);
assert.ok(memory().subarray(cleared, cleared + 64).every((byte) => byte === 0));
exports.release(cleared);
const again = address(exports.allocate(64));
memory().fill(0xAA, again, again + 64);
exports.release(again);
const table = address(exports.allocateArray(8, 8));
assert.ok(memory().subarray(table, table + 64).every((byte) => byte === 0));
exports.release(table);
// The product is checked.
assert.strictEqual(exports.allocateArray(0x10000, 0x10000), 0);
assert.notStrictEqual(exports.allocateArray(0, 8), 0);

// Alignment: a power of two, as large as wanted.
for (const alignment of [1, 8, 16, 32, 64, 4096, 65536]) {
    const block = address(exports.allocateAligned(100, alignment));
    assert.ok(block !== 0 && block % alignment === 0 && block % 16 === 0);
    assert.ok(exports.usableSize(block) >= 100);
    exports.release(block);
}
for (const alignment of [0, 3, 24]) assert.strictEqual(exports.allocateAligned(100, alignment), 0);

// resize: in place when it can, otherwise the content moves along.
const block = address(exports.allocate(100));
const neighbour = address(exports.allocate(100));
for (let index = 0; index < 100; index++) memory()[block + index] = index;
assert.strictEqual(address(exports.resize(block, 50)), block);
assert.strictEqual(address(exports.resize(block, 100)), block);
const moved = address(exports.resize(block, 5000));
assert.notStrictEqual(moved, block);
assert.ok(exports.usableSize(moved) >= 5000);
// (Bytes 50 to 99 were given up by the shrink; the first 50 are guaranteed.)
for (let index = 0; index < 50; index++) assert.strictEqual(memory()[moved + index], index);
traps(() => exports.release(block));
// resize(null, n) allocates; resize(block, 0) keeps a smallest block.
const fresh = address(exports.resize(0, 40));
assert.notStrictEqual(fresh, 0);
assert.strictEqual(address(exports.resize(fresh, 0)), fresh);
assert.strictEqual(exports.usableSize(fresh), 12);
// A resize that cannot be met leaves the block alone.
assert.strictEqual(exports.resize(fresh, 0xF0000001), 0);
assert.strictEqual(exports.resize(fresh, 100 * 65536), 0);
assert.strictEqual(exports.usableSize(fresh), 12);
exports.release(fresh);
exports.release(moved);
exports.release(neighbour);

// Requests that are too large give null, without a trap.
assert.strictEqual(exports.allocate(0xF0000001), 0);
assert.strictEqual(exports.allocate(0xFFFFFFFF), 0);
assert.strictEqual(exports.allocate(64 * 65536), 0);

// The growing array.
for (let index = 1; index <= 1000; index++) assert.strictEqual(exports.append(index), 1);
assert.strictEqual(exports.sum(), 500500);
assert.strictEqual(exports.check(), 1);

// Growth up to the limit of 64 pages, then null; nothing is lost on the way.
const inUse = exports.bytesInUse();
const blocks = [];
for (;;) {
    const large = address(exports.allocate(65536));
    if (large === 0) break;
    blocks.push(large);
}
assert.ok(blocks.length >= 50 && blocks.length < 64);
assert.strictEqual(exports.pages(), 64);
assert.strictEqual(new Set(blocks).size, blocks.length);
const reserved = exports.bytesReserved();
// Released in a scattered order, the blocks join into one again ...
blocks.sort((left, right) => (left * 7919) % 104729 - (right * 7919) % 104729);
for (const large of blocks) exports.release(large);
assert.strictEqual(exports.bytesInUse(), inUse);
assert.strictEqual(exports.bytesReserved(), reserved);
assert.strictEqual(exports.check(), 1);
// ... so a block as large as all of them together fits without new memory.
const whole = address(exports.allocate(blocks.length * 65536));
assert.notStrictEqual(whole, 0);
assert.strictEqual(exports.pages(), 64);
exports.release(whole);

// Writing beyond the end of a block is not stopped, but check() sees it.
const victim = address(exports.allocate(24));
const after = address(exports.allocate(24));
memory().fill(0xFF, victim, victim + 40);
assert.strictEqual(exports.check(), 0);
```

---

## pages

```bokki
import pages "pages.bokki";

// A minimal allocator of one's own: 4096 bytes at a time, never given back.
export u8* takeBlock() {
    u8* block = pages.end();
    if (!pages.extend(block, 4096)) {
        return null;
    }
    return block;
}
```

The one owner of the memory above `memory.heap()`. [`heap`](#heap) and
[`allocator`](#allocator) both take their memory here, in turn, which is what lets them (and an
allocator of your own) live in one program without handing out the same bytes twice. Programs
that only allocate through `heap` or `allocator` never need this module.

Code that uses `memory.heap()` and `memory.grow` directly does not go through `pages` and
must not be mixed with these modules: `pages` assumes that everything from `memory.heap()`
upward is its own.

### `pages.end`

```text
u8* end()
```

The first address that nobody has taken yet; everything from `memory.heap()` up to it is
taken. It is `memory.heap()` before anything was taken. The address may lie beyond the current
size of the memory, and it has no particular alignment.

### `pages.extend`

```text
i32 extend(u8* from, u64 byteCount)
```

Takes the `byteCount` bytes that start at `from`, growing the memory by whole 64 KiB pages
when they do not fit. `from` must be the current `pages.end()`: passing it proves that nobody
else took memory since the caller last looked.

- Returns 1 when the bytes are taken: the caller owns them, and `end()` is now
  `from + byteCount`. Bytes in freshly grown memory are 0.
- Returns 0, with nothing changed, when `from` is not `end()`, when the memory cannot grow that
  far (the engine refuses or `--memory-limit` is reached), or when the bytes would reach the
  end of the 4 GiB address space.
- `byteCount` 0 succeeds and takes nothing.
- There is no way to give memory back.

```bokki run memory-limit=4
import pages "pages.bokki";
import heap "heap.bokki";
import allocator "allocator.bokki";

export u8* heapStart() {
    return memory.heap();
}

export u8* end() {
    return pages.end();
}

export i32 extend(u8* from, u64 byteCount) {
    return pages.extend(from, byteCount);
}

export u32 memoryPages() {
    return memory.size();
}

export u8* bump(u32 byteCount, u32 alignment) {
    return heap.allocate(byteCount, alignment);
}

export void bumpReset() {
    heap.reset();
}

export u8* allocate(u32 byteCount) {
    return allocator.allocate(byteCount);
}
```

```js check
const address = (value) => value >>> 0;
const start = address(exports.heapStart());
assert.strictEqual(address(exports.end()), start);

// Taking memory moves the end; only the current end is accepted as the start.
assert.strictEqual(exports.extend(start, 100n), 1);
assert.strictEqual(address(exports.end()), start + 100);
assert.strictEqual(exports.extend(start, 100n), 0);
assert.strictEqual(exports.extend(start + 100, 0n), 1);
assert.strictEqual(address(exports.end()), start + 100);

// Too much: nothing changes.
const before = exports.memoryPages();
assert.strictEqual(exports.extend(start + 100, 5n * 65536n), 0);
assert.strictEqual(exports.extend(start + 100, 0x100000000n), 0);
assert.strictEqual(address(exports.end()), start + 100);
assert.strictEqual(exports.memoryPages(), before);

// heap starts its run at the end as it is at its first allocation and grows it while it can.
const run = address(exports.bump(1000, 1));
assert.strictEqual(run, start + 100);
assert.strictEqual(address(exports.end()), start + 1100);
assert.strictEqual(address(exports.bump(1000, 1)), start + 1100);

// Once the general allocator has taken the memory above, the run cannot grow any more ...
const block = address(exports.allocate(100));
assert.ok(block >= start + 2100);
assert.strictEqual(exports.bump(1, 1), 0);
// ... but it still hands out what it holds.
exports.bumpReset();
assert.strictEqual(address(exports.bump(2000, 1)), run);
assert.strictEqual(exports.bump(1, 1), 0);
```

---

## bytes

```bokki
import bytes "bytes.bokki";

export i32 sameHeader(u8* left, u8* right) {
    return bytes.equal(left, right, 16);
}
```

Functions over raw memory ranges given as a pointer and a count of bytes (the fills count
elements). They are the functions of C's `string.h` that are not single instructions; copying
and filling bytes are the built-ins `memory.copy` and `memory.fill`. Any pointer type converts
with `cast(u8*, pointer)`.

A count of 0 is always valid: nothing is read or written.

The six functions whose names end in `Vector` do the same work as the function without the
suffix and return the same results, but compare 16 bytes at a time with SIMD instructions.
They are faster on long ranges and make the module require SIMD support
([javascript-host.md](javascript-host.md#9-required-webassembly-features)); the plain versions
work on every engine.

### `bytes.mismatch`

```text
u32 mismatch(u8* left, u8* right, u32 count)
```

The position of the first byte at which the two ranges differ, or `count` when all `count`
bytes are the same.

### `bytes.equal`

```text
i32 equal(u8* left, u8* right, u32 count)
```

1 when the two ranges hold the same `count` bytes, otherwise 0. `count` 0 gives 1.

### `bytes.compare`

```text
i32 compare(u8* left, u8* right, u32 count)
```

`memcmp` with a normalised result: -1, 0 or 1 according to the first byte that differs, bytes
compared as unsigned numbers (0 to 255).

### `bytes.find`

```text
i32 find(u8* start, u32 value, u32 count)
```

`memchr` as a position: the position of the first byte equal to the low 8 bits of `value`, or
-1. `count` must be below 2^31.

### `bytes.findLast`

```text
i32 findLast(u8* start, u32 value, u32 count)
```

`memrchr` as a position: the position of the last byte equal to the low 8 bits of `value`, or
-1.

### `bytes.countByte`

```text
u32 countByte(u8* start, u32 value, u32 count)
```

The number of bytes in the range that are equal to the low 8 bits of `value`.

### `bytes.swap`

```text
void swap(u8* left, u8* right, u32 count)
```

Exchanges the bytes of two ranges. The ranges must not overlap.

### `bytes.reverse`

```text
void reverse(u8* start, u32 count)
```

Puts the bytes of the range into the opposite order, in place.

### `bytes.fillU16`

```text
void fillU16(u16* target, u32 value, u32 count)
```

Writes `count` 16-bit elements, each the low 16 bits of `value`. (`memory.fill` fills with one
byte value only; these fills are for wider elements.)

### `bytes.fillU32`

```text
void fillU32(u32* target, u32 value, u32 count)
```

Writes `count` 32-bit elements equal to `value`. For `i32` data cast the pointer and the value:
`bytes.fillU32(cast(u32*, values), cast(u32, -1), count)`.

### `bytes.fillU64`

```text
void fillU64(u64* target, u64 value, u32 count)
```

Writes `count` 64-bit elements equal to `value`.

### `bytes.fillF32`

```text
void fillF32(f32* target, f32 value, u32 count)
```

Writes `count` `f32` elements equal to `value` (the bits of `value` are kept, NaN payloads
included).

### `bytes.fillF64`

```text
void fillF64(f64* target, f64 value, u32 count)
```

Writes `count` `f64` elements equal to `value`.

### `bytes.mismatchVector`

```text
u32 mismatchVector(u8* left, u8* right, u32 count)
```

Same result as [`bytes.mismatch`](#bytesmismatch), using SIMD.

### `bytes.equalVector`

```text
i32 equalVector(u8* left, u8* right, u32 count)
```

Same result as [`bytes.equal`](#bytesequal), using SIMD.

### `bytes.compareVector`

```text
i32 compareVector(u8* left, u8* right, u32 count)
```

Same result as [`bytes.compare`](#bytescompare), using SIMD.

### `bytes.findVector`

```text
i32 findVector(u8* start, u32 value, u32 count)
```

Same result as [`bytes.find`](#bytesfind), using SIMD.

### `bytes.findLastVector`

```text
i32 findLastVector(u8* start, u32 value, u32 count)
```

Same result as [`bytes.findLast`](#bytesfindlast), using SIMD.

### `bytes.countByteVector`

```text
u32 countByteVector(u8* start, u32 value, u32 count)
```

Same result as [`bytes.countByte`](#bytescountbyte), using SIMD.

```bokki run
import bytes "bytes.bokki";

u8[256] scratch;

export u8* scratchAddress() {
    return scratch;
}

export u32 mismatch(u8* left, u8* right, u32 count, u32 useVector) {
    if (useVector != 0) {
        return bytes.mismatchVector(left, right, count);
    }
    return bytes.mismatch(left, right, count);
}

export i32 equal(u8* left, u8* right, u32 count, u32 useVector) {
    if (useVector != 0) {
        return bytes.equalVector(left, right, count);
    }
    return bytes.equal(left, right, count);
}

export i32 compare(u8* left, u8* right, u32 count, u32 useVector) {
    if (useVector != 0) {
        return bytes.compareVector(left, right, count);
    }
    return bytes.compare(left, right, count);
}

export i32 find(u8* start, u32 value, u32 count, u32 useVector) {
    if (useVector != 0) {
        return bytes.findVector(start, value, count);
    }
    return bytes.find(start, value, count);
}

export i32 findLast(u8* start, u32 value, u32 count, u32 useVector) {
    if (useVector != 0) {
        return bytes.findLastVector(start, value, count);
    }
    return bytes.findLast(start, value, count);
}

export u32 countByte(u8* start, u32 value, u32 count, u32 useVector) {
    if (useVector != 0) {
        return bytes.countByteVector(start, value, count);
    }
    return bytes.countByte(start, value, count);
}

export void swap(u8* left, u8* right, u32 count) {
    bytes.swap(left, right, count);
}

export void reverse(u8* start, u32 count) {
    bytes.reverse(start, count);
}

export void fills(u8* start) {
    bytes.fillU16(cast(u16*, start), 0x1ABCD, 2);
    bytes.fillU32(cast(u32*, start + 4), 0xDEADBEEF, 2);
    bytes.fillU64(cast(u64*, start + 16), 0x0102030405060708, 1);
    bytes.fillF32(cast(f32*, start + 24), 1.5, 2);
    bytes.fillF64(cast(f64*, start + 32), -2.25, 3);
}
```

```js check
const base = exports.scratchAddress();
const memory = () => new Uint8Array(exports.memory.buffer);
const write = (address, text) => memory().set(Buffer.from(text, "latin1"), address);
const read = (address, count) => Buffer.from(memory().subarray(address, address + count)).toString("latin1");

const left = base;
const right = base + 64;
write(left, "the quick brown fox jumps over the lazy dog");
write(right, "the quick brown fox jumpS over the lazy dog");

for (const useVector of [0, 1]) {
    assert.strictEqual(exports.mismatch(left, right, 43, useVector), 24);
    assert.strictEqual(exports.mismatch(left, right, 24, useVector), 24);   // no difference: count
    assert.strictEqual(exports.mismatch(left, right, 0, useVector), 0);
    assert.strictEqual(exports.equal(left, right, 24, useVector), 1);
    assert.strictEqual(exports.equal(left, right, 25, useVector), 0);
    assert.strictEqual(exports.equal(left, right, 0, useVector), 1);
    assert.strictEqual(exports.compare(left, right, 43, useVector), 1);     // 's' (115) > 'S' (83)
    assert.strictEqual(exports.compare(right, left, 43, useVector), -1);
    assert.strictEqual(exports.compare(left, right, 24, useVector), 0);
    assert.strictEqual(exports.find(left, "o".charCodeAt(0), 43, useVector), 12);
    assert.strictEqual(exports.find(left, "o".charCodeAt(0) + 256, 43, useVector), 12);   // low 8 bits
    assert.strictEqual(exports.find(left, "Z".charCodeAt(0), 43, useVector), -1);
    assert.strictEqual(exports.find(left, "t".charCodeAt(0), 0, useVector), -1);
    assert.strictEqual(exports.findLast(left, "o".charCodeAt(0), 43, useVector), 41);
    assert.strictEqual(exports.findLast(left, "Z".charCodeAt(0), 43, useVector), -1);
    assert.strictEqual(exports.countByte(left, "o".charCodeAt(0), 43, useVector), 4);
    assert.strictEqual(exports.countByte(left, " ".charCodeAt(0), 43, useVector), 8);
}

// Bytes compare as unsigned numbers: 0xFF is above 0x01.
memory()[left] = 0xFF;
memory()[right] = 0x01;
assert.strictEqual(exports.compare(left, right, 1, 0), 1);

write(left, "abcdef");
write(right, "UVWXYZ");
exports.swap(left, right, 6);
assert.strictEqual(read(left, 6), "UVWXYZ");
assert.strictEqual(read(right, 6), "abcdef");

exports.reverse(right, 6);
assert.strictEqual(read(right, 6), "fedcba");
exports.reverse(right, 5);
assert.strictEqual(read(right, 6), "bcdefa");
exports.reverse(right, 1);
exports.reverse(right, 0);
assert.strictEqual(read(right, 6), "bcdefa");

exports.fills(base);
const view = new DataView(exports.memory.buffer, base);
assert.strictEqual(view.getUint16(0, true), 0xABCD);
assert.strictEqual(view.getUint16(2, true), 0xABCD);
assert.strictEqual(view.getUint32(4, true), 0xDEADBEEF);
assert.strictEqual(view.getUint32(8, true), 0xDEADBEEF);
assert.strictEqual(view.getBigUint64(16, true), 0x0102030405060708n);
assert.strictEqual(view.getFloat32(24, true), 1.5);
assert.strictEqual(view.getFloat32(28, true), 1.5);
assert.strictEqual(view.getFloat64(48, true), -2.25);
```

---

## text

```bokki
import text "text.bokki";

export i32 isGreeting(u8[] line) {
    return text.startsWith(line, "hello");
}
```

Functions for byte strings. A string is a `u8[]` slice of UTF-8 bytes with no terminating zero
byte; a string literal has that type. Every length and position counts **bytes**, not
characters. Nothing is allocated: functions that produce text take a `buffer` slice, write at
its start and return the written part (a slice with the address of `buffer` and the written
length). When the buffer is too short the result has length 0.

A sub-string needs no function: `slice(line.address + start, length)`.

Case conversion, classification and white space are ASCII-only; bytes of non-ASCII characters
pass through unchanged. Searching and comparing work on bytes, which is exact for UTF-8.

The `js check` blocks of this section share three helpers: `put(string)` writes a string into
scratch memory of the module and returns `[address, length]`, which is spread into a `u8[]`
parameter; `room(count)` reserves `count` bytes as a buffer; `get([address, length])` reads a
string back.

### Comparison and search

### `text.equal`

```text
i32 equal(u8[] left, u8[] right)
```

1 when the two texts have the same length and the same bytes, otherwise 0. Two empty texts are
equal.

### `text.compare`

```text
i32 compare(u8[] left, u8[] right)
```

-1, 0 or 1: the order of the first byte that differs (bytes as unsigned numbers); when one text
is a prefix of the other, the shorter one is smaller. For UTF-8 this is the order of code
points. It is not a language-aware collation.

### `text.equalIgnoringCase`

```text
i32 equalIgnoringCase(u8[] left, u8[] right)
```

1 when the two texts are the same apart from the case of the ASCII letters `A`–`Z`/`a`–`z`.
Non-ASCII letters are compared exactly (`É` and `é` differ).

### `text.startsWith`

```text
i32 startsWith(u8[] text, u8[] prefix)
```

1 when `text` begins with `prefix`. An empty prefix always matches.

### `text.endsWith`

```text
i32 endsWith(u8[] text, u8[] suffix)
```

1 when `text` ends with `suffix`. An empty suffix always matches.

### `text.findByte`

```text
i32 findByte(u8[] text, u32 value)
```

The position of the first byte equal to `value`, or -1. `value` is compared as a whole number:
a value above 255 is never found.

### `text.findByteFrom`

```text
i32 findByteFrom(u8[] text, u32 value, u32 start)
```

The position of the first byte equal to `value` at or after position `start`, or -1. A `start`
at or beyond the end gives -1.

### `text.find`

```text
i32 find(u8[] text, u8[] pattern)
```

The position of the first occurrence of `pattern`, or -1. An empty pattern is found at 0.

### `text.findFrom`

```text
i32 findFrom(u8[] text, u8[] pattern, u32 start)
```

The position of the first occurrence of `pattern` that begins at or after `start`, or -1.

### `text.findLast`

```text
i32 findLast(u8[] text, u8[] pattern)
```

The position of the last occurrence of `pattern`, or -1. An empty pattern is found at the end
(the result is `text.length`).

### `text.countOccurrences`

```text
u32 countOccurrences(u8[] text, u8[] pattern)
```

The number of occurrences of `pattern` that do not overlap, counted from the start
(`"aaaa"` contains `"aa"` twice). An empty pattern occurs 0 times.

```bokki run
import text "text.bokki";

u8[1024] scratch;

export u8* scratchAddress() {
    return scratch;
}

export i32 equal(u8[] left, u8[] right) {
    return text.equal(left, right);
}

export i32 compare(u8[] left, u8[] right) {
    return text.compare(left, right);
}

export i32 equalIgnoringCase(u8[] left, u8[] right) {
    return text.equalIgnoringCase(left, right);
}

export i32 startsWith(u8[] value, u8[] prefix) {
    return text.startsWith(value, prefix);
}

export i32 endsWith(u8[] value, u8[] suffix) {
    return text.endsWith(value, suffix);
}

export i32 findByte(u8[] value, u32 byte) {
    return text.findByte(value, byte);
}

export i32 findByteFrom(u8[] value, u32 byte, u32 start) {
    return text.findByteFrom(value, byte, start);
}

export i32 find(u8[] value, u8[] pattern) {
    return text.find(value, pattern);
}

export i32 findFrom(u8[] value, u8[] pattern, u32 start) {
    return text.findFrom(value, pattern, start);
}

export i32 findLast(u8[] value, u8[] pattern) {
    return text.findLast(value, pattern);
}

export u32 countOccurrences(u8[] value, u8[] pattern) {
    return text.countOccurrences(value, pattern);
}

// String literals are u8[] and can be passed directly.
export i32 isComment(u8[] line) {
    return text.startsWith(line, "//");
}
```

```js check
let cursor = exports.scratchAddress();
const put = (string) => {
    const encoded = new TextEncoder().encode(string);
    new Uint8Array(exports.memory.buffer, cursor, encoded.length).set(encoded);
    cursor += encoded.length;
    return [cursor - encoded.length, encoded.length];
};

assert.strictEqual(exports.equal(...put("abc"), ...put("abc")), 1);
assert.strictEqual(exports.equal(...put("abc"), ...put("abd")), 0);
assert.strictEqual(exports.equal(...put("abc"), ...put("ab")), 0);
assert.strictEqual(exports.equal(...put(""), ...put("")), 1);

assert.strictEqual(exports.compare(...put("apple"), ...put("banana")), -1);
assert.strictEqual(exports.compare(...put("b"), ...put("a")), 1);
assert.strictEqual(exports.compare(...put("ab"), ...put("abc")), -1);
assert.strictEqual(exports.compare(...put("abc"), ...put("abc")), 0);
assert.strictEqual(exports.compare(...put(""), ...put("")), 0);
assert.strictEqual(exports.compare(...put("Z"), ...put("a")), -1);      // byte order: upper case first
assert.strictEqual(exports.compare(...put("z"), ...put("é")), -1);      // UTF-8 bytes of é are above ASCII

assert.strictEqual(exports.equalIgnoringCase(...put("Hello"), ...put("hELLO")), 1);
assert.strictEqual(exports.equalIgnoringCase(...put("Hello"), ...put("Hell")), 0);
assert.strictEqual(exports.equalIgnoringCase(...put("É"), ...put("é")), 0);

assert.strictEqual(exports.startsWith(...put("hello"), ...put("he")), 1);
assert.strictEqual(exports.startsWith(...put("hello"), ...put("")), 1);
assert.strictEqual(exports.startsWith(...put("he"), ...put("hello")), 0);
assert.strictEqual(exports.endsWith(...put("hello"), ...put("llo")), 1);
assert.strictEqual(exports.endsWith(...put("hello"), ...put("")), 1);
assert.strictEqual(exports.endsWith(...put("hello"), ...put("hell")), 0);
assert.strictEqual(exports.isComment(...put("// note")), 1);

assert.strictEqual(exports.findByte(...put("a,b,c"), ",".charCodeAt(0)), 1);
assert.strictEqual(exports.findByte(...put("abc"), ",".charCodeAt(0)), -1);
assert.strictEqual(exports.findByte(...put("abc"), "a".charCodeAt(0) + 256), -1);
assert.strictEqual(exports.findByteFrom(...put("a,b,c"), ",".charCodeAt(0), 2), 3);
assert.strictEqual(exports.findByteFrom(...put("a,b,c"), ",".charCodeAt(0), 4), -1);
assert.strictEqual(exports.findByteFrom(...put("a,b,c"), ",".charCodeAt(0), 99), -1);

assert.strictEqual(exports.find(...put("hello world"), ...put("world")), 6);
assert.strictEqual(exports.find(...put("hello"), ...put("xyz")), -1);
assert.strictEqual(exports.find(...put("hello"), ...put("")), 0);
assert.strictEqual(exports.find(...put(""), ...put("")), 0);
assert.strictEqual(exports.find(...put("ab"), ...put("abc")), -1);
assert.strictEqual(exports.findFrom(...put("abcabc"), ...put("bc"), 2), 4);
assert.strictEqual(exports.findFrom(...put("abcabc"), ...put("bc"), 5), -1);
assert.strictEqual(exports.findLast(...put("abcabc"), ...put("bc")), 4);
assert.strictEqual(exports.findLast(...put("abc"), ...put("")), 3);
assert.strictEqual(exports.findLast(...put("abc"), ...put("x")), -1);

assert.strictEqual(exports.countOccurrences(...put("aaaa"), ...put("aa")), 2);
assert.strictEqual(exports.countOccurrences(...put("a-b-c"), ...put("-")), 2);
assert.strictEqual(exports.countOccurrences(...put("abc"), ...put("")), 0);
```

### Copying, case, trimming, replacing

### `text.copy`

```text
u8[] copy(u8[] source, u8[] buffer)
```

Copies `source` to the start of `buffer` and returns the written part. Empty result when
`buffer` is shorter than `source`. The two may overlap.

### `text.concatenate`

```text
u8[] concatenate(u8[] left, u8[] right, u8[] buffer)
```

Writes `left` and then `right` to the start of `buffer` and returns the written part. Empty
result when `buffer` is too short. `buffer` may start where `left` starts, which appends
`right` to `left` in place; `right` must not lie inside the part of `buffer` that `left` is
written to. To join more than two pieces, call it repeatedly with the previous result as
`left` and the same buffer.

### `text.toLowerCase`

```text
u8[] toLowerCase(u8[] text, u8[] buffer)
```

Writes `text` with `A`–`Z` turned into `a`–`z` at the start of `buffer` and returns the written
part; empty when `buffer` is too short. All other bytes are copied unchanged, including the
bytes of non-ASCII characters (`É` stays `É`). `buffer` may be `text` itself, which converts
in place.

### `text.toUpperCase`

```text
u8[] toUpperCase(u8[] text, u8[] buffer)
```

The same with `a`–`z` turned into `A`–`Z`.

### `text.trimStart`

```text
u8[] trimStart(u8[] text)
```

The part of `text` after the white space at its start. White space is what
[`text.isWhiteSpace`](#textiswhitespace) accepts. Nothing is copied: the result points into
`text`.

### `text.trimEnd`

```text
u8[] trimEnd(u8[] text)
```

The part of `text` before the white space at its end. Nothing is copied.

### `text.trim`

```text
u8[] trim(u8[] text)
```

The part of `text` without the white space at its start and at its end. Nothing is copied. A
text of only white space gives an empty slice.

### `text.replace`

```text
u8[] replace(u8[] text, u8[] pattern, u8[] replacement, u8[] buffer)
```

Writes `text` with every occurrence of `pattern` (the non-overlapping occurrences that
[`text.countOccurrences`](#textcountoccurrences) counts) replaced by `replacement` at the start
of `buffer` and returns the written part; empty when `buffer` is too short. An empty pattern
replaces nothing, so the text is copied. `buffer` must not overlap `text` or `replacement`.
The needed size is
`text.length + countOccurrences(text, pattern) * (replacement.length - pattern.length)`.

### `text.isDigit`

```text
i32 isDigit(u32 character)
```

1 for the ASCII digits `0`–`9`, otherwise 0.

### `text.isLetter`

```text
i32 isLetter(u32 character)
```

1 for the ASCII letters `A`–`Z` and `a`–`z`, otherwise 0 (also 0 for every code point above
127).

### `text.isWhiteSpace`

```text
i32 isWhiteSpace(u32 character)
```

1 for the white space of C's `isspace`: space, `\t`, `\n`, vertical tab (11), form feed (12)
and `\r`; otherwise 0. The no-break space U+00A0 and other Unicode spaces are not included.

```bokki run
import text "text.bokki";

u8[1024] scratch;

export u8* scratchAddress() {
    return scratch;
}

export u8[] copy(u8[] source, u8[] buffer) {
    return text.copy(source, buffer);
}

export u8[] concatenate(u8[] left, u8[] right, u8[] buffer) {
    return text.concatenate(left, right, buffer);
}

// Joins three pieces in one buffer: the second call appends in place.
export u8[] join3(u8[] first, u8[] second, u8[] third, u8[] buffer) {
    u8[] joined = text.concatenate(first, second, buffer);
    return text.concatenate(joined, third, buffer);
}

export u8[] toLowerCase(u8[] value, u8[] buffer) {
    return text.toLowerCase(value, buffer);
}

export u8[] toUpperCase(u8[] value, u8[] buffer) {
    return text.toUpperCase(value, buffer);
}

export u8[] trimStart(u8[] value) {
    return text.trimStart(value);
}

export u8[] trimEnd(u8[] value) {
    return text.trimEnd(value);
}

export u8[] trim(u8[] value) {
    return text.trim(value);
}

export u8[] replace(u8[] value, u8[] pattern, u8[] replacement, u8[] buffer) {
    return text.replace(value, pattern, replacement, buffer);
}

export i32 classify(u32 character) {
    return text.isDigit(character) + 2 * text.isLetter(character) + 4 * text.isWhiteSpace(character);
}
```

```js check
let cursor = exports.scratchAddress();
const put = (string) => {
    const encoded = new TextEncoder().encode(string);
    new Uint8Array(exports.memory.buffer, cursor, encoded.length).set(encoded);
    cursor += encoded.length;
    return [cursor - encoded.length, encoded.length];
};
const room = (count) => { cursor += count; return [cursor - count, count]; };
const get = ([address, length]) => new TextDecoder().decode(new Uint8Array(exports.memory.buffer, address, length));

assert.strictEqual(get(exports.copy(...put("abc"), ...room(8))), "abc");
assert.strictEqual(exports.copy(...put("abc"), ...room(2))[1], 0);          // buffer too short: empty

assert.strictEqual(get(exports.concatenate(...put("ab"), ...put("cd"), ...room(4))), "abcd");
assert.strictEqual(exports.concatenate(...put("ab"), ...put("cd"), ...room(3))[1], 0);
assert.strictEqual(get(exports.concatenate(...put(""), ...put(""), ...room(0))), "");
assert.strictEqual(get(exports.join3(...put("2026"), ...put("-12"), ...put("-27"), ...room(16))), "2026-12-27");

assert.strictEqual(get(exports.toLowerCase(...put("Hello, WORLD É"), ...room(20))), "hello, world É");
assert.strictEqual(get(exports.toUpperCase(...put("Hello, world é"), ...room(20))), "HELLO, WORLD é");
assert.strictEqual(exports.toUpperCase(...put("abc"), ...room(2))[1], 0);
// In place: the buffer is the text itself.
const mixed = put("MiXed");
assert.strictEqual(get(exports.toLowerCase(...mixed, ...mixed)), "mixed");
assert.strictEqual(get(mixed), "mixed");

assert.strictEqual(get(exports.trimStart(...put(" \t a b \r\n"))), "a b \r\n");
assert.strictEqual(get(exports.trimEnd(...put(" \t a b \r\n"))), " \t a b");
assert.strictEqual(get(exports.trim(...put(" \t a b \r\n"))), "a b");
assert.strictEqual(exports.trim(...put("   "))[1], 0);
assert.strictEqual(exports.trim(...put(""))[1], 0);
// trim returns a part of its argument, not a copy.
const padded = put("  x  ");
assert.deepStrictEqual(exports.trim(...padded), [padded[0] + 2, 1]);

assert.strictEqual(get(exports.replace(...put("a-b-c"), ...put("-"), ...put(" + "), ...room(16))), "a + b + c");
assert.strictEqual(get(exports.replace(...put("aaaa"), ...put("aa"), ...put("b"), ...room(8))), "bb");
assert.strictEqual(get(exports.replace(...put("abc"), ...put("x"), ...put("y"), ...room(8))), "abc");
assert.strictEqual(get(exports.replace(...put("abc"), ...put(""), ...put("y"), ...room(8))), "abc");
assert.strictEqual(get(exports.replace(...put("a-b"), ...put("-"), ...put(""), ...room(8))), "ab");
assert.strictEqual(exports.replace(...put("a-b-c"), ...put("-"), ...put(" + "), ...room(8))[1], 0);

const code = (character) => character.codePointAt(0);
assert.strictEqual(exports.classify(code("7")), 1);
assert.strictEqual(exports.classify(code("x")), 2);
assert.strictEqual(exports.classify(code("Z")), 2);
assert.strictEqual(exports.classify(code(" ")), 4);
assert.strictEqual(exports.classify(11), 4);            // vertical tab
assert.strictEqual(exports.classify(code("_")), 0);
assert.strictEqual(exports.classify(code("é")), 0);
assert.strictEqual(exports.classify(0xA0), 0);          // no-break space
```

### Splitting

### `text.Token`

```text
export struct Token {
    u32 start;
    u32 length;
    u32 next;
}
```

One field of a text that is split at a separator. The field is the bytes
`slice(line.address + token.start, token.length)`; `next` is the position at which the search
for the following field starts. After the last field `next` is `line.length + 1`.

### `text.nextToken`

```text
Token nextToken(u8[] text, u32 start, u32 separator)
```

The field of `text` that begins at `start` and ends before the next byte equal to `separator`,
or at the end of `text`. To visit every field, begin at position 0 and continue while the
position is not beyond the end (`<=`, not `<`: an empty last field sits at `line.length`):

```bokki
import text "text.bokki";

export u32 countFields(u8[] line) {
    u32 count = 0;
    u32 position = 0;
    while (position <= line.length) {
        text.Token token = text.nextToken(line, position, ',');
        u8[] field = slice(line.address + token.start, token.length);
        count += 1;
        position = token.next;
    }
    return count;
}
```

The fields are those of `String.prototype.split` in JavaScript: `"a,,b,"` has the four fields
`"a"`, `""`, `"b"` and `""`, and an empty text has one empty field. Nothing is copied.

### `text.nextTokenBy`

```text
Token nextTokenBy(u8[] text, u32 start, u8[] separator)
```

The same with a separator of several bytes, such as `"\r\n"` or `", "`. With an empty
separator the rest of `text` is one field.

```bokki run
import text "text.bokki";

u8[1024] scratch;

export u8* scratchAddress() {
    return scratch;
}

export text.Token nextToken(u8[] line, u32 start, u32 separator) {
    return text.nextToken(line, start, separator);
}

export text.Token nextTokenBy(u8[] line, u32 start, u8[] separator) {
    return text.nextTokenBy(line, start, separator);
}

// Sums the decimal numbers of a line such as "10, 20,30".
export i64 sumFields(u8[] line) {
    i64 total = 0;
    u32 position = 0;
    while (position <= line.length) {
        text.Token token = text.nextToken(line, position, ',');
        u8[] field = text.trim(slice(line.address + token.start, token.length));
        text.ParsedInteger parsed = text.parseInteger(field);
        if (parsed.length != 0) {
            total += parsed.value;
        }
        position = token.next;
    }
    return total;
}
```

```js check
let cursor = exports.scratchAddress();
const put = (string) => {
    const encoded = new TextEncoder().encode(string);
    new Uint8Array(exports.memory.buffer, cursor, encoded.length).set(encoded);
    cursor += encoded.length;
    return [cursor - encoded.length, encoded.length];
};
const get = ([address, length]) => new TextDecoder().decode(new Uint8Array(exports.memory.buffer, address, length));

// A Token result is the array [start, length, next].
const line = put("a,,b,");
assert.deepStrictEqual(exports.nextToken(...line, 0, ",".charCodeAt(0)), [0, 1, 2]);

function split(string, separator) {
    const [address, length] = put(string);
    const separatorSlice = put(separator);
    const fields = [];
    let position = 0;
    while (position <= length) {
        const [start, fieldLength, next] = separator.length === 1
            ? exports.nextToken(address, length, position, separator.charCodeAt(0))
            : exports.nextTokenBy(address, length, position, ...separatorSlice);
        fields.push(get([address + start, fieldLength]));
        position = next;
    }
    return fields;
}

for (const sample of ["a,,b,", "", ",", "abc", "a,b", ",a"]) {
    assert.deepStrictEqual(split(sample, ","), sample.split(","));
}
for (const sample of ["one\r\ntwo\r\n\r\nfour", "", "\r\n", "a\rb\nc"]) {
    assert.deepStrictEqual(split(sample, "\r\n"), sample.split("\r\n"));
}
// An empty separator: the rest of the text is one field.
assert.deepStrictEqual(exports.nextTokenBy(...put("abc"), 1, ...put("")), [1, 2, 4]);

assert.strictEqual(exports.sumFields(...put("10, 20,30 ,x,-5")), 55n);
```

### UTF-8

### `text.CodePoint`

```text
export struct CodePoint {
    u32 codePoint;
    u32 length;
}
```

A Unicode code point and the number of bytes that write it in UTF-8.

### `text.decodeCodePoint`

```text
CodePoint decodeCodePoint(u8[] text, u32 position)
```

The code point written at byte `position`. `length` is the number of its bytes, 1 to 4, and 0
when `position` is at or beyond the end. A byte that does not begin a well-formed sequence gives
U+FFFD with length 1: a stray continuation byte, a sequence cut short by the end or by another
byte, an overlong form, a surrogate (U+D800–U+DFFF) and anything above U+10FFFF. So every byte
of an ill-formed sequence is one U+FFFD (JavaScript's `TextDecoder` gives one U+FFFD for each
longest ill-formed prefix, which is the same number or fewer). Iterate with
`position += result.length` while `result.length != 0`.

### `text.codePointCount`

```text
u32 codePointCount(u8[] text)
```

The number of code points in `text` as `decodeCodePoint` reads them; every byte that is not
part of a well-formed sequence counts as one. This is the count of code points, not of
user-perceived characters (a base letter plus a combining mark is two) and not of UTF-16 units
(JavaScript's `.length` counts a code point above U+FFFF as two).

### `text.isValidUtf8`

```text
i32 isValidUtf8(u8[] text)
```

1 when `text` is well-formed UTF-8 from its first byte to its last. An empty text is.

### `text.encodeCodePoint`

```text
u8[] encodeCodePoint(u32 codePoint, u8[] buffer)
```

Writes `codePoint` in UTF-8 at the start of `buffer` and returns the written part, 1 to 4
bytes. The result is empty when `buffer` is too short or `codePoint` is a surrogate or above
U+10FFFF. 4 bytes are always enough. A character literal is its code point: `'가'` is 0xAC00.

```bokki run
import text "text.bokki";

u8[1024] scratch;

export u8* scratchAddress() {
    return scratch;
}

export text.CodePoint decodeCodePoint(u8[] value, u32 position) {
    return text.decodeCodePoint(value, position);
}

export u32 codePointCount(u8[] value) {
    return text.codePointCount(value);
}

export i32 isValidUtf8(u8[] value) {
    return text.isValidUtf8(value);
}

export u8[] encodeCodePoint(u32 codePoint, u8[] buffer) {
    return text.encodeCodePoint(codePoint, buffer);
}

// The largest code point of a text; the usual decoding loop.
export u32 largestCodePoint(u8[] value) {
    u32 largest = 0;
    u32 position = 0;
    text.CodePoint current = text.decodeCodePoint(value, position);
    while (current.length != 0) {
        if (current.codePoint > largest) {
            largest = current.codePoint;
        }
        position += current.length;
        current = text.decodeCodePoint(value, position);
    }
    return largest;
}
```

```js check
let cursor = exports.scratchAddress();
const putBytes = (list) => {
    new Uint8Array(exports.memory.buffer, cursor, list.length).set(list);
    cursor += list.length;
    return [cursor - list.length, list.length];
};
const put = (string) => putBytes(new TextEncoder().encode(string));
const room = (count) => { cursor += count; return [cursor - count, count]; };
const get = ([address, length]) => new TextDecoder().decode(new Uint8Array(exports.memory.buffer, address, length));

// "a가😀" is 1 + 3 + 4 bytes.
const sample = put("a가😀");
assert.strictEqual(sample[1], 8);
assert.deepStrictEqual(exports.decodeCodePoint(...sample, 0), [0x61, 1]);
assert.deepStrictEqual(exports.decodeCodePoint(...sample, 1), [0xAC00, 3]);
assert.deepStrictEqual(exports.decodeCodePoint(...sample, 4), [0x1F600, 4]);
assert.strictEqual(exports.decodeCodePoint(...sample, 8)[1], 0);          // at the end
assert.strictEqual(exports.decodeCodePoint(...sample, 99)[1], 0);         // beyond the end
assert.deepStrictEqual(exports.decodeCodePoint(...sample, 2), [0xFFFD, 1]);   // a continuation byte

assert.strictEqual(exports.codePointCount(...sample), 3);
assert.strictEqual(exports.codePointCount(...put("")), 0);
assert.strictEqual(exports.largestCodePoint(...sample), 0x1F600);

assert.strictEqual(exports.isValidUtf8(...sample), 1);
assert.strictEqual(exports.isValidUtf8(...put("")), 1);
assert.strictEqual(exports.isValidUtf8(...putBytes([0x61, 0xFF])), 0);
assert.strictEqual(exports.isValidUtf8(...putBytes([0xEA, 0xB0])), 0);               // cut short
assert.strictEqual(exports.isValidUtf8(...putBytes([0xC0, 0x80])), 0);               // overlong
assert.strictEqual(exports.isValidUtf8(...putBytes([0xED, 0xA0, 0x80])), 0);         // surrogate
assert.strictEqual(exports.isValidUtf8(...putBytes([0xF4, 0x90, 0x80, 0x80])), 0);   // above U+10FFFF
// Each byte of an ill-formed sequence counts as one code point (U+FFFD).
assert.strictEqual(exports.codePointCount(...putBytes([0xED, 0xA0, 0x80])), 3);

assert.strictEqual(get(exports.encodeCodePoint(0x41, ...room(4))), "A");
assert.strictEqual(get(exports.encodeCodePoint(0xE9, ...room(4))), "é");
assert.strictEqual(get(exports.encodeCodePoint(0xAC00, ...room(4))), "가");
assert.strictEqual(get(exports.encodeCodePoint(0x1F600, ...room(4))), "😀");
assert.strictEqual(exports.encodeCodePoint(0x1F600, ...room(3))[1], 0);    // buffer too short
assert.strictEqual(exports.encodeCodePoint(0xD800, ...room(4))[1], 0);     // surrogate
assert.strictEqual(exports.encodeCodePoint(0x110000, ...room(4))[1], 0);   // above U+10FFFF
```

### C strings

bokki strings carry their length; C strings end at a 0 byte. These three functions convert at
the boundary to code or data that uses the C convention.

### `text.zeroTerminatedLength`

```text
u32 zeroTerminatedLength(u8* pointer)
```

`strlen`: the number of bytes before the first 0 byte; 0 for `null`. The memory is read eight
bytes at a time at addresses that are multiples of 8, so up to 7 bytes after the 0 byte are read
as well; they are inside the memory whenever the 0 byte is. If there is no 0 byte before the
end of the memory, the function traps.

### `text.fromZeroTerminated`

```text
u8[] fromZeroTerminated(u8* pointer)
```

The text of a C string: the bytes from `pointer` up to the first 0 byte, which is not part of
the result. Nothing is copied. `null` gives an empty slice.

### `text.toZeroTerminated`

```text
u8* toZeroTerminated(u8[] text, u8[] buffer)
```

Copies `text` to the start of `buffer`, appends a 0 byte and returns the address of the copy, a
C string. The result is `null` when `buffer` is shorter than `text.length + 1`. A 0 byte inside
`text` ends the C string early for whoever reads it.

```bokki run
import text "text.bokki";

u8[1024] scratch;

export u8* scratchAddress() {
    return scratch;
}

export u32 zeroTerminatedLength(u8* pointer) {
    return text.zeroTerminatedLength(pointer);
}

export u8[] fromZeroTerminated(u8* pointer) {
    return text.fromZeroTerminated(pointer);
}

export u8* toZeroTerminated(u8[] value, u8[] buffer) {
    return text.toZeroTerminated(value, buffer);
}
```

```js check
let cursor = exports.scratchAddress();
const put = (string) => {
    const encoded = new TextEncoder().encode(string);
    new Uint8Array(exports.memory.buffer, cursor, encoded.length).set(encoded);
    cursor += encoded.length;
    return [cursor - encoded.length, encoded.length];
};
const room = (count) => { cursor += count; return [cursor - count, count]; };
const get = ([address, length]) => new TextDecoder().decode(new Uint8Array(exports.memory.buffer, address, length));

const [address] = put("hello\0rest");
assert.strictEqual(exports.zeroTerminatedLength(address), 5);
assert.strictEqual(exports.zeroTerminatedLength(address + 5), 0);
assert.strictEqual(exports.zeroTerminatedLength(0), 0);                    // null
assert.deepStrictEqual(exports.fromZeroTerminated(address), [address, 5]);
assert.strictEqual(get(exports.fromZeroTerminated(address + 6)), "rest");  // scratch memory after it is zero
assert.deepStrictEqual(exports.fromZeroTerminated(0), [0, 0]);

new Uint8Array(exports.memory.buffer, cursor, 8).fill(0xAA);
const buffer = room(8);
const copy = exports.toZeroTerminated(...put("abc"), ...buffer);
assert.strictEqual(copy, buffer[0]);
assert.deepStrictEqual(Array.from(new Uint8Array(exports.memory.buffer, copy, 5)), [97, 98, 99, 0, 0xAA]);
assert.strictEqual(exports.toZeroTerminated(...put("abc"), ...room(4)) !== 0, true);
assert.strictEqual(exports.toZeroTerminated(...put("abc"), ...room(3)), 0);   // no room for the 0 byte
```

### Parsing numbers

The parsers read a number at the **start** of the text and report how many bytes they read.
They do not skip white space and do not require that the whole text is the number: check
`parsed.length == value.length` for that, and `parsed.length == 0` for "not a number". Use
[`text.trim`](#texttrim) first when white space may surround the number.

### `text.ParsedInteger`

```text
export struct ParsedInteger {
    i64 value;
    u32 length;
}
```

The result of `parseInteger`. `length` is the number of bytes read; 0 means that no number was
read, and `value` is then 0.

### `text.ParsedUnsigned`

```text
export struct ParsedUnsigned {
    u64 value;
    u32 length;
}
```

The result of `parseUnsigned` and `parseHexadecimal`.

### `text.ParsedReal`

```text
export struct ParsedReal {
    f64 value;
    u32 length;
}
```

The result of `parseReal`.

### `text.ParsedReal32`

```text
export struct ParsedReal32 {
    f32 value;
    u32 length;
}
```

The result of `parseReal32`.

### `text.parseUnsigned`

```text
ParsedUnsigned parseUnsigned(u8[] text)
```

Decimal digits without a sign. `length` is 0 when the text does not start with a digit
(a leading `+` or `-` is not accepted) or when the number does not fit `u64`
(above 18446744073709551615). Leading zeros are read. Reading stops at the first byte that is
not a digit.

### `text.parseInteger`

```text
ParsedInteger parseInteger(u8[] text)
```

Decimal digits after an optional `+` or `-`. `length` is 0 when there is no digit or the number
does not fit `i64` (-9223372036854775808 to 9223372036854775807). For a narrower type, check
the range of `value` and `cast`.

### `text.parseHexadecimal`

```text
ParsedUnsigned parseHexadecimal(u8[] text)
```

Digits of base 16 in either case, without a sign and without a prefix: `"0x1F"` reads only the
`0` (length 1). `length` is 0 when the text does not start with a hexadecimal digit or the
number does not fit `u64` (more than 16 significant digits).

### `text.parseReal`

```text
ParsedReal parseReal(u8[] text)
```

A decimal number: an optional `+` or `-`, digits with an optional point (digits on at least one
side: `5.`, `.5` and `5` are all read), and an optional exponent `e` or `E` with an optional
sign; or `Infinity` or `NaN` after the optional sign (exactly these spellings). An `e` that is
not followed by digits is not part of the number. The result is the `f64` closest to the number
that was written (correctly rounded, for any number of digits); numbers too large give
infinity, numbers too small give zero. `length` is 0 when the text does not start with a
number. Hexadecimal forms and digit separators are not read. For the inputs it accepts the
value equals JavaScript's `Number(text)`.

### `text.parseReal32`

```text
ParsedReal32 parseReal32(u8[] text)
```

The same syntax as `parseReal`, but the result is the `f32` closest to the number that was
written. It is rounded once, where `cast(f32, text.parseReal(value).value)` rounds twice and
can be one representable value off.

```bokki run
import text "text.bokki";

u8[1024] scratch;

export u8* scratchAddress() {
    return scratch;
}

export text.ParsedUnsigned parseUnsigned(u8[] value) {
    return text.parseUnsigned(value);
}

export text.ParsedInteger parseInteger(u8[] value) {
    return text.parseInteger(value);
}

export text.ParsedUnsigned parseHexadecimal(u8[] value) {
    return text.parseHexadecimal(value);
}

export text.ParsedReal parseReal(u8[] value) {
    return text.parseReal(value);
}

export text.ParsedReal32 parseReal32(u8[] value) {
    return text.parseReal32(value);
}

// The whole text must be an i32, white space around it allowed. Returns 1 and stores the number.
export i32 readI32(u8[] value, i32* result) {
    u8[] trimmed = text.trim(value);
    text.ParsedInteger parsed = text.parseInteger(trimmed);
    if (parsed.length == 0 || parsed.length != trimmed.length) {
        return 0;
    }
    if (parsed.value < -2147483648 || parsed.value > 2147483647) {
        return 0;
    }
    *result = cast(i32, parsed.value);
    return 1;
}
```

```js check
let cursor = exports.scratchAddress();
const put = (string) => {
    const encoded = new TextEncoder().encode(string);
    new Uint8Array(exports.memory.buffer, cursor, encoded.length).set(encoded);
    cursor += encoded.length;
    return [cursor - encoded.length, encoded.length];
};
const unsigned = (pair) => [BigInt.asUintN(64, pair[0]), pair[1]];

// A Parsed… result is the array [value, length]; 64-bit values are BigInt.
assert.deepStrictEqual(unsigned(exports.parseUnsigned(...put("123abc"))), [123n, 3]);
assert.deepStrictEqual(unsigned(exports.parseUnsigned(...put("007"))), [7n, 3]);
assert.deepStrictEqual(unsigned(exports.parseUnsigned(...put("18446744073709551615"))), [18446744073709551615n, 20]);
assert.deepStrictEqual(unsigned(exports.parseUnsigned(...put("18446744073709551616"))), [0n, 0]);   // does not fit
assert.deepStrictEqual(unsigned(exports.parseUnsigned(...put(""))), [0n, 0]);
assert.deepStrictEqual(unsigned(exports.parseUnsigned(...put("+5"))), [0n, 0]);                     // no sign
assert.deepStrictEqual(unsigned(exports.parseUnsigned(...put(" 5"))), [0n, 0]);                     // no white space

assert.deepStrictEqual(exports.parseInteger(...put("-42;")), [-42n, 3]);
assert.deepStrictEqual(exports.parseInteger(...put("+7")), [7n, 2]);
assert.deepStrictEqual(exports.parseInteger(...put("-9223372036854775808")), [-9223372036854775808n, 20]);
assert.deepStrictEqual(exports.parseInteger(...put("9223372036854775807")), [9223372036854775807n, 19]);
assert.deepStrictEqual(exports.parseInteger(...put("9223372036854775808")), [0n, 0]);
assert.deepStrictEqual(exports.parseInteger(...put("-")), [0n, 0]);
assert.deepStrictEqual(exports.parseInteger(...put("abc")), [0n, 0]);
assert.deepStrictEqual(exports.parseInteger(...put("12.5")), [12n, 2]);

assert.deepStrictEqual(unsigned(exports.parseHexadecimal(...put("FFg"))), [255n, 2]);
assert.deepStrictEqual(unsigned(exports.parseHexadecimal(...put("dead_beef"))), [0xDEADn, 4]);
assert.deepStrictEqual(unsigned(exports.parseHexadecimal(...put("0x1F"))), [0n, 1]);                // no prefix
assert.deepStrictEqual(unsigned(exports.parseHexadecimal(...put("ffffffffffffffff"))), [0xFFFFFFFFFFFFFFFFn, 16]);
assert.deepStrictEqual(unsigned(exports.parseHexadecimal(...put("10000000000000000"))), [0n, 0]);   // does not fit
assert.deepStrictEqual(unsigned(exports.parseHexadecimal(...put("xyz"))), [0n, 0]);

assert.deepStrictEqual(exports.parseReal(...put("3.14abc")), [3.14, 4]);
assert.deepStrictEqual(exports.parseReal(...put(".5")), [0.5, 2]);
assert.deepStrictEqual(exports.parseReal(...put("5.")), [5, 2]);
assert.deepStrictEqual(exports.parseReal(...put("-1.5e-7")), [-1.5e-7, 7]);
assert.deepStrictEqual(exports.parseReal(...put("1E5")), [100000, 3]);
assert.deepStrictEqual(exports.parseReal(...put("1e")), [1, 1]);            // the e is not part of the number
assert.deepStrictEqual(exports.parseReal(...put("1e+")), [1, 1]);
assert.deepStrictEqual(exports.parseReal(...put("1e400")), [Infinity, 5]);
assert.deepStrictEqual(exports.parseReal(...put("1e-400")), [0, 6]);
assert.deepStrictEqual(exports.parseReal(...put("-Infinity")), [-Infinity, 9]);
assert.deepStrictEqual(exports.parseReal(...put("NaN")), [NaN, 3]);
assert.deepStrictEqual(exports.parseReal(...put("0x10")), [0, 1]);
for (const rejected of ["", ".", "-", "e5", "inf", "nan", " 1"]) {
    assert.strictEqual(exports.parseReal(...put(rejected))[1], 0, rejected);
}
assert.ok(Object.is(exports.parseReal(...put("-0"))[0], -0));
// Correctly rounded: the same value as JavaScript reads.
for (const sample of ["0.1", "2.2250738585072014e-308", "5e-324", "1.7976931348623157e308",
    "9007199254740993", "0.30000000000000004", "123456789012345678901234567890"]) {
    assert.deepStrictEqual(exports.parseReal(...put(sample)), [Number(sample), sample.length]);
}

assert.deepStrictEqual(exports.parseReal32(...put("0.1")), [Math.fround(0.1), 3]);
assert.deepStrictEqual(exports.parseReal32(...put("1e39")), [Infinity, 4]);
assert.deepStrictEqual(exports.parseReal32(...put("x")), [0, 0]);

const result = exports.scratchAddress() + 1000;
const stored = () => new DataView(exports.memory.buffer).getInt32(result, true);
assert.strictEqual(exports.readI32(...put("  -123 "), result), 1);
assert.strictEqual(stored(), -123);
assert.strictEqual(exports.readI32(...put("12x"), result), 0);
assert.strictEqual(exports.readI32(...put("2147483648"), result), 0);
assert.strictEqual(exports.readI32(...put(""), result), 0);
```

### Formatting numbers

The formatters write at the start of `buffer` and return the written part; the result is empty
(length 0) when `buffer` is too short. A buffer is usually a local array:

```bokki
import text "text.bokki";

import env "env" {
    void print(u8[] message);
}

export void printNumber(i64 value) {
    u8[20] digits;
    env.print(text.formatInteger(value, slice(digits, 20)));
}
```

### `text.formatUnsigned`

```text
u8[] formatUnsigned(u64 value, u8[] buffer)
```

The decimal digits of `value`. 20 bytes are always enough. For a `u32` write
`cast(u64, value)`.

### `text.formatInteger`

```text
u8[] formatInteger(i64 value, u8[] buffer)
```

The decimal digits of `value` with a leading `-` for negative numbers. 20 bytes are always
enough. For an `i32` write `cast(i64, value)`.

### `text.formatHexadecimal`

```text
u8[] formatHexadecimal(u64 value, u8[] buffer)
```

The digits of `value` in base 16, lower case, without a prefix and without leading zeros (0 is
`"0"`). 16 bytes are always enough.

### `text.formatHexadecimalPadded`

```text
u8[] formatHexadecimalPadded(u64 value, u32 digitCount, u8[] buffer)
```

Exactly `digitCount` lower-case digits of base 16: leading zeros are added, and when `value`
needs more digits only its lowest `digitCount` digits are written. The result is empty when
`buffer` is shorter than `digitCount`.

### `text.formatReal`

```text
u8[] formatReal(f64 value, u8[] buffer)
```

The shortest decimal text that reads back as the same `f64`, laid out exactly as JavaScript's
`String(number)`: `"0.1"`, `"100"`, `"1e+21"`, `"1.5e-7"`, `"0"` for both zeros, `"Infinity"`,
`"-Infinity"`, `"NaN"`. Plain digits are used up to 21 places, an exponent beyond that and
below 1e-6. 25 bytes are always enough. There is no option for a fixed number of decimals;
round the value first (`f64.nearest(value * 100.0) / 100.0`) or format the integer and
fractional parts separately.

### `text.formatReal32`

```text
u8[] formatReal32(f32 value, u8[] buffer)
```

The same for `f32`: the shortest text that reads back as the same `f32` (`0.1` as `f32` gives
`"0.1"`, where formatting it as `f64` would give `"0.10000000149011612"`). 22 bytes are always
enough.

```bokki run
import text "text.bokki";

u8[1024] scratch;

export u8* scratchAddress() {
    return scratch;
}

export u8[] formatUnsigned(u64 value, u8[] buffer) {
    return text.formatUnsigned(value, buffer);
}

export u8[] formatInteger(i64 value, u8[] buffer) {
    return text.formatInteger(value, buffer);
}

export u8[] formatHexadecimal(u64 value, u8[] buffer) {
    return text.formatHexadecimal(value, buffer);
}

export u8[] formatHexadecimalPadded(u64 value, u32 digitCount, u8[] buffer) {
    return text.formatHexadecimalPadded(value, digitCount, buffer);
}

export u8[] formatReal(f64 value, u8[] buffer) {
    return text.formatReal(value, buffer);
}

export u8[] formatReal32(f32 value, u8[] buffer) {
    return text.formatReal32(value, buffer);
}

// "x=<number>" built from pieces: each piece is written behind the one before.
export u8[] label(f64 value, u8[] buffer) {
    u8[] head = text.copy("x=", buffer);
    u8[] number = text.formatReal(value, slice(buffer.address + head.length, buffer.length - head.length));
    return slice(buffer.address, head.length + number.length);
}
```

```js check
let cursor = exports.scratchAddress();
const room = (count) => { cursor += count; return [cursor - count, count]; };
const get = ([address, length]) => new TextDecoder().decode(new Uint8Array(exports.memory.buffer, address, length));

assert.strictEqual(get(exports.formatUnsigned(0n, ...room(20))), "0");
assert.strictEqual(get(exports.formatUnsigned(18446744073709551615n, ...room(20))), "18446744073709551615");
assert.strictEqual(get(exports.formatUnsigned(1234n, ...room(4))), "1234");
assert.strictEqual(exports.formatUnsigned(1234n, ...room(3))[1], 0);        // buffer too short: empty

assert.strictEqual(get(exports.formatInteger(-42n, ...room(20))), "-42");
assert.strictEqual(get(exports.formatInteger(-9223372036854775808n, ...room(20))), "-9223372036854775808");
assert.strictEqual(exports.formatInteger(-42n, ...room(2))[1], 0);

assert.strictEqual(get(exports.formatHexadecimal(255n, ...room(16))), "ff");
assert.strictEqual(get(exports.formatHexadecimal(0n, ...room(16))), "0");
assert.strictEqual(get(exports.formatHexadecimal(0xFFFFFFFFFFFFFFFFn, ...room(16))), "ffffffffffffffff");
assert.strictEqual(exports.formatHexadecimal(0x123n, ...room(2))[1], 0);
assert.strictEqual(get(exports.formatHexadecimalPadded(255n, 4, ...room(16))), "00ff");
assert.strictEqual(get(exports.formatHexadecimalPadded(0x12345n, 2, ...room(16))), "45");   // lowest digits only
assert.strictEqual(get(exports.formatHexadecimalPadded(1n, 0, ...room(16))), "");
assert.strictEqual(exports.formatHexadecimalPadded(1n, 8, ...room(7))[1], 0);

// formatReal writes what String(number) writes.
for (const sample of [0, -0, 1, -1.5, 0.1, 100, 1e21, 1e-7, 1.5e-7, 123456789012345680000, 5e-324,
    1.7976931348623157e308, 0.000001, 1 / 3, Infinity, -Infinity, NaN]) {
    assert.strictEqual(get(exports.formatReal(sample, ...room(25))), String(sample));
}
assert.strictEqual(exports.formatReal(1 / 3, ...room(10))[1], 0);

for (const sample of [0.1, 1 / 3, 16777216, 3.4028234663852886e38, 1e-45]) {
    const single = Math.fround(sample);
    const written = get(exports.formatReal32(single, ...room(22)));
    assert.strictEqual(Math.fround(Number(written)), single);
}
assert.strictEqual(get(exports.formatReal32(0.1, ...room(22))), "0.1");
assert.strictEqual(get(exports.formatReal(Math.fround(0.1), ...room(25))), "0.10000000149011612");

assert.strictEqual(get(exports.label(2.5, ...room(32))), "x=2.5");
```

---

## sort

```bokki
import sort "sort.bokki";

export void order(f32* values, u32 count) {
    sort.sortF32(values, count);
}
```

Sorting and searching arrays of numbers. bokki script has no function pointers, so there is no
sort that takes a comparison function; instead there is one function per element type, plus
sorts that move a `u32` payload together with each key. To sort records by a field, put the
field values into a key array and the record indices into the payload array, sort, and read the
records in payload order.

All sorts order upward (smallest first) and work in place. `count` is the number of elements;
0 and 1 are valid.

Order of real numbers: as `TypedArray.prototype.sort` of JavaScript orders them — numerically,
`-0` before `+0`, every NaN last.

| Family | Stable | Extra memory | Time |
| --- | --- | --- | --- |
| `sortI32 sortU32 sortI64 sortU64 sortF32 sortF64`, `sortU32ByKey`, `sortByKeyF32` | no | none; they call themselves at most 32 deep | proportional to count × log(count) for every input (quicksort that falls back to heapsort) |
| `radixSortU32`, `radixSortU32ByKey`, `radixSortByKeyF32` | yes | scratch arrays of `count` elements from the caller, and 4 KiB of the stack | proportional to count; faster than `sortU32` from a few hundred elements on |

"Stable" means that elements with equal keys keep the order they had; it matters only when a
payload is attached.

### `sort.sortI32`

```text
void sortI32(i32* values, u32 count)
```

Sorts `count` `i32` values upward. Not stable (indistinguishable for plain numbers).

### `sort.sortU32`

```text
void sortU32(u32* values, u32 count)
```

Sorts `count` `u32` values upward.

### `sort.sortI64`

```text
void sortI64(i64* values, u32 count)
```

Sorts `count` `i64` values upward.

### `sort.sortU64`

```text
void sortU64(u64* values, u32 count)
```

Sorts `count` `u64` values upward.

### `sort.sortF32`

```text
void sortF32(f32* values, u32 count)
```

Sorts `count` `f32` values upward: `-0` before `+0`, NaN last.

### `sort.sortF64`

```text
void sortF64(f64* values, u32 count)
```

Sorts `count` `f64` values upward: `-0` before `+0`, NaN last.

### `sort.sortU32ByKey`

```text
void sortU32ByKey(u32* keys, u32* payload, u32 count)
```

Sorts `keys` upward and moves `payload[index]` together with `keys[index]`. Not stable: equal
keys may change their order; `radixSortU32ByKey` keeps it.

### `sort.sortByKeyF32`

```text
void sortByKeyF32(f32* keys, u32* payload, u32 count)
```

The same for `f32` keys; NaN keys go last. Not stable.

### `sort.radixSortU32`

```text
void radixSortU32(u32* values, u32* scratch, u32 count)
```

Sorts `values` upward, one byte at a time from the lowest. `scratch` has room for `count`
elements and does not overlap `values`; its content afterwards is unspecified. The result is
in `values`. Uses 4 KiB of the stack.

### `sort.radixSortU32ByKey`

```text
void radixSortU32ByKey(u32* keys, u32* payload, u32* scratchKeys, u32* scratchPayload, u32 count)
```

The same with a payload that moves with its key; equal keys keep their order. The two scratch
ranges have room for `count` elements each.

### `sort.radixSortByKeyF32`

```text
void radixSortByKeyF32(f32* keys, u32* payload, f32* scratchKeys, u32* scratchPayload, u32 count)
```

The same for `f32` keys: `-0` before `+0`, NaN keys last, equal keys in the order they had.

### Binary search

The binary searches expect `values` sorted upward (as the sorts above leave them) and return
the position of the first element that is **not below** `target` (the lower bound); the result
is `count` when every element is below it. The result is therefore the position at which
`target` can be inserted to keep the order, and `target` is present exactly when
`position < count && values[position] == target`. For real numbers `+0` and `-0` count as
equal, and a NaN target finds the first NaN.

### `sort.binarySearchI32`

```text
u32 binarySearchI32(i32* values, u32 count, i32 target)
```

### `sort.binarySearchU32`

```text
u32 binarySearchU32(u32* values, u32 count, u32 target)
```

### `sort.binarySearchI64`

```text
u32 binarySearchI64(i64* values, u32 count, i64 target)
```

### `sort.binarySearchU64`

```text
u32 binarySearchU64(u64* values, u32 count, u64 target)
```

### `sort.binarySearchF32`

```text
u32 binarySearchF32(f32* values, u32 count, f32 target)
```

### `sort.binarySearchF64`

```text
u32 binarySearchF64(f64* values, u32 count, f64 target)
```

```bokki run
import sort "sort.bokki";

u8[65536] scratch;

export u8* scratchAddress() {
    return scratch;
}

export void sortI32(i32* values, u32 count) {
    sort.sortI32(values, count);
}

export void sortU32(u32* values, u32 count) {
    sort.sortU32(values, count);
}

export void sortI64(i64* values, u32 count) {
    sort.sortI64(values, count);
}

export void sortU64(u64* values, u32 count) {
    sort.sortU64(values, count);
}

export void sortF32(f32* values, u32 count) {
    sort.sortF32(values, count);
}

export void sortF64(f64* values, u32 count) {
    sort.sortF64(values, count);
}

export void sortU32ByKey(u32* keys, u32* payload, u32 count) {
    sort.sortU32ByKey(keys, payload, count);
}

export void sortByKeyF32(f32* keys, u32* payload, u32 count) {
    sort.sortByKeyF32(keys, payload, count);
}

export void radixSortU32(u32* values, u32* spare, u32 count) {
    sort.radixSortU32(values, spare, count);
}

export void radixSortU32ByKey(u32* keys, u32* payload, u32* spareKeys, u32* sparePayload, u32 count) {
    sort.radixSortU32ByKey(keys, payload, spareKeys, sparePayload, count);
}

export void radixSortByKeyF32(f32* keys, u32* payload, f32* spareKeys, u32* sparePayload, u32 count) {
    sort.radixSortByKeyF32(keys, payload, spareKeys, sparePayload, count);
}

export u32 binarySearchI32(i32* values, u32 count, i32 target) {
    return sort.binarySearchI32(values, count, target);
}

export u32 binarySearchU32(u32* values, u32 count, u32 target) {
    return sort.binarySearchU32(values, count, target);
}

export u32 binarySearchI64(i64* values, u32 count, i64 target) {
    return sort.binarySearchI64(values, count, target);
}

export u32 binarySearchU64(u64* values, u32 count, u64 target) {
    return sort.binarySearchU64(values, count, target);
}

export u32 binarySearchF32(f32* values, u32 count, f32 target) {
    return sort.binarySearchF32(values, count, target);
}

export u32 binarySearchF64(f64* values, u32 count, f64 target) {
    return sort.binarySearchF64(values, count, target);
}

// 1 when target is one of the sorted values.
export i32 contains(i32* values, u32 count, i32 target) {
    u32 position = sort.binarySearchI32(values, count, target);
    return position < count && values[position] == target;
}
```

```js check
const base = exports.scratchAddress();
assert.strictEqual(base % 8, 0);
// Four regions of the scratch array, each 8-byte aligned.
const region = (index) => base + index * 16384;
const view = (Type, index, count) => new Type(exports.memory.buffer, region(index), count);

// A deterministic pseudo-random sequence.
let state = 12345;
const random = () => { state = (Math.imul(state, 1103515245) + 12345) >>> 0; return state; };

const count = 1000;
const plain = [
    ["sortI32", Int32Array, () => random() | 0],
    ["sortU32", Uint32Array, () => random()],
    ["sortI64", BigInt64Array, () => BigInt.asIntN(64, (BigInt(random()) << 32n) | BigInt(random()))],
    ["sortU64", BigUint64Array, () => (BigInt(random()) << 32n) | BigInt(random())],
    ["sortF32", Float32Array, () => random() / 65536 - 30000],
    ["sortF64", Float64Array, () => random() / 7 - 3e8],
];
for (const [name, Type, make] of plain) {
    const values = view(Type, 0, count);
    for (let index = 0; index < count; index++) values[index] = make();
    const expected = Type.from(values).sort();     // typed arrays sort numerically
    exports[name](region(0), count);
    assert.deepStrictEqual(Array.from(values), Array.from(expected), name);
    exports[name](region(0), 0);                   // a count of 0 or 1 is valid
    exports[name](region(0), 1);
}

// Real numbers: -0 before +0, NaN last.
const reals = view(Float64Array, 0, 6);
reals.set([NaN, 0, -0, Infinity, -Infinity, -1]);
exports.sortF64(region(0), 6);
assert.deepStrictEqual(Array.from(reals).map((value) => Object.is(value, -0) ? "-0" : String(value)),
    ["-Infinity", "-1", "-0", "0", "Infinity", "NaN"]);

// Keys with a payload: sort record numbers by a key.
const keys = view(Uint32Array, 0, 5);
const payload = view(Uint32Array, 1, 5);
keys.set([30, 10, 50, 20, 40]);
payload.set([0, 1, 2, 3, 4]);
exports.sortU32ByKey(region(0), region(1), 5);
assert.deepStrictEqual(Array.from(keys), [10, 20, 30, 40, 50]);
assert.deepStrictEqual(Array.from(payload), [1, 3, 0, 4, 2]);

const realKeys = view(Float32Array, 0, 5);
realKeys.set([2.5, NaN, -1, 0, -7]);
payload.set([0, 1, 2, 3, 4]);
exports.sortByKeyF32(region(0), region(1), 5);
assert.deepStrictEqual(Array.from(payload), [4, 2, 3, 0, 1]);

// Radix sorts: stable, with scratch space.
const many = view(Uint32Array, 0, count);
for (let index = 0; index < count; index++) many[index] = random();
const expectedMany = Uint32Array.from(many).sort();
exports.radixSortU32(region(0), region(1), count);
assert.deepStrictEqual(Array.from(many), Array.from(expectedMany));

keys.set([2, 1, 2, 1, 2]);
payload.set([0, 1, 2, 3, 4]);
exports.radixSortU32ByKey(region(0), region(1), region(2), region(3), 5);
assert.deepStrictEqual(Array.from(keys), [1, 1, 2, 2, 2]);
assert.deepStrictEqual(Array.from(payload), [1, 3, 0, 2, 4]);      // equal keys keep their order

realKeys.set([0, -0, NaN, -2, 0]);
payload.set([0, 1, 2, 3, 4]);
exports.radixSortByKeyF32(region(0), region(1), region(2), region(3), 5);
assert.deepStrictEqual(Array.from(payload), [3, 1, 0, 4, 2]);      // -2, -0, +0, +0, NaN

// Binary search: the position of the first element that is not below the target.
const sorted = view(Int32Array, 0, 6);
sorted.set([-5, 0, 3, 3, 3, 9]);
assert.strictEqual(exports.binarySearchI32(region(0), 6, 3), 2);
assert.strictEqual(exports.binarySearchI32(region(0), 6, 4), 5);
assert.strictEqual(exports.binarySearchI32(region(0), 6, -100), 0);
assert.strictEqual(exports.binarySearchI32(region(0), 6, 100), 6);   // every element is below: count
assert.strictEqual(exports.binarySearchI32(region(0), 0, 3), 0);
assert.strictEqual(exports.contains(region(0), 6, 9), 1);
assert.strictEqual(exports.contains(region(0), 6, 4), 0);
assert.strictEqual(exports.contains(region(0), 6, 100), 0);

view(Uint32Array, 0, 3).set([1, 0x80000000, 0xFFFFFFFF]);
assert.strictEqual(exports.binarySearchU32(region(0), 3, 0x80000000), 1);
view(BigInt64Array, 0, 3).set([-10n, 0n, 10n]);
assert.strictEqual(exports.binarySearchI64(region(0), 3, 1n), 2);
view(BigUint64Array, 0, 3).set([1n, 2n ** 63n, 2n ** 64n - 1n]);
assert.strictEqual(exports.binarySearchU64(region(0), 3, 2n ** 63n), 1);
view(Float32Array, 0, 5).set([-1, -0, 0, 2.5, NaN]);
assert.strictEqual(exports.binarySearchF32(region(0), 5, 0), 1);     // +0 and -0 count as equal
assert.strictEqual(exports.binarySearchF32(region(0), 5, 2), 3);
assert.strictEqual(exports.binarySearchF32(region(0), 5, NaN), 4);   // the first NaN
view(Float64Array, 0, 4).set([-1, 0.5, 2.5, NaN]);
assert.strictEqual(exports.binarySearchF64(region(0), 4, 2.5), 2);
assert.strictEqual(exports.binarySearchF64(region(0), 4, 1e9), 3);
assert.strictEqual(exports.binarySearchF64(region(0), 3, 1e9), 3);
```

---

## random

```bokki
import random "random.bokki";

export u32 rollDie() {
    return random.randomBelow(6) + 1;
}
```

Pseudo-random numbers from the PCG32 generator (O'Neill 2014, variant XSH-RR: 64 bits of
state, 32 bits of output, period 2^64). The sequence is fully determined by the seed, so
results are reproducible on every engine. It is **not** suitable for cryptography or for
anything an adversary must not predict; get such numbers from the host
(`crypto.getRandomValues`) through a host import.

There are two ways to use it:

- **A generator of your own**: declare a `random.Generator`, call `random.seed` once, and pass
  its address to the `next…` functions. Several independent generators can exist.
- **The shared generator**: the `random…` functions without a generator argument use one
  generator that belongs to the module. Until `random.seedShared` is called it starts at the
  same fixed place in every run, so a program gives the same numbers every time it is
  instantiated. For different numbers per run, seed it with a value from the host (for example
  the time or `crypto.getRandomValues`, passed in as a `u64`).

The module imports `math` and `math64` for the Gaussian functions; like everything else, they
cost nothing unless a Gaussian function is reachable.

### `random.Generator`

```text
export struct Generator {
    u64 state;
    u64 increment;
}
```

The state of one generator, 16 bytes. `state` changes with every number; `increment` is odd
and selects one of 2^63 sequences. A `Generator` of zeros (an uninitialised global or local) is
not usable: call `random.seed` first. Copying the struct copies the position in the sequence.

### `random.seed`

```text
void seed(Generator* generator, u64 initialState, u64 sequence)
```

Starts the sequence chosen by `sequence` at the place chosen by `initialState`. The same two
numbers always give the same sequence of results; this is the reference seeding of PCG32
(`pcg32_srandom_r`), so results match other PCG32 implementations. Only the low 63 bits of
`sequence` matter.

### `random.nextU32`

```text
u32 nextU32(Generator* generator)
```

32 bits, every value equally likely.

### `random.nextU64`

```text
u64 nextU64(Generator* generator)
```

64 bits from two results of `nextU32`: the first is the upper half.

### `random.nextFloat`

```text
f32 nextFloat(Generator* generator)
```

An `f32` from 0 up to, not including, 1: one of the 2^24 multiples of 2^-24.

### `random.nextDouble`

```text
f64 nextDouble(Generator* generator)
```

An `f64` from 0 up to, not including, 1: one of the 2^53 multiples of 2^-53 (uses two results
of `nextU32`).

### `random.nextBelow`

```text
u32 nextBelow(Generator* generator, u32 bound)
```

An integer from 0 up to, not including, `bound`, every value equally likely (Lemire's
multiplication method, which rejects the few results that would favour some values, so it may
consume more than one `nextU32`). Returns 0 when `bound` is 0.

### `random.nextBetween`

```text
i32 nextBetween(Generator* generator, i32 low, i32 high)
```

An integer from `low` to `high`, **both included**. `low` must not be above `high`.

### `random.nextGaussian`

```text
f64 nextGaussian(Generator* generator)
```

A number of the normal distribution with mean 0 and standard deviation 1 (Marsaglia's polar
method; it takes two or more results of `nextDouble`). For mean `m` and deviation `d` compute
`m + d * random.nextGaussian(generator)`.

### `random.nextGaussianFloat`

```text
f32 nextGaussianFloat(Generator* generator)
```

The same for `f32`, with two or more results of `nextFloat`.

### `random.shuffleU32`

```text
void shuffleU32(Generator* generator, u32* values, u32 count)
```

Puts the `count` values into a random order, every order equally likely (Fisher–Yates). To
shuffle records of another type, shuffle an array of indices.

### `random.shared`

```text
Generator* shared()
```

The address of the generator behind the `random…` functions, for passing to the `next…`
functions that have no shared form (`random.shuffleU32(random.shared(), values, count)`).

### `random.seedShared`

```text
void seedShared(u64 initialState)
```

Seeds the shared generator: the same `initialState` gives the same numbers afterwards.

### `random.randomU32`

```text
u32 randomU32()
```

[`nextU32`](#randomnextu32) of the shared generator.

### `random.randomU64`

```text
u64 randomU64()
```

[`nextU64`](#randomnextu64) of the shared generator.

### `random.randomFloat`

```text
f32 randomFloat()
```

[`nextFloat`](#randomnextfloat) of the shared generator.

### `random.randomDouble`

```text
f64 randomDouble()
```

[`nextDouble`](#randomnextdouble) of the shared generator.

### `random.randomBelow`

```text
u32 randomBelow(u32 bound)
```

[`nextBelow`](#randomnextbelow) of the shared generator.

### `random.randomBetween`

```text
i32 randomBetween(i32 low, i32 high)
```

[`nextBetween`](#randomnextbetween) of the shared generator.

### `random.randomGaussian`

```text
f64 randomGaussian()
```

[`nextGaussian`](#randomnextgaussian) of the shared generator.

### `random.randomGaussianFloat`

```text
f32 randomGaussianFloat()
```

[`nextGaussianFloat`](#randomnextgaussianfloat) of the shared generator.

```bokki run
import random "random.bokki";

random.Generator generator;
u32[64] deck;

export void seed(u64 initialState, u64 sequence) {
    random.seed(&generator, initialState, sequence);
}

export u32 nextU32() {
    return random.nextU32(&generator);
}

export u64 nextU64() {
    return random.nextU64(&generator);
}

export f32 nextFloat() {
    return random.nextFloat(&generator);
}

export f64 nextDouble() {
    return random.nextDouble(&generator);
}

export u32 nextBelow(u32 bound) {
    return random.nextBelow(&generator, bound);
}

export i32 nextBetween(i32 low, i32 high) {
    return random.nextBetween(&generator, low, high);
}

export f64 nextGaussian() {
    return random.nextGaussian(&generator);
}

export f32 nextGaussianFloat() {
    return random.nextGaussianFloat(&generator);
}

// Fills the deck with 0 … count-1, shuffles it and returns its address.
export u32* shuffledDeck(u32 count) {
    u32 index = 0;
    while (index < count) {
        deck[index] = index;
        index += 1;
    }
    random.shuffleU32(&generator, deck, count);
    return deck;
}

export void seedShared(u64 initialState) {
    random.seedShared(initialState);
}

export u32 randomU32() {
    return random.randomU32();
}

export u64 randomU64() {
    return random.randomU64();
}

export f32 randomFloat() {
    return random.randomFloat();
}

export f64 randomDouble() {
    return random.randomDouble();
}

export u32 randomBelow(u32 bound) {
    return random.randomBelow(bound);
}

export i32 randomBetween(i32 low, i32 high) {
    return random.randomBetween(low, high);
}

export f64 randomGaussian() {
    return random.randomGaussian();
}

export f32 randomGaussianFloat() {
    return random.randomGaussianFloat();
}

// The shared generator used through the next… functions.
export u32 sharedThroughPointer() {
    return random.nextU32(random.shared());
}
```

```js check
// The first outputs of the PCG32 reference implementation for the seed (42, 54).
exports.seed(42n, 54n);
const first = [];
for (let index = 0; index < 6; index++) first.push(exports.nextU32() >>> 0);
assert.deepStrictEqual(first, [0xa15c02b7, 0x7b47f409, 0xba1d3330, 0x83d2f293, 0xbfa4784b, 0xcbed606e]);

// The same seed gives the same sequence; nextU64 is two results of nextU32, upper half first.
exports.seed(42n, 54n);
assert.strictEqual(BigInt.asUintN(64, exports.nextU64()), 0xa15c02b77b47f409n);

exports.seed(1n, 1n);
for (let index = 0; index < 2000; index++) {
    const single = exports.nextFloat();
    assert.ok(single >= 0 && single < 1 && single === Math.fround(single));
    const double = exports.nextDouble();
    assert.ok(double >= 0 && double < 1);
    assert.ok(exports.nextBelow(6) >>> 0 < 6);
    const between = exports.nextBetween(-3, 3);
    assert.ok(between >= -3 && between <= 3);
}
assert.strictEqual(exports.nextBelow(0), 0);
assert.strictEqual(exports.nextBelow(1), 0);
assert.strictEqual(exports.nextBetween(7, 7), 7);
assert.strictEqual(exports.nextBetween(-2147483648, -2147483648), -2147483648);

// Both ends of nextBetween occur; every value below the bound occurs.
const seen = new Set();
for (let index = 0; index < 500; index++) seen.add(exports.nextBetween(-1, 1));
assert.deepStrictEqual([...seen].sort(), [-1, 0, 1]);

// Gaussian: mean about 0, deviation about 1.
let sum = 0;
let squares = 0;
const count = 20000;
for (let index = 0; index < count; index++) {
    const value = index % 2 === 0 ? exports.nextGaussian() : exports.nextGaussianFloat();
    sum += value;
    squares += value * value;
}
assert.ok(Math.abs(sum / count) < 0.05);
assert.ok(Math.abs(Math.sqrt(squares / count) - 1) < 0.05);

// A shuffle keeps the values and changes their order.
const deck = Array.from(new Uint32Array(exports.memory.buffer, exports.shuffledDeck(52), 52));
assert.deepStrictEqual([...deck].sort((left, right) => left - right), Array.from({ length: 52 }, (unused, index) => index));
assert.notDeepStrictEqual(deck, Array.from({ length: 52 }, (unused, index) => index));
exports.shuffledDeck(0);
exports.shuffledDeck(1);

// The shared generator starts at the same place in every instance ...
const other = new WebAssembly.Instance(compiled, {}).exports;
const mine = [exports.randomU32(), exports.randomU64(), exports.randomFloat(), exports.randomDouble(),
    exports.randomBelow(100), exports.randomBetween(-5, 5), exports.randomGaussian(), exports.randomGaussianFloat()];
const theirs = [other.randomU32(), other.randomU64(), other.randomFloat(), other.randomDouble(),
    other.randomBelow(100), other.randomBetween(-5, 5), other.randomGaussian(), other.randomGaussianFloat()];
assert.deepStrictEqual(mine, theirs);
assert.strictEqual(exports.sharedThroughPointer(), other.randomU32());

// ... until it is seeded: the same seed gives the same numbers, another seed other numbers.
exports.seedShared(2026n);
other.seedShared(2026n);
assert.strictEqual(exports.randomU32(), other.randomU32());
other.seedShared(2027n);
exports.seedShared(2026n);
assert.notStrictEqual(exports.randomU32(), other.randomU32());
```

---

## math

```bokki
import math "math.bokki";

export f32 wave(f32 time) {
    return math.sin(time * 6.2831853);
}
```

Twenty-six mathematical functions WebAssembly has no instruction for, for `f32`. They are written
in bokki script and call nothing from the host, so the same input gives the same bits on every
engine and platform (JavaScript's `Math.sin` and friends are allowed to differ between engines).

Not in this module because they are built-in instructions: `f32.sqrt`, `f32.abs`, `f32.neg`,
`f32.floor`, `f32.ceil`, `f32.trunc`, `f32.nearest`, `f32.min`, `f32.max`, `f32.copysign`
(see [language.md](language.md)).

Accuracy of `sin` to `pow`: every function computes in `f64` with its own short polynomial and rounds once to
`f32`. The largest error measured during development was 0.5001 ulp (units in the last place);
for the functions of one argument all 2^32 inputs were measured. These measurements were made
with one-off scripts that are not part of the repository; the repository's tests check
agreement with JavaScript's `Math` functions to within a few representable values on samples.
In the edge cases listed below the results follow IEEE 754 / C99 `math.h`.

Angles are in radians. Arguments of any magnitude are accepted, including very large ones for
the trigonometric functions.

| Function | Special cases |
| --- | --- |
| `sin(x)`, `tan(x)` | ±0 → ±0; ±∞ → NaN |
| `cos(x)` | ±0 → 1; ±∞ → NaN |
| `asin(x)` | ±0 → ±0; \|x\| > 1 → NaN |
| `acos(x)` | 1 → +0; \|x\| > 1 → NaN |
| `atan(x)` | ±0 → ±0; ±∞ → ±π/2 |
| `atan2(y, x)` | see [`math.atan2`](#mathatan2) |
| `exp(x)` | −∞ → +0; +∞ → +∞; overflow → +∞ (x > 88.72…); underflow → 0 |
| `log(x)` | ±0 → −∞; x < 0 → NaN; 1 → +0; +∞ → +∞ |
| `pow(x, y)` | see [`math.pow`](#mathpow) |
| `fmod(x, y)`, `remainder(x, y)` | y = ±0 → NaN; x = ±∞ → NaN; y = ±∞ → x; see [`math.fmod`](#mathfmod) |
| `cbrt(x)`, `asinh(x)` | ±0 → ±0; ±∞ → ±∞ |
| `exp2(x)` | −∞ → +0; +∞ → +∞; overflow → +∞ (x ≥ 128) |
| `expm1(x)` | ±0 → ±0; −∞ → −1; +∞ → +∞ |
| `log2(x)`, `log10(x)` | ±0 → −∞; x < 0 → NaN; 1 → +0; +∞ → +∞ |
| `log1p(x)` | ±0 → ±0; −1 → −∞; x < −1 → NaN; +∞ → +∞ |
| `sinh(x)` | ±0 → ±0; ±∞ → ±∞ |
| `cosh(x)` | ±0 → 1; ±∞ → +∞ |
| `tanh(x)` | ±0 → ±0; ±∞ → ±1 |
| `acosh(x)` | 1 → +0; x < 1 → NaN; +∞ → +∞ |
| `atanh(x)` | ±0 → ±0; ±1 → ±∞; \|x\| > 1 → NaN |
| `hypot(x, y)` | either ±∞ → +∞, even with NaN |
| `powi(x, n)` | n = 0 → 1 for every x; see [`math.powi`](#mathpowi) |

A NaN argument gives NaN, except in `pow`, `powi` and `hypot` as noted.

### `math.sin`

```text
f32 sin(f32 x)
```

The sine of `x` radians.

### `math.cos`

```text
f32 cos(f32 x)
```

The cosine of `x` radians.

### `math.tan`

```text
f32 tan(f32 x)
```

The tangent of `x` radians.

### `math.asin`

```text
f32 asin(f32 x)
```

The arcsine, in [−π/2, π/2]. NaN outside [−1, 1].

### `math.acos`

```text
f32 acos(f32 x)
```

The arccosine, in [0, π]. NaN outside [−1, 1].

### `math.atan`

```text
f32 atan(f32 x)
```

The arctangent, in [−π/2, π/2].

### `math.atan2`

```text
f32 atan2(f32 y, f32 x)
```

The angle of the point (`x`, `y`) in (−π, π]; note the order of the arguments, `y` first. The
zero and infinity cases follow IEEE 754: `atan2(±0, +0)` = ±0, `atan2(±0, −0)` = ±π,
`atan2(±0, x<0)` = ±π, `atan2(y>0, ±0)` = π/2, `atan2(+∞, +∞)` = π/4,
`atan2(−∞, −∞)` = −3π/4.

### `math.exp`

```text
f32 exp(f32 x)
```

e to the power `x`.

### `math.log`

```text
f32 log(f32 x)
```

The natural logarithm (base e). For base 2 and base 10 use [`math.log2`](#mathlog2) and
[`math.log10`](#mathlog10); for another base divide: `math.log(x) / math.log(base)`.

### `math.pow`

```text
f32 pow(f32 x, f32 y)
```

`x` to the power `y`, following IEEE 754 / C99: `pow(x, ±0)` = 1 for every `x` including NaN;
`pow(1, y)` = 1 for every `y` including NaN; `pow(−1, ±∞)` = 1; a negative `x` with a `y` that
is not an integer gives NaN; `pow(±0, y<0)` = ±∞ or +∞. **This differs from JavaScript**, whose
`Math.pow(1, NaN)`, `Math.pow(1, ±Infinity)` and `Math.pow(-1, ±Infinity)` are NaN. For a
square use `x * x`, for a square root `f32.sqrt(x)`; they are exact and much cheaper.

```bokki run
import math "math.bokki";

export f32 sin(f32 x) {
    return math.sin(x);
}

export f32 cos(f32 x) {
    return math.cos(x);
}

export f32 tan(f32 x) {
    return math.tan(x);
}

export f32 asin(f32 x) {
    return math.asin(x);
}

export f32 acos(f32 x) {
    return math.acos(x);
}

export f32 atan(f32 x) {
    return math.atan(x);
}

export f32 atan2(f32 y, f32 x) {
    return math.atan2(y, x);
}

export f32 exp(f32 x) {
    return math.exp(x);
}

export f32 log(f32 x) {
    return math.log(x);
}

export f32 pow(f32 x, f32 y) {
    return math.pow(x, y);
}

// Rotates the point (x, y) by an angle; the result is a value struct.
struct Point {
    f32 x;
    f32 y;
}

export Point rotate(f32 x, f32 y, f32 angle) {
    f32 sine = math.sin(angle);
    f32 cosine = math.cos(angle);
    return Point.make(x * cosine - y * sine, x * sine + y * cosine);
}
```

```js check
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ": found " + found + ", wanted " + wanted);
const single = Math.fround;

// On these inputs the results are the correctly rounded f32 values, which is also what
// rounding JavaScript's f64 result gives.
const samples = [0, -0, 0.5, 1, -1, 2, 0.1, -0.75, 3.1415927, 10, 100, 12345.678, 1e-3, 1e-20, 1e10];
for (const name of ["sin", "cos", "tan", "atan", "exp"]) {
    for (const x of samples) same(exports[name](x), single(Math[name](single(x))), name + "(" + x + ")");
}
for (const x of [0, -0, 0.5, 1, -1, 0.1, -0.75, 1e-3, 1e-20]) {
    same(exports.asin(x), single(Math.asin(single(x))), "asin(" + x + ")");
    same(exports.acos(x), single(Math.acos(single(x))), "acos(" + x + ")");
}
for (const x of [0.5, 1, 2, 0.1, 10, 100, 12345.678, 1e-3, 1e-20, 1e10]) {
    same(exports.log(x), single(Math.log(single(x))), "log(" + x + ")");
}

// Special cases.
for (const name of ["sin", "cos", "tan"]) {
    same(exports[name](Infinity), NaN, name);
    same(exports[name](-Infinity), NaN, name);
    same(exports[name](NaN), NaN, name);
}
same(exports.asin(2), NaN, "asin(2)");
same(exports.acos(-1.5), NaN, "acos(-1.5)");
same(exports.acos(1), 0, "acos(1)");
same(exports.atan(Infinity), single(Math.PI / 2), "atan(inf)");
same(exports.exp(-Infinity), 0, "exp(-inf)");
same(exports.exp(89), Infinity, "exp(89)");
same(exports.exp(-104), 0, "exp(-104)");
same(exports.log(0), -Infinity, "log(0)");
same(exports.log(-0), -Infinity, "log(-0)");
same(exports.log(-1), NaN, "log(-1)");
same(exports.log(1), 0, "log(1)");
same(exports.log(Infinity), Infinity, "log(inf)");

same(exports.atan2(0, 0), 0, "atan2(0, 0)");
same(exports.atan2(-0, 0), -0, "atan2(-0, 0)");
same(exports.atan2(0, -0), single(Math.PI), "atan2(0, -0)");
same(exports.atan2(-0, -1), single(-Math.PI), "atan2(-0, -1)");
same(exports.atan2(1, 0), single(Math.PI / 2), "atan2(1, 0)");
same(exports.atan2(1, 1), single(Math.PI / 4), "atan2(1, 1)");
same(exports.atan2(Infinity, Infinity), single(Math.PI / 4), "atan2(inf, inf)");
same(exports.atan2(-Infinity, -Infinity), single(-3 * Math.PI / 4), "atan2(-inf, -inf)");
same(exports.atan2(NaN, 1), NaN, "atan2(NaN, 1)");

same(exports.pow(2, 10), 1024, "pow(2, 10)");
same(exports.pow(10, 2), 100, "pow(10, 2)");
same(exports.pow(2, 0.5), single(Math.SQRT2), "pow(2, 0.5)");
same(exports.pow(-8, 3), -512, "pow(-8, 3)");
same(exports.pow(-8, 1 / 3), NaN, "pow(-8, 1/3)");
same(exports.pow(0, -1), Infinity, "pow(0, -1)");
same(exports.pow(-0, -1), -Infinity, "pow(-0, -1)");
same(exports.pow(NaN, 0), 1, "pow(NaN, 0)");
same(exports.pow(2, 1024), Infinity, "pow(2, 1024)");
// The three cases where IEEE 754 and JavaScript disagree:
same(exports.pow(1, NaN), 1, "pow(1, NaN)");
same(exports.pow(1, Infinity), 1, "pow(1, inf)");
same(exports.pow(-1, Infinity), 1, "pow(-1, inf)");
assert.ok(Number.isNaN(Math.pow(1, NaN)));

const [x, y] = exports.rotate(1, 0, Math.PI / 2);
assert.ok(Math.abs(x) < 1e-7 && Math.abs(y - 1) < 1e-7);
```

Accuracy of `fmod` to `powi`: they are computed the same way (in `f64`, rounded once to
`f32`); `fmod` and `remainder` are exact. Measured against V8's
`Math` on 20,000 pseudo-random arguments per function (rounded to `f32`), all of `cbrt`,
`exp2`, `expm1`, `log2`, `log10`, `log1p`, `sinh`, `cosh`, `tanh`, `asinh`, `acosh`, `atanh`,
`hypot` and `powi` were at most one representable value away, and `fmod` was identical to
JavaScript's `%`. That is a comparison of two implementations on samples, not an error bound.

### `math.fmod`

```text
f32 fmod(f32 x, f32 y)
```

The remainder of `x / y` with the quotient truncated toward zero: `x − n·y` where `n` is `x / y`
with its fraction dropped. The result has the sign of `x` and a magnitude below that of `y`,
and it is exact (no rounding, also for a huge `x` and a tiny `y`). It is the same operation as
C's `fmod` and JavaScript's `%` on numbers: `fmod(5.5, 2)` = 1.5, `fmod(-5.5, 2)` = −1.5,
`fmod(5.5, -2)` = 1.5. The sign of `y` never matters.

Special cases: `y` = ±0 → NaN; `x` = ±∞ → NaN; a finite `x` with `y` = ±∞ → `x`; ±0 → ±0;
a result of zero has the sign of `x` (`fmod(-6, 3)` = −0); NaN in either argument → NaN.

### `math.remainder`

```text
f32 remainder(f32 x, f32 y)
```

The IEEE 754 remainder: `x − n·y` where `n` is `x / y` rounded to the nearest whole number,
and to the even one when `x / y` is exactly halfway. The result lies in [−|y|/2, |y|/2], so
**its sign can differ from that of `x`**, unlike [`math.fmod`](#mathfmod): `remainder(5.5, 2)`
= −0.5, `remainder(-5.5, 2)` = 0.5, `remainder(5, 2)` = 1 (2.5 rounds to 2),
`remainder(7, 2)` = −1 (3.5 rounds to 4). The result is exact. It is C's `remainder`;
JavaScript has no such function.

Special cases: as for `fmod` — `y` = ±0 → NaN; `x` = ±∞ → NaN; a finite `x` with `y` = ±∞ →
`x`; a result of zero has the sign of `x`; NaN → NaN.

### `math.cbrt`

```text
f32 cbrt(f32 x)
```

The cube root. Defined for negative numbers, unlike `pow(x, 1.0 / 3.0)`, which gives NaN for
them: `cbrt(-8)` = −2. ±0 → ±0; ±∞ → ±∞.

### `math.exp2`

```text
f32 exp2(f32 x)
```

2 to the power `x`. Exact when `x` is a whole number and the result is representable.
−∞ → +0; +∞ → +∞; overflow → +∞ (x ≥ 128); underflow → 0 (x < −150), through subnormal
numbers.

### `math.expm1`

```text
f32 expm1(f32 x)
```

e to the power `x`, minus 1, without the loss of digits that `exp(x) - 1.0` suffers when `x`
is near zero (`expm1(1e-10)` is about 1e-10). ±0 → ±0;
−∞ → −1; +∞ → +∞; overflow → +∞ (x > 88.72…).

### `math.log2`

```text
f32 log2(f32 x)
```

The logarithm to base 2. Exact for powers of two (`log2(8)` = 3). ±0 → −∞; x < 0 → NaN;
1 → +0; +∞ → +∞.

### `math.log10`

```text
f32 log10(f32 x)
```

The logarithm to base 10. `log10(1000)` = 3 and `log10(1e30)` = 30 exactly in the cases
tested, but exactness for every power of ten is not guaranteed. ±0 → −∞; x < 0 → NaN; 1 → +0;
+∞ → +∞.

### `math.log1p`

```text
f32 log1p(f32 x)
```

The natural logarithm of `1 + x`, without the loss of digits that `log(1.0 + x)` suffers when
`x` is near zero. ±0 → ±0; −1 → −∞; x < −1 → NaN; +∞ → +∞.

### `math.sinh`

```text
f32 sinh(f32 x)
```

The hyperbolic sine, (eˣ − e⁻ˣ) / 2. ±0 → ±0; ±∞ → ±∞; overflow → ±∞ (|x| > 89.41…).

### `math.cosh`

```text
f32 cosh(f32 x)
```

The hyperbolic cosine, (eˣ + e⁻ˣ) / 2; never below 1. ±0 → 1; ±∞ → +∞; overflow → +∞
(|x| > 89.41…).

### `math.tanh`

```text
f32 tanh(f32 x)
```

The hyperbolic tangent, in [−1, 1]. ±0 → ±0; ±∞ → ±1. For a large |x| the result is exactly
±1.

### `math.asinh`

```text
f32 asinh(f32 x)
```

The inverse hyperbolic sine, for every `x`. ±0 → ±0; ±∞ → ±∞.

### `math.acosh`

```text
f32 acosh(f32 x)
```

The inverse hyperbolic cosine; the result is never negative. 1 → +0; x < 1 → NaN (including
every negative number and −∞); +∞ → +∞.

### `math.atanh`

```text
f32 atanh(f32 x)
```

The inverse hyperbolic tangent. ±0 → ±0; ±1 → ±∞; |x| > 1 → NaN (including ±∞).

### `math.hypot`

```text
f32 hypot(f32 x, f32 y)
```

The square root of `x² + y²`: the length of the vector (`x`, `y`). The squares are not formed
in `f32`, so the result overflows or becomes zero only when the true result does:
`hypot(3e20, 4e20)` is 5e20, where `f32.sqrt(x * x + y * y)` is +∞. The signs of the
arguments do not matter; `hypot(±0, ±0)` = +0.

Special cases: if either argument is ±∞ the result is +∞, **even when the other is NaN**;
otherwise NaN in either argument → NaN. Overflow → +∞ (`hypot(3e38, 3e38)`).

### `math.powi`

```text
f32 powi(f32 x, i32 n)
```

`x` to the whole power `n`; `n` is an `i32`, not a floating-point number. Use it in place of
[`math.pow`](#mathpow) when the exponent is an integer. A negative `n` gives the reciprocal of
the positive power (`powi(2, -2)` = 0.25), and every `i32` is accepted, including −2147483648.

Special cases, the same as `pow` with a whole exponent: `powi(x, 0)` = 1 for every `x`,
including 0, ±∞ and NaN; `powi(NaN, n)` = NaN for n ≠ 0; a negative `x` gives a negative result
for an odd `n` and a positive one for an even `n`; `powi(±0, n)` for n < 0 is ±∞ for an odd
`n` and +∞ for an even `n`; `powi(−0, n)` for an odd n > 0 is −0; overflow → ±∞;
underflow → ±0.

```bokki run
import math "math.bokki";

export f32 fmod(f32 x, f32 y) {
    return math.fmod(x, y);
}

export f32 remainder(f32 x, f32 y) {
    return math.remainder(x, y);
}

export f32 hypot(f32 x, f32 y) {
    return math.hypot(x, y);
}

export f32 cbrt(f32 x) {
    return math.cbrt(x);
}

export f32 exp2(f32 x) {
    return math.exp2(x);
}

export f32 expm1(f32 x) {
    return math.expm1(x);
}

export f32 log2(f32 x) {
    return math.log2(x);
}

export f32 log10(f32 x) {
    return math.log10(x);
}

export f32 log1p(f32 x) {
    return math.log1p(x);
}

export f32 sinh(f32 x) {
    return math.sinh(x);
}

export f32 cosh(f32 x) {
    return math.cosh(x);
}

export f32 tanh(f32 x) {
    return math.tanh(x);
}

export f32 asinh(f32 x) {
    return math.asinh(x);
}

export f32 acosh(f32 x) {
    return math.acosh(x);
}

export f32 atanh(f32 x) {
    return math.atanh(x);
}

export f32 powi(f32 x, i32 n) {
    return math.powi(x, n);
}

// The length of a vector, and an angle wrapped into [-pi, pi].
export f32 wrapAngle(f32 angle) {
    return math.remainder(angle, 6.283185307179586);
}
```

```js check
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ": found " + found + ", wanted " + wanted);
const single = Math.fround;
// The distance in representable f32 values.
const view = new DataView(new ArrayBuffer(4));
const order = (value) => { view.setFloat32(0, value); const bits = view.getInt32(0); return bits < 0 ? -(bits & 0x7FFFFFFF) : bits; };
const steps = (found, wanted) => Math.abs(order(found) - order(wanted));
const LIMIT = 1;

// Agreement with the engine's Math on 2,000 pseudo-random arguments per function.
let state = 12345;
const random = () => { state = (state * 1103515245 + 12345) & 0x7fffffff; return state / 0x7fffffff; };
const reference = { exp2: (x) => Math.pow(2, x) };
const ranges = {
    cbrt: [-1e6, 1e6], exp2: [-100, 100], expm1: [-20, 20], log2: [1e-6, 1e6], log10: [1e-6, 1e6], log1p: [-0.99, 100],
    sinh: [-20, 20], cosh: [-20, 20], tanh: [-5, 5], asinh: [-1e4, 1e4], acosh: [1, 1e4], atanh: [-0.999, 0.999],
};
for (const [name, [low, high]] of Object.entries(ranges)) {
    const wanted = reference[name] || Math[name];
    for (let index = 0; index < 2000; index++) {
        const x = single(low + (high - low) * random());
        const found = exports[name](x);
        assert.ok(steps(found, single(wanted(x))) <= LIMIT, name + "(" + x + "): found " + found + ", wanted " + single(wanted(x)));
    }
}
for (let index = 0; index < 2000; index++) {
    const x = single((random() - 0.5) * 2000);
    const y = single((random() - 0.5) * 2000);
    same(exports.fmod(x, y), x % y, "fmod(" + x + ", " + y + ")");
    assert.ok(steps(exports.hypot(x, y), single(Math.hypot(x, y))) <= LIMIT, "hypot(" + x + ", " + y + ")");
    const base = single(0.5 + random() * 1.5);
    const power = Math.floor(random() * 200) - 100;
    assert.ok(steps(exports.powi(base, power), single(Math.pow(base, power))) <= LIMIT, "powi(" + base + ", " + power + ")");
}

// fmod keeps the sign of x; remainder rounds the quotient to the nearest whole number.
same(exports.fmod(5.5, 2), 1.5, "fmod(5.5, 2)");
same(exports.fmod(-5.5, 2), -1.5, "fmod(-5.5, 2)");
same(exports.fmod(5.5, -2), 1.5, "fmod(5.5, -2)");
same(exports.fmod(-6, 3), -0, "fmod(-6, 3)");
same(exports.remainder(5.5, 2), -0.5, "remainder(5.5, 2)");
same(exports.remainder(-5.5, 2), 0.5, "remainder(-5.5, 2)");
same(exports.remainder(5.5, -2), -0.5, "remainder(5.5, -2)");
same(exports.remainder(5, 2), 1, "remainder(5, 2)");
same(exports.remainder(7, 2), -1, "remainder(7, 2)");
same(exports.remainder(-6, 3), -0, "remainder(-6, 3)");
for (const name of ["fmod", "remainder"]) {
    same(exports[name](1, 0), NaN, name + "(1, 0)");
    same(exports[name](Infinity, 1), NaN, name + "(inf, 1)");
    same(exports[name](1, Infinity), 1, name + "(1, inf)");
    same(exports[name](-1, -Infinity), -1, name + "(-1, -inf)");
    same(exports[name](-0, 1), -0, name + "(-0, 1)");
    same(exports[name](NaN, 1), NaN, name + "(NaN, 1)");
    same(exports[name](1, NaN), NaN, name + "(1, NaN)");
}
same(exports.fmod(3e38, 1e-45), 0, "fmod(huge, tiny)");
assert.ok(Math.abs(exports.wrapAngle(7) - (7 - 2 * Math.PI)) < 1e-6);
assert.ok(Math.abs(exports.wrapAngle(4) - (4 - 2 * Math.PI)) < 1e-6);

same(exports.cbrt(-8), -2, "cbrt(-8)");
same(exports.cbrt(1000), 10, "cbrt(1000)");
same(exports.cbrt(-0), -0, "cbrt(-0)");
same(exports.cbrt(-Infinity), -Infinity, "cbrt(-inf)");

same(exports.exp2(10), 1024, "exp2(10)");
same(exports.exp2(-1), 0.5, "exp2(-1)");
same(exports.exp2(-Infinity), 0, "exp2(-inf)");
same(exports.exp2(127), 2 ** 127, "exp2 below overflow");
same(exports.exp2(128), Infinity, "exp2 overflow");
same(exports.exp2(-149), 2 ** -149, "exp2 smallest");
same(exports.exp2(-151), 0, "exp2 underflow");

same(exports.expm1(-0), -0, "expm1(-0)");
same(exports.expm1(-Infinity), -1, "expm1(-inf)");
same(exports.expm1(89), Infinity, "expm1 overflow");
assert.ok(Math.abs(exports.expm1(1e-10) / 1e-10 - 1) < 1e-6);
same(exports.log1p(-0), -0, "log1p(-0)");
same(exports.log1p(-1), -Infinity, "log1p(-1)");
same(exports.log1p(-2), NaN, "log1p(-2)");
same(exports.log1p(Infinity), Infinity, "log1p(inf)");
assert.ok(Math.abs(exports.log1p(1e-10) / 1e-10 - 1) < 1e-6);

same(exports.log2(8), 3, "log2(8)");
same(exports.log2(0.5), -1, "log2(0.5)");
same(exports.log10(1000), 3, "log10(1000)");
same(exports.log10(1e30), 30, "log10 of a large power");
for (const name of ["log2", "log10"]) {
    same(exports[name](0), -Infinity, name + "(0)");
    same(exports[name](-0), -Infinity, name + "(-0)");
    same(exports[name](-1), NaN, name + "(-1)");
    same(exports[name](1), 0, name + "(1)");
    same(exports[name](Infinity), Infinity, name + "(inf)");
}

same(exports.sinh(-0), -0, "sinh(-0)");
same(exports.sinh(-Infinity), -Infinity, "sinh(-inf)");
same(exports.cosh(0), 1, "cosh(0)");
same(exports.cosh(-Infinity), Infinity, "cosh(-inf)");
assert.ok(Number.isFinite(exports.sinh(89.4)) && Number.isFinite(exports.cosh(-89.4)));
same(exports.sinh(-89.5), -Infinity, "sinh overflow");
same(exports.cosh(89.5), Infinity, "cosh overflow");
same(exports.tanh(-0), -0, "tanh(-0)");
same(exports.tanh(Infinity), 1, "tanh(inf)");
same(exports.tanh(-1000), -1, "tanh(-1000)");
same(exports.asinh(-0), -0, "asinh(-0)");
same(exports.asinh(-Infinity), -Infinity, "asinh(-inf)");
same(exports.acosh(1), 0, "acosh(1)");
same(exports.acosh(0.5), NaN, "acosh(0.5)");
same(exports.acosh(-Infinity), NaN, "acosh(-inf)");
same(exports.acosh(Infinity), Infinity, "acosh(inf)");
same(exports.atanh(1), Infinity, "atanh(1)");
same(exports.atanh(-1), -Infinity, "atanh(-1)");
same(exports.atanh(2), NaN, "atanh(2)");
same(exports.atanh(-0), -0, "atanh(-0)");
for (const name of Object.keys(ranges)) same(exports[name](NaN), NaN, name + "(NaN)");

same(exports.hypot(3, 4), 5, "hypot(3, 4)");
same(exports.hypot(-3, -4), 5, "hypot(-3, -4)");
same(exports.hypot(-0, -0), 0, "hypot(-0, -0)");
same(exports.hypot(3e20, 4e20), single(5e20), "hypot of large numbers");
same(exports.hypot(3e-30, 4e-30), single(5e-30), "hypot of small numbers");
same(exports.hypot(3e38, 3e38), Infinity, "hypot overflow");
same(exports.hypot(Infinity, NaN), Infinity, "hypot(inf, NaN)");
same(exports.hypot(NaN, -Infinity), Infinity, "hypot(NaN, -inf)");
same(exports.hypot(NaN, 1), NaN, "hypot(NaN, 1)");

same(exports.powi(2, 10), 1024, "powi(2, 10)");
same(exports.powi(2, -2), 0.25, "powi(2, -2)");
same(exports.powi(-2, 3), -8, "powi(-2, 3)");
same(exports.powi(-2, 4), 16, "powi(-2, 4)");
for (const x of [0, -0, 2, Infinity, -Infinity, NaN]) same(exports.powi(x, 0), 1, "powi(" + x + ", 0)");
same(exports.powi(NaN, 1), NaN, "powi(NaN, 1)");
same(exports.powi(0, -1), Infinity, "powi(0, -1)");
same(exports.powi(-0, -1), -Infinity, "powi(-0, -1)");
same(exports.powi(-0, -2), Infinity, "powi(-0, -2)");
same(exports.powi(-0, 3), -0, "powi(-0, 3)");
same(exports.powi(-Infinity, 3), -Infinity, "powi(-inf, 3)");
same(exports.powi(Infinity, -3), 0, "powi(inf, -3)");
same(exports.powi(2, -2147483648), 0, "powi(2, lowest)");
same(exports.powi(0.5, -2147483648), Infinity, "powi(0.5, lowest)");
same(exports.powi(-1, -2147483648), 1, "powi(-1, lowest)");
same(exports.powi(-1, 2147483647), -1, "powi(-1, highest)");
same(exports.powi(2, 128), Infinity, "powi overflow");
same(exports.powi(2, -149), 2 ** -149, "powi smallest");
assert.ok(steps(exports.powi(single(1.0001), 100000), single(Math.pow(single(1.0001), 100000))) <= 1);
```

---

## math64

```bokki
import math64 "math64.bokki";

export f64 distance(f64 latitude1, f64 latitude2) {
    return math64.cos(latitude1) * math64.cos(latitude2);
}
```

The same twenty-six functions for `f64`, with the same names, argument order and special cases
as [`math`](#math) (`exp` overflows above 709.78…). Import both modules under different names to
use them side by side.

`sin` to `pow`, `cbrt`, `expm1`, `log2`, `log10` and `log1p` follow the methods and the coefficient tables of fdlibm (the "Freely
Distributable LIBM" of Sun Microsystems, which is also the basis of the `Math` functions of V8
and of most C libraries); the file carries Sun's copyright notice, which must be preserved when
the file is redistributed. They call nothing from the host, so results are identical on every
engine.

Accuracy of `sin` to `pow`: the largest errors measured during development were 0.73 to 0.88 ulp depending on
the function, and 1.22 ulp for `atan2` (20,000 points per region, one-off scripts not part of
the repository). Results are therefore not always the correctly rounded value and may differ
in the last bit from another library, including the JavaScript engine's own `Math` (for
example `math64.exp(1.0)` is 2.7182818284590455 where V8 gives 2.718281828459045). The
repository's tests check agreement with JavaScript's `Math` to within a few representable
values.

Not in this module because they are built-in instructions: `f64.sqrt`, `f64.abs`, `f64.neg`,
`f64.floor`, `f64.ceil`, `f64.trunc`, `f64.nearest`, `f64.min`, `f64.max`, `f64.copysign`.

### `math64.sin`

```text
f64 sin(f64 x)
```

The sine of `x` radians. ±0 → ±0; ±∞ → NaN. Exact argument reduction for every magnitude
(`sin(1e300)` is meaningful).

### `math64.cos`

```text
f64 cos(f64 x)
```

The cosine of `x` radians. ±∞ → NaN.

### `math64.tan`

```text
f64 tan(f64 x)
```

The tangent of `x` radians. ±0 → ±0; ±∞ → NaN.

### `math64.asin`

```text
f64 asin(f64 x)
```

The arcsine, in [−π/2, π/2]. NaN outside [−1, 1].

### `math64.acos`

```text
f64 acos(f64 x)
```

The arccosine, in [0, π]. NaN outside [−1, 1].

### `math64.atan`

```text
f64 atan(f64 x)
```

The arctangent, in [−π/2, π/2]. ±∞ → ±π/2.

### `math64.atan2`

```text
f64 atan2(f64 y, f64 x)
```

The angle of the point (`x`, `y`) in (−π, π]; `y` is the first argument. Special cases as for
[`math.atan2`](#mathatan2).

### `math64.exp`

```text
f64 exp(f64 x)
```

e to the power `x`. −∞ → +0; overflow (x > 709.78…) → +∞; underflow → 0, through subnormal
numbers.

### `math64.log`

```text
f64 log(f64 x)
```

The natural logarithm. ±0 → −∞; x < 0 → NaN; +∞ → +∞. Subnormal arguments are handled.

### `math64.pow`

```text
f64 pow(f64 x, f64 y)
```

`x` to the power `y`, following IEEE 754 / C99 like [`math.pow`](#mathpow): `pow(1, NaN)`,
`pow(1, ±∞)` and `pow(−1, ±∞)` are 1 (JavaScript gives NaN).

```bokki run
import math64 "math64.bokki";

export f64 sin(f64 x) {
    return math64.sin(x);
}

export f64 cos(f64 x) {
    return math64.cos(x);
}

export f64 tan(f64 x) {
    return math64.tan(x);
}

export f64 asin(f64 x) {
    return math64.asin(x);
}

export f64 acos(f64 x) {
    return math64.acos(x);
}

export f64 atan(f64 x) {
    return math64.atan(x);
}

export f64 atan2(f64 y, f64 x) {
    return math64.atan2(y, x);
}

export f64 exp(f64 x) {
    return math64.exp(x);
}

export f64 log(f64 x) {
    return math64.log(x);
}

export f64 pow(f64 x, f64 y) {
    return math64.pow(x, y);
}
```

```js check
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ": found " + found + ", wanted " + wanted);
// Agreement with the engine's Math to a relative error of 4e-16 (two representable values).
const close = (found, wanted, message) => {
    if (Object.is(found, wanted)) return;
    assert.ok(Math.abs(found - wanted) <= Math.abs(wanted) * 4e-16, message + ": found " + found + ", wanted " + wanted);
};

const samples = [0, -0, 0.5, 1, -1, 2, 0.1, -0.75, Math.PI, 10, 100, 12345.678, 1e-3, 1e-20, 1e10, 1e300, -1e-320];
for (const name of ["sin", "cos", "tan", "atan"]) {
    for (const x of samples) close(exports[name](x), Math[name](x), name + "(" + x + ")");
}
for (const x of [0, -0, 0.5, 1, -1, 0.1, -0.75, 1e-3, 1e-20]) {
    close(exports.asin(x), Math.asin(x), "asin(" + x + ")");
    close(exports.acos(x), Math.acos(x), "acos(" + x + ")");
}
for (const x of [0, 0.5, 1, -1, 2, 10, 100, 700, -700, -745, 1e-20]) close(exports.exp(x), Math.exp(x), "exp(" + x + ")");
for (const x of [0.5, 1, 2, 0.1, 10, 12345.678, 1e-20, 1e300, 5e-324]) close(exports.log(x), Math.log(x), "log(" + x + ")");
for (const [x, y] of [[2, 0.5], [10, 2], [2, 10], [-8, 3], [1.5, -2.5], [0.1, 300], [2, 1023], [2, -1074]]) {
    close(exports.pow(x, y), Math.pow(x, y), "pow(" + x + ", " + y + ")");
}

// Not always the same last bit as the engine's Math.
same(exports.exp(1), 2.7182818284590455, "exp(1)");

for (const name of ["sin", "cos", "tan"]) {
    same(exports[name](Infinity), NaN, name);
    same(exports[name](NaN), NaN, name);
}
same(exports.sin(-0), -0, "sin(-0)");
same(exports.asin(2), NaN, "asin(2)");
same(exports.acos(1), 0, "acos(1)");
same(exports.atan(-Infinity), -Math.PI / 2, "atan(-inf)");
same(exports.exp(710), Infinity, "exp(710)");
same(exports.exp(-746), 0, "exp(-746)");
same(exports.exp(-Infinity), 0, "exp(-inf)");
same(exports.log(0), -Infinity, "log(0)");
same(exports.log(-1), NaN, "log(-1)");
same(exports.log(Infinity), Infinity, "log(inf)");
same(exports.atan2(0, -0), Math.PI, "atan2(0, -0)");
same(exports.atan2(-0, 0), -0, "atan2(-0, 0)");
same(exports.atan2(Infinity, Infinity), Math.PI / 4, "atan2(inf, inf)");
same(exports.pow(-8, 1 / 3), NaN, "pow(-8, 1/3)");
same(exports.pow(0, -1), Infinity, "pow(0, -1)");
same(exports.pow(-0, -3), -Infinity, "pow(-0, -3)");
same(exports.pow(NaN, 0), 1, "pow(NaN, 0)");
same(exports.pow(1, NaN), 1, "pow(1, NaN)");
same(exports.pow(-1, Infinity), 1, "pow(-1, inf)");
```

Accuracy of `fmod` to `powi`: `cbrt`, `expm1`, `log2`,
`log10` and `log1p` follow fdlibm like the first ten; the others are built on them. `fmod`
and `remainder` are exact. Measured against V8's `Math` on 20,000 pseudo-random arguments per
function, `cbrt`, `exp2`, `expm1`, `log2`, `log10`, `log1p`, `sinh`, `cosh`, `tanh`, `asinh`,
`acosh`, `atanh`, `hypot` and `powi` were at most two representable values away, and `fmod`
was identical to JavaScript's `%`. That is a comparison of two implementations on samples,
not an error bound.

### `math64.fmod`

```text
f64 fmod(f64 x, f64 y)
```

The remainder of `x / y` with the quotient truncated toward zero: `x − n·y` where `n` is `x / y`
with its fraction dropped. The result has the sign of `x` and a magnitude below that of `y`,
and it is exact (no rounding, also for a huge `x` and a tiny `y`). It is the same operation as
C's `fmod` and JavaScript's `%` on numbers: `fmod(5.5, 2)` = 1.5, `fmod(-5.5, 2)` = −1.5,
`fmod(5.5, -2)` = 1.5. The sign of `y` never matters.

Special cases: `y` = ±0 → NaN; `x` = ±∞ → NaN; a finite `x` with `y` = ±∞ → `x`; ±0 → ±0;
a result of zero has the sign of `x` (`fmod(-6, 3)` = −0); NaN in either argument → NaN.

### `math64.remainder`

```text
f64 remainder(f64 x, f64 y)
```

The IEEE 754 remainder: `x − n·y` where `n` is `x / y` rounded to the nearest whole number,
and to the even one when `x / y` is exactly halfway. The result lies in [−|y|/2, |y|/2], so
**its sign can differ from that of `x`**, unlike [`math64.fmod`](#math64fmod): `remainder(5.5, 2)`
= −0.5, `remainder(-5.5, 2)` = 0.5, `remainder(5, 2)` = 1 (2.5 rounds to 2),
`remainder(7, 2)` = −1 (3.5 rounds to 4). The result is exact. It is C's `remainder`;
JavaScript has no such function.

Special cases: as for `fmod` — `y` = ±0 → NaN; `x` = ±∞ → NaN; a finite `x` with `y` = ±∞ →
`x`; a result of zero has the sign of `x`; NaN → NaN.

### `math64.cbrt`

```text
f64 cbrt(f64 x)
```

The cube root. Defined for negative numbers, unlike `pow(x, 1.0 / 3.0)`, which gives NaN for
them: `cbrt(-8)` = −2. ±0 → ±0; ±∞ → ±∞.

### `math64.exp2`

```text
f64 exp2(f64 x)
```

2 to the power `x`. Exact when `x` is a whole number and the result is representable.
−∞ → +0; +∞ → +∞; overflow → +∞ (x ≥ 1024); underflow → 0 (x < −1075), through subnormal
numbers.

### `math64.expm1`

```text
f64 expm1(f64 x)
```

e to the power `x`, minus 1, without the loss of digits that `exp(x) - 1.0` suffers when `x`
is near zero (`expm1(1e-10)` is about 1e-10, where `exp(1e-10) - 1.0` is 1.00000008e-10). ±0 → ±0;
−∞ → −1; +∞ → +∞; overflow → +∞ (x > 709.78…).

### `math64.log2`

```text
f64 log2(f64 x)
```

The logarithm to base 2. Exact for powers of two (`log2(8)` = 3). ±0 → −∞; x < 0 → NaN;
1 → +0; +∞ → +∞.

### `math64.log10`

```text
f64 log10(f64 x)
```

The logarithm to base 10. `log10(1000)` = 3 and `log10(1e300)` = 300 exactly in the cases
tested, but exactness for every power of ten is not guaranteed. ±0 → −∞; x < 0 → NaN; 1 → +0;
+∞ → +∞.

### `math64.log1p`

```text
f64 log1p(f64 x)
```

The natural logarithm of `1 + x`, without the loss of digits that `log(1.0 + x)` suffers when
`x` is near zero. ±0 → ±0; −1 → −∞; x < −1 → NaN; +∞ → +∞.

### `math64.sinh`

```text
f64 sinh(f64 x)
```

The hyperbolic sine, (eˣ − e⁻ˣ) / 2. ±0 → ±0; ±∞ → ±∞; overflow → ±∞ (|x| > 710.47…).

### `math64.cosh`

```text
f64 cosh(f64 x)
```

The hyperbolic cosine, (eˣ + e⁻ˣ) / 2; never below 1. ±0 → 1; ±∞ → +∞; overflow → +∞
(|x| > 710.47…).

### `math64.tanh`

```text
f64 tanh(f64 x)
```

The hyperbolic tangent, in [−1, 1]. ±0 → ±0; ±∞ → ±1. For a large |x| the result is exactly
±1.

### `math64.asinh`

```text
f64 asinh(f64 x)
```

The inverse hyperbolic sine, for every `x`. ±0 → ±0; ±∞ → ±∞.

### `math64.acosh`

```text
f64 acosh(f64 x)
```

The inverse hyperbolic cosine; the result is never negative. 1 → +0; x < 1 → NaN (including
every negative number and −∞); +∞ → +∞.

### `math64.atanh`

```text
f64 atanh(f64 x)
```

The inverse hyperbolic tangent. ±0 → ±0; ±1 → ±∞; |x| > 1 → NaN (including ±∞).

### `math64.hypot`

```text
f64 hypot(f64 x, f64 y)
```

The square root of `x² + y²`: the length of the vector (`x`, `y`). The squares are not formed
in `f64`, so the result overflows or becomes zero only when the true result does:
`hypot(3e200, 4e200)` is 5e200 to within one representable value, where `f64.sqrt(x * x + y * y)` is +∞. The signs of the
arguments do not matter; `hypot(±0, ±0)` = +0.

Special cases: if either argument is ±∞ the result is +∞, **even when the other is NaN**;
otherwise NaN in either argument → NaN. Overflow → +∞ (`hypot(1.5e308, 1.5e308)`).

### `math64.powi`

```text
f64 powi(f64 x, i32 n)
```

`x` to the whole power `n`; `n` is an `i32`, not a floating-point number. Use it in place of
[`math64.pow`](#math64pow) when the exponent is an integer. A negative `n` gives the reciprocal of
the positive power (`powi(2, -2)` = 0.25), and every `i32` is accepted, including −2147483648.

Special cases, the same as `pow` with a whole exponent: `powi(x, 0)` = 1 for every `x`,
including 0, ±∞ and NaN; `powi(NaN, n)` = NaN for n ≠ 0; a negative `x` gives a negative result
for an odd `n` and a positive one for an even `n`; `powi(±0, n)` for n < 0 is ±∞ for an odd
`n` and +∞ for an even `n`; `powi(−0, n)` for an odd n > 0 is −0; overflow → ±∞;
underflow → ±0, through subnormal numbers (`powi(2, -1074)` = 5e-324).

```bokki run
import math64 "math64.bokki";

export f64 fmod(f64 x, f64 y) {
    return math64.fmod(x, y);
}

export f64 remainder(f64 x, f64 y) {
    return math64.remainder(x, y);
}

export f64 hypot(f64 x, f64 y) {
    return math64.hypot(x, y);
}

export f64 cbrt(f64 x) {
    return math64.cbrt(x);
}

export f64 exp2(f64 x) {
    return math64.exp2(x);
}

export f64 expm1(f64 x) {
    return math64.expm1(x);
}

export f64 log2(f64 x) {
    return math64.log2(x);
}

export f64 log10(f64 x) {
    return math64.log10(x);
}

export f64 log1p(f64 x) {
    return math64.log1p(x);
}

export f64 sinh(f64 x) {
    return math64.sinh(x);
}

export f64 cosh(f64 x) {
    return math64.cosh(x);
}

export f64 tanh(f64 x) {
    return math64.tanh(x);
}

export f64 asinh(f64 x) {
    return math64.asinh(x);
}

export f64 acosh(f64 x) {
    return math64.acosh(x);
}

export f64 atanh(f64 x) {
    return math64.atanh(x);
}

export f64 powi(f64 x, i32 n) {
    return math64.powi(x, n);
}

// The length of a vector, and an angle wrapped into [-pi, pi].
export f64 wrapAngle(f64 angle) {
    return math64.remainder(angle, 6.283185307179586);
}
```

```js check
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ": found " + found + ", wanted " + wanted);
const single = (value) => value;
// The distance in representable f64 values.
const view = new DataView(new ArrayBuffer(8));
const order = (value) => { view.setFloat64(0, value); const bits = view.getBigInt64(0); return bits < 0n ? -(bits & 0x7FFFFFFFFFFFFFFFn) : bits; };
const steps = (found, wanted) => { const distance = order(found) - order(wanted); return Number(distance < 0n ? -distance : distance); };
const LIMIT = 4;

// Agreement with the engine's Math on 2,000 pseudo-random arguments per function.
let state = 12345;
const random = () => { state = (state * 1103515245 + 12345) & 0x7fffffff; return state / 0x7fffffff; };
const reference = { exp2: (x) => Math.pow(2, x) };
const ranges = {
    cbrt: [-1e6, 1e6], exp2: [-100, 100], expm1: [-20, 20], log2: [1e-6, 1e6], log10: [1e-6, 1e6], log1p: [-0.99, 100],
    sinh: [-20, 20], cosh: [-20, 20], tanh: [-5, 5], asinh: [-1e4, 1e4], acosh: [1, 1e4], atanh: [-0.999, 0.999],
};
for (const [name, [low, high]] of Object.entries(ranges)) {
    const wanted = reference[name] || Math[name];
    for (let index = 0; index < 2000; index++) {
        const x = single(low + (high - low) * random());
        const found = exports[name](x);
        assert.ok(steps(found, single(wanted(x))) <= LIMIT, name + "(" + x + "): found " + found + ", wanted " + single(wanted(x)));
    }
}
for (let index = 0; index < 2000; index++) {
    const x = single((random() - 0.5) * 2000);
    const y = single((random() - 0.5) * 2000);
    same(exports.fmod(x, y), x % y, "fmod(" + x + ", " + y + ")");
    assert.ok(steps(exports.hypot(x, y), single(Math.hypot(x, y))) <= LIMIT, "hypot(" + x + ", " + y + ")");
    const base = single(0.5 + random() * 1.5);
    const power = Math.floor(random() * 200) - 100;
    assert.ok(steps(exports.powi(base, power), single(Math.pow(base, power))) <= LIMIT, "powi(" + base + ", " + power + ")");
}

// fmod keeps the sign of x; remainder rounds the quotient to the nearest whole number.
same(exports.fmod(5.5, 2), 1.5, "fmod(5.5, 2)");
same(exports.fmod(-5.5, 2), -1.5, "fmod(-5.5, 2)");
same(exports.fmod(5.5, -2), 1.5, "fmod(5.5, -2)");
same(exports.fmod(-6, 3), -0, "fmod(-6, 3)");
same(exports.remainder(5.5, 2), -0.5, "remainder(5.5, 2)");
same(exports.remainder(-5.5, 2), 0.5, "remainder(-5.5, 2)");
same(exports.remainder(5.5, -2), -0.5, "remainder(5.5, -2)");
same(exports.remainder(5, 2), 1, "remainder(5, 2)");
same(exports.remainder(7, 2), -1, "remainder(7, 2)");
same(exports.remainder(-6, 3), -0, "remainder(-6, 3)");
for (const name of ["fmod", "remainder"]) {
    same(exports[name](1, 0), NaN, name + "(1, 0)");
    same(exports[name](Infinity, 1), NaN, name + "(inf, 1)");
    same(exports[name](1, Infinity), 1, name + "(1, inf)");
    same(exports[name](-1, -Infinity), -1, name + "(-1, -inf)");
    same(exports[name](-0, 1), -0, name + "(-0, 1)");
    same(exports[name](NaN, 1), NaN, name + "(NaN, 1)");
    same(exports[name](1, NaN), NaN, name + "(1, NaN)");
}
same(exports.fmod(1e300, 3), 1e300 % 3, "fmod(huge, 3)");
same(exports.fmod(5e-324, 1e-320), 5e-324, "fmod of subnormal numbers");
assert.ok(Math.abs(exports.wrapAngle(7) - (7 - 2 * Math.PI)) < 1e-6);
assert.ok(Math.abs(exports.wrapAngle(4) - (4 - 2 * Math.PI)) < 1e-6);

same(exports.cbrt(-8), -2, "cbrt(-8)");
same(exports.cbrt(1000), 10, "cbrt(1000)");
same(exports.cbrt(-0), -0, "cbrt(-0)");
same(exports.cbrt(-Infinity), -Infinity, "cbrt(-inf)");

same(exports.exp2(10), 1024, "exp2(10)");
same(exports.exp2(-1), 0.5, "exp2(-1)");
same(exports.exp2(-Infinity), 0, "exp2(-inf)");
same(exports.exp2(1023), 2 ** 1023, "exp2 below overflow");
same(exports.exp2(1024), Infinity, "exp2 overflow");
same(exports.exp2(-1074), 5e-324, "exp2 smallest");
same(exports.exp2(-1076), 0, "exp2 underflow");

same(exports.expm1(-0), -0, "expm1(-0)");
same(exports.expm1(-Infinity), -1, "expm1(-inf)");
same(exports.expm1(710), Infinity, "expm1 overflow");
assert.ok(Math.abs(exports.expm1(1e-10) / 1e-10 - 1) < 1e-6);
same(exports.log1p(-0), -0, "log1p(-0)");
same(exports.log1p(-1), -Infinity, "log1p(-1)");
same(exports.log1p(-2), NaN, "log1p(-2)");
same(exports.log1p(Infinity), Infinity, "log1p(inf)");
assert.ok(Math.abs(exports.log1p(1e-10) / 1e-10 - 1) < 1e-6);

same(exports.log2(8), 3, "log2(8)");
same(exports.log2(0.5), -1, "log2(0.5)");
same(exports.log10(1000), 3, "log10(1000)");
same(exports.log10(1e300), 300, "log10 of a large power");
for (const name of ["log2", "log10"]) {
    same(exports[name](0), -Infinity, name + "(0)");
    same(exports[name](-0), -Infinity, name + "(-0)");
    same(exports[name](-1), NaN, name + "(-1)");
    same(exports[name](1), 0, name + "(1)");
    same(exports[name](Infinity), Infinity, name + "(inf)");
}

same(exports.sinh(-0), -0, "sinh(-0)");
same(exports.sinh(-Infinity), -Infinity, "sinh(-inf)");
same(exports.cosh(0), 1, "cosh(0)");
same(exports.cosh(-Infinity), Infinity, "cosh(-inf)");
assert.ok(Number.isFinite(exports.sinh(710.4)) && Number.isFinite(exports.cosh(-710.4)));
same(exports.sinh(-710.5), -Infinity, "sinh overflow");
same(exports.cosh(710.5), Infinity, "cosh overflow");
same(exports.tanh(-0), -0, "tanh(-0)");
same(exports.tanh(Infinity), 1, "tanh(inf)");
same(exports.tanh(-1000), -1, "tanh(-1000)");
same(exports.asinh(-0), -0, "asinh(-0)");
same(exports.asinh(-Infinity), -Infinity, "asinh(-inf)");
same(exports.acosh(1), 0, "acosh(1)");
same(exports.acosh(0.5), NaN, "acosh(0.5)");
same(exports.acosh(-Infinity), NaN, "acosh(-inf)");
same(exports.acosh(Infinity), Infinity, "acosh(inf)");
same(exports.atanh(1), Infinity, "atanh(1)");
same(exports.atanh(-1), -Infinity, "atanh(-1)");
same(exports.atanh(2), NaN, "atanh(2)");
same(exports.atanh(-0), -0, "atanh(-0)");
for (const name of Object.keys(ranges)) same(exports[name](NaN), NaN, name + "(NaN)");

same(exports.hypot(3, 4), 5, "hypot(3, 4)");
same(exports.hypot(-3, -4), 5, "hypot(-3, -4)");
same(exports.hypot(-0, -0), 0, "hypot(-0, -0)");
assert.ok(steps(exports.hypot(3e200, 4e200), 5e200) <= 1, "hypot of large numbers");
assert.ok(steps(exports.hypot(3e-200, 4e-200), 5e-200) <= 1, "hypot of small numbers");
same(exports.hypot(1.5e308, 1.5e308), Infinity, "hypot overflow");
same(exports.hypot(Infinity, NaN), Infinity, "hypot(inf, NaN)");
same(exports.hypot(NaN, -Infinity), Infinity, "hypot(NaN, -inf)");
same(exports.hypot(NaN, 1), NaN, "hypot(NaN, 1)");

same(exports.powi(2, 10), 1024, "powi(2, 10)");
same(exports.powi(2, -2), 0.25, "powi(2, -2)");
same(exports.powi(-2, 3), -8, "powi(-2, 3)");
same(exports.powi(-2, 4), 16, "powi(-2, 4)");
for (const x of [0, -0, 2, Infinity, -Infinity, NaN]) same(exports.powi(x, 0), 1, "powi(" + x + ", 0)");
same(exports.powi(NaN, 1), NaN, "powi(NaN, 1)");
same(exports.powi(0, -1), Infinity, "powi(0, -1)");
same(exports.powi(-0, -1), -Infinity, "powi(-0, -1)");
same(exports.powi(-0, -2), Infinity, "powi(-0, -2)");
same(exports.powi(-0, 3), -0, "powi(-0, 3)");
same(exports.powi(-Infinity, 3), -Infinity, "powi(-inf, 3)");
same(exports.powi(Infinity, -3), 0, "powi(inf, -3)");
same(exports.powi(2, -2147483648), 0, "powi(2, lowest)");
same(exports.powi(0.5, -2147483648), Infinity, "powi(0.5, lowest)");
same(exports.powi(-1, -2147483648), 1, "powi(-1, lowest)");
same(exports.powi(-1, 2147483647), -1, "powi(-1, highest)");
same(exports.powi(2, 1024), Infinity, "powi overflow");
same(exports.powi(2, -1074), 5e-324, "powi smallest");
assert.ok(Math.abs(exports.powi(1.0000001, 2147483647) / Math.pow(1.0000001, 2147483647) - 1) < 1e-9);
```
