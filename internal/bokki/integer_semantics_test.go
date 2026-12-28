package bokki

import (
	"math/big"
	"strings"
	"testing"
)

type integerOperator struct {
	name     string
	spelling string
}

var integerArithmetic = []integerOperator{
	{"add", "+"}, {"sub", "-"}, {"mul", "*"}, {"div", "/"}, {"rem", "%"},
	{"and", "&"}, {"or", "|"}, {"xor", "^"}, {"shl", "<<"}, {"shr", ">>"},
}

var integerComparisons = []integerOperator{
	{"lt", "<"}, {"le", "<="}, {"gt", ">"}, {"ge", ">="}, {"eq", "=="}, {"ne", "!="},
}

// integerSamples lists values as signed 64 bit numbers; every type wraps them to its width.
var integerSamples = []int64{
	0, 1, 2, 3, 5, 7, 31, 32, 33, 63, 64, 65, 100, 255, 256, 65535, 65536, 1000003,
	-1, -2, -3, -7, -100, -65536,
	2147483647, -2147483648, 2147483648, 4294967295, 4294967296, 305419896,
	9223372036854775807, -9223372036854775808, 1311768467463790320, -81985529216486896,
}

func integerLiteralText(typeName string, sample int64) string {
	isWide := strings.HasSuffix(typeName, "64")
	isSigned := typeName[0] == 'i'
	number := big.NewInt(sample)
	width := uint(32)
	if isWide {
		width = 64
	}
	modulus := new(big.Int).Lsh(big.NewInt(1), width)
	number.Mod(number, modulus)
	half := new(big.Int).Lsh(big.NewInt(1), width-1)
	if isSigned && number.Cmp(half) >= 0 {
		number.Sub(number, modulus)
	}
	return number.String()
}

const integerReference = `
const big = (value) => signed ? BigInt.asIntN(width, BigInt(value)) : BigInt.asUintN(width, BigInt(value));
const pass = (value) => width === 32 ? Number(BigInt.asIntN(32, BigInt(value))) : BigInt.asIntN(64, BigInt(value));
const count = (value) => BigInt.asUintN(width, value) % BigInt(width);
const reference = {
  add: (a, b) => a + b, sub: (a, b) => a - b, mul: (a, b) => a * b,
  div: (a, b) => a / b, rem: (a, b) => a % b,
  and: (a, b) => a & b, or: (a, b) => a | b, xor: (a, b) => a ^ b,
  shl: (a, b) => a << count(b), shr: (a, b) => a >> count(b),
  lt: (a, b) => a < b, le: (a, b) => a <= b, gt: (a, b) => a > b, ge: (a, b) => a >= b,
  eq: (a, b) => a === b, ne: (a, b) => a !== b,
};
const smallest = signed ? -(1n << BigInt(width - 1)) : 0n;
const traps = (name, a, b) => (name === 'div' || name === 'rem') && (b === 0n || (name === 'div' && signed && a === smallest && b === -1n));
`

