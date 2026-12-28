package tests

import (
	"testing"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

const heapProgram = `
import heap "heap.bokki";
export u8* allocate(u32 byteCount, u32 alignment) { return heap.allocate(byteCount, alignment); }
export void reset() { heap.reset(); }
export u8* heapStart() { return memory.heap(); }
export u32 pages() { return memory.size(); }
`

// Thousands of allocations of pseudo-random sizes and alignments: every block is aligned, lies
// inside the memory, starts at or after the end of the block before it, and keeps the bytes
// written into it; reset makes the allocator start again at the first heap address.
func TestHeapRandomAllocations(test *testing.T) {
	test.Parallel()
	runProgram(test, heapProgram, sampling+`
const heapStart = exports.heapStart() >>> 0;
assert.strictEqual(heapStart % 16, 0);
const initialPages = exports.pages();
const alignments = [1, 2, 4, 8, 16, 16, 16, 32, 64, 4096];
let blocks = [];
let end = heapStart;
let resets = 0;
let allocations = 0;
const verifyBlocks = () => {
  const bytes = new Uint8Array(exports.memory.buffer);
  for (const block of blocks) {
    for (let offset = 0; offset < block.byteCount; offset += 1) {
      if (bytes[block.address + offset] !== block.mark) assert.fail('block ' + block.address + ' was overwritten at offset ' + offset);
    }
  }
};
for (let step = 0; step < 6000; step += 1) {
  if (below(700) === 0) {
    verifyBlocks();
    exports.reset();
    blocks = [];
    end = heapStart;
    resets += 1;
  }
  const alignment = alignments[below(alignments.length)];
  const kind = below(100);
  const byteCount = kind === 0 ? 100000 + below(200000) : kind < 10 ? 0 : 1 + below(kind < 60 ? 64 : 5000);
  const address = exports.allocate(byteCount, alignment) >>> 0;
  allocations += 1;
  assert.notStrictEqual(address, 0, 'allocation ' + step + ' failed');
  assert.strictEqual(address % alignment, 0, 'block ' + address + ' is not aligned to ' + alignment);
  assert.ok(address >= end, 'block ' + address + ' starts before the end ' + end + ' of the block before it');
  assert.ok(address - end < alignment, 'block ' + address + ' leaves more than the alignment needs after ' + end);
  assert.ok(address + byteCount <= exports.memory.buffer.byteLength, 'block ' + address + ' ends outside the memory');
  const mark = 1 + below(255);
  new Uint8Array(exports.memory.buffer, address, byteCount).fill(mark);
  blocks.push({ address, byteCount, mark });
  end = address + byteCount;
}
verifyBlocks();
assert.ok(resets >= 3, 'the sequence resets several times');
assert.ok(exports.pages() > initialPages, 'the allocator grew the memory');
exports.reset();
assert.strictEqual(exports.allocate(1, 1) >>> 0, heapStart, 'after reset the first block is at the start of the heap again');
assert.strictEqual(exports.allocate(1, 16) >>> 0, heapStart + 16);
console.log('allocations ' + allocations + ', resets ' + resets + ', pages ' + initialPages + ' -> ' + exports.pages());
`)
}

func TestHeapRefusesWhatItCannotGive(test *testing.T) {
	test.Parallel()
	options := cupbokki.DefaultOptions()
	options.MemoryLimit = 8
	module := compileProgram(test, heapProgram, options)
	verify.Module(test, module, "", `
const heapStart = exports.heapStart() >>> 0;
for (const alignment of [0, 3, 6, 24, 0xFFFFFFFF]) {
  assert.strictEqual(exports.allocate(8, alignment), 0, 'alignment ' + alignment + ' is not a power of two');
}
assert.strictEqual(exports.allocate(0, 1) >>> 0, heapStart, 'a block of no bytes has an address');
assert.strictEqual(exports.allocate(0, 1) >>> 0, heapStart, 'and takes nothing');
const first = exports.allocate(100, 16) >>> 0;
assert.strictEqual(first, heapStart);
const pagesBefore = exports.pages();
assert.strictEqual(exports.allocate(8 * 65536, 1), 0, 'more than the memory limit gives null');
assert.strictEqual(exports.allocate(0xFFFFFFF0, 16), 0, 'a block that would end beyond the address space gives null');
assert.strictEqual(exports.allocate(0x80000000, 0x80000000), 0);
assert.strictEqual(exports.pages(), pagesBefore, 'a refused allocation does not grow the memory');
assert.strictEqual(exports.allocate(4, 4) >>> 0, heapStart + 100, 'a refused allocation takes nothing');
const remaining = 8 * 65536 - (heapStart + 104);
const last = exports.allocate(remaining, 1) >>> 0;
assert.strictEqual(last, heapStart + 104, 'the rest of the memory up to the limit can be allocated');
assert.strictEqual(exports.pages(), 8);
new Uint8Array(exports.memory.buffer, last, remaining).fill(7);
assert.strictEqual(exports.allocate(1, 1), 0, 'the heap is full');
assert.strictEqual(exports.allocate(0, 1) >>> 0, 8 * 65536, 'a block of no bytes still fits at the very end');
exports.reset();
assert.strictEqual(exports.allocate(16, 16) >>> 0, heapStart);
`)
}

// The statements the design prints for heap.bokki, with the real module.
func TestHeapDesignExample(test *testing.T) {
	test.Parallel()
	runProgram(test, `
import heap "heap.bokki";
struct Particle { f32[4] position; f32 mass; u8 kind; }
export Particle* create(f32 mass) {
    Particle* p = cast(Particle*,
        heap.allocate(size(Particle), 16));
    if (p == null) { return null; }
    p.mass = mass;
    return p;
}
export void release() {
    heap.reset();     // 전부 되돌린다
}
`, `
const first = exports.create(2.5);
assert.strictEqual(first % 16, 0);
assert.strictEqual(new DataView(exports.memory.buffer).getFloat32(first + 16, true), 2.5);
assert.strictEqual(exports.create(1), first + 32, 'size 24 at alignment 16');
exports.release();
assert.strictEqual(exports.create(1), first, 'reset gives everything back');
`)
}
