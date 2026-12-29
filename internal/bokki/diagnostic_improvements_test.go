package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

// describeWithSeverity lists diagnostics as "warning B0602 2:12 message | help", one a line.
func describeWithSeverity(found []diagnostic.Diagnostic) string {
	var text strings.Builder
	for _, item := range found {
		text.WriteString(item.Severity.String() + " " + item.Code + " " + decimal(item.Line) + ":" + decimal(item.Column) + " " + item.Message)
		if item.Help != "" {
			text.WriteString(" | " + item.Help)
		}
		text.WriteString("\n")
	}
	return text.String()
}

type reportCase struct {
	name   string
	source string
	wanted string
}

func checkReports(test *testing.T, cases []reportCase) {
	test.Helper()
	for _, item := range cases {
		_, found := Compile([]byte(item.source), Options{Path: "main.bokki"})
		if described := describeWithSeverity(found); described != item.wanted {
			test.Errorf("%s:\n%s\nreports\n%swanted\n%s", item.name, item.source, described, item.wanted)
		}
	}
}

func TestWarningsForComparisonOperands(test *testing.T) {
	test.Parallel()
	checkReports(test, []reportCase{
		{"comparison on the right", "export i32 f(i32 x) {\n    return x & 1 == 0;\n}\n",
			"warning B0602 2:12 '==' binds tighter than '&': this is x & (1 == 0) | write (x & 1) == 0; to keep the meaning it has now, write x & (1 == 0)\n"},
		{"comparison on the left", "export i32 f(i32 x, i32 y) {\n    return x < y ^ y;\n}\n",
			"warning B0602 2:12 '<' binds tighter than '^': this is (x < y) ^ y | write x < (y ^ y); to keep the meaning it has now, write (x < y) ^ y\n"},
		{"or", "export i32 f(i32 a, i32 b, i32 c) {\n    if (a | b != c) { return 1; }\n    return 0;\n}\n",
			"warning B0602 2:9 '!=' binds tighter than '|': this is a | (b != c) | write (a | b) != c; to keep the meaning it has now, write a | (b != c)\n"},
		{"parentheses", "export i32 f(i32 x) {\n    return (x & 1) == 0;\n}\nexport i32 g(i32 x) {\n    return x & (1 == 0);\n}\n", ""},
		{"two truths", "export i32 f(i32 a, i32 b) {\n    return a == 1 & b == 2 | !a ^ (a < b);\n}\n", ""},
		{"a type error has the help and no warning", "export i32 f(u32 x) {\n    return x & 1 == 0;\n}\n",
			"error B0203 2:12 the operands of '&' have different types: u32 and i32 | '==' binds tighter than '&': put the '&' operation in parentheses, as in (a & b) == c\n"},
		{"a long operation is not repeated", "export i32 f(i32 aVeryLongNameOfAVariable, i32 anotherVeryLongNameOfAVariable) {\n    return aVeryLongNameOfAVariable & anotherVeryLongNameOfAVariable == 0;\n}\n",
			"warning B0602 2:12 '==' binds tighter than '&': the comparison is computed first | put the '&' operation in parentheses, as in (a & b) == c; to keep the meaning it has now, put the comparison in parentheses\n"},
	})
}

func TestWarningsForUnusedNames(test *testing.T) {
	test.Parallel()
	checkReports(test, []reportCase{
		{"variable", "export i32 f(i32 x) {\n    i32 spare = x + 1;\n    return x;\n}\n",
			"warning B0603 2:9 the variable 'spare' is never used | remove the declaration, or use the variable\n"},
		{"closed scopes and repeated names", "export i32 f(i32 x) {\n    if (x) { i32 spare = x; }\n    if (x) { i32 kept = x; x = kept + kept; }\n    return x;\n}\n",
			"warning B0603 2:18 the variable 'spare' is never used | remove the declaration, or use the variable\n"},
		{"a variable that is only assigned counts as used", "export i32 f(i32 x) {\n    i32 last;\n    last = x;\n    return x;\n}\n", ""},
		{"an initial value that calls", "i32 g() { return 1; }\nexport void f() {\n    i32 ignored = g();\n}\n", ""},
		{"parameter", "i32 pick(i32 kept, i32 dropped) {\n    return kept;\n}\nexport i32 f() { return pick(1, 2); }\n",
			"warning B0604 1:24 the parameter 'dropped' of the function 'pick' is never used | remove the parameter and the argument of every call\n"},
		{"exported function", "export i32 f(i32 kept, i32 dropped) {\n    return kept;\n}\n", ""},
		{"function used as a value", "function i32 Unary(i32 value);\ni32 one(i32 value) { return 1; }\nexport i32 f() {\n    Unary chosen = one;\n    return chosen(5);\n}\n", ""},
		{"a parameter with an error of its own", "void g(u16 small) { }\nexport void f() { }\n",
			"error B0202 1:8 a parameter cannot have the type u16: small integers exist in memory only | use u32\n"},
		{"a function with an error gets no warning", "export i32 f(i32 x) {\n    i32 spare = 1;\n    return missing;\n}\n",
			"error B0403 3:12 'missing' is not defined\n"},
	})
}

