package bokki

import (
	"bytes"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
)

var inlineOptions = Options{Unoptimized: true, InlineLimit: defaultInlineLimit, MemoryPages: testMemoryPages}

// listingsOf compiles a program and prints the body of every function of the module.
func listingsOf(test testing.TB, source string, options Options) map[string]string {
	test.Helper()
	module := compileModule(test, source, options)
	listings := make(map[string]string, len(module.Functions))
	for index := range module.Functions {
		listings[module.Functions[index].Identifier] = listing(test, module.Functions[index].Code)
	}
	return listings
}

func emittedFunctions(module *wasm.Module) string {
	return strings.Join(functionNames(module), " ")
}

func expectListings(test *testing.T, found map[string]string, wanted map[string]string) {
	test.Helper()
	if len(found) != len(wanted) {
		test.Errorf("the module has %d functions, wanted %d: %v", len(found), len(wanted), found)
	}
	for name, listed := range wanted {
		if found[name] != listed {
			test.Errorf("%s:\n  found  %s\n  wanted %s", name, found[name], listed)
		}
	}
}

// The helpers of vector mathematics, the reason inlining exists, become
// straight-line code: no call, no block, no branch, and a variable that is passed on is used
// where it is.
func TestInlinedHelpersAreStraightLineCode(test *testing.T) {
	source := `
struct Vec3 { f32 x; f32 y; f32 z; }
f32 dot(Vec3 a, Vec3 b) { return a.x * b.x + a.y * b.y + a.z * b.z; }
Vec3 subtract(Vec3 a, Vec3 b) { return Vec3.make(a.x - b.x, a.y - b.y, a.z - b.z); }
f32 lengthSquared(Vec3 a) { return dot(a, a); }
u32 add(u32 a, u32 b) { return a + b; }
export f32 plain(Vec3 a, Vec3 b) { return dot(a, b); }
export f32 distanceSquared(Vec3 a, Vec3 b) { return lengthSquared(subtract(a, b)); }
export u32 sums(u32 x, u32 y) { return add(x, y) * add(y, 1); }
`
	found := listingsOf(test, source, inlineOptions)
	expectListings(test, found, map[string]string{
		"plain":           "local.get 0; local.get 3; f32.mul; local.get 1; local.get 4; f32.mul; f32.add; local.get 2; local.get 5; f32.mul; f32.add",
		"distanceSquared": "local.get 0; local.get 3; f32.sub; local.get 1; local.get 4; f32.sub; local.get 2; local.get 5; f32.sub; local.set 8; local.set 7; local.set 6; local.get 6; local.get 6; f32.mul; local.get 7; local.get 7; f32.mul; f32.add; local.get 8; local.get 8; f32.mul; f32.add",
		"sums":            "local.get 0; local.get 1; i32.add; i32.const 1; local.set 2; local.get 1; local.get 2; i32.add; i32.mul",
	})
	for name, listed := range found {
		for _, absent := range []string{"call", "block", "br", "if", "return"} {
			if strings.Contains(listed, absent) {
				test.Errorf("%s contains %s: %s", name, absent, listed)
			}
		}
	}
	runProgramWith(test, source, inlineOptions, "", `
assert.strictEqual(exports.plain(1, 2, 3, 4, 5, 6), 32);
assert.strictEqual(exports.distanceSquared(1, 2, 3, 4, 6, 8), 50);
assert.strictEqual(exports.sums(3, 4), 35);
`)
}

func TestInlinedReturns(test *testing.T) {
	source := `
u32 counter;
u32 classify(i32 a) { if (a < 0) { return 0; } else if (a == 0) { return 1; } return 2; }
u32 both(i32 a) { if (a < 0) { return 7; } else { return 8; } }
void bumpUnless(u32 skip) { if (skip != 0) { return; } counter += 1; }
void always() { counter += 10; return; }
void nothing() { }
u32 trap(u32 a) { if (a == 0) { unreachable(); } else { return a; } }
export u32 run(i32 a) { return classify(a) * 10 + both(a); }
export u32 voids(u32 skip) { counter = 0; bumpUnless(skip); always(); nothing(); bumpUnless(0); return counter; }
export i32 logical(i32 a, i32 b) { return a > 0 && classify(b) == 2 || both(b) == 7 && classify(a) == 1; }
export u32 search(u32 limit) {
    u32 index = 0;
    while (true) {
        if (classify(cast(i32, index) - 3) == 2) { break; }
        index += 1;
        if (index > limit) { break; }
        if (both(cast(i32, index)) == 8) { continue; }
        index += 100;
    }
    return index;
}
export u32 trapping(u32 a) { return trap(a) + 1; }
export u32 discarded(i32 a) { classify(a); both(a); return counter; }
`
	found := listingsOf(test, source, inlineOptions)
	expectListings(test, found, map[string]string{
		"run":       "block i32; local.get 0; i32.const 0; i32.lt_s; if; i32.const 0; br 1; else; local.get 0; i32.eqz; if; i32.const 1; br 2; end; end; i32.const 2; end; i32.const 10; i32.mul; block i32; local.get 0; i32.const 0; i32.lt_s; if; i32.const 7; br 1; else; i32.const 8; br 1; end; unreachable; end; i32.add",
		"voids":     found["voids"],
		"logical":   found["logical"],
		"search":    found["search"],
		"trapping":  found["trapping"],
		"discarded": found["discarded"],
	})
	if strings.Contains(found["voids"], "call") || !strings.Contains(found["voids"], "block; local.get 0; if; br 1; end") {
		test.Errorf("voids: %s", found["voids"])
	}
	runProgramWith(test, source, inlineOptions, "", `
const classify = (a) => a < 0 ? 0 : a === 0 ? 1 : 2;
const both = (a) => a < 0 ? 7 : 8;
for (const a of [-5, 0, 9]) {
  assert.strictEqual(exports.run(a), classify(a) * 10 + both(a));
  for (const b of [-5, 0, 9]) {
    const wanted = (a > 0 && classify(b) === 2) || (both(b) === 7 && classify(a) === 1) ? 1 : 0;
    assert.strictEqual(exports.logical(a, b) !== 0 ? 1 : 0, wanted, a + ' ' + b);
  }
}
assert.strictEqual(exports.voids(0), 12);
assert.strictEqual(exports.voids(1), 11);
assert.strictEqual(exports.search(10), 4);
assert.strictEqual(exports.search(2), 3);
assert.strictEqual(exports.trapping(4), 5);
assert.throws(() => exports.trapping(0), WebAssembly.RuntimeError);
assert.strictEqual(exports.discarded(3), 11);
`)
}

