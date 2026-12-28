package bokki

import (
	"strings"
	"testing"
)

func TestIntegerMinimumAndMaximum(test *testing.T) {
	test.Parallel()
	runProgram(test, `
u32 calls = 0;
i32 next(i32 value) { calls += 1; return value; }
export i32 minimumSigned(i32 a, i32 b) { return i32.min(a, b); }
export i32 maximumSigned(i32 a, i32 b) { return i32.max(a, b); }
export u32 minimumUnsigned(u32 a, u32 b) { return u32.min(a, b); }
export u32 maximumUnsigned(u32 a, u32 b) { return u32.max(a, b); }
export i64 minimumWide(i64 a, i64 b) { return i64.min(a, b); }
export i64 maximumWide(i64 a, i64 b) { return i64.max(a, b); }
export u64 minimumWideUnsigned(u64 a, u64 b) { return u64.min(a, b); }
export u64 maximumWideUnsigned(u64 a, u64 b) { return u64.max(a, b); }
export i32 clamp(i32 value) { return i32.max(0, i32.min(value, 255)); }
export i32 constantFirst(i32 value) { return i32.min(10, value); }
export u32 folded() { return u32.max(3, 4) + u32.min(3, 4) + cast(u32, i32.min(-1, 1) + 2); }
export i32 evaluatesOnce(i32 a, i32 b) { return i32.min(next(a), next(b)) + i32.max(next(a), 5); }
export u32 callCount() { return calls; }
`, `
assert.strictEqual(exports.minimumSigned(-3, 2), -3);
assert.strictEqual(exports.minimumSigned(2, -3), -3);
assert.strictEqual(exports.maximumSigned(-3, 2), 2);
assert.strictEqual(exports.maximumSigned(7, 7), 7);
assert.strictEqual(exports.minimumUnsigned(-1, 2) >>> 0, 2);
assert.strictEqual(exports.maximumUnsigned(-1, 2) >>> 0, 0xFFFFFFFF);
assert.strictEqual(exports.minimumWide(-5n, 3n), -5n);
assert.strictEqual(exports.maximumWide(-5n, 3n), 3n);
assert.strictEqual(BigInt.asUintN(64, exports.minimumWideUnsigned(-5n, 3n)), 3n);
assert.strictEqual(BigInt.asUintN(64, exports.maximumWideUnsigned(-5n, 3n)), 0xFFFFFFFFFFFFFFFBn);
assert.strictEqual(exports.clamp(-9), 0);
assert.strictEqual(exports.clamp(99), 99);
assert.strictEqual(exports.clamp(999), 255);
assert.strictEqual(exports.constantFirst(3), 3);
assert.strictEqual(exports.constantFirst(30), 10);
assert.strictEqual(exports.folded(), 4 + 3 + 1);
assert.strictEqual(exports.evaluatesOnce(4, 9), 4 + 5);
assert.strictEqual(exports.callCount(), 3);
`)
	got := functionListing(test, `export i32 f(i32 a, i32 b) { return i32.min(a, b); }`, "f")
	if want := "local.get 0; local.get 1; local.get 0; local.get 1; i32.lt_s; select"; !strings.HasSuffix(got, "i32.lt_s; select") || strings.Contains(got, "if") {
		test.Errorf("got  %s\nwant something like %s", got, want)
	}
	got = functionListing(test, `export u32 f() { return u32.max(3, 4); }`, "f")
	if got != "i32.const 4" {
		test.Errorf("u32.max of constants is not folded: %s", got)
	}
}

