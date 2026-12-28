package tests

import "testing"

const randomProgram = `
import random "random.bokki";
random.Generator first;
random.Generator second;
random.Generator* pick(u32 which) {
    if (which == 0) { return &first; }
    if (which == 1) { return &second; }
    return random.shared();
}
export void seed(u32 which, u64 initialState, u64 sequence) { random.seed(pick(which), initialState, sequence); }
export u32 nextU32(u32 which) { return random.nextU32(pick(which)); }
export u64 nextU64(u32 which) { return random.nextU64(pick(which)); }
export f32 nextFloat(u32 which) { return random.nextFloat(pick(which)); }
export f64 nextDouble(u32 which) { return random.nextDouble(pick(which)); }
export u32 nextBelow(u32 which, u32 bound) { return random.nextBelow(pick(which), bound); }
export i32 nextBetween(u32 which, i32 low, i32 high) { return random.nextBetween(pick(which), low, high); }
export f64 nextGaussian(u32 which) { return random.nextGaussian(pick(which)); }
export f32 nextGaussianFloat(u32 which) { return random.nextGaussianFloat(pick(which)); }
export void shuffleU32(u32 which, u32* values, u32 count) { random.shuffleU32(pick(which), values, count); }
export void seedShared(u64 initialState) { random.seedShared(initialState); }
export u32 randomU32() { return random.randomU32(); }
export u64 randomU64() { return random.randomU64(); }
export f32 randomFloat() { return random.randomFloat(); }
export f64 randomDouble() { return random.randomDouble(); }
export u32 randomBelow(u32 bound) { return random.randomBelow(bound); }
export i32 randomBetween(i32 low, i32 high) { return random.randomBetween(low, high); }
export f64 randomGaussian() { return random.randomGaussian(); }
export f32 randomGaussianFloat() { return random.randomGaussianFloat(); }
export u64 stateOf(u32 which) { return pick(which).state; }
export void fillU32(u32 which, u32* target, u32 count) {
    random.Generator* generator = pick(which);
    u32 index = 0;
    while (index < count) { target[index] = random.nextU32(generator); index += 1; }
}
export void fillBelow(u32 which, u32* target, u32 count, u32 bound) {
    random.Generator* generator = pick(which);
    u32 index = 0;
    while (index < count) { target[index] = random.nextBelow(generator, bound); index += 1; }
}
export u8* heapStart() { return memory.heap(); }
export i32 grow(u32 pages) { return memory.grow(pages); }
`

