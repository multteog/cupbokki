package tests

import (
	"strconv"
	"strings"
	"testing"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

// The tests of this file pin what a misbehaving bokki program does at run time: a trap (with
// the class and the message that V8 gives the error), a defined value, or a silent read or
// write of memory that belongs to something else. Every program runs twice, compiled without
// inlining and with the default inline limit, and both runs must print the same text.

// safetyScript is JavaScript shared by the scripts. attempt prints one line for one call:
// "label = value" when the call returns and "label ! Class: message" when it throws.
const safetyScript = `
const fresh = () => new WebAssembly.Instance(compiled, {}).exports;
const show = (value) => {
  if (typeof value === 'bigint') return value + 'n';
  if (Object.is(value, -0)) return '-0';
  return String(value);
};
const attempt = (label, call) => {
  try {
    console.log(label + ' = ' + show(call()));
  } catch (error) {
    console.log(label + ' ! ' + error.constructor.name + ': ' + error.message);
  }
};
const unsigned = (value) => value >>> 0;
const unsigned64 = (value) => BigInt.asUintN(64, value);
`

// safetyInlineLimits are the two inline limits every program is compiled with.
func safetyInlineLimits() []uint32 {
	return []uint32{0, cupbokki.DefaultOptions().InlineLimit}
}

func normalizedLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			kept = append(kept, trimmed)
		}
	}
	return strings.Join(kept, "\n")
}

// pinRuntimeSafety compiles the program with both inline limits, runs the script against each
// module and compares what the script printed with the wanted lines.
func pinRuntimeSafety(test *testing.T, source string, options cupbokki.Options, script string, wanted string) {
	test.Helper()
	for _, inlineLimit := range safetyInlineLimits() {
		options.InlineLimit = inlineLimit
		module := compileProgram(test, source, options)
		found := normalizedLines(verify.Module(test, module, "", safetyScript+script))
		if found != normalizedLines(wanted) {
			test.Errorf("inline limit %d:\n--- found ---\n%s\n--- wanted ---\n%s", inlineLimit, found, normalizedLines(wanted))
		}
	}
}

// safetyOptions returns the default options with the given memory sizes in pages.
func safetyOptions(memoryPages uint32, memoryLimit uint32) cupbokki.Options {
	options := cupbokki.DefaultOptions()
	options.MemoryPages = memoryPages
	options.MemoryLimit = memoryLimit
	return options
}

// firstErrorCode compiles a program that may be wrong and returns "" when it compiles and the
// code of its first error otherwise.
func firstErrorCode(source string, options cupbokki.Options) (string, []byte) {
	options.Validate = true
	result := cupbokki.CompileBokki([]byte(source), options)
	if result.Ok {
		return "", result.Wasm
	}
	for _, item := range result.Diagnostics {
		if item.Severity == cupbokki.Error {
			return item.Code, nil
		}
	}
	return "no diagnostic", nil
}

// operandCase is one operation on two operands (or on one, when the form has no R) that is
// compiled in five shapes: as a module constant, as an expression of literals inside a function,
// with a literal right operand, with run-time operands, and as a call with literal arguments of
// a small function that the inliner may put in place.
type operandCase struct {
	resultType    string
	operandType   string
	form          string
	left          string
	right         string
	leftArgument  string
	rightArgument string
	wanted        string
	// The three below are "" when the shape behaves as the run-time shape does.
	wantedConstant     string
	wantedLiterals     string
	wantedLiteralRight string
}

func (item operandCase) expression(left string, right string) string {
	return strings.ReplaceAll(strings.ReplaceAll(item.form, "L", left), "R", right)
}

func (item operandCase) title() string {
	return item.resultType + " " + item.expression(item.left, item.right)
}

func (item operandCase) argument(literal string, given string) string {
	if given != "" {
		return given
	}
	isWide := item.operandType == "i64" || item.operandType == "u64"
	if isWide {
		return "BigInt('" + literal + "')"
	}
	return "Number('" + literal + "')"
}

func (item operandCase) shown(call string) string {
	switch item.resultType {
	case "u32":
		return "unsigned(" + call + ")"
	case "u64":
		return "unsigned64(" + call + ")"
	}
	return call
}

const operandShapeCount = 5

func operandShapeNames() [operandShapeCount]string {
	return [operandShapeCount]string{"constant", "literals", "literal right", "run time", "inlined literals"}
}

func (item operandCase) sources() [operandShapeCount]string {
	parameters := "(" + item.operandType + " left, " + item.operandType + " right)"
	apply := item.resultType + " apply" + parameters + " { return " + item.expression("left", "right") + "; }\n"
	folded := item.expression(item.left, item.right)
	literalRight := ""
	if strings.Contains(item.form, "R") {
		literalRight = "export " + item.resultType + " run(" + item.operandType + " left) { return " + item.expression("left", item.right) + "; }\n"
	}
	return [operandShapeCount]string{
		"const " + item.resultType + " FOLDED = " + folded + ";\nexport " + item.resultType + " run() { return FOLDED; }\n",
		"export " + item.resultType + " run() { return " + folded + "; }\n",
		literalRight,
		apply + "export " + item.resultType + " run" + parameters + " { return apply(left, right); }\n",
		apply + "export " + item.resultType + " run() { return apply(" + item.left + ", " + item.right + "); }\n",
	}
}

func (item operandCase) calls() [operandShapeCount]string {
	left := item.argument(item.left, item.leftArgument)
	right := item.argument(item.right, item.rightArgument)
	return [operandShapeCount]string{"run()", "run()", "run(" + left + ")", "run(" + left + ", " + right + ")", "run()"}
}

// castCases gives the conversions of one real value to the four integer types, from f64 and
// from f32. wanted holds the results for i32, u32, i64 and u64.
func castCases(literal string, argument string, wanted [4]string) []operandCase {
	cases := []operandCase{}
	for index, resultType := range []string{"i32", "u32", "i64", "u64"} {
		result := wanted[index]
		single := argument
		if single == "" {
			single = literal
		}
		isWide := resultType == "i64" || resultType == "u64"
		if isWide {
			result += "n"
		}
		cases = append(cases,
			operandCase{resultType: resultType, operandType: "f64", form: "cast(" + resultType + ", L)", left: literal, right: "0.0", leftArgument: argument, wanted: result},
			operandCase{resultType: resultType, operandType: "f32", form: "cast(" + resultType + ", L)", left: "cast(f32, " + literal + ")", right: "0.0", leftArgument: single, wanted: result},
		)
	}
	return cases
}

