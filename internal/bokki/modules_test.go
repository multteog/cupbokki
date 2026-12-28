package bokki

import (
	"testing"

	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
)

func fileReader(files map[string]string) func(path string) ([]byte, bool) {
	return func(path string) ([]byte, bool) {
		content, exists := files[path]
		return []byte(content), exists
	}
}

func functionNames(module *wasm.Module) []string {
	var names []string
	for index := range module.Functions {
		names = append(names, module.Functions[index].Identifier)
	}
	return names
}

func exportNames(module *wasm.Module) []string {
	var names []string
	for index := range module.Exports {
		names = append(names, module.Exports[index].Name)
	}
	return names
}

func sameNames(found []string, wanted ...string) bool {
	if len(found) != len(wanted) {
		return false
	}
	for index := range found {
		if found[index] != wanted[index] {
			return false
		}
	}
	return true
}

const geometryModule = `
export const u32 SIZE = 4;
export struct Point { f32 x; f32 y; }
export struct Grid { u32 width; u16[SIZE] cells; }
export u32 created = 0;
export u32[SIZE] history;
u32 hidden = 5;
export Point make(f32 x, f32 y) { created += 1; history[created % SIZE] = created; return Point.make(x, y); }
export f32 lengthSquared(Point p) { return dot(p, p); }
f32 dot(Point a, Point b) { return a.x * b.x + a.y * b.y; }
export u32 unused(u32 a) { return a + hidden; }
export f32 diagonalSum(f32* values, u32 count) {
    f32 sum = 0.0;
    u32 index = 0;
    while (index < count) { sum += values[index * count + index]; index += 1; }
    return sum;
}
export u8[] name() { return "geometry"; }
export u32 answer() { return helper.answer(); }
import helper "nested/helper.bokki";
`

const helperModule = `
import geometry "../geometry.bokki";
export u32 answer() { return 40 + geometry.SIZE / 2; }
export u32 again() { return geometry.answer(); }
export u8[] name() { return "helper"; }
`

// Files are merged into one module: members are reached through the import name, only what is
// reachable from the exports of the entry file is emitted, and only those exports are exported.
func TestModules(test *testing.T) {
	test.Parallel()
	source := `
import geometry "library/geometry.bokki";
import helper "library/nested/helper.bokki";
import shapes "library/geometry.bokki";
geometry.Point last;
geometry.Grid grid;
export f32 measure(f32 x, f32 y) {
    geometry.Point p = geometry.make(x, y);
    last = p;
    geometry.Point* pointer = &last;
    return geometry.lengthSquared(p) + pointer.x;
}
export geometry.Point twice(geometry.Point p) { return shapes.Point.make(p.x * 2.0, p.y * 2.0); }
export u32 counted() { return geometry.created * 100 + geometry.history[1] + geometry.SIZE + size(geometry.Grid) + size(geometry.Point); }
export void reset() { geometry.created = 0; u32* first = &geometry.created; *first += 0; }
export f32 trace(f32* values) { return geometry.diagonalSum(values, geometry.SIZE); }
export u32 cells(u32 index) { grid.cells[index] = 7; grid.width = geometry.SIZE; return grid.cells[index] + grid.width; }
export u8[] names(u32 which) { if (which == 0) { return geometry.name(); } return helper.name(); }
export u32 answer() { return geometry.answer() + helper.again(); }
u32 notUsed() { return geometry.unused(1); }
`
	options := Options{
		Path:        "project/main.bokki",
		MemoryPages: testMemoryPages,
		ReadFile: fileReader(map[string]string{
			"project/library/geometry.bokki":      geometryModule,
			"project/library/nested/helper.bokki": helperModule,
		}),
	}
	module := compileModule(test, source, options)
	if names := functionNames(module); !sameNames(names, "measure", "twice", "counted", "reset", "trace", "cells", "names", "answer",
		"geometry.make", "geometry.lengthSquared", "geometry.dot", "geometry.diagonalSum", "geometry.name", "geometry.answer",
		"helper.answer", "helper.again", "helper.name") {
		test.Fatalf("emitted functions: %v", names)
	}
	if names := exportNames(module); !sameNames(names, "memory", "measure", "twice", "counted", "reset", "trace", "cells", "names", "answer") {
		test.Fatalf("exports: %v", names)
	}
	verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil), "", memoryView+`
assert.strictEqual(exports.measure(3, 4), 28);
assert.deepStrictEqual(exports.twice(1, 2), [2, 4]);
assert.strictEqual(exports.counted(), 100 + 1 + 4 + 12 + 8);
exports.reset();
assert.strictEqual(exports.counted(), 0 + 1 + 4 + 12 + 8);
const base = 150000;
for (let index = 0; index < 16; index++) view().setFloat32(base + index * 4, index, true);
assert.strictEqual(exports.trace(base), 0 + 5 + 10 + 15);
assert.strictEqual(exports.cells(3), 11);
const text = (which) => Buffer.from(exports.memory.buffer, ...exports.names(which)).toString();
assert.deepStrictEqual([text(0), text(1)], ['geometry', 'helper']);
assert.strictEqual(exports.answer(), 84);
`)
}

