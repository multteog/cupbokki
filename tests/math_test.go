package tests

import (
	"strings"
	"testing"
)

const mathProgramPattern = `
import math "MODULE";
export REAL sin(REAL x) { return math.sin(x); }
export REAL cos(REAL x) { return math.cos(x); }
export REAL tan(REAL x) { return math.tan(x); }
export REAL asin(REAL x) { return math.asin(x); }
export REAL acos(REAL x) { return math.acos(x); }
export REAL atan(REAL x) { return math.atan(x); }
export REAL atan2(REAL y, REAL x) { return math.atan2(y, x); }
export REAL exp(REAL x) { return math.exp(x); }
export REAL log(REAL x) { return math.log(x); }
export REAL pow(REAL x, REAL y) { return math.pow(x, y); }
`

func mathProgram(module string, real string) string {
	return strings.NewReplacer("MODULE", module, "REAL", real).Replace(mathProgramPattern)
}

// mathScript is the JavaScript that checks one of the two modules. JavaScript's Math is the
// reference: for f32 its result rounded to f32. The reference of pow follows IEEE 754 where
// JavaScript does not: 1 to any power and -1 to an infinite power are 1.
func mathScript(isSingle bool, mostSteps string, mostStepsOfArctangentOfTwo string) string {
	width := "const isSingle = false;\n"
	if isSingle {
		width = "const isSingle = true;\n"
	}
	bounds := "const mostSteps = " + mostSteps + ";\nconst mostStepsOfArctangentOfTwo = " + mostStepsOfArctangentOfTwo + ";\n"
	return sampling + width + bounds + mathChecks
}

