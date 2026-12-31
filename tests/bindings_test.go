package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

func compileBindings(t *testing.T, source string, o cupbokki.Options) cupbokki.Result {
	t.Helper()
	o.Validate = true
	plain := cupbokki.CompileBokki([]byte(source), o)
	if !plain.Ok || len(plain.Diagnostics) > 0 || plain.JS != nil || plain.TypeScript != nil {
		t.Fatalf("default output: %v", plain.Diagnostics)
	}
	o.EmitJS = true
	js := cupbokki.CompileBokki([]byte(source), o)
	o.EmitJS = false
	o.EmitTypeScript = true
	o.Jobs = 4
	ts := cupbokki.CompileBokki([]byte(source), o)
	if !js.Ok || !ts.Ok || len(ts.TypeScript) == 0 || js.TypeScript != nil || len(js.JS) == 0 || !bytes.Equal(js.JS, ts.JS) || !bytes.Equal(js.Wasm, plain.Wasm) || !bytes.Equal(ts.Wasm, plain.Wasm) {
		t.Fatal("bindings must be deterministic and leave Wasm unchanged", js.Diagnostics, ts.Diagnostics)
	}
	return ts
}

func TestESModuleBindings(t *testing.T) {
	t.Parallel()
	o := cupbokki.DefaultOptions()
	o.Path = "source/physics.bokki"
	o.OptimizeLoops = true
	o.Safe = true
	r := compileBindings(t, `
struct Pair { u32 n; u64 big; }
struct Mixed { i8 a; u8 b; i16 c; u16 d; i32 e; u32 f; i64 g; u64 h; }
export Pair echo(Pair p) { return p; }
export Mixed fields(Mixed p) { return p; }
export u32 debugHooks(u32 n) { return n; }
export u32 high(u32 n) { return n; }
export u64 wide(u64 n) { return n; }
export i64 signed(i64 n) { return n; }
export f32 add(f32 a, f32 b) { return a + b; }
export void update(f32* dst,f32* src,u32 count,f32 dt){
    u32 i=0;
    while(i<count){dst[i]+=src[i]*dt;i+=1;}
}
export u32[] inc(u32[] data) {
    u32 i=0;
    while(i<data.length){data[i]+=1; i+=1;}
    return data;
}
export i32 grow() { return memory.grow(1); }
export i32 pick(i32 n){i32[4] v;v[0]=3;return v[n];}
export i32 then(){return 4;}
export i32 view(){return 7;}
export i32 __proto__(){return 23;}
`, o)
	for _, part := range []string{"createPhysics", "readonly [address: number, length: number] | Uint32Array", "$dst: number | Float32Array", "$n: bigint", "readonly [number, bigint]"} {
		if !strings.Contains(string(r.TypeScript), part) {
			t.Fatalf("missing %q in %s", part, r.TypeScript)
		}
	}
	verify.Node(t, `
import assert from "node:assert/strict";
import make,{create,createPhysics} from "./physics.mjs";
import {readFileSync} from "node:fs";
assert.equal(make,create);
assert.equal(createPhysics,create);
const api=await createPhysics();
assert.equal(api.high(0xffffffff),0xffffffff);
assert.equal(api.wide(0xffffffffffffffffn),0xffffffffffffffffn);
assert.equal(api.signed(-100n),-100n);
assert.throws(()=>api.wide(1),TypeError);
assert.throws(()=>api.add(1),TypeError);
assert.deepEqual(api.echo([0xffffffff,0xffffffffffffffffn]),[0xffffffff,0xffffffffffffffffn]);
assert.equal(api.add(1,2),3);
assert.equal(api.functions.then(),4);
assert.equal(api.functions.view(),7);
assert.equal(api.debugHooks(8),8);
assert.deepEqual(api.fields([255,-1,65535,-1,-1,-1,-1n,-1n]),[-1,255,-1,65535,-1,4294967295,-1n,18446744073709551615n]);
assert.equal(api.__proto__(),23);
const xs=Float32Array.of(1,2,3,4),vs=Float32Array.of(4,6,8,10);
api.update(xs,vs,xs.length,0.5);
assert.deepEqual([...xs],[3,5,7,9]);
// Intersecting views must see the writes of earlier iterations.
const overlap=Float32Array.of(1,2,3,4);
api.update(overlap.subarray(1),overlap.subarray(0,3),3,1);
assert.deepEqual([...overlap],[1,3,6,10]);
assert.throws(()=>api.inc(xs),TypeError);
const data=Uint32Array.of(9,10,11);
const [ptr,count]=api.inc(data);
assert.deepEqual([...data],[10,11,12]);
assert.equal(count,3);
assert.equal(api.inc(new Uint32Array())[1],0);
const direct=api.view(Uint32Array,ptr,count);
direct.set([2,4,6]);
api.inc(direct);
assert.deepEqual([...direct],[3,5,7]);
api.inc([ptr,count]);
assert.deepEqual([...direct],[4,6,8]);
const sp=api.instance.exports.stack_pointer;
const initial=sp.value;
for(let i=0;i<10;i++){
    assert.throws(()=>api.pick(4),WebAssembly.RuntimeError);
    assert.equal(sp.value,initial);
}
assert.equal(api.pick(0),3);
api.grow();
assert.equal(direct.byteLength,0);
assert.deepEqual([...api.view(Uint32Array,ptr,count)],[4,6,8]);
const bytes=readFileSync('physics.wasm');
for(const source of [bytes,new WebAssembly.Module(bytes),new URL('./physics.wasm',import.meta.url)]){
    const next=await create({source});
    assert.equal(next.add(2,5),7);
    assert.notEqual(api.memory,next.memory);
}
`, map[string][]byte{"physics.mjs": r.JS, "physics.wasm": r.Wasm})
}

