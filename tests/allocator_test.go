package tests

import (
	"testing"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

const allocatorProgram = `
import allocator "allocator.bokki";
import heap "heap.bokki";
export u8* allocate(u32 byteCount) { return allocator.allocate(byteCount); }
export u8* allocateZeroed(u32 byteCount) { return allocator.allocateZeroed(byteCount); }
export u8* allocateArray(u32 count, u32 elementBytes) { return allocator.allocateArray(count, elementBytes); }
export u8* allocateAligned(u32 byteCount, u32 alignment) { return allocator.allocateAligned(byteCount, alignment); }
export void release(u8* block) { allocator.release(block); }
export u8* resize(u8* block, u32 byteCount) { return allocator.resize(block, byteCount); }
export u32 usableSize(u8* block) { return allocator.usableSize(block); }
export u32 bytesInUse() { return allocator.bytesInUse(); }
export u32 bytesReserved() { return allocator.bytesReserved(); }
export i32 check() { return allocator.check(); }
export u8* heapAllocate(u32 byteCount, u32 alignment) { return heap.allocate(byteCount, alignment); }
export void heapReset() { heap.reset(); }
export u8* heapStart() { return memory.heap(); }
export u32 pages() { return memory.size(); }
`

// allocatorModel is JavaScript that drives the allocator with a model beside it: which blocks
// are in use, where, and what was written into them. Every block is at a multiple of 16, lies
// inside the heap, overlaps no other block in use, and keeps its bytes until it is released.
const allocatorModel = `
const heapStart = exports.heapStart() >>> 0;
const bytesOf = () => new Uint8Array(exports.memory.buffer);
let cells = new Uint8Array(1 << 16);
const live = [];
let liveBytes = 0;
let peakLiveBytes = 0;
const markCells = (address, byteCount, value) => {
  const firstCell = address >>> 4;
  const lastCell = (address + Math.max(byteCount, 1) - 1) >>> 4;
  if (lastCell >= cells.length) { const larger = new Uint8Array(Math.max(cells.length * 2, lastCell + 1)); larger.set(cells); cells = larger; }
  for (let cell = firstCell; cell <= lastCell; cell += 1) {
    if (value === 1 && cells[cell] !== 0) assert.fail('block ' + address + ' of ' + byteCount + ' bytes overlaps a block in use at ' + cell * 16);
    cells[cell] = value;
  }
};
const fillBlock = (block, from) => {
  const bytes = bytesOf();
  for (let offset = from; offset < block.byteCount; offset += 1) bytes[block.address + offset] = (block.mark + offset * 7) & 255;
};
const verifyBlock = (block, count) => {
  const bytes = bytesOf();
  for (let offset = 0; offset < count; offset += 1) {
    if (bytes[block.address + offset] !== ((block.mark + offset * 7) & 255)) assert.fail('block ' + block.address + ' of ' + block.byteCount + ' bytes was overwritten at offset ' + offset);
  }
};
const adopt = (address, byteCount, mark, from) => {
  assert.notStrictEqual(address, 0, 'an allocation of ' + byteCount + ' bytes failed');
  assert.strictEqual(address % 16, 0, 'block ' + address + ' is not at a multiple of 16');
  assert.ok(address >= heapStart && address + byteCount <= exports.memory.buffer.byteLength, 'block ' + address + ' lies outside the heap');
  const usable = exports.usableSize(address) >>> 0;
  assert.ok(usable >= byteCount && usable <= byteCount + 28 + (byteCount >>> 0 < 12 ? 12 : 0), 'usable size ' + usable + ' for ' + byteCount + ' bytes');
  markCells(address, byteCount, 1);
  const block = { address, byteCount, mark };
  fillBlock(block, from);
  liveBytes += byteCount;
  if (liveBytes > peakLiveBytes) peakLiveBytes = liveBytes;
  return block;
};
const forget = (block) => { markCells(block.address, block.byteCount, 0); liveBytes -= block.byteCount; };
const randomSize = () => {
  const kind = below(1000);
  if (kind < 20) return 0;
  if (kind < 600) return 1 + below(128);
  if (kind < 900) return 1 + below(1024);
  if (kind < 990) return 1 + below(16384);
  return 1 + below(300000);
};
const removeRandom = () => { const index = below(live.length); const block = live[index]; live[index] = live[live.length - 1]; live.pop(); return block; };
const counts = { allocate: 0, release: 0, resize: 0, moved: 0, zeroed: 0, aligned: 0 };
const operate = (targetBlocks) => {
  const kind = below(100);
  const wantsMore = live.length < targetBlocks ? 60 : 40;
  if (live.length === 0 || kind < wantsMore) {
    const byteCount = randomSize();
    const variant = below(20);
    let address = 0;
    if (variant === 0) {
      address = exports.allocateZeroed(byteCount) >>> 0;
      const bytes = bytesOf();
      for (let offset = 0; offset < byteCount; offset += 1) if (bytes[address + offset] !== 0) assert.fail('a zeroed block has a byte that is not 0 at offset ' + offset);
      counts.zeroed += 1;
    } else if (variant === 1) {
      const alignment = 1 << below(13);
      address = exports.allocateAligned(byteCount, alignment) >>> 0;
      assert.strictEqual(address % alignment, 0, 'block ' + address + ' is not aligned to ' + alignment);
      counts.aligned += 1;
    } else {
      address = exports.allocate(byteCount) >>> 0;
      counts.allocate += 1;
    }
    live.push(adopt(address, byteCount, 1 + below(255), 0));
  } else if (kind < 85) {
    const block = removeRandom();
    verifyBlock(block, block.byteCount);
    forget(block);
    exports.release(block.address);
    counts.release += 1;
  } else {
    const block = removeRandom();
    const byteCount = below(4) === 0 ? randomSize() : Math.max(0, block.byteCount + below(200) - 100);
    verifyBlock(block, block.byteCount);
    forget(block);
    const address = exports.resize(block.address, byteCount) >>> 0;
    const kept = Math.min(block.byteCount, byteCount);
    const resized = adopt(address, byteCount, block.mark, kept);
    verifyBlock(resized, byteCount);
    if (byteCount <= block.byteCount) assert.strictEqual(address, block.address, 'a block that shrinks stays where it is');
    if (address !== block.address) counts.moved += 1;
    live.push(resized);
    counts.resize += 1;
  }
};
const verifyAll = () => {
  for (const block of live) verifyBlock(block, block.byteCount);
  assert.strictEqual(exports.check(), 1, 'the allocator is consistent');
  assert.ok(exports.bytesInUse() >>> 0 >= liveBytes, 'bytes in use cover the live bytes');
  assert.ok(exports.bytesInUse() >>> 0 <= exports.bytesReserved() >>> 0);
};
// Warm up to about 3000 live blocks, then keep that number for a long time.
for (let step = 0; step < 60000; step += 1) { operate(3000); if (step % 5000 === 0) verifyAll(); }
verifyAll();
const reservedAfterWarmUp = exports.bytesReserved() >>> 0;
const peakAfterWarmUp = peakLiveBytes;
for (let step = 0; step < 340000; step += 1) { operate(3000); if (step % 20000 === 0) verifyAll(); }
verifyAll();
const reserved = exports.bytesReserved() >>> 0;
console.log('operations ' + JSON.stringify(counts) + ', live blocks ' + live.length);
console.log('peak live bytes ' + peakLiveBytes + ', reserved ' + reserved + ' (' + (reserved / peakLiveBytes).toFixed(3) + ' of the peak), after warm-up ' + reservedAfterWarmUp + ' at peak ' + peakAfterWarmUp + ', in use now ' + (exports.bytesInUse() >>> 0) + ' for ' + liveBytes + ' live');
assert.ok(reserved <= 1.9 * peakLiveBytes, 'reserved ' + reserved + ' bytes for a peak of ' + peakLiveBytes + ' live bytes');
assert.ok(reserved <= 1.45 * reservedAfterWarmUp, 'the memory keeps growing: ' + reservedAfterWarmUp + ' -> ' + reserved);
while (live.length > 0) { const block = live.pop(); verifyBlock(block, block.byteCount); forget(block); exports.release(block.address); }
assert.strictEqual(exports.bytesInUse(), 0);
assert.strictEqual(exports.check(), 1);
const everything = exports.allocate(reserved - 20) >>> 0;
assert.notStrictEqual(everything, 0, 'after releasing everything one block of the whole size fits');
assert.strictEqual(exports.bytesReserved() >>> 0, reserved, 'without taking more memory');
`

// Four hundred thousand allocate, allocateZeroed, allocateAligned, release and resize calls of
// pseudo-random sizes from 0 to 300000 bytes around three thousand blocks in use, with check()
// and a look at every byte of every block from time to time. The memory taken stays within a
// bound of the most bytes that were in use at once, and after releasing everything one block of
// the whole size fits.
func TestAllocatorRandomOperations(test *testing.T) {
	test.Parallel()
	runProgram(test, allocatorProgram, sampling+allocatorModel)
}

const allocatorSteadyLoad = `
// A steady load: 5000 blocks of 1 to 2048 bytes, one released and one allocated at a time.
{
  const slots = [];
  let held = 0;
  let peak = 0;
  const replace = (slot) => {
    if (slots[slot] !== undefined) { exports.release(slots[slot][0]); held -= slots[slot][1]; }
    const byteCount = 1 + below(2048);
    const address = exports.allocate(byteCount) >>> 0;
    assert.notStrictEqual(address, 0);
    slots[slot] = [address, byteCount];
    held += byteCount;
    if (held > peak) peak = held;
  };
  for (let slot = 0; slot < 5000; slot += 1) replace(slot);
  for (let round = 0; round < 50000; round += 1) replace(below(5000));
  const early = exports.bytesReserved() >>> 0;
  for (let round = 0; round < 450000; round += 1) replace(below(5000));
  const late = exports.bytesReserved() >>> 0;
  assert.strictEqual(exports.check(), 1);
  console.log('steady load: peak ' + peak + ' live bytes, reserved ' + early + ' after 50000 replacements and ' + late + ' after 500000 (' + (late / peak).toFixed(3) + ' of the peak)');
  assert.ok(late <= 1.1 * early, 'the memory does not keep growing under a steady load: ' + early + ' -> ' + late);
  assert.ok(late <= 1.45 * peak, 'reserved ' + late + ' bytes for a peak of ' + peak);
}
`

// Under a load that stays the same the allocator stops taking memory.
func TestAllocatorSteadyLoad(test *testing.T) {
	test.Parallel()
	runProgram(test, allocatorProgram, sampling+allocatorSteadyLoad)
}

const allocatorRules = `
const bytesOf = () => new Uint8Array(exports.memory.buffer);
const allocate = (byteCount) => exports.allocate(byteCount) >>> 0;
const inUse = () => exports.bytesInUse() >>> 0;
const reserved = () => exports.bytesReserved() >>> 0;
const consistent = (message) => assert.strictEqual(exports.check(), 1, message);
const traps = (action, message) => assert.throws(action, WebAssembly.RuntimeError, message);

// Sizes: a block is the request plus 4 bytes rounded up to a multiple of 16.
assert.strictEqual(inUse(), 0);
assert.strictEqual(reserved(), 0, 'nothing is taken before the first request');
assert.strictEqual(exports.usableSize(0), 0);
exports.release(0);
for (const [byteCount, usable] of [[0, 12], [1, 12], [12, 12], [13, 28], [28, 28], [29, 44], [100, 108], [4096, 4108]]) {
  const before = inUse();
  const address = allocate(byteCount);
  assert.strictEqual(exports.usableSize(address) >>> 0, usable, 'usable size for ' + byteCount);
  assert.strictEqual(inUse() - before, usable + 4);
  exports.release(address);
  assert.strictEqual(inUse(), before);
}
assert.strictEqual(reserved(), exports.memory.buffer.byteLength - (exports.heapStart() >>> 0), 'the first region is the rest of the memory that exists');
const empty = allocate(0);
const alsoEmpty = allocate(0);
assert.notStrictEqual(empty, 0);
assert.notStrictEqual(empty, alsoEmpty, 'two requests for 0 bytes give two blocks');
exports.release(empty);
exports.release(alsoEmpty);

// A released block is used again, and neighbours are joined.
const first = allocate(100);
const second = allocate(100);
const third = allocate(100);
const guard = allocate(100);
assert.strictEqual(second - first, 112);
exports.release(second);
assert.strictEqual(allocate(100), second, 'the hole is filled again');
exports.release(first);
exports.release(third);
exports.release(second);
assert.strictEqual(allocate(330), first, 'three neighbours that were released in any order are one block');
exports.release(first);
exports.release(guard);
assert.strictEqual(inUse(), 0);
consistent('after the first rounds');

// Coalescing: many blocks, all released in a scattered order, leave one free block as large
// as everything that was taken.
{
  const blocks = [];
  for (let index = 0; index < 20000; index += 1) blocks.push(allocate(1 + below(700)));
  const taken = reserved();
  const pages = exports.pages();
  for (let index = blocks.length - 1; index > 0; index -= 1) { const other = below(index + 1); const held = blocks[index]; blocks[index] = blocks[other]; blocks[other] = held; }
  for (const block of blocks) exports.release(block);
  assert.strictEqual(inUse(), 0);
  consistent('after releasing everything');
  const whole = allocate(taken - 20);
  assert.notStrictEqual(whole, 0, 'one block of the size of everything fits');
  assert.strictEqual(exports.pages(), pages, 'and the memory did not grow for it');
  assert.strictEqual(reserved(), taken);
  assert.strictEqual(inUse(), taken - 16);
  new Uint8Array(exports.memory.buffer, whole, taken - 20).fill(0xA5);
  exports.release(whole);
  consistent('after the whole block');
  console.log('coalescing: 20000 blocks in ' + taken + ' bytes became one block again');
}

// resize.
{
  const fill = (address, byteCount, mark) => { const bytes = bytesOf(); for (let offset = 0; offset < byteCount; offset += 1) bytes[address + offset] = (mark + offset) & 255; };
  const holds = (address, byteCount, mark) => { const bytes = bytesOf(); for (let offset = 0; offset < byteCount; offset += 1) if (bytes[address + offset] !== ((mark + offset) & 255)) return false; return true; };
  const fresh = exports.resize(0, 500) >>> 0;
  assert.notStrictEqual(fresh, 0, 'resize of null allocates');
  assert.strictEqual(exports.usableSize(fresh) >>> 0, 508);
  fill(fresh, 500, 3);
  const wall = allocate(64);
  assert.strictEqual(exports.resize(fresh, 200) >>> 0, fresh, 'a block shrinks where it is');
  assert.strictEqual(exports.usableSize(fresh) >>> 0, 204);
  assert.ok(holds(fresh, 200, 3));
  assert.strictEqual(exports.resize(fresh, 204) >>> 0, fresh);
  assert.strictEqual(exports.resize(fresh, 500) >>> 0, fresh, 'it grows where it is when the bytes after it are free');
  assert.ok(holds(fresh, 200, 3));
  assert.strictEqual(exports.resize(fresh, 508) >>> 0, fresh);
  const moved = exports.resize(fresh, 509) >>> 0;
  assert.notStrictEqual(moved, fresh, 'it moves when a block in use follows');
  assert.notStrictEqual(moved, 0);
  assert.ok(holds(moved, 200, 3), 'and takes its bytes along');
  assert.strictEqual(allocate(500), fresh, 'the old place is free again');
  assert.strictEqual(exports.resize(moved, 0) >>> 0, moved, 'a resize to 0 bytes keeps the block');
  assert.strictEqual(exports.usableSize(moved) >>> 0, 12);
  const before = inUse();
  assert.strictEqual(exports.resize(moved, 0xF0000001), 0, 'a size beyond the largest gives null');
  assert.strictEqual(exports.resize(moved, 0xFFFFFFFF), 0);
  assert.strictEqual(inUse(), before, 'and the block is still in use');
  exports.release(moved);
  exports.release(fresh);
  exports.release(wall);
  // Growing step by step, as a growing array does, keeps the contents.
  let array = allocate(8);
  fill(array, 8, 9);
  let capacity = 8;
  while (capacity < 3000000) {
    const larger = Math.floor(capacity * 1.5) + 1;
    array = exports.resize(array, larger) >>> 0;
    assert.notStrictEqual(array, 0);
    assert.ok(holds(array, capacity, 9), 'the array of ' + capacity + ' bytes kept its contents');
    fill(array, larger, 9);
    capacity = larger;
  }
  exports.release(array);
  assert.strictEqual(inUse(), 0);
  consistent('after resizing');
}

// Zeroed blocks are zero also when the memory was used before.
{
  const dirty = [];
  for (let index = 0; index < 200; index += 1) { const byteCount = 1 + below(3000); const address = allocate(byteCount); new Uint8Array(exports.memory.buffer, address, exports.usableSize(address) >>> 0).fill(0xFF); dirty.push(address); }
  for (const address of dirty) exports.release(address);
  const kept = [];
  for (let index = 0; index < 400; index += 1) {
    const byteCount = 1 + below(3000);
    const address = (index % 2 === 0 ? exports.allocateZeroed(byteCount) : exports.allocateArray(byteCount, 1)) >>> 0;
    const bytes = new Uint8Array(exports.memory.buffer, address, byteCount);
    assert.ok(bytes.every((value) => value === 0), 'a zeroed block of ' + byteCount + ' bytes is zero');
    bytes.fill(0xFF);
    if (index % 3 !== 0) exports.release(address); else kept.push(address);
  }
  for (const address of kept) exports.release(address);
  const table = exports.allocateArray(1000, 12) >>> 0;
  assert.ok((exports.usableSize(table) >>> 0) >= 12000);
  exports.release(table);
  assert.strictEqual(exports.allocateArray(0x10000, 0x10000), 0, 'a product that does not fit gives null');
  assert.strictEqual(exports.allocateArray(0xFFFFFFFF, 0xFFFFFFFF), 0);
  assert.strictEqual(exports.allocateArray(0x40000001, 4), 0);
  const none = exports.allocateArray(0, 100) >>> 0;
  assert.notStrictEqual(none, 0);
  exports.release(none);
  consistent('after zeroed blocks');
}

// Aligned blocks.
{
  const aligned = [];
  for (let round = 0; round < 3000; round += 1) {
    const alignment = 2 ** below(17);
    const byteCount = below(5000);
    const address = exports.allocateAligned(byteCount, alignment) >>> 0;
    assert.notStrictEqual(address, 0);
    assert.strictEqual(address % Math.max(alignment, 16), 0, 'alignment ' + alignment);
    assert.ok((exports.usableSize(address) >>> 0) >= byteCount);
    new Uint8Array(exports.memory.buffer, address, byteCount).fill(round & 255);
    aligned.push([address, byteCount, round & 255]);
    if (below(3) === 0) { const [old, oldCount, mark] = aligned.splice(below(aligned.length), 1)[0]; assert.ok(new Uint8Array(exports.memory.buffer, old, oldCount).every((value) => value === mark)); exports.release(old); }
  }
  consistent('with aligned blocks');
  for (const [address, byteCount, mark] of aligned) { assert.ok(new Uint8Array(exports.memory.buffer, address, byteCount).every((value) => value === mark)); exports.release(address); }
  for (const alignment of [0, 3, 24, 48, 0xFFFFFFFF]) assert.strictEqual(exports.allocateAligned(8, alignment), 0, 'alignment ' + alignment + ' is not a power of two');
  assert.strictEqual(exports.allocateAligned(0xF0000000, 32), 0);
  consistent('after aligned blocks');
}

// Wrong addresses trap instead of damaging the lists.
{
  const block = allocate(40);
  const neighbour = allocate(40);
  traps(() => exports.release(block + 8), 'an address inside a block');
  traps(() => exports.release(block + 1), 'an address that is not a multiple of 16');
  traps(() => exports.release(16), 'an address below the regions');
  traps(() => exports.release(exports.memory.buffer.byteLength), 'an address above the regions');
  traps(() => exports.release(0xFFFFFFF0), 'the last address');
  traps(() => exports.resize(block + 16, 10), 'resize of an address inside a block');
  exports.release(block);
  traps(() => exports.release(block), 'a block released twice');
  traps(() => exports.resize(block, 10), 'resize of a released block');
  exports.release(neighbour);
  traps(() => exports.release(neighbour), 'a block released twice after it was joined with its neighbour');
  traps(() => exports.release(block), 'the same for the first one');
  const victim = allocate(40);
  const other = allocate(40);
  new Uint32Array(exports.memory.buffer, victim - 4, 1)[0] = 0x55;
  traps(() => exports.release(victim), 'a header that was written over');
  assert.strictEqual(exports.check(), 0, 'check sees the damaged header');
  new Uint32Array(exports.memory.buffer, victim - 4, 1)[0] = 48;
  consistent('after the header was repaired');
  exports.release(victim);
  exports.release(other);
  assert.strictEqual(inUse(), 0);
  consistent('at the end');
}
`

// What every function promises: sizes, reuse, joining of neighbours, resize where the block is
// and by moving, zeroed blocks in memory that was used before, alignment, and traps for
// addresses that are not blocks in use.
func TestAllocatorRules(test *testing.T) {
	test.Parallel()
	runProgram(test, allocatorProgram, sampling+allocatorRules)
}

const allocatorExhaustion = `
const limitBytes = 64 * 65536;
const allocate = (byteCount) => exports.allocate(byteCount) >>> 0;
const consistent = (message) => assert.strictEqual(exports.check(), 1, message);
for (const byteCount of [limitBytes, 0x7FFFFFFF, 0xF0000000, 0xF0000001, 0xFFFFFFFF]) assert.strictEqual(exports.allocate(byteCount), 0, 'a request for ' + byteCount + ' bytes gives null');
assert.strictEqual(exports.allocateAligned(8, 0x80000000), 0);
assert.strictEqual(exports.allocateZeroed(limitBytes), 0);
assert.strictEqual(exports.allocateArray(limitBytes, 2), 0);
assert.strictEqual(exports.bytesInUse(), 0);
consistent('after requests that cannot be met');
// Fill the memory with blocks of many sizes until nothing fits.
const blocks = [];
let failures = 0;
while (failures < 2000) {
  const byteCount = 1 + below(failures < 1000 ? 60000 : 200);
  const address = allocate(byteCount);
  if (address === 0) { failures += 1; continue; }
  new Uint8Array(exports.memory.buffer, address, byteCount).fill(blocks.length & 255);
  blocks.push([address, byteCount]);
}
assert.strictEqual(exports.pages(), 64, 'the memory grew to its limit');
const reservedWhenFull = exports.bytesReserved() >>> 0;
const heapBytes = limitBytes - (exports.heapStart() >>> 0);
assert.strictEqual(reservedWhenFull, heapBytes, 'every byte above the start of the heap belongs to the allocator');
assert.ok((exports.bytesInUse() >>> 0) > 0.995 * heapBytes, 'the memory is full: ' + exports.bytesInUse() + ' of ' + heapBytes);
consistent('with a full memory');
const [lastAddress, lastCount] = blocks[blocks.length - 1];
assert.strictEqual(exports.resize(lastAddress, 100000), 0, 'a block cannot grow in a full memory');
assert.ok(new Uint8Array(exports.memory.buffer, lastAddress, lastCount).every((value) => value === ((blocks.length - 1) & 255)), 'and keeps its bytes when it cannot');
// The allocator keeps working: release every other block, verify the rest, fill again.
let released = 0;
for (let index = 0; index < blocks.length; index += 2) { exports.release(blocks[index][0]); released += blocks[index][1]; blocks[index] = null; }
consistent('after releasing half');
let refilled = 0;
failures = 0;
const refills = [];
while (failures < 500) {
  const byteCount = 1 + below(failures < 250 ? 20000 : 100);
  const address = allocate(byteCount);
  if (address === 0) { failures += 1; continue; }
  new Uint8Array(exports.memory.buffer, address, byteCount).fill(0xEE);
  refills.push(address);
  refilled += byteCount;
}
for (let index = 1; index < blocks.length; index += 2) {
  const [address, byteCount] = blocks[index];
  assert.ok(new Uint8Array(exports.memory.buffer, address, byteCount).every((value) => value === (index & 255)), 'block ' + index + ' kept its bytes');
  exports.release(address);
}
for (const address of refills) exports.release(address);
assert.strictEqual(exports.bytesInUse(), 0);
assert.strictEqual(exports.bytesReserved() >>> 0, reservedWhenFull);
consistent('after releasing everything');
const whole = allocate(heapBytes - 20);
assert.notStrictEqual(whole, 0, 'the whole memory is one free block again');
exports.release(whole);
console.log('limit of 64 pages: ' + blocks.length + ' blocks filled ' + heapBytes + ' bytes; after releasing ' + released + ' bytes in every other block, ' + refilled + ' bytes fitted again');
`

// With a memory limit of 64 pages: requests that cannot be met give null and take nothing, the
// memory can be filled to the last block, and after that the allocator works as before.
func TestAllocatorExhaustion(test *testing.T) {
	test.Parallel()
	options := cupbokki.DefaultOptions()
	options.MemoryLimit = 64
	module := compileProgram(test, allocatorProgram, options)
	output := verify.Module(test, module, "", sampling+allocatorExhaustion)
	test.Log("\n" + output)
}

const allocatorHeapFirst = `
// heap.bokki and allocator.bokki in one program: both take their memory from pages.bokki.
const heapStart = exports.heapStart() >>> 0;
const ranges = [];
const claim = (address, byteCount, owner) => {
  assert.notStrictEqual(address, 0, owner + ' gave null for ' + byteCount + ' bytes');
  for (const [start, end, other] of ranges) assert.ok(address + byteCount <= start || address >= end, owner + ' block ' + address + ' overlaps ' + other + ' block ' + start);
  ranges.push([address, address + byteCount, owner]);
  new Uint8Array(exports.memory.buffer, address, byteCount).fill(ranges.length & 255);
};
const firstFrame = exports.heapAllocate(1000, 16) >>> 0;
assert.strictEqual(firstFrame, heapStart, 'the heap starts at the first address when it is first');
claim(firstFrame, 1000, 'heap');
claim(exports.heapAllocate(50000, 8) >>> 0, 50000, 'heap');
const block = exports.allocate(5000) >>> 0;
claim(block, 5000, 'allocator');
assert.ok(block > firstFrame + 51000, 'the region of the allocator lies above the run of the heap');
// The run of the heap cannot grow any more, but what it holds is handed out as before.
assert.strictEqual(exports.heapAllocate(100000, 1), 0, 'the heap cannot grow past the region above it');
exports.heapReset();
ranges.length = 0;
claim(block, 5000, 'allocator');
claim(exports.heapAllocate(51000, 1) >>> 0, 51000, 'heap');
assert.strictEqual(exports.heapAllocate(1, 1), 0, 'the heap is full at the size it had');
// The allocator grows on, in one region as long as nobody takes memory in between.
for (let round = 0; round < 300; round += 1) claim(exports.allocate(1 + below(40000)) >>> 0, 1, 'allocator');
assert.strictEqual(exports.check(), 1);
for (let index = 0; index < ranges.length; index += 1) { const [start, end] = ranges[index]; assert.ok(new Uint8Array(exports.memory.buffer, start, end - start).every((value) => value === ((index + 1) & 255)), 'block ' + start + ' kept its bytes'); }
console.log('heap run ' + heapStart + ' to ' + (heapStart + 51000) + ', allocator region from ' + (block - 16) + ', ' + (exports.bytesReserved() >>> 0) + ' bytes');
`

const allocatorHeapBetween = `
// The other order: the allocator first, then the heap above it, then the allocator again, which
// has to start a second region above the run of the heap.
const first = exports.allocate(1000) >>> 0;
assert.strictEqual(first, (exports.heapStart() >>> 0) + 16);
const reservedAtFirst = exports.bytesReserved() >>> 0;
const frame = exports.heapAllocate(100000, 16) >>> 0;
assert.ok(frame >= first + reservedAtFirst - 16, 'the run of the heap starts above the first region');
const large = exports.allocate(200000) >>> 0;
assert.ok(large > frame + 100000, 'the second region lies above the run of the heap');
new Uint8Array(exports.memory.buffer, frame, 100000).fill(0x11);
new Uint8Array(exports.memory.buffer, large, 200000).fill(0x22);
assert.strictEqual(exports.check(), 1, 'two regions that are apart');
const blocks = [first, large];
for (let round = 0; round < 20000; round += 1) {
  if (blocks.length > 200 || (blocks.length > 0 && below(3) === 0)) exports.release(blocks.splice(below(blocks.length), 1)[0]);
  else { const byteCount = 1 + below(30000); const address = exports.allocate(byteCount) >>> 0; assert.notStrictEqual(address, 0); assert.ok(address + byteCount <= frame || address >= frame + 100000, 'a block overlaps the run of the heap'); new Uint8Array(exports.memory.buffer, address, byteCount).fill(0x33); blocks.push(address); }
}
assert.ok(new Uint8Array(exports.memory.buffer, frame, 100000).every((value) => value === 0x11), 'the run of the heap kept its bytes');
for (const address of blocks) exports.release(address);
assert.strictEqual(exports.bytesInUse(), 0);
assert.strictEqual(exports.check(), 1);
// The heap is on top no longer, so it cannot grow; the allocator can.
assert.strictEqual(exports.heapAllocate(1, 1), 0);
exports.heapReset();
assert.strictEqual(exports.heapAllocate(100000, 16) >>> 0, frame);
console.log('regions apart: first region of ' + reservedAtFirst + ' bytes, heap run at ' + frame + ', reserved in the end ' + (exports.bytesReserved() >>> 0));
`

// heap.bokki and allocator.bokki in one program never hand out the same byte, whichever comes
// first, and the allocator works with regions that the run of the heap keeps apart.
func TestAllocatorTogetherWithHeap(test *testing.T) {
	test.Parallel()
	runProgram(test, allocatorProgram, sampling+allocatorHeapFirst)
	runProgram(test, allocatorProgram, sampling+allocatorHeapBetween)
}

const allocatorSpeedProgram = `
import allocator "allocator.bokki";
import heap "heap.bokki";
u8*[4096] slots;
u32 state = 12345;
u32 next() { state = state * 1664525 + 1013904223; return state >> 8; }
export u32 pairs(u32 rounds, u32 byteCount) {
    u32 sum = 0;
    while (rounds > 0) { u8* block = allocator.allocate(byteCount); sum += cast(u32, block); allocator.release(block); rounds -= 1; }
    return sum;
}
export u32 churn(u32 rounds, u32 mostBytes) {
    u32 sum = 0;
    while (rounds > 0) {
        u32 slot = next() & 4095;
        if (slots[slot] != null) { allocator.release(slots[slot]); slots[slot] = null; }
        else { slots[slot] = allocator.allocate(1 + next() % mostBytes); sum += cast(u32, slots[slot]); }
        rounds -= 1;
    }
    return sum;
}
export u32 churnOnly(u32 rounds, u32 mostBytes) {
    u32 sum = 0;
    while (rounds > 0) {
        u32 slot = next() & 4095;
        if (slots[slot] != null) { slots[slot] = null; }
        else { slots[slot] = cast(u8*, 1 + next() % mostBytes); sum += cast(u32, slots[slot]); }
        rounds -= 1;
    }
    return sum;
}
export u32 bump(u32 rounds, u32 byteCount) {
    u32 sum = 0;
    while (rounds > 0) {
        if ((rounds & 1023) == 0) { heap.reset(); }
        sum += cast(u32, heap.allocate(byteCount, 16));
        rounds -= 1;
    }
    return sum;
}
`

const allocatorSpeedScript = `
const time = (label, rounds, action) => {
  action(rounds / 10);
  let best = Infinity;
  for (let attempt = 0; attempt < 3; attempt += 1) { const started = process.hrtime.bigint(); action(rounds); const elapsed = Number(process.hrtime.bigint() - started) / rounds; if (elapsed < best) best = elapsed; }
  console.log(label.padEnd(66) + best.toFixed(1).padStart(7) + ' ns');
  return best;
};
const pair = time('allocator: allocate and release 64 bytes (one pair)', 1e6, (rounds) => exports.pairs(rounds, 64));
const call = time('allocator: 4096 slots, 1 to 512 bytes, allocate or release (a call)', 2e6, (rounds) => exports.churn(rounds, 512));
const step = time('the same loop without the allocator (a step)', 2e6, (rounds) => exports.churnOnly(rounds, 512));
const bump = time('heap: allocate 64 bytes, reset every 1024 (a call)', 2e6, (rounds) => exports.bump(rounds, 64));
assert.ok(pair > 0 && call > 0 && step > 0 && bump > 0);
`

// Nanoseconds per call in Node.js, for the log: the allocator against the bump allocator.
func TestAllocatorSpeed(test *testing.T) {
	runProgram(test, allocatorSpeedProgram, allocatorSpeedScript)
}