// random.bokki against PCG32 written with BigInt in JavaScript: every result of 100,000 for
// several seeds and sequences, every derived function step for step, and the statistics of the
// results.
func TestRandom(test *testing.T) {
	test.Parallel()
	runProgram(test, randomProgram, sampling+`
// PCG32 as published, with BigInt for the 64-bit state.
const mask64 = 0xFFFFFFFFFFFFFFFFn;
const multiplier = 6364136223846793005n;
const makeReference = (initialState, sequence) => {
  const generator = { state: 0n, increment: ((sequence << 1n) | 1n) & mask64 };
  const next = () => {
    const old = generator.state;
    generator.state = (old * multiplier + generator.increment) & mask64;
    const shifted = Number((((old >> 18n) ^ old) >> 27n) & 0xFFFFFFFFn);
    const turn = Number(old >> 59n);
    return ((shifted >>> turn) | (shifted << ((32 - turn) & 31))) >>> 0;
  };
  next();
  generator.state = (generator.state + initialState) & mask64;
  next();
  generator.next = next;
  generator.next64 = () => (BigInt(next()) << 32n) | BigInt(next());
  generator.below = (bound) => {
    let product = BigInt(next()) * BigInt(bound);
    let fraction = Number(product & 0xFFFFFFFFn);
    if (fraction < bound) {
      const threshold = (2 ** 32 - bound) % bound;
      while (fraction < threshold) { product = BigInt(next()) * BigInt(bound); fraction = Number(product & 0xFFFFFFFFn); }
    }
    return Number(product >> 32n);
  };
  return generator;
};
// The first results of the demonstration program of the PCG library: seed 42, sequence 54.
const demonstration = makeReference(42n, 54n);
for (const wanted of [0xa15c02b7, 0x7b47f409, 0xba1d3330, 0x83d2f293, 0xbfa4784b, 0xcbed606e]) assert.strictEqual(demonstration.next(), wanted);

const base = exports.heapStart() >>> 0;
exports.grow(40);
const words = (count) => new Uint32Array(exports.memory.buffer, base, count);
let compared = 0;
const seeds = [[42n, 54n], [0n, 0n], [1n, 1n], [0xFFFFFFFFFFFFFFFFn, 0xFFFFFFFFFFFFFFFFn], [0x123456789ABCDEFn, 0x8000000000000000n], [nextBits(), nextBits()], [nextBits(), nextBits()]];
for (const [initialState, sequence] of seeds) {
  const reference = makeReference(initialState, sequence);
  exports.seed(0, initialState, sequence);
  assert.strictEqual(BigInt.asUintN(64, exports.stateOf(0)), reference.state, 'the state after seed');
  const count = 100000;
  exports.fillU32(0, base, count);
  const found = words(count);
  for (let index = 0; index < count; index += 1) {
    if (found[index] !== reference.next()) assert.fail('result ' + index + ' of seed ' + initialState + ', sequence ' + sequence + ' differs');
  }
  compared += count;
  // Every function in turn, each against the same steps of the reference.
  for (let round = 0; round < 3000; round += 1) {
    assert.strictEqual(exports.nextU32(0) >>> 0, reference.next());
    assert.strictEqual(BigInt.asUintN(64, exports.nextU64(0)), reference.next64());
    assert.strictEqual(exports.nextFloat(0), (reference.next() >>> 8) / 2 ** 24);
    assert.strictEqual(exports.nextDouble(0), Number(reference.next64() >> 11n) / 2 ** 53);
    const bound = [1, 2, 3, 5, 6, 7, 10, 100, 1000, 2 ** 31, 2 ** 31 + 1, 2 ** 32 - 1, 0xC0000000, 1 + below(2 ** 32 - 1)][round % 14];
    assert.strictEqual(exports.nextBelow(0, bound) >>> 0, reference.below(bound), 'nextBelow ' + bound);
    const low = below(2 ** 32) | 0;
    const high = low + below(2 ** 31 - 1 - low + 1);
    const span = high - low + 1;
    assert.strictEqual(exports.nextBetween(0, low, high), span === 2 ** 32 ? reference.next() | 0 : low + reference.below(span), 'nextBetween ' + low + ', ' + high);
    compared += 6;
  }
  assert.strictEqual(exports.nextBetween(0, -2147483648, 2147483647), reference.next() | 0, 'the whole range of i32');
  assert.strictEqual(exports.nextBetween(0, 7, 7), 7 + reference.below(1));
  assert.strictEqual(exports.nextBetween(0, -3, 3), -3 + reference.below(7));
  assert.strictEqual(exports.nextBelow(0, 0), 0, 'a bound of 0 gives 0');
  reference.next();
  assert.strictEqual(exports.nextU32(0) >>> 0, reference.next(), 'a bound of 0 takes one result');
}
// Bounds just above half the range reject almost every second result; the reference takes the same path.
{
  const reference = makeReference(9n, 9n);
  exports.seed(0, 9n, 9n);
  for (const bound of [2 ** 31 + 1, 2 ** 31 + 12345, 0xAAAAAAAB, 3, 2 ** 32 - 1]) {
    exports.fillBelow(0, base, 20000, bound);
    const found = words(20000);
    for (let index = 0; index < 20000; index += 1) {
      const wanted = reference.below(bound);
      assert.ok(found[index] < bound);
      if (found[index] !== wanted) assert.fail('nextBelow(' + bound + ') result ' + index + ' differs');
    }
  }
}
// Two generators do not disturb each other, and the same seed gives the same results again.
exports.seed(0, 5n, 7n);
exports.seed(1, 5n, 7n);
const firstRun = [];
for (let index = 0; index < 100; index += 1) { firstRun.push(exports.nextU32(0)); exports.nextDouble(1); exports.nextDouble(1); }
exports.seed(1, 5n, 7n);
for (let index = 0; index < 100; index += 1) assert.strictEqual(exports.nextU32(1), firstRun[index]);
exports.seed(1, 5n, 8n);
let equalAcrossSequences = 0;
exports.seed(0, 5n, 7n);
for (let index = 0; index < 1000; index += 1) if (exports.nextU32(0) === exports.nextU32(1)) equalAcrossSequences += 1;
assert.ok(equalAcrossSequences < 5, 'another sequence gives other numbers');

// Statistics. The thresholds are far outside what a sound generator gives.
exports.seed(0, 2024n, 11n);
const chiSquare = (counts, expected) => counts.reduce((sum, count) => sum + (count - expected) ** 2 / expected, 0);
for (const bound of [2, 3, 6, 10, 37, 256, 1000]) {
  const samples = 200 * bound + 20000;
  exports.fillBelow(0, base, samples, bound);
  const counts = new Array(bound).fill(0);
  for (const value of words(samples)) counts[value] += 1;
  const statistic = chiSquare(counts, samples / bound);
  const freedom = bound - 1;
  assert.ok(statistic < freedom + 6 * Math.sqrt(2 * freedom) + 12, 'nextBelow(' + bound + ') is uneven: chi-square ' + statistic + ' with ' + freedom + ' degrees of freedom');
}
{
  // A bound of three quarters of the range: taking the remainder would make the lower third twice as likely.
  const bound = 0xC0000000;
  const samples = 60000;
  exports.fillBelow(0, base, samples, bound);
  const counts = [0, 0, 0];
  for (const value of words(samples)) counts[Math.floor(value / 2 ** 30)] += 1;
  assert.ok(chiSquare(counts, samples / 3) < 30, 'nextBelow(0xC0000000) favours a third: ' + counts);
}
{
  exports.fillU32(0, base, 100000);
  const ones = new Array(32).fill(0);
  for (const value of words(100000)) for (let bit = 0; bit < 32; bit += 1) ones[bit] += (value >>> bit) & 1;
  for (let bit = 0; bit < 32; bit += 1) assert.ok(Math.abs(ones[bit] - 50000) < 1000, 'bit ' + bit + ' of nextU32 is 1 in ' + ones[bit] + ' of 100000');
}
const moments = (count, generate) => {
  let sum = 0; let squares = 0; let cubes = 0; let fourths = 0; let least = Infinity; let most = -Infinity;
  for (let index = 0; index < count; index += 1) { const value = generate(); sum += value; squares += value * value; cubes += value ** 3; fourths += value ** 4; least = Math.min(least, value); most = Math.max(most, value); }
  const mean = sum / count;
  return { mean, variance: squares / count - mean * mean, third: cubes / count, fourth: fourths / count, least, most };
};
const lines = [];
for (const [name, call, steps] of [['nextFloat', () => exports.nextFloat(0), 2 ** 24], ['nextDouble', () => exports.nextDouble(0), 2 ** 53], ['randomFloat', () => exports.randomFloat(), 2 ** 24], ['randomDouble', () => exports.randomDouble(), 2 ** 53]]) {
  let low = 0; let seenBits = 0n;
  const found = moments(200000, () => { const value = call(); const scaled = BigInt(value * steps); seenBits |= scaled; if (value * steps !== Number(scaled)) assert.fail(name + ' gave ' + value + ', not a multiple of its step'); if (value < 0.001) low += 1; return value; });
  assert.ok(found.least >= 0 && found.most < 1, name + ' left [0, 1): ' + found.least + ' to ' + found.most);
  assert.ok(Math.abs(found.mean - 0.5) < 0.004, name + ' has mean ' + found.mean);
  assert.ok(Math.abs(found.variance - 1 / 12) < 0.002, name + ' has variance ' + found.variance);
  assert.ok(low > 120 && low < 290, name + ' is below 0.001 in ' + low + ' of 200000');
  assert.strictEqual(seenBits, BigInt(steps) - 1n, name + ' never sets some bit of the fraction');
  lines.push(name.padEnd(20) + 'mean ' + found.mean.toFixed(5) + ', variance ' + found.variance.toFixed(5));
}
for (const [name, call] of [['nextGaussian', () => exports.nextGaussian(0)], ['nextGaussianFloat', () => exports.nextGaussianFloat(0)], ['randomGaussian', () => exports.randomGaussian()], ['randomGaussianFloat', () => exports.randomGaussianFloat()]]) {
  let beyondOne = 0; let beyondTwo = 0; let beyondThree = 0; let positive = 0;
  const count = 200000;
  const found = moments(count, () => { const value = call(); const size = Math.abs(value); if (size > 1) beyondOne += 1; if (size > 2) beyondTwo += 1; if (size > 3) beyondThree += 1; if (value > 0) positive += 1; return value; });
  assert.ok(Number.isFinite(found.least) && Number.isFinite(found.most) && found.most < 9 && found.least > -9, name + ' range');
  assert.ok(Math.abs(found.mean) < 0.012, name + ' has mean ' + found.mean);
  assert.ok(Math.abs(found.variance - 1) < 0.02, name + ' has variance ' + found.variance);
  assert.ok(Math.abs(found.third) < 0.05, name + ' is skewed: ' + found.third);
  assert.ok(Math.abs(found.fourth - 3) < 0.15, name + ' has fourth moment ' + found.fourth);
  assert.ok(Math.abs(beyondOne / count - 0.31731) < 0.006, name + ' beyond one deviation: ' + beyondOne);
  assert.ok(Math.abs(beyondTwo / count - 0.04550) < 0.003, name + ' beyond two deviations: ' + beyondTwo);
  assert.ok(Math.abs(beyondThree / count - 0.00270) < 0.0008, name + ' beyond three deviations: ' + beyondThree);
  assert.ok(Math.abs(positive / count - 0.5) < 0.006, name + ' is positive in ' + positive);
  lines.push(name.padEnd(20) + 'mean ' + found.mean.toFixed(5) + ', variance ' + found.variance.toFixed(5) + ', fourth moment ' + found.fourth.toFixed(4));
}
// nextGaussian is the polar method on two results of nextDouble.
{
  const reference = makeReference(77n, 3n);
  exports.seed(0, 77n, 3n);
  const double = () => Number(reference.next64() >> 11n) / 2 ** 53;
  for (let round = 0; round < 2000; round += 1) {
    let wanted = 0;
    while (true) {
      const first = 2 * double() - 1; const second = 2 * double() - 1; const square = first * first + second * second;
      if (square < 1 && square !== 0) { wanted = first * Math.sqrt(-2 * Math.log(square) / square); break; }
    }
    const found = exports.nextGaussian(0);
    assert.ok(Math.abs(found - wanted) <= 4e-15 * Math.abs(wanted), 'nextGaussian ' + round + ': ' + found + ', wanted ' + wanted);
  }
  assert.strictEqual(exports.nextU32(0) >>> 0, reference.next(), 'nextGaussian took as many results as the reference');
}
// shuffleU32: a rearrangement, the same steps as the reference, and every order of four values about equally often.
{
  const reference = makeReference(31n, 4n);
  exports.seed(0, 31n, 4n);
  for (const count of [0, 1, 2, 3, 10, 1000]) {
    const values = Array.from({ length: count }, (unused, index) => index * 3 + 1);
    words(count + 1).set(values.concat([0xDEADBEEF]));
    exports.shuffleU32(0, base, count);
    for (let remaining = count; remaining > 1; remaining -= 1) { const chosen = reference.below(remaining); const held = values[remaining - 1]; values[remaining - 1] = values[chosen]; values[chosen] = held; }
    assert.deepStrictEqual(Array.from(words(count)), values, 'shuffleU32 of ' + count);
    assert.strictEqual(words(count + 1)[count], 0xDEADBEEF);
  }
  const orders = new Map();
  for (let round = 0; round < 24000; round += 1) {
    words(4).set([0, 1, 2, 3]);
    exports.shuffleU32(0, base, 4);
    const key = Array.from(words(4)).join('');
    orders.set(key, (orders.get(key) || 0) + 1);
  }
  assert.strictEqual(orders.size, 24);
  assert.ok(chiSquare(Array.from(orders.values()), 1000) < 23 + 6 * Math.sqrt(46) + 12, 'shuffleU32 favours some orders');
}
console.log(lines.join('\n') + '\nresults compared with the reference: ' + compared);
`)
}