func TestInlinedValueStructuresAndSlices(test *testing.T) {
	source := `
struct Vec2 { f32 x; f32 y; }
struct Body { Vec2 position; f64 mass; u8 kind; }
Vec2 flip(Vec2 a) { if (a.x > a.y) { return Vec2.make(a.y, a.x); } return a; }
Vec2 scale(Vec2 a, f32 k) { a.x *= k; a.y *= k; return a; }
Body heavier(Body a, Body b) { if (a.mass > b.mass) { return a; } return b; }
u8[] tail(u8[] text, u32 from) {
    if (from >= text.length) { return slice(text.address, 0); }
    return slice(text.address + from, text.length - from);
}
u32 reassign(u32 a) { a = a + 1; a += 1; return a; }
export Vec2 useFlip(Vec2 a) { return flip(a); }
export Vec2 useScale(Vec2 a, f32 k) { Vec2 scaled = scale(a, k); return Vec2.make(scaled.x + a.x, scaled.y + a.y); }
export f64 useHeavier(f64 first, f64 second) {
    u32 large = 300;
    Body a = Body.make(Vec2.make(1.0, 2.0), first, large);
    Body b = Body.make(Vec2.make(3.0, 4.0), second, 2);
    Body chosen = heavier(a, b);
    return chosen.mass + cast(f64, chosen.position.x) + cast(f64, chosen.kind);
}
export u32 useTail(u32 from) { u8[] rest = tail("abcdef", from); if (rest.length == 0) { return 0; } return rest[0] + rest.length; }
export u32 useReassign(u32 a) { return reassign(a) * 100 + a; }
`
	found := listingsOf(test, source, inlineOptions)
	expectListings(test, found, map[string]string{
		"useFlip":     "block; local.get 0; local.get 1; f32.gt; if; local.get 1; local.get 0; local.set 3; local.set 2; br 1; end; local.get 0; local.get 1; local.set 3; local.set 2; end; local.get 2; local.get 3",
		"useScale":    found["useScale"],
		"useHeavier":  found["useHeavier"],
		"useTail":     found["useTail"],
		"useReassign": "local.get 0; local.set 1; local.get 1; i32.const 1; i32.add; local.set 1; local.get 1; i32.const 1; i32.add; local.set 1; local.get 1; i32.const 100; i32.mul; local.get 0; i32.add",
	})
	runProgramWith(test, source, inlineOptions, "", `
assert.deepStrictEqual(exports.useFlip(2, 1), [1, 2]);
assert.deepStrictEqual(exports.useFlip(1, 2), [1, 2]);
assert.deepStrictEqual(exports.useScale(1, 2, 3), [4, 8]);
assert.strictEqual(exports.useHeavier(10, 5), 10 + 1 + 44);
assert.strictEqual(exports.useHeavier(5, 10), 10 + 3 + 2);
assert.strictEqual(exports.useTail(2), 99 + 4);
assert.strictEqual(exports.useTail(9), 0);
assert.strictEqual(exports.useReassign(5), 705);
`)
}

const noteImports = `(globalThis.notes = [], { env: { note: (value) => { globalThis.notes.push(value); return value; } } })`

// Every argument is evaluated exactly once and in order, whether its parameter is used once,
// several times or not at all.
func TestInlinedArgumentsKeepTheirOrder(test *testing.T) {
	source := `
import environment "env" { u32 note(u32 value); }
u32 second(u32 a, u32 b) { return b; }
u32 swapped(u32 a, u32 b) { return b * 10 + a; }
u32 thrice(u32 a) { return a + a + a; }
u32 noted(u32 a) { return environment.note(a + 100); }
export u32 order() { return swapped(environment.note(1), environment.note(2)) + second(environment.note(3), environment.note(4)); }
export u32 once() { return thrice(environment.note(7)); }
export u32 nested() { return swapped(noted(1), swapped(noted(2), noted(3))); }
`
	for _, limit := range []uint32{0, defaultInlineLimit} {
		module := compileModule(test, source, Options{Unoptimized: true, InlineLimit: limit})
		if limit != 0 && emittedFunctions(module) != "order once nested" {
			test.Errorf("functions: %s", emittedFunctions(module))
		}
		runProgramWith(test, source, Options{Unoptimized: true, InlineLimit: limit}, noteImports, `
assert.strictEqual(exports.order(), 25);
assert.deepStrictEqual(globalThis.notes.splice(0), [1, 2, 3, 4]);
assert.strictEqual(exports.once(), 21);
assert.deepStrictEqual(globalThis.notes.splice(0), [7]);
assert.strictEqual(exports.nested(), (103 * 10 + 102) * 10 + 101);
assert.deepStrictEqual(globalThis.notes.splice(0), [101, 102, 103]);
`)
	}
}