func TestWarningsNeverChangeTheModule(test *testing.T) {
	test.Parallel()
	warned := "i32 pick(i32 kept, i32 dropped) { return kept; }\nexport i32 f(i32 x) {\n    i32 spare = 2;\n    return pick(x, 1) & 1 == 0;\n}\n"
	module, found := Compile([]byte(warned), Options{})
	if module == nil || len(found) != 3 {
		test.Fatalf("wanted a module and three warnings, found:%s", describeDiagnostics(found))
	}
	for _, item := range found {
		if item.Severity != diagnostic.Warning {
			test.Errorf("%s is no warning", item.Code)
		}
	}
	standard := "import text \"text.bokki\";\nexport u32 f(u8[] line) { return text.length(line.address); }\n"
	_, found = Compile([]byte(standard), Options{StandardModule: func(name string) ([]byte, bool) {
		return []byte("u32 unused(u32 dropped) { u32 spare = 1; return 0; }\nexport u32 length(u8* start) { return 3; }\n"), name == "text.bokki"
	}})
	if len(found) != 0 {
		test.Errorf("a standard module gets no warnings, found:%s", describeDiagnostics(found))
	}
}

func TestReturnedAddressOfALocal(test *testing.T) {
	test.Parallel()
	const head = "struct Pair { i32 first; i32[4] items; }\ni32[8] table;\n"
	const message = "whose memory is given back when the function returns | let the caller pass a pointer to the memory, or keep the data in a global or in memory of the heap\n"
	checkReports(test, []reportCase{
		{"variable", head + "export i32* f() { i32 local = 1; return &local; }\n",
			"error B0234 3:41 the function 'f' returns the address of its local variable 'local', " + message},
		{"parameter", head + "export i32* f(i32 given) { return (&given); }\n",
			"error B0234 3:35 the function 'f' returns the address of its parameter 'given', " + message},
		{"field and element", head + "export i32* f() { Pair pair; return &pair.items[2]; }\n",
			"error B0234 3:37 the function 'f' returns the address of its local variable 'pair', " + message},
		{"array", head + "export u8* f() { i32[4] values; return cast(u8*, values); }\n",
			"error B0234 3:40 the function 'f' returns the address of its local variable 'values', " + message},
		{"slice", head + "export i32[] f() { i32[4] values; return slice(values, 4); }\n",
			"error B0234 3:42 the function 'f' returns the address of its local variable 'values', " + message},
		{"through a pointer", head + "export i32* f(i32* given, Pair* pair) { if (given[0] == 0) { return &pair.first; } return &given[3]; }\n", ""},
		{"a global and a pointer variable", head + "export i32* f() { i32* cursor = table; if (cursor[0] == 0) { return table; } return cursor; }\n", ""},
		{"the address as a number", head + "export u32 f() { i32[4] values; return cast(u32, cast(i32*, values)); }\n", ""},
	})
}

func TestFunctionSignatureHasItsOwnCode(test *testing.T) {
	test.Parallel()
	checkReports(test, []reportCase{
		{"signature", "function i32 Binary(i32 a, i32 b);\ni32 negate(i32 a) { return 0 - a; }\nexport i32 f() {\n    Binary chosen = negate;\n    return chosen(1, 2);\n}\n",
			"error B0233 4:21 the function 'negate' is i32(i32), but the function type 'Binary' is i32(i32, i32) | a function value needs exactly the parameter types and the result type of its function type\n"},
		{"boundary", "export f32x4 twice(f32x4 value) { return value + value; }\n",
			"error B0229 1:8 the result of the exported function 'twice' has the vector type f32x4 | a vector cannot cross the boundary of the module; pass a pointer to it or its lanes\nerror B0229 1:20 the parameter 'value' of the exported function 'twice' has the vector type f32x4 | a vector cannot cross the boundary of the module; pass a pointer to it or its lanes\n"},
	})
}

