package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

type errorCase struct {
	code string
	// source marks the reported text with ⟪ and ⟫. An empty mark ⟪⟫ stands for a position alone.
	source string
}

const errorPrelude = `
struct Vec2 { f32 x; f32 y; }
struct Table { u32 count; u8[4] items; }
u32 count;
i32 signed;
f32 ratio;
u8* bytes;
u8[] text;
u32[4] numbers;
Vec2 point;
Table table;
void nothing() { }
u32 one(u32 a) { return a; }
`

var typeErrorCases = []errorCase{
	{CodeUnknownType, `⟪Foo⟫ x;`},
	{CodeUnknownType, `⟪int⟫ x;`},
	{CodeUnknownType, `⟪count⟫ x;`},
	{CodeUnknownType, `⟪geometry⟫.Point p;`},
	{CodeUnknownType, `void f() { u32 n = size(⟪Missing⟫*); }`},

	{CodeTypeMisuse, `⟪void⟫ x;`},
	{CodeTypeMisuse, `⟪u8⟫ x;`},
	{CodeTypeMisuse, `void f() { ⟪i16⟫ x; }`},
	{CodeTypeMisuse, `void f(⟪u32[4]⟫ a) { }`},
	{CodeTypeMisuse, `void f(⟪u16⟫ a) { }`},
	{CodeTypeMisuse, `void f(⟪Table⟫ a) { }`},
	{CodeTypeMisuse, `⟪Table⟫ f() { }`},
	{CodeTypeMisuse, `⟪u32[2]⟫ f() { }`},
	{CodeTypeMisuse, `⟪void*⟫ p;`},
	{CodeTypeMisuse, `⟪void[]⟫ p;`},
	{CodeTypeMisuse, `struct S { ⟪void⟫ a; }`},
	{CodeTypeMisuse, `const ⟪u8*⟫ P = null;`},
	{CodeTypeMisuse, `const ⟪u8⟫ SMALL = 1;`},
	{CodeTypeMisuse, `const ⟪Vec2⟫ ORIGIN = 0;`},
	{CodeTypeMisuse, `void f() { Table t; t = ⟪Table.make(1)⟫; }`},
	{CodeTypeMisuse, `import environment "env" { void show(⟪Table⟫ t); }`},

	{CodeOperandTypesDiffer, `u32 f() { return ⟪count + signed⟫; }`},
	{CodeOperandTypesDiffer, `f32 f() { return ⟪ratio / count⟫; }`},
	{CodeOperandTypesDiffer, `i32 f() { return ⟪count < signed⟫; }`},
	{CodeOperandTypesDiffer, `i32 f(i64 wide) { return ⟪signed << wide⟫; }`},
	{CodeOperandTypesDiffer, `u8* f(u8* p, i64 n) { return ⟪p + n⟫; }`},
	{CodeOperandTypesDiffer, `u32 f(u8* p, u8* q) { return cast(u32, ⟪p - q⟫); }`},
	{CodeOperandTypesDiffer, `i32 f(u8* p, u32* q) { return ⟪p == q⟫; }`},
	{CodeOperandTypesDiffer, `void f() { ⟪count += signed;⟫ }`},
	{CodeOperandTypesDiffer, `u8* f(u8* p) { return ⟪1 + p⟫; }`},

	{CodeTypeMismatch, `void f() { f32 mean = ⟪count⟫; }`},
	{CodeTypeMismatch, `void f() { count = ⟪signed⟫; }`},
	{CodeTypeMismatch, `void f() { one(⟪signed⟫); }`},
	{CodeTypeMismatch, `u32 f() { return ⟪ratio⟫; }`},
	{CodeTypeMismatch, `u32 g = ⟪LIMIT⟫; const i32 LIMIT = 3;`},
	{CodeTypeMismatch, `void f() { bytes = ⟪0⟫; }`},
	{CodeTypeMismatch, `void f() { point = ⟪table⟫; }`},
	{CodeTypeMismatch, `void f() { Vec2 v = Vec2.make(⟪count⟫, 1.0); }`},
	{CodeTypeMismatch, `void f() { bytes[0] = ⟪signed⟫; }`},
	{CodeTypeMismatch, `void f() { text = slice(⟪count⟫, 3); }`},
	{CodeTypeMismatch, `void f() { text = slice(bytes, ⟪signed⟫); }`},
	{CodeTypeMismatch, `void f() { memory.copy(bytes, ⟪count⟫, 4); }`},
	{CodeTypeMismatch, `void f() { memory.fill(bytes, ⟪ratio⟫, 4); }`},
	{CodeTypeMismatch, `f32 f() { return f32.sqrt(⟪count⟫); }`},
	{CodeTypeMismatch, `f32 f() { return f32.reinterpret(⟪ratio⟫); }`},
	{CodeTypeMismatch, `const u32 LIMIT = ⟪signed2⟫; const i32 signed2 = 1;`},
	{CodeTypeMismatch, `void f() { u32* p = ⟪numbers[0]⟫; }`},
	{CodeTypeMismatch, `void f() { u16* p = ⟪numbers⟫; }`},

	{CodeOperatorType, `f64 f() { return ⟪1.5 % 2.0⟫; }`},
	{CodeOperatorType, `u32 f() { return ⟪-count⟫; }`},
	{CodeOperatorType, `f32 f() { return ⟪~ratio⟫; }`},
	{CodeOperatorType, `f32 f() { return ⟪ratio & ratio⟫; }`},
	{CodeOperatorType, `i32 f(Vec2 a, Vec2 b) { return ⟪a == b⟫; }`},
	{CodeOperatorType, `u8[] f() { return ⟪"a" + "b"⟫; }`},
	{CodeOperatorType, `u8* f(u8* p) { return ⟪p * p⟫; }`},
	{CodeOperatorType, `void f() { ⟪point += point;⟫ }`},
	{CodeOperatorType, `void f() { ⟪bytes *= 2;⟫ }`},
	{CodeOperatorType, `u32 f() { return ⟪nothing() + nothing()⟫; }`},

	{CodeConditionType, `void f() { if (⟪count⟫) { } }`},
	{CodeConditionType, `void f() { while (⟪bytes⟫) { } }`},
	{CodeConditionType, `i32 f() { return !⟪count⟫; }`},
	{CodeConditionType, `i32 f() { return signed && ⟪count⟫; }`},
	{CodeConditionType, `i32 f() { return ⟪ratio⟫ || signed; }`},
	{CodeConditionType, `void f() { if (!⟪bytes⟫) { } }`},
	{CodeConditionType, `void f() { if (⟪nothing()⟫) { } }`},
	{CodeConditionType, `void f() { if (⟪count + 1⟫) { } }`},

	{CodeInvalidCast, `i32 f() { return ⟪cast(i32, bytes)⟫; }`},
	{CodeInvalidCast, `u8* f() { return ⟪cast(u8*, signed)⟫; }`},
	{CodeInvalidCast, `u32 f() { return ⟪cast(u8, count)⟫; }`},
	{CodeInvalidCast, `u32 f() { return ⟪cast(u32, point)⟫; }`},
	{CodeInvalidCast, `u32 f() { return ⟪cast(u32, text)⟫; }`},
	{CodeInvalidCast, `u8* f() { return ⟪cast(u8*, ratio)⟫; }`},
	{CodeInvalidCast, `u32 f() { return ⟪cast(u32, nothing())⟫; }`},

	{CodeLiteralRange, `i32 x = ⟪2147483648⟫;`},
	{CodeLiteralRange, `i32 x = -⟪2147483649⟫;`},
	{CodeLiteralRange, `u32 x = ⟪4294967296⟫;`},
	{CodeLiteralRange, `u32 x = -⟪1⟫;`},
	{CodeLiteralRange, `i64 x = ⟪9223372036854775808⟫;`},
	{CodeLiteralRange, `f32 x = ⟪1.0e40⟫;`},
	{CodeLiteralRange, `f64 x = ⟪1.0e400⟫;`},
	{CodeLiteralRange, `u8[2] small = { 1, ⟪256⟫ };`},
	{CodeLiteralRange, `i8[2] small = { ⟪-129⟫, 1 };`},
	{CodeLiteralRange, `i32 f() { return signed + ⟪0xFFFFFFFF⟫; }`},
	{CodeLiteralRange, `i32 f() { return ⟪3000000000⟫ < ⟪4000000000⟫; }`},

	{CodeLiteralKind, `u32 x = ⟪1.5⟫;`},
	{CodeLiteralKind, `u32 f() { return count + ⟪0.5⟫; }`},
	{CodeLiteralKind, `i64 f() { return -⟪2.0⟫; }`},

	{CodeNotAssignable, `void f() { ⟪one(1)⟫ = 2; }`},
	{CodeNotAssignable, `void f() { u32[4] other; numbers = ⟪other⟫; }`},
	{CodeNotAssignable, `void f() { ⟪LIMIT⟫ = 2; } const u32 LIMIT = 1;`},
	{CodeNotAssignable, `void f() { ⟪-signed⟫ = 2; }`},

	{CodeNotAddressable, `void f() { u32* p = ⟪&one(1)⟫; }`},
	{CodeNotAddressable, `void f() { u32* p = ⟪&numbers⟫; }`},
	{CodeNotAddressable, `void f() { u8* p = ⟪&text⟫; }`},
	{CodeNotAddressable, `void f() { u32* p = ⟪&LIMIT⟫; } const u32 LIMIT = 1;`},

	{CodeNotPointer, `u32 f() { return ⟪*count⟫; }`},
	{CodeNotPointer, `u32 f() { return ⟪*text⟫; }`},
	{CodeNotIndexable, `u32 f() { return ⟪count[0]⟫; }`},
	{CodeNotIndexable, `f32 f() { return ⟪point[0]⟫; }`},
	{CodeIndexType, `u32 f() { return bytes[⟪1.5⟫]; }`},
	{CodeIndexType, `u32 f(u64 wide) { return numbers[⟪wide⟫]; }`},

	{CodeUnknownField, `f32 f() { return point.⟪z⟫; }`},
	{CodeUnknownField, `f32 f(Vec2* p) { return p.⟪z⟫; }`},
	{CodeUnknownField, `u32 f() { return text.⟪size⟫; }`},
	{CodeUnknownField, `u32 f() { return count.⟪x⟫; }`},
	{CodeUnknownField, `u32 f() { return numbers.⟪length⟫; }`},
	{CodeUnknownField, `f32 f(Vec2** p) { return p.⟪x⟫; }`},

	{CodeArgumentCount, `u32 f() { return ⟪one(1, 2)⟫; }`},
	{CodeArgumentCount, `u32 f() { return ⟪one()⟫; }`},
	{CodeArgumentCount, `f32 f() { return ⟪f32.sqrt(ratio, ratio)⟫; }`},
	{CodeArgumentCount, `void f() { Vec2 v = ⟪Vec2.make(1.0)⟫; }`},
	{CodeArgumentCount, `void f() { text = ⟪slice(bytes)⟫; }`},
	{CodeArgumentCount, `void f() { ⟪unreachable(1)⟫; }`},
	{CodeArgumentCount, `void f() { ⟪memory.copy(bytes, bytes)⟫; }`},
	{CodeArgumentCount, `u8* f() { return ⟪memory.heap(1)⟫; }`},

	{CodeNotCallable, `void f() { u32 local = 1; ⟪local⟫(1); }`},
	{CodeNotCallable, `void f() { ⟪count⟫(1); }`},
	{CodeNotCallable, `void f() { ⟪(one)⟫(1); }`},
	{CodeNotCallable, `void f() { ⟪point.x⟫(1); }`},
	{CodeNotCallable, `void f() { ⟪Vec2⟫(1.0, 2.0); }`},
	{CodeNotCallable, `void f() { ⟪one(1)⟫(2); }`},
	{CodeNotCallable, `void f() { ⟪true⟫(); }`},

	{CodeUnknownBuiltin, `i32 f() { return i32.⟪sqrt⟫(signed); }`},
	{CodeUnknownBuiltin, `f32 f() { return f32.⟪clz⟫(ratio); }`},
	{CodeUnknownBuiltin, `void f() { memory.⟪free⟫(bytes); }`},
	{CodeUnknownBuiltin, `void f() { point = Vec2.⟪create⟫(1.0, 2.0); }`},
	{CodeUnknownBuiltin, `void f() { count = u32.⟪make⟫(1); }`},

	{CodeVoidValue, `void f() { u32 x = ⟪nothing()⟫; }`},
	{CodeVoidValue, `void f() { one(⟪nothing()⟫); }`},
	{CodeVoidValue, `u32 f() { return ⟪unreachable()⟫; }`},

	{CodeReturnValue, `void f() { return ⟪1⟫; }`},
	{CodeReturnValue, `u32 f() { ⟪return;⟫ }`},

	{CodeMissingReturn, `u32 f() { count += 1; ⟪}⟫`},
	{CodeMissingReturn, `u32 f() { if (count > 1) { return 1; } ⟪}⟫`},
	{CodeMissingReturn, `u32 f() { if (count > 1) { return 1; } else { count = 2; } ⟪}⟫`},
	{CodeMissingReturn, `u32 f() { while (count > 1) { return 1; } ⟪}⟫`},
	{CodeMissingReturn, `u32 f() { while (true) { if (count > 1) { break; } } ⟪}⟫`},

	{CodeNotConstant, `const u32 LIMIT = ⟪one(1)⟫;`},
	{CodeNotConstant, `const u32 LIMIT = ⟪count⟫ + 1;`},
	{CodeNotConstant, `u32 start = ⟪count⟫;`},
	{CodeNotConstant, `u32 start = ⟪f32.sqrt(4.0)⟫;`},
	{CodeNotConstant, `Vec2 start = ⟪Vec2.make(1.0, 2.0)⟫;`},
	{CodeNotConstant, `void f(u32 n) { u32[⟪n⟫] values; }`},
	{CodeNotConstant, `u32[4] values = { 1, ⟪count⟫ };`},
	{CodeNotConstant, `u32 start = ⟪*cast(u32*, 64)⟫;`},

	{CodeConstantArithmetic, `const i32 LIMIT = ⟪1 / 0⟫;`},
	{CodeConstantArithmetic, `const u32 LIMIT = ⟪7 % (3 - 3)⟫;`},
	{CodeConstantArithmetic, `i32 f() { return ⟪-2147483648 / -1⟫; }`},

	{CodeJumpOutsideLoop, `void f() { ⟪break;⟫ }`},
	{CodeJumpOutsideLoop, `void f() { if (count > 1) { ⟪continue;⟫ } }`},

	{CodeListInitializer, `void f() { ⟪u32[2] local = { 1, 2 };⟫ }`},
	{CodeListInitializer, `u32 ⟪single⟫ = { 1 };`},
	{CodeListInitializer, `Vec2[2] ⟪pairs⟫ = { 1, 2 };`},
	{CodeListInitializer, `u32[2] pairs = { 1, 2, ⟪3⟫ };`},
	{CodeListInitializer, `u32[2] pairs = ⟪1⟫;`},

	{CodeArrayLength, `u32[⟪0⟫] none;`},
	{CodeArrayLength, `u32[⟪-1⟫] none;`},
	{CodeArrayLength, `u32[⟪1.5⟫] none;`},
	{CodeArrayLength, `struct S { u8[⟪2 - 2⟫] none; }`},

	{CodeNullWithoutPointer, `u32 f() { return cast(u32, ⟪null⟫); }`},
	{CodeNullWithoutPointer, `void f() { count = ⟪null⟫; }`},
	{CodeNullWithoutPointer, `i32 f() { return ⟪null⟫ == ⟪null⟫; }`},

	{CodeNotAValue, `void f() { count = ⟪one⟫; }`},
	{CodeNotAValue, `void f() { point = ⟪Vec2⟫; }`},
	{CodeNotAValue, `void f() { count = ⟪size⟫; }`},
	{CodeNotAValue, `void f() { count = ⟪u32⟫; }`},
	{CodeNotAValue, `void f() { count = ⟪memory⟫; }`},
	{CodeNotAValue, `import environment "env" { u32 now(); } void f() { count = ⟪environment⟫; }`},
	{CodeNotAValue, `import environment "env" { u32 now(); } void f() { count = ⟪environment.now⟫; }`},

	{CodeDuplicateName, `u32 twice; f32 ⟪twice⟫;`},
	{CodeDuplicateName, `void twice() { } void ⟪twice⟫(u32 a) { }`},
	{CodeDuplicateName, `struct Twice { u32 a; } const u32 ⟪Twice⟫ = 1;`},
	{CodeDuplicateName, `import environment "env" { u32 now(); } import ⟪environment⟫ "other" { u32 then(); }`},
	{CodeDuplicateName, `import environment "env" { u32 now(); f32 ⟪now⟫(); }`},
	{CodeDuplicateName, `struct S { u32 a; f32 ⟪a⟫; }`},
	{CodeDuplicateName, `void f(u32 a, f32 ⟪a⟫) { }`},
	{CodeDuplicateName, `void f(u32 a) { f32 ⟪a⟫; }`},
	{CodeDuplicateName, `void f() { u32 a; if (count > 1) { u32 ⟪a⟫; } }`},

	{CodeReservedName, `u32 ⟪size⟫;`},
	{CodeReservedName, `void ⟪cast⟫() { }`},
	{CodeReservedName, `struct ⟪memory⟫ { u32 a; }`},
	{CodeReservedName, `const u32 ⟪f32⟫ = 1;`},
	{CodeReservedName, `void f(u32 ⟪slice⟫) { }`},
	{CodeReservedName, `void f() { u32 ⟪true⟫ = 1; }`},
	{CodeReservedName, `void f() { u32 ⟪null⟫; }`},
	{CodeReservedName, `import ⟪unreachable⟫ "env" { u32 now(); }`},

	{CodeUndefinedName, `void f() { count = ⟪missing⟫; }`},
	{CodeUndefinedName, `void f() { ⟪missing⟫(1); }`},
	{CodeUndefinedName, `void f() { u32 x = ⟪x⟫ + 1; }`},
	{CodeUndefinedName, `void f() { ⟪missing⟫.field = 1; }`},

	{CodeRecursiveStructure, `struct Loop { u32 a; ⟪Loop next;⟫ }`},
	{CodeRecursiveStructure, `struct First { Second second; } struct Second { ⟪First[2]⟫ first; }`},
	{CodeRecursiveStructure, `struct Sized { u8[⟪size(Sized)⟫] bytes; }`},
	{CodeRecursiveConstant, `const u32 FIRST = SECOND + 1; const u32 SECOND = ⟪FIRST⟫;`},
	{CodeRecursiveConstant, `const u32 SELF = ⟪SELF⟫;`},

	{CodeOutOfScope, `u32 f() { { u32 inner = 1; } return ⟪inner⟫; }`},
	{CodeOutOfScope, `void f() { if (count > 1) { u32 inner = 1; } ⟪inner⟫ = 2; }`},

	{CodeAbsentConstruct, `void f() { ⟪goto⟫ done; }`},
	{CodeAbsentConstruct, `u32 f() { return ⟪sizeof⟫(Vec2); }`},
	{CodeAbsentConstruct, `f32 f() { return ⟪f32⟫(count); }`},
	{CodeAbsentConstruct, `⟪typedef⟫ unsigned;`},

	{CodeShadowedName, `void f(f32 ⟪Vec2⟫) { }`},
	{CodeShadowedName, `void f() { u32 ⟪Vec2⟫; }`},

	{CodeTooLarge, `u32[⟪0x7FFFFFFF⟫] huge;`},
	{CodeTooLarge, `⟪u32[0x3FFFFFFF]⟫ huge;`},
	{CodeTooLarge, `struct Huge { u8[0x40000000] a; ⟪u8[0x40000000] b;⟫ }`},
	{CodeTooLarge, `u8[0x40000000] first; u8[0x40000000] ⟪second⟫; u8[0x40000000] third;`},
	{CodeFrameTooLarge, `void f() { ⟪u8[70000] big;⟫ big[0] = 1; }`},
}