func operandCases() []operandCase {
	const divideByZero = "RuntimeError: divide by zero"
	const remainderByZero = "RuntimeError: remainder by zero"
	const unrepresentable = "RuntimeError: divide result unrepresentable"
	// B0223: an integer constant expression divides by zero or overflows in a division.
	const notConstant = "compile error B0223"
	// B0222: a call of a built-in function is not a constant expression.
	const callInConstant = "compile error B0222"
	// B0208: a literal is outside the range of the type it takes: cast(u32, -1) reads -1 as u32.
	const literalOutOfRange = "compile error B0208"
	cases := []operandCase{
		// 1. Integer division and remainder by zero.
		{resultType: "i32", operandType: "i32", form: "L / R", left: "7", right: "0", wanted: divideByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "u32", operandType: "u32", form: "L / R", left: "7", right: "0", wanted: divideByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "i64", operandType: "i64", form: "L / R", left: "7", right: "0", wanted: divideByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "u64", operandType: "u64", form: "L / R", left: "7", right: "0", wanted: divideByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "i32", operandType: "i32", form: "L % R", left: "7", right: "0", wanted: remainderByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "u32", operandType: "u32", form: "L % R", left: "7", right: "0", wanted: remainderByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "i64", operandType: "i64", form: "L % R", left: "7", right: "0", wanted: remainderByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "u64", operandType: "u64", form: "L % R", left: "7", right: "0", wanted: remainderByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "i32", operandType: "i32", form: "L / R", left: "0", right: "0", wanted: divideByZero, wantedConstant: notConstant, wantedLiterals: notConstant},
		// 2. The smallest signed number divided by -1.
		{resultType: "i32", operandType: "i32", form: "L / R", left: "-2147483648", right: "-1", wanted: unrepresentable, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "i64", operandType: "i64", form: "L / R", left: "-9223372036854775808", right: "-1", wanted: unrepresentable, wantedConstant: notConstant, wantedLiterals: notConstant},
		{resultType: "i32", operandType: "i32", form: "L % R", left: "-2147483648", right: "-1", wanted: "0"},
		{resultType: "i64", operandType: "i64", form: "L % R", left: "-9223372036854775808", right: "-1", wanted: "0n"},
		{resultType: "u32", operandType: "u32", form: "L / R", left: "0x80000000", right: "0xFFFFFFFF", wanted: "0"},
		// 4. Real division by zero and the square root of a negative number.
		{resultType: "f64", operandType: "f64", form: "L / R", left: "1.0", right: "0.0", wanted: "Infinity"},
		{resultType: "f64", operandType: "f64", form: "L / R", left: "-1.0", right: "0.0", wanted: "-Infinity"},
		{resultType: "f64", operandType: "f64", form: "L / R", left: "0.0", right: "0.0", wanted: "NaN"},
		{resultType: "f32", operandType: "f32", form: "L / R", left: "1.0", right: "0.0", wanted: "Infinity"},
		{resultType: "f32", operandType: "f32", form: "L / R", left: "-1.0", right: "0.0", wanted: "-Infinity"},
		{resultType: "f32", operandType: "f32", form: "L / R", left: "0.0", right: "0.0", wanted: "NaN"},
		{resultType: "f64", operandType: "f64", form: "f64.sqrt(L)", left: "-1.0", right: "0.0", wanted: "NaN", wantedConstant: callInConstant},
		{resultType: "f32", operandType: "f32", form: "f32.sqrt(L)", left: "-1.0", right: "0.0", wanted: "NaN", wantedConstant: callInConstant},
		{resultType: "f64", operandType: "f64", form: "L * R", left: "1.0e308", right: "10.0", wanted: "Infinity"},
		{resultType: "f32", operandType: "f32", form: "L * R", left: "1.0e38", right: "10.0", wanted: "Infinity"},
		// 5. Shift and rotation counts are taken modulo the width.
		{resultType: "i32", operandType: "i32", form: "L << R", left: "1", right: "32", wanted: "1"},
		{resultType: "i32", operandType: "i32", form: "L << R", left: "1", right: "33", wanted: "2"},
		{resultType: "i32", operandType: "i32", form: "L << R", left: "1", right: "-1", wanted: "-2147483648"},
		{resultType: "i32", operandType: "i32", form: "L >> R", left: "-8", right: "32", wanted: "-8"},
		{resultType: "i32", operandType: "i32", form: "L >> R", left: "-8", right: "33", wanted: "-4"},
		{resultType: "u32", operandType: "u32", form: "L << R", left: "1", right: "32", wanted: "1"},
		{resultType: "u32", operandType: "u32", form: "L << R", left: "1", right: "63", wanted: "2147483648"},
		{resultType: "u32", operandType: "u32", form: "L >> R", left: "0x80000000", right: "32", wanted: "2147483648"},
		{resultType: "u32", operandType: "u32", form: "L >> R", left: "0x80000000", right: "33", wanted: "1073741824"},
		{resultType: "i64", operandType: "i64", form: "L << R", left: "1", right: "64", wanted: "1n"},
		{resultType: "i64", operandType: "i64", form: "L << R", left: "1", right: "65", wanted: "2n"},
		{resultType: "i64", operandType: "i64", form: "L << R", left: "1", right: "32", wanted: "4294967296n"},
		{resultType: "i64", operandType: "i64", form: "L >> R", left: "-8", right: "64", wanted: "-8n"},
		{resultType: "i64", operandType: "i64", form: "L >> R", left: "-8", right: "65", wanted: "-4n"},
		{resultType: "u64", operandType: "u64", form: "L << R", left: "1", right: "64", wanted: "1n"},
		{resultType: "u64", operandType: "u64", form: "L << R", left: "1", right: "127", wanted: "9223372036854775808n"},
		{resultType: "u64", operandType: "u64", form: "L >> R", left: "0x8000000000000000", right: "64", wanted: "9223372036854775808n"},
		{resultType: "u64", operandType: "u64", form: "L >> R", left: "0x8000000000000000", right: "65", wanted: "4611686018427387904n"},
		{resultType: "i32", operandType: "i32", form: "i32.rotl(L, R)", left: "1", right: "33", wanted: "2", wantedConstant: callInConstant},
		{resultType: "i32", operandType: "i32", form: "i32.rotr(L, R)", left: "1", right: "33", wanted: "-2147483648", wantedConstant: callInConstant},
		{resultType: "u32", operandType: "u32", form: "u32.rotl(L, R)", left: "0x80000001", right: "32", wanted: "2147483649", wantedConstant: callInConstant},
		{resultType: "u32", operandType: "u32", form: "u32.rotr(L, R)", left: "1", right: "33", wanted: "2147483648", wantedConstant: callInConstant},
		{resultType: "i64", operandType: "i64", form: "i64.rotl(L, R)", left: "1", right: "65", wanted: "2n", wantedConstant: callInConstant},
		{resultType: "i64", operandType: "i64", form: "i64.rotr(L, R)", left: "1", right: "65", wanted: "-9223372036854775808n", wantedConstant: callInConstant},
		{resultType: "u64", operandType: "u64", form: "u64.rotl(L, R)", left: "1", right: "64", wanted: "1n", wantedConstant: callInConstant},
		{resultType: "u64", operandType: "u64", form: "u64.rotr(L, R)", left: "1", right: "65", wanted: "9223372036854775808n", wantedConstant: callInConstant},
		// 6. Integer arithmetic wraps.
		{resultType: "i32", operandType: "i32", form: "L + R", left: "2147483647", right: "1", wanted: "-2147483648"},
		{resultType: "i32", operandType: "i32", form: "L - R", left: "-2147483648", right: "1", wanted: "2147483647"},
		{resultType: "i32", operandType: "i32", form: "L * R", left: "65536", right: "65536", wanted: "0"},
		{resultType: "i32", operandType: "i32", form: "L * R", left: "2147483647", right: "2", wanted: "-2"},
		{resultType: "i32", operandType: "i32", form: "-(L)", left: "-2147483648", right: "0", wanted: "-2147483648"},
		{resultType: "u32", operandType: "u32", form: "L + R", left: "0xFFFFFFFF", right: "1", wanted: "0"},
		{resultType: "u32", operandType: "u32", form: "L - R", left: "0", right: "1", wanted: "4294967295"},
		{resultType: "u32", operandType: "u32", form: "L * R", left: "0x10000", right: "0x10000", wanted: "0"},
		{resultType: "i64", operandType: "i64", form: "L + R", left: "9223372036854775807", right: "1", wanted: "-9223372036854775808n"},
		{resultType: "i64", operandType: "i64", form: "L - R", left: "-9223372036854775808", right: "1", wanted: "9223372036854775807n"},
		{resultType: "i64", operandType: "i64", form: "L * R", left: "4294967296", right: "4294967296", wanted: "0n"},
		{resultType: "i64", operandType: "i64", form: "-(L)", left: "-9223372036854775808", right: "0", wanted: "-9223372036854775808n"},
		{resultType: "u64", operandType: "u64", form: "L + R", left: "0xFFFFFFFFFFFFFFFF", right: "1", wanted: "0n"},
		{resultType: "u64", operandType: "u64", form: "L - R", left: "0", right: "1", wanted: "18446744073709551615n"},
		{resultType: "i32", operandType: "i64", form: "cast(i32, L)", left: "cast(i64, 4294967298)", right: "0", leftArgument: "4294967298n", wanted: "2"},
		{resultType: "i32", operandType: "i64", form: "cast(i32, L)", left: "cast(i64, 0x1FFFFFFFF)", right: "0", leftArgument: "0x1FFFFFFFFn", wanted: "-1"},
		{resultType: "u32", operandType: "u64", form: "cast(u32, L)", left: "cast(u64, 0xFFFFFFFF00000005)", right: "0", leftArgument: "0xFFFFFFFF00000005n", wanted: "5"},
		{resultType: "u32", operandType: "i32", form: "cast(u32, L)", left: "-1", right: "0", wanted: "4294967295", wantedConstant: literalOutOfRange, wantedLiterals: literalOutOfRange},
		{resultType: "u64", operandType: "i32", form: "cast(u64, L)", left: "-1", right: "0", wanted: "18446744073709551615n", wantedConstant: literalOutOfRange, wantedLiterals: literalOutOfRange},
		{resultType: "u64", operandType: "u32", form: "cast(u64, L)", left: "0xFFFFFFFF", right: "0", wanted: "4294967295n"},
	}
	// 3. A real number becomes an integer by cutting toward zero; a value outside the range gives
	// the nearest end of the range and NaN gives 0. The results are for i32, u32, i64 and u64.
	cases = append(cases, castCases("(0.0 / 0.0)", "NaN", [4]string{"0", "0", "0", "0"})...)
	cases = append(cases, castCases("(1.0 / 0.0)", "Infinity", [4]string{"2147483647", "4294967295", "9223372036854775807", "18446744073709551615"})...)
	cases = append(cases, castCases("(-1.0 / 0.0)", "-Infinity", [4]string{"-2147483648", "0", "-9223372036854775808", "0"})...)
	cases = append(cases, castCases("1.0e30", "", [4]string{"2147483647", "4294967295", "9223372036854775807", "18446744073709551615"})...)
	cases = append(cases, castCases("-1.0e30", "", [4]string{"-2147483648", "0", "-9223372036854775808", "0"})...)
	cases = append(cases, castCases("-1.5", "", [4]string{"-1", "0", "-1", "0"})...)
	cases = append(cases, castCases("-0.5", "", [4]string{"0", "0", "0", "0"})...)
	cases = append(cases, castCases("3.75", "", [4]string{"3", "3", "3", "3"})...)
	cases = append(cases, castCases("2147483648.0", "", [4]string{"2147483647", "2147483648", "2147483648", "2147483648"})...)
	cases = append(cases, castCases("-2147483904.0", "", [4]string{"-2147483648", "0", "-2147483904", "0"})...)
	cases = append(cases, castCases("4294967296.0", "", [4]string{"2147483647", "4294967295", "4294967296", "4294967296"})...)
	cases = append(cases, castCases("9223372036854775808.0", "", [4]string{"2147483647", "4294967295", "9223372036854775807", "9223372036854775808"})...)
	cases = append(cases, castCases("18446744073709551616.0", "", [4]string{"2147483647", "4294967295", "9223372036854775807", "18446744073709551615"})...)
	return cases
}

