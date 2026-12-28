package tests

import "testing"

const sortProgram = `
import sort "sort.bokki";
export void sortI32(i32* values, u32 count) { sort.sortI32(values, count); }
export void sortU32(u32* values, u32 count) { sort.sortU32(values, count); }
export void sortI64(i64* values, u32 count) { sort.sortI64(values, count); }
export void sortU64(u64* values, u32 count) { sort.sortU64(values, count); }
export void sortF32(f32* values, u32 count) { sort.sortF32(values, count); }
export void sortF64(f64* values, u32 count) { sort.sortF64(values, count); }
export void sortU32ByKey(u32* keys, u32* payload, u32 count) { sort.sortU32ByKey(keys, payload, count); }
export void sortByKeyF32(f32* keys, u32* payload, u32 count) { sort.sortByKeyF32(keys, payload, count); }
export void radixSortU32(u32* values, u32* scratch, u32 count) { sort.radixSortU32(values, scratch, count); }
export void radixSortU32ByKey(u32* keys, u32* payload, u32* scratchKeys, u32* scratchPayload, u32 count) { sort.radixSortU32ByKey(keys, payload, scratchKeys, scratchPayload, count); }
export void radixSortByKeyF32(f32* keys, u32* payload, f32* scratchKeys, u32* scratchPayload, u32 count) { sort.radixSortByKeyF32(keys, payload, scratchKeys, scratchPayload, count); }
export u32 binarySearchI32(i32* values, u32 count, i32 target) { return sort.binarySearchI32(values, count, target); }
export u32 binarySearchU32(u32* values, u32 count, u32 target) { return sort.binarySearchU32(values, count, target); }
export u32 binarySearchI64(i64* values, u32 count, i64 target) { return sort.binarySearchI64(values, count, target); }
export u32 binarySearchU64(u64* values, u32 count, u64 target) { return sort.binarySearchU64(values, count, target); }
export u32 binarySearchF32(f32* values, u32 count, f32 target) { return sort.binarySearchF32(values, count, target); }
export u32 binarySearchF64(f64* values, u32 count, f64 target) { return sort.binarySearchF64(values, count, target); }
export u8* heapStart() { return memory.heap(); }
export i32 grow(u32 pages) { return memory.grow(pages); }
`