// parseMarks removes the marks from a source and returns the spans they enclosed.
func parseMarks(marked string) (string, []Span) {
	var source strings.Builder
	var spans []Span
	start := 0
	for _, character := range marked {
		switch character {
		case '⟪':
			start = source.Len()
		case '⟫':
			spans = append(spans, Span{Offset: uint32(start), Length: uint32(source.Len() - start)})
		default:
			source.WriteRune(character)
		}
	}
	return source.String(), spans
}

func checkErrorCase(test *testing.T, item errorCase, options Options) {
	test.Helper()
	source, spans := parseMarks(item.source)
	module, found := Compile([]byte(source), options)
	found = errorsAmong(found)
	if module != nil {
		test.Errorf("%s: a module was produced for\n%s", item.code, item.source)
		return
	}
	isSame := len(found) == len(spans)
	for index := 0; isSame && index < len(found); index++ {
		line, column := diagnostic.Locate([]byte(source), int(spans[index].Offset))
		reported := found[index]
		if reported.Offset == int(spans[index].Offset) && reported.Length != int(spans[index].Length) {
			test.Logf("length %d", reported.Length)
		}
		isSame = reported.Code == item.code && reported.Severity == diagnostic.Error && reported.Message != "" &&
			reported.Offset == int(spans[index].Offset) && reported.Length == int(spans[index].Length) &&
			reported.Line == line && reported.Column == column
	}
	if !isSame {
		test.Errorf("%s: wanted %d diagnostics at the marks of\n%s\nfound:%s", item.code, len(spans), lastLine(item.source), describeDiagnostics(found))
	}
}