func TestStandardModules(test *testing.T) {
	test.Parallel()
	standard := map[string]string{
		"heap.bokki": `
u8* next = null;
export u8* allocate(u32 bytes, u32 alignment) {
    if (next == null) { next = memory.heap(); }
    u32 start = (cast(u32, next) + alignment - 1) / alignment * alignment;
    u32 end = start + bytes;
    u32 available = memory.size() * 65536;
    if (end > available) {
        u32 pages = (end - available + 65535) / 65536;
        if (memory.grow(pages) < 0) { return null; }
    }
    next = cast(u8*, end);
    return cast(u8*, start);
}
export void reset() { next = memory.heap(); }
export u32 broken() { return missing; }
`,
		"text.bokki": `
import heap "heap.bokki";
export u8[] repeat(u32 letter, u32 count) {
    u8* buffer = heap.allocate(count, 1);
    if (buffer == null) { return slice(buffer, 0); }
    memory.fill(buffer, letter, count);
    return slice(buffer, count);
}
`,
	}
	options := Options{
		StandardModule: func(name string) ([]byte, bool) {
			content, exists := standard[name]
			return []byte(content), exists
		},
		MemoryLimit: 40,
	}
	source := `
import heap "heap.bokki";
import text "text.bokki";
struct Particle { f64 position; f32 mass; u8 kind; }
u8[] title = "data";
export Particle* create(f32 mass) {
    Particle* p = cast(Particle*, heap.allocate(size(Particle), 16));
    if (p == null) { return null; }
    p.mass = mass;
    return p;
}
export void release() { heap.reset(); }
export u8[] letters(u32 count) { return text.repeat('x', count); }
export u8* heapStart() { return memory.heap(); }
export u32 pages() { return memory.size(); }
export u8[] heading() { return title; }
`
	module := compileModule(test, source, options)
	if names := functionNames(module); !sameNames(names, "create", "release", "letters", "heapStart", "pages", "heading", "heap.allocate", "heap.reset", "text.repeat") {
		test.Fatalf("emitted functions: %v (a function of a standard module that is not used is neither emitted nor checked)", names)
	}
	verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{}, nil), "", memoryView+`
const start = exports.heapStart();
assert.strictEqual(start, 65536 + 16, 'the heap starts after the static data, at a multiple of 16');
const first = exports.create(2.5);
assert.strictEqual(first, start);
assert.strictEqual(view().getFloat32(first + 8, true), 2.5);
const second = exports.create(1);
assert.strictEqual(second, start + 16);
exports.release();
assert.strictEqual(exports.create(1), start);
const [address, length] = exports.letters(200000);
assert.strictEqual(length, 200000);
assert.strictEqual(view().getUint8(address + 199999), 120);
assert.ok(exports.pages() >= 5, 'the allocator grew the memory');
assert.deepStrictEqual(exports.letters(40 * 65536), [0, 0], 'beyond the limit the allocator gives null');
assert.strictEqual(exports.pages(), 5);
`)
}

