package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func TestShrinkSharedIndices(t *testing.T) {
	const src = `
export u32 sum(u32* a, u32* b, u32* c, u32 i) {
    return a[i] + b[i] + c[i] + a[i];
}
export u32 move(u32* a, u32 i, u32 n) {
    u32 result = 0;
    while (i < n) {
        result += a[i] + a[i] + a[i];
        i += 1;
        if (i == n) {
            break;
        }
        result += a[i] + a[i] + a[i];
        i += 1;
    }
    return result;
}
export void store(u32* a, u32* b, u32* c, u32 i) {
    a[i] = 42;
    b[i] = 43;
    c[i] = 44;
}`
	opts := Options{Shrink: true}
	plain := compileBytes(t, src, Options{})
	small := compileBytes(t, src, opts)
	if len(small) >= len(plain) || strings.Count(listingsOf(t, src, opts)["sum"], "i32.shl") != 1 {
		t.Fatal(len(plain), len(small), listingsOf(t, src, opts)["sum"])
	}
	for _, loops := range []bool{false, true} {
		opts.OptimizeLoops = loops
		runProgramWith(t, src, opts, "", `
const view = new Uint32Array(exports.memory.buffer, 128, 8);
view.set([1,2,3,4,5,6,7,8]);
assert.equal(exports.sum(128,132,136,2),15);
assert.equal(exports.sum(128,132,136,0x40000002),15);
for(let n=0;n<=8;n++)assert.equal(exports.move(128,0,n),3*n*(n+1)/2);
assert.throws(()=>exports.store(128,132,exports.memory.buffer.byteLength,1),WebAssembly.RuntimeError);
assert.deepEqual([...view.slice(0,4)],[1,42,43,4]);
`)
	}
	opts = Options{Unoptimized: true, Shrink: true}
	if !bytes.Equal(compileBytes(t, src, opts), compileBytes(t, src, Options{Unoptimized: true})) {
		t.Fatal("level zero changed")
	}
}

func TestShiftRunBoundaries(t *testing.T) {
	var b wasm.Body
	emit := func(index uint32, shift int32) {
		b.OpIndex(wasm.OpLocalGet, index)
		b.OpI32(wasm.OpI32Const, shift)
		b.Op(wasm.OpI32Shl)
		b.Op(wasm.OpDrop)
	}
	for _, op := range []wasm.Opcode{wasm.OpLocalSet, wasm.OpLocalTee, wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpEnd, wasm.OpBrIf, wasm.OpBr, wasm.OpReturn, wasm.OpUnreachable} {
		b.Reset()
		emit(0, 2)
		emit(0, 2)
		switch op {
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf:
			b.OpBlock(op, wasm.BlockType{})
		case wasm.OpLocalSet, wasm.OpLocalTee, wasm.OpBrIf, wasm.OpBr:
			b.OpIndex(op, 0)
		default:
			b.Op(op)
		}
		emit(0, 2)
		emit(0, 2)
		emit(0, 3)
		emit(0, 3)
		emit(1, 3)
		emit(1, 3)
		f := generatedFunction{localNames: []string{"a", "b"}}
		if !bytes.Equal(shareShifts(b.Bytes(), &f, 2, true), b.Bytes()) || len(f.locals) != 0 {
			t.Fatal(op)
		}
	}
	b.Reset()
	for i := 0; i < 4; i++ {
		emit(0, 2)
	}
	f := generatedFunction{localNames: make([]string, 127)}
	if !bytes.Equal(shareShifts(b.Bytes(), &f, 127, true), b.Bytes()) {
		t.Fatal("wide local budget")
	}
}

func TestChainedShiftsWrapAndPreserveTraps(t *testing.T) {
	const source = `
export u32 scaled(u32* a, u32 i) { return a[i << 2]; }
export u32 wide(u32 x) { return (x << 31) << 1; }
export u32 chain(u32 x) { return ((x << 3) << 4) << 8; }
`
	for _, opts := range []Options{{}, {Shrink: true}, {OptimizeLoops: true}} {
		listing := listingsOf(t, source, opts)
		if strings.Count(listing["scaled"], "i32.shl") != 1 || strings.Count(listing["chain"], "i32.shl") != 1 {
			t.Fatal(listing)
		}
		runProgramWith(t, source, opts, "", `
const data = new Uint32Array(exports.memory.buffer, 128, 8);
data[4] = 37;
assert.equal(exports.scaled(128, 0x10000001), 37);
assert.throws(()=>exports.scaled(exports.memory.buffer.byteLength, 1), WebAssembly.RuntimeError);
assert.equal(exports.wide(1), 0);
assert.equal(exports.chain(0x1ffff), 0x1ffff << 15);
`)
	}
}

func TestSharedIndexCostByMode(t *testing.T) {
	for _, shrink := range []bool{false, true} {
		for n := 2; n <= 7; n++ {
			var b wasm.Body
			for i := 0; i < n; i++ {
				b.OpIndex(wasm.OpLocalGet, 0)
				b.OpI32(wasm.OpI32Const, 2)
				b.Op(wasm.OpI32Shl)
				b.Op(wasm.OpDrop)
			}
			f := generatedFunction{localNames: []string{"i"}}
			got := shareShifts(b.Bytes(), &f, 1, shrink)
			want := n >= 5 || (shrink && n >= 3)
			if (len(got) < len(b.Bytes())) != want || (len(f.locals) == 1) != want {
				t.Fatalf("shrink=%t uses=%d bytes=%d", shrink, n, len(got))
			}
			if want && len(got) != len(b.Bytes())-3*(n-1)+2 {
				t.Fatal("incorrect replacement count")
			}
		}
	}
}
