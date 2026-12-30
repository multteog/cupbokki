package bokki

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

const ssaExamples = `
export u32 cached(u32 a,u32 b,u32 c) {
 u32 x=(a*b)+c;
 return (x*3)+((a*b)+c);
}
export u32 renamed(u32 a,u32 b) {
 u32 earlier=a;
 a=b;
 return (earlier^a)+(b^a);
}
export u32 overwrite(u32 a,u32 b) {
 u32 x=a*b;
 x=b;
 return x;
}
export u32 joined(u32 a,u32 b,u32 take) {
 u32 x=a*b;
 if (take!=0) {a+=1;}
 return x+a*b;
}
export i32 trap(i32* p,i32 n) {
 i32 x=p[4];
 x=n;
 return x;
}
export f64 keepNaN(f64 a){return a-a;}
`

func TestSSAExpressions(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, ssaExamples, opts)
	if strings.Count(code["cached"], "i32.add") != 2 || strings.Count(code["renamed"], "i32.xor") != 1 ||
		strings.Contains(code["overwrite"], "i32.mul") || !strings.Contains(code["keepNaN"], "f64.sub") {
		t.Error(code)
	}
	runProgramWith(t, ssaExamples, opts, "", `
for(const a of [0,1,-1,13,0x7fffffff]){
 const b=37,c=29;
 assert.equal(exports.cached(a,b,c),Math.imul(Math.imul(a,b)+c,4));
 assert.equal(exports.renamed(a,b),a^b);
 assert.equal(exports.overwrite(a,b),b);
 for(const take of [0,1])assert.equal(exports.joined(a,b,take),(Math.imul(a,b)+Math.imul(a+take,b))|0);
}
assert.ok(Number.isNaN(exports.keepNaN(Infinity)));
assert.equal(exports.trap(2048,23),23);
assert.throws(()=>exports.trap(exports.memory.buffer.byteLength,23),WebAssembly.RuntimeError);
`)
}

func TestSSADefUse(t *testing.T) {
	g := &generator{wasmLocals: []wasm.ValueType{wasm.I32, wasm.I32}}
	var body wasm.Body
	body.OpI32(wasm.OpI32Const, 41)
	body.OpIndex(wasm.OpLocalSet, 0)
	body.OpIndex(wasm.OpLocalGet, 0)
	body.OpIndex(wasm.OpLocalGet, 0)
	body.Op(wasm.OpI32Add)
	body.OpIndex(wasm.OpLocalSet, 0)
	body.OpIndex(wasm.OpLocalGet, 0)
	body.OpIndex(wasm.OpLocalSet, 1)
	b := ssaPool.New().(*ssaBlock)
	for at := 0; at < len(body.Bytes()); {
		op, next, ok := scanLocal(body.Bytes(), at)
		if !ok || !b.add(g, op, body.Bytes()[at:next]) {
			t.Fatal(at)
		}
		at = next
	}
	n := b.nodes
	if n[1].first != 3 || n[3].next != 2 || n[2].version != 1 || n[2].consumer != 4 || n[2].uses != 1 || n[6].version != 5 || n[6].id == n[2].id || n[4].typ != wasm.I32 || n[4].start != 2 {
		t.Fatal(n)
	}
	if !b.replace(2, 4, nil) || b.replace(1, 2, nil) || b.changed(5, 6) {
		t.Fatal("overlapping rewrite")
	}
}

func TestSSABlockLimit(t *testing.T) {
	g := &generator{wasmLocals: []wasm.ValueType{wasm.I32}}
	var body wasm.Body
	for i := 0; i < ssaLimit*3+1; i++ {
		body.OpIndex(wasm.OpLocalGet, 0)
		body.OpI32(wasm.OpI32Const, 1)
		body.Op(wasm.OpI32Add)
		body.OpIndex(wasm.OpLocalSet, 0)
	}
	code := body.Bytes()
	if got := g.optimizeSSA(code); !bytes.Equal(got, code) {
		t.Fatalf("live counter changed: %d to %d bytes", len(code), len(got))
	}
}

func TestSSALinkLimit(t *testing.T) {
	g := &generator{wasmLocals: []wasm.ValueType{wasm.I32}}
	b := ssaPool.New().(*ssaBlock)
	for i := 0; i < ssaLimit; i++ {
		op := wasm.OpLocalGet
		if i == ssaLimit-1 {
			op = wasm.OpLocalSet
		}
		if !b.add(g, localInstruction{Opcode: op}, []byte{byte(op), 0}) {
			t.Fatal(i)
		}
	}
	if b.nodes[0].first != ssaLimit-2 || b.nodes[ssaLimit-2].consumer != ssaLimit-1 || b.locals[0] != ssaLimit {
		t.Fatal("truncated definition or use")
	}
}