// Division by zero, the smallest number divided by -1, shifts and rotations by the width or
// more, arithmetic that wraps and conversions outside the range of the result: every case gives
// the same result in all five shapes, except where the compiler rejects the constant shape.
// What the compiler computes itself therefore agrees with what the engine computes.
func TestRuntimeSafetyOperandShapes(test *testing.T) {
	test.Parallel()
	cases := operandCases()
	files := map[string][]byte{}
	outcomes := map[string]string{}
	var script strings.Builder
	script.WriteString(safetyScript)
	script.WriteString("import { readFileSync } from 'node:fs';\nconst load = (name) => new WebAssembly.Instance(new WebAssembly.Module(readFileSync(name)), {}).exports;\n")
	for caseIndex, item := range cases {
		sources := item.sources()
		calls := item.calls()
		for shape := 0; shape < operandShapeCount; shape++ {
			if sources[shape] == "" {
				continue
			}
			for _, inlineLimit := range safetyInlineLimits() {
				key := strconv.Itoa(caseIndex) + "/" + strconv.Itoa(shape) + "/" + strconv.FormatUint(uint64(inlineLimit), 10)
				options := cupbokki.DefaultOptions()
				options.InlineLimit = inlineLimit
				code, module := firstErrorCode(sources[shape], options)
				if code != "" {
					outcomes[key] = "compile error " + code
					continue
				}
				name := "module_" + strings.ReplaceAll(key, "/", "_") + ".wasm"
				files[name] = module
				script.WriteString("{ const exports = load('" + name + "'); attempt('" + key + "', () => " + item.shown("exports."+calls[shape]) + "); }\n")
			}
		}
	}
	for _, line := range strings.Split(normalizedLines(verify.Node(test, script.String(), files)), "\n") {
		key, outcome, isCall := strings.Cut(line, " ")
		if isCall {
			outcomes[key] = strings.TrimPrefix(strings.TrimPrefix(outcome, "= "), "! ")
		}
	}
	for caseIndex, item := range cases {
		sources := item.sources()
		for shape := 0; shape < operandShapeCount; shape++ {
			if sources[shape] == "" {
				continue
			}
			wanted := item.wanted
			override := [operandShapeCount]string{item.wantedConstant, item.wantedLiterals, item.wantedLiteralRight, "", ""}[shape]
			if override != "" {
				wanted = override
			}
			for _, inlineLimit := range safetyInlineLimits() {
				key := strconv.Itoa(caseIndex) + "/" + strconv.Itoa(shape) + "/" + strconv.FormatUint(uint64(inlineLimit), 10)
				if outcomes[key] != wanted {
					test.Errorf("%s, %s, inline limit %d: found %q, wanted %q", item.title(), operandShapeNames()[shape], inlineLimit, outcomes[key], wanted)
				}
			}
		}
	}
}

