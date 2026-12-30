package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

// The shape of the generated code: what the design promises about it is checked on listings.
func TestGeneratedCodeShape(test *testing.T) {
	source := `
struct Vec2 { f32 x; f32 y; }
struct Particle { f64 position; f32 mass; u8 kind; }
const u32 LIMIT = 10;
u32 counter;
export u32 folded() { return (LIMIT * 4 + size(Particle)) / 2 - 1; }
export f64 foldedReal() { return 1.5 * 4.0 - cast(f64, LIMIT); }
export i32 foldedCompare() { return (3 < 4) && (LIMIT == 10); }
export f32 fieldOffset(Particle* p) { return p.mass; }
export u32 constantIndex(u32* values) { return values[3]; }
export u32 variableIndex(u32* values, u32 index) { return values[index + 2]; }
export u32 scaled(Particle* items, u32 index) { return items[index].kind; }
export void storeField(Particle* p, u32 kind) { p.kind = kind; }
export void compound(u32* values, u32 index) { values[index] += 1; }
export u32 sum(u32 limit) {
    u32 total = 0;
    u32 index = 0;
    while (index < limit) { total += index; index += 1; }
    return total;
}
export Vec2 add(Vec2 a, Vec2 b) { return Vec2.make(a.x + b.x, a.y + b.y); }
export f32 local(f32 x) { Vec2 v = Vec2.make(x, x); v.y = 2.0; return v.x + v.y; }
export void storeVec(Vec2* p, Vec2 v) { *p = v; }
export u32 frame() { u32[2] pair; pair[1] = 5; return pair[1]; }
export i32 literalLeft(i32 x) { return 1 - x; }
export f32 negateReal(f32 x) { return -x; }
export i32 notCompare(i32 a, i32 b) { if (!(a < b)) { return 1; } return 0; }
export i32 notCompareReal(f32 a, f32 b) { if (!(a < b)) { return 1; } return 0; }
export i32 zeroTest(u32 a) { if (a != 0) { return 1; } if (a == 0) { return 2; } return 0; }
export u32 bytes(u8[] text) { return text[1] + text.length; }
export u32 tick() { counter += 1; return counter; }
export u8[] hello() { return "hi"; }
`
	module := compileModule(test, source, Options{})
	listings := make(map[string]string)
	for index := range module.Functions {
		listings[module.Functions[index].Identifier] = listing(test, module.Functions[index].Code)
	}
	for name, wanted := range map[string]string{
		"folded":         "i32.const 27",
		"foldedReal":     "i32.const -4; f64.convert_i32_s",
		"foldedCompare":  "i32.const 1",
		"fieldOffset":    "local.get 0; f32.load offset=8",
		"constantIndex":  "local.get 0; i32.const 12; i32.add; i32.load",
		"variableIndex":  "local.get 1; i32.const 2; i32.add; i32.const 2; i32.shl; local.get 0; i32.add; i32.load",
		"scaled":         "local.get 1; i32.const 4; i32.shl; local.get 0; i32.add; i32.load8_u offset=12",
		"storeField":     "local.get 0; local.get 1; i32.store8 offset=12",
		"compound":       "local.get 1; i32.const 2; i32.shl; local.get 0; i32.add; local.tee 2; local.get 2; i32.load; i32.const 1; i32.add; i32.store",
		"sum":            "loop; local.get 2; local.get 0; i32.lt_u; if; local.get 1; local.get 2; i32.add; local.set 1; local.get 2; i32.const 1; i32.add; local.set 2; br 1; end; end; local.get 1",
		"add":            "local.get 0; local.get 2; f32.add; local.get 1; local.get 3; f32.add",
		"local":          "local.get 0; local.get 0; local.set 2; local.set 1; f32.const 2; local.set 2; local.get 1; local.get 2; f32.add",
		"storeVec":       "local.get 0; local.get 1; f32.store; local.get 0; local.get 2; f32.store offset=4",
		"frame":          "global.get 1; i32.const 32; i32.sub; local.tee 0; global.get 1; i32.gt_u; if; unreachable; end; local.get 0; global.set 1; local.get 0; i64.const 0; i64.store; local.get 0; i32.const 5; i32.store offset=4; local.get 0; i32.load offset=4; local.get 0; i32.const 32; i32.add; global.set 1",
		"literalLeft":    "i32.const 1; local.get 0; i32.sub",
		"negateReal":     "local.get 0; f32.neg",
		"notCompare":     "local.get 0; local.get 1; i32.ge_s; if; i32.const 1; return; end; i32.const 0",
		"notCompareReal": "local.get 0; local.get 1; f32.lt; i32.eqz; if; i32.const 1; return; end; i32.const 0",
		"zeroTest":       "local.get 0; if; i32.const 1; return; end; local.get 0; i32.eqz; if; i32.const 2; return; end; i32.const 0",
		"bytes":          "local.get 0; i32.const 1; i32.add; i32.load8_u; local.get 1; i32.add",
		"tick":           "global.get 0; i32.const 1; i32.add; global.set 0; global.get 0",
		"hello":          "i32.const 65536; i32.const 2",
	} {
		if listings[name] != wanted {
			test.Errorf("%s:\n  found  %s\n  wanted %s", name, listings[name], wanted)
		}
	}
	// Only the function with a frame touches the stack pointer, which is the last global.
	for name, listed := range listings {
		if name != "frame" && strings.Contains(listed, "global.get 1") {
			test.Errorf("%s uses the stack pointer without a frame: %s", name, listed)
		}
	}
	if len(module.Globals) != 2 || module.Globals[1].Identifier != stackPointerName {
		test.Errorf("globals: %+v", module.Globals)
	}
	if len(module.Data) != 1 || string(module.Data[0].Bytes) != "hi" {
		test.Errorf("data: %+v", module.Data)
	}
}

