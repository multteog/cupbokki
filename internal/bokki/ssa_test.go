package bokki

import (
	"bytes"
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
		op, next, ok := wasm.Decode(body.Bytes(), at)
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