// One or more programs for every diagnostic code of the type checker, each reported exactly
// once, with its exact place and length.
func TestTypeErrors(test *testing.T) {
	covered := make(map[string]bool)
	for _, item := range typeErrorCases {
		covered[item.code] = true
		item.source = errorPrelude + strings.ReplaceAll(item.source, "\n", " ") + "\n"
		checkErrorCase(test, item, Options{})
	}
	for _, code := range []string{
		CodeUnknownType, CodeTypeMisuse, CodeOperandTypesDiffer, CodeTypeMismatch, CodeOperatorType, CodeConditionType, CodeInvalidCast,
		CodeLiteralRange, CodeLiteralKind, CodeNotAssignable, CodeNotAddressable, CodeNotPointer, CodeNotIndexable, CodeIndexType,
		CodeUnknownField, CodeArgumentCount, CodeNotCallable, CodeUnknownBuiltin, CodeVoidValue, CodeReturnValue, CodeMissingReturn,
		CodeNotConstant, CodeConstantArithmetic, CodeJumpOutsideLoop, CodeListInitializer, CodeArrayLength, CodeNullWithoutPointer,
		CodeNotAValue, CodeDuplicateName, CodeReservedName, CodeUndefinedName, CodeRecursiveStructure, CodeRecursiveConstant,
		CodeOutOfScope, CodeAbsentConstruct, CodeShadowedName, CodeTooLarge, CodeFrameTooLarge,
	} {
		if !covered[code] {
			test.Errorf("no case for the code %s", code)
		}
	}
}

