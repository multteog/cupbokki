package bokki

import (
	"strings"
	"testing"
)

const vectorErrorPrelude = `
struct Mat2 { f32x4 rows; }
struct Plain { f32 x; }
f32x4 global;
u32 globalCount;
void nothing() { }
`

// Every error a vector can cause, reported exactly once at the marked text.
var vectorErrorCases = []errorCase{
	// A vector cannot cross the boundary of the module.
	{CodeVectorBoundary, `export void f(⟪f32x4⟫ v) { }`},
	{CodeVectorBoundary, `export ⟪i32x4⟫ f() { return i32x4.splat(0); }`},
	{CodeVectorBoundary, `export ⟪v128⟫ f(u32 a, ⟪u8x16⟫ b, f32 c, ⟪f64x2⟫ d) { return cast(v128, b); }`},
	{CodeVectorBoundary, `export void f(⟪Mat2⟫ m) { }`},
	{CodeVectorBoundary, `export ⟪Mat2⟫ f() { return Mat2.make(global); }`},
	{CodeVectorBoundary, `import environment "env" { void show(⟪v128⟫ bits); ⟪f64x2⟫ take(u32 index); Plain plain(⟪Mat2⟫ m); }`},

	// Lane numbers.
	{CodeLaneNumber, `void f(f32x4 v) { f32 x = v[⟪4⟫]; }`},
	{CodeLaneNumber, `void f(i8x16 v) { v[⟪16⟫] = 1; }`},
	{CodeLaneNumber, `void f(u64x2 v) { v[⟪2⟫] += 1; }`},
	{CodeLaneNumber, `void f(f32x4 v) { f32 x = v[⟪-1⟫]; }`},
	{CodeLaneNumber, `void f(f32x4* p) { p[0][⟪2 + 2⟫] = 1.0; }`},
	{CodeLaneNumber, `void f() { global[⟪size(f32x4)⟫] = 1.0; }`},
	{CodeLaneNumber, `void f(f32x4 v) { v = f32x4.shuffle(v, v, 0, 1, 2, ⟪8⟫); }`},
	{CodeLaneNumber, `void f(i16x8 v) { v = i16x8.shuffle(v, v, ⟪16⟫, 1, 2, 3, 4, 5, 6, ⟪99⟫); }`},
	{CodeLaneNumber, `void f(f32x4 v, f32* p) { v = f32x4.load_lane(p, v, ⟪4⟫); }`},
	{CodeLaneNumber, `void f(u8x16 v, u8* p) { u8x16.store_lane(p, v, ⟪16⟫); }`},
	{CodeNotConstant, `void f(f32x4 v, u32 n) { f32 x = v[⟪n⟫]; }`},
	{CodeNotConstant, `void f(f32x4 v) { f32 x = v[⟪globalCount⟫]; }`},
	{CodeNotConstant, `void f(f32x4 v, u32 n) { v = f32x4.shuffle(v, v, 0, ⟪n + 1⟫, 2, 3); }`},
	{CodeNotConstant, `void f(f32x4 v, f32* p, u32 n) { f32x4.store_lane(p, v, ⟪n⟫); }`},
	{CodeIndexType, `void f(f32x4 v) { f32 x = v[⟪1.5⟫]; }`},
	{CodeIndexType, `void f(f32x4 v) { v = f32x4.shuffle(v, v, 0, 1, 2, ⟪cast(u64, 3)⟫); }`},
	{CodeNotIndexable, `void f(v128 bits) { u32 x = ⟪bits[0]⟫; }`},
	{CodeNotAddressable, `void f(f32x4 v) { f32* p = ⟪&v[1]⟫; }`},
	{CodeNotAddressable, `void f(f32x4* v) { f32* p = ⟪&v[0][1]⟫; }`},
	{CodeNotAddressable, `void f() { f32* p = ⟪&global[1]⟫; }`},

	// Operators.
	{CodeOperandTypesDiffer, `void f(f32x4 a, i32x4 b) { a = ⟪a + b⟫; }`},
	{CodeOperandTypesDiffer, `void f(i32x4 a, u32x4 b) { a = ⟪a & b⟫; }`},
	{CodeOperandTypesDiffer, `void f(f32x4 a) { a = ⟪a * 2.0⟫; }`},
	{CodeOperandTypesDiffer, `void f(f32x4 a) { a = ⟪2.0 * a⟫; }`},
	{CodeOperandTypesDiffer, `void f(f32x4 a, f32 x) { a = ⟪a * x⟫; }`},
	{CodeOperandTypesDiffer, `void f(f32x4 a, f32 x) { a = ⟪x - a⟫; }`},
	{CodeOperandTypesDiffer, `void f(i32x4 a, i32x4 b) { a = ⟪a << b⟫; }`},
	{CodeOperandTypesDiffer, `void f(i32x4 a, i32 n) { a = ⟪a >> n⟫; }`},
	{CodeOperandTypesDiffer, `void f(i32x4 a, u64 n) { a = ⟪a << n⟫; }`},
	{CodeOperandTypesDiffer, `void f(f32x4 a, f64x2 b) { i32x4 m = ⟪a < b⟫; }`},
	{CodeOperandTypesDiffer, `void f(i32x4 a, f32x4 b) { ⟪a += b;⟫ }`},
	{CodeOperandTypesDiffer, `void f(i32x4 a, u32 n) { ⟪a += n;⟫ }`},
	{CodeLiteralKind, `void f(i32x4 a) { a[1] += ⟪1.5⟫; }`},
	{CodeOperandTypesDiffer, `void f(i32x4 a, u32 n) { ⟪a[1] += n;⟫ }`},
	{CodeOperatorType, `void f(v128 a) { a = ⟪a + a⟫; }`},
	{CodeOperatorType, `void f(v128 a) { a = ⟪~a⟫; }`},
	{CodeOperatorType, `void f(v128 a) { a = ⟪-a⟫; }`},
	{CodeOperatorType, `void f(f32x4 a) { a = ⟪~a⟫; }`},
	{CodeOperatorType, `void f(u32x4 a) { a = ⟪-a⟫; }`},
	{CodeOperatorType, `void f(u8x16 a) { a = ⟪-a⟫; }`},
	{CodeOperatorType, `void f(f64x2 a) { a = ⟪a << 1⟫; }`},
	{CodeOperatorType, `void f(i8x16 a) { ⟪a *= a;⟫ }`},
	{CodeOperatorType, `void f(i32x4 a) { ⟪a /= a;⟫ }`},
	{CodeOperatorType, `void f(f32x4 a) { ⟪a %= a;⟫ }`},
	{CodeOperatorType, `void f(Mat2 a) { ⟪a += a;⟫ }`},
	{CodeConditionType, `void f(i32x4 a, i32x4 b) { if (⟪a == b⟫) { } }`},
	{CodeConditionType, `void f(i32x4 a) { while (⟪a⟫) { } }`},
	{CodeConditionType, `i32 f(i32x4 a) { return !⟪a⟫; }`},
	{CodeConditionType, `i32 f(i32x4 a, i32 b) { return b != 0 && ⟪a⟫; }`},

	// Conversions.
	{CodeInvalidCast, `void f(f64x2 w) { f32x4 v = ⟪cast(f32x4, w)⟫; }`},
	{CodeInvalidCast, `void f(f32 x) { f32x4 v = ⟪cast(f32x4, x)⟫; }`},
	{CodeInvalidCast, `void f() { f32x4 v = ⟪cast(f32x4, 1.0)⟫; }`},
	{CodeInvalidCast, `void f(f32x4 v) { f32 x = ⟪cast(f32, v)⟫; }`},
	{CodeInvalidCast, `void f(i32x4 v) { i16x8 x = ⟪cast(i16x8, v)⟫; }`},
	{CodeInvalidCast, `void f(i32x4 v) { u8* x = ⟪cast(u8*, v)⟫; }`},
	{CodeInvalidCast, `void f(i32x4* v) { i32x4 x = ⟪cast(i32x4, v)⟫; }`},
	{CodeInvalidCast, `void f(i64x2 v) { f64x2 x = ⟪cast(f64x2, v)⟫; }`},

	// Values of the wrong type.
	{CodeTypeMismatch, `void f(f32x4 v, f64x2 w) { v = ⟪w⟫; }`},
	{CodeTypeMismatch, `void f(f32x4 v) { v = ⟪1.0⟫; }`},
	{CodeTypeMismatch, `void f(f32x4 v, u32 n) { v[0] = ⟪n⟫; }`},
	{CodeTypeMismatch, `void f(i8x16 v, u32 n) { v[0] = ⟪n⟫; }`},
	{CodeTypeMismatch, `void f(u8x16* v, i32 n) { v[0][0] = ⟪n⟫; }`},
	{CodeTypeMismatch, `f32x4 f(i32x4 v) { return ⟪v == v⟫; }`},
	{CodeTypeMismatch, `u32 f(i32x4 v) { return ⟪i32x4.all_true(v)⟫; }`},
	{CodeTypeMismatch, `i32 f(i32x4 v) { return ⟪i32x4.bitmask(v)⟫; }`},
	{CodeTypeMismatch, `void f(f32x4 v, f64x2 w) { v = f32x4.sqrt(⟪w⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, i32x4 w) { v = f32x4.min(v, ⟪w⟫); }`},
	{CodeTypeMismatch, `void f(u8x16 v, u16x8 w) { v = u8x16.narrow(⟪w⟫, w); }`},
	{CodeTypeMismatch, `void f(u16x8 v, i8x16 w) { v = u16x8.extend_low(⟪w⟫); }`},
	{CodeTypeMismatch, `void f(f64x2 v, f32x4 w) { v = f64x2.convert_low(⟪w⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, u8* p) { v = f32x4.load(⟪p⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, f32x4* p) { v = f32x4.load(⟪p⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, f32[] s) { v = f32x4.load(⟪s⟫); }`},
	{CodeTypeMismatch, `void f(u8x16 v, i8* p) { u8x16.store(⟪p⟫, v); }`},
	{CodeTypeMismatch, `void f(i8x16 v, i8* p) { u8x16.store(⟪p⟫, ⟪v⟫); }`},
	{CodeTypeMismatch, `void f(u32 n) { v128 bits = v128.load(⟪n⟫); }`},
	{CodeTypeMismatch, `void f(u8* p, f32x4 v) { v128.store(p, ⟪v⟫); }`},
	{CodeTypeMismatch, `void f(i32x4 v, i8* p) { v = i32x4.load16x4(⟪p⟫); }`},
	{CodeTypeMismatch, `void f(u32x4 v, i16* p) { v = u32x4.load16x4(⟪p⟫); }`},
	{CodeTypeMismatch, `void f(f64x2 v, f32* p) { v = f64x2.load_splat(⟪p⟫); }`},
	{CodeTypeMismatch, `void f(f64x2 v, f32* p) { v = f64x2.load_zero(⟪p⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, i32x4 w, f32* p) { v = f32x4.load_lane(p, ⟪w⟫, 0); }`},
	{CodeTypeMismatch, `void f(f32x4 v, u32 n) { v = f32x4.splat(⟪n⟫); }`},
	{CodeTypeMismatch, `void f(i8x16 v, u32 n) { v = i8x16.splat(⟪n⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, u32 n) { v = f32x4.make(1.0, ⟪n⟫, 3.0, ⟪v⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, i32x4 w) { v = f32x4.shuffle(v, ⟪w⟫, 0, 1, 2, 3); }`},
	{CodeTypeMismatch, `void f(f32x4 v, u32 n) { v = f32x4.reinterpret(⟪n⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, f64x2 w) { v = v128.bitselect(v, ⟪w⟫, v); }`},
	{CodeTypeMismatch, `void f(f32x4 v, u32 n) { v = v128.bitselect(v, v, ⟪n⟫); }`},
	{CodeTypeMismatch, `void f(f32x4 v, u32 n) { v = v128.bitselect(⟪n⟫, v, v); }`},
	{CodeTypeMismatch, `void f(i32x4 v, u32x4 w) { v = v128.andnot(v, ⟪w⟫); }`},
	{CodeTypeMismatch, `i32 f(u32 n) { return v128.any_true(⟪n⟫); }`},
	{CodeTypeMismatch, `void f(i32x4 v) { i64x2 w = ⟪v128.andnot(v, v)⟫; }`},
	{CodeTypeMismatch, `void f(f32x4 v) { Mat2 m = Mat2.make(⟪cast(i32x4, v)⟫); }`},
	{CodeTypeMismatch, `f32x4 f(f32x4 v) { return v; } void g(i32x4 w) { global = f(⟪w⟫); }`},
	{CodeVoidValue, `void f(f32x4 v) { v = f32x4.reinterpret(⟪nothing()⟫); }`},
	{CodeVoidValue, `void f(f32x4 v, f32* p) { v = ⟪f32x4.store(p, v)⟫; }`},

	// Built-in functions.
	{CodeArgumentCount, `void f(f32x4 v) { v = ⟪f32x4.make(1.0, 2.0)⟫; }`},
	{CodeArgumentCount, `void f(i8x16 v) { v = ⟪i8x16.make(1, 2, 3, 4)⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v) { v = ⟪f32x4.shuffle(v, v, 0)⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v) { v = ⟪f32x4.sqrt()⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v) { v = ⟪f32x4.min(v)⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v, f32* p) { v = ⟪f32x4.load(p, 0)⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v, f32* p) { ⟪f32x4.store(p)⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v) { v = ⟪f32x4.splat()⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v) { v = ⟪f32x4.reinterpret(v, v)⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v) { v = ⟪v128.bitselect(v, v)⟫; }`},
	{CodeArgumentCount, `void f(f32x4 v, f32* p) { v = ⟪f32x4.load_lane(p, v)⟫; }`},
	{CodeUnknownBuiltin, `void f(f32x4 v) { v = f32x4.⟪add⟫(v, v); }`},
	{CodeUnknownBuiltin, `void f(f32x4 v) { i32x4 m = i32x4.⟪eq⟫(v, v); }`},
	{CodeUnknownBuiltin, `void f(i32x4 v) { v = i32x4.⟪sqrt⟫(v); }`},
	{CodeUnknownBuiltin, `void f(f32x4 v) { v = f32x4.⟪bitselect⟫(v, v, v); }`},
	{CodeUnknownBuiltin, `void f(v128 v) { v = v128.⟪splat⟫(1); }`},
	{CodeUnknownBuiltin, `void f(v128 v) { v = v128.⟪shuffle⟫(v, v, 0); }`},
	{CodeUnknownBuiltin, `void f(u64x2 v) { v = u64x2.⟪min⟫(v, v); }`},
	{CodeUnknownBuiltin, `void f(u32x4 v) { v = u32x4.⟪abs⟫(v); }`},
	{CodeUnknownBuiltin, `void f(i8x16 v, i8* p) { v = i8x16.⟪load_zero⟫(p); }`},
	{CodeUnknownBuiltin, `void f(i8x16 v, i8* p) { v = i8x16.⟪load8x8⟫(p); }`},
	{CodeUnknownBuiltin, `void f(i32x4 v, i8* p) { v = i32x4.⟪load8x8⟫(p); }`},
	{CodeUnknownBuiltin, `void f(f32x4 v, f32* p) { v = f32x4.⟪load32x2⟫(p); }`},
	{CodeUnknownBuiltin, `void f(f32x4 v) { f32 x = f32x4.⟪extract_lane⟫(v, 0); }`},
	{CodeUnknownBuiltin, `void f(i32x4 v) { v = i32x4.⟪trunc_sat⟫(global); }`},
	{CodeUnknownBuiltin, `void f(u32x4 v) { v = u32x4.⟪dot⟫(v, v); }`},
	{CodeUnknownBuiltin, `void f(i8x16 v) { v = i8x16.⟪avgr⟫(v, v); }`},
	{CodeUnknownBuiltin, `void f(f32 x) { x = f32.⟪splat⟫(x); }`},
	{CodeUnknownBuiltin, `void f(Mat2 m) { m = Mat2.⟪splat⟫(global); }`},
	{CodeRelaxedSimdDisabled, `void f(f32x4 v) { v = f32x4.⟪relaxed_madd⟫(v, v, v); }`},
	{CodeRelaxedSimdDisabled, `void f(f32x4 v) { v = f32x4.⟪relaxed_min⟫(v); }`},
	{CodeUnknownBuiltin, `void f(f32x4 v) { v = f32x4.⟪relaxed_dot⟫(v, v); }`},

	// Declarations.
	{CodeNotConstant, `f32x4 one = ⟪f32x4.splat(1.0)⟫;`},
	{CodeNotConstant, `f32x4 one = ⟪f32x4.make(1.0, 2.0, 3.0, 4.0)⟫;`},
	{CodeTypeMismatch, `f32x4 one = ⟪1.0⟫;`},
	{CodeTypeMisuse, `const ⟪f32x4⟫ ONE = f32x4.splat(1.0);`},
	{CodeListInitializer, `f32x4[2] ⟪pair⟫ = { 1.0, 2.0 };`},
	{CodeListInitializer, `f32x4 ⟪pair⟫ = { 1.0, 2.0, 3.0, 4.0 };`},
	{CodeAbsentConstruct, `void f(f32 x) { f32x4 v = ⟪f32x4⟫(x); }`},
	{CodeNotAValue, `void f(f32x4 v) { v = ⟪f32x4⟫; }`},
	{CodeReservedName, `void f() { u32 ⟪i8x16⟫ = 1; }`},
	{CodeUnknownField, `void f(f32x4 v) { f32 x = v.⟪x⟫; }`},
	{CodeNotCallable, `void f(f32x4 v) { ⟪v.sqrt⟫(); }`},
}

