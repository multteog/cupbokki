package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/library"
)

// The complete examples are compiled and
// have to behave as their comments say.

func TestDesignCompleteExampleRuns(test *testing.T) {
	test.Parallel()
	source := designCompleteExample + "\nexport u32 calls() { return callCount; }\n"
	runProgram(test, source, memoryView+`
const range = (first, last) => { view().setUint32(70000, first, true); view().setUint32(70004, last, true); return 70000; };
assert.strictEqual(exports.sumRange(range(1, 10)), 55);
assert.strictEqual(exports.sumRange(range(5, 4)), 0);
assert.strictEqual(exports.sumRange(range(1, 100000)), 1035, 'the loop ends once the total is above LIMIT');
assert.strictEqual(exports.sumRange(range(1000, 1000)), 1000);
assert.strictEqual(exports.calls(), 4);
`)
}

func TestDesignControlFlowRuns(test *testing.T) {
	test.Parallel()
	source := "export u32 firstZero(u8* data, u32 count) {\n    u32 index = 0;\n" + designControlFlow + "\n    return index;\n}\n"
	runProgram(test, source, `
new Uint8Array(exports.memory.buffer).set([3, 2, 1, 0, 5, 0], 70000);
assert.strictEqual(exports.firstZero(70000, 6), 3);
assert.strictEqual(exports.firstZero(70000, 2), 2);
assert.strictEqual(exports.firstZero(70004, 1), 1);
`)
}

// The particle example: the vector field puts mass at 16 and kind at 20, and the size is 32.
func TestDesignParticleRuns(test *testing.T) {
	test.Parallel()
	source := designParticle + "\nexport void run(Particle* p, u32 done, u32 total) { scale(p, done, total); }\nexport u32 bytes() { return size(Particle); }\n" +
		"export u32 massOffset(Particle* p) { return cast(u32, &p.mass) - cast(u32, p); }\nexport u32 kindOffset(Particle* p) { return cast(u32, &p.kind) - cast(u32, p); }\n" +
		"export void move(Particle* p, f32 by) { p.position += f32x4.splat(by); }\n"
	runProgram(test, source, memoryView+`
const base = 70016;
view().setFloat32(base + 16, 8, true);
view().setUint8(base + 20, 254);
view().setUint8(base + 21, 77);
exports.run(base, 1, 4);
assert.strictEqual(view().getFloat32(base + 16, true), 2);
assert.strictEqual(view().getUint8(base + 20), 255);
exports.run(base, 3, 2);
assert.strictEqual(view().getFloat32(base + 16, true), 3);
assert.strictEqual(view().getUint8(base + 20), 0, 'only the low 8 bits are stored');
assert.strictEqual(view().getUint8(base + 21), 77, 'the byte after the field is untouched');
assert.strictEqual(exports.bytes(), 32);
assert.strictEqual(exports.massOffset(), 16);
assert.strictEqual(exports.kindOffset(), 20);
exports.move(base, 1.5);
assert.deepStrictEqual(Array.from(new Float32Array(exports.memory.buffer, base, 4)), [1.5, 1.5, 1.5, 1.5]);
assert.strictEqual(view().getFloat32(base + 16, true), 3, 'the field after the vector is untouched');
`)
}

func TestDesignHeapExampleRuns(test *testing.T) {
	test.Parallel()
	source := designHeap + "\nexport u8* start() { return memory.heap(); }\n"
	module := compileModule(test, source, Options{StandardModule: library.Read})
	verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{}, nil), "", `
const first = exports.makeSamples(4);
assert.strictEqual(first % 16, 0);
assert.ok(first >= exports.start());
assert.strictEqual(exports.makeSamples(100000), first, 'reset gives everything back, and the memory grows');
assert.ok(exports.memory.buffer.byteLength >= first + 400000);
new Float32Array(exports.memory.buffer, first, 100000).fill(1.5);
`)
}