// sortSetup is the JavaScript shared by the checks of sort.bokki: the element types with their
// typed arrays, the arrangements of values that are sorted, and checkSort, which sorts one array
// in the module and compares it with TypedArray.prototype.sort, guard elements included.
const sortSetup = `
const base = exports.heapStart() >>> 0;
exports.grow(200);
const region = 2 * 1024 * 1024;
const areas = [0, 1, 2, 3].map((index) => base + 64 + index * region);
const guard = 4;
const types = {
  I32: { array: Int32Array, big: false, real: false, random: () => Number(nextBits() >> 32n) | 0, small: (limit) => below(limit) - (limit >> 1) },
  U32: { array: Uint32Array, big: false, real: false, random: () => Number(nextBits() >> 32n), small: (limit) => below(limit) },
  I64: { array: BigInt64Array, big: true, real: false, random: () => BigInt.asIntN(64, nextBits()), small: (limit) => BigInt(below(limit) - (limit >> 1)) },
  U64: { array: BigUint64Array, big: true, real: false, random: () => nextBits(), small: (limit) => BigInt(below(limit)) * 0x100000001n },
  F32: { array: Float32Array, big: false, real: true, random: () => randomSingle(), small: (limit) => (below(limit) - (limit >> 1)) / 4 },
  F64: { array: Float64Array, big: false, real: true, random: () => randomDouble(), small: (limit) => (below(limit) - (limit >> 1)) / 4 },
};
const oddReals = [NaN, -NaN, 0, -0, Infinity, -Infinity, 1e-45, -1e-45, 5e-324, -5e-324, 1, -1];
const bitsView = new DataView(new ArrayBuffer(8));
const nanWithPayload = (isSingle) => {
  if (isSingle) { bitsView.setUint32(0, (below(2) * 0x80000000 + 0x7F800001 + below(0x7FFFFF)) >>> 0); return bitsView.getFloat32(0); }
  bitsView.setBigUint64(0, (BigInt(below(2)) << 63n) | 0x7FF0000000000001n | (nextBits() >> 13n)); return bitsView.getFloat64(0);
};
// The patterns: each gives count values of the type.
const patterns = {
  random: (type, count) => Array.from({ length: count }, type.random),
  sorted: (type, count) => Array.from(new type.array(patterns.random(type, count).filter((value) => !Number.isNaN(value))).sort()),
  reversed: (type, count) => patterns.sorted(type, count).reverse(),
  allEqual: (type, count) => { const value = type.small(100); return Array.from({ length: count }, () => value); },
  fewDistinct: (type, count) => Array.from({ length: count }, () => type.small(4)),
  someDistinct: (type, count) => Array.from({ length: count }, () => type.small(64)),
  organPipe: (type, count) => { const half = patterns.sorted(type, Math.ceil(count / 2)); return half.concat(half.slice().reverse()).slice(0, count); },
  sawtooth: (type, count) => { const tooth = patterns.sorted(type, Math.min(count, 37)); return Array.from({ length: count }, (unused, index) => tooth[index % tooth.length]); },
  nearlySorted: (type, count) => { const values = patterns.sorted(type, count); for (let swap = 0; swap < 3 && values.length > 1; swap += 1) { const first = below(values.length); const second = below(values.length); const held = values[first]; values[first] = values[second]; values[second] = held; } return values; },
  sortedWithTail: (type, count) => { const values = patterns.sorted(type, count); if (values.length > 0) values[values.length - 1] = values[0]; return values; },
  medianOfThreeKiller: (type, count) => {
    const even = count - (count % 2);
    const half = even / 2;
    const ranks = new Array(count).fill(0);
    for (let index = 0; index < half; index += 1) {
      if (index % 2 === 0) { ranks[index] = index + 1; ranks[index + 1] = half + index + 1; }
      ranks[half + index] = 2 * (index + 1);
    }
    if (count % 2 === 1) ranks[count - 1] = count;
    return ranks.map((rank) => (type.big ? BigInt(rank) : rank));
  },
  oddReals: (type, count) => Array.from({ length: count }, () => { const kind = below(6); return kind === 0 ? nanWithPayload(type.array === Float32Array) : kind < 4 ? oddReals[below(oddReals.length)] : type.random(); }),
};
const write = (type, address, values) => { new type.array(exports.memory.buffer, address, values.length).set(values); };
const read = (type, address, count) => new type.array(exports.memory.buffer, address, count).slice();
const bitsOf = (type, typed) => Array.from(new (type.array.BYTES_PER_ELEMENT === 4 ? Uint32Array : BigUint64Array)(typed.buffer, typed.byteOffset, typed.length));
const sameElements = (type, found, wanted, label) => {
  for (let index = 0; index < wanted.length; index += 1) {
    if (!Object.is(found[index], wanted[index])) assert.fail(label + ': element ' + index + ' is ' + found[index] + ', wanted ' + wanted[index]);
  }
};
const sizes = [0, 1, 2, 3, 4, 5, 7, 16, 17, 20, 21, 22, 31, 32, 33, 100, 127, 128, 129, 130, 1000, 4097, 30000];
let runs = 0;
const checkSort = (name, type, values) => {
  const width = type.array.BYTES_PER_ELEMENT;
  const address = areas[0] + guard * width;
  const count = values.length;
  const marker = type.big ? 0x5A5A5A5A5A5A5A5An : type.real ? 12345.5 : 0x5A5A5A5A;
  write(type, areas[0], new Array(guard).fill(marker));
  write(type, address + count * width, new Array(guard).fill(marker));
  write(type, address, values);
  const before = read(type, address, count);
  exports['sort' + name](address, count);
  const found = read(type, address, count);
  const wanted = before.slice().sort();
  sameElements(type, found, wanted, 'sort' + name + ' of ' + count);
  if (type.real) assert.deepStrictEqual(bitsOf(type, found).sort(), bitsOf(type, before).sort(), 'sort' + name + ' keeps every bit pattern');
  for (const value of read(type, areas[0], guard)) assert.strictEqual(value, marker, 'sort' + name + ' wrote before the range');
  for (const value of read(type, address + count * width, guard)) assert.strictEqual(value, marker, 'sort' + name + ' wrote after the range');
  runs += 1;
  return found;
};
`

