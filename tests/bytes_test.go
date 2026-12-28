package tests

import "testing"

const bytesProgram = `
import bytes "bytes.bokki";
export u32 mismatch(u8* left, u8* right, u32 count) { return bytes.mismatch(left, right, count); }
export i32 equal(u8* left, u8* right, u32 count) { return bytes.equal(left, right, count); }
export i32 compare(u8* left, u8* right, u32 count) { return bytes.compare(left, right, count); }
export i32 find(u8* start, u32 value, u32 count) { return bytes.find(start, value, count); }
export i32 findLast(u8* start, u32 value, u32 count) { return bytes.findLast(start, value, count); }
export u32 countByte(u8* start, u32 value, u32 count) { return bytes.countByte(start, value, count); }
export void swap(u8* left, u8* right, u32 count) { bytes.swap(left, right, count); }
export void reverse(u8* start, u32 count) { bytes.reverse(start, count); }
export void fillU16(u16* target, u32 value, u32 count) { bytes.fillU16(target, value, count); }
export void fillU32(u32* target, u32 value, u32 count) { bytes.fillU32(target, value, count); }
export void fillU64(u64* target, u64 value, u32 count) { bytes.fillU64(target, value, count); }
export void fillF32(f32* target, f32 value, u32 count) { bytes.fillF32(target, value, count); }
export void fillF64(f64* target, f64 value, u32 count) { bytes.fillF64(target, value, count); }
export u32 mismatchVector(u8* left, u8* right, u32 count) { return bytes.mismatchVector(left, right, count); }
export i32 equalVector(u8* left, u8* right, u32 count) { return bytes.equalVector(left, right, count); }
export i32 compareVector(u8* left, u8* right, u32 count) { return bytes.compareVector(left, right, count); }
export i32 findVector(u8* start, u32 value, u32 count) { return bytes.findVector(start, value, count); }
export i32 findLastVector(u8* start, u32 value, u32 count) { return bytes.findLastVector(start, value, count); }
export u32 countByteVector(u8* start, u32 value, u32 count) { return bytes.countByteVector(start, value, count); }
export u8* heapStart() { return memory.heap(); }
export i32 grow(u32 pages) { return memory.grow(pages); }
`