func TestTargetedMessagesForCode(test *testing.T) {
	test.Parallel()
	const forHelp = " | declare the counter in front of the loop, test it in while (…) and step it as the last statement of the body: i32 i = 0; while (i < n) { …; i += 1; }\n"
	const constReport = " 'const' is only for top-level constants; remove it | 'const' does not qualify a type: a parameter, a local variable, a field and what a pointer leads to can always be written\n"
	checkReports(test, []reportCase{
		{"bit-field", "struct Flags { u32 kind : 3; u32 rest; }\n",
			"error B0007 1:25 bit-fields do not exist | declare one u32 field for all the bits and read a part with a shift and a mask, as in (flags >> 3) & 7\n"},
		{"const parameter", "export u32 f(const u8* text, u32 count) { return count + text[0]; }\n", "error B0110 1:14" + constReport},
		{"const local", "export u32 f(u32 count) {\n    const u32 limit = 8;\n    return count + limit;\n}\n", "error B0110 2:5" + constReport},
		{"const field", "struct Name { const u8* text; }\n", "error B0110 1:15" + constReport},
		{"for", "export i32 f(i32 count) {\n    i32 total = 0;\n    for (i32 index = 0; index < count; index += 1) {\n        total += index;\n    }\n    return total;\n}\n",
			"error B0409 3:5 'for' does not exist; write the loop with while" + forHelp},
		{"for without parts", "export i32 f(i32 count) {\n    for (;;) { count += 1; break; }\n    return count;\n}\n",
			"error B0409 2:5 'for' does not exist; write the loop with while" + forHelp},
		{"an error in the body of a for is still found", "export i32 f(i32 count) {\n    for (count = 0; count < 3; count += 1) { count = ; }\n    return count;\n}\n",
			"error B0409 2:5 'for' does not exist; write the loop with while" + forHelp + "error B0104 2:54 expected an expression, found ';'\n"},
		{"a function named for", "i32 for(i32 value) { return value; }\nexport i32 f() { return for(1); }\n", ""},
		{"do", "export i32 f(i32 count) {\n    do { count += 1; } while (count < 10);\n    return count;\n}\n",
			"error B0409 2:5 'do' does not exist; write the loop with while | write while (true) { …; if (!(condition)) { break; } }\n"},
		{"not of an integer", "export i32 f(u32 count) {\n    if (!count) { return 1; }\n    return 0;\n}\n",
			"error B0206 2:10 a condition has type i32, not u32 | compare with 0: write count == 0 instead of !count\n"},
		{"not of an integer as a value", "export i32 f(u32 count) {\n    return !count;\n}\n",
			"error B0206 2:13 the operand of '!' has type i32, not u32 | compare with 0: write count == 0 instead of !count\n"},
		{"integer condition", "export i32 f(u64 count) {\n    while (count) { return 1; }\n    return 0;\n}\n",
			"error B0206 2:12 a condition has type i32, not u64 | compare with 0: write count != 0\n"},
		{"pointer condition", "export i32 f(u8* p, u8[] text) {\n    if (p && text) { return 1; }\n    return 0;\n}\n",
			"error B0206 2:9 an operand of && and || has type i32, not u8* | compare with null: write p != null\nerror B0206 2:14 an operand of && and || has type i32, not u8[] | a slice is no truth value; test its length: write text.length != 0\n"},
		{"an operand with an operator is put in parentheses", "export i32 f(u32 a, u32 b) {\n    if (a + b) { return 1; }\n    return 0;\n}\n",
			"error B0206 2:9 a condition has type i32, not u32 | compare with 0: write (a + b) != 0\n"},
		{"missing return", "export i32 f(i32 a) {\n    if (a > 0) { return 1; }\n}\n",
			"error B0221 3:1 the function 'f' can reach its end without a return | every path of a function with a result ends with return; a path that ends in while (true) without break or in unreachable(); needs none\n"},
		{"no return needed", "export i32 f(i32 a) {\n    while (true) { if (a > 0) { return a; } a += 1; }\n}\nexport i32 g(i32 a) {\n    if (a > 0) { return a; }\n    unreachable();\n}\n", ""},
	})
}

func TestTypeErrorsAfterASyntaxError(test *testing.T) {
	test.Parallel()
	source := `import math "math.bokki"
struct Flags { u32 kind : 3; u32 rest; }
struct Good { i32 x; }
i32 broken(i32 a {
    return a;
}
i32 lostGlobal = ;
const i32 LOST = 1 +;
import host "env" { i32 lostPrototype(i32 a; i32 kept(i32 a); }
export i32 first(Flags* flags, Good* good) {
    flags.rest = 1;
    good.y = 2;
    u32 count = lostGlobal + LOST;
    return broken(1) + undefinedName + missing(2) + host.lostPrototype(1) + host.kept(2) + cast(i32, math.sin(1.0));
}
export i32 second(i32 a) {
    i32 x = a +;
    return nothingHere;
}
export f32 third(u32 a) {
    return a;
}
`
	_, found := Compile([]byte(source), Options{Path: "main.bokki", StandardModule: func(name string) ([]byte, bool) {
		return []byte("export f32 sin(f32 x) { return x; }\n"), name == "math.bokki"
	}})
	wanted := `error B0101 2:1 expected ';' or '{', found 'struct'
error B0007 2:25 bit-fields do not exist | declare one u32 field for all the bits and read a part with a shift and a mask, as in (flags >> 3) & 7
error B0101 4:18 expected ')', found '{'
error B0104 7:18 expected an expression, found ';'
error B0104 8:21 expected an expression, found ';'
error B0101 9:44 expected ')', found ';'
error B0215 12:10 the structure 'Good' has no field 'y'
error B0403 14:24 'undefinedName' is not defined
error B0403 14:40 the function 'missing' is not defined
error B0104 17:16 expected an expression, found ';'
error B0204 21:12 the returned value has type u32, expected f32 | there is no implicit conversion; write cast(f32, …)
`
	if described := describeWithSeverity(found); described != wanted {
		test.Errorf("reports\n%swanted\n%s", described, wanted)
	}
}