func TestVectorErrors(test *testing.T) {
	covered := make(map[string]bool)
	for _, item := range vectorErrorCases {
		covered[item.code] = true
		item.source = vectorErrorPrelude + strings.ReplaceAll(item.source, "\n", " ") + "\n"
		checkErrorCase(test, item, Options{})
	}
	for _, source := range []string{
		`void f(i32x4 v, f32x4 w) { v = i32x4.relaxed_laneselect(v, v, ⟪w⟫); }`,
		`void f(f32x4 v, f32x4 w) { v = f32x4.relaxed_laneselect(v, v, ⟪w⟫); }`,
		`void f(i32x4 v, i8x16 w) { v = i32x4.relaxed_dot_add(w, w, ⟪w⟫); }`,
	} {
		checkErrorCase(test, errorCase{CodeTypeMismatch, source + "\n"}, Options{RelaxedSimd: true})
	}
	for _, code := range []string{CodeVectorBoundary, CodeLaneNumber, CodeRelaxedSimdDisabled} {
		if !covered[code] {
			test.Errorf("no case for the code %s", code)
		}
	}
}

// What the errors above forbid at the boundary is allowed inside the module, through pointers,
// and in a function that the entry file does not export to the host.
func TestVectorsInsideTheBoundaryAreAllowed(test *testing.T) {
	compileModule(test, vectorErrorPrelude+`
import environment "env" { void show(v128* bits, Mat2* m); f32x4* take(u32 index); }
f32x4 inner(f32x4 v, Mat2 m) { return v + m.rows; }
export void outer(f32x4* v, Mat2* m) { *v = inner(*v, *m); environment.show(cast(v128*, v), m); *environment.take(1) = *v; }
`, Options{})
}

