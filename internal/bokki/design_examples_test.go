package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/library"
)

// These language examples must compile without diagnostics.

const designControlFlow = `while (index < count) {
    if (data[index] == 0) { break; }
    index += 1;
}`

const designCompleteExample = `const u32 LIMIT = 1000;
u32 callCount = 0;                // 전역 변수

struct Range {
    u32 first;
    u32 last;
}

export u32 sumRange(Range* range) {
    callCount += 1;
    u32 total = 0;
    u32 value = range.first;
    while (value <= range.last) {
        if (total > LIMIT) {
            break;
        }
        total += value;
        value += 1;
    }
    return total;
}`

const designParticle = `struct Particle {
    f32x4 position;   // 위치 0
    f32   mass;       // 위치 16
    u8    kind;       // 위치 20
}                     // size 32

void scale(Particle* p, u32 done,
           u32 total) {
    f32 ratio = cast(f32, done)
              / cast(f32, total);
    p.mass = p.mass * ratio;
    u32 kind = p.kind;   // u8 → u32
    p.kind = kind + 1;   // 하위 8비트
}`

const designHeap = `import heap "heap.bokki";
// allocate(u32 byteCount, u32 alignment)
//   → u8*. 정렬은 2의 거듭제곱
//   모자라면 memory.grow, 실패하면 null
// reset()   낱개 해제는 없다
export f32* makeSamples(u32 count) {
    heap.reset();     // 전부 되돌린다
    return cast(f32*, heap.allocate(
        count * size(f32), 16));
}`

// designHostImport is the bokki script of an example that goes on with the JavaScript of the host.
const designHostImport = `import environment "env" {
    void print(u8[] message);
}
export void greet() {
    environment.print("안녕, wasm");
}`

const designModules = `// 다른 .bokki 파일
import matrix "library/matrix.bokki";
// 호스트 함수 — 원형 블록이 붙는다
import environment "env" {
    f64 now();
}
export f32 trace(f32* values) {
    return matrix.diagonalSum(
        values, matrix.SIZE);
}`

const designDotProduct = `export f32 dot(f32* left, f32* right,
               u32 count) {
    f32x4 sum = f32x4.splat(0.0);
    u32 index = 0;
    while (index + 4 <= count) {
        sum += f32x4.load(left + index)
             * f32x4.load(right + index);
        index += 4;
    }
    f32 total = sum[0] + sum[1]
              + sum[2] + sum[3];
    while (index < count) {
        total += left[index] * right[index];
        index += 1;
    }
    return total;
}`

const designValueStructure = `struct Vec2 { f32 x; f32 y; }

Vec2 add(Vec2 a, Vec2 b) {
    return Vec2.make(a.x + b.x, a.y + b.y);
}
f32 cross(Vec2 a, Vec2 b) {
    return a.x * b.y - a.y * b.x;
}`

const designVectorMath = `f32x4 cross(f32x4 a, f32x4 b) {
    f32x4 p = f32x4.shuffle(a, a, 1, 2, 0, 3);
    f32x4 q = f32x4.shuffle(b, b, 1, 2, 0, 3);
    f32x4 c = a * q - p * b;
    return f32x4.shuffle(c, c, 1, 2, 0, 3);
}

struct Mat4 { f32x4 x; f32x4 y;
              f32x4 z; f32x4 w; }

f32x4 transform(Mat4* m, f32x4 v) {
    return m.x * f32x4.splat(v[0])
         + m.y * f32x4.splat(v[1])
         + m.z * f32x4.splat(v[2])
         + m.w * f32x4.splat(v[3]);
}`

// The scopes of local names: sibling blocks reuse a name, a local hides a file-level name.
const designScopes = `import text "text.bokki";

u32 total = 5;
u32 length(u32 v) { return v + 1; }

// text가 가져오기 이름을 가린다
export u32 scopes(u8[] text) {
    // 초기값은 함수 length를 본다
    u32 length = length(text.length);
    u32 sum = 0;
    {
        u32 index = 1;
        sum += index;
    }
    {
        u64 index = 2;    // 나란한 블록
        sum += cast(u32, index);
    }
    if (length > 3) {
        u32 total = length; // 전역을 가림
        sum += total;
    }
    return sum + total;  // 전역: 5
}`