func TestIntegerAbsolute(test *testing.T) {
	test.Parallel()
	runProgramWith(test, `
import host "env" { i32 note(i32 value); }
export i32 narrow(i32 value) { return i32.abs(value); }
export i64 wide(i64 value) { return i64.abs(value); }
export i32 folded() { return i32.abs(-7) + i32.abs(7) + cast(i32, i64.abs(-9000000000) - 8999999990); }
export i32 smallest() { return i32.abs(-2147483648); }
export i32 once(i32 value) { return i32.abs(host.note(value)) + i32.abs(value - 1); }
`, Options{MemoryPages: testMemoryPages}, `{ env: { note: (value) => { globalThis.notes = (globalThis.notes || 0) + 1; return value; } } }`, `
for (const value of [0, 1, -1, 5, -5, 2147483647, -2147483647]) {
  assert.strictEqual(exports.narrow(value), Math.abs(value));
}
assert.strictEqual(exports.narrow(-2147483648), -2147483648, "the smallest value wraps around to itself");
assert.strictEqual(exports.smallest(), -2147483648);
for (const value of [0n, 1n, -1n, 9000000000n, -9000000000n, 9223372036854775807n, -9223372036854775807n]) {
  assert.strictEqual(exports.wide(value), value < 0n ? -value : value);
}
assert.strictEqual(exports.wide(-9223372036854775808n), -9223372036854775808n);
assert.strictEqual(exports.folded(), 24);
globalThis.notes = 0;
assert.strictEqual(exports.once(-4), 9);
assert.strictEqual(globalThis.notes, 1, "the operand is computed once");
`)
	checkReports(test, []reportCase{
		{"unsigned", "export u32 f(u32 x) { return u32.abs(x); }\n",
			"error B0218 1:34 there is no built-in function 'u32.abs' | an unsigned integer is never negative; abs exists for i32 and i64\n"},
		{"no constant expression", "const i32 SEVEN = i32.abs(-7);\n",
			"error B0222 1:19 a constant expression cannot call a function | only literals, constants, size and cast are allowed\n"},
		{"argument type", "export i32 f(f32 x) { return i32.abs(x); }\n",
			"error B0204 1:38 argument 1 of 'i32.abs' has type f32, expected i32 | there is no implicit conversion; write cast(i32, …)\n"},
	})
}

func TestControlCharacterEscapes(test *testing.T) {
	test.Parallel()
	runProgram(test, `
u8[] bytes = "\a\b\f\v";
export u32 sum() { return bytes[0] * 1000000 + bytes[1] * 10000 + bytes[2] * 100 + bytes[3] + '\a' + '\v' - 18; }
export u32 count() { return bytes.length; }
`, `
assert.strictEqual(exports.sum(), 7081211);
assert.strictEqual(exports.count(), 4);
`)
}

func TestLargeGlobalArraysStartAtMultiplesOfSixteen(test *testing.T) {
	test.Parallel()
	runProgram(test, `
u8[] text = "abc";
u8[3] odd = { 1, 2, 3 };
u8[16] bytes;
u8[5] gap = { 9 };
f32[4] reals = { 1.0, 2.0, 3.0, 4.0 };
u32 flag = 1;
u16[9] words;
u8[15] short;
struct Pair { u8 a; u8[31] rest; }
Pair pair;
export u32 addresses() {
    odd[0] = flag; gap[0] = 1; short[0] = 1; pair.a = 1;
    u32* marker = &flag;
    return (cast(u32, cast(u8*, bytes)) | cast(u32, cast(f32*, reals)) | cast(u32, cast(u16*, words))) % 16 + marker[0] - 1 + text.length - 3;
}
export u32 shortAddress() { return cast(u32, cast(u8*, short)); }
export u32 wordsEnd() { return cast(u32, cast(u16*, words)) + 18; }
export f32 firstReal() {
    f32x4 all = f32x4.load(reals);
    return all[0] + all[3];
}
`, `
assert.strictEqual(exports.addresses(), 0);
assert.strictEqual(exports.shortAddress(), exports.wordsEnd(), 'an array below 16 bytes has the alignment of its elements only');
assert.strictEqual(exports.firstReal(), 5);
`)
}
