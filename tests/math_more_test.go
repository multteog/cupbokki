package tests

import (
	"strings"
	"testing"
)

const mathMoreProgramPattern = `
import math "MODULE";
export REAL fmod(REAL x, REAL y) { return math.fmod(x, y); }
export REAL remainder(REAL x, REAL y) { return math.remainder(x, y); }
export REAL cbrt(REAL x) { return math.cbrt(x); }
export REAL exp2(REAL x) { return math.exp2(x); }
export REAL expm1(REAL x) { return math.expm1(x); }
export REAL log2(REAL x) { return math.log2(x); }
export REAL log10(REAL x) { return math.log10(x); }
export REAL log1p(REAL x) { return math.log1p(x); }
export REAL sinh(REAL x) { return math.sinh(x); }
export REAL cosh(REAL x) { return math.cosh(x); }
export REAL tanh(REAL x) { return math.tanh(x); }
export REAL asinh(REAL x) { return math.asinh(x); }
export REAL acosh(REAL x) { return math.acosh(x); }
export REAL atanh(REAL x) { return math.atanh(x); }
export REAL hypot(REAL x, REAL y) { return math.hypot(x, y); }
export REAL powi(REAL x, i32 n) { return math.powi(x, n); }
`

func mathMoreProgram(module string, real string) string {
	return strings.NewReplacer("MODULE", module, "REAL", real).Replace(mathMoreProgramPattern)
}