// A module that needs no frame has no stack pointer, and one without static data no data segment.
func TestNothingUnusedIsEmitted(test *testing.T) {
	module := compileModule(test, "u32[100] zeros;\nexport u32 first(u32 index) { return zeros[index]; }\n", Options{})
	if len(module.Globals) != 0 || len(module.Data) != 0 || len(module.Imports) != 0 || len(module.Types) != 1 {
		test.Fatalf("globals %d, data segments %d, imports %d, types %d", len(module.Globals), len(module.Data), len(module.Imports), len(module.Types))
	}
	module = compileModule(test, "u32[100] zeros = { 0, 0, 7, 0 };\nexport u32 first(u32 index) { return zeros[index]; }\n", Options{})
	if len(module.Data) != 1 || !bytes.Equal(module.Data[0].Bytes, []byte{7}) {
		test.Fatalf("the zeros around the initial values are stored: %+v", module.Data)
	}
	module = compileModule(test, "export u32 same(u32 a) { return a; }\nexport i32 other(i32 a) { return a; }\nexport u32 third(u32* a) { return *a; }\n", Options{})
	if len(module.Types) != 1 {
		test.Fatalf("equal function types are stored %d times", len(module.Types))
	}
}

const determinismProgram = `
import library "library.bokki";
import environment "env" { void print(u8[] text); f64 now(); }
struct Vec2 { f32 x; f32 y; }
struct Table { u32 count; u16[8] items; }
const u32 LIMIT = 12;
u32 counter = 3;
Table table;
u8[] title = "determinism";
u32[4] numbers = { 1, 2, 3, 4 };
export u32 first(u32 a) { u32[4] local; local[a % 4] = a; return local[0] + helper(a) + library.twice(a); }
export Vec2 second(Vec2 a) { Vec2 b = a; Vec2* p = &b; p.x += 1.0; return *p; }
export void third() { environment.print("third"); environment.print(title); table.items[2] = 5; }
export f64 fourth() { return environment.now() + cast(f64, numbers[2]); }
export u32 fifth(u32 n) { if (n == 0) { return 0; } return fifth(n - 1) + counter; }
u32 helper(u32 a) { u32 total = 0; while (a > 0) { total += a; a -= 1; } return total + LIMIT; }
u32 unused(u32 a) { return a; }
`

const determinismLibrary = `
export u32 twice(u32 a) { return double(a); }
u32 double(u32 a) { u8[] text = "library"; return a * 2 + text.length; }
export u32 dead() { u8[] text = "never emitted"; return text.length; }
`

// The output does not depend on the number of workers: bytes and diagnostics are identical
// without a pool, with one worker and with eight.
func TestDeterministicForAnyWorkerCount(test *testing.T) {
	var functions strings.Builder
	functions.WriteString(determinismProgram)
	for number := 0; number < 300; number++ {
		text := unsignedText(uint64(number))
		functions.WriteString("export u32 generated" + text + "(u32 a) { u8[] text = \"text " + text + "\"; u32[2] pair; pair[0] = a + " + text + "; return pair[0] + text.length + helper(a); }\n")
	}
	files := fileReader(map[string]string{"library.bokki": determinismLibrary})
	var first []byte
	for _, pool := range testPools() {
		for repetition := 0; repetition < 3; repetition++ {
			module := compileModule(test, functions.String(), Options{Pool: pool, ReadFile: files})
			encoded := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
			if first == nil {
				first = encoded
			}
			if !bytes.Equal(first, encoded) {
				test.Fatal("the output depends on the number of workers")
			}
		}
	}
	if !bytes.Contains(first, []byte("text 299")) || bytes.Contains(first, []byte("never emitted")) {
		test.Fatal("the strings of the emitted functions, and only those, are in the module")
	}

	var broken strings.Builder
	for number := 0; number < 200; number++ {
		text := unsignedText(uint64(number))
		broken.WriteString("u32 broken" + text + "(i32 a) { u32 b = a; return missing" + text + " + 1.5; }\n")
	}
	var wanted string
	for _, pool := range testPools() {
		module, found := Compile([]byte(broken.String()), Options{Pool: pool})
		if module != nil || len(found) != 600 {
			test.Fatalf("%d diagnostics", len(found))
		}
		described := describeDiagnostics(found)
		if wanted == "" {
			wanted = described
		}
		if described != wanted {
			test.Fatal("the diagnostics depend on the number of workers")
		}
		for index := 1; index < len(found); index++ {
			if found[index].Offset < found[index-1].Offset {
				test.Fatal("the diagnostics are not in source order")
			}
		}
	}
}