const mathChecks = `
const narrow = (value) => (isSingle ? Math.fround(value) : value);
const epsilon = isSingle ? 2 ** -23 : 2 ** -52;
const largest = isSingle ? 3.4028234663852886e38 : Number.MAX_VALUE;
const smallest = isSingle ? 1.401298464324817e-45 : 5e-324;
const smallestNormal = isSingle ? 1.1754943508222875e-38 : 2.2250738585072014e-308;
const randomReal = isSingle ? randomSingle : randomDouble;
const sampleCount = 20000;
const referencePower = (x, y) => {
  if (y === 0 || x === 1) return 1;
  if (Math.abs(x) === 1 && Math.abs(y) === Infinity) return 1;
  return Math.pow(x, y);
};
const reference = (name, values) => narrow(name === 'pow' ? referencePower(...values) : Math[name](...values));
const isSpecial = (value) => Number.isNaN(value) || !Number.isFinite(value) || value === 0;
const worst = {};
const lines = [];
// Every sample has to be within the allowed number of representable values of the reference, and
// exactly the reference when that is a zero, an infinity or NaN.
const measure = (name, label, count, generate) => {
  const allowed = name === 'atan2' ? mostStepsOfArctangentOfTwo : mostSteps;
  let most = 0;
  let mostAt = [];
  let different = 0;
  for (let index = 0; index < count; index += 1) {
    const generated = generate(index);
    const values = (Array.isArray(generated) ? generated : [generated]).map(narrow);
    const found = exports[name](...values);
    const wanted = reference(name, values);
    const steps = stepsBetween(found, wanted, isSingle);
    if (steps !== 0) different += 1;
    if (steps > most) { most = steps; mostAt = values; }
    const isRefused = steps > allowed || (steps !== 0 && isSpecial(wanted));
    if (isRefused) assert.fail(name + '(' + values.join(', ') + ') is ' + found + ', the reference is ' + wanted + ': ' + steps + ' steps apart (' + label + ')');
  }
  worst[name] = Math.max(worst[name] || 0, most);
  lines.push(name.padEnd(6) + label.padEnd(34) + String(count).padStart(7) + ' samples, ' + String(different).padStart(5) + ' differ, at most ' + most + (most === 0 ? '' : ' at ' + mostAt.join(', ')));
};
const pair = (first, second) => () => [first(), second()];
const specials = [0, -0, 1, -1, 0.5, -0.5, 2, -2, 3, -3, 4, 2.5, -2.5, 1.5, -1.5, 0.25, Infinity, -Infinity, NaN, smallest, -smallest, largest, -largest, smallestNormal, 1e-10, 1e-30, 1e30, 1e10,
  Math.PI, -Math.PI, Math.PI / 2, -Math.PI / 2, Math.PI / 4, 3 * Math.PI / 4, 2 * Math.PI, 1 - epsilon / 2, 1 + epsilon, -1 - epsilon, 709.78, 710, -745.13, -746, 88.72, 88.73, -103.97, -104, -150, 1000, -1000,
  1024, -1075, 128, -150, 1e22, 1647099, 1647100, 16777216, 16777217, 2 ** 31, 2 ** 53, 2 ** 53 + 2, 2 ** 64, 2 ** 65, 0.975, 0.6744, 0.4375, 0.6875, 1.1875, 2.4375, 2 ** 66, 2 ** -26, 2 ** -27, 2 ** -28, 0.41421356, 2.41421356, 1e-5, 7, -7, 1e5];
const halfPi = Math.PI / 2;
const angles = [
  ['special values', specials.length, (index) => specials[index]],
  ['[-pi/4, pi/4]', sampleCount, () => between(-Math.PI / 4, Math.PI / 4)],
  ['[-10, 10]', sampleCount, () => between(-10, 10)],
  ['magnitude 1e-30 to 1e6', sampleCount, () => eitherSign() * magnitudeBetween(1e-30, 1.7e6)],
  ['magnitude 1e6 to the largest', sampleCount, () => eitherSign() * magnitudeBetween(1.6e6, largest)],
  ['any bit pattern', sampleCount, randomReal],
  ['beside multiples of pi/2', sampleCount, (index) => (index - sampleCount / 2) * halfPi * (1 + (uniform() - 0.5) * 1e-12)],
  ['multiples of pi/2', sampleCount, (index) => (index - sampleCount / 2) * halfPi],
  ['large multiples of pi/2', sampleCount, () => Math.round(magnitudeBetween(1, 1e15)) * halfPi],
  ['beside the reduction limit', sampleCount, () => eitherSign() * between(1647000, 1647200)],
];
for (const name of ['sin', 'cos', 'tan']) for (const [label, count, generate] of angles) measure(name, label, count, generate);
for (const name of ['asin', 'acos']) {
  measure(name, 'special values', specials.length, (index) => specials[index]);
  measure(name, '[-1, 1]', sampleCount, () => between(-1, 1));
  measure(name, 'magnitude 1e-30 to 1', sampleCount, () => eitherSign() * magnitudeBetween(1e-30, 1));
  measure(name, 'beside 1 and -1', sampleCount, () => eitherSign() * (1 - magnitudeBetween(1e-17, 0.6)));
  measure(name, 'beside one half', sampleCount, () => eitherSign() * between(0.49, 0.51));
  measure(name, 'any bit pattern', sampleCount, randomReal);
}
measure('atan', 'special values', specials.length, (index) => specials[index]);
measure('atan', '[-3, 3]', sampleCount, () => between(-3, 3));
measure('atan', 'magnitude 1e-30 to 1e30', sampleCount, () => eitherSign() * magnitudeBetween(1e-30, 1e30));
measure('atan', 'any bit pattern', sampleCount, randomReal);
measure('atan2', 'pairs of special values', specials.length * specials.length, (index) => [specials[index % specials.length], specials[Math.floor(index / specials.length)]]);
measure('atan2', '[-3, 3] squared', sampleCount, pair(() => between(-3, 3), () => between(-3, 3)));
measure('atan2', 'magnitudes 1e-30 to 1e30', sampleCount, pair(() => eitherSign() * magnitudeBetween(1e-30, 1e30), () => eitherSign() * magnitudeBetween(1e-30, 1e30)));
measure('atan2', 'any bit patterns', sampleCount, pair(randomReal, randomReal));
measure('atan2', 'all around the circle', sampleCount, (index) => { const angle = index * 2 * Math.PI / sampleCount; const radius = magnitudeBetween(1e-20, 1e20); return [radius * Math.sin(angle), radius * Math.cos(angle)]; });
const overflow = isSingle ? 88.72283905206835 : 709.782712893384;
const underflow = isSingle ? -103.97207708399179 : -745.1332191019411;
measure('exp', 'special values', specials.length, (index) => specials[index]);
measure('exp', '[-1, 1]', sampleCount, () => between(-1, 1));
measure('exp', 'the whole finite range', sampleCount, () => between(underflow - 2, overflow + 2));
measure('exp', 'magnitude 1e-30 to 800', sampleCount, () => eitherSign() * magnitudeBetween(1e-30, 800));
measure('exp', 'results below the normal numbers', sampleCount, () => between(underflow - 1, underflow + 37));
measure('exp', 'beside the overflow', sampleCount, () => overflow + between(-0.01, 0.01));
measure('exp', 'any bit pattern', sampleCount, randomReal);
measure('log', 'special values', specials.length, (index) => specials[index]);
measure('log', '(0, 4]', sampleCount, () => between(0, 4));
measure('log', 'beside 1', sampleCount, () => 1 + eitherSign() * magnitudeBetween(1e-17, 0.5));
measure('log', 'the whole range', sampleCount, () => magnitudeBetween(smallest, largest));
measure('log', 'below the normal numbers', sampleCount, () => between(0, smallestNormal));
measure('log', 'any bit pattern', sampleCount, randomReal);
const largestBinaryExponent = isSingle ? 128 : 1024;
const smallestBinaryExponent = isSingle ? -149 : -1074;
measure('pow', 'pairs of special values', specials.length * specials.length, (index) => [specials[index % specials.length], specials[Math.floor(index / specials.length)]]);
measure('pow', 'x in (0, 10], y in [-10, 10]', sampleCount, pair(() => between(0, 10), () => between(-10, 10)));
measure('pow', 'any x above 0, y up to 1000', sampleCount, pair(() => magnitudeBetween(smallest, largest), () => eitherSign() * magnitudeBetween(1e-5, 1e3)));
measure('pow', 'x beside 1, large y', sampleCount, pair(() => 1 + eitherSign() * magnitudeBetween(4 * epsilon, 1e-3), () => eitherSign() * magnitudeBetween(1, isSingle ? 1e9 : 1e18)));
measure('pow', 'x in [-10, 10], whole y', sampleCount, pair(() => between(-10, 10), () => Math.round(between(-40, 40))));
measure('pow', 'x in [-10, 10], y in [-5, 5]', sampleCount, pair(() => between(-10, 10), () => between(-5, 5)));
measure('pow', 'any bit patterns', sampleCount, pair(randomReal, randomReal));
measure('pow', 'beside the overflow', sampleCount, () => { const x = magnitudeBetween(1.5, 1e10); return [x, between(largestBinaryExponent - 1, largestBinaryExponent + 0.001) / Math.log2(x)]; });
measure('pow', 'results below the normal numbers', sampleCount, () => { const x = magnitudeBetween(1.5, 1e10); return [x, between(smallestBinaryExponent - 2, smallestBinaryExponent + 55) / Math.log2(x)]; });
measure('pow', 'powers of two', 4000, (index) => [2, index - 2000]);

// Values that are fixed by IEEE 754, whatever the reference says.
const halfTurn = narrow(Math.PI);
const quarterTurn = narrow(Math.PI / 2);
for (const [name, values, wanted] of [
  ['sin', [0], 0], ['sin', [-0], -0], ['sin', [Infinity], NaN], ['sin', [-Infinity], NaN], ['sin', [NaN], NaN],
  ['cos', [0], 1], ['cos', [-0], 1], ['cos', [Infinity], NaN], ['cos', [NaN], NaN],
  ['tan', [0], 0], ['tan', [-0], -0], ['tan', [-Infinity], NaN], ['tan', [NaN], NaN],
  ['asin', [0], 0], ['asin', [-0], -0], ['asin', [1], quarterTurn], ['asin', [-1], -quarterTurn], ['asin', [1 + epsilon], NaN], ['asin', [-2], NaN], ['asin', [Infinity], NaN], ['asin', [NaN], NaN],
  ['acos', [1], 0], ['acos', [-1], halfTurn], ['acos', [0], quarterTurn], ['acos', [1 + epsilon], NaN], ['acos', [-Infinity], NaN], ['acos', [NaN], NaN],
  ['atan', [0], 0], ['atan', [-0], -0], ['atan', [Infinity], quarterTurn], ['atan', [-Infinity], -quarterTurn], ['atan', [NaN], NaN],
  ['atan2', [0, 1], 0], ['atan2', [-0, 1], -0], ['atan2', [0, -1], halfTurn], ['atan2', [-0, -1], -halfTurn], ['atan2', [0, 0], 0], ['atan2', [-0, 0], -0], ['atan2', [0, -0], halfTurn], ['atan2', [-0, -0], -halfTurn],
  ['atan2', [1, 0], quarterTurn], ['atan2', [-1, -0], -quarterTurn], ['atan2', [Infinity, Infinity], narrow(Math.PI / 4)], ['atan2', [-Infinity, -Infinity], narrow(-3 * Math.PI / 4)],
  ['atan2', [1, Infinity], 0], ['atan2', [-1, Infinity], -0], ['atan2', [1, -Infinity], halfTurn], ['atan2', [-Infinity, 1], -quarterTurn], ['atan2', [NaN, 1], NaN], ['atan2', [1, NaN], NaN],
  ['exp', [0], 1], ['exp', [-0], 1], ['exp', [Infinity], Infinity], ['exp', [-Infinity], 0], ['exp', [NaN], NaN], ['exp', [largest], Infinity], ['exp', [-largest], 0],
  ['log', [1], 0], ['log', [0], -Infinity], ['log', [-0], -Infinity], ['log', [-1], NaN], ['log', [-smallest], NaN], ['log', [Infinity], Infinity], ['log', [-Infinity], NaN], ['log', [NaN], NaN],
  ['pow', [NaN, 0], 1], ['pow', [NaN, -0], 1], ['pow', [1, NaN], 1], ['pow', [1, Infinity], 1], ['pow', [-1, Infinity], 1], ['pow', [-1, -Infinity], 1], ['pow', [NaN, 1], NaN], ['pow', [2, NaN], NaN],
  ['pow', [0, 3], 0], ['pow', [-0, 3], -0], ['pow', [-0, 2], 0], ['pow', [-0, 0.5], 0], ['pow', [0, -3], Infinity], ['pow', [-0, -3], -Infinity], ['pow', [-0, -2], Infinity], ['pow', [-0, -0.5], Infinity],
  ['pow', [Infinity, 2], Infinity], ['pow', [Infinity, -2], 0], ['pow', [-Infinity, 3], -Infinity], ['pow', [-Infinity, 2], Infinity], ['pow', [-Infinity, -3], -0], ['pow', [-Infinity, -2], 0], ['pow', [-Infinity, 0.5], Infinity],
  ['pow', [0.5, Infinity], 0], ['pow', [0.5, -Infinity], Infinity], ['pow', [2, Infinity], Infinity], ['pow', [2, -Infinity], 0], ['pow', [-2, Infinity], Infinity], ['pow', [-0.5, Infinity], 0],
  ['pow', [-2, 0.5], NaN], ['pow', [-2, -1.5], NaN], ['pow', [-smallest, 0.5], NaN], ['pow', [-8, 3], -512], ['pow', [-8, 2], 64], ['pow', [-2, -3], -0.125], ['pow', [-1, 3], -1], ['pow', [-1, 4], 1], ['pow', [-1, 0.5], NaN],
  ['pow', [-1, largest], 1], ['pow', [-2, largest], Infinity], ['pow', [-0.5, largest], 0], ['pow', [-2, -largest], 0], ['pow', [2, largestBinaryExponent], Infinity], ['pow', [2, smallestBinaryExponent], smallest],
  ['pow', [2, smallestBinaryExponent - 1], 0], ['pow', [2, smallestBinaryExponent - 2], 0], ['pow', [10, 2], 100], ['pow', [9, 0.5], 3], ['pow', [4, -0.5], 0.5], ['pow', [7, 1], 7], ['pow', [8, -1], 0.125],
]) same(exports[name](...values.map(narrow)), wanted, name + '(' + values.join(', ') + ')');

// Identities, as a check that does not depend on the reference.
const close = (found, wanted, units, message) => {
  const allowed = units * epsilon * Math.max(Math.abs(wanted), smallestNormal);
  if (!(Math.abs(found - wanted) <= allowed)) assert.fail(message + ': found ' + found + ', wanted ' + wanted + ' within ' + allowed);
};
for (let round = 0; round < sampleCount; round += 1) {
  const angle = narrow(round % 2 === 0 ? between(-10, 10) : eitherSign() * magnitudeBetween(1e-6, largest));
  const sine = exports.sin(angle);
  const cosine = exports.cos(angle);
  close(sine * sine + cosine * cosine, 1, 4, 'sin squared plus cos squared of ' + angle);
  same(exports.sin(-angle), -sine, 'sin is odd at ' + angle);
  same(exports.cos(-angle), cosine, 'cos is even at ' + angle);
  same(exports.tan(-angle), -exports.tan(angle), 'tan is odd at ' + angle);
  close(exports.tan(angle), sine / cosine, 6, 'tan against sin over cos at ' + angle);
  const turn = narrow(between(-3.1, 3.1));
  close(exports.atan2(exports.sin(turn), exports.cos(turn)), turn, 6, 'atan2 of sin and cos of ' + turn);
  const small = narrow(between(-1.2, 1.2));
  close(exports.asin(exports.sin(small)), small, 8, 'asin of sin of ' + small);
  close(exports.atan(exports.tan(small)), small, 8, 'atan of tan of ' + small);
  same(exports.atan(-small), -exports.atan(small), 'atan is odd at ' + small);
  const unit = narrow(between(-1, 1));
  same(exports.asin(-unit), -exports.asin(unit), 'asin is odd at ' + unit);
  close(exports.asin(unit) + exports.acos(unit), Math.PI / 2, 4, 'asin plus acos of ' + unit);
  const upper = narrow(between(0.3, 2.8));
  close(exports.acos(exports.cos(upper)), upper, 16, 'acos of cos of ' + upper);
  const positive = narrow(magnitudeBetween(smallestNormal, largest));
  const logarithm = exports.log(positive);
  close(exports.exp(logarithm), positive, 4 + 2 * Math.abs(logarithm), 'exp of log of ' + positive);
  const exponent = narrow(between(underflow + 40, overflow - 1));
  close(exports.log(exports.exp(exponent)), exponent, 4 + 4 / Math.max(Math.abs(exponent), 1e-3), 'log of exp of ' + exponent);
  const base = narrow(magnitudeBetween(1e-3, 1e3));
  const power = narrow(between(-8, 8));
  close(exports.pow(base, power), exports.exp(narrow(power * exports.log(base))), 8 + 4 * Math.abs(power * Math.log(base)), 'pow against exp of y log x at ' + base + ', ' + power);
  same(exports.pow(base, 2), narrow(base * base), 'the square of ' + base);
  same(exports.pow(base, 0.5), narrow(Math.sqrt(base)), 'the square root of ' + base);
  same(exports.pow(base, 1), base, 'the first power of ' + base);
  same(exports.pow(base, -1), narrow(1 / base), 'the reciprocal of ' + base);
  same(exports.pow(-base, 3), -exports.pow(base, 3), 'an odd power of minus ' + base);
  same(exports.pow(-base, 4), exports.pow(base, 4), 'an even power of minus ' + base);
}
for (let exponent = smallestBinaryExponent; exponent < largestBinaryExponent; exponent += 1) same(exports.pow(2, exponent), 2 ** exponent, '2 to the power ' + exponent);
// Arguments far beyond the precision of pi in f64: the digits of 2/pi decide.
if (!isSingle) {
  same(exports.sin(1e22), -0.8522008497671888, 'sin(1e22)');
  same(exports.cos(1e22), 0.523214785395139, 'cos(1e22)');
  same(exports.sin(Number.MAX_VALUE), 0.004961954789184062, 'sin of the largest number');
  same(exports.cos(Number.MAX_VALUE), -0.9999876894265599, 'cos of the largest number');
}
console.log(lines.join('\n') + '\nmost steps from the reference: ' + JSON.stringify(worst));
`

// math64.bokki against JavaScript's Math: at most 2 representable values apart (3 for atan2),
// because either side may be up to one unit in the last place from the true value.
func TestMath64(test *testing.T) {
	test.Parallel()
	runProgram(test, mathProgram("math64.bokki", "f64"), mathScript(false, "2", "3"))
}

// math.bokki against JavaScript's Math rounded to f32: at most 1 representable value apart.
func TestMath(test *testing.T) {
	test.Parallel()
	runProgram(test, mathProgram("math.bokki", "f32"), mathScript(true, "1", "1"))
}