// Function types and function values.
const designFunctionValues = `function i32 Binary(i32 a, i32 b);

struct Operation { Binary apply;
                   i32 start; }

i32 add(i32 a, i32 b) { return a + b; }
i32 multiply(i32 a, i32 b) {
    return a * b;
}

export Binary choose(u32 which) {
    if (which == 0) { return add; }
    return multiply;
}

i32 fold(Operation operation,
         i32* values, u32 count) {
    i32 total = operation.start;
    u32 index = 0;
    while (index < count) {
        total = operation.apply(
            total, values[index]);
        index += 1;
    }
    return total;
}

export i32 sum(i32* values,
               u32 count) {
    return fold(Operation.make(add, 0),
                values, count);
}

export i32 run(Binary apply, i32 a,
               i32 b) {
    if (apply == null) { return 0; }
    return apply(a, b);
}`

const designStandardModules = `import heap "heap.bokki";
import text "text.bokki";
import math "math.bokki";

// 수를 읽어 사인 값을 글자로 쓴다. 쓴 바이트 수를 돌려준다
export u32 writeSine(u8[] input, u8* output) {
    text.ParsedReal parsed = text.parseReal(input);
    if (parsed.length == 0) {
        return 0;                 // 수가 아니다
    }
    f32 angle = cast(f32, parsed.value);
    u8[] written = text.formatReal32(
        math.sin(angle), slice(output, 22));
    return written.length;
}

export i32 isComment(u8[] line) {
    return text.startsWith(line, "//");
}

export u64* makeTable(u32 count) {
    u8* block = heap.allocate(count * size(u64), 8);
    if (block == null) {
        unreachable();
    }
    return cast(u64*, block);
}`

// designMatrixModule is the file the module example imports. The document does not print it.
const designMatrixModule = `
export const u32 SIZE = 4;
export f32 diagonalSum(f32* values, u32 count) {
    f32 sum = 0.0;
    u32 index = 0;
    while (index < count) { sum += values[index * count + index]; index += 1; }
    return sum;
}
export f32 unused() { return 0.0; }
`

func wrapInFunction(statements string) string {
	return "void example() {\n" + statements + "\n}"
}

// wrapControlFlow declares the three names the statements of the control flow example use.
func wrapControlFlow(statements string) string {
	return "export u32 example(u8* data, u32 index, u32 count) {\n" + statements + "\n    return index;\n}"
}

func designSourceExamples() []string {
	return []string{
		designControlFlow,
		designCompleteExample,
		designParticle,
		designHeap,
		designHostImport,
		designModules,
		designDotProduct,
		designValueStructure,
		designVectorMath,
		designStandardModules,
		designScopes,
		designFunctionValues,
	}
}

func designModuleExamples() []string {
	examples := []string{wrapControlFlow(designControlFlow)}
	return append(examples, designSourceExamples()[1:]...)
}

func TestDesignExamplesParse(test *testing.T) {
	for _, source := range designModuleExamples() {
		parseClean(test, source)
	}
}

// Every example compiles, with the standard modules that ship with the
// compiler, and with inlining off and on. Only the control flow example is a fragment.
func TestDesignExamplesCompile(test *testing.T) {
	test.Parallel()
	for _, source := range designModuleExamples() {
		for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
			compileModule(test, source, Options{
				Path:           "main.bokki",
				StandardModule: library.Read,
				ReadFile:       fileReader(map[string]string{"library/matrix.bokki": designMatrixModule}),
				InlineLimit:    inlineLimit,
			})
		}
	}
}