// A local variable of a function starts as zero every time the function is entered. The locals
// of an inlined body are shared by all the bodies inlined into one function and live on through
// the turns of a loop, so they are set to zero explicitly.
func TestInlinedLocalsStartAsZero(test *testing.T) {
	source := `
struct Pair { u32 a; f64 b; }
u32 accumulate(u32 a) { u32 total; total += a; return total; }
u32 pairSum(u32 a) { Pair pair; pair.a += a; pair.b += 1.0; return pair.a + cast(u32, pair.b); }
export u32 loop(u32 count) {
    u32 sum = 0;
    u32 index = 0;
    while (index < count) { sum += accumulate(index) + pairSum(index); index += 1; }
    return sum;
}
export u32 twice(u32 a) { return accumulate(a) * 100 + accumulate(a + 1) + pairSum(1) * 10000 + pairSum(2) * 1000000; }
`
	found := listingsOf(test, source, inlineOptions)
	if strings.Contains(found["loop"], "call") || strings.Contains(found["twice"], "call") {
		test.Fatalf("not inlined: %v", found)
	}
	runProgramWith(test, source, inlineOptions, "", `
assert.strictEqual(exports.loop(4), 16);
assert.strictEqual(exports.loop(4), 16);
assert.strictEqual(exports.twice(3), 304 + 20000 + 3000000);
`)
}

// The bodies inlined into one function give their locals back, so a thousand inlined calls
// need the locals of one.
func TestInlinedBodiesShareLocals(test *testing.T) {
	var source strings.Builder
	source.WriteString(`
struct Vec2 { f32 x; f32 y; }
f32 dot(Vec2 a, Vec2 b) { f32 first = a.x * b.x; f32 second = a.y * b.y; return first + second; }
export f32 many(f32 x) {
    f32 total = 0.0;
`)
	for number := 0; number < 1000; number++ {
		source.WriteString("    total += dot(Vec2.make(x, 1.0), Vec2.make(2.0, total));\n")
	}
	source.WriteString("    return total;\n}\n")
	module := compileModule(test, source.String(), inlineOptions)
	if len(module.Functions) != 1 || len(module.Functions[0].Locals) > 8 {
		test.Fatalf("%d functions, %d locals", len(module.Functions), len(module.Functions[0].Locals))
	}
	runProgramWith(test, source.String(), inlineOptions, "", `
let total = 0;
for (let number = 0; number < 1000; number++) total = Math.fround(total + Math.fround(Math.fround(3 * 2) + total));
assert.strictEqual(exports.many(3), total);
`)
}

// A chain of helpers collapses into its caller, and a function nothing calls any more is not
// in the module, also not in its name section. An exported function is inlined where it is
// called and emitted as well.
func TestInlinedFunctionsLeaveTheModule(test *testing.T) {
	source := `
u32 one(u32 a) { return a + 1; }
u32 two(u32 a) { return one(a) + one(a); }
u32 three(u32 a) { return two(a) * two(a + 1); }
u32 looping(u32 a) { while (a > 100) { a -= 1; } return a; }
export u32 top(u32 a) { return three(a); }
export u32 exported(u32 a) { return a * 3; }
export u32 user(u32 a) { return exported(a) + looping(a) + 1; }
`
	module := compileModule(test, source, inlineOptions)
	if emittedFunctions(module) != "looping top exported user" {
		test.Fatalf("functions: %s", emittedFunctions(module))
	}
	found := listingsOf(test, source, inlineOptions)
	expectListings(test, found, map[string]string{
		"looping":  found["looping"],
		"top":      found["top"],
		"exported": "local.get 0; i32.const 3; i32.mul",
		"user":     "local.get 0; i32.const 3; i32.mul; local.get 0; call 0; i32.add; i32.const 1; i32.add",
	})
	if strings.Contains(found["top"], "call") {
		test.Errorf("top: %s", found["top"])
	}
	encoded := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
	verify.Module(test, encoded, "", "assert.strictEqual(exports.top(1), 24);")
	for _, absent := range []string{"one", "two", "three"} {
		if bytes.Contains(encoded, []byte(absent)) {
			test.Errorf("the name %s is still in the module", absent)
		}
	}
	for _, present := range []string{"looping", "exported", "user", "top"} {
		if !bytes.Contains(encoded, []byte(present)) {
			test.Errorf("the name %s is missing", present)
		}
	}
	if len(module.Exports) != 4 || module.Exports[1].Index != 1 || module.Exports[2].Index != 2 || module.Exports[3].Index != 3 {
		test.Errorf("exports: %+v", module.Exports)
	}
	without := compileModule(test, source, Options{MemoryPages: testMemoryPages})
	if emittedFunctions(without) != "one two three looping top exported user" {
		test.Fatalf("functions without inlining: %s", emittedFunctions(without))
	}
	runProgramWith(test, source, inlineOptions, "", `
assert.strictEqual(exports.top(1), 24);
assert.strictEqual(exports.exported(5), 15);
assert.strictEqual(exports.user(5), 21);
assert.strictEqual(exports.user(500), 1601);
`)
}

