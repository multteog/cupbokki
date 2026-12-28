package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func staticDataSize(module *wasm.Module) int {
	size := 0
	for index := range module.Data {
		size += len(module.Data[index].Bytes)
	}
	return size
}

func globalNames(module *wasm.Module) string {
	var names []string
	for index := range module.Globals {
		names = append(names, module.Globals[index].Identifier)
	}
	return strings.Join(names, " ")
}

// A global that only a function nobody calls names takes no room: no bytes of static data, no
// WebAssembly global, and no address between the other globals.
func TestGlobalsOfDeadFunctionsDisappear(test *testing.T) {
	test.Parallel()
	source := `
u64[4] unusedTable = { 0x1111111111111111, 0x2222222222222222, 0x3333333333333333, 0x4444444444444444 };
u32[2] usedTable = { 7, 9 };
u32 unusedCounter = 5;
u32 usedCounter = 6;
u8[] unusedTitle = "nobody reads this";
u32 unusedPointee = 3;
u64 fromTable(u32 index) { unusedCounter += 1; return unusedTable[index]; }
u32* pointee() { return &unusedPointee; }
u32 titleLength() { return unusedTitle.length; }
export u32 run(u32 index) { usedCounter += 1; return usedTable[index] + usedCounter; }
export u8* heap() { return memory.heap(); }
`
	for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
		module := compileModule(test, source, Options{InlineLimit: inlineLimit})
		if found := staticDataSize(module); found != 5 {
			test.Errorf("inline limit %d: the static data has %d bytes, wanted the 5 of usedTable without its last zeros", inlineLimit, found)
		}
		if found := globalNames(module); found != "usedCounter" {
			test.Errorf("inline limit %d: the module has the globals %q", inlineLimit, found)
		}
	}
	runProgram(test, source, `
assert.strictEqual(exports.heap(), 65536 + 16, 'only usedTable lies in static data');
assert.strictEqual(exports.run(0), 14);
assert.strictEqual(exports.run(1), 17);
`)
}

// A function that is inlined away is not emitted, but its body is: the globals it names stay.
func TestGlobalsOfInlinedFunctionsStay(test *testing.T) {
	test.Parallel()
	source := `
u32[3] table = { 11, 22, 33 };
u32 calls;
u32 lookup(u32 index) { calls += 1; return table[index]; }
u32 twice(u32 index) { return lookup(index) * 2; }
export u32 run(u32 index) { return twice(index) + calls; }
`
	module := compileModule(test, source, inlineOptions)
	if found := emittedFunctions(module); found != "run" {
		test.Fatalf("emitted functions: %s", found)
	}
	if found := staticDataSize(module); found != 9 {
		test.Errorf("the static data has %d bytes, wanted the 9 of table", found)
	}
	if found := globalNames(module); found != "calls" {
		test.Errorf("the module has the globals %q", found)
	}
	runProgram(test, source, `
assert.strictEqual(exports.run(0), 23);
assert.strictEqual(exports.run(2), 68);
`)
}

// Taking the address of a global names it, and puts it in memory.
func TestAddressOfKeepsGlobal(test *testing.T) {
	test.Parallel()
	source := `
struct Pair { u32 first; u32 second; }
u32 unused = 0x55555555;
u32 pointed = 0x12345678;
Pair unusedPair;
Pair pair;
u32* address() { return &pointed; }
export u32 run() { u32* target = address(); *target += 1; return *target; }
export u32* second() { return &pair.second; }
export u8* heap() { return memory.heap(); }
`
	for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
		module := compileModule(test, source, Options{InlineLimit: inlineLimit})
		if found := staticDataSize(module); found != 4 {
			test.Errorf("inline limit %d: the static data has %d bytes, wanted the 4 of pointed", inlineLimit, found)
		}
		if found := globalNames(module); found != "" {
			test.Errorf("inline limit %d: the module has the globals %q", inlineLimit, found)
		}
	}
	runProgram(test, source, `
assert.strictEqual(exports.second(), 65536 + 8, 'pointed, then pair, and nothing else');
assert.strictEqual(exports.heap(), 65536 + 16);
assert.strictEqual(exports.run(), 0x12345679);
assert.strictEqual(exports.run(), 0x1234567A);
`)
}

