package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func TestTemporaryReuse(t *testing.T) {
	for _, tc := range []struct {
		name             string
		readFirst, split bool
		slots            int
	}{
		{"separate lifetimes", false, false, 1},
		{"needs initial zero", true, false, 2},
		{"across loop header", false, true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := generatedFunction{locals: []wasm.ValueType{wasm.I32, wasm.I32}, localNames: []string{"n", "", ""}}
			var b wasm.Body
			b.OpIndex(wasm.OpLocalGet, 0)
			b.OpIndex(wasm.OpLocalSet, 1)
			b.OpIndex(wasm.OpLocalGet, 1)
			b.Op(wasm.OpDrop)
			if !tc.readFirst {
				b.OpIndex(wasm.OpLocalGet, 0)
				b.OpIndex(wasm.OpLocalSet, 2)
			}
			if tc.split {
				b.OpBlock(wasm.OpLoop, wasm.BlockType{})
			}
			b.OpIndex(wasm.OpLocalGet, 2)
			b.Op(wasm.OpDrop)
			if tc.split {
				b.Op(wasm.OpEnd)
			}
			code := compactLocals(b.Bytes(), &f, 1)
			if len(f.locals) != tc.slots || len(f.localNames) != tc.slots+1 || f.localNames[0] != "n" ||
				strings.Contains(listing(t, code), "local.get 2") != (tc.slots == 2) {
				t.Fatal(tc.name, listing(t, code), f.localNames)
			}
		})
	}
}

func TestShrinkInlining(t *testing.T) {
	const src = `
u32 mix(u32 a){return (a*13+7)^(a>>5);}
export u32 run(u32 a){return mix(a)+mix(a+1)+mix(a+2);}
`
	opts := Options{InlineLimit: 64}
	normal := compileBytes(t, src, opts)
	opts.Shrink = true
	small := compileBytes(t, src, opts)
	if len(small) >= len(normal) || !strings.Contains(listingsOf(t, src, opts)["run"], "call ") {
		t.Fatalf("size before %d after %d", len(normal), len(small))
	}
	opts.Unoptimized = true
	plain := compileBytes(t, src, opts)
	opts.Shrink = false
	if !bytes.Equal(plain, compileBytes(t, src, opts)) {
		t.Fatal("level 0 must take precedence")
	}
	opts.Unoptimized = false
	many := strings.Replace(src, "mix(a)+mix(a+1)+mix(a+2)", strings.Repeat("mix(a)+", 32)+"a", 1)
	if !strings.Contains(listingsOf(t, many, opts)["run"], "call ") {
		t.Fatal("duplication budget ignored")
	}
}
