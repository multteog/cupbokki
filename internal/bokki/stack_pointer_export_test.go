package bokki

import (
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

const trappingFramesProgram = `
i32 fill(i32 depth, i32 divisor) {
    i32[60] frame;
    frame[depth & 31] = depth;
    if (depth == 0) { return 100 / divisor; }
    return fill(depth - 1, divisor) + frame[depth & 31];
}
export i32 run(i32 depth, i32 divisor) { return fill(depth, divisor); }
`

// A trap ends the calls without their epilogues, so the stack pointer stays below the frames
// that were open. The module exports it: a host that keeps the instance puts back the value
// it read before the call.
func TestStackPointerIsExportedAndRestoresAfterATrap(test *testing.T) {
	options := Options{StackSize: 4096, MemoryPages: testMemoryPages}
	module := compileModule(test, trappingFramesProgram, options)
	if names := exportNames(module); !sameNames(names, "memory", "stack_pointer", "run") {
		test.Errorf("the exports are %v", names)
	}
	exported := module.Exports[1]
	global := module.Globals[exported.Index]
	if exported.Kind != wasm.ExternalGlobal || !global.Type.Mutable || global.Type.Type != wasm.I32 || global.Identifier != stackPointerName {
		test.Errorf("stack_pointer is not the mutable i32 global of the stack pointer: %+v %+v", exported, global)
	}
	runProgramWith(test, trappingFramesProgram, options, "", `
const stack = exports.stack_pointer;
assert.ok(stack instanceof WebAssembly.Global);
const top = stack.value;
assert.strictEqual(top, `+unsignedText(uint64(stackTopOf(4096)))+`);
assert.strictEqual(exports.run(3, 5), 26);
assert.strictEqual(stack.value, top, 'a call that returns leaves the stack pointer where it was');

// Without the repair every trap loses the frames it ended, until no frame fits any more.
assert.throws(() => exports.run(3, 0), /divide by zero/);
assert.strictEqual(stack.value, top - 4 * 256);
let traps = 1;
while (true) {
  try { exports.run(3, 0); assert.fail('the division traps'); } catch (error) {
    if (/unreachable/.test(error.message)) break;
    assert.match(error.message, /divide by zero/);
    traps++;
  }
}
assert.strictEqual(traps, 3, 'the fourth trapping call finds the stack full');
assert.throws(() => exports.run(3, 5), /unreachable/, 'and so does every later call');

// The repair: read before the call, write back after a trap.
const guarded = (depth, divisor) => {
  const saved = stack.value;
  try { return exports.run(depth, divisor); } catch (error) { stack.value = saved; throw error; }
};
stack.value = top;
for (let round = 0; round < 100; round++) {
  assert.throws(() => guarded(10, 0), /divide by zero/);
  assert.throws(() => guarded(1000, 1), /unreachable/, 'a stack overflow is repaired the same way');
  assert.strictEqual(stack.value, top);
  assert.strictEqual(guarded(3, 5), 26);
}
`)
}

func TestModulesWithoutFramesDoNotExportAStackPointer(test *testing.T) {
	module := compileModule(test, `
u32 stack_pointer(u32 x) { return x + 1; }
export u32 run(u32 x) { return stack_pointer(x); }
`, Options{})
	if names := exportNames(module); !sameNames(names, "memory", "run") {
		test.Errorf("the exports are %v", names)
	}
	module = compileModule(test, `export u32 stack_pointer(u32 x) { return x + 1; }`, Options{})
	if names := exportNames(module); !sameNames(names, "memory", "stack_pointer") || module.Exports[1].Kind != wasm.ExternalFunction {
		test.Errorf("without a frame the name is free: %v", names)
	}
	module = compileModule(test, `
function u32 Unary(u32 x);
u32 next(u32 x) { return x + 1; }
export u32 run(u32 x) { u32[4] kept; Unary chosen = next; kept[x & 3] = chosen(x); return kept[x & 3]; }
`, Options{})
	if names := exportNames(module); !sameNames(names, "memory", "table", "stack_pointer", "run") {
		test.Errorf("the exports are %v", names)
	}
}

func TestExportedFunctionsCannotTakeTheNamesOfTheModulesOwnExports(test *testing.T) {
	cases := []struct {
		source  string
		message string
	}{
		{"export u32 stack_pointer(u32 x) { u32[4] kept; kept[x & 3] = x; return kept[0]; }", "the exported function 'stack_pointer' has the name under which the module exports its stack pointer"},
		{"u32 framed(u32 x) { u32* p = &x; return *p; }\nexport u32 stack_pointer(u32 x) { return framed(x); }", "the exported function 'stack_pointer' has the name under which the module exports its stack pointer"},
		{"function u32 Unary(u32 x);\nu32 next(u32 x) { return x + 1; }\nexport u32 table(u32 x) { Unary chosen = next; return chosen(x); }", "the exported function 'table' has the name under which the module exports the table of its function values"},
		{"function u32 Unary(u32 x);\nexport u32 table(Unary chosen, u32 x) { return chosen(x); }", "the exported function 'table' has the name under which the module exports the table of its function values"},
	}
	for _, item := range cases {
		for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
			_, found := Compile([]byte(item.source), Options{InlineLimit: inlineLimit})
			if len(found) != 1 || found[0].Code != CodeExportNameTaken || found[0].Message != item.message {
				test.Errorf("%s\nfound %s\nwanted %s", item.source, describeDiagnostics(found), item.message)
			}
		}
	}
	compileModule(test, "export u32 table(u32 x) { return x; }", Options{})
}
