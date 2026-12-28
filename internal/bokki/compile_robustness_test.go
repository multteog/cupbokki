package bokki

import (
	"sync/atomic"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

// A program that uses every kind of declaration, statement, expression and built-in once.
// The mutation test below damages it token by token.
const everythingProgram = `
import environment "env" { void print(u8[] text); f64 now(); Vec2 corner(u32 index); }
const u32 LIMIT = 4 * 2 + size(Table);
const f64 HALF = 0.5;
const u8[] NAME = "name";
struct Vec2 { f32 x; f32 y; }
struct Table { u32 count; u16[4] items; Vec2 origin; Table* next; u8[] label; }
u32 counter = LIMIT;
i64 wide = -1;
f32 ratio;
u8* cursor = null;
u8[] title = "title";
u32[LIMIT] numbers = { 1, 2, 3 };
Table table;
Vec2 point;
Vec2 add(Vec2 a, Vec2 b) { return Vec2.make(a.x + b.x, a.y + b.y); }
u32 sum(u32[] values) {
    u32 total = 0;
    u32 index = 0;
    while (index < values.length) {
        if (values[index] == 0) { index += 1; continue; }
        if (total > LIMIT && !(index < 2) || total == 99) { break; }
        total += values[index];
        index += 1;
    }
    return total;
}
void fill(Table* target, u32 value) {
    target.count = value;
    target.items[value % 4] = value;
    target.origin = add(point, Vec2.make(1.0, 2.0));
    target.next = &table;
    target.label = slice(NAME.address + 1, 2);
    *target = table;
}
export f64 run(u32 seed, i32 signed, f32 real, i64 big, u8* bytes, Vec2 vector) {
    u32[4] local;
    Table other;
    Vec2 copied = vector;
    Vec2* pointer = &copied;
    u32* place = &seed;
    local[1] = seed << 2 >> 1 & 7 | 8 ^ 3;
    local[seed % 4] += ~seed / 3 - 1;
    pointer.x *= real;
    *place -= 1;
    fill(&other, sum(slice(local, 4)) + sum(slice(numbers, LIMIT)) + title.length + title[0]);
    wide = big * cast(i64, signed) + i64.rotl(big, 3) + cast(i64, i32.clz(signed));
    ratio = f32.sqrt(real) + f32.max(real, copied.y) + cast(f32, HALF) - -real;
    cursor = bytes + seed - 1;
    bytes[2] = cursor[0] + *bytes;
    memory.copy(bytes, cursor, 4);
    memory.fill(memory.heap(), 0, memory.size() - cast(u32, memory.grow(0)));
    environment.print(title);
    environment.print("literal");
    point = environment.corner(counter);
    if (cursor == null) { unreachable(); } else if (signed <= 0) { return environment.now(); } else { counter -= 1; }
    return cast(f64, other.count + table.items[1] + other.next.count + other.label.length) + cast(f64, wide) + cast(f64, ratio) + f64.reinterpret(big) * HALF;
}
`

var mutationReplacements = []string{
	"u8", "f32", "i64", "void", "Vec2", "Table", "0", "1.5", "null", "true", "\"s\"", "seed", "table", "numbers", "title", "point", "sum", "add",
	"*", "&", "-", "!", "[", "]", "(", ")", "{", "}", ".", ",", ";", "=", "+=", "==", "&&", "<", "size", "cast", "slice", "memory", "environment",
	"while", "if", "else", "return", "break", "struct", "const", "export", "import", "f32x4", "make", "length", "address", "x", "count",
}

// compileSurvives compiles a damaged program. Whatever the damage, Compile must not panic,
// must either give a module without an error or no module with an error, must place every
// diagnostic inside the source, and a module it does give must be valid.
func compileSurvives(test *testing.T, source []byte) (isCompiled bool) {
	defer func() {
		if failure := recover(); failure != nil {
			test.Errorf("panic %v for source:\n%s", failure, source)
		}
	}()
	module, found := Compile(source, Options{})
	hasError := false
	for _, item := range found {
		hasError = hasError || item.Severity == diagnostic.Error
		line, column := diagnostic.Locate(source, item.Offset)
		isPlaced := item.Offset >= 0 && item.Offset+item.Length <= len(source) && item.Line == line && item.Column == column
		if !isPlaced || item.Code == "" || item.Message == "" || item.Code == CodeInternalFrame {
			test.Errorf("misplaced or internal diagnostic %+v for source:\n%s", item, source)
			return false
		}
	}
	if hasError == (module != nil) {
		test.Errorf("module %v with %d diagnostics for source:\n%s", module != nil, len(found), source)
		return false
	}
	if module == nil {
		return false
	}
	if findings := wasm.Validate(module, "test.wasm", nil); len(findings) != 0 {
		test.Errorf("an invalid module is produced:%s\nsource:\n%s", describeDiagnostics(findings), source)
	}
	return true
}

func mutationCorpus() []string {
	return []string{everythingProgram, designCompleteExample, designValueStructure, designHostImport, designParticle, designDotProduct, designVectorMath, determinismProgram}
}

func TestEverythingProgramCompiles(test *testing.T) {
	compileModule(test, everythingProgram, Options{})
}

// Every token of every program of the corpus is deleted, doubled, swapped with its neighbour
// and replaced by every token of a list.
func TestCompileSurvivesMutations(test *testing.T) {
	var mutants [][]byte
	for _, program := range mutationCorpus() {
		source := []byte(program)
		tokens := Tokenize(source, testFileName, &diagnostic.List{})
		splice := func(start uint32, end uint32, replacement string) {
			mutant := append([]byte(nil), source[:start]...)
			mutant = append(mutant, ' ')
			mutant = append(mutant, replacement...)
			mutant = append(mutant, ' ')
			mutants = append(mutants, append(mutant, source[end:]...))
		}
		for index, token := range tokens {
			if token.Kind == TokenEnd {
				continue
			}
			text := string(token.Text(source))
			splice(token.Offset, token.Offset+token.Length, "")
			splice(token.Offset, token.Offset+token.Length, text+" "+text)
			if next := index + 1; next < len(tokens) && tokens[next].Kind != TokenEnd {
				splice(token.Offset, tokens[next].Offset+tokens[next].Length, string(tokens[next].Text(source))+" "+text)
			}
			if program != everythingProgram && index%4 != 0 {
				continue
			}
			for _, replacement := range mutationReplacements {
				splice(token.Offset, token.Offset+token.Length, replacement)
			}
		}
		for length := 0; length < len(source); length += 7 {
			mutants = append(mutants, source[:length])
		}
	}
	var failures, compiled atomic.Int32
	parallel.NewPool(8).Each(len(mutants), func(index int) {
		if failures.Load() < 5 {
			before := test.Failed()
			if compileSurvives(test, mutants[index]) {
				compiled.Add(1)
			}
			if !before && test.Failed() {
				failures.Add(1)
			}
		}
	})
	test.Logf("%d damaged programs, %d of them still compile", len(mutants), compiled.Load())
	if compiled.Load() == 0 {
		test.Error("no damaged program compiles, so the valid ones were not checked")
	}
}