const sortNumberChecks = `
for (const name of chosenTypes) {
  const type = types[name];
  for (const [patternName, pattern] of Object.entries(patterns)) {
    if (patternName === 'oddReals' && !type.real) continue;
    for (const size of sizes) {
      const rounds = size <= 33 ? 30 : size <= 130 ? 8 : 1;
      for (let round = 0; round < rounds; round += 1) checkSort(name, type, pattern(type, size));
    }
  }
  // Every arrangement of up to 7 values out of three distinct ones.
  for (let size = 1; size <= 7; size += 1) {
    for (let code = 0; code < 3 ** size; code += 1) {
      const values = [];
      let rest = code;
      for (let index = 0; index < size; index += 1) { values.push(type.big ? BigInt(rest % 3) : rest % 3); rest = Math.floor(rest / 3); }
      checkSort(name, type, values);
    }
  }
  checkSort(name, type, patterns.random(type, 200000));
  checkSort(name, type, patterns.medianOfThreeKiller(type, 200000));
  checkSort(name, type, patterns.organPipe(type, 200000));
  checkSort(name, type, patterns.fewDistinct(type, 200000));
}
`

const sortEndChecks = `
// The ends of the ranges of the integers.
checkSort('I32', types.I32, [0, -1, 2147483647, -2147483648, 1, -2147483647, 2147483646, 0, -2147483648]);
checkSort('U32', types.U32, [0, 4294967295, 2147483648, 2147483647, 1, 4294967294, 0, 2147483648]);
checkSort('I64', types.I64, [0n, -1n, 9223372036854775807n, -9223372036854775808n, 1n, 4294967296n, -4294967296n, 2147483648n, -2147483649n]);
checkSort('U64', types.U64, [0n, 18446744073709551615n, 9223372036854775808n, 9223372036854775807n, 1n, 4294967296n, 4294967295n]);

`