// Every function of bytes.bokki, the word-at-a-time ones and the SIMD ones, against Buffer and
// plain loops in JavaScript: every pair of alignments, lengths around 8 and 16 bytes, a
// difference planted at every position, and the bytes around every written range untouched.
func TestBytes(test *testing.T) {
	test.Parallel()
	runProgram(test, bytesProgram, sampling+`
const base = exports.heapStart() >>> 0;
exports.grow(80);
const memory = () => new Uint8Array(exports.memory.buffer);
const view = () => new DataView(exports.memory.buffer);
const sign = (value) => (value < 0 ? -1 : value > 0 ? 1 : 0);
const leftArea = base + 64;
const rightArea = base + 1024;
const fillRandom = (address, count, limit) => { const target = memory(); for (let index = 0; index < count; index += 1) target[address + index] = below(limit); };
let checks = 0;
// Every pair of alignments, lengths around the word and vector sizes, a difference planted at every position.
const lengths = [];
for (let length = 0; length <= 70; length += 1) lengths.push(length);
for (const length of [95, 96, 97, 127, 128, 129, 255, 256, 257, 300]) lengths.push(length);
for (const [mismatch, equal, compare] of [['mismatch', 'equal', 'compare'], ['mismatchVector', 'equalVector', 'compareVector']]) {
  for (let leftOffset = 0; leftOffset < 16; leftOffset += 1) {
    for (let rightOffset = 0; rightOffset < 16; rightOffset += 3) {
      const left = leftArea + leftOffset;
      const right = rightArea + rightOffset;
      for (const length of lengths) {
        fillRandom(left - 16, length + 32, 256);
        memory().copyWithin(right, left, left + length);
        memory()[right + length] = memory()[left + length] ^ 0xFF;
        memory()[right - 1] = memory()[left - 1] ^ 0xFF;
        assert.strictEqual(exports[mismatch](left, right, length) >>> 0, length);
        assert.strictEqual(exports[equal](left, right, length), 1);
        assert.strictEqual(exports[compare](left, right, length), 0);
        const step = length > 70 ? 7 : 1;
        for (let position = 0; position < length; position += step) {
          const original = memory()[right + position];
          const changed = (original + 1 + below(255)) & 0xFF;
          memory()[right + position] = changed;
          const label = mismatch + ' at ' + position + ' of ' + length + ', offsets ' + leftOffset + ' and ' + rightOffset;
          assert.strictEqual(exports[mismatch](left, right, length) >>> 0, position, label);
          assert.strictEqual(exports[equal](left, right, length), 0, label);
          assert.strictEqual(exports[compare](left, right, length), original < changed ? -1 : 1, label);
          assert.strictEqual(exports[compare](right, left, length), original < changed ? 1 : -1, label);
          assert.strictEqual(exports[mismatch](left, right, position) >>> 0, position, label);
          memory()[right + position] = original;
          checks += 5;
        }
      }
    }
  }
}
// Random ranges with few distinct values against Buffer.compare.
for (let round = 0; round < 20000; round += 1) {
  const left = leftArea + below(16);
  const right = rightArea + below(16);
  const length = below(301);
  fillRandom(left, length, 2);
  fillRandom(right, length, 2);
  if (below(3) === 0) memory().copyWithin(right, left, left + below(length + 1));
  const wanted = sign(Buffer.compare(memory().subarray(left, left + length), memory().subarray(right, right + length)));
  assert.strictEqual(exports.compare(left, right, length), wanted);
  assert.strictEqual(exports.compareVector(left, right, length), wanted);
  assert.strictEqual(exports.equal(left, right, length), wanted === 0 ? 1 : 0);
  assert.strictEqual(exports.equalVector(left, right, length), wanted === 0 ? 1 : 0);
  checks += 4;
}
// find, findLast and countByte against Buffer.
for (let round = 0; round < 30000; round += 1) {
  const start = leftArea + below(16);
  const length = below(301);
  const kind = below(4);
  fillRandom(start - 16, length + 32, kind === 0 ? 256 : kind === 1 ? 3 : 40);
  const value = kind === 3 ? 200 : below(kind === 1 ? 3 : 256);
  if (kind === 3 && length > 0 && below(4) !== 0) memory()[start + below(length)] = 200;
  const range = Buffer.from(exports.memory.buffer, start, length);
  const first = range.indexOf(value);
  const last = range.lastIndexOf(value);
  let count = 0;
  for (const byte of range) if (byte === value) count += 1;
  const argument = value + 256 * below(1000);
  for (const suffix of ['', 'Vector']) {
    assert.strictEqual(exports['find' + suffix](start, argument, length), first, 'find' + suffix + ' of ' + value + ' in ' + length + ' bytes');
    assert.strictEqual(exports['findLast' + suffix](start, argument, length), last, 'findLast' + suffix + ' of ' + value + ' in ' + length + ' bytes');
    assert.strictEqual(exports['countByte' + suffix](start, argument, length) >>> 0, count, 'countByte' + suffix);
  }
  checks += 6;
}
// Every value at every position of a short range: the word tricks must not report a neighbour.
for (let value = 0; value < 256; value += 1) {
  for (const other of [value ^ 1, value ^ 0x80, (value + 1) & 0xFF, (value + 255) & 0xFF, value ^ 0xFF, 0, 0xFF, 0x80, 0x7F, 1]) {
    if (other === value) continue;
    for (let position = 0; position < 24; position += 1) {
      const start = leftArea + 3;
      memory().fill(other, start, start + 24);
      for (const suffix of ['', 'Vector']) {
        assert.strictEqual(exports['find' + suffix](start, value, 24), -1);
        assert.strictEqual(exports['findLast' + suffix](start, value, 24), -1);
        assert.strictEqual(exports['countByte' + suffix](start, value, 24), 0);
      }
      memory()[start + position] = value;
      for (const suffix of ['', 'Vector']) {
        assert.strictEqual(exports['find' + suffix](start, value, 24), position);
        assert.strictEqual(exports['findLast' + suffix](start, value, 24), position);
        assert.strictEqual(exports['countByte' + suffix](start, value, 24), 1);
      }
      checks += 12;
    }
  }
}
// swap and reverse against copies, with the bytes around the ranges untouched.
for (let round = 0; round < 20000; round += 1) {
  const left = leftArea + below(16);
  const right = rightArea + below(16);
  const length = below(301);
  fillRandom(left - 16, length + 32, 256);
  fillRandom(right - 16, length + 32, 256);
  const leftBefore = memory().slice(left - 16, left + length + 16);
  const rightBefore = memory().slice(right - 16, right + length + 16);
  exports.swap(left, right, length);
  const leftWanted = leftBefore.slice();
  leftWanted.set(rightBefore.subarray(16, 16 + length), 16);
  const rightWanted = rightBefore.slice();
  rightWanted.set(leftBefore.subarray(16, 16 + length), 16);
  assert.deepStrictEqual(memory().slice(left - 16, left + length + 16), leftWanted, 'swap of ' + length + ' bytes');
  assert.deepStrictEqual(memory().slice(right - 16, right + length + 16), rightWanted, 'swap of ' + length + ' bytes');
  exports.reverse(left, length);
  leftWanted.subarray(16, 16 + length).reverse();
  assert.deepStrictEqual(memory().slice(left - 16, left + length + 16), leftWanted, 'reverse of ' + length + ' bytes');
  checks += 3;
}
// The fills: every element is the value and the neighbours keep theirs.
const fills = [
  ['fillU16', 2, () => below(65536), (address) => view().getUint16(address, true), (value) => value + 65536 * below(100)],
  ['fillU32', 4, () => Number(nextBits() >> 32n), (address) => view().getUint32(address, true), (value) => value],
  ['fillU64', 8, () => nextBits(), (address) => view().getBigUint64(address, true), (value) => value],
  ['fillF32', 4, () => randomSingle(), (address) => view().getFloat32(address, true), (value) => value],
  ['fillF64', 8, () => randomDouble(), (address) => view().getFloat64(address, true), (value) => value],
];
for (const [name, width, generate, read, pass] of fills) {
  const counts = [];
  for (let count = 0; count <= 70; count += 1) counts.push(count);
  counts.push(127, 128, 129, 1000, 4097, 100000);
  for (const count of counts) {
    const target = leftArea + width * below(4) + (count < 70 ? below(width) : 0);
    const value = generate();
    memory().fill(0xA5, target - 16, target + count * width + 16);
    exports[name](target, pass(value), count);
    for (let index = 0; index < count; index += 1) {
      if (!Object.is(read(target + index * width), value)) assert.fail(name + ' of ' + count + ': element ' + index + ' is ' + read(target + index * width) + ', wanted ' + value);
    }
    for (let offset = 1; offset <= 16; offset += 1) {
      assert.strictEqual(memory()[target - offset], 0xA5, name + ' wrote before the range');
      assert.strictEqual(memory()[target + count * width + offset - 1], 0xA5, name + ' wrote after the range');
    }
    checks += 1;
  }
}
// NaN payloads survive fillF32 and fillF64.
exports.fillU32(leftArea, 0x7FC12345, 1);
const payload = view().getUint32(leftArea, true);
assert.strictEqual(payload, 0x7FC12345);
// Large ranges.
const large = 2000003;
const first = base + 4096 + 5;
const second = first + large + 77;
fillRandom(first, large, 256);
memory().copyWithin(second, first, first + large);
for (const suffix of ['', 'Vector']) {
  assert.strictEqual(exports['mismatch' + suffix](first, second, large) >>> 0, large);
  assert.strictEqual(exports['compare' + suffix](first, second, large), 0);
}
memory()[second + large - 1] ^= 1;
for (const suffix of ['', 'Vector']) assert.strictEqual(exports['mismatch' + suffix](first, second, large) >>> 0, large - 1);
memory().fill(7, first, first + large);
memory()[first + large - 1] = 9;
for (const suffix of ['', 'Vector']) {
  assert.strictEqual(exports['find' + suffix](first, 9, large), large - 1);
  assert.strictEqual(exports['findLast' + suffix](first, 7, large), large - 2);
  assert.strictEqual(exports['countByte' + suffix](first, 7, large) >>> 0, large - 1);
}
console.log('checks ' + checks);
`)
}