// Recursive functions, functions with a while and functions with a stack frame stay calls.
func TestWhatIsNeverInlined(test *testing.T) {
	source := `
u32 factorial(u32 n) { if (n < 2) { return 1; } return n * factorial(n - 1); }
u32 even(u32 n) { if (n == 0) { return 1; } return odd(n - 1); }
u32 odd(u32 n) { if (n == 0) { return 0; } return even(n - 1); }
u32 looping(u32 n) { u32 total = 0; while (n > 0) { total += n; n -= 1; } return total; }
u32 framed(u32 n) { u32[2] pair; pair[1] = n; return pair[1]; }
u32 addressed(u32 n) { u32* pointer = &n; return *pointer; }
u32 small(u32 n) { return n + 1; }
export u32 run(u32 n) { return factorial(n) + even(n) + looping(n) + framed(n) + addressed(n) + small(n); }
`
	module := compileModule(test, source, Options{Unoptimized: true, InlineLimit: 100000})
	if emittedFunctions(module) != "factorial even odd looping framed addressed run" {
		test.Fatalf("functions: %s", emittedFunctions(module))
	}
	found := listingsOf(test, source, Options{Unoptimized: true, InlineLimit: 100000})
	if strings.Count(found["run"], "call") != 5 || !strings.Contains(found["factorial"], "call 0") || !strings.Contains(found["even"], "call 2") || !strings.Contains(found["odd"], "call 1") {
		test.Errorf("calls: %v", found)
	}
	runProgramWith(test, source, Options{Unoptimized: true, InlineLimit: 100000}, "", `
assert.strictEqual(exports.run(4), 24 + 1 + 10 + 4 + 4 + 5);
`)
}

// A body of exactly the limit is inlined, one byte more is not; the size is the size of the
// body generated without inlining, whatever the helper itself calls.
func TestInlineLimitBoundary(test *testing.T) {
	source := `
u32 tiny(u32 a) { return a + 1; }
u32 helper(u32 a, u32 b) { return (tiny(a) * 3 + b) * (a - b) + tiny(b); }
export u32 run(u32 a, u32 b) { return helper(a, b); }
`
	plain := compileModule(test, source, Options{})
	if emittedFunctions(plain) != "tiny helper run" {
		test.Fatalf("functions: %s", emittedFunctions(plain))
	}
	size := uint32(len(plain.Functions[1].Code))
	tinySize := uint32(len(plain.Functions[0].Code))
	if tinySize >= size {
		test.Fatalf("sizes %d and %d", tinySize, size)
	}
	for limit, wanted := range map[uint32]string{
		size:         "run",
		size + 1:     "run",
		size - 1:     "helper run",
		tinySize:     "helper run",
		tinySize - 1: "tiny helper run",
	} {
		module := compileModule(test, source, Options{Unoptimized: true, InlineLimit: limit})
		if emittedFunctions(module) != wanted {
			test.Errorf("limit %d of %d: functions %s, wanted %s", limit, size, emittedFunctions(module), wanted)
		}
		runProgramWith(test, source, Options{Unoptimized: true, InlineLimit: limit}, "", `assert.strictEqual(exports.run(7, 2), (8 * 3 + 2) * 5 + 3);`)
	}
}

// Without a limit the inline stages do nothing: every function is emitted and called, and a
// program in which nothing can be inlined gives the same bytes with and without a limit.
func TestInlineLimitZeroChangesNothing(test *testing.T) {
	source := `
u32 small(u32 a) { return a + 1; }
export u32 run(u32 a) { return small(a) + small(a); }
`
	expectListings(test, listingsOf(test, source, Options{}), map[string]string{
		"small": "local.get 0; i32.const 1; i32.add",
		"run":   "local.get 0; call 0; local.get 0; call 0; i32.add",
	})
	files := fileReader(map[string]string{"library.bokki": determinismLibrary})
	nothingToInline := strings.ReplaceAll(determinismProgram, "library.twice(a)", "a") + `
export u32 recursive(u32 n) { if (n == 0) { return 0; } return recursive(n - 1) + helper(n); }
`
	without := wasm.Encode(compileModule(test, nothingToInline, Options{ReadFile: files}), wasm.EncodeOptions{Names: true}, nil)
	with := wasm.Encode(compileModule(test, nothingToInline, Options{ReadFile: files, InlineLimit: defaultInlineLimit}), wasm.EncodeOptions{Names: true}, nil)
	if !bytes.Equal(without, with) {
		test.Error("a program without anything to inline changes with the inline limit")
	}
}

// An inlined body is generated with the names of its own file: its constants, globals, strings,
// private functions and host imports, also when the caller has other things of the same names.
func TestInlinedAcrossModules(test *testing.T) {
	library := `
import environment "env" { u32 note(u32 value); }
const u32 OFFSET = 5;
u32 hidden = 100;
u32 secret(u32 a) { return a + OFFSET; }
u8[] label() { return "library"; }
export u32 visible(u32 a) { hidden += 1; u32 value = secret(a); return value + hidden + environment.note(a) + label().length; }
export u32 recursive(u32 n) { if (n == 0) { return secret(0); } return recursive(n - 1) + 1; }
`
	source := `
import library "library.bokki";
const u32 OFFSET = 1000;
u32 hidden = 1;
export u32 run(u32 a) {
    u32 value = 2;
    u32* pointer = &value;
    u32 secret = *pointer;
    return library.visible(a) + hidden + secret + OFFSET + library.recursive(2);
}
`
	options := Options{Unoptimized: true, InlineLimit: defaultInlineLimit, ReadFile: fileReader(map[string]string{"library.bokki": library})}
	module := compileModule(test, source, options)
	if emittedFunctions(module) != "run library.recursive" || len(module.Imports) != 1 {
		test.Fatalf("functions: %s, %d imports", emittedFunctions(module), len(module.Imports))
	}
	found := listing(test, module.Functions[0].Code)
	if strings.Count(found, "call") != 2 || !strings.Contains(found, "call 0") || !strings.Contains(found, "call 2") {
		test.Errorf("run: %s", found)
	}
	for _, limit := range []uint32{0, defaultInlineLimit} {
		options.InlineLimit = limit
		runProgramWith(test, source, options, noteImports, `
assert.strictEqual(exports.run(1), 6 + 101 + 1 + 7 + 1 + 2 + 1000 + 7);
assert.strictEqual(exports.run(3), 8 + 102 + 3 + 7 + 1 + 2 + 1000 + 7);
assert.deepStrictEqual(globalThis.notes, [1, 3]);
`)
	}
}