func TestDesignCompleteExampleTree(test *testing.T) {
	want := `(const u32 LIMIT 1000)
(global u32 callCount 0)
(struct Range (u32 first, u32 last))
export (function u32 sumRange ((pointer Range) range) { (+= callCount 1) (local u32 total 0) (local u32 value (member range first)) (while (<= value (member range last)) { (if (> total LIMIT) { (break) }) (+= total value) (+= value 1) }) (return total) })`
	got := parseClean(test, designCompleteExample).module()
	if got != want {
		test.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDesignInlineStatementsParse(test *testing.T) {
	statements := []string{
		"f32 ratio = 0.5;",
		"f32* samples;", "u8** table;", "u8[] message;", "f32[16] matrix;", "geometry.Point* p;",
		"a * b;",
		"u32 n = index + cast(u32, offset);",
		"f32 mean = total / cast(f32, count);",
		"if (count != 0) { }", "if (pointer != null) { }",
		"if (done) { return 0; }",
		"while (i < n) { i += 1; }",
		"x = f32.max(a, b);",
		"i32 a = 0;", "i32 b = 0;",
		"a[2] = x;",
		"heap.reset();",
		"unreachable();",
		"memory.copy(to, from, count);",
		"memory.fill(to, value, count);",
		"f32x4.store(p, v);",
		"a += b;", "*p = 1;", "p[i] = 1;", "a.b = 1;", "v[2] = 1.0;",
	}
	for _, statement := range statements {
		parseClean(test, wrapInFunction(statement))
	}
	expressions := []string{
		"42", "0xFF", "0b1010", "1.5", "0.25", "2.0e-3", "'A'", "'가'", `'\n'`, `"\n \t \r \0 \\ \" \' \x41 \u{AC00}"`,
		"true", "false", "null",
		"cast(f32, count)", "f32.sqrt(x)", "particle.mass", "size(Particle)",
		"s.address", "s.length", "s[i]", "s.address[i]", "slice(pointer, length)", "*(p + i)", "p - n", "&value",
		"f32.reinterpret(x)", "u32.reinterpret(x)",
		"memory.size()", "memory.grow(pages)", "memory.heap()",
		"text[i]", "slice(text.address + 2, 5)",
		"S.make(a, b)", "i32.clz(x)", "u64.rotl(x, 3)", "f64.copysign(a, b)", "f32.min(a, b)",
		"a << n", "a >> n", "~a", "a & b | c ^ d", "a == b", "a < b", "a + b", "a[2]",
		"f32x4.sqrt(v)", "u8x16.add_sat(a, b)", "u16x8.extend_low(v)", "u8x16.narrow(a, b)", "i32x4.dot(a, b)",
		"i8x16.bitmask(v)", "v128.bitselect(a, b, mask)", "f32x4.shuffle(a, b, 0, 1, 4, 5)",
		"cast(i32x4, v)", "cast(f32x4, v)", "f32x4.load(p)", "f32x4.splat(x)", "f32x4.make(a, b, c, d)", "f32x4.reinterpret(v)",
		"Vec2.make(x, y)", "m[row * 4 + column]",
	}
	for _, expression := range expressions {
		parseClean(test, "void example() { value = "+expression+"; }")
	}
	parseClean(test, "f32[2] pair = { 1.0, 2.0 };")
}

// The left column of "자주 틀리는 표기": what the design calls wrong for a reason of syntax must
// be rejected by the parser or the tokenizer. The other rows are type errors and still parse.
func TestDesignWrongNotations(test *testing.T) {
	rejected := []string{
		"if (done) return 0;",
		"for (i = 0; i < n; i++) { f(); }",
		"x = a > b ? a : b;",
		"x = (f32)count;",
		"x = particle->mass;",
		"i32 a = 0, b = 0;",
		"if (a = b) { }",
		"/* block */ x = 1;",
		"i++;",
	}
	for _, statement := range rejected {
		_, found := parseText(wrapInFunction(statement))
		if len(found) == 0 {
			test.Errorf("%s: accepted", statement)
		}
	}
	leftToTheTypeChecker := []string{
		"u32 n = index + offset;",
		"f32 mean = total / count;",
		"if (count) { }",
		"x = f32(count);",
		"x = sizeof(Particle);",
	}
	for _, statement := range leftToTheTypeChecker {
		parseClean(test, wrapInFunction(statement))
	}
}

func TestDesignKeywordsAreExactlyTen(test *testing.T) {
	keywords := strings.Fields("if else while break continue return struct const import export")
	if len(keywords) != 10 {
		test.Fatalf("the list in this test is wrong")
	}
	for _, keyword := range keywords {
		tokens, _ := tokenizeText(keyword)
		if !tokens[0].Kind.IsKeyword() {
			test.Errorf("%s is not a keyword", keyword)
		}
	}
	reserved := strings.Fields("i8 u8 i16 u16 i32 u32 i64 u64 f32 f64 v128 i8x16 u8x16 i16x8 u16x8 i32x4 u32x4 f32x4 i64x2 u64x2 f64x2 void true false null size cast slice unreachable memory for do switch goto typedef enum union sizeof")
	for _, name := range reserved {
		tokens, _ := tokenizeText(name)
		if tokens[0].Kind != TokenName {
			test.Errorf("%s must be a plain name for the tokenizer", name)
		}
	}
	count := 0
	for kind := TokenEnd; kind <= TokenTilde; kind++ {
		if kind.IsKeyword() {
			count++
		}
	}
	if count != 10 {
		test.Errorf("there are %d keyword kinds, want 10", count)
	}
}
