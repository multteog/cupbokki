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
	tails := [][]byte{
		nil, {0}, {0, 0}, {2, 127}, {2, 128, 1}, {63}, {64}, {127}, {128}, {128, 1},
		// Exercise signed 7-bit boundaries with a high-bit next opcode.
		// For a memarg the second byte instead belongs to the offset.
		{63, 255}, {64, 255}, {127, 255}, {127, 127}, {0, 128},
		{255, 255, 255, 255, 15}, {255, 255, 255, 255, 16},
	}
	// Include each possible truncation of a floating-point immediate,
	// with control opcodes inside the payload and a trailing instruction.
	payload := []byte{64, 11, 4, 2, 12, 13, 0, 128, 1}
	for n := 1; n <= len(payload); n++ {
		tails = append(tails, payload[:n])
	}
	for opcode := 0; opcode < 256; opcode++ {
		for _, tail := range tails {
			code := append([]byte{0, byte(opcode)}, tail...)
			want, end, valid := wasm.Decode(code, 1)
			got, next, ok := scanLocal(code, 1)
			if next != end || ok != valid || got.Opcode != want.Opcode || got.Index != want.Index || got.Offset != want.Offset || got.I32 != want.I32 {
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
				got, cost := finishBody(slices.Clone(input), enabled, foldShifts)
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
	if got, _ := finishBody(slices.Clone(input), true, foldShifts); !bytes.Equal(got, input) {
		t.Fatalf("changed immediates: %x", got)
	}
}

func TestCopyTee(t *testing.T) {
	for _, src := range []uint32{0, 127, 128, 16384} {
		for _, producer := range []wasm.Opcode{wasm.OpLocalGet, wasm.OpLocalTee} {
			var input, want wasm.Body
			for _, b := range []*wasm.Body{&input, &want} {
				if producer == wasm.OpLocalTee {
					b.OpI32(wasm.OpI32Const, 23)
				}
				b.OpIndex(producer, src)
			}
			for _, dst := range []uint32{1, 129} {
				input.OpIndex(wasm.OpLocalSet, dst)
				input.OpIndex(wasm.OpLocalGet, src)
				want.OpIndex(wasm.OpLocalTee, dst)
			}
			for _, enabled := range []bool{true, false} {
				expected := input.Bytes()
				if enabled {
					expected = want.Bytes()
				}
				code, cost := finishBody(slices.Clone(input.Bytes()), enabled, foldShifts)
				if !bytes.Equal(code, expected) || cost != len(expected) {
					t.Fatalf("got %x (%d), want %x", code, cost, expected)
				}
			}
		}
	}
	// Arithmetic changes the copied value. A different local, even with
	// the same low immediate byte, cannot stand in for the source either.
	var b wasm.Body
	b.OpIndex(wasm.OpLocalGet, 0)
	b.Op(wasm.OpI32Eqz)
	b.OpIndex(wasm.OpLocalSet, 1)
	b.OpIndex(wasm.OpLocalGet, 0)
	b.OpIndex(wasm.OpLocalSet, 1)
	b.OpIndex(wasm.OpLocalGet, 128)
	if got, _ := finishBody(slices.Clone(b.Bytes()), true, foldShifts); !bytes.Equal(got, b.Bytes()) {
		t.Fatalf("unrelated read folded: %x", got)
	}
}

func TestCompactReferenceBoundaries(t *testing.T) {
	// Force both cache limits: many references or a late reference beyond
	// 64 KiB. Include a dead write before the suffix being compacted.
	body := func(pad, count, params int, compacted bool) []byte {
		var b wasm.Body
		b.OpIndex(wasm.OpLocalGet, 0)
		if compacted {
			b.Op(wasm.OpDrop)
		} else {
			b.OpIndex(wasm.OpLocalSet, uint32(params))
		}
		b.Raw(bytes.Repeat([]byte{byte(wasm.OpNop)}, pad))
		for j := 1; j <= 2; j++ {
			idx := uint32(params + j)
			if compacted {
				idx = uint32(params)
			}
			for k := 0; k <= count; k++ {
				b.OpIndex(wasm.OpLocalGet, 0)
				b.OpIndex(wasm.OpLocalSet, idx)
			}
			b.OpIndex(wasm.OpLocalGet, idx)
			b.Op(wasm.OpDrop)
		}
		return b.Bytes()
	}
	for _, pad := range []int{0, 65535, 65536} {
		for _, count := range []int{0, 4095, 4096, 4097} {
			for _, params := range []int{1, 127} {
				f := generatedFunction{locals: []wasm.ValueType{wasm.I32, wasm.I32, wasm.I32}, localNames: make([]string, params+3)}
				got := compactLocals(body(pad, count, params, false), &f, params)
				want := body(pad, count, params, true)
				if len(f.locals) != 1 || !bytes.Equal(got, want) {
					t.Fatalf("pad=%d refs=%d params=%d locals=%d bytes=%d want=%d", pad, count, params, len(f.locals), len(got), len(want))
				}
			}
		}
	}
}

func TestFoldByteScale(t *testing.T) {
	// A signed 7-bit multiplier may need a longer immediate after scaling.
	for factor := int32(-65); factor <= 64; factor++ {
		for shift := int32(0); shift <= 8; shift++ {
			encode := func(combined bool) []byte {
				var b wasm.Body
				b.OpIndex(wasm.OpLocalGet, 0)
				if combined {
					b.OpI32(wasm.OpI32Const, factor<<shift)
					b.Op(wasm.OpI32Mul)
				} else {
					b.OpI32(wasm.OpI32Const, factor)
					b.Op(wasm.OpI32Mul)
					b.OpI32(wasm.OpI32Const, shift)
					b.Op(wasm.OpI32Shl)
				}
				b.OpI32(wasm.OpI32Const, -7)
				b.Op(wasm.OpI32Add)
				return b.Bytes()
			}
			input := encode(false)
			for _, enabled := range []bool{true, false} {
				got, cost := finishBody(slices.Clone(input), enabled, foldScales)
				want := encode(enabled && factor >= -64 && factor < 64 && shift <= 6)
				if !bytes.Equal(got, want) || cost != len(want) {
					t.Fatalf("factor %d shift %d: %x, want %x", factor, shift, got, want)
				}
			}
		}
	}
}

func TestScaledIndexWrapAndTrap(t *testing.T) {
	const src = `export i32 access(i32* p,u32 index){ return p[index*3]; }
export u32 stride(u32 x){ return (x*31)<<4; }`
	runProgramWith(t, src, Options{Shrink: true, MemoryPages: testMemoryPages}, "", `
const data = new DataView(exports.memory.buffer);
data.setInt32(1024, 371, true);
assert.equal(exports.access(1024, 0x40000000),371);
assert.throws(()=>exports.access(data.byteLength-4,1),WebAssembly.RuntimeError);
for(const x of [0,1,0x7fffffff,0x80000000,0xffffffff]){
  assert.equal(exports.stride(x), Math.imul(x,31)<<4);
}
`)
}

// Match scalar and lane widths exactly, including signed byte and halfword
// reads. Exercise the in-place rewrite with multi-byte offsets and a prior
// shortened instruction pair.
func TestFinishVectorMemory(t *testing.T) {
	for _, tc := range []struct {
		load, splat, broadcast, extract, store, laneStore wasm.Opcode
		lane                                              byte
		align                                             uint32
	}{
		{wasm.OpI32Load8S, wasm.OpI8x16Splat, wasm.OpV128Load8Splat, wasm.OpI8x16ExtractLaneS, wasm.OpI32Store8, 0, 15, 0},
		{wasm.OpI32Load8U, wasm.OpI8x16Splat, wasm.OpV128Load8Splat, wasm.OpI8x16ExtractLaneU, wasm.OpI32Store8, 0, 11, 0},
		{wasm.OpI32Load16S, wasm.OpI16x8Splat, wasm.OpV128Load16Splat, wasm.OpI16x8ExtractLaneS, wasm.OpI32Store16, wasm.OpV128Store16Lane, 7, 1},
		{wasm.OpI32Load16U, wasm.OpI16x8Splat, wasm.OpV128Load16Splat, wasm.OpI16x8ExtractLaneU, wasm.OpI32Store16, wasm.OpV128Store16Lane, 2, 1},
		{wasm.OpI32Load, wasm.OpI32x4Splat, wasm.OpV128Load32Splat, wasm.OpI32x4ExtractLane, wasm.OpI32Store, wasm.OpV128Store32Lane, 3, 2},
		{wasm.OpF32Load, wasm.OpF32x4Splat, 0, wasm.OpF32x4ExtractLane, wasm.OpF32Store, 0, 1, 2},
		{wasm.OpI64Load, wasm.OpI64x2Splat, wasm.OpV128Load64Splat, wasm.OpI64x2ExtractLane, wasm.OpI64Store, wasm.OpV128Store64Lane, 1, 3},
		{wasm.OpF64Load, wasm.OpF64x2Splat, wasm.OpV128Load64Splat, wasm.OpF64x2ExtractLane, wasm.OpF64Store, wasm.OpV128Store64Lane, 0, 3},
	} {
		for _, off := range []uint32{0, 127, 128, 65536, 0xffffffff} {
			var from, to wasm.Body
			from.OpIndex(wasm.OpLocalSet, 127)
			from.OpIndex(wasm.OpLocalGet, 127)
			to.OpIndex(wasm.OpLocalTee, 127)
			from.OpMemory(tc.load, tc.align, off)
			from.Op(tc.splat)
			from.OpLane(tc.extract, tc.lane)
			from.OpMemory(tc.store, tc.align, off)
			if tc.broadcast == 0 {
				to.OpMemory(tc.load, tc.align, off)
				to.Op(tc.splat)
			} else {
				to.OpMemory(tc.broadcast, tc.align, off)
			}
			if tc.laneStore == 0 {
				to.OpLane(tc.extract, tc.lane)
				to.OpMemory(tc.store, tc.align, off)
			} else {
				to.OpMemoryLane(tc.laneStore, tc.align, off, tc.lane)
			}
			for _, opt := range []bool{true, false} {
				want := from.Bytes()
				if opt {
					want = to.Bytes()
				}
				got, cost := finishBody(slices.Clone(from.Bytes()), opt, foldShifts)
				if !bytes.Equal(got, want) || cost != len(want) {
					t.Fatalf("%+v offset %d: %x != %x (cost %d)", tc, off, got, want, cost)
				}
			}
		}
	}
	var b wasm.Body
	b.OpMemory(wasm.OpI32Load8S, 0, 0)
	b.Op(wasm.OpI32x4Splat)
	b.OpLane(wasm.OpI32x4ExtractLane, 2)
	b.OpMemory(wasm.OpI32Store8, 0, 0)
	b.OpMemory(wasm.OpI32Load, 0, 0)
	b.Op(wasm.OpI8x16Splat)
	b.OpLane(wasm.OpI8x16ExtractLaneU, 0)
	b.OpMemory(wasm.OpI32Store, 0, 0)
	if got, _ := finishBody(slices.Clone(b.Bytes()), true, foldShifts); !bytes.Equal(got, b.Bytes()) {
		t.Fatal("fused different access widths")
	}
}

func TestVectorMemoryBounds(t *testing.T) {
	const src = `
export void copy(u32* dst,u32* src){
 u32x4 v=u32x4.splat(src[0]);
 dst[0]=v[3];
}
export void lane(f64* dst,f64* src){
 f64x2 v=f64x2.load(src);
 dst[0]=v[1];
}
`
	code := listingsOf(t, src, Options{MemoryPages: testMemoryPages})
	if !strings.Contains(code["copy"], "v128.load32_splat") || !strings.Contains(code["copy"], "v128.store32_lane") || !strings.Contains(code["lane"], "v128.store64_lane") {
		t.Fatal(code)
	}
	runProgram(t, src, `
const view=new DataView(exports.memory.buffer),end=view.byteLength;
for(const bits of [0,0x80000000,0x7fc12345,0xff800000]){
 view.setUint32(end-4,bits,true);
 exports.copy(513,end-4);
 assert.equal(view.getUint32(513,true),bits);
}
view.setBigUint64(521,0x7ff8000011223344n,true);
exports.lane(end-8,513);
assert.equal(view.getBigUint64(end-8,true),0x7ff8000011223344n);
assert.throws(()=>exports.copy(513,end-3),WebAssembly.RuntimeError);
assert.throws(()=>exports.lane(end-7,513),WebAssembly.RuntimeError);
assert.throws(()=>exports.lane(513,end-15),WebAssembly.RuntimeError);
`)
}
