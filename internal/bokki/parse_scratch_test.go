package bokki

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func TestCompileScratchOwnership(t *testing.T) {
	// Compile must not borrow a tree or tokens returned by Load, or expose
	// scratch storage through the module or diagnostic result.
	const source = "export u32 score(u32 n){ return n*7; }"
	opts := Options{OptimizeLoops: true, InlineLimit: 64}
	p, _ := Load([]byte(source), opts)
	f := p.Files[0]
	before := fmt.Sprintf("%#v %#v", *f.Tree, f.Tokens)
	m := compileModule(t, source, opts)
	want := wasm.Encode(m, wasm.EncodeOptions{}, nil)
	for i := 0; i < 20; i++ {
		bad := []byte(strings.Repeat(" ", i) + "export i32 incomplete(i32 x){ return ;")
		if _, found := Compile(bad, opts); len(found) == 0 {
			t.Fatal("expected diagnostics")
		}
		compileModule(t, "export f32 other(f32 v){return v+1.0;}", opts)
		if got := compileBytes(t, source, opts); !bytes.Equal(got, want) {
			t.Fatal("stale syntax")
		}
	}
	if fmt.Sprintf("%#v %#v", *f.Tree, f.Tokens) != before || !bytes.Equal(want, wasm.Encode(m, wasm.EncodeOptions{}, nil)) {
		t.Fatal("result alias")
	}
	for _, size := range []int{0, 255, 256, 257, 65535, 65536, 65537} {
		compileModule(t, strings.Repeat(" ", size), opts)
	}
}

func TestCallPatchingBoundaries(t *testing.T) {
	var body wasm.Body
	body.OpI32(wasm.OpI32Const, 16)
	body.OpBytes16(wasm.OpV128Const, [16]byte{16, 2, 16, 2})
	body.OpIndex(wasm.OpCall, 2)
	code := body.Bytes()
	original := bytes.Clone(code)
	if !patchCalls(code, []uint32{0, 1, 1}) || code[len(code)-1] != 1 || !bytes.Equal(code[:len(code)-1], original[:len(code)-1]) {
		t.Fatal("patched an immediate")
	}
	body.OpIndex(wasm.OpCall, 128)
	if patchCalls(body.Bytes(), make([]uint32, 128)) {
		t.Fatal("expected regeneration")
	}
}

func TestFunctionScratchIsolation(t *testing.T) {
	// Interleave two-pass frame generation with failures and unused-name
	// warnings. Keep each result alive across subsequent compilations.
	for i := 0; i < 8; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			source := fmt.Sprintf("export u32 f%d(u32 x){ u32[4] a; u32 spare%d=0; a[0]=x+%d; return a[0]; }", i, i, i)
			opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
			module, found := Compile([]byte(source), opts)
			if module == nil || len(found) != 1 || found[0].Code != CodeUnusedVariable {
				t.Fatalf("unexpected diagnostics: %v", found)
			}
			want := wasm.Encode(module, wasm.EncodeOptions{}, nil)
			for j := 0; j < 8; j++ {
				if _, errors := Compile([]byte("export u32 bad(){return x;}"), opts); len(errorsAmong(errors)) == 0 {
					t.Fatal("leaked local")
				}
				if got := compileBytes(t, source, opts); !bytes.Equal(got, want) {
					t.Fatal("generation state leaked")
				}
			}
			if !strings.Contains(found[0].Message, fmt.Sprintf("spare%d", i)) || !bytes.Equal(want, wasm.Encode(module, wasm.EncodeOptions{}, nil)) {
				t.Fatal("result overwritten")
			}
		})
	}
}

func TestDeclarationScratchSizes(t *testing.T) {
	opts := Options{OptimizeLoops: true}
	const source = "export f32 mix(i32 x, f32 y){ return y; }"
	held := compileModule(t, source, opts)
	want := wasm.Encode(held, wasm.EncodeOptions{}, nil)
	for _, count := range []int{512, 1, 0, 513, 511, 2} {
		var b strings.Builder
		for i := 0; i < count; i++ {
			fmt.Fprintf(&b, "export i32 add%d(i32 x){return x+%d;}\n", i, i)
		}
		got := compileModule(t, b.String(), opts)
		if len(got.Functions) != count {
			t.Fatalf("got %d functions, want %d", len(got.Functions), count)
		}
		if !bytes.Equal(want, wasm.Encode(held, wasm.EncodeOptions{}, nil)) {
			t.Fatalf("held module changed after compiling %d declarations", count)
		}
	}
}

func TestReentrantFunctionGeneration(t *testing.T) {
	const source = `
function u32 Unary(u32 x);
u32 total = 1;
u32 next(u32 x) { return x + total; }
export u32 update(u32 n) {
    u32[4] slots;
    Unary step = next;
    u32 i = 0;
    while (i < n) {
        slots[i & 3] = step(i);
        total += slots[i & 3];
        i += 1;
    }
    return total;
}
export u32 score() { return total; }
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages, InlineLimit: 64}
	encode := func(m *wasm.Module) []byte {
		return wasm.Encode(m, wasm.EncodeOptions{Names: true}, nil)
	}
	want := encode(compileModule(t, source, opts))
	// A reporting callback can compile another module while the outer
	// compilation still needs the generated bodies for linking.
	calls := 0
	opts.ReportLoop = func(LoopDecision) {
		calls++
		compileModule(t, trappingFramesProgram, Options{})
	}
	outer := compileModule(t, source, opts)
	if calls == 0 || !sameNames(exportNames(outer), "memory", "table", "stack_pointer", "update", "score") {
		t.Fatalf("reports %d, exports %v", calls, exportNames(outer))
	}
	if index := outer.Exports[2].Index; index != 1 || len(outer.Globals) != 2 || outer.Globals[index].Identifier != stackPointerName {
		t.Fatalf("wrong stack pointer index %d", index)
	}
	for i := 0; i < 8; i++ {
		compileModule(t, trappingFramesProgram, Options{ProfileGenerate: true})
	}
	if !bytes.Equal(want, encode(outer)) {
		t.Fatal("generated body or names changed during scratch reuse")
	}
}