func TestModuleErrors(test *testing.T) {
	options := Options{ReadFile: fileReader(map[string]string{
		"library.bokki": `
export struct Shown { u32 a; }
struct Hidden { u32 a; }
export u32 shown() { return 1; }
u32 hidden() { return 2; }
export const u32 SHOWN = 1;
const u32 HIDDEN = 2;
u32 hiddenGlobal;
export u32 shownGlobal;
`,
	})}
	for _, item := range []errorCase{
		{CodeNotExported, `u32 f() { return library.⟪hidden⟫(); }`},
		{CodeNotExported, `u32 f() { return library.⟪HIDDEN⟫; }`},
		{CodeNotExported, `u32 f() { return library.⟪hiddenGlobal⟫; }`},
		{CodeNotExported, `library.⟪Hidden⟫ value;`},
		{CodeUnknownMember, `u32 f() { return library.⟪missing⟫(); }`},
		{CodeUnknownMember, `u32 f() { return library.⟪missing⟫; }`},
		{CodeUnknownMember, `library.⟪Missing⟫ value;`},
		{CodeUnknownMember, `import environment "env" { u32 now(); } u32 f() { return environment.⟪later⟫(); }`},
		{CodeUnknownType, `⟪library.shown⟫ value;`},
		{CodeNotCallable, `u32 f() { return ⟪library.SHOWN⟫(); }`},
		{CodeNotAValue, `u32 f() { return ⟪library.shown⟫; }`},
		{CodeNotAValue, `u32 f() { return ⟪library.Shown⟫; }`},
		{CodeUnknownBuiltin, `void f() { library.Shown s = library.Shown.⟪create⟫(1); }`},
		{CodeNotCallable, `void f() { ⟪library.shownGlobal.make⟫(1); }`},
		{CodeDuplicateName, `import ⟪library⟫ "library.bokki";`},
	} {
		item.source = `import library "library.bokki";` + "\n" + item.source
		checkErrorCase(test, item, options)
	}
}