const boundsProgram = `
struct Pair { i32[4] first; i32[4] second; }
Pair pair;
i32[4] lower = { 1, 2, 3, 4 };
i32[4] upper = { 5, 6, 7, 8 };
export i32 readFirst(i32 index) { return pair.first[index]; }
export void writeFirst(i32 index, i32 value) { pair.first[index] = value; }
export i32 readSecond(i32 index) { return pair.second[index]; }
export i32 readLower(i32 index) { return lower[index]; }
export void writeLower(i32 index, i32 value) { lower[index] = value; }
export i32 readUpper(i32 index) { return upper[index]; }
export u32 pairAddress() { return cast(u32, cast(u8*, pair.first)); }
export u32 lowerAddress() { return cast(u32, cast(u8*, lower)); }
export u32 upperAddress() { return cast(u32, cast(u8*, upper)); }
export i32 readSlice(u32 length, u32 index) { i32[] view = slice(pair.first, length); return view[index]; }
export void writeSlice(u32 length, u32 index, i32 value) { i32[] view = slice(pair.first, length); view[index] = value; }
export i32 readLiteral() { return pair.first[4]; }
export i32 readThroughPointer(i32 index) { i32* pointer = upper; return pointer[index]; }
export i32 readUnsigned(u32 index) { return upper[index]; }
export i32 localNegative(i32 index) {
    Pair local;
    local.first[3] = 9;
    return local.second[index];
}
export i32 localFields(i32 index, i32 value) {
    Pair local;
    local.second[0] = 7;
    local.first[index] = value;
    return local.second[0];
}
void overrun(i32 index, i32 value) { i32[8] buffer; buffer[index] = value; }
export i32 callerFrame(i32 index, i32 value) {
    i32[8] mine;
    mine[0] = 7;
    overrun(index, value);
    return mine[0];
}
`

// An index outside an array or a slice is not checked: it reads and writes the neighbour, in
// the static data and on the stack, where a callee reaches the frame of its caller. Only an
// address outside the memory traps.
func TestRuntimeSafetyBoundsAreNotChecked(test *testing.T) {
	test.Parallel()
	pinRuntimeSafety(test, boundsProgram, cupbokki.DefaultOptions(), `
const size = exports.memory.buffer.byteLength;
console.log('memory bytes = ' + size);
console.log('pair, lower, upper at ' + [exports.pairAddress(), exports.lowerAddress(), exports.upperAddress()].join(', '));
attempt('first[4] = 44, then second[0]', () => { exports.writeFirst(4, 44); return exports.readSecond(0); });
attempt('first[5] = 55, then second[1]', () => { exports.writeFirst(5, 55); return exports.readSecond(1); });
attempt('read first[4]', () => exports.readFirst(4));
attempt('read first[4] with a literal index', () => exports.readLiteral());
attempt('lower[4] = 99, then upper[0]', () => { exports.writeLower(4, 99); return exports.readUpper(0); });
attempt('read pointer[-1] where the pointer is upper', () => exports.readThroughPointer(-1));
attempt('local struct: read second[-1] after first[3] = 9', () => exports.localNegative(-1));
attempt('slice of length 4, read [4]', () => exports.readSlice(4, 4));
attempt('slice of length 0, read [5]', () => exports.readSlice(0, 5));
attempt('slice of length 4, [6] = 66, then second[2]', () => { exports.writeSlice(4, 6, 66); return exports.readSecond(2); });
attempt('local struct: first[4] = 5, then second[0]', () => exports.localFields(4, 5));
attempt('local struct: first[3] = 5, then second[0]', () => exports.localFields(3, 5));
attempt('callee buffer[8] = 5, then the array of the caller', () => exports.callerFrame(8, 5));
attempt('callee buffer[7] = 5, then the array of the caller', () => exports.callerFrame(7, 5));
const firstOutside = (size - exports.pairAddress()) / 4;
attempt('read first[last index inside the memory]', () => exports.readFirst(firstOutside - 1));
attempt('read first[first index outside the memory]', () => exports.readFirst(firstOutside));
attempt('write first[first index outside the memory]', () => exports.writeFirst(firstOutside, 1));
attempt('read first[0x10000000]', () => exports.readFirst(0x10000000));
attempt('first[0] = 11, then read first[0x40000000] (the offset wraps to 0)', () => { exports.writeFirst(0, 11); return exports.readFirst(0x40000000); });
attempt('read slice [0x20000000]', () => exports.readSlice(4, 0x20000000));
`, `
memory bytes = 131072
pair, lower, upper at 65536, 65568, 65584
first[4] = 44, then second[0] = 44
first[5] = 55, then second[1] = 55
read first[4] = 44
read first[4] with a literal index = 44
lower[4] = 99, then upper[0] = 99
read pointer[-1] where the pointer is upper = 4
local struct: read second[-1] after first[3] = 9 = 9
slice of length 4, read [4] = 44
slice of length 0, read [5] = 55
slice of length 4, [6] = 66, then second[2] = 66
local struct: first[4] = 5, then second[0] = 5
local struct: first[3] = 5, then second[0] = 7
callee buffer[8] = 5, then the array of the caller = 5
callee buffer[7] = 5, then the array of the caller = 7
read first[last index inside the memory] = 0
read first[first index outside the memory] ! RuntimeError: memory access out of bounds
write first[first index outside the memory] ! RuntimeError: memory access out of bounds
read first[0x10000000] ! RuntimeError: memory access out of bounds
first[0] = 11, then read first[0x40000000] (the offset wraps to 0) = 11
read slice [0x20000000] ! RuntimeError: memory access out of bounds
`)
}