// sortKeySetup has checkByKey: the reference sorts positions by key with the stable sort of
// JavaScript. A stable sort of the module must give exactly that arrangement; the others must
// give the same keys with a payload that still belongs to its key.
const sortKeySetup = `
// Keys with a payload. The reference sorts positions with the same order; a stable sort gives
// exactly that arrangement, the others the same keys with a payload that still belongs to its key.
const keyOfReal = (bits) => { const key = (bits & 0x80000000) ? ~bits >>> 0 : (bits | 0x80000000) >>> 0; return key < 0x007FFFFF ? key + 2 ** 32 : key; };
const keyPatterns = {
  random: (count) => Array.from({ length: count }, () => Number(nextBits() >> 32n)),
  fewDistinct: (count) => Array.from({ length: count }, () => below(5) * 0x01010101),
  someDistinct: (count) => Array.from({ length: count }, () => below(300) << (8 * below(4)) >>> 0),
  lowByteOnly: (count) => Array.from({ length: count }, () => 0xABCD00 * 256 + below(256)),
  highByteOnly: (count) => Array.from({ length: count }, () => (below(256) * 0x1000000 + 0x123456) >>> 0),
  sorted: (count) => keyPatterns.random(count).sort((left, right) => left - right),
  reversed: (count) => keyPatterns.random(count).sort((left, right) => right - left),
  allEqual: (count) => new Array(count).fill(77),
  killer: (count) => patterns.medianOfThreeKiller(types.U32, count),
};
const realKeyPatterns = {
  random: (count) => Array.from({ length: count }, () => bitsOfSingle(randomSingle())),
  odd: (count) => Array.from({ length: count }, () => { const kind = below(6); return bitsOfSingle(kind === 0 ? nanWithPayload(true) : kind < 4 ? oddReals[below(oddReals.length)] : Math.fround(below(9) - 4)); }),
  ordinary: (count) => Array.from({ length: count }, () => bitsOfSingle(Math.fround(between(-1000, 1000)))),
  fewDistinct: (count) => Array.from({ length: count }, () => bitsOfSingle([0, -0, 1.5, -1.5, NaN][below(5)])),
};
const words = (address, count) => new Uint32Array(exports.memory.buffer, address, count);
const checkByKey = (name, isReal, isStable, keys, label) => {
  const count = keys.length;
  const keyAddress = areas[0] + 16;
  const payloadAddress = areas[1] + 16;
  for (const area of areas) { words(area, 4).fill(0x5A5A5A5A); words(area + 16 + count * 4, 4).fill(0x5A5A5A5A); }
  words(keyAddress, count).set(keys);
  const payload = Array.from({ length: count }, (unused, index) => index);
  words(payloadAddress, count).set(payload);
  if (name.startsWith('radix')) exports[name](keyAddress, payloadAddress, areas[2] + 16, areas[3] + 16, count); else exports[name](keyAddress, payloadAddress, count);
  const rank = isReal ? keys.map(keyOfReal) : keys;
  const order = payload.slice().sort((left, right) => rank[left] - rank[right]);
  const foundKeys = words(keyAddress, count);
  const foundPayload = words(payloadAddress, count);
  const seen = new Uint8Array(count);
  const isNotNumber = (bits) => (bits & 0x7FFFFFFF) > 0x7F800000;
  for (let index = 0; index < count; index += 1) {
    const position = foundPayload[index];
    assert.ok(position < count && seen[position] === 0, label + ': the payload is not a rearrangement');
    seen[position] = 1;
    assert.strictEqual(foundKeys[index], keys[position], label + ': the payload at ' + index + ' does not belong to its key');
    if (isStable) {
      assert.strictEqual(position, order[index], label + ': position ' + index + ' is not in the stable order');
    } else if (isReal && isNotNumber(keys[order[index]])) {
      assert.ok(isNotNumber(foundKeys[index]), label + ': a number among the NaN keys at ' + index);
    } else {
      assert.strictEqual(foundKeys[index], keys[order[index]], label + ': key ' + index + ' is out of order');
    }
  }
  for (const area of areas) {
    for (const value of words(area, 4)) assert.strictEqual(value, 0x5A5A5A5A, label + ' wrote before a range');
    for (const value of words(area + 16 + count * 4, 4)) assert.strictEqual(value, 0x5A5A5A5A, label + ' wrote after a range');
  }
  runs += 1;
};
`

