package bokki

import (
	"strings"
	"testing"
)

// FuzzCompileTokens fuzzes the compiler with programs made of whole tokens. Each byte of the
// input chooses one piece of fuzzTokenVocabulary, so most inputs get past the tokenizer and
// many get past the parser, which a fuzzer that changes single bytes of source text rarely
// does. The pieces go into the body of an exported function that follows a fixed set of
// declarations; the byte 0xFF moves the following pieces behind that function, to the top
// level, and the next 0xFF moves back.
//
//	go test ./internal/bokki -run='^$' -fuzz='^FuzzCompileTokens$' -fuzztime=15m
//
// A finding prints the program, which is an ordinary source text: keep it under
// testdata/known_crashers/FuzzCompile/ while its defect is not fixed.

const (
	fuzzTokenToggle  = 0xFF
	fuzzLargestCount = 512
)

const fuzzTokenDeclarations = `
import heap "heap.bokki";
import environment "env" { void print(u8[] text); f64 now(); }
const u32 LIMIT = 8;
const f64 HALF = 0.5;
struct Vec2 { f32 x; f32 y; }
struct Node { Node* next; u32[4] values; Vec2 origin; u8[] label; u32 count; }
u32 counter = LIMIT;
i64 wide = -1;
f32 ratio;
u8[] title = "title";
u32[LIMIT] table = { 1, 2, 3 };
Node node;
Vec2 point;
f32x4 lanes;
Vec2 add(Vec2 left, Vec2 right) { return Vec2.make(left.x + right.x, left.y + right.y); }
u32 sum(u32[] values) { u32 total = 0; u32 index = 0; while (index < values.length) { total += values[index]; index += 1; } return total; }
void store(u32* target, u32 value) { *target = value; }
`

func fuzzTokenVocabulary() []string {
	return []string{
		"a", "b", "c", "d", "p", "q", "local", "other", "place", "link", "cursor", "vector", "copied", "corner", "items", "view", "held", "bytes", "signed", "real", "big", "counter", "wide", "ratio", "title", "table", "node", "point", "lanes", "LIMIT", "HALF",
		"x", "y", "next", "values", "origin", "label", "count", "length", "address",
		"u8", "u16", "u32", "u64", "i8", "i16", "i32", "i64", "f32", "f64", "f32x4", "i32x4", "u8x16", "f64x2", "v128", "Vec2", "Node", "void",
		"if", "else", "while", "break", "continue", "return", "const", "struct", "import", "export",
		"0", "1", "2", "3", "4", "7", "8", "31", "32", "64", "255", "65536", "2147483647", "2147483648", "4294967295", "4294967296",
		"18446744073709551615", "0x7F", "0xFFFFFFFF", "0.0", "0.5", "1.0", "1.5", "1.0e30", "1.0e300", "1.0e-320", "null", "true", "false", "\"s\"", "\"\"", "'a'",
		"+", "-", "*", "/", "%", "&", "|", "^", "~", "!", "<<", ">>", "<", ">", "<=", ">=", "==", "!=", "&&", "||",
		"=", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=",
		"(", ")", "{", "}", "[", "]", ";", ",", ".",
		"cast(", "size(", "slice(", "memory.copy(", "memory.fill(", "memory.heap()", "memory.size()", "memory.grow(", "unreachable()",
		"f32.sqrt(", "f32.max(", "f64.floor(", "i32.clz(", "u32.popcnt(", "i64.rotl(", "f64.reinterpret(", "u32.reinterpret(",
		"f32x4.splat(", "f32x4.make(", "i32x4.splat(", "f32x4.shuffle(", "f32x4.min(", "f32x4.sqrt(", "i32x4.bitmask(", "u8x16.swizzle(", "lanes[", "vector[",
		"Vec2.make(", "add(", "sum(", "store(", "heap.allocate(", "heap.reset()", "environment.print(", "environment.now()",
		"u32 local = ", "u32 other = ", "i32 signed = ", "f32 real = ", "f64 double = ", "i64 big = ", "Vec2 copied = ", "Node held;", "u32[4] items;", "u8[16] bytes;",
		"u32* place = &", "Vec2* corner = &", "Node* link = &node;", "u8* cursor = ", "u8[] view = ", "f32x4 vector = ",
		"a = ", "b = ", "c = ", "*p = ", "p[", "table[", "items[", "bytes[", "node.next", "node.values[", "node.origin.x", "node.label", "link.next", "link.values[",
		"point.x", "point.y", "copied.x", "corner.y", "*place", "&a", "&b", "&point", "&node", "&table", "&items", "title.length", "title.address", "view.length", "title[",
		"if (", ") {", "} else {", "} else if (", "while (", "return ", "return;", "break;", "continue;", "a += 1;", "} ", "; ", ", ", ") ", "] ", "]; ",
		"cast(u32, ", "cast(i32, ", "cast(f32, ", "cast(f64, ", "cast(i64, ", "cast(u8, ", "cast(u8*, ", "cast(u32*, ", "cast(f32x4, ", "cast(Vec2*, ",
		"size(Node)", "size(Vec2)", "size(u32)", "slice(table, ", "slice(items, ", "slice(p, ", "slice(title.address, ",
	}
}