// The design says that the name of an array is a pointer to its first element and that p[i] is
// *(p + i), so a negative index of a global array reads the memory before the array, as it does
// through a pointer and in a local array. Folding the base address into the load offset
// would prevent the required wrapping addition.
func TestRuntimeSafetyNegativeIndexOfGlobalArray(test *testing.T) {
	test.Parallel()
	const script = `
attempt('pointer[-1] where the pointer is upper', () => exports.readThroughPointer(-1));
attempt('upper[-1]', () => exports.readUpper(-1));
attempt('upper[0xFFFFFFFF] with a u32 index', () => exports.readUnsigned(-1));
attempt('second[-1] after first[3] = 33', () => { exports.writeFirst(3, 33); return exports.readSecond(-1); });
`
	const wanted = `
pointer[-1] where the pointer is upper = 4
upper[-1] = 4
upper[0xFFFFFFFF] with a u32 index = 4
second[-1] after first[3] = 33 = 33
`
	for _, inlineLimit := range safetyInlineLimits() {
		options := cupbokki.DefaultOptions()
		options.InlineLimit = inlineLimit
		module := compileProgram(test, boundsProgram, options)
		found := normalizedLines(verify.Module(test, module, "", safetyScript+script))
		if found != normalizedLines(wanted) {
			test.Errorf("inline limit %d:\n--- found ---\n%s\n--- wanted ---\n%s", inlineLimit, found, normalizedLines(wanted))
		}
	}
}

const nullProgram = `
struct Wide { i32[5] padding; i32 field; }
export i32 readNull() { i32* pointer = null; return *pointer; }
export void writeNull(i32 value) { i32* pointer = null; *pointer = value; }
export i32 read(i32* pointer) { return *pointer; }
export void write(i32* pointer, i32 value) { *pointer = value; }
export i32 readField(Wide* wide) { return wide.field; }
export void writeField(Wide* wide, i32 value) { wide.field = value; }
export u32 readByte(u8* pointer) { return *pointer; }
export i64 readWide(i64* pointer) { return *pointer; }
`

// Null is address 0 and the 16 bytes from there are ordinary memory: reading through null gives
// what was last written there, writing succeeds. An access traps only when one of its bytes lies
// outside the memory, and a trapped write stores nothing.
func TestRuntimeSafetyNullAndWildPointers(test *testing.T) {
	test.Parallel()
	pinRuntimeSafety(test, nullProgram, cupbokki.DefaultOptions(), `
const size = exports.memory.buffer.byteLength;
console.log('memory bytes = ' + size);
attempt('read *null', () => exports.readNull());
attempt('read at 12', () => exports.read(12));
attempt('read null.field (address 20)', () => exports.readField(0));
attempt('write *null = 0x11223344', () => exports.writeNull(0x11223344));
attempt('read *null again', () => exports.readNull().toString(16));
attempt('read byte at 3', () => exports.readByte(3).toString(16));
attempt('write at 12, read at 12', () => { exports.write(12, -5); return exports.read(12); });
attempt('write null.field, read at 20', () => { exports.writeField(0, 77); return exports.read(20); });
attempt('guard bytes', () => [...new Uint8Array(exports.memory.buffer, 0, 16)].join(' '));
attempt('read the last 4 bytes', () => exports.read(size - 4));
attempt('read 4 bytes at size - 3', () => exports.read(size - 3));
attempt('read at size', () => exports.read(size));
attempt('read at 0xFFFFFFFC', () => exports.read(-4));
attempt('read 8 bytes at size - 4', () => exports.readWide(size - 4));
attempt('write 4 bytes at size - 2', () => exports.write(size - 2, -1));
attempt('the last 2 bytes after the trapped write', () => [...new Uint8Array(exports.memory.buffer, size - 2, 2)].join(' '));
attempt('read field of a pointer at size - 20', () => exports.readField(size - 20));
`, `
memory bytes = 65536
read *null = 0
read at 12 = 0
read null.field (address 20) = 0
write *null = 0x11223344 = undefined
read *null again = 11223344
read byte at 3 = 11
write at 12, read at 12 = -5
write null.field, read at 20 = 77
guard bytes = 68 51 34 17 0 0 0 0 0 0 0 0 251 255 255 255
read the last 4 bytes = 0
read 4 bytes at size - 3 ! RuntimeError: memory access out of bounds
read at size ! RuntimeError: memory access out of bounds
read at 0xFFFFFFFC ! RuntimeError: memory access out of bounds
read 8 bytes at size - 4 ! RuntimeError: memory access out of bounds
write 4 bytes at size - 2 ! RuntimeError: memory access out of bounds
the last 2 bytes after the trapped write = 0 0
read field of a pointer at size - 20 ! RuntimeError: memory access out of bounds
`)
}

const stackProgram = `
export u32 framed(u32 level) {
    u8[32] buffer;
    buffer[0] = 1;
    if (level == 0) { return cast(u32, cast(u8*, buffer)); }
    return framed(level - 1);
}
export u32 endlessFramed(u32 level) {
    u8[32] buffer;
    buffer[0] = 1;
    return endlessFramed(level + 1) + buffer[0];
}
export u32 endlessPlain(u32 level) { return endlessPlain(level + 1) + 1; }
export u32 divideInFrame(u32 divisor) {
    u8[32] buffer;
    buffer[0] = 1;
    return 100 / divisor + buffer[0];
}
export u32 stop(u32 value) {
    if (value == 0) { unreachable(); }
    return value;
}
export u32 stopInFrame(u32 value) {
    u8[32] buffer;
    buffer[0] = 1;
    if (value == 0) { unreachable(); }
    return value + buffer[0];
}
export u32 plainThroughFrame(u32 level) {
    u8[32] buffer;
    buffer[0] = 1;
    return endlessPlain(level) + buffer[0];
}
export u32 parameterFrame(u32 a) { u32* pointer = &a; *pointer += 1; return a; }
`

