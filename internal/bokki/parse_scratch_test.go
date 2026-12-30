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
