package bokki

import (
	"strings"
	"testing"
)

var realLiterals = []string{"0.0", "1.0", "1.5", "0.1", "3.25", "1.0e10", "2.5e-3", "100.0", "16777217.0", "0.3333333333333333", "7", "1000000"}

const realReference = `
const round = (value) => width === 32 ? Math.fround(value) : value;
const nearest = (x) => {
  if (!isFinite(x) || x === 0) return x;
  if (Math.abs(x % 1) === 0.5) return 2 * Math.round(x / 2);
  const rounded = Math.round(x);
  return rounded === 0 && x < 0 ? -0 : rounded;
};
const reference = {
  add: (a, b) => round(a + b), sub: (a, b) => round(a - b), mul: (a, b) => round(a * b), div: (a, b) => round(a / b),
  min: (a, b) => Math.min(a, b), max: (a, b) => Math.max(a, b),
  copysign: (a, b) => (b < 0 || Object.is(b, -0)) ? -Math.abs(a) : Math.abs(a),
  lt: (a, b) => a < b, le: (a, b) => a <= b, gt: (a, b) => a > b, ge: (a, b) => a >= b, eq: (a, b) => a === b, ne: (a, b) => a !== b,
  abs: Math.abs, neg: (a) => -a, negate: (a) => -a, sqrt: (a) => round(Math.sqrt(a)), ceil: Math.ceil, floor: Math.floor, trunc: Math.trunc, nearest,
};
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ': found ' + found + ', wanted ' + wanted);
`

// Every operator and built-in function of the two real types, as expressions, as compound
// assignments, as conditions and folded at compile time.
func TestRealOperators(test *testing.T) {
	for _, typeName := range []string{"f32", "f64"} {
		test.Run(typeName, func(test *testing.T) {
			test.Parallel()
			var source strings.Builder
			binary := []integerOperator{{"add", "+"}, {"sub", "-"}, {"mul", "*"}, {"div", "/"}}
			for _, operator := range binary {
				source.WriteString("export " + typeName + " " + operator.name + "(" + typeName + " a, " + typeName + " b) { return a " + operator.spelling + " b; }\n")
				source.WriteString("export " + typeName + " " + operator.name + "Assign(" + typeName + " a, " + typeName + " b) { a " + operator.spelling + "= b; return a; }\n")
			}
			for _, operator := range integerComparisons {
				source.WriteString("export i32 " + operator.name + "(" + typeName + " a, " + typeName + " b) { return a " + operator.spelling + " b; }\n")
				source.WriteString("export i32 " + operator.name + "Branch(" + typeName + " a, " + typeName + " b) { if (a " + operator.spelling + " b) { return 1; } return 0; }\n")
				source.WriteString("export i32 " + operator.name + "Not(" + typeName + " a, " + typeName + " b) { if (!(a " + operator.spelling + " b)) { return 1; } return 0; }\n")
				source.WriteString("export i32 " + operator.name + "Loop(" + typeName + " a, " + typeName + " b) { i32 n = 0; while (a " + operator.spelling + " b) { n += 1; if (n == 2) { break; } } return n; }\n")
			}
			for _, name := range []string{"abs", "neg", "sqrt", "ceil", "floor", "trunc", "nearest"} {
				source.WriteString("export " + typeName + " " + name + "(" + typeName + " a) { return " + typeName + "." + name + "(a); }\n")
			}
			for _, name := range []string{"min", "max", "copysign"} {
				source.WriteString("export " + typeName + " " + name + "(" + typeName + " a, " + typeName + " b) { return " + typeName + "." + name + "(a, b); }\n")
			}
			source.WriteString("export " + typeName + " negate(" + typeName + " a) { return -a; }\n")
			var folded strings.Builder
			foldedCount := 0
			for _, operator := range append(append([]integerOperator{}, binary...), integerComparisons...) {
				for leftIndex, left := range realLiterals {
					right := realLiterals[(leftIndex*5+len(operator.name))%len(realLiterals)]
					if leftIndex%3 == 1 {
						right = "-" + right
					}
					resultType := typeName
					if len(operator.name) == 2 {
						resultType = "i32"
					}
					name := "folded" + unsignedText(uint64(foldedCount))
					foldedCount++
					source.WriteString("const " + typeName + " LEFT_" + name + " = " + left + ";\n")
					source.WriteString("export " + resultType + " " + name + "() { return LEFT_" + name + " " + operator.spelling + " " + right + "; }\n")
					folded.WriteString("['" + name + "','" + operator.name + "'," + left + "," + right + "],")
				}
			}
			script := "const width = " + typeName[1:] + ";\n" + realReference + `
const samples = [0, -0, 1, -1, 1.5, 0.5, 2.5, -0.5, -2.5, 0.1, 3.25, 1e10, -2.5e-3, Infinity, -Infinity, NaN, 16777217, 1e-40, 3.4e38, 123456.789].map(round);
let checked = 0;
for (const a of samples) {
  for (const name of ['abs', 'neg', 'negate', 'sqrt', 'ceil', 'floor', 'trunc', 'nearest']) {
    same(exports[name](a), reference[name](a), name + ' ' + a);
    checked++;
  }
  for (const b of samples) {
    for (const name of ['add', 'sub', 'mul', 'div']) {
      same(exports[name](a, b), reference[name](a, b), name + ' ' + a + ' ' + b);
      same(exports[name + 'Assign'](a, b), reference[name](a, b), name + 'Assign ' + a + ' ' + b);
    }
    for (const name of ['min', 'max']) same(exports[name](a, b), reference[name](a, b), name + ' ' + a + ' ' + b);
    if (b === b && a === a) same(exports.copysign(a, b), reference.copysign(a, b), 'copysign ' + a + ' ' + b);
    for (const name of ['lt', 'le', 'gt', 'ge', 'eq', 'ne']) {
      const wanted = reference[name](a, b) ? 1 : 0;
      assert.strictEqual(exports[name](a, b), wanted, name + ' ' + a + ' ' + b);
      assert.strictEqual(exports[name + 'Branch'](a, b), wanted, name + 'Branch ' + a + ' ' + b);
      assert.strictEqual(exports[name + 'Not'](a, b), 1 - wanted, name + 'Not ' + a + ' ' + b);
      assert.strictEqual(exports[name + 'Loop'](a, b), 2 * wanted, name + 'Loop ' + a + ' ' + b);
    }
    checked++;
  }
}
for (const [name, operator, a, b] of [` + folded.String() + `]) {
  const wanted = reference[operator](round(a), round(b));
  if (typeof wanted === 'boolean') assert.strictEqual(exports[name](), wanted ? 1 : 0, name + ' ' + operator + ' ' + a + ' ' + b);
  else same(exports[name](), wanted, name + ' ' + operator + ' ' + a + ' ' + b);
  checked++;
}
console.log(checked);
`
			runProgram(test, source.String(), script)
		})
	}
}

