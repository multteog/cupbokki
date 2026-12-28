package bokki

import (
	"strings"
	"testing"
)

// The mistakes of a C programmer are answered with the way bokki script writes the same thing.
func TestDiagnosticsForPortedCode(test *testing.T) {
	test.Parallel()
	for _, item := range []struct {
		source string
		code   string
		parts  []string
	}{
		{`static i32 n;`, CodeMissingSemicolon, []string{"'static' does not exist", "export"}},
		{`extern i32 n;`, CodeMissingSemicolon, []string{"'extern' does not exist", "import"}},
		{`unsigned x;`, CodeUnknownType, []string{"u8 u16 u32 u64 are unsigned"}},
		{`unsigned int x;`, CodeMissingSemicolon, []string{"u8 u16 u32 u64 are unsigned"}},
		{`void f() { static i32 n = 0; }`, CodeMissingSemicolon, []string{"'static' does not exist", "global"}},
		{`void f() { const i32 n = 1; }`, CodeDeclarationInFunction, []string{"'const' is only for top-level constants; remove it"}},
		{`void f(const u8* text) { }`, CodeDeclarationInFunction, []string{"'const' is only for top-level constants; remove it"}},
		{`void f(const u8* p) { }`, "", []string{"'const' does not qualify a type"}},
		{`void f() { end: return; }`, CodeConditionalOperator, []string{"the label 'end:' does not exist", "while, break and continue"}},
		{`void f(i32 x) { if (x == 1) { case 1: return; } }`, CodeConditionalOperator, []string{"'case' and ':' belong to switch", "chain of if and else"}},
		{`void f(i32 x) { if (x == 1) { default: return; } }`, CodeConditionalOperator, []string{"'default' and ':' belong to switch"}},
		{`i32 f(i32 x) { return x ? 1 : 2; }`, CodeConditionalOperator, []string{"the operator '?:' does not exist", "i32.select(whenTrue, whenFalse, condition)"}},
		{`i32 f(void) { return 1; }`, CodeExpectedName, []string{"write () instead of (void)"}},
		{`u32 f(i32 x) { return size(x); }`, CodeUnknownType, []string{"size takes a type, but 'x' is a value", "write size(i32)"}},
		{`f64 total; u32 f() { return size(total); }`, CodeUnknownType, []string{"write size(f64)"}},
		{`f32 f(f32 x) { return f32.sin(x); }`, CodeUnknownBuiltin, []string{`import math "math.bokki";`, "math.sin("}},
		{`f64 f(f64 x) { return f64.pow(x, x); }`, CodeUnknownBuiltin, []string{`import math64 "math64.bokki";`, "math64.pow("}},
		{`u32 f(u32 x) { return u32.abs(x); }`, CodeUnknownBuiltin, []string{"abs exists for i32 and i64"}},
		{`u32 f(u32 x) { return u32.clamp(x, 1, 2); }`, CodeUnknownBuiltin, []string{"u32.max(low, u32.min(x, high))"}},
		{`u32 f(u32 x) { return u32.sqrt(x); }`, CodeUnknownBuiltin, []string{"clz ctz popcnt rotl rotr min max select"}},
		{`int f() { return 1; }`, CodeUnknownType, []string{"write i32"}},
		{`char c;`, CodeUnknownType, []string{"write u8"}},
		{`void f(float x) { }`, CodeUnknownType, []string{"write f32"}},
		{`void f(double x) { }`, CodeUnknownType, []string{"write f64"}},
		{`void f(bool x) { }`, CodeUnknownType, []string{"there is no boolean type"}},
		{`void f(size_t x) { }`, CodeUnknownType, []string{"write u32"}},
		{`void f(uint8_t x) { }`, CodeUnknownType, []string{"write u8"}},
		{`void f(int64_t x) { }`, CodeUnknownType, []string{"write i64"}},
		{`u32 f(u32 x) { if (x & 1 == 0) { return 1; } return 0; }`, CodeOperandTypesDiffer, []string{"'==' binds tighter than '&'", "(a & b) == c"}},
		{`u32 f(u64 x, u64 y, u64 z) { if (x | y < z) { return 1; } return 0; }`, "", []string{"'<' binds tighter than '|'"}},
		{`void f() { u8* p = "abc"; }`, CodeTypeMismatch, []string{".address"}},
		{`f32 f() { return 0.5f; }`, CodeNumberSuffix, []string{"remove the suffix"}},
		{`i32 f(i32 a, i32 b) { return a, b; }`, CodeMissingSemicolon, []string{"the comma operator does not exist", "returns a structure"}},
		{`void f() { u8[] s = "abc" "def"; }`, CodeMissingSemicolon, []string{"not joined"}},
		{`u8* f(u8* p) { return 2 + p; }`, CodeOperandTypesDiffer, []string{"write pointer + count"}},
		{`i32 f(i32 x) { i32 n = x * 1.5; return n; }`, CodeLiteralKind, []string{"the other operand is an i32", "cast(f64, …)"}},
		{`i32 f(i32 x) { i32 n = 1.5 * x; return n; }`, CodeLiteralKind, []string{"the other operand is an i32"}},
		{`i32 f() { i32 n = 1.5; return n; }`, CodeLiteralKind, []string{"cast(i32, 1.5)"}},
	} {
		_, diagnostics := Compile([]byte(item.source), Options{Path: "main.bokki"})
		text := describeDiagnostics(diagnostics)
		if len(diagnostics) == 0 {
			test.Errorf("%s: compiled", item.source)
			continue
		}
		if item.code != "" && !strings.Contains(text, item.code+":") {
			test.Errorf("%s: wanted %s, found\n%s", item.source, item.code, text)
		}
		for _, part := range item.parts {
			if !strings.Contains(text, part) {
				test.Errorf("%s: the diagnostics do not say %q:\n%s", item.source, part, text)
			}
		}
	}
}