// mathMoreReference is JavaScript that computes the true values with BigInt: 256 binary digits
// after the point, so every reference value is right to far more digits than f64 holds.
const mathMoreReference = `
// A reference of many digits: numbers are fractions { n, f } worth n / 2^f with BigInt n, and
// "fixed" numbers are BigInt counts of 2^-WORK.
const WORK = 256n;
const WORK_NUMBER = Number(WORK);
const TINY_EXPONENT = -Math.floor(WORK_NUMBER / 4);
const FIXED_ONE = 1n << WORK;
const referenceView = new DataView(new ArrayBuffer(8));
const bitCount = (n) => (n === 0n ? 0 : n.toString(16).length * 4 - Math.clz32(Number(BigInt.asUintN(32, n >> BigInt((n.toString(16).length - 1) * 4)))) + 28);
const absolute = (n) => (n < 0n ? -n : n);
const shifted = (n, bits) => (bits >= 0 ? n << BigInt(bits) : n >> BigInt(-bits));
const exactOf = (value) => {
  referenceView.setFloat64(0, value);
  const bits = referenceView.getBigUint64(0);
  const biased = Number((bits >> 52n) & 0x7FFn);
  const fraction = bits & 0xFFFFFFFFFFFFFn;
  const significand = biased === 0 ? fraction : fraction | (1n << 52n);
  const exponent = biased === 0 ? -1074 : biased - 1075;
  const signed = bits >> 63n ? -significand : significand;
  return exponent >= 0 ? { n: signed << BigInt(exponent), f: 0 } : { n: signed, f: -exponent };
};
const fractionOfFixed = (fixed) => ({ n: fixed, f: WORK_NUMBER });
const fixedOf = (a) => shifted(a.n, WORK_NUMBER - a.f);
const whole = (count) => ({ n: BigInt(count), f: 0 });
const add = (a, b) => { const f = Math.max(a.f, b.f); return { n: (a.n << BigInt(f - a.f)) + (b.n << BigInt(f - b.f)), f }; };
const negate = (a) => ({ n: -a.n, f: a.f });
const subtract = (a, b) => add(a, negate(b));
const multiply = (a, b) => ({ n: a.n * b.n, f: a.f + b.f });
const halve = (a, times) => { const f = a.f + times; return f >= 0 ? { n: a.n, f } : { n: a.n << BigInt(-f), f: 0 }; };
const divide = (a, b) => { const extra = WORK_NUMBER + 80 + Math.max(0, bitCount(absolute(b.n)) - bitCount(absolute(a.n))); return halve({ n: (a.n << BigInt(extra)) / b.n, f: extra + a.f }, -b.f); };
const magnitudeExponent = (a) => bitCount(absolute(a.n)) - 1 - a.f;
const wholeRoot = (n) => { if (n < 2n) return n; let root = 1n << BigInt((bitCount(n) + 1) >> 1); while (true) { const next = (root + n / root) >> 1n; if (next >= root) return root; root = next; } };
const wholeCubeRoot = (n) => { if (n < 2n) return n; let root = 1n << BigInt(Math.ceil(bitCount(n) / 3) + 1); while (true) { const next = (2n * root + n / (root * root)) / 3n; if (next >= root) return root; root = next; } };
const squareRoot = (a) => { const f = Math.max(0, Math.ceil((a.f - bitCount(a.n)) / 2)) + WORK_NUMBER; return { n: wholeRoot(shifted(a.n, 2 * f - a.f)), f }; };
const cubeRoot = (a) => { const f = Math.max(0, Math.ceil((a.f - bitCount(absolute(a.n))) / 3)) + WORK_NUMBER; const root = wholeCubeRoot(shifted(absolute(a.n), 3 * f - a.f)); return { n: a.n < 0n ? -root : root, f }; };
const arctangentHyperbolicFixed = (ratio) => { const square = (ratio * ratio) >> WORK; let term = ratio; let sum = ratio; for (let index = 3n; term !== 0n && term !== -1n; index += 2n) { term = (term * square) >> WORK; sum += term / index; } return sum; };
const LOGARITHM_OF_2_FIXED = 2n * arctangentHyperbolicFixed(FIXED_ONE / 3n);
// The natural logarithm of a fraction above zero, as a fixed number.
const logarithmFixed = (a) => {
  const bits = bitCount(a.n);
  let exponent = bits - 1 - a.f;
  let significand = shifted(a.n, WORK_NUMBER - (bits - 1));
  if (significand * significand > 2n * FIXED_ONE * FIXED_ONE) { significand >>= 1n; exponent += 1; }
  return 2n * arctangentHyperbolicFixed(((significand - FIXED_ONE) << WORK) / (significand + FIXED_ONE)) + BigInt(exponent) * LOGARITHM_OF_2_FIXED;
};
const LOGARITHM_OF_10_FIXED = logarithmFixed(whole(10));
// e to the power of a fixed number, as a fraction.
const exponentialOfFixed = (fixed) => {
  const count = (2n * fixed + LOGARITHM_OF_2_FIXED) / (2n * LOGARITHM_OF_2_FIXED);
  if (count > 5000n) return { n: 1n << 5000n, f: 0 };
  if (count < -5000n) return { n: 1n, f: 5000 };
  const rest = fixed - count * LOGARITHM_OF_2_FIXED;
  let term = FIXED_ONE; let sum = FIXED_ONE;
  for (let index = 1n; term !== 0n && term !== -1n; index += 1n) { term = ((term * rest) >> WORK) / index; sum += term; }
  return halve({ n: sum, f: WORK_NUMBER }, -Number(count));
};
const isTiny = (value) => Math.abs(value) < 2 ** TINY_EXPONENT;
const one = whole(1);
const signedBy = (value, a) => (value < 0 ? negate(a) : a);
const reference = {
  exp: (x) => exponentialOfFixed(fixedOf(exactOf(x))),
  exp2: (x) => { const a = exactOf(x); return exponentialOfFixed(shifted(a.n * LOGARITHM_OF_2_FIXED, -a.f)); },
  expm1: (x) => { const a = exactOf(x); return isTiny(x) ? add(a, halve(multiply(a, a), 1)) : subtract(exponentialOfFixed(fixedOf(a)), one); },
  log: (x) => fractionOfFixed(logarithmFixed(exactOf(x))),
  log2: (x) => fractionOfFixed((logarithmFixed(exactOf(x)) << WORK) / LOGARITHM_OF_2_FIXED),
  log10: (x) => fractionOfFixed((logarithmFixed(exactOf(x)) << WORK) / LOGARITHM_OF_10_FIXED),
  log1p: (x) => { const a = exactOf(x); return isTiny(x) ? subtract(a, halve(multiply(a, a), 1)) : fractionOfFixed(logarithmFixed(add(one, a))); },
  sinh: (x) => { if (isTiny(x)) return exactOf(x); const fixed = fixedOf(exactOf(x)); return halve(subtract(exponentialOfFixed(fixed), exponentialOfFixed(-fixed)), 1); },
  cosh: (x) => { const a = exactOf(x); if (isTiny(x)) return add(one, halve(multiply(a, a), 1)); const fixed = fixedOf(a); return halve(add(exponentialOfFixed(fixed), exponentialOfFixed(-fixed)), 1); },
  tanh: (x) => { if (isTiny(x)) return exactOf(x); const fixed = fixedOf(exactOf(x)); const up = exponentialOfFixed(fixed); const down = exponentialOfFixed(-fixed); return divide(subtract(up, down), add(up, down)); },
  asinh: (x) => { if (isTiny(x)) return exactOf(x); const a = exactOf(Math.abs(x)); return signedBy(x, fractionOfFixed(logarithmFixed(add(a, squareRoot(add(multiply(a, a), one)))))); },
  acosh: (x) => { const a = exactOf(x); return fractionOfFixed(logarithmFixed(add(a, squareRoot(subtract(multiply(a, a), one))))); },
  atanh: (x) => { if (isTiny(x)) return exactOf(x); const a = exactOf(Math.abs(x)); return signedBy(x, halve(fractionOfFixed(logarithmFixed(divide(add(one, a), subtract(one, a)))), 1)); },
  cbrt: (x) => cubeRoot(exactOf(x)),
  hypot: (x, y) => { const a = exactOf(x); const b = exactOf(y); return squareRoot(add(multiply(a, a), multiply(b, b))); },
  powi: (x, n) => { const power = exponentialOfFixed(logarithmFixed(exactOf(Math.abs(x))) * BigInt(n)); return x < 0 && n % 2 !== 0 ? negate(power) : power; },
  fmod: (x, y) => exactOf(x % y),
  remainder: (x, y) => {
    const a = exactOf(x); const b = exactOf(Math.abs(y)); const f = Math.max(a.f, b.f);
    const left = a.n << BigInt(f - a.f); const right = b.n << BigInt(f - b.f);
    let count = left / right; let rest = left - count * right;
    if (rest < 0n) { rest += right; count -= 1n; }
    if (2n * rest > right || (2n * rest === right && (count & 1n) === 1n)) rest -= right;
    return { n: rest, f };
  },
};
// How far found is from the true value a, in units of the last place of the true value; the
// width is that of f32 when isSingle. Infinity counts as the value one step beyond the largest.
const unitsFrom = (found, a, isSingle) => {
  const lowest = isSingle ? -126 : -1022;
  const highest = isSingle ? 127 : 1023;
  const digits = isSingle ? 23 : 52;
  if (Number.isNaN(found)) return Infinity;
  const size = magnitudeExponent(a);
  let c;
  if (Number.isFinite(found)) c = exactOf(found); else { c = { n: 1n << BigInt(highest + 1), f: 0 }; if (found < 0) c = negate(c); }
  const f = Math.max(c.f, a.f);
  const difference = (c.n << BigInt(f - c.f)) - (a.n << BigInt(f - a.f));
  if (a.n === 0n) return difference === 0n ? 0 : Infinity;
  if (!Number.isFinite(found) && size > highest) return 0;
  const unit = Math.min(Math.max(size, lowest), highest) - digits + f;
  return Number(shifted(difference << 40n, -unit)) / 2 ** 40;
};
`