// A parameter whose address is taken lies in a frame as well; the compiler does not reject this
// frame when the stack is too small for it, so the first call traps.
const parameterFrameProgram = `
export u32 parameterFrame(u32 a) { u32* pointer = &a; *pointer += 1; return a; }
export u32 plain(u32 a) { return a + 1; }
`

const stackSafetyScript = `
attempt('framed(0): the address of the first frame', () => exports.framed(0));
attempt('framed(0) again', () => exports.framed(0));
attempt('framed(1)', () => exports.framed(1));
attempt('stop(0)', () => exports.stop(0));
attempt('stop(3)', () => exports.stop(3));
attempt('endlessPlain', () => exports.endlessPlain(0));
attempt('framed(0) after the engine ran out of stack', () => exports.framed(0));
attempt('divideInFrame(0)', () => exports.divideInFrame(0));
attempt('framed(0) after one trap inside a frame', () => exports.framed(0));
attempt('stopInFrame(0)', () => exports.stopInFrame(0));
attempt('framed(0) after two traps inside a frame', () => exports.framed(0));
attempt('plainThroughFrame', () => exports.plainThroughFrame(0));
attempt('framed(0) after three traps inside a frame', () => exports.framed(0));
attempt('endlessFramed', () => exports.endlessFramed(0));
attempt('framed(0) after the stack overflow', () => exports.framed(0));
attempt('stop(3) after the stack overflow', () => exports.stop(3));
attempt('parameterFrame(1) after the stack overflow', () => exports.parameterFrame(1));
const other = fresh();
attempt('framed(0) in a new instance', () => other.framed(0));
let cycles = 0;
const leaking = fresh();
try { while (true) { try { leaking.divideInFrame(0); } catch (error) { if (error.message !== 'divide by zero') throw error; } leaking.framed(0); cycles += 1; } } catch (error) { console.log('trap and call cycles before the stack is used up = ' + cycles + ', then ' + error.constructor.name + ': ' + error.message); }
`

// A function with a frame that finds no room traps with unreachable; a function without a frame
// that recurses without end runs into the limit of the engine, a RangeError. No trap gives the
// frames of the calls it ended back: each one lowers the stack for the rest of the life of the
// instance, and after an overflow no function with a frame can run in it again.
func TestRuntimeSafetyStackOverflow(test *testing.T) {
	test.Parallel()
	pinRuntimeSafety(test, stackProgram, cupbokki.DefaultOptions(), stackSafetyScript, `
framed(0): the address of the first frame = 65488
framed(0) again = 65488
framed(1) = 65456
stop(0) ! RuntimeError: unreachable
stop(3) = 3
endlessPlain ! RangeError: Maximum call stack size exceeded
framed(0) after the engine ran out of stack = 65488
divideInFrame(0) ! RuntimeError: divide by zero
framed(0) after one trap inside a frame = 65456
stopInFrame(0) ! RuntimeError: unreachable
framed(0) after two traps inside a frame = 65424
plainThroughFrame ! RangeError: Maximum call stack size exceeded
framed(0) after three traps inside a frame = 65392
endlessFramed ! RuntimeError: unreachable
framed(0) after the stack overflow ! RuntimeError: unreachable
stop(3) after the stack overflow = 3
parameterFrame(1) after the stack overflow ! RuntimeError: unreachable
framed(0) in a new instance = 65488
trap and call cycles before the stack is used up = 2046, then RuntimeError: unreachable
`)
	small := cupbokki.DefaultOptions()
	small.StackSize = 256
	pinRuntimeSafety(test, stackProgram, small, stackSafetyScript, `
framed(0): the address of the first frame = 208
framed(0) again = 208
framed(1) = 176
stop(0) ! RuntimeError: unreachable
stop(3) = 3
endlessPlain ! RangeError: Maximum call stack size exceeded
framed(0) after the engine ran out of stack = 208
divideInFrame(0) ! RuntimeError: divide by zero
framed(0) after one trap inside a frame = 176
stopInFrame(0) ! RuntimeError: unreachable
framed(0) after two traps inside a frame = 144
plainThroughFrame ! RangeError: Maximum call stack size exceeded
framed(0) after three traps inside a frame = 112
endlessFramed ! RuntimeError: unreachable
framed(0) after the stack overflow ! RuntimeError: unreachable
stop(3) after the stack overflow = 3
parameterFrame(1) after the stack overflow ! RuntimeError: unreachable
framed(0) in a new instance = 208
trap and call cycles before the stack is used up = 6, then RuntimeError: unreachable
`)
	tiny := cupbokki.DefaultOptions()
	tiny.StackSize = 32
	pinRuntimeSafety(test, parameterFrameProgram, tiny, `
attempt('parameterFrame(1)', () => exports.parameterFrame(1));
attempt('parameterFrame(1) again', () => exports.parameterFrame(1));
attempt('plain(3)', () => exports.plain(3));
`, `
parameterFrame(1) ! RuntimeError: unreachable
parameterFrame(1) again ! RuntimeError: unreachable
plain(3) = 4
`)
	enough := cupbokki.DefaultOptions()
	enough.StackSize = 64
	pinRuntimeSafety(test, parameterFrameProgram, enough, `
attempt('parameterFrame(1)', () => exports.parameterFrame(1));
attempt('parameterFrame(1) again', () => exports.parameterFrame(1));
`, `
parameterFrame(1) = 2
parameterFrame(1) again = 2
`)
}

// Local variables that need more memory than the whole stack are a compile error, not a trap.
func TestRuntimeSafetyFrameLargerThanTheStack(test *testing.T) {
	test.Parallel()
	for _, inlineLimit := range safetyInlineLimits() {
		options := cupbokki.DefaultOptions()
		options.InlineLimit = inlineLimit
		const source = "export u32 large(u32 index) { u8[100000] big; big[index] = 1; return big[0]; }\n"
		code, _ := firstErrorCode(source, options)
		if code != "B0503" {
			test.Errorf("inline limit %d: a frame of 100000 bytes on a stack of 65536 bytes: found %q, wanted the compile error B0503", inlineLimit, code)
		}
		options.StackSize = 1 << 20
		code, _ = firstErrorCode(source, options)
		if code != "" {
			test.Errorf("inline limit %d: a frame of 100000 bytes on a stack of 1 MiB: found the compile error %s", inlineLimit, code)
		}
	}
}