const sortKeyChecks = `
const keySizes = sizes.concat([200000]);
for (const [patternName, pattern] of Object.entries(keyPatterns)) {
  for (const size of keySizes) {
    const rounds = size <= 33 ? 20 : size <= 130 ? 5 : 1;
    for (let round = 0; round < rounds; round += 1) {
      const keys = pattern(size);
      checkByKey('sortU32ByKey', false, false, keys, 'sortU32ByKey ' + patternName + ' ' + size);
      checkByKey('radixSortU32ByKey', false, true, keys, 'radixSortU32ByKey ' + patternName + ' ' + size);
      // radixSortU32 against the typed array.
      const address = areas[0] + 16;
      words(areas[0], 4).fill(0x5A5A5A5A);
      words(address + size * 4, 4).fill(0x5A5A5A5A);
      words(areas[2] + 16 + size * 4, 4).fill(0x5A5A5A5A);
      words(address, size).set(keys);
      exports.radixSortU32(address, areas[2] + 16, size);
      assert.deepStrictEqual(words(address, size).slice(), new Uint32Array(keys).sort(), 'radixSortU32 ' + patternName + ' ' + size);
      for (const value of words(areas[0], 4)) assert.strictEqual(value, 0x5A5A5A5A);
      for (const value of words(address + size * 4, 4)) assert.strictEqual(value, 0x5A5A5A5A);
      for (const value of words(areas[2] + 16 + size * 4, 4)) assert.strictEqual(value, 0x5A5A5A5A);
      runs += 1;
    }
  }
}
for (const [patternName, pattern] of Object.entries(realKeyPatterns)) {
  for (const size of keySizes) {
    const rounds = size <= 33 ? 20 : size <= 130 ? 5 : 1;
    for (let round = 0; round < rounds; round += 1) {
      const keys = pattern(size);
      checkByKey('sortByKeyF32', true, false, keys, 'sortByKeyF32 ' + patternName + ' ' + size);
      checkByKey('radixSortByKeyF32', true, true, keys, 'radixSortByKeyF32 ' + patternName + ' ' + size);
    }
  }
}

`

const sortSearchChecks = `
// The binary searches against a plain scan.
for (const [name, type] of Object.entries(types)) {
  const search = exports['binarySearch' + name];
  const isBelow = (value, target) => (Number.isNaN(target) ? !Number.isNaN(value) : value < target);
  for (const size of [0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 100, 1000]) {
    for (let round = 0; round < 20; round += 1) {
      const pattern = round % 3 === 0 ? patterns.someDistinct : type.real && round % 3 === 1 ? patterns.oddReals : patterns.random;
      const values = new type.array(pattern(type, size)).sort();
      write(type, areas[0], values);
      const targets = Array.from(values).concat(Array.from({ length: 20 }, type.random), type.real ? oddReals : [type.small(64), type.small(4)]);
      for (const given of targets) {
        const target = new type.array([given])[0];
        let wanted = 0;
        while (wanted < size && isBelow(values[wanted], target)) wanted += 1;
        assert.strictEqual(search(areas[0], size, target) >>> 0, wanted, 'binarySearch' + name + ' of ' + target + ' in ' + size + ' values');
        runs += 1;
      }
    }
  }
}
`

// sortAdversary makes an input on which the quicksort keeps choosing bad pivots, so that the
// heapsort behind it is reached.
const sortAdversary = `
// An input on which the quicksort of sort.bokki keeps choosing bad pivots, made by running the
// same quicksort against comparisons that decide the values as late as possible (McIlroy, "A
// killer adversary for quicksort", 1999).
const makeKiller = (count) => {
  const gas = count;
  const rank = new Array(count).fill(gas);
  let solid = 0;
  let candidate = 0;
  let exhausted = 0;
  const order = (left, right) => {
    if (rank[left] === gas && rank[right] === gas) { if (left === candidate) { rank[left] = solid; } else { rank[right] = solid; } solid += 1; }
    if (rank[left] === gas) candidate = left; else if (rank[right] === gas) candidate = right;
    return rank[left] - rank[right];
  };
  const items = Array.from({ length: count }, (unused, index) => index);
  const median = (first, second, third) => {
    if (order(items[first], items[second]) < 0) {
      if (order(items[second], items[third]) < 0) return second;
      if (order(items[first], items[third]) < 0) return third;
      return first;
    }
    if (order(items[first], items[third]) < 0) return first;
    if (order(items[second], items[third]) < 0) return third;
    return second;
  };
  const quickSort = (low, high, budget) => {
    while (true) {
      const length = high - low;
      if (length <= 20 || budget === 0) {
        if (length > 20) exhausted += 1;
        const part = items.slice(low, high).sort(order);
        for (let index = 0; index < length; index += 1) items[low + index] = part[index];
        return;
      }
      budget -= 1;
      const last = high - 1;
      const middle = low + (length >> 1);
      let chosen = 0;
      if (length > 128) {
        const step = length >> 3;
        chosen = median(median(low, low + step, low + step * 2), median(middle - step, middle, middle + step), median(last - step * 2, last - step, last));
      } else {
        chosen = median(low, middle, last);
      }
      const pivot = items[chosen];
      items[chosen] = items[last];
      let store = low;
      for (let scan = low; scan < last; scan += 1) {
        const item = items[scan];
        items[scan] = items[store];
        items[store] = item;
        if (order(item, pivot) < 0) store += 1;
      }
      items[last] = items[store];
      items[store] = pivot;
      let rest = store + 1;
      const lowerCount = store - low;
      if (lowerCount < (length >> 3)) {
        for (let scan = rest; scan < high; scan += 1) {
          const item = items[scan];
          items[scan] = items[rest];
          items[rest] = item;
          if (order(item, pivot) <= 0) rest += 1;
        }
      }
      if (lowerCount < high - rest) { quickSort(low, store, budget); low = rest; } else { quickSort(rest, high, budget); high = store; }
    }
  };
  // The first two comparisons of sortI32 look for a sorted or a falling start.
  order(items[0], items[1]);
  order(items[1], items[2]);
  quickSort(0, count, 2 * (32 - Math.clz32(count)));
  for (let index = 0; index < count; index += 1) if (rank[index] === gas) { rank[index] = solid; solid += 1; }
  return { values: rank, exhausted };
};
`