func TestBindingsWithAllocatorAndHostException(t *testing.T) {
	t.Parallel()
	o := cupbokki.DefaultOptions()
	o.WasmFilename = "my #data%.wasm"
	r := compileBindings(t, `
import heap "heap.bokki";
import host "env" { void run(); }
export u8* allocate(u32 n) { return heap.allocate(n,8); }
export void touch(u8[] data) {
    i32[4] values;
    values[0]=1;
    data[0]=cast(u32,values[0]);
    host.run();
}
`, o)
	verify.Node(t, `
import assert from "node:assert/strict";
import create from "./glue.mjs";
const problem=new Error('host');
let fail=true;
const api=await create({imports:{env:{run(){
    if(fail)throw problem;
    assert.throws(()=>api.touch(Uint8Array.of(2)),/Reentrant/);
}}}});
const data=Uint8Array.of(2);
assert.throws(()=>api.touch(data),/setScratch/);
const address=api.allocate(8);
api.setScratch(address,8);
assert.throws(()=>api.touch(new Uint8Array(9)),/setScratch/);
const sp=api.instance.exports.stack_pointer;
const prev=sp.value;
assert.throws(()=>api.touch(data),e=>e===problem);
assert.equal(sp.value,prev);
assert.equal(data[0],2);
assert.equal(api.view(Uint8Array,address,1)[0],1);
fail=false;
api.touch(data);
assert.equal(data[0],1);
`, map[string][]byte{"glue.mjs": r.JS, "my #data%.wasm": r.Wasm})
}

func TestBindingsNoPartialFilesOnError(t *testing.T) {
	t.Parallel()
	o := cupbokki.DefaultOptions()
	o.EmitTypeScript = true
	r := cupbokki.CompileBokki([]byte("export void invalid(){ missing(); }"), o)
	if r.Ok || r.JS != nil || r.TypeScript != nil {
		t.Fatal("bindings returned on failure")
	}
}

func TestBindingsDebugSourceContract(t *testing.T) {
	o := cupbokki.DefaultOptions()
	o.EmitTypeScript = true
	for _, debug := range []bool{false, true} {
		o.Debug = debug
		r := cupbokki.CompileBokki([]byte("export u32 debugHooks(){return 1;}"), o)
		if !r.Ok || strings.Contains(string(r.TypeScript), "WebAssembly.Module") == debug ||
			strings.Contains(string(r.TypeScript), "interface DebugLocation") != debug {
			t.Fatalf("debug=%t: %v, %s", debug, r.Diagnostics, r.TypeScript)
		}
	}
}
