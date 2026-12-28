package bokki

import (
	"strings"
	"testing"
)

// A constant stored in a small integer lies in the signed or in the unsigned range of its width.
func TestSmallIntegerConstantStores(test *testing.T) {
	test.Parallel()
	runProgram(test, `
struct Flags { u8 low; i8 signed; u16 wide; i16 short; }
u8[4] bytes = { -1, 255, 'a', -128 };
i8[3] signedBytes = { 200, -1, 127 };
u16[2] words = { -1, 65535 };
export u32 pointers(u8* p, i8* q, u16* r, i16* s) {
    *p = -1; *q = 200; *r = -2; *s = 65535;
    p[1] = 255; q[1] = -128; r[1] = 65535; s[1] = -32768;
    p[2] = ~0; p[3] = ~cast(u32, 15); r[2] = ~cast(u32, 0);
    return cast(u32, *p) + cast(u32, p[1]);
}
export i32 fields() {
    Flags flags = Flags.make(-1, 200, -1, 40000);
    Flags second;
    second.low = 255; second.signed = -1; second.wide = 65535; second.short = -2;
    return cast(i32, flags.low) + flags.signed + cast(i32, flags.wide) + flags.short + cast(i32, second.low) + second.signed + cast(i32, second.wide) + second.short;
}
export i32 inMemory() {
    Flags flags = Flags.make(-1, 200, -1, 40000);
    Flags* pointer = &flags;
    return cast(i32, pointer.low) + pointer.signed + cast(i32, pointer.wide) + pointer.short;
}
export u32 lists() { return cast(u32, bytes[0]) + cast(u32, bytes[3]) + cast(u32, signedBytes[0] + 300) + cast(u32, words[0]); }
export u32 runtimeStillWraps(u8* p, u32 value) { *p = value; Flags flags = Flags.make(value, 0, 0, 0); return cast(u32, *p) + cast(u32, flags.low); }
`, `
const view = new DataView(exports.memory.buffer);
assert.strictEqual(exports.pointers(70000, 70010, 70020, 70030), 510);
assert.strictEqual(view.getInt8(70010), -56);
assert.strictEqual(view.getUint8(70002), 255);
assert.strictEqual(view.getUint8(70003), 240);
assert.strictEqual(view.getUint16(70024, true), 65535);
assert.strictEqual(view.getInt8(70011), -128);
assert.strictEqual(view.getUint16(70020, true), 65534);
assert.strictEqual(view.getInt16(70030, true), -1);
assert.strictEqual(view.getInt16(70032, true), -32768);
const expected = 255 - 56 + 65535 + (40000 - 65536);
assert.strictEqual(exports.fields(), expected + 255 - 1 + 65535 - 2);
assert.strictEqual(exports.inMemory(), expected);
assert.strictEqual(exports.lists(), 255 + 128 + (300 - 56) + 65535);
assert.strictEqual(exports.runtimeStillWraps(70000, 300), 88);
`)
	if got := functionListing(test, `struct S { u8 a; i8 b; } export i32 f() { S s = S.make(3, -1); s.a = 200; return cast(i32, s.a) + s.b; }`, "f"); strings.Contains(got, "i32.and") || strings.Contains(got, "extend8_s") {
		test.Errorf("a constant field is cut at run time: %s", got)
	}
	for _, item := range []errorCase{
		{CodeLiteralRange, `void f(u8* p) { *p = ⟪300⟫; }`},
		{CodeLiteralRange, `void f(u8* p) { *p = ⟪-129⟫; }`},
		{CodeLiteralRange, `void f(i8* p) { *p = ⟪256⟫; }`},
		{CodeLiteralRange, `void f(u16* p) { p[1] = ⟪65536⟫; }`},
		{CodeLiteralRange, `void f(i16* p) { *p = ⟪-32769⟫; }`},
		{CodeLiteralRange, `void f(u8* p) { *p = ⟪150 + 150⟫; }`},
		{CodeLiteralRange, `void f(u8* p) { *p = ⟪~cast(u32, 255)⟫; }`},
		{CodeLiteralRange, `struct S { u8 a; } void f() { S s = S.make(⟪256⟫); }`},
		{CodeLiteralRange, `struct S { u8 a; } void f() { S s; s.a = ⟪1000⟫; }`},
		{CodeLiteralRange, `u8[2] list = { 1, ⟪256⟫ };`},
		{CodeLiteralRange, `const u32 LARGE = 300; void f(u8* p) { *p = ⟪LARGE⟫; }`},
	} {
		checkErrorCase(test, item, Options{})
	}
}

// An && or || that is the operand of another truth is not cut down to 0 or 1.
func TestNestedLogicalOperandsNeedNoBoolean(test *testing.T) {
	test.Parallel()
	source := `
import host "env" { i32 note(i32 value); }
export i32 f(i32 a, i32 b, i32 c) { if ((a && host.note(b)) || c) { return 1; } return 0; }
export i32 g(i32 a, i32 b) { return !(a && host.note(b)); }
export i32 value(i32 a, i32 b, i32 c) { return (a && host.note(b)) || c; }
`
	module := compileModule(test, source, Options{})
	for index := range module.Functions {
		function := &module.Functions[index]
		got := listing(test, function.Code)
		if function.Identifier != "value" && strings.Contains(got, "i32.ne") {
			test.Errorf("%s cuts a truth down to 0 or 1: %s", function.Identifier, got)
		}
	}
	output := runProgramWith(test, source, Options{}, `{ env: { note: (value) => value } }`, `
for (const a of [0, 4]) for (const b of [0, 8]) for (const c of [0, 16]) {
  assert.strictEqual(exports.f(a, b, c), (a && b) || c ? 1 : 0);
  assert.strictEqual(exports.value(a, b, c), (a && b) || c ? 1 : 0);
  assert.strictEqual(exports.g(a, b), (a && b) ? 0 : 1);
}`)
	if output != "" {
		test.Log(output)
	}
}