func TestRandomSharedGenerator(test *testing.T) {
	test.Parallel()
	runProgram(test, randomProgram, `
// The shared generator starts at the same place in every instance, and seedShared moves it.
{
  const fresh = () => new WebAssembly.Instance(compiled, {}).exports;
  const one = fresh();
  const two = fresh();
  const start = [];
  for (let index = 0; index < 50; index += 1) { const value = one.randomU32(); start.push(value); assert.strictEqual(two.nextU32(2), value, 'shared() is the generator of randomU32'); }
  assert.ok(new Set(start).size > 45, 'the shared generator is not stuck');
  const three = fresh();
  three.seedShared(123n);
  const seeded = [];
  for (let index = 0; index < 50; index += 1) seeded.push(three.randomU32());
  assert.notDeepStrictEqual(seeded, start);
  const four = fresh();
  four.randomU32();
  four.seedShared(123n);
  for (let index = 0; index < 50; index += 1) assert.strictEqual(four.randomU32(), seeded[index]);
  const five = fresh();
  five.seed(0, 123n, 0xDA3E39CB94B95BDBn >> 1n);
  for (let index = 0; index < 50; index += 1) assert.strictEqual(five.nextU32(0), seeded[index], 'seedShared uses the sequence of the shared generator');
  const six = fresh();
  const seven = fresh();
  assert.strictEqual(six.randomU64(), seven.nextU64(2));
  assert.strictEqual(six.randomBelow(1000), seven.nextBelow(2, 1000));
  assert.strictEqual(six.randomBetween(-5, 5), seven.nextBetween(2, -5, 5));
  assert.strictEqual(six.randomFloat(), seven.nextFloat(2));
  assert.strictEqual(six.randomDouble(), seven.nextDouble(2));
  assert.strictEqual(six.randomGaussian(), seven.nextGaussian(2));
  assert.strictEqual(six.randomGaussianFloat(), seven.nextGaussianFloat(2));
}
`)
}
