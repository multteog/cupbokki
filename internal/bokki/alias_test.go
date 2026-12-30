package bokki

import (
	"strings"
	"testing"
)

func TestAliasRangeWrap(t *testing.T) {
	for _, tc := range []struct {
		a, n, b, m uint32
		apart      bool
	}{
		{0, 4, 4, 4, true}, {0, 4, 3, 1, false}, {3, 1, 0, 4, false},
		{0xfffffffc, 4, 0, 4, true}, {0xfffffffd, 4, 0, 1, false},
		{0, 4, 0xffffffff, 2, false}, {0xffffffff, 16, 15, 4, true},
	} {
		if disjointBytes(tc.a, tc.n, tc.b, tc.m) != tc.apart || disjointBytes(tc.b, tc.m, tc.a, tc.n) != tc.apart {
			t.Errorf("unexpected overlap classification for %+v", tc)
		}
	}
}

func TestSSAForwardingAndAliasBarriers(t *testing.T) {
	const source = `
export u32 independent(u32* x,u32 i){
 u32 before=x[i]; x[i+1]=9; return before+x[i];
}
export u32 assigned(u32* x,u32 i,u32 v){
 x[i]=v; x[i+1]=77; v+=2; return v+x[i];
}
export u32 direct(u32* x,u32 v) {
 x[0]=v;x[1]=2;return x[0]+x[1];
}
export u32 mutable(u32* x,u32 i){
 u32 before=x[i]; before+=1;return before+x[i];
}
export u32 uncertain(u32* x,u32* y,u32 i){
 u32 before=x[i]; y[i]=10; return before+x[i];
}
export u32 overlap(u32* x,u32 i){
 u32 before=x[i]; u8* bytes=cast(u8*,x);
 bytes[i*4+1]=3;return before+x[i];
}
export u32 changed(u32* x,u32 i){
 u32 before=x[i]; i+=1;return before+x[i];
}
export u32 bulk(u32* x,u32 i) {
 u32 before=x[i]; memory.fill(x+i,0,4);return before+x[i];
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	for name, want := range map[string]int{"independent": 1, "assigned": 0, "direct": 0, "uncertain": 2, "overlap": 2, "changed": 2, "bulk": 2} {
		if strings.Count(code[name], "i32.load") != want {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	runProgramWith(t, source, opts, "", `
const buf=exports.memory.buffer,x=new Uint32Array(buf,1024,12);
x.fill(1);
assert.equal(exports.independent(1024,0),2);
assert.equal(exports.independent(1024,0x40000000),2);
assert.equal(x[1],9);
assert.equal(exports.assigned(1024,0,5),12);
assert.equal(exports.uncertain(1024,1024,0),15);
assert.equal(exports.uncertain(1024,1032,1),154);
assert.equal(exports.overlap(1024,0),788);
assert.equal(exports.changed(1024,0),855);
assert.equal(exports.bulk(1024,0),778);
assert.equal(exports.direct(1024,123),125);
assert.equal(exports.mutable(1024,0),247);
const end=buf.byteLength-4;
assert.throws(()=>exports.assigned(end,0,55),WebAssembly.RuntimeError);
assert.equal(new Uint32Array(buf,end,1)[0],55);
`)
}

func TestInductionScaledIndex(t *testing.T) {
	const source = `
export u32 step(u32* a,u32* b,u32* c,u32* d,u32* e,u32* f,u32* g,u32* h,u32 i,u32 n){
 u32 s=0;
 while(i<n){s+=a[i]+b[i]+c[i]+d[i]+e[i]+f[i]+g[i]+h[i];i+=2;}
 return s;
}
export u32 reset(u32* a,u32* b,u32* c,u32* d,u32* e,u32* f,u32* g,u32* h,u32 i,u32 n){
 u32 s=0;
 while(i<n){
  if(i==1){i=3;}
  s+=a[i]+b[i]+c[i]+d[i]+e[i]+f[i]+g[i]+h[i];
  i+=2;
 }
 return s;
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	if strings.Count(code["step"], "i32.shl") != 1 {
		t.Error(code["step"])
	}
	runProgramWith(t, source, opts, "", `
const buf=exports.memory.buffer,x=new Uint32Array(buf,1024,128);
for(let i=0;i<x.length;i++)x[i]=i+1;
const p=Array.from({length:8},(_,i)=>1024+4*i);
for(const start of [0,1,3,8,0x40000001]){
 for(const n of [0,1,5,9,18]){
  const end=(start&0x40000000)+n;
  let sum=0;
  for(let i=start;i<end;i+=2)for(let j=0;j<8;j++)sum+=x[(i&0x3fffffff)+j];
  assert.equal(exports.step(...p,start,end),sum);
 }
}
assert.equal(exports.reset(...p,1,5),60);
assert.equal(exports.step(...Array(8).fill(-1),4,0),0);
assert.throws(()=>exports.step(...Array(8).fill(-1),0,4),WebAssembly.RuntimeError);
`)
}