// A caller with a stack frame keeps its frame around inlined bodies, and a variable of an
// inlined body does not move into the frame because the caller takes the address of a
// variable of the same name.
func TestInlinedIntoFunctionsWithFrames(test *testing.T) {
	source := `
u32 shadow(u32 a) { u32 value = a * 2; return value + 1; }
u32 early(u32 a) { if (a > 5) { return 5; } return a; }
void store(u32* target, u32 a) { *target = a; }
export u32 framed(u32 a) {
    u32 value = a;
    u32* pointer = &value;
    *pointer += shadow(a);
    if (a == 9) { return shadow(value); }
    store(pointer, early(value) + value);
    return value;
}
export u32 frameAddress() { u8[16] buffer; return cast(u32, cast(u8*, buffer)); }
`
	found := listingsOf(test, source, inlineOptions)
	if len(found) != 2 || strings.Contains(found["framed"], "call") || strings.Count(found["framed"], "global.set") != 3 {
		test.Fatalf("listings: %v", found)
	}
	runProgramWith(test, source, inlineOptions, "", `
const before = exports.frameAddress();
assert.strictEqual(exports.framed(1), 8);
assert.strictEqual(exports.framed(9), 57);
assert.strictEqual(exports.framed(7), 27);
assert.strictEqual(exports.frameAddress(), before, 'every path gives the frame back');
`)
}

// Helpers that call each other twice would double the code with every level. A body is not
// inlined once everything inlined into it is estimated above sixteen times the limit.
func TestInliningDoesNotMultiplyTheCode(test *testing.T) {
	build := func(levels int) string {
		var source strings.Builder
		source.WriteString("u32 level0(u32 a) { return a + 1; }\n")
		for level := 1; level <= levels; level++ {
			text, below := unsignedText(uint64(level)), unsignedText(uint64(level-1))
			source.WriteString("u32 level" + text + "(u32 a) { return level" + below + "(a) + level" + below + "(a + 1); }\n")
		}
		source.WriteString("export u32 top(u32 a) { return level" + unsignedText(uint64(levels)) + "(a); }\n")
		return source.String()
	}
	module := compileModule(test, build(60), inlineOptions)
	size := 0
	for index := range module.Functions {
		size += len(module.Functions[index].Code)
	}
	if size > 60*2*defaultInlineLimit*inlineGrowthFactor || len(module.Functions) > 20 {
		test.Fatalf("%d functions with %d bytes of code", len(module.Functions), size)
	}
	runProgramWith(test, build(12), inlineOptions, "", `
const level = (number, a) => number === 0 ? a + 1 : level(number - 1, a) + level(number - 1, a + 1);
assert.strictEqual(exports.top(5), level(12, 5));
`)
}

const inlineCorpusLibrary = `
import environment "env" { void print(u8[] text); f64 now(); }
struct Vec2 { f32 x; f32 y; }
export struct Vec3 { f32 x; f32 y; f32 z; }
u32 counter = 7;
export Vec3 add(Vec3 a, Vec3 b) { return Vec3.make(a.x + b.x, a.y + b.y, a.z + b.z); }
export Vec3 scale(Vec3 a, f32 k) { return Vec3.make(a.x * k, a.y * k, a.z * k); }
export f32 dot(Vec3 a, Vec3 b) { return a.x * b.x + a.y * b.y + a.z * b.z; }
export f32 length(Vec3 a) { return f32.sqrt(dot(a, a)); }
export Vec3 normalize(Vec3 a) { f32 norm = length(a); if (norm == 0.0) { return a; } return scale(a, 1.0 / norm); }
export u32 next() { counter += 1; return counter; }
export u32 clamp(u32 a, u32 low, u32 high) { if (a < low) { return low; } if (a > high) { return high; } return a; }
export void say() { environment.print("library"); }
export f64 later(f64 seconds) { return environment.now() + seconds; }
`

const inlineCorpusProgram = `
import library "library.bokki";
import environment "env" { void print(u8[] text); f64 now(); }
struct Vec2 { f32 x; f32 y; }
u32 counter = 3;
u32[8] table = { 1, 2, 3, 4, 5, 6, 7, 8 };
u32 pick(u32 index) { return table[library.clamp(index, 0, 7)]; }
u32 bump() { counter += 1; return counter; }
void swap(u32* a, u32* b) { u32 kept = *a; *a = *b; *b = kept; }
u32 sumTo(u32 n) { u32 total = 0; while (n > 0) { total += pick(n); n -= 1; } return total; }
u32 fibonacci(u32 n) { if (n < 2) { return n; } return fibonacci(n - 1) + fibonacci(n - 2); }
Vec2 turn(Vec2 a) { return Vec2.make(0.0 - a.y, a.x); }
export f32 reflect(f32 x, f32 y, f32 z) {
    library.Vec3 a = library.normalize(library.Vec3.make(x, y, z));
    library.Vec3 b = library.add(a, library.scale(a, 2.0));
    return library.dot(a, b) + library.length(b);
}
export u32 mixed(u32 a, u32 b) {
    swap(&a, &b);
    u32 total = pick(a) * 100 + pick(b) + bump() + library.next() + sumTo(a) + fibonacci(library.clamp(b, 0, 10));
    if (pick(a) > 4 && bump() > 0 || pick(b) == 1) { total += 1000000; }
    return total;
}
export Vec2 turned(Vec2 a, u32 turns) { while (turns > 0) { a = turn(a); turns -= 1; } return a; }
export f64 speak() { library.say(); environment.print("main"); return library.later(1.5); }
`