// Every operator of every integer type, as an expression, as a compound assignment and folded
// at compile time, against arithmetic on BigInt.
func TestIntegerOperators(test *testing.T) {
	for _, typeName := range []string{"i32", "u32", "i64", "u64"} {
		test.Run(typeName, func(test *testing.T) {
			test.Parallel()
			isSigned := typeName[0] == 'i'
			var source strings.Builder
			for _, operator := range integerArithmetic {
				source.WriteString("export " + typeName + " " + operator.name + "(" + typeName + " a, " + typeName + " b) { return a " + operator.spelling + " b; }\n")
				source.WriteString("export " + typeName + " " + operator.name + "Assign(" + typeName + " a, " + typeName + " b) { a " + operator.spelling + "= b; return a; }\n")
			}
			for _, operator := range integerComparisons {
				source.WriteString("export i32 " + operator.name + "(" + typeName + " a, " + typeName + " b) { return a " + operator.spelling + " b; }\n")
				source.WriteString("export i32 " + operator.name + "Branch(" + typeName + " a, " + typeName + " b) { if (a " + operator.spelling + " b) { return 1; } return 0; }\n")
				source.WriteString("export i32 " + operator.name + "Loop(" + typeName + " a, " + typeName + " b) { i32 n = 0; while (a " + operator.spelling + " b) { n += 1; if (n == 2) { break; } } return n; }\n")
			}
			source.WriteString("export " + typeName + " invert(" + typeName + " a) { return ~a; }\n")
			if isSigned {
				source.WriteString("export " + typeName + " negate(" + typeName + " a) { return -a; }\n")
			}
			samples := integerSamples[:26]
			if strings.HasSuffix(typeName, "64") {
				samples = integerSamples
			}
			var folded strings.Builder
			foldedCount := 0
			for _, operator := range append(append([]integerOperator{}, integerArithmetic...), integerComparisons...) {
				for leftIndex, left := range samples {
					right := samples[(leftIndex*7+len(operator.name)*3)%len(samples)]
					leftText, rightText := integerLiteralText(typeName, left), integerLiteralText(typeName, right)
					isDivision := operator.name == "div" || operator.name == "rem"
					if isDivision && (rightText == "0" || rightText == "-1") {
						continue
					}
					resultType := typeName
					for _, comparison := range integerComparisons {
						if comparison.name == operator.name {
							resultType = "i32"
						}
					}
					name := "folded" + unsignedText(uint64(foldedCount))
					foldedCount++
					source.WriteString("const " + typeName + " LEFT_" + name + " = " + leftText + ";\n")
					source.WriteString("export " + resultType + " " + name + "() { return LEFT_" + name + " " + operator.spelling + " " + rightText + "; }\n")
					literalLeft := leftText
					if resultType != typeName {
						// Two literals alone would both be i32.
						literalLeft = "cast(" + typeName + ", " + leftText + ")"
					}
					source.WriteString("export " + resultType + " literal_" + name + "() { return " + literalLeft + " " + operator.spelling + " " + rightText + "; }\n")
					folded.WriteString("['" + name + "','" + operator.name + "'," + leftText + "n," + rightText + "n],")
				}
			}
			var sampleList strings.Builder
			for _, sample := range samples {
				sampleList.WriteString(integerLiteralText(typeName, sample) + "n,")
			}
			script := "const width = " + typeName[1:] + "; const signed = " + map[bool]string{true: "true", false: "false"}[isSigned] + ";\n" + integerReference + `
const samples = [` + sampleList.String() + `];
const arithmetic = ['add','sub','mul','div','rem','and','or','xor','shl','shr'];
const comparisons = ['lt','le','gt','ge','eq','ne'];
let checked = 0;
for (const a of samples) for (const b of samples) {
  for (const name of arithmetic) {
    for (const exported of [name, name + 'Assign']) {
      if (traps(name, a, b)) { assert.throws(() => exports[exported](pass(a), pass(b)), WebAssembly.RuntimeError, exported); continue; }
      assert.strictEqual(big(exports[exported](pass(a), pass(b))), big(reference[name](a, b)), exported + ' ' + a + ' ' + b);
      checked++;
    }
  }
  for (const name of comparisons) {
    const wanted = reference[name](a, b) ? 1 : 0;
    assert.strictEqual(exports[name](pass(a), pass(b)), wanted, name + ' ' + a + ' ' + b);
    assert.strictEqual(exports[name + 'Branch'](pass(a), pass(b)), wanted, name + 'Branch ' + a + ' ' + b);
    assert.strictEqual(exports[name + 'Loop'](pass(a), pass(b)), wanted * 2, name + 'Loop ' + a + ' ' + b);
    checked++;
  }
}
for (const a of samples) {
  assert.strictEqual(big(exports.invert(pass(a))), big(~a));
  if (signed) assert.strictEqual(big(exports.negate(pass(a))), big(-a));
}
for (const [name, operator, a, b] of [` + folded.String() + `]) {
  const isComparison = comparisons.includes(operator);
  const wanted = isComparison ? (reference[operator](a, b) ? 1n : 0n) : big(reference[operator](a, b));
  for (const exported of [name, 'literal_' + name]) {
    const found = isComparison ? BigInt(exports[exported]()) : big(exports[exported]());
    assert.strictEqual(found, wanted, exported + ' ' + operator + ' ' + a + ' ' + b);
  }
  checked++;
}
console.log(checked);
`
			runProgram(test, source.String(), script)
		})
	}
}
