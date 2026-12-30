package bokki

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func TestLocalScanMatchesDecoder(t *testing.T) {
	// Check every one-byte opcode with missing, short and continued
	// immediates. Start after a prefix so relative offsets are observable.
	for opcode := 0; opcode < 256; opcode++ {
		for _, tail := range [][]byte{nil, {0}, {0, 0}, {2, 127}, {2, 128, 1}, {63}, {64}, {127}, {128}, {128, 1}, {255, 255, 255, 255, 15}, {255, 255, 255, 255, 16}} {
			code := append([]byte{0, byte(opcode)}, tail...)
			want, end, valid := wasm.Decode(code, 1)
			got, next, ok := scanLocal(code, 1)
			if next != end || ok != valid || got.Opcode != want.Opcode || got.Index != want.Index {
				t.Fatalf("%x: scan (%v, %d, %t), decoder (%v, %d, %t)", code, got, next, ok, want, end, valid)
			}
		}
	}
}

func TestCompactLocalOrder(t *testing.T) {
	for _, params := range []int{0, 126, 127} {
		f := generatedFunction{locals: []wasm.ValueType{wasm.I32, wasm.F64}, localNames: make([]string, params)}
		f.localNames = append(f.localNames, "count", "sum")
		var b wasm.Body
		for _, i := range []int{1, 0} {
			b.OpIndex(wasm.OpLocalGet, uint32(params+i))
			b.Op(wasm.OpDrop)
		}
		code := compactLocals(b.Bytes(), &f, params)
		if params == 127 {
			if !bytes.Equal(code, b.Bytes()) || f.localNames[params] != "count" {
				t.Fatal("moved local across the one-byte index boundary")
			}
		} else {
			first, _, ok := wasm.Decode(code, 0)
			if !ok || first.Index != uint32(params) ||
				!slices.Equal(f.locals, []wasm.ValueType{wasm.F64, wasm.I32}) ||
				!slices.Equal(f.localNames[params:], []string{"sum", "count"}) {
				t.Fatal("inconsistent local order", listing(t, code), f.locals, f.localNames)
			}
		}
		// The next pass has nothing to remove, share or reorder.
		if again := compactLocals(code, &f, params); &again[0] != &code[0] {
			t.Fatal("rebuilt an unchanged body")
		}
	}
}

func TestCompactUnreadLocals(t *testing.T) {
	f := generatedFunction{locals: []wasm.ValueType{wasm.I32, wasm.I32, wasm.I32}, localNames: []string{"a", "b", ""}}
	var b wasm.Body
	b.OpIndex(wasm.OpCall, 0)
	b.OpIndex(wasm.OpLocalSet, 0)
	b.OpIndex(wasm.OpCall, 1)
	b.OpIndex(wasm.OpLocalTee, 1)
	b.OpIndex(wasm.OpLocalSet, 2)
	b.OpIndex(wasm.OpLocalGet, 2)
	code := compactLocals(b.Bytes(), &f, 0)
	if len(f.locals) != 1 || listing(t, code) != "call 0; drop; call 1; local.set 0; local.get 0" {
		t.Fatal(listing(t, code), f.locals)
	}
}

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

func TestCombineIndexShifts(t *testing.T) {
	shift := func(count byte) []byte {
		return []byte{byte(wasm.OpI32Const), count, byte(wasm.OpI32Shl)}
	}
	for a := byte(0); a < 32; a++ {
		for b := byte(0); b < 32; b++ {
			input := append(shift(a), shift(b)...)
			want := input
			if a+b < 32 {
				want = shift(a + b)
			}
			for _, enabled := range []bool{true, false} {
				got, cost := finishBody(slices.Clone(input), enabled, true)
				if !enabled {
					want = input
				}
				if !bytes.Equal(got, want) || cost != len(want) {
					t.Fatalf("%x, optimize=%v: got %x (%d), want %x", input, enabled, got, cost, want)
				}
			}
		}
	}
	// Negative constants, continued LEBs and SIMD payloads must not match.
	var body wasm.Body
	var data [16]byte
	copy(data[:], append(shift(1), shift(2)...))
	body.OpBytes16(wasm.OpV128Const, data)
	body.Raw(shift(127))
	body.Raw(shift(2))
	body.Raw([]byte{byte(wasm.OpI32Const), 128, 116})
	body.Raw(shift(3))
	input := body.Bytes()
	if got, _ := finishBody(slices.Clone(input), true, true); !bytes.Equal(got, input) {
		t.Fatalf("changed immediates: %x", got)
	}
}