const growProgram = `
export i32 grow(u32 count) { return memory.grow(count); }
export u32 pages() { return memory.size(); }
`

// memory.grow gives the size before, or -1 without changing anything when the limit of the
// module or of the engine (65536 pages) would be passed.
func TestRuntimeSafetyMemoryGrow(test *testing.T) {
	test.Parallel()
	pinRuntimeSafety(test, growProgram, safetyOptions(2, 3), `
attempt('pages', () => exports.pages());
attempt('grow(0)', () => exports.grow(0));
attempt('grow(2)', () => exports.grow(2));
attempt('pages after the failed grow', () => exports.pages());
attempt('grow(1)', () => exports.grow(1));
attempt('pages', () => exports.pages());
attempt('grow(1) at the limit', () => exports.grow(1));
attempt('grow(0) at the limit', () => exports.grow(0));
attempt('grow(0xFFFFFFFF)', () => exports.grow(-1));
attempt('pages', () => exports.pages());
attempt('memory bytes', () => exports.memory.buffer.byteLength);
`, `
pages = 2
grow(0) = 2
grow(2) = -1
pages after the failed grow = 2
grow(1) = 2
pages = 3
grow(1) at the limit = -1
grow(0) at the limit = 3
grow(0xFFFFFFFF) = -1
pages = 3
memory bytes = 196608
`)
	pinRuntimeSafety(test, growProgram, cupbokki.DefaultOptions(), `
attempt('pages', () => exports.pages());
attempt('grow(65536)', () => exports.grow(65536));
attempt('grow(0xFFFFFFFF)', () => exports.grow(-1));
attempt('pages', () => exports.pages());
attempt('grow(3)', () => exports.grow(3));
attempt('pages', () => exports.pages());
`, `
pages = 1
grow(65536) = -1
grow(0xFFFFFFFF) = -1
pages = 1
grow(3) = 1
pages = 4
`)
}

const heapSafetyProgram = `
import heap "heap.bokki";
export u32 allocate(u32 byteCount, u32 alignment) { return cast(u32, heap.allocate(byteCount, alignment)); }
export void reset() { heap.reset(); }
export u32 heapStart() { return cast(u32, memory.heap()); }
export u32 pages() { return memory.size(); }
`

// heap.allocate gives null when the alignment is not a power of two, when the block would end
// at or after 4 GiB and when the memory cannot grow; a failure changes nothing, so a smaller
// block can still be had. A block of no bytes gives the next free address, which is the size of
// the memory when the heap is full.
func TestRuntimeSafetyHeapExhaustion(test *testing.T) {
	test.Parallel()
	pinRuntimeSafety(test, heapSafetyProgram, safetyOptions(2, 4), `
attempt('heap start', () => exports.heapStart());
attempt('pages', () => exports.pages());
attempt('allocate(0, 1)', () => exports.allocate(0, 1));
attempt('allocate(0, 1) again', () => exports.allocate(0, 1));
attempt('allocate(1, 1)', () => exports.allocate(1, 1));
attempt('allocate(1, 1)', () => exports.allocate(1, 1));
attempt('allocate(4, 16)', () => exports.allocate(4, 16));
attempt('allocate(4, 0): alignment 0', () => exports.allocate(4, 0));
attempt('allocate(4, 3): alignment 3', () => exports.allocate(4, 3));
attempt('allocate(4, 24): alignment 24', () => exports.allocate(4, 24));
attempt('allocate(4, 65536)', () => exports.allocate(4, 65536));
attempt('allocate(0xFFFFFFF0, 1)', () => exports.allocate(0xFFFFFFF0, 1));
attempt('allocate(0xFFFFFFFF, 16)', () => exports.allocate(0xFFFFFFFF, 16));
attempt('allocate(0xFFFE0000, 1)', () => exports.allocate(0xFFFE0000, 1));
attempt('allocate(0x80000000, 1)', () => exports.allocate(0x80000000, 1));
attempt('allocate(4, 0x80000000)', () => exports.allocate(4, 0x80000000));
attempt('allocate(0, 0x80000000)', () => exports.allocate(0, 0x80000000));
attempt('pages after the failures', () => exports.pages());
attempt('allocate(8, 8) after the failures', () => exports.allocate(8, 8));
attempt('allocate(65536, 1): grows by one page', () => exports.allocate(65536, 1));
attempt('pages', () => exports.pages());
attempt('allocate(65521, 1): one byte more than the limit holds', () => exports.allocate(65521, 1));
attempt('allocate(65520, 1): exactly up to the limit', () => exports.allocate(65520, 1));
attempt('pages', () => exports.pages());
attempt('allocate(0, 1) in a full heap', () => exports.allocate(0, 1));
attempt('allocate(1, 1) in a full heap', () => exports.allocate(1, 1));
attempt('allocate(0, 2) in a full heap', () => exports.allocate(0, 2));
exports.reset();
attempt('allocate(1, 1) after reset', () => exports.allocate(1, 1));
attempt('pages after reset', () => exports.pages());
`, `
heap start = 65536
pages = 2
allocate(0, 1) = 65536
allocate(0, 1) again = 65536
allocate(1, 1) = 65536
allocate(1, 1) = 65537
allocate(4, 16) = 65552
allocate(4, 0): alignment 0 = 0
allocate(4, 3): alignment 3 = 0
allocate(4, 24): alignment 24 = 0
allocate(4, 65536) = 131072
allocate(0xFFFFFFF0, 1) = 0
allocate(0xFFFFFFFF, 16) = 0
allocate(0xFFFE0000, 1) = 0
allocate(0x80000000, 1) = 0
allocate(4, 0x80000000) = 0
allocate(0, 0x80000000) = 0
pages after the failures = 3
allocate(8, 8) after the failures = 131080
allocate(65536, 1): grows by one page = 131088
pages = 4
allocate(65521, 1): one byte more than the limit holds = 0
allocate(65520, 1): exactly up to the limit = 196624
pages = 4
allocate(0, 1) in a full heap = 262144
allocate(1, 1) in a full heap = 0
allocate(0, 2) in a full heap = 262144
allocate(1, 1) after reset = 65536
pages after reset = 4
`)
}