func TestSSAPackedConstantBits(t *testing.T) {
	// Check signed zeros, NaN payloads and multi-byte signed LEBs.
	for _, tc := range []struct {
		store wasm.Opcode
		bits  []uint64
	}{
		{wasm.OpF32Store, []uint64{0x80000000, 0, 0x7fc01234, 0xff800001}},
		{wasm.OpF64Store, []uint64{0xfff8000000001234, 0x8000000000000000}},
		{wasm.OpI64Store, []uint64{0x8000000000000000, 0x7fffffffffffffff}},
		{wasm.OpI32Store, []uint64{0xffffffc0, 0xffffffff, 63, 64}},
	} {
		b := ssaPool.New().(*ssaBlock)
		p := slpPack{b: b, lanes: len(tc.bits), laneShape: laneShapes[tc.store]}
		var want [16]byte
		for i, bits := range tc.bits {
			var body wasm.Body
			switch p.constant {
			case wasm.OpF32Const:
				body.OpF32(p.constant, uint32(bits))
			case wasm.OpF64Const:
				body.OpF64(p.constant, bits)
			case wasm.OpI32Const:
				body.OpI32(p.constant, int32(bits))
			case wasm.OpI64Const:
				body.OpI64(p.constant, int64(bits))
			}
			if p.lanes == 4 {
				binary.LittleEndian.PutUint32(want[4*i:], uint32(bits))
			} else {
				binary.LittleEndian.PutUint64(want[8*i:], bits)
			}
			op, end, ok := scanLocal(body.Bytes(), 0)
			if !ok || end != body.Length() || !b.add(&generator{}, op, body.Bytes()) {
				t.Fatal(tc.store, i)
			}
		}
		if !p.expression([4]int{0, 1, 2, 3}) {
			t.Fatal(tc.store)
		}
		got, end, ok := wasm.Decode(p.vector.Bytes(), 0)
		if !ok || end != p.vector.Length() || got.Opcode != wasm.OpV128Const || got.Bytes16 != want {
			t.Fatalf("%v: %x want %x", tc.store, got.Bytes16, want)
		}
	}
}

// The first read precedes both back-edge definitions. Marking the
// loop entry as live must retain both arms, even for repeated reads.
func TestFlowBackEdgeDefinitions(t *testing.T) {
	var b wasm.Body
	b.OpI32(wasm.OpI32Const, 7)
	b.OpIndex(wasm.OpLocalSet, 1)
	b.OpBlock(wasm.OpLoop, wasm.BlockType{})
	for i := 0; i < 4; i++ {
		b.OpIndex(wasm.OpLocalGet, 1)
		b.Op(wasm.OpDrop)
	}
	b.OpIndex(wasm.OpLocalGet, 0)
	b.OpBlock(wasm.OpIf, wasm.BlockType{})
	b.OpI32(wasm.OpI32Const, 11)
	b.OpIndex(wasm.OpLocalSet, 1)
	b.OpIndex(wasm.OpBr, 1)
	b.Op(wasm.OpElse)
	b.OpI32(wasm.OpI32Const, 13)
	b.OpIndex(wasm.OpLocalSet, 1)
	b.Op(wasm.OpEnd)
	b.OpIndex(wasm.OpLocalGet, 0)
	b.OpIndex(wasm.OpBrIf, 0)
	b.Op(wasm.OpEnd)
	for _, size := range []int{32768, 32769} {
		var tail wasm.Body
		tail.OpI32(wasm.OpI32Const, 17)
		tail.OpIndex(wasm.OpLocalSet, 1)
		code := append(bytes.Clone(b.Bytes()), bytes.Repeat([]byte{byte(wasm.OpNop)}, size-b.Length()-tail.Length())...)
		code = append(code, tail.Bytes()...)
		want := code
		if size == 32768 {
			// A dead write at the last supported byte is still removable.
			want = code[:size-tail.Length()]
		}
		if got := eliminateDeadDefinitions(bytes.Clone(code), 2); !bytes.Equal(got, want) {
			t.Fatalf("size %d: got %d bytes, want %d", size, len(got), len(want))
		}
	}
}