const sortAdversaryChecks = `
// The adversary's input reaches the heapsort of every copy of the quicksort.
for (const count of [1000, 60000]) {
  const killer = makeKiller(count);
  assert.ok(killer.exhausted > 0, 'the adversary did not use up the budget of partitions for ' + count + ' values');
  for (const name of ['I32', 'U32', 'I64', 'U64', 'F32', 'F64']) {
    const type = types[name];
    const found = checkSort(name, type, killer.values.map((value) => (type.big ? BigInt(value) : value)));
    for (let index = 0; index < count; index += 1) if (Number(found[index]) !== index) assert.fail('sort' + name + ' of the adversary input: element ' + index + ' is ' + found[index]);
  }
  checkByKey('sortU32ByKey', false, false, killer.values, 'sortU32ByKey of the adversary input');
  checkByKey('sortByKeyF32', true, false, killer.values.map((value) => bitsOfSingle(value)), 'sortByKeyF32 of the adversary input');
}
`

const sortReport = `
console.log('checks ' + runs);
`

// Every arrangement and size against TypedArray.prototype.sort, which orders real numbers with
// -0 before +0 and NaN last.
func TestSortIntegers(test *testing.T) {
	test.Parallel()
	runProgram(test, sortProgram, sampling+sortSetup+"const chosenTypes = ['I32', 'U32', 'I64', 'U64'];\n"+sortNumberChecks+sortEndChecks+sortReport)
}

func TestSortReals(test *testing.T) {
	test.Parallel()
	runProgram(test, sortProgram, sampling+sortSetup+"const chosenTypes = ['F32', 'F64'];\n"+sortNumberChecks+sortReport)
}

// Keys with a payload: the quicksorts, the stable radix sorts and radixSortU32.
func TestSortByKey(test *testing.T) {
	test.Parallel()
	runProgram(test, sortProgram, sampling+sortSetup+sortKeySetup+sortKeyChecks+sortReport)
}

func TestSortBinarySearch(test *testing.T) {
	test.Parallel()
	runProgram(test, sortProgram, sampling+sortSetup+sortSearchChecks+sortReport)
}

// Without the heapsort the adversary's input would take time in proportion to the square of the count.
func TestSortAgainstAdversary(test *testing.T) {
	test.Parallel()
	runProgram(test, sortProgram, sampling+sortSetup+sortKeySetup+sortAdversary+sortAdversaryChecks+sortReport)
}