// Host functions are imported under the module and field name of the block, receive every
// value in order (a slice as two, a structure field by field) and are left out when unused.
func TestHostImports(test *testing.T) {
	test.Parallel()
	source := `
import environment "env" {
    void print(u8[] message);
    f64 now();
    i64 combine(i32 a, u32 b, i64 c, f32 d, f64 e, u8* p, Vec2 v, u8[] s);
    Vec2 corner(u32 index);
    void neverCalled(u32 a);
}
import console "console" {
    void log(u32 value);
    void print(u32 value);
}
struct Vec2 { f32 x; f32 y; }
export void greet() { environment.print("안녕, wasm"); }
export f64 later() { return environment.now() + 1.0; }
export i64 all() { return environment.combine(-1, 0xFFFFFFFF, -3, 1.5, 2.5, cast(u8*, 64), Vec2.make(7.0, 8.0), "xy") + 1; }
export f32 cornerSum(u32 index) { Vec2 c = environment.corner(index); return c.x + c.y + environment.corner(index + 1).y; }
export void logs(u32 value) { console.log(value); console.print(value + 1); }
`
	module := compileModule(test, source, Options{})
	if len(module.Imports) != 6 {
		test.Fatalf("the module imports %d functions, wanted 6: a host function that is never called is left out", len(module.Imports))
	}
	wanted := [][2]string{{"env", "print"}, {"env", "now"}, {"env", "combine"}, {"env", "corner"}, {"console", "log"}, {"console", "print"}}
	for index, pair := range wanted {
		if module.Imports[index].Module != pair[0] || module.Imports[index].Name != pair[1] {
			test.Fatalf("import %d is %s.%s, wanted %s.%s", index, module.Imports[index].Module, module.Imports[index].Name, pair[0], pair[1])
		}
	}
	verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{}, nil), `(() => {
  globalThis.calls = [];
  return {
    env: {
      print: (address, length) => calls.push(['print', address, length]),
      now: () => 41.5,
      combine: (...values) => { calls.push(['combine', ...values]); return 99n; },
      corner: (index) => [index, index * 10],
    },
    console: { log: (value) => calls.push(['log', value]), print: (value) => calls.push(['console.print', value]) },
  };
})()`, `
exports.greet();
const [, address, length] = calls.pop();
assert.strictEqual(Buffer.from(exports.memory.buffer, address, length).toString('utf8'), '안녕, wasm');
assert.strictEqual(exports.later(), 42.5);
assert.strictEqual(exports.all(), 100n);
const combined = calls.pop();
const text = Buffer.from(exports.memory.buffer, combined[9], combined[10]).toString();
assert.deepStrictEqual(combined.slice(0, 9), ['combine', -1, -1, -3n, 1.5, 2.5, 64, 7, 8]);
assert.strictEqual(text, 'xy');
assert.strictEqual(exports.cornerSum(2), 2 + 20 + 30);
exports.logs(5);
assert.deepStrictEqual(calls, [['log', 5], ['console.print', 6]]);
`)
}