func TestDesignHostImportRuns(test *testing.T) {
	test.Parallel()
	module := compileModule(test, designHostImport, Options{})
	verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{}, nil), `(() => {
  globalThis.printed = [];
  return { env: { print: (...values) => printed.push(values) } };
})()`, `
exports.greet();
assert.strictEqual(printed.length, 1);
assert.strictEqual(printed[0].length, 2, 'the slice arrives as two arguments');
const [address, length] = printed[0];
assert.strictEqual(new TextDecoder().decode(new Uint8Array(exports.memory.buffer, address, length)), '안녕, wasm');
assert.strictEqual(length, 12);
assert.notStrictEqual(new Uint8Array(exports.memory.buffer)[address + length - 1], 0);
`)
}

func TestDesignModulesRun(test *testing.T) {
	test.Parallel()
	options := Options{Path: "main.bokki", MemoryPages: testMemoryPages, ReadFile: fileReader(map[string]string{"library/matrix.bokki": designMatrixModule})}
	module := compileModule(test, designModules, options)
	if names := functionNames(module); !sameNames(names, "trace", "matrix.diagonalSum") {
		test.Fatalf("functions: %v", names)
	}
	if len(module.Imports) != 0 {
		test.Fatal("the host function that is never called is imported")
	}
	if names := exportNames(module); !sameNames(names, "memory", "trace") {
		test.Fatalf("exports: %v", names)
	}
	verify.Module(test, wasm.Encode(module, wasm.EncodeOptions{}, nil), "", `
const values = new Float32Array(exports.memory.buffer, 70000, 16);
values.set([1, 9, 9, 9, 9, 2, 9, 9, 9, 9, 3, 9, 9, 9, 9, 4.5]);
assert.strictEqual(exports.trace(70000), 10.5);
`)
}

func TestDesignValueStructureRuns(test *testing.T) {
	test.Parallel()
	source := designValueStructure + `
export Vec2 addBoth(Vec2 a, Vec2 b) { return add(a, b); }
export f32 crossBoth(Vec2 a, Vec2 b) { return cross(a, b); }
`
	runProgram(test, source, `
assert.deepStrictEqual(exports.addBoth(1, 2, 3, 4.5), [4, 6.5]);
assert.strictEqual(exports.crossBoth(1, 2, 3, 4.5), 1 * 4.5 - 2 * 3);
`)
	listed := functionListing(test, source, "add")
	if strings.Contains(listed, "load") || strings.Contains(listed, "store") || strings.Contains(listed, "global") {
		test.Fatalf("a value structure touches memory: %s", listed)
	}
}

// The rows of "자주 틀리는 표기" that are errors of type, and the correct notation beside each.
func TestDesignWrongNotationsAreTypeErrors(test *testing.T) {
	context := "struct Particle { f32 mass; }\nvoid example(u32 index, i32 offset, f32 total, u32 count, u8* pointer, f32 x) {\n    "
	for _, row := range []struct {
		wrong string
		code  string
		right string
	}{
		{"u32 n = ⟪index + offset⟫;", CodeOperandTypesDiffer, "u32 n = index + cast(u32, offset);"},
		{"f32 mean = ⟪total / count⟫;", CodeOperandTypesDiffer, "f32 mean = total / cast(f32, count);"},
		{"if (⟪count⟫) { }", CodeConditionType, "if (count != 0) { }"},
		{"if (⟪pointer⟫) { }", CodeConditionType, "if (pointer != null) { }"},
		{"x = ⟪f32⟫(count);", CodeAbsentConstruct, "x = cast(f32, count);"},
		{"count = ⟪sizeof⟫(Particle);", CodeAbsentConstruct, "count = size(Particle);"},
	} {
		checkErrorCase(test, errorCase{row.code, context + row.wrong + "\n}\n"}, Options{})
		compileModule(test, context+row.right+"\n}\n", Options{})
	}
}