// An error in an imported file is reported in that file, after the errors of the files before it.
func TestErrorsInImportedFiles(test *testing.T) {
	options := Options{Path: "main.bokki", ReadFile: fileReader(map[string]string{
		"first.bokki":  "export u32 first() { return 1.5; }\n",
		"second.bokki": "import first \"first.bokki\";\nexport u32 second() {\n    return missing;\n}\nu32 unused() { return 2.5; }\n",
	})}
	source := "import second \"second.bokki\";\nimport first \"first.bokki\";\nexport u32 run() { return second.second() + first.first() + nothing; }\n"
	for _, pool := range testPools() {
		options.Pool = pool
		module, found := Compile([]byte(source), options)
		if module != nil {
			test.Fatal("a module was produced")
		}
		type place struct {
			file   string
			code   string
			line   int
			column int
		}
		wanted := []place{
			{"main.bokki", CodeUndefinedName, 3, 61},
			{"second.bokki", CodeUndefinedName, 3, 12},
			{"second.bokki", CodeLiteralKind, 5, 23},
			{"first.bokki", CodeLiteralKind, 1, 29},
		}
		if len(found) != len(wanted) {
			test.Fatalf("found:%s", describeDiagnostics(found))
		}
		for index, item := range found {
			if (place{item.File, item.Code, item.Line, item.Column}) != wanted[index] {
				test.Fatalf("diagnostic %d, found:%s", index, describeDiagnostics(found))
			}
		}
	}
}

func TestOptionErrors(test *testing.T) {
	source := "u8[100000] data;\nexport u32 f() { return data[0]; }\n"
	for _, options := range []Options{
		{MemoryPages: 2},
		{MemoryPages: 70000},
		{MemoryLimit: 2},
		{MemoryLimit: 70000},
		{MemoryPages: 8, MemoryLimit: 7},
		{StackSize: 2000000000},
	} {
		module, found := Compile([]byte(source), options)
		column := 1
		if options.MemoryPages == 2 {
			column = len("u8[100000] ") + 1
		}
		isReported := module == nil && len(found) == 1 && found[0].Code == CodeMemoryOptions && found[0].Line == 1 && found[0].Column == column && found[0].File == "main.bokki"
		if !isReported {
			test.Errorf("options %+v: found:%s", options, describeDiagnostics(found))
		}
	}
	module := compileModule(test, source, Options{MemoryPages: 3, MemoryLimit: 3})
	if limits := module.Memories[0].Limits; limits.Minimum != 3 || limits.Maximum != 3 || !limits.HasMaximum {
		test.Errorf("limits %+v", limits)
	}
}

func lastLine(source string) string {
	lines := strings.Split(strings.TrimRight(source, "\n"), "\n")
	return lines[len(lines)-1]
}