func TestSelect(test *testing.T) {
	test.Parallel()
	runProgram(test, `
u32 calls = 0;
i32 next(i32 value) { calls += 1; return value; }
export i32 choose(i32 a, i32 b, i32 condition) { return i32.select(a, b, condition); }
export u32 chooseUnsigned(u32 a, u32 b, i32 condition) { return u32.select(a, b, condition != 0); }
export i64 chooseWide(i64 a, i64 b, i32 condition) { return i64.select(a, b, condition); }
export u64 chooseWideUnsigned(u64 a, u64 b, i32 condition) { return u64.select(a, b, condition); }
export f32 chooseSingle(f32 a, f32 b, i32 condition) { return f32.select(a, b, condition); }
export f64 chooseDouble(f64 a, f64 b, i32 condition) { return f64.select(a, b, condition); }
export f32 absolute(f32 value) { return f32.select(value, 0.0 - value, value >= 0.0); }
export i32 constants(i32 condition) { return i32.select(10, 20, condition); }
export i32 constantTrue(i32 a) { return i32.select(1, a, a > 5); }
export i32 constantFalse(i32 a) { return i32.select(a, 2, a > 5); }
export i32 knownTrue(i32 a, i32 b) { return i32.select(next(a), next(b), true); }
export i32 knownFalse(i32 a, i32 b) { return i32.select(next(a), next(b), false); }
export i32 knownWithConstant(i32 a) { return i32.select(7, next(a), true) + i32.select(next(a), 8, false) + i32.select(1, 2, true); }
export i32 bothEvaluated(i32 a, i32 b, i32 condition) { return i32.select(next(a), next(b), next(condition)); }
export u32 callCount() { return calls; }
`, `
assert.strictEqual(exports.choose(1, 2, 1), 1);
assert.strictEqual(exports.choose(1, 2, 0), 2);
assert.strictEqual(exports.choose(1, 2, -8), 1);
assert.strictEqual(exports.chooseUnsigned(1, 2, 0), 2);
assert.strictEqual(exports.chooseWide(1n, 2n, 1), 1n);
assert.strictEqual(exports.chooseWideUnsigned(1n, 2n, 0), 2n);
assert.strictEqual(exports.chooseSingle(1.5, 2.5, 1), 1.5);
assert.strictEqual(exports.chooseDouble(1.5, 2.5, 0), 2.5);
assert.strictEqual(exports.absolute(-3), 3);
assert.strictEqual(exports.absolute(3), 3);
assert.strictEqual(exports.constants(1), 10);
assert.strictEqual(exports.constants(0), 20);
assert.strictEqual(exports.constantTrue(9), 1);
assert.strictEqual(exports.constantTrue(3), 3);
assert.strictEqual(exports.constantFalse(9), 9);
assert.strictEqual(exports.constantFalse(3), 2);
assert.strictEqual(exports.knownTrue(4, 5), 4);
assert.strictEqual(exports.knownFalse(4, 5), 5);
assert.strictEqual(exports.callCount(), 4);
assert.strictEqual(exports.knownWithConstant(3), 7 + 8 + 1);
assert.strictEqual(exports.callCount(), 6);
assert.strictEqual(exports.bothEvaluated(4, 5, 0), 5);
assert.strictEqual(exports.callCount(), 9);
`)
	if got := functionListing(test, `export i32 f() { return i32.select(1, 2, false); }`, "f"); got != "i32.const 2" {
		test.Errorf("select of constants is not folded: %s", got)
	}
}

func TestIntegerBuiltinDiagnostics(test *testing.T) {
	test.Parallel()
	for _, item := range []struct {
		source  string
		code    string
		message string
	}{
		{`i32 f(i32 a, u32 b) { return i32.min(a, b); }`, CodeTypeMismatch, "argument 2 of 'i32.min' has type u32, expected i32"},
		{`i32 f(i32 a) { return i32.max(a); }`, CodeArgumentCount, "'i32.max' takes 2 arguments"},
		{`i32 f(i32 a, f32 b) { return i32.select(a, b, 1); }`, CodeTypeMismatch, "argument 2 of 'i32.select' has type f32, expected i32"},
		{`i32 f(i32 a, f32 b) { return i32.select(a, a, b); }`, CodeConditionType, "argument 3 of 'i32.select' has type i32, not f32"},
		{`i32 f(i32 a) { return i32.select(a, a); }`, CodeArgumentCount, "'i32.select' takes 3 arguments"},
		{`const i32 A = i32.min(1, 2);`, CodeNotConstant, "cannot call a function"},
	} {
		_, found := Compile([]byte(item.source), Options{})
		if len(found) != 1 || found[0].Code != item.code || !strings.Contains(found[0].Message, item.message) {
			test.Errorf("%s\nexpected %s %q, found:\n%s", item.source, item.code, item.message, describeDiagnostics(found))
		}
	}
}