// What the inline stage needs: a function can be generated again with the same result, and
// the size of its body, whether it loops and whether it is recursive are recorded.
func TestInlineInformation(test *testing.T) {
	source := `
export u32 small(u32 a) { return a + 1; }
export u32 looping(u32 a) { while (a > 10) { a -= 1; } return a; }
export u32 direct(u32 a) { if (a == 0) { return 0; } return direct(a - 1); }
export u32 even(u32 a) { if (a == 0) { return 1; } return odd(a - 1); }
u32 odd(u32 a) { if (a == 0) { return 0; } return even(a - 1); }
export u32 caller(u32 a) { u32[2] pair; pair[0] = small(a); return even(pair[0]) + looping(a); }
`
	program, diagnostics := Load([]byte(source), Options{})
	compilation := declareProgram(program, diagnostics, Options{})
	type facts struct {
		isRecursive      bool
		containsWhile    bool
		usesStackPointer bool
		calleeCount      int
	}
	wanted := map[string]facts{
		"small":   {false, false, false, 0},
		"looping": {false, true, false, 0},
		"direct":  {true, false, false, 1},
		"even":    {true, false, false, 1},
		"odd":     {true, false, false, 1},
		"caller":  {false, false, true, 3},
	}
	for index, information := range compilation.functions {
		generated := compilation.generateFunction(index)
		again := compilation.generateFunction(index)
		if !bytes.Equal(generated.code, again.code) || len(generated.locals) != len(again.locals) || len(generated.found) != 0 {
			test.Fatalf("%s is not generated the same way twice", information.name)
		}
		found := facts{information.isRecursive, generated.containsWhile, generated.usesStackPointer, len(information.callees)}
		if found != wanted[information.name] {
			test.Errorf("%s: %+v, wanted %+v", information.name, found, wanted[information.name])
		}
		if generated.bodySize != len(generated.code) || generated.bodySize == 0 {
			test.Errorf("%s: body size %d for %d bytes", information.name, generated.bodySize, len(generated.code))
		}
		if !information.isLive {
			test.Errorf("%s is not live", information.name)
		}
	}
}

// The lookup used by the type checker and builtins must agree with every entry
// in the type table, including the boundary before user-defined names.
func TestPredefinedTypeLookup(t *testing.T) {
	want := make(map[string]typeKind)
	for k := kindVoid; k < kindStructure; k++ {
		want[kindTable[k].name] = k
	}
	check := func(name string) {
		t.Helper()
		if got := kindByName([]byte(name)); got != want[name] {
			t.Fatalf("kindByName(%q) = %d, want %d", name, got, want[name])
		}
	}
	check("")
	for _, info := range kindTable {
		check(info.name)
		check(info.name + "x")
		for i := range info.name {
			check(info.name[:i])
			check(info.name[:i] + "_" + info.name[i+1:])
		}
	}
}

// The vector types are 16 bytes that are one v128, wherever a type may stand.
func TestVectorTypesAreKnown(test *testing.T) {
	for _, name := range []string{"v128", "i8x16", "u8x16", "i16x8", "u16x8", "i32x4", "u32x4", "f32x4", "i64x2", "u64x2", "f64x2"} {
		kind := kindByName([]byte(name))
		vector := plainType(kind)
		if !vector.isVector() || kindTable[kind].size != 16 || kindTable[kind].wasmType != wasm.V128 {
			test.Errorf("%s is not described as a vector of 16 bytes", name)
		}
		storage := scalarLeaves[kind].storage
		if storageTable[storage].load != wasm.OpV128Load || storageTable[storage].store != wasm.OpV128Store {
			test.Errorf("%s has no load and store instruction", name)
		}
		if !isReservedName([]byte(name)) {
			test.Errorf("%s is not a reserved name", name)
		}
		for _, source := range []string{
			name + " global;",
			"void f(" + name + " parameter) { }",
			name + " f(" + name + " parameter) { return parameter; }",
			"struct S { " + name + " field; }",
			"void f() { " + name + " local; }",
			"void f(u8* p) { u32 n = size(" + name + "); }",
			"void f(" + name + "* p) { p[1] = *p; }",
		} {
			compileModule(test, source+"\nexport void entry() { }\n", Options{})
		}
	}
}