// The globals of an imported module follow the same rule, whether the importer names them
// through a function of the module or directly.
func TestGlobalsOfImportedModules(test *testing.T) {
	test.Parallel()
	standard := map[string]string{
		"tables.bokki": `
export u64[4] digits = { 0xA1A2A3A4A5A6A7A8, 2, 3, 4 };
export u32[2] primes = { 2, 3 };
export u32 counter = 40;
export u32 other = 50;
export u64 digit(u32 index) { other += 1; return digits[index]; }
export u32 prime(u32 index) { return primes[index]; }
`,
	}
	options := Options{StandardModule: func(name string) ([]byte, bool) {
		content, exists := standard[name]
		return []byte(content), exists
	}}
	source := `
import tables "tables.bokki";
export u32 run(u32 index) { tables.counter += 1; return tables.prime(index) + tables.counter; }
`
	for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
		options.InlineLimit = inlineLimit
		module := compileModule(test, source, options)
		if found := staticDataSize(module); found != 5 {
			test.Errorf("inline limit %d: the static data has %d bytes, wanted the 5 of primes", inlineLimit, found)
		}
		if found := globalNames(module); found != "tables.counter" {
			test.Errorf("inline limit %d: the module has the globals %q", inlineLimit, found)
		}
		output := runProgramWith(test, source, options, "", `
assert.strictEqual(exports.run(0), 43);
assert.strictEqual(exports.run(1), 45);
`)
		if output != "" {
			test.Log(output)
		}
	}
}

// A global nobody names is still checked.
func TestDeadGlobalsAreChecked(test *testing.T) {
	test.Parallel()
	for _, source := range []string{
		`u32[2] table = { 1, 2, 3 }; export u32 run() { return 1; }`,
		`u8 small = 1.5; export u32 run() { return 1; }`,
		`u32 first; u32 second = first; export u32 run() { return 1; }`,
	} {
		module, found := Compile([]byte(source), Options{})
		if module != nil || len(found) == 0 {
			test.Errorf("no error for\n%s", source)
		}
	}
}

func TestGlobalLivenessDoesNotDependOnWorkerCount(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	source.WriteString("u32[4] sharedTable = { 1, 2, 3, 4 };\n")
	for _, number := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"} {
		source.WriteString("u64[3] deadTable" + number + " = { 1" + number + ", 2, 3 };\n")
		source.WriteString("u32[3] liveTable" + number + " = { 5" + number + ", 6, 7 };\n")
		source.WriteString("u32 deadCounter" + number + " = 1;\nu32 liveCounter" + number + " = 2;\nu32 pointed" + number + " = 3;\n")
		source.WriteString("u64 dead" + number + "(u32 index) { deadCounter" + number + " += 1; return deadTable" + number + "[index]; }\n")
		source.WriteString("u32 helper" + number + "(u32 index) { liveCounter" + number + " += 1; return liveTable" + number + "[index] + sharedTable[index]; }\n")
		source.WriteString("export u32 run" + number + "(u32 index) { u32* target = &pointed" + number + "; *target += helper" + number + "(index); return *target + liveCounter" + number + "; }\n")
	}
	for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
		var first []byte
		for _, pool := range testPools() {
			encoded := compileBytes(test, source.String(), Options{InlineLimit: inlineLimit, Pool: pool})
			if first == nil {
				first = encoded
			}
			if !bytes.Equal(first, encoded) {
				test.Fatalf("inline limit %d: the module depends on the number of workers", inlineLimit)
			}
		}
	}
	runProgram(test, source.String(), `
assert.strictEqual(exports.run3(0), 3 + 53 + 1 + 3);
assert.strictEqual(exports.run3(1), 57 + 6 + 2 + 4);
assert.strictEqual(exports.run9(2), 3 + 7 + 3 + 3);
`)
}