const inlineCorpusImports = `(globalThis.printed = 0, { env: { print: (address, length) => { globalThis.printed += length; }, now: () => 1000 } })`

const inlineCorpusScript = `
const results = [];
for (const [x, y, z] of [[1, 2, 3], [0, 0, 0], [-4, 0.5, 9]]) results.push(exports.reflect(x, y, z));
for (let a = 0; a < 10; a++) for (let b = 0; b < 12; b += 3) results.push(exports.mixed(a, b));
for (let turns = 0; turns < 5; turns++) results.push(exports.turned(1.5, -2, turns));
results.push(exports.speak(), globalThis.printed);
console.log(JSON.stringify(results));
`

// The same programs behave the same with every inline limit. Every program that runProgram
// and runProgramWith execute in the other tests of this package is compared in the same way.
func TestInliningNeverChangesBehavior(test *testing.T) {
	test.Parallel()
	files := fileReader(map[string]string{"library.bokki": inlineCorpusLibrary})
	var wanted string
	for _, limit := range []uint32{0, 1, 8, 16, 32, defaultInlineLimit, 200, 100000} {
		options := Options{Unoptimized: true, InlineLimit: limit, ReadFile: files, MemoryPages: testMemoryPages}
		output := runProgramWith(test, inlineCorpusProgram, options, inlineCorpusImports, inlineCorpusScript)
		if limit == 0 {
			wanted = output
		}
		if output != wanted || !strings.Contains(output, ",") {
			test.Errorf("limit %d prints\n%s\nwanted\n%s", limit, output, wanted)
		}
	}
	module := compileModule(test, inlineCorpusProgram, Options{Unoptimized: true, InlineLimit: defaultInlineLimit, ReadFile: files})
	if emittedFunctions(module) != "sumTo fibonacci reflect mixed turned speak" {
		test.Errorf("functions: %s", emittedFunctions(module))
	}
}

// Every program of the corpus of the other tests compiles to a valid module with every limit.
func TestCorpusCompilesWithEveryInlineLimit(test *testing.T) {
	files := fileReader(map[string]string{"library.bokki": determinismLibrary})
	for _, program := range []string{everythingProgram, designCompleteExample, designValueStructure, designHostImport, designParticle, designDotProduct, determinismProgram} {
		for _, limit := range []uint32{1, 16, defaultInlineLimit, 100000} {
			compileModule(test, program, Options{Unoptimized: true, InlineLimit: limit, ReadFile: files})
		}
	}
}

// The inline stages keep the output independent of the number of workers.
func TestInliningIsDeterministicForAnyWorkerCount(test *testing.T) {
	var source strings.Builder
	source.WriteString(inlineCorpusProgram)
	for number := 0; number < 400; number++ {
		text := unsignedText(uint64(number))
		source.WriteString("u32 helper" + text + "(u32 a) { if (a == " + text + ") { return bump(); } return pick(a) + " + text + "; }\n")
		source.WriteString("export u32 generated" + text + "(u32 a) { u8[] text = \"text " + text + "\"; ")
		if number%3 == 0 {
			source.WriteString("u32[2] pair; pair[0] = a; a = pair[0]; ")
		}
		if number > 0 {
			source.WriteString("a += generated" + unsignedText(uint64(number-1)) + "(a) + sumTo(a); ")
		}
		source.WriteString("return helper" + text + "(a) + helper" + unsignedText(uint64(number/2)) + "(a + 1) + text.length + library.clamp(a, 1, 9); }\n")
	}
	files := fileReader(map[string]string{"library.bokki": inlineCorpusLibrary})
	for _, unoptimized := range []bool{true, false} {
		var first []byte
		for _, pool := range testPools() {
			for repetition := 0; repetition < 3; repetition++ {
				module := compileModule(test, source.String(), Options{Pool: pool, ReadFile: files, InlineLimit: defaultInlineLimit, Unoptimized: unoptimized})
				encoded := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
				if first == nil {
					first = encoded
					if unoptimized && len(module.Functions) != 406 {
						test.Fatalf("%d functions: the helpers were not inlined", len(module.Functions))
					}
				}
				if !bytes.Equal(first, encoded) {
					test.Fatal("the output depends on the number of workers")
				}
			}
		}
		without := wasm.Encode(compileModule(test, source.String(), Options{ReadFile: files, Unoptimized: unoptimized}), wasm.EncodeOptions{Names: true}, nil)
		if bytes.Equal(first, without) {
			test.Fatal("nothing was inlined")
		}
	}
}