// mathMoreChecks measures every function over its regions against the true value, in units of
// the last place, and against JavaScript in representable steps; then come the values that the
// standards fix and the results that have to be exact.
const mathMoreChecks = `
const narrow = (value) => (isSingle ? Math.fround(value) : value);
const largest = isSingle ? 3.4028234663852886e38 : Number.MAX_VALUE;
const smallest = isSingle ? 1.401298464324817e-45 : 5e-324;
const smallestNormal = isSingle ? 1.1754943508222875e-38 : 2.2250738585072014e-308;
const epsilon = isSingle ? 2 ** -23 : 2 ** -52;
const randomReal = isSingle ? randomSingle : randomDouble;
const signed = (generate) => () => eitherSign() * generate();
const magnitude = (low, high) => () => magnitudeBetween(low, high);
const range = (low, high) => () => between(low, high);
const pair = (first, second) => () => [first(), second()];
const hyperbolicLimit = isSingle ? 89.5 : 710.5;
const exponentialLimit = isSingle ? 88.73 : 709.79;
const binaryLimit = isSingle ? 128 : 1024;
const binaryFloor = isSingle ? -150 : -1075;
const wholeBetween = (low, high) => () => low + below(high - low + 1);
// What JavaScript has for the functions that Math lacks; remainder only outside its domain.
const javascript = {
  fmod: (x, y) => x % y,
  remainder: (x, y) => (Number.isNaN(x) || Number.isNaN(y) || !Number.isFinite(x) || y === 0 ? NaN : x),
  exp2: (x) => 2 ** x,
  powi: (x, n) => (n === 0 ? 1 : Math.pow(x, n)),
};
const outside = (name, values) => narrow((javascript[name] || Math[name])(...values));
const finite = (...values) => values.every(Number.isFinite);
const domains = {
  fmod: (x, y) => finite(x, y) && y !== 0, remainder: (x, y) => finite(x, y) && y !== 0,
  cbrt: finite, exp2: finite, expm1: finite, sinh: finite, cosh: finite, tanh: finite, asinh: finite, hypot: finite,
  log2: (x) => finite(x) && x > 0, log10: (x) => finite(x) && x > 0, log1p: (x) => finite(x) && x > -1,
  acosh: (x) => finite(x) && x >= 1, atanh: (x) => Math.abs(x) < 1,
  powi: (x, n) => finite(x) && x !== 0,
};
const logarithmRegions = [
  ['(0, 4]', range(0, 4)], ['beside 1', () => 1 + eitherSign() * magnitudeBetween(epsilon / 2, 0.5)], ['the whole range', magnitude(smallest, largest)],
  ['below the normal numbers', range(0, smallestNormal)], ['any bit pattern', randomReal],
];
const regions = {
  fmod: [
    ['magnitudes of any size', pair(signed(magnitude(smallest, largest)), signed(magnitude(smallest, largest)))], ['x up to 1e6 times y', () => { const y = eitherSign() * magnitudeBetween(1e-3, 1e3); return [y * between(-1e6, 1e6), y]; }],
    ['whole numbers', pair(wholeBetween(-1000, 1000), wholeBetween(1, 50))], ['below the normal numbers', pair(signed(magnitude(smallest, smallestNormal * 8)), signed(magnitude(smallest, smallestNormal * 8)))],
    ['multiples and halves', () => { const y = narrow(magnitudeBetween(1e-3, 1e3)); return [y * (below(4000) - 2000) / 2, y]; }], ['any bit patterns', pair(randomReal, randomReal)],
  ],
  cbrt: [['any magnitude', signed(magnitude(smallest, largest))], ['[-10, 10]', range(-10, 10)], ['below the normal numbers', signed(range(0, smallestNormal))], ['cubes of whole numbers', () => (below(4001) - 2000) ** 3], ['any bit pattern', randomReal]],
  exp2: [['the whole finite range', range(binaryFloor - 2, binaryLimit + 2)], ['[-1, 1]', range(-1, 1)], ['magnitude 1e-20 to 1', signed(magnitude(1e-20, 1))], ['beside whole numbers', () => below(2 * binaryLimit) - binaryLimit + eitherSign() * magnitudeBetween(1e-17, 0.01)],
    ['whole numbers', wholeBetween(binaryFloor - 2, binaryLimit + 2)], ['results below the normal numbers', range(binaryFloor - 1, binaryFloor + 55)], ['any bit pattern', randomReal]],
  expm1: [['[-1, 1]', range(-1, 1)], ['magnitude 1e-20 to 1', signed(magnitude(1e-20, 1))], ['[-40, 40]', range(-40, 40)], ['the whole finite range', range(-60, exponentialLimit + 1)], ['beside the overflow', range(exponentialLimit - 1, exponentialLimit + 0.01)], ['any bit pattern', randomReal]],
  log2: logarithmRegions.concat([['powers of two', () => 2 ** (below(binaryLimit - binaryFloor) + binaryFloor)]]),
  log10: logarithmRegions.concat([['powers of ten', () => Number('1e' + (below(isSingle ? 11 : 23)))]]),
  log1p: [['magnitude 1e-20 to 1', () => { const x = eitherSign() * magnitudeBetween(1e-20, 1); return x <= -1 ? -0.5 : x; }], ['[-1, 10]', range(-1, 10)], ['beside -1', () => -1 + magnitudeBetween(epsilon, 0.5)], ['the whole range', magnitude(smallest, largest)],
    ['beside the two ends of the short path', () => (below(2) === 0 ? 0.41421356 : -0.29289322) + between(-0.001, 0.001)], ['any bit pattern', randomReal]],
  sinh: [['[-1, 1]', range(-1, 1)], ['magnitude 1e-10 to 1', signed(magnitude(1e-10, 1))], ['[-40, 40]', range(-40, 40)], ['magnitude 1 to the overflow', signed(magnitude(1, hyperbolicLimit))], ['beside the overflow', signed(range(hyperbolicLimit - 1.5, hyperbolicLimit))], ['any bit pattern', randomReal]],
  tanh: [['[-1, 1]', range(-1, 1)], ['magnitude 1e-20 to 30', signed(magnitude(1e-20, 30))], ['[-25, 25]', range(-25, 25)], ['beside the changes of method', () => eitherSign() * ((below(2) === 0 ? 0.5493 : 0.2554) + between(-0.001, 0.001))], ['any bit pattern', randomReal]],
  asinh: [['[-3, 3]', range(-3, 3)], ['magnitude 1e-10 to 1', signed(magnitude(1e-10, 1))], ['any magnitude', signed(magnitude(smallest, largest))], ['beside the changes of method', () => eitherSign() * [2, 2 ** 28, 2 ** -28][below(3)] * between(0.99, 1.01)], ['any bit pattern', randomReal]],
  acosh: [['[1, 3]', range(1, 3)], ['just above 1', () => 1 + magnitudeBetween(epsilon, 1)], ['any size', magnitude(1, largest)], ['beside the changes of method', () => [2, 2 ** 28][below(2)] * between(0.99, 1.01)], ['any bit pattern', randomReal]],
  atanh: [['(-1, 1)', range(-1, 1)], ['magnitude 1e-20 to 1', signed(magnitude(1e-20, 0.999))], ['beside 1 and -1', () => eitherSign() * (1 - magnitudeBetween(epsilon / 2, 0.5))], ['beside one half', signed(range(0.49, 0.51))], ['any bit pattern', randomReal]],
  hypot: [
    ['[-10, 10] squared', pair(range(-10, 10), range(-10, 10))], ['magnitudes of any size', pair(signed(magnitude(smallest, largest)), signed(magnitude(smallest, largest)))],
    ['magnitudes alike', () => { const x = eitherSign() * magnitudeBetween(smallestNormal, largest / 4); return [x, x * between(0.25, 4)]; }], ['beside the overflow', pair(magnitude(largest / 8, largest), magnitude(largest / 8, largest))],
    ['below the normal numbers', pair(magnitude(smallest, smallestNormal * 4), magnitude(smallest, smallestNormal * 4))], ['whole numbers', pair(wholeBetween(-3000, 3000), wholeBetween(-3000, 3000))], ['any bit patterns', pair(randomReal, randomReal)],
  ],
  powi: [
    ['x in [-10, 10], n in [-40, 40]', pair(range(-10, 10), wholeBetween(-40, 40))], ['any x, n in [-8, 8]', pair(signed(magnitude(smallest, largest)), wholeBetween(-8, 8))],
    ['x beside 1, any n', pair(() => 1 + eitherSign() * magnitudeBetween(epsilon, 1e-3), () => eitherSign() * Math.round(magnitudeBetween(1, 2 ** 31 - 1)))],
    ['beside the overflow', () => { const n = eitherSign() * (2 + below(3000)); return [2 ** (between(binaryLimit - 2, binaryLimit + 0.01) / n), n]; }],
    ['results below the normal numbers', () => { const n = eitherSign() * (2 + below(3000)); return [2 ** (between(binaryFloor - 2, binaryFloor + 55) / n), n]; }],
    ['n beyond 4096', () => { const n = eitherSign() * (4097 + below(1 << 24)); return [2 ** (between(binaryFloor + 2, binaryLimit - 1) / n), n]; }],
    ['the smallest and largest n', pair(() => 1 + eitherSign() * magnitudeBetween(epsilon, 3e-7), () => [-2147483648, 2147483647, -2147483647, 2147483646][below(4)])],
  ],
};
regions.remainder = regions.fmod.concat([['halfway between multiples', () => { const y = narrow(eitherSign() * magnitudeBetween(1e-3, 1e3)); return [y * (below(4000) - 2000 + 0.5), y]; }]]);
regions.cosh = regions.sinh;
const worst = {};
const worstSteps = {};
const lines = [];
const measure = (name, label, count, generate) => {
  const allowed = mostUnits[name];
  let most = 0; let mostAt = []; let different = 0;
  for (let index = 0; index < count; index += 1) {
    const generated = generate(index);
    const values = (Array.isArray(generated) ? generated : [generated]).map((value, position) => (name === 'powi' && position === 1 ? value : narrow(value)));
    const found = exports[name](...values);
    let units = 0;
    if (domains[name](...values)) {
      units = Math.abs(unitsFrom(found, reference[name](...values), isSingle));
      const steps = name === 'remainder' ? 0 : stepsBetween(found, outside(name, values), isSingle);
      worstSteps[name] = Math.max(worstSteps[name] || 0, steps);
      if (steps > mostSteps) assert.fail(name + '(' + values.join(', ') + ') is ' + found + ', JavaScript has ' + outside(name, values) + ': ' + steps + ' steps apart (' + label + ')');
    } else if (!Object.is(found, outside(name, values))) units = Infinity;
    if (units > 0.5) different += 1;
    if (units > most) { most = units; mostAt = values; }
    if (units > allowed) assert.fail(name + '(' + values.join(', ') + ') is ' + found + ', ' + units + ' units of the last place from the true value (' + label + ')');
  }
  worst[name] = Math.max(worst[name] || 0, most);
  lines.push(name.padEnd(10) + label.padEnd(40) + String(count).padStart(7) + ' samples, ' + String(different).padStart(5) + ' not nearest, at most ' + most.toFixed(4) + (most === 0 ? '' : ' at ' + mostAt.join(', ')));
};
for (const name of Object.keys(regions)) for (const [label, generate] of regions[name]) measure(name, label, sampleCount, generate);
console.log(lines.join('\n') + '\nmost units of the last place from the true value: ' + JSON.stringify(worst, (key, value) => (typeof value === 'number' ? Number(value.toFixed(4)) : value)) + '\nmost steps from JavaScript: ' + JSON.stringify(worstSteps));

// Values that are fixed by IEEE 754 and by Annex F of C99.
const inf = Infinity;
const lowestExponent = isSingle ? -149 : -1074;
for (const [name, values, wanted] of [
  ['fmod', [5, 3], 2], ['fmod', [-5, 3], -2], ['fmod', [5, -3], 2], ['fmod', [-5, -3], -2], ['fmod', [5.5, 2], 1.5], ['fmod', [0, 3], 0], ['fmod', [-0, 3], -0], ['fmod', [6, 3], 0], ['fmod', [-6, 3], -0], ['fmod', [3, inf], 3], ['fmod', [-3, -inf], -3],
  ['fmod', [inf, 3], NaN], ['fmod', [-inf, 3], NaN], ['fmod', [3, 0], NaN], ['fmod', [3, -0], NaN], ['fmod', [0, 0], NaN], ['fmod', [NaN, 3], NaN], ['fmod', [3, NaN], NaN], ['fmod', [inf, inf], NaN],
  ['fmod', [largest, smallest], 0], ['fmod', [-largest, smallest], -0], ['fmod', [smallest, largest], smallest], ['fmod', [largest, largest], 0], ['fmod', [3 * smallest, 2 * smallest], smallest],
  ['remainder', [5, 3], -1], ['remainder', [4, 3], 1], ['remainder', [-5, 3], 1], ['remainder', [5, -3], -1], ['remainder', [5, 2], 1], ['remainder', [7, 2], -1], ['remainder', [3, 2], -1], ['remainder', [1, 2], 1], ['remainder', [-1, 2], -1], ['remainder', [-3, 2], 1],
  ['remainder', [6, 3], 0], ['remainder', [-6, 3], -0], ['remainder', [0, 3], 0], ['remainder', [-0, 3], -0], ['remainder', [3, inf], 3], ['remainder', [-3, -inf], -3], ['remainder', [inf, 3], NaN], ['remainder', [3, 0], NaN], ['remainder', [0, 0], NaN],
  ['remainder', [NaN, 3], NaN], ['remainder', [3, NaN], NaN], ['remainder', [largest, largest], 0], ['remainder', [-largest, largest], -0], ['remainder', [largest, smallest], 0], ['remainder', [3 * smallest, 2 * smallest], -smallest],
  ['remainder', [5 * smallest, 2 * smallest], smallest], ['remainder', [smallest, largest], smallest], ['remainder', [largest, largest / 2], 0],
  ['cbrt', [0], 0], ['cbrt', [-0], -0], ['cbrt', [inf], inf], ['cbrt', [-inf], -inf], ['cbrt', [NaN], NaN], ['cbrt', [27], 3], ['cbrt', [-8], -2], ['cbrt', [1], 1], ['cbrt', [0.125], 0.5],
  ['exp2', [0], 1], ['exp2', [-0], 1], ['exp2', [inf], inf], ['exp2', [-inf], 0], ['exp2', [NaN], NaN], ['exp2', [1], 2], ['exp2', [-1], 0.5], ['exp2', [10], 1024], ['exp2', [binaryLimit], inf], ['exp2', [largest], inf], ['exp2', [-largest], 0],
  ['exp2', [lowestExponent], smallest], ['exp2', [lowestExponent - 1], 0],
  ['expm1', [0], 0], ['expm1', [-0], -0], ['expm1', [inf], inf], ['expm1', [-inf], -1], ['expm1', [NaN], NaN], ['expm1', [largest], inf], ['expm1', [-largest], -1], ['expm1', [smallest], smallest], ['expm1', [-smallest], -smallest],
  ['log2', [1], 0], ['log2', [0], -inf], ['log2', [-0], -inf], ['log2', [-1], NaN], ['log2', [-smallest], NaN], ['log2', [inf], inf], ['log2', [-inf], NaN], ['log2', [NaN], NaN], ['log2', [8], 3], ['log2', [0.25], -2], ['log2', [smallest], lowestExponent],
  ['log10', [1], 0], ['log10', [0], -inf], ['log10', [-0], -inf], ['log10', [-1], NaN], ['log10', [inf], inf], ['log10', [-inf], NaN], ['log10', [NaN], NaN], ['log10', [10], 1], ['log10', [100], 2], ['log10', [1000], 3],
  ['log1p', [0], 0], ['log1p', [-0], -0], ['log1p', [-1], -inf], ['log1p', [-2], NaN], ['log1p', [-1 - epsilon], NaN], ['log1p', [inf], inf], ['log1p', [-inf], NaN], ['log1p', [NaN], NaN], ['log1p', [smallest], smallest], ['log1p', [-smallest], -smallest],
  ['sinh', [0], 0], ['sinh', [-0], -0], ['sinh', [inf], inf], ['sinh', [-inf], -inf], ['sinh', [NaN], NaN], ['sinh', [largest], inf], ['sinh', [-largest], -inf], ['sinh', [smallest], smallest], ['sinh', [-smallest], -smallest],
  ['cosh', [0], 1], ['cosh', [-0], 1], ['cosh', [inf], inf], ['cosh', [-inf], inf], ['cosh', [NaN], NaN], ['cosh', [largest], inf], ['cosh', [-largest], inf], ['cosh', [smallest], 1],
  ['tanh', [0], 0], ['tanh', [-0], -0], ['tanh', [inf], 1], ['tanh', [-inf], -1], ['tanh', [NaN], NaN], ['tanh', [largest], 1], ['tanh', [-largest], -1], ['tanh', [smallest], smallest], ['tanh', [-smallest], -smallest],
  ['asinh', [0], 0], ['asinh', [-0], -0], ['asinh', [inf], inf], ['asinh', [-inf], -inf], ['asinh', [NaN], NaN], ['asinh', [smallest], smallest], ['asinh', [-smallest], -smallest],
  ['acosh', [1], 0], ['acosh', [0.5], NaN], ['acosh', [1 - epsilon / 2], NaN], ['acosh', [0], NaN], ['acosh', [-1], NaN], ['acosh', [-2], NaN], ['acosh', [inf], inf], ['acosh', [-inf], NaN], ['acosh', [NaN], NaN],
  ['atanh', [0], 0], ['atanh', [-0], -0], ['atanh', [1], inf], ['atanh', [-1], -inf], ['atanh', [1 + epsilon], NaN], ['atanh', [-2], NaN], ['atanh', [inf], NaN], ['atanh', [-inf], NaN], ['atanh', [NaN], NaN], ['atanh', [smallest], smallest], ['atanh', [-smallest], -smallest],
  ['hypot', [3, 4], 5], ['hypot', [-3, 4], 5], ['hypot', [4, -3], 5], ['hypot', [0, 0], 0], ['hypot', [-0, -0], 0], ['hypot', [0, -5], 5], ['hypot', [-5, -0], 5], ['hypot', [inf, NaN], inf], ['hypot', [NaN, -inf], inf], ['hypot', [-inf, 1], inf], ['hypot', [1, inf], inf],
  ['hypot', [NaN, 1], NaN], ['hypot', [1, NaN], NaN], ['hypot', [NaN, NaN], NaN], ['hypot', [largest, largest], inf], ['hypot', [largest, 0], largest], ['hypot', [smallest, 0], smallest], ['hypot', [smallest, smallest], smallest],
  ['hypot', [3 * smallest, 4 * smallest], 5 * smallest], ['hypot', [largest, smallest], largest],
  ['powi', [NaN, 0], 1], ['powi', [inf, 0], 1], ['powi', [0, 0], 1], ['powi', [NaN, 1], NaN], ['powi', [NaN, 2], NaN], ['powi', [NaN, -3], NaN], ['powi', [2, 10], 1024], ['powi', [2, -2], 0.25], ['powi', [-2, 3], -8], ['powi', [-2, 2], 4], ['powi', [10, 2], 100], ['powi', [3, -1], 1 / 3],
  ['powi', [0, 3], 0], ['powi', [-0, 3], -0], ['powi', [-0, 2], 0], ['powi', [0, -3], inf], ['powi', [-0, -3], -inf], ['powi', [-0, -2], inf], ['powi', [inf, 2], inf], ['powi', [inf, -2], 0], ['powi', [-inf, 3], -inf], ['powi', [-inf, 2], inf], ['powi', [-inf, -3], -0], ['powi', [-inf, -2], 0],
  ['powi', [1, 2147483647], 1], ['powi', [1, -2147483648], 1], ['powi', [-1, 2147483647], -1], ['powi', [-1, -2147483648], 1], ['powi', [-1, -2147483647], -1], ['powi', [2, -2147483648], 0], ['powi', [0.5, -2147483648], inf], ['powi', [-2, 2147483647], -inf], ['powi', [-0.5, 2147483647], -0],
  ['powi', [-2, -2147483647], -0], ['powi', [2, binaryLimit], inf], ['powi', [2, binaryLimit - 1], 2 ** (binaryLimit - 1)], ['powi', [2, lowestExponent], smallest], ['powi', [2, lowestExponent - 1], 0], ['powi', [0.5, -lowestExponent], smallest],
  ['powi', [largest, 1], largest], ['powi', [largest, 2], inf], ['powi', [largest, -1], 1 / largest], ['powi', [smallest, 2], 0], ['powi', [smallest, -1], inf], ['powi', [-smallest, 3], -0], ['powi', [-smallest, -3], -inf],
]) same(exports[name](...values.map((value, position) => (name === 'powi' && position === 1 ? value : narrow(value)))), narrow(wanted), name + '(' + values.join(', ') + ')');

// Results that have to be exact.
for (let exponent = lowestExponent; exponent < binaryLimit; exponent += 1) {
  same(exports.exp2(exponent), 2 ** exponent, 'exp2(' + exponent + ')');
  same(exports.log2(2 ** exponent), exponent, 'log2 of 2 to the power ' + exponent);
  same(exports.powi(2, exponent), 2 ** exponent, 'powi(2, ' + exponent + ')');
  same(exports.powi(0.5, -exponent), 2 ** exponent, 'powi(0.5, ' + -exponent + ')');
}
for (let root = -(isSingle ? 200 : 2000); root <= (isSingle ? 200 : 2000); root += 1) {
  same(exports.cbrt(root ** 3) + 0, root + 0, 'the cube root of the cube of ' + root);
  same(exports.hypot(3 * root, 4 * root), 5 * Math.abs(root), 'hypot(3, 4) times ' + root);
}
for (let power = 0; power <= (isSingle ? 10 : 22); power += 1) same(exports.log10(Number('1e' + power)), power, 'log10 of 10 to the power ' + power);
// fmod and remainder against whole numbers, where the answer is plain arithmetic.
for (let round = 0; round < 20000; round += 1) {
  const left = below(2000001) - 1000000;
  const right = (1 + below(5000)) * eitherSign();
  const scale = 2 ** (below(41) - 20);
  same(exports.fmod(left * scale, right * scale) + 0, (left % right) * scale + 0, 'fmod(' + left + ', ' + right + ') times ' + scale);
  let nearest = Math.round(left / right);
  if (Math.abs(left / right - Math.trunc(left / right)) === 0.5 && nearest % 2 !== 0) nearest -= 1;
  const wanted = (left - nearest * right) * scale;
  same(exports.remainder(left * scale, right * scale) + 0, wanted + 0, 'remainder(' + left + ', ' + right + ') times ' + scale);
  const product = exports.fmod(left * scale, right * scale);
  assert.ok(product === 0 || Math.sign(product) === Math.sign(left), 'fmod has the sign of its first argument');
}
`

