package bokki

import "testing"

func TestCheckedMemory(t *testing.T) {
	const source = `
struct Pair { i32 x; i32 y; }
i32[3] items;
i32 calls=0;
i32 next(){calls+=1;return 1;}
export i32 once(){items[next()]+=1;return calls;}
export i32 array(i32 i){items[i]=7;return items[i];}
export i32 local(u32 i){i32[2] a; a[i]=5;return a[i];}
export i32 view(i32[] a, i32 i){return a[i];}
export i32 made(i32* p,u32 n,u32 i){return slice(p,n)[i];}
export i32 read(i32* p,u32 i){return p[i];}
export i32 field(Pair* p){return p.y;}
export void write(i32* p){*p=42;}
export void splat(f32* p,f32x4* dest){*dest=f32x4.load_splat(p);}
export void fill(u8* p){memory.fill(p,0,4);}
export u32 literal(u32 i){return "abc"[i];}
`
	runProgramWith(t, source, Options{Safe: true, OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const e=exports;
const trap=fn=>assert.throws(fn,WebAssembly.RuntimeError);
assert.equal(e.once(),1);
assert.equal(e.array(2),7);
assert.equal(e.local(1),5);
trap(()=>e.array(3));trap(()=>e.array(-1));trap(()=>e.local(2));
e.write(1024);
assert.equal(e.read(1024,0),42);
assert.equal(e.view(1024,1,0),42);
assert.equal(e.made(1024,1,0),42);
assert.equal(e.literal(2),99);
trap(()=>e.literal(3));trap(()=>e.view(1024,1,1));trap(()=>e.made(1024,0,0));
trap(()=>e.view(0,2,1));trap(()=>e.read(0,1));trap(()=>e.read(1024,0x40000000));
trap(()=>e.read(-4,2));trap(()=>e.write(0));trap(()=>e.field(0));trap(()=>e.fill(0));trap(()=>e.splat(0,2048));
assert.equal(e.read(1024,0),42);
`)
}