// Damaged programs that still compile give a valid module with inlining too, and no damage
// makes the inline stages panic or report anything the plain compilation does not.
func TestInliningSurvivesMutations(test *testing.T) {
	files := fileReader(map[string]string{"library.bokki": inlineCorpusLibrary})
	source := []byte(inlineCorpusProgram)
	tokens := Tokenize(source, testFileName, &diagnostic.List{})
	var mutants [][]byte
	splice := func(start uint32, end uint32, replacement string) {
		mutant := append([]byte(nil), source[:start]...)
		mutant = append(mutant, ' ')
		mutant = append(mutant, replacement...)
		mutant = append(mutant, ' ')
		mutants = append(mutants, append(mutant, source[end:]...))
	}
	replacements := []string{"u32", "f32", "void", "Vec2", "0", "1.5", "a", "b", "pick", "bump", "swap", "turn", "fibonacci", "sumTo", "library", "return", "while", "if", "&", "*", "(", ")", "{", "}", ";", "export"}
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
		for _, replacement := range replacements {
			splice(token.Offset, token.Offset+token.Length, replacement)
		}
	}
	var failures, compiled atomic.Int32
	parallel.NewPool(8).Each(len(mutants), func(index int) {
		if failures.Load() >= 5 {
			return
		}
		mutant := mutants[index]
		defer func() {
			if failure := recover(); failure != nil {
				failures.Add(1)
				test.Errorf("panic %v for source:\n%s", failure, mutant)
			}
		}()
		plain, plainFound := Compile(mutant, Options{ReadFile: files})
		for _, limit := range []uint32{8, defaultInlineLimit, 100000} {
			module, found := Compile(mutant, Options{ReadFile: files, InlineLimit: limit})
			if (module == nil) != (plain == nil) || describeDiagnostics(found) != describeDiagnostics(plainFound) {
				failures.Add(1)
				test.Errorf("limit %d changes the diagnostics:%s\nwithout:%s\nsource:\n%s", limit, describeDiagnostics(found), describeDiagnostics(plainFound), mutant)
				return
			}
			if module == nil {
				return
			}
			if findings := wasm.Validate(module, "test.wasm", nil); len(findings) != 0 {
				failures.Add(1)
				test.Errorf("limit %d gives an invalid module:%s\nsource:\n%s", limit, describeDiagnostics(findings), mutant)
				return
			}
		}
		compiled.Add(1)
	})
	test.Logf("%d damaged programs, %d of them still compile", len(mutants), compiled.Load())
	if compiled.Load() < 100 {
		test.Error("too few damaged programs compile, so inlining was hardly checked")
	}
}

// The 16 bytes at address 0 stay empty: a stack that is exactly full ends at address 16, so
// the address of a local variable is never null, and one more frame traps.
func TestStackNeverReachesTheGuard(test *testing.T) {
	source := `
export u32 deep(u32 level) {
    u8[32] buffer;
    u8* address = buffer;
    buffer[0] = 1;
    if (address == null) { return 0; }
    if (level == 0) { return cast(u32, address); }
    return deep(level - 1);
}
export u32 odd(u32 level) {
    u8[40] buffer;
    buffer[39] = 1;
    if (level == 0) { return cast(u32, cast(u8*, buffer)); }
    return odd(level - 1);
}
`
	for _, layout := range []struct {
		stackSize uint32
		script    string
	}{
		{96, `
assert.strictEqual(exports.deep(0), 48);
assert.strictEqual(exports.deep(1), 16, 'the stack is exactly full');
assert.throws(() => exports.deep(2), WebAssembly.RuntimeError);
`},
		{96, `
assert.strictEqual(exports.odd(0), 16, "a frame of 64 bytes fills the stack");
assert.throws(() => exports.odd(1), WebAssembly.RuntimeError);
`},
		{112, `
assert.strictEqual(exports.deep(0), 80);
assert.strictEqual(exports.deep(2), 16, 'the stack is exactly full');
assert.throws(() => exports.deep(3), WebAssembly.RuntimeError);
`},
		{0, `
assert.strictEqual(exports.deep(0), 65536 - 16 - 32);
assert.strictEqual(exports.deep(2045), 48);
assert.strictEqual(exports.deep(2046), 16, 'the stack is exactly full');
assert.throws(() => exports.deep(2047), WebAssembly.RuntimeError);
`},
	} {
		runProgramWith(test, source, Options{StackSize: layout.stackSize}, "", layout.script)
	}
}

// Inlining does not look at the types of the values: a vector parameter, a vector local that
// starts as zero in every turn of a loop, and a parameter whose lane is assigned work like the others.
func TestInlinedVectorHelpers(test *testing.T) {
	source := `
f32x4 blend(f32x4 a, f32x4 b) { f32x4 sum; sum = sum + a + b; if (sum[0] > 100.0) { return a; } return sum * b; }
f32x4 setFirst(f32x4 a, f32 value) { a[0] = value; return a; }
f32x4 twice(f32x4 a) { return a + a; }
export void run(f32x4* in, f32x4* out) {
    f32x4 v = *in;
    u32 index = 0;
    while (index < 2) { out[index] = blend(v, v); index += 1; }
    out[2] = setFirst(v, 9.0);
    out[3] = v;
    out[4] = twice(twice(v));
}
`
	module := compileModule(test, source, inlineOptions)
	if emittedFunctions(module) != "run" || strings.Contains(listing(test, module.Functions[0].Code), "call") {
		test.Fatalf("functions: %s", emittedFunctions(module))
	}
	runProgramWith(test, source, Options{MemoryPages: testMemoryPages}, "", `
const lanes = (address) => Array.from(new Float32Array(exports.memory.buffer, address, 4));
const IN = 131072, OUT = 131200;
new Float32Array(exports.memory.buffer, IN, 4).set([1, 2, 3, 4]);
exports.run(IN, OUT);
assert.deepStrictEqual(lanes(OUT), [2, 8, 18, 32]);
assert.deepStrictEqual(lanes(OUT + 16), [2, 8, 18, 32], 'the local of the inlined body is zero again in the second turn');
assert.deepStrictEqual(lanes(OUT + 32), [9, 2, 3, 4]);
assert.deepStrictEqual(lanes(OUT + 48), [1, 2, 3, 4], 'the argument is not changed by the assignment to the parameter');
assert.deepStrictEqual(lanes(OUT + 64), [4, 8, 12, 16]);
`)
}