// mathMoreScript puts the script of one module together. mostUnits holds, for every function,
// the largest distance from the true value that is accepted; mostSteps is the largest distance
// from the result of JavaScript.
func mathMoreScript(isSingle bool, mostUnits string, mostSteps string) string {
	width := "const isSingle = false;\n"
	if isSingle {
		width = "const isSingle = true;\n"
	}
	bounds := "const sampleCount = 4000;\nconst mostUnits = " + mostUnits + ";\nconst mostSteps = " + mostSteps + ";\n"
	return sampling + width + bounds + mathMoreReference + mathMoreChecks
}

// The functions added to math64.bokki against the true value: fmod and remainder are exact,
// the others stay below one unit of the last place. JavaScript itself is up to two units off
// (its tanh, for one), hence the three steps.
func TestMath64More(test *testing.T) {
	test.Parallel()
	runProgram(test, mathMoreProgram("math64.bokki", "f64"), mathMoreScript(false, "{ fmod: 0, remainder: 0, cbrt: 0.7, exp2: 0.9, expm1: 0.85, log2: 0.8, log10: 0.72, log1p: 0.9, sinh: 0.6, cosh: 0.56, tanh: 0.6, asinh: 0.87, acosh: 0.85, atanh: 0.87, hypot: 1, powi: 0.76 }", "3"))
}

// The functions added to math.bokki against the true value: the nearest f32 but for a few
// results that lie almost halfway between two. powi beyond the power 4096 goes through the
// exponential and the logarithm and is a little further off.
func TestMathMore(test *testing.T) {
	test.Parallel()
	runProgram(test, mathMoreProgram("math.bokki", "f32"), mathMoreScript(true, "{ fmod: 0, remainder: 0, cbrt: 0.5003, exp2: 0.5003, expm1: 0.5003, log2: 0.5003, log10: 0.5003, log1p: 0.5003, sinh: 0.5003, cosh: 0.5003, tanh: 0.5003, asinh: 0.5003, acosh: 0.5003, atanh: 0.5003, hypot: 0.5003, powi: 0.52 }", "1"))
}