// The memory that is too small for one large global is reported at that global.
func TestMemoryNeedNamesTheLargestGlobal(test *testing.T) {
	test.Parallel()
	source := "u8 small;\nu8[400000] large;\nexport u32 f() { large[1] = 1; return cast(u32, large[1]) + cast(u32, small); }\n"
	_, diagnostics := Compile([]byte(source), Options{Path: "main.bokki", MemoryPages: 2})
	text := describeDiagnostics(diagnostics)
	if !strings.Contains(text, "main.bokki:2:12: "+CodeMemoryOptions) || !strings.Contains(text, "the global 'large' takes 400000 bytes") {
		test.Errorf("found\n%s", text)
	}
	_, diagnostics = Compile([]byte("export u32 f() { return 1; }"), Options{Path: "main.bokki", MemoryPages: 1, StackSize: 200000})
	if text := describeDiagnostics(diagnostics); !strings.Contains(text, "main.bokki:1:1: "+CodeMemoryOptions) {
		test.Errorf("found\n%s", text)
	}
}

// A function may end with a loop that never ends by itself.
func TestFunctionMayEndWithEndlessLoop(test *testing.T) {
	test.Parallel()
	runProgram(test, `
export i32 first() { while (true) { return 1; } }
export i32 search(i32 x) { while (true) { if (x > 3) { return x; } x += 1; } }
export i32 one(i32 x) { while (1) { x += 1; if (x > 10) { return x; } } }
export i32 nested(i32 x) { if (x > 0) { while (true) { x -= 3; if (x < 0) { return x; } } } else { return 7; } }
`, `
assert.strictEqual(exports.first(), 1);
assert.strictEqual(exports.search(0), 4);
assert.strictEqual(exports.one(0), 11);
assert.strictEqual(exports.nested(4), -2);
assert.strictEqual(exports.nested(0), 7);
`)
	checkErrorCase(test, errorCase{CodeMissingReturn, `i32 f(i32 x) { while (true) { if (x > 3) { break; } x += 1; } ⟪}⟫`}, Options{})
}