// A long chain of helpers is inlined in pieces: bodies are nested at most inlineDepthLimit deep.
func TestInliningNestsToALimitedDepth(test *testing.T) {
	var source strings.Builder
	source.WriteString("u32 link0(u32 a) { return a + 1; }\n")
	for link := 1; link <= 100; link++ {
		source.WriteString("u32 link" + unsignedText(uint64(link)) + "(u32 a) { return link" + unsignedText(uint64(link-1)) + "(a) + 1; }\n")
	}
	source.WriteString("export u32 top(u32 a) { return link100(a); }\n")
	options := Options{Unoptimized: true, InlineLimit: 100000}
	module := compileModule(test, source.String(), options)
	if emittedFunctions(module) != "link33 link67 top" {
		test.Fatalf("functions: %s", emittedFunctions(module))
	}
	runProgramWith(test, source.String(), options, "", `assert.strictEqual(exports.top(5), 106);`)
}

// With the size optimizations a function is inlined only where that makes the module smaller.
func TestInliningChoosesTheSmallerOutput(test *testing.T) {
	const large = `{ return (a * 31 + 7) ^ (a >> 3) ^ (a * a + 12345) ^ (a << 5) ^ (a * 77 + 1); }`
	const source = `
u32 calledOnce(u32 a) ` + large + `
u32 calledTwice(u32 a) ` + large + `
u32 seven() { return 7; }
u32 reachedThroughWrapper(u32 a) ` + large + `
u32 hidden = 3;
u32 wrapper() { return reachedThroughWrapper(hidden); }
export u32 exportedSmall(u32 a) { return a + 1; }
export u32 run(u32 a) {
    return calledOnce(a) + calledTwice(a) + calledTwice(a + 1) + seven() + seven() + seven()
        + wrapper() + wrapper() + wrapper() + exportedSmall(a) + exportedSmall(a);
}
`
	module := compileModule(test, source, Options{InlineLimit: defaultInlineLimit})
	if names := emittedFunctions(module); names != "calledTwice reachedThroughWrapper exportedSmall run" {
		test.Fatalf("functions: %s", names)
	}
	found := listingsOf(test, source, Options{InlineLimit: defaultInlineLimit})
	if calls := strings.Count(found["run"], "call "); calls != 5 {
		test.Fatalf("run has %d calls: %s", calls, found["run"])
	}
	for _, limit := range []uint32{0, defaultInlineLimit} {
		for _, unoptimized := range []bool{false, true} {
			options := Options{InlineLimit: limit, Unoptimized: unoptimized}
			smaller := len(compileBytes(test, source, Options{InlineLimit: defaultInlineLimit}))
			if size := len(compileBytes(test, source, options)); size < smaller {
				test.Errorf("inline limit %d, Unoptimized %v: %d bytes, less than the %d of the default", limit, unoptimized, size, smaller)
			}
		}
	}
	runProgramWith(test, source, Options{}, "", `
const large = (a) => (((Math.imul(a, 31) + 7) ^ (a >>> 3) ^ (Math.imul(a, a) + 12345) ^ (a << 5) ^ (Math.imul(a, 77) + 1)) >>> 0);
for (const a of [0, 1, 5, 1000, 0xFFFFFFFF]) {
  const wanted = (large(a) + large(a) + large((a + 1) >>> 0) + 21 + 3 * large(3) + 2 * (a + 1)) >>> 0;
  assert.strictEqual(exports.run(a) >>> 0, wanted);
}`)
}

// Keep the outer argument runs live while the next argument expands a
// call. The forwarded pair consumes two slots in the flattened signature.
func TestInlineNestedArgumentScopes(t *testing.T) {
	const source = `
struct Pair { u32 x; f64 y; }
f64 shift(f64 x) { f64 z=x+1.0; return z; }
f64 mix(Pair p, u32 x, f64 z) {
    if (x == 0) { return z; }
    return cast(f64,p.x+x) + p.y*z;
}
export f64 nested(Pair p, u32 x, f64 z) {
    f64 a = mix(p,x+1,shift(z));
    f64 b = mix(p,x,shift(a));
    return a + b + shift(z);
}
`
	code := listingsOf(t, source, inlineOptions)
	if len(code) != 1 || strings.Contains(code["nested"], "call") {
		t.Fatalf("expected inlined calls: %v", code)
	}
	runProgramWith(t, source, inlineOptions, "", `
for (const x of [0,1,7,0xffffffff]) {
  const a = x===0xffffffff ? 4 : ((6+x)>>>0)+8;
  const b = x===0 ? a+1 : ((5+x)>>>0)+2*(a+1);
  assert.strictEqual(exports.nested(5,2,x,3),a+b+4);
}
`)
}

func TestInlineScratchLifetime(t *testing.T) {
	var g generator
	for i := 0; i < 3; i++ {
		run := localRun{types: []wasm.ValueType{wasm.I32}}
		g.releaseInlineBody(&inlinedBody{names: map[string]int32{"p": 0}, runs: []localRun{run}, results: run, hasBlock: true}, 1)
	}
	g.resetFunction()
	count := 0
	for b := g.spareInline; b != nil; b = b.next {
		count++
		if count > 2 || len(b.names) != 0 || b.hasBlock || b.results.types != nil || len(b.runs) != 0 || b.runs[:1][0].types != nil {
			t.Fatal("retained an active scope or an argument type")
		}
	}
	if count != 2 {
		t.Fatal("missing scratch for nested calls")
	}
	g = generator{}
	g.releaseInlineBody(&inlinedBody{}, 1000)
	g.releaseInlineBody(&inlinedBody{runs: make([]localRun, 1000)}, 1)
	if g.spareInline != nil {
		t.Fatal("retained oversized scope")
	}
}