// The integer built-in functions against BigInt arithmetic, and reinterpret against typed arrays.
func TestIntegerBuiltins(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	for _, typeName := range []string{"i32", "u32", "i64", "u64"} {
		for _, name := range []string{"clz", "ctz", "popcnt"} {
			source.WriteString("export " + typeName + " " + name + "_" + typeName + "(" + typeName + " a) { return " + typeName + "." + name + "(a); }\n")
		}
		for _, name := range []string{"rotl", "rotr"} {
			source.WriteString("export " + typeName + " " + name + "_" + typeName + "(" + typeName + " a, " + typeName + " b) { return " + typeName + "." + name + "(a, b); }\n")
		}
	}
	source.WriteString(`
export f32 f32FromI32(i32 a) { return f32.reinterpret(a); }
export f32 f32FromU32(u32 a) { return f32.reinterpret(a); }
export i32 i32FromF32(f32 a) { return i32.reinterpret(a); }
export u32 u32FromF32(f32 a) { return u32.reinterpret(a); }
export f64 f64FromI64(i64 a) { return f64.reinterpret(a); }
export f64 f64FromU64(u64 a) { return f64.reinterpret(a); }
export i64 i64FromF64(f64 a) { return i64.reinterpret(a); }
export u64 u64FromF64(f64 a) { return u64.reinterpret(a); }
export f32 one() { return f32.reinterpret(0x3F800000); }
`)
	runProgram(test, source.String(), `
const samples = [0n, 1n, 2n, 3n, 255n, 256n, 0x80000000n, 0xFFFFFFFFn, 0x12345678n, 0x8000000000000000n, 0xFFFFFFFFFFFFFFFFn, 0x123456789ABCDEF0n, 0x00F0000000000F00n];
for (const width of [32, 64]) for (const prefix of ['i', 'u']) {
  const type = prefix + width;
  const bits = BigInt(width);
  const pass = (value) => width === 32 ? Number(BigInt.asIntN(32, value)) : BigInt.asIntN(64, value);
  const read = (value) => BigInt.asUintN(width, BigInt(value));
  for (const sample of samples) {
    const a = BigInt.asUintN(width, sample);
    const text = a.toString(2).padStart(width, '0');
    const clz = a === 0n ? bits : BigInt(text.indexOf('1'));
    const ctz = a === 0n ? bits : BigInt(width - 1 - text.lastIndexOf('1'));
    const popcnt = BigInt(text.split('1').length - 1);
    assert.strictEqual(read(exports['clz_' + type](pass(a))), clz, 'clz ' + type + ' ' + a);
    assert.strictEqual(read(exports['ctz_' + type](pass(a))), ctz, 'ctz ' + type + ' ' + a);
    assert.strictEqual(read(exports['popcnt_' + type](pass(a))), popcnt, 'popcnt ' + type + ' ' + a);
    for (const count of [0n, 1n, 4n, 31n, 32n, 33n, 63n, 64n, 65n]) {
      const by = count % bits;
      const left = BigInt.asUintN(width, (a << by) | (a >> (bits - by)));
      const right = BigInt.asUintN(width, (a >> by) | (a << (bits - by)));
      assert.strictEqual(read(exports['rotl_' + type](pass(a), pass(count))), left, 'rotl ' + type + ' ' + a + ' ' + count);
      assert.strictEqual(read(exports['rotr_' + type](pass(a), pass(count))), right, 'rotr ' + type + ' ' + a + ' ' + count);
    }
  }
}
const view = new DataView(new ArrayBuffer(8));
for (const real of [0, -0, 1, -1.5, 3.4e38, 1e-40, Infinity, 0.1]) {
  view.setFloat32(0, real);
  const bits = view.getInt32(0);
  assert.ok(Object.is(exports.f32FromI32(bits), Math.fround(real)));
  assert.ok(Object.is(exports.f32FromU32(bits), Math.fround(real)));
  assert.strictEqual(exports.i32FromF32(real), bits);
  assert.strictEqual(exports.u32FromF32(real), bits);
  view.setFloat64(0, real);
  const wide = view.getBigInt64(0);
  assert.ok(Object.is(exports.f64FromI64(wide), real));
  assert.ok(Object.is(exports.f64FromU64(wide), real));
  assert.strictEqual(exports.i64FromF64(real), wide);
  assert.strictEqual(exports.u64FromF64(real), wide);
}
assert.strictEqual(exports.one(), 1);
`)
}