const bulkProgram = `
export void fill(u8* to, u32 value, u32 count) { memory.fill(to, value, count); }
export void copy(u8* to, u8* from, u32 count) { memory.copy(to, from, count); }
`

// memory.fill and memory.copy check the whole range first: a range that leaves the memory traps
// and writes nothing. A count of 0 is allowed at the size of the memory and traps beyond it.
func TestRuntimeSafetyBulkMemory(test *testing.T) {
	test.Parallel()
	pinRuntimeSafety(test, bulkProgram, safetyOptions(2, 0), `
const size = exports.memory.buffer.byteLength;
const bytes = (address, count) => [...new Uint8Array(exports.memory.buffer, address, count)].join(' ');
console.log('memory bytes = ' + size);
attempt('fill the last 4 bytes', () => { exports.fill(size - 4, 0xAB, 4); return bytes(size - 4, 4); });
attempt('fill 8 bytes at size - 12 with 0x1CD', () => { exports.fill(size - 12, 0x1CD, 8); return bytes(size - 12, 8); });
attempt('fill 8 bytes at size - 4', () => exports.fill(size - 4, 0x11, 8));
attempt('the last 4 bytes after the trapped fill', () => bytes(size - 4, 4));
attempt('fill 0 bytes at size', () => exports.fill(size, 1, 0));
attempt('fill 0 bytes at size + 1', () => exports.fill(size + 1, 1, 0));
attempt('fill 0 bytes at 0xFFFFFFFF', () => exports.fill(-1, 1, 0));
attempt('fill 0xFFFFFFFF bytes at 100', () => exports.fill(100, 0x22, -1));
attempt('the bytes at 100 after the trapped fill', () => bytes(100, 4));
attempt('copy 8 bytes from size - 12 to 200', () => { exports.copy(200, size - 12, 8); return bytes(200, 8); });
attempt('copy 8 bytes from 200 to size - 4', () => exports.copy(size - 4, 200, 8));
attempt('the last 4 bytes after the trapped copy', () => bytes(size - 4, 4));
attempt('copy 8 bytes from size - 4 to 300', () => exports.copy(300, size - 4, 8));
attempt('the bytes at 300 after the trapped copy', () => bytes(300, 8));
attempt('copy 0 bytes from size to size', () => exports.copy(size, size, 0));
attempt('copy 0 bytes from size + 1 to 0', () => exports.copy(0, size + 1, 0));
attempt('copy 0 bytes from 0 to size + 1', () => exports.copy(size + 1, 0, 0));
attempt('copy 6 bytes from 200 to 202 (overlapping)', () => { exports.copy(202, 200, 6); return bytes(200, 8); });
attempt('fill the guard: 16 bytes at 0', () => { exports.fill(0, 0xEE, 16); return bytes(0, 16); });
`, `
memory bytes = 131072
fill the last 4 bytes = 171 171 171 171
fill 8 bytes at size - 12 with 0x1CD = 205 205 205 205 205 205 205 205
fill 8 bytes at size - 4 ! RuntimeError: memory access out of bounds
the last 4 bytes after the trapped fill = 171 171 171 171
fill 0 bytes at size = undefined
fill 0 bytes at size + 1 ! RuntimeError: memory access out of bounds
fill 0 bytes at 0xFFFFFFFF ! RuntimeError: memory access out of bounds
fill 0xFFFFFFFF bytes at 100 ! RuntimeError: memory access out of bounds
the bytes at 100 after the trapped fill = 0 0 0 0
copy 8 bytes from size - 12 to 200 = 205 205 205 205 205 205 205 205
copy 8 bytes from 200 to size - 4 ! RuntimeError: memory access out of bounds
the last 4 bytes after the trapped copy = 171 171 171 171
copy 8 bytes from size - 4 to 300 ! RuntimeError: memory access out of bounds
the bytes at 300 after the trapped copy = 0 0 0 0 0 0 0 0
copy 0 bytes from size to size = undefined
copy 0 bytes from size + 1 to 0 ! RuntimeError: memory access out of bounds
copy 0 bytes from 0 to size + 1 ! RuntimeError: memory access out of bounds
copy 6 bytes from 200 to 202 (overlapping) = 205 205 205 205 205 205 205 205
fill the guard: 16 bytes at 0 = 238 238 238 238 238 238 238 238 238 238 238 238 238 238 238 238
`)
}

const vectorCastProgram = `
f32[4] input;
i32[4] output;
export u32 inputAddress() { return cast(u32, cast(u8*, input)); }
export u32 outputAddress() { return cast(u32, cast(u8*, output)); }
export void toSigned() { i32x4.store(output, cast(i32x4, f32x4.load(input))); }
export void toUnsigned() { u32x4.store(cast(u32*, cast(u8*, output)), cast(u32x4, f32x4.load(input))); }
`

// The conversion of real lanes to integer lanes ends at the same values as the scalar cast.
func TestRuntimeSafetyVectorCastSaturates(test *testing.T) {
	test.Parallel()
	pinRuntimeSafety(test, vectorCastProgram, cupbokki.DefaultOptions(), `
const input = new Float32Array(exports.memory.buffer, exports.inputAddress(), 4);
const signed = new Int32Array(exports.memory.buffer, exports.outputAddress(), 4);
const unsignedLanes = new Uint32Array(exports.memory.buffer, exports.outputAddress(), 4);
for (const values of [[NaN, Infinity, -Infinity, -1.5], [1e30, -1e30, 2147483648, 3.75], [4294967296, -0.5, 4294967040, -2147483904]]) {
  input.set(values);
  attempt('cast(i32x4, [' + values.join(', ') + '])', () => { exports.toSigned(); return [...signed].join(', '); });
  attempt('cast(u32x4, [' + values.join(', ') + '])', () => { exports.toUnsigned(); return [...unsignedLanes].join(', '); });
}
`, `
cast(i32x4, [NaN, Infinity, -Infinity, -1.5]) = 0, 2147483647, -2147483648, -1
cast(u32x4, [NaN, Infinity, -Infinity, -1.5]) = 0, 4294967295, 0, 0
cast(i32x4, [1e+30, -1e+30, 2147483648, 3.75]) = 2147483647, -2147483648, 2147483647, 3
cast(u32x4, [1e+30, -1e+30, 2147483648, 3.75]) = 4294967295, 0, 2147483648, 3
cast(i32x4, [4294967296, -0.5, 4294967040, -2147483904]) = 2147483647, 0, 2147483647, -2147483648
cast(u32x4, [4294967296, -0.5, 4294967040, -2147483904]) = 4294967295, 0, 4294967040, 0
`)
}