// The memory layout and the three options that shape it.
func TestMemoryLayoutOptions(test *testing.T) {
	test.Parallel()
	source := `
u32[4] table = { 1, 2, 3, 4 };
export u8* heap() { return memory.heap(); }
export u32 pages() { return memory.size(); }
export i32 grow(u32 count) { return memory.grow(count); }
export u32 frame() { u8[8] buffer; return cast(u32, cast(u8*, buffer)); }
export u32* tableAddress() { return table; }
export u8[] text() { return "abc"; }
export u32 deep(u32 level) { u8[256] buffer; buffer[0] = 1; if (level == 0) { return 0; } return deep(level - 1) + buffer[0]; }
`
	type layout struct {
		options     Options
		staticBase  uint32
		pages       uint32
		deepestCall string
	}
	for _, wanted := range []layout{
		{Options{}, 65536, 2, "200"},
		{Options{StackSize: 4096}, 4096, 1, "10"},
		{Options{StackSize: 1000}, 1008, 1, "2"},
		{Options{StackSize: 200000, MemoryPages: 10}, 200000, 10, "700"},
		{Options{StackSize: 131072, MemoryLimit: 5}, 131072, 3, "400"},
	} {
		module := compileModule(test, source, wanted.options)
		limits := module.Memories[0].Limits
		if limits.Minimum != wanted.pages || limits.HasMaximum != (wanted.options.MemoryLimit != 0) || limits.Maximum != wanted.options.MemoryLimit {
			test.Fatalf("options %+v give the limits %+v", wanted.options, limits)
		}
		base := unsignedText(uint64(wanted.staticBase))
		limit := "0"
		if wanted.options.MemoryLimit != 0 {
			limit = unsignedText(uint64(wanted.options.MemoryLimit))
		}
		verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{}, nil), "", `
const base = `+base+`;
assert.deepStrictEqual(exports.text(), [base, 3]);
assert.strictEqual(exports.tableAddress(), base + 16, "a global array of 16 bytes or more starts at a multiple of 16");
assert.strictEqual(exports.heap(), base + 32);
assert.strictEqual(exports.pages(), `+unsignedText(uint64(wanted.pages))+`);
assert.strictEqual(exports.frame(), base - 32 - (base % 32 === 0 ? 16 : 0), "a frame is 32 bytes and the stack top is 16 above a multiple of 32");
const deepest = '`+wanted.deepestCall+`';
if (deepest !== '') assert.strictEqual(exports.deep(Number(deepest)), Number(deepest));
assert.throws(() => exports.deep(Math.floor(base / 256) + 1), WebAssembly.RuntimeError, 'a stack that runs out traps');
const limit = `+limit+`;
const before = exports.pages();
if (limit !== 0) {
  assert.strictEqual(exports.grow(limit - before), before);
  assert.strictEqual(exports.grow(1), -1, 'the memory does not grow beyond its limit');
} else {
  assert.strictEqual(exports.grow(1), before);
}
`)
	}
}

func TestNameSection(test *testing.T) {
	test.Parallel()
	module := compileModule(test, `
struct Vec2 { f32 x; f32 y; }
u32 counter;
u8[] title;
export f32 scale(Vec2 vector, f32 factor, u8[] label) {
    f32 result = vector.x * factor;
    Vec2 other = vector;
    u8[] copied = label;
    u32[2] values;
    return result + other.y + cast(f32, copied.length + values[0]);
}
export u32 used() { return counter + title.length; }
`, Options{})
	function := module.Functions[0]
	wanted := []string{"vector.x", "vector.y", "factor", "label.address", "label.length", "frame", "result", "other.x", "other.y", "copied.address", "copied.length"}
	if !sameNames(function.LocalNames, wanted...) {
		test.Fatalf("local names: %q", function.LocalNames)
	}
	if len(function.Locals)+5 != len(function.LocalNames) {
		test.Fatalf("%d locals but %d names", len(function.Locals), len(function.LocalNames))
	}
	globals := []string{module.Globals[0].Identifier, module.Globals[1].Identifier, module.Globals[2].Identifier, module.Globals[3].Identifier}
	if !sameNames(globals, "counter", "title.address", "title.length", "stack_pointer") {
		test.Fatalf("global names: %q", globals)
	}
	verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil), "", `
assert.strictEqual(exports.scale(2, 3, 4, 0, 5), 8 + 3 + 5);
`)
}