// The operators that the design leaves out for a lane type are errors, each at the operation.
func TestMissingVectorOperatorsAreErrors(test *testing.T) {
	count := 0
	for _, lanes := range append([]string{"v128"}, laneTypeNames...) {
		for _, operator := range vectorBinaryOperators {
			if lanes != "v128" && operatorApplies(operator.word, lanes) {
				continue
			}
			result := lanes
			if isComparisonWord(operator.word) && lanes != "v128" {
				result = maskNameOf(lanes)
			}
			source := "void f(" + lanes + " a, " + lanes + " b) { " + result + " c = ⟪a " + operator.symbol + " b⟫; }\n"
			checkErrorCase(test, errorCase{CodeOperatorType, source}, Options{})
			count++
		}
		if lanes == "v128" || !operatorApplies("shl", lanes) {
			for _, symbol := range []string{"<<", ">>"} {
				checkErrorCase(test, errorCase{CodeOperatorType, "void f(" + lanes + " a) { " + lanes + " c = ⟪a " + symbol + " 1⟫; }\n"}, Options{})
				count++
			}
			checkErrorCase(test, errorCase{CodeOperatorType, "void f(" + lanes + " a) { " + lanes + " c = ⟪~a⟫; }\n"}, Options{})
		}
		if lanes == "v128" || !operatorApplies("neg", lanes) {
			checkErrorCase(test, errorCase{CodeOperatorType, "void f(" + lanes + " a) { " + lanes + " c = ⟪-a⟫; }\n"}, Options{})
		}
	}
	// v128: 14 operators and 2 shifts. Lane types: "%" ten times, "*" twice, "/" eight times,
	// "& | ^" and the shifts for the two real lane types, the four orderings of u64x2.
	if wanted := 16 + 10 + 2 + 8 + 6 + 4 + 4; count != wanted {
		test.Errorf("%d missing operators were checked, wanted %d", count, wanted)
	}
}