// fuzzTokenProgram renders the program the input stands for.
func fuzzTokenProgram(choices []byte) string {
	vocabulary := fuzzTokenVocabulary()
	var body, after strings.Builder
	target := &body
	for _, choice := range choices {
		if choice == fuzzTokenToggle {
			if target == &body {
				target = &after
			} else {
				target = &body
			}
			continue
		}
		target.WriteString(vocabulary[int(choice)%len(vocabulary)])
		target.WriteString(" ")
	}
	return fuzzTokenDeclarations + "export u32 run(u32 a, i32 b, f32 c, f64 d, u8* p, u32* q) {\n" + body.String() + "\nreturn a;\n}\n" + after.String()
}

// fuzzTokenChoices finds the bytes that render the given pieces, for the seeds.
func fuzzTokenChoices(test testing.TB, pieces ...string) []byte {
	vocabulary := fuzzTokenVocabulary()
	choices := make([]byte, 0, len(pieces))
	for _, piece := range pieces {
		found := -1
		for index, entry := range vocabulary {
			if entry == piece {
				found = index
				break
			}
		}
		if piece == "§" {
			found = fuzzTokenToggle
		}
		if found < 0 {
			test.Fatalf("the piece %q is not in the vocabulary", piece)
		}
		choices = append(choices, byte(found))
	}
	return choices
}

func fuzzTokenSeeds(test testing.TB) [][]byte {
	if len(fuzzTokenVocabulary()) >= fuzzTokenToggle {
		test.Fatalf("the vocabulary has %d pieces, more than one byte can choose", len(fuzzTokenVocabulary()))
	}
	return [][]byte{
		{},
		fuzzTokenChoices(test, "u32 local = ", "a", "+", "1", "; ", "a = ", "local", "*", "2", "; "),
		fuzzTokenChoices(test, "if (", "a", "<", "LIMIT", ") {", "a += 1;", "} else {", "return ", "0", "; ", "} "),
		fuzzTokenChoices(test, "while (", "a", ">", "0", ") {", "a", "-=", "1", "; ", "if (", "a", "==", "3", ") {", "break;", "} ", "continue;", "} "),
		fuzzTokenChoices(test, "u32[4] items;", "items[", "a", "&", "3", "] ", "=", "table[", "1", "]; ", "a = ", "sum(", "slice(items, ", "4", ") ", ") ", "; "),
		fuzzTokenChoices(test, "Vec2 copied = ", "add(", "point", ", ", "Vec2.make(", "c", ", ", "1.0", ") ", ") ", "; ", "point.x", "=", "copied.x", "; "),
		fuzzTokenChoices(test, "u32* place = &", "a", "; ", "store(", "place", ", ", "7", ") ", "; ", "*p = ", "*place", "&", "255", "; "),
		fuzzTokenChoices(test, "Node* link = &node;", "a = ", "link.values[", "2", "]; ", "link.next", "=", "link", "; ", "a = ", "node.next", ".", "next", ".", "count", "; "),
		fuzzTokenChoices(test, "f32x4 vector = ", "f32x4.splat(", "c", ") ", "; ", "lanes", "=", "vector", "*", "lanes", "; ", "ratio", "=", "lanes[", "0", "]; "),
		fuzzTokenChoices(test, "u8* cursor = ", "heap.allocate(", "64", ", ", "8", ") ", "; ", "memory.fill(", "cursor", ", ", "0", ", ", "64", ") ", "; ", "heap.reset()", "; "),
		fuzzTokenChoices(test, "environment.print(", "title", ") ", "; ", "wide", "=", "cast(i64, ", "environment.now()", ") ", "; ", "memory.heap()", "; "),
		fuzzTokenChoices(test, "return ", "a", "; ", "§", "u32", "other", "(", "u32", "a", ") {", "return ", "a", "<<", "1", "; ", "} "),
		fuzzTokenChoices(test, "§", "struct", "Node", "{", "u32", "x", ";", "}", "const", "u32", "LIMIT", "=", "LIMIT", ";"),
	}
}

func FuzzCompileTokens(fuzz *testing.F) {
	for index, seed := range fuzzTokenSeeds(fuzz) {
		fuzz.Add(seed, uint32(0))
		fuzz.Add(seed, uint32(index)<<8|uint32(index)&0x0F)
	}
	fuzz.Fuzz(func(test *testing.T, choices []byte, knobs uint32) {
		if len(choices) > fuzzLargestCount {
			test.Skip("the input has more pieces than the fuzz limit")
		}
		source := []byte(fuzzTokenProgram(choices))
		if problem := fuzzCompileProblem(source, knobs); problem != "" {
			test.Fatalf("%s\nknobs: %d\nsource:\n%s", problem, knobs, source)
		}
	})
}

// The fixed declarations must compile, or the target would only fuzz the error paths.
func TestFuzzTokenDeclarationsCompile(test *testing.T) {
	if problem := fuzzCompileProblem([]byte(fuzzTokenProgram(nil)), 0); problem != "" {
		test.Fatal(problem)
	}
	options := fuzzCompileOptions(nil, 0)
	for index, seed := range fuzzTokenSeeds(test) {
		source := fuzzTokenProgram(seed)
		_, found := Compile([]byte(source), options)
		if len(found) != 0 {
			test.Logf("seed %d does not compile:%s\n%s", index, describeDiagnostics(found), source)
		}
	}
}
