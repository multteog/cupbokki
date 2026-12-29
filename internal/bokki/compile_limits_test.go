package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/wasm"
)

func TestOneFileReportsAThousandErrorsAndASummary(test *testing.T) {
	source := "export void run() {\n" + strings.Repeat("    missing = 1;\n", 1500) + "}\n"
	_, diagnostics := Compile([]byte(source), Options{})
	if len(diagnostics) != MostDiagnosticsOfOneFile+1 {
		test.Fatalf("found %d diagnostics, wanted %d", len(diagnostics), MostDiagnosticsOfOneFile+1)
	}
	last := diagnostics[len(diagnostics)-1]
	if last.Code != CodeTooManyErrors || last.Message != "too many errors in this file: 500 more are not shown" {
		test.Errorf("the last diagnostic is %s %q", last.Code, last.Message)
	}
	if last.Line != 1002 {
		test.Errorf("the summary stands at line %d, wanted the line of the first error left out, 1002", last.Line)
	}
}

func TestWarningOverflowPreservesBuildStatus(t *testing.T) {
	source := "export void run() {\n" + strings.Repeat("    { i32 unused; }\n", MostDiagnosticsOfOneFile+2) + "}\n"
	for _, extra := range []string{"", "export void broken() { missing = 1; }"} {
		module, found := Compile([]byte(source+extra), Options{})
		if len(found) != MostDiagnosticsOfOneFile+1 || found[0].Code != CodeUnusedVariable {
			t.Fatalf("unexpected diagnostics (%d)", len(found))
		}
		last := found[MostDiagnosticsOfOneFile]
		if last.Code != CodeTooManyErrors {
			t.Fatalf("expected an overflow summary, got %+v", last)
		}
		if extra == "" {
			if last.Severity != diagnostic.Warning || last.Message != "too many warnings in this file: 2 more are not shown" || module == nil {
				t.Fatalf("warning-only summary: %+v", last)
			}
		} else if module != nil || last.Severity != diagnostic.Error || !strings.Contains(last.Help, "missing") {
			t.Fatalf("hidden error: %+v", last)
		}
	}
}

func TestLongChainsAreRefusedAndShorterOnesCompile(test *testing.T) {
	chains := map[string]func(count int) string{
		"sum": func(count int) string {
			return "export i32 run(i32 a) { return a" + strings.Repeat(" + a", count) + "; }"
		},
		"logical": func(count int) string {
			return "export i32 run(i32 a) { return a == 1" + strings.Repeat(" && a == 1", count) + "; }"
		},
		"member": func(count int) string {
			return "struct Node { Node* next; i32 value; } export i32 run(Node* node) { return node" + strings.Repeat(".next", count) + ".value; }"
		},
		"index": func(count int) string {
			return "struct Node { Node* next; i32 value; } export i32 run(Node* node) { return node" + strings.Repeat("[0].next", count) + ".value; }"
		},
	}
	for name, build := range chains {
		if _, diagnostics := Compile([]byte(build(1500)), Options{}); len(diagnostics) != 0 {
			test.Errorf("%s: a chain of 1500 links is refused: %s %s", name, diagnostics[0].Code, diagnostics[0].Message)
		}
		_, diagnostics := Compile([]byte(build(200000)), Options{})
		if len(diagnostics) != 1 || diagnostics[0].Code != CodeNestingTooDeep {
			test.Errorf("%s: a chain of 200000 links gives %v, wanted one %s", name, diagnostics, CodeNestingTooDeep)
		}
	}
}

func TestListOfALargeArrayKeepsOnlyItsElements(test *testing.T) {
	module := compileModule(test, "u8[1073741824] large = { 1, 2, 3 }; export u32 run(u32 index) { return large[index]; }", Options{})
	if size := len(wasm.Encode(module, wasm.EncodeOptions{}, nil)); size > 200 {
		test.Errorf("the module has %d bytes", size)
	}
	runProgram(test, "u32[10000] large = { 7, 8 }; u32 after = 9; export u32 run(u32 index) { return large[index] + after; }", `
assert.strictEqual(exports.run(0), 16);
assert.strictEqual(exports.run(1), 17);
assert.strictEqual(exports.run(2), 9);
assert.strictEqual(exports.run(9999), 9);
`)
}

func TestIndexBelowZeroOfAGlobalArrayWraps(test *testing.T) {
	runProgram(test, `
i32[4] lower = { 1, 2, 3, 4 };
i32[4] upper = { 5, 6, 7, 8 };
export i32 signedIndex(i32 index) { return upper[index]; }
export i32 unsignedIndex(u32 index) { return upper[index]; }
export i32 maskedIndex(u32 index) { return upper[index & 3]; }
export i32 byteIndex(u8* text) { return upper[text[0]]; }
export u8* lowerAddress() { return cast(u8*, lower); }
`, `
assert.strictEqual(exports.signedIndex(-1), 4);
assert.strictEqual(exports.signedIndex(-4), 1);
assert.strictEqual(exports.unsignedIndex(0xFFFFFFFF), 4);
assert.strictEqual(exports.unsignedIndex(3), 8);
assert.strictEqual(exports.maskedIndex(7), 8);
assert.strictEqual(exports.byteIndex(exports.lowerAddress()), 6);
assert.throws(() => exports.unsignedIndex(0x10000000), WebAssembly.RuntimeError);
`)
	expectListings(test, listingsOf(test, `
i32[4] upper = { 5, 6, 7, 8 };
export i32 maskedIndex(u32 index) { return upper[index & 3]; }
export i32 anyIndex(u32 index) { return upper[index]; }
`, Options{}), map[string]string{
		"maskedIndex": "local.get 0; i32.const 3; i32.and; i32.const 2; i32.shl; i32.load offset=65536",
		"anyIndex":    "local.get 0; i32.const 2; i32.shl; i32.const 65536; i32.add; i32.load",
	})
}
