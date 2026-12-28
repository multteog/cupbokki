package bokki

import (
	"strings"
	"testing"
)

var castTypes = []string{"i32", "u32", "i64", "u64", "f32", "f64"}

var castConstants = map[string][]string{
	"i32": {"0", "1", "-1", "2147483647", "-2147483648", "16777217", "-123456789"},
	"u32": {"0", "1", "4294967295", "2147483648", "16777217", "3000000000"},
	"i64": {"0", "-1", "9223372036854775807", "-9223372036854775808", "4294967296", "1311768467463790321", "-36028797018963969"},
	"u64": {"0", "18446744073709551615", "9223372036854775808", "4294967295", "1311768467463790321", "18446744073709549568"},
	"f32": {"0.0", "1.5", "-1.5", "3.99", "-3.99", "2147483648.0", "-2147483904.0", "4294967296.0", "1.0e20", "-1.0e20", "0.1", "16777216.0"},
	"f64": {"0.0", "1.5", "-1.5", "3.99", "-3.99", "2147483647.5", "-2147483648.9", "4294967295.9", "1.0e20", "-1.0e20", "0.1", "9007199254740993.0", "1.0e300", "3.5e38"},
}

const castReference = `
const isReal = (type) => type[0] === 'f';
const widthOf = (type) => Number(type.slice(1));
const toF32 = (value) => {
  const negative = value < 0n;
  const magnitude = negative ? -value : value;
  const bits = magnitude.toString(2).length;
  if (bits <= 24) return Number(value);
  const shift = BigInt(bits - 24);
  let top = magnitude >> shift;
  const rest = magnitude & ((1n << shift) - 1n);
  const half = 1n << (shift - 1n);
  if (rest > half || (rest === half && (top & 1n))) top += 1n;
  const result = Number(top) * 2 ** Number(shift);
  return negative ? -result : result;
};
const normalize = (type, value) => {
  if (type === 'f32') return Math.fround(value);
  if (type === 'f64') return value;
  return type[0] === 'i' ? BigInt.asIntN(widthOf(type), BigInt(value)) : BigInt.asUintN(widthOf(type), BigInt(value));
};
const pass = (type, value) => {
  if (isReal(type)) return value;
  return widthOf(type) === 32 ? Number(BigInt.asIntN(32, value)) : BigInt.asIntN(64, value);
};
const convert = (from, to, value) => {
  if (!isReal(from) && !isReal(to)) return normalize(to, value);
  if (!isReal(from)) return to === 'f32' ? toF32(value) : Number(value);
  if (isReal(to)) return normalize(to, value);
  if (value !== value) return 0n;
  const width = BigInt(widthOf(to));
  const lowest = to[0] === 'i' ? -(1n << (width - 1n)) : 0n;
  const highest = to[0] === 'i' ? (1n << (width - 1n)) - 1n : (1n << width) - 1n;
  if (value === Infinity) return highest;
  if (value === -Infinity) return lowest;
  const whole = BigInt(Math.trunc(value));
  return whole < lowest ? lowest : whole > highest ? highest : whole;
};
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ': found ' + found + ', wanted ' + wanted);
`

// Every pair of the six numeric types, converted at run time and folded at compile time.
func TestCastPairs(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	var folded strings.Builder
	for _, from := range castTypes {
		for _, to := range castTypes {
			source.WriteString("export " + to + " " + from + "_" + to + "(" + from + " a) { return cast(" + to + ", a); }\n")
			for index, constant := range castConstants[from] {
				name := "c_" + from + "_" + to + "_" + unsignedText(uint64(index))
				source.WriteString("const " + from + " V_" + name + " = " + constant + ";\n")
				source.WriteString("export " + to + " " + name + "() { return cast(" + to + ", V_" + name + "); }\n")
				literal := constant
				if from[0] != 'f' {
					literal += "n"
				}
				folded.WriteString("['" + name + "','" + from + "','" + to + "'," + literal + "],")
			}
		}
	}
	source.WriteString(`
export f32 literalToReal() { return cast(f32, 3); }
export u32 literalRealToInteger() { return cast(u32, 3.99); }
export i64 literalWide() { return cast(i64, -5); }
export u32 same(u32 a) { return cast(u32, a); }
struct Pair { u32 first; u32 second; }
export u32 pointerToNumber(Pair* p) { return cast(u32, p); }
export Pair* numberToPointer(u32 a) { return cast(Pair*, a); }
export u8* pointerToPointer(Pair* p) { return cast(u8*, p) + 1; }
export f32* literalPointer() { return cast(f32*, 4096) + 1; }
export u8* nullPointer() { return cast(u8*, null); }
`)
	runProgram(test, source.String(), castReference+`
const integers = [0n, 1n, -1n, 2n, 127n, 128n, 255n, 65535n, 16777217n, 2147483647n, -2147483648n, 2147483648n, 4294967295n, 4294967296n,
  9223372036854775807n, -9223372036854775808n, 1311768467463790321n, -36028797018963969n, 18446744073709549568n, 9007199254740993n];
const reals = [0, -0, 0.5, -0.5, 1.5, -1.5, 3.99, -3.99, 255.9, 2147483647, 2147483648, -2147483648, -2147483649, 4294967295, 4294967296,
  9223372036854775807, 1.8446744073709552e19, 1e20, -1e20, 1e300, -1e300, Infinity, -Infinity, NaN, 0.1, 16777217, 3.5e38];
const types = ['i32', 'u32', 'i64', 'u64', 'f32', 'f64'];
let checked = 0;
for (const from of types) for (const to of types) {
  const samples = isReal(from) ? reals : integers;
  for (const sample of samples) {
    const value = normalize(from, sample);
    const found = exports[from + '_' + to](pass(from, value));
    const wanted = convert(from, to, value);
    if (isReal(to)) same(found, wanted, from + ' to ' + to + ' of ' + value);
    else assert.strictEqual(normalize(to, found), wanted, from + ' to ' + to + ' of ' + value);
    checked++;
  }
}
for (const [name, from, to, literal] of [`+folded.String()+`]) {
  const value = normalize(from, literal);
  const found = exports[name]();
  const wanted = convert(from, to, value);
  if (isReal(to)) same(found, wanted, name + ' of ' + value);
  else assert.strictEqual(normalize(to, found), wanted, name + ' of ' + value);
  assert.ok(Object.is(found, exports[from + '_' + to](pass(from, value))), name + ' folded and computed differ');
  checked++;
}
assert.strictEqual(exports.literalToReal(), 3);
assert.strictEqual(exports.literalRealToInteger(), 3);
assert.strictEqual(exports.literalWide(), -5n);
assert.strictEqual(exports.same(7), 7);
assert.strictEqual(exports.pointerToNumber(1234), 1234);
assert.strictEqual(exports.numberToPointer(-8) >>> 0, 0xFFFFFFF8);
assert.strictEqual(exports.pointerToPointer(100), 101);
assert.strictEqual(exports.literalPointer(), 4100);
assert.strictEqual(exports.nullPointer(), 0);
console.log(checked);
`)
}
