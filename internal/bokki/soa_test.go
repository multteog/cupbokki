package bokki

import (
	"strings"
	"testing"
)

const soaSource = `
struct Point { f32 x; f32 y; }
struct Pair { u32 x; u32 y; }
struct Triple { u32 x; u32 y; u32 z; }
struct Quad { u32 x; u32 y; u32 z; u32 w; }
struct Wide { f64 x; f64 y; }
struct Long { u64 x; u64 y; }
export void norm(f32* d, Point* s, u32 n) {
 u32 i=0;while(i<n){d[i]=s[i].x*s[i].x+s[i].y*s[i].y;i+=1;}
}
export void pair(u32* d, Pair* s, i32 i, i32 n) {
 while(i<n){d[i]=s[i].y-3*s[i].x;i+=1;}
}
export void triple(u32* d, Triple* s, u32 i, u32 n) {
 while(i<n){d[i]=s[i].z+s[i].x*2-s[i].y;i+=1;}
}
export void quad(u32* d, Quad* s, u32 i, u32 n) {
 while(i<n){d[i]=s[i].w+s[i].x*2-s[i].z+s[i].y;i+=1;}
}
export void wide(f64* d, Wide* s, u32 n) {
 u32 i=0;while(i<n){d[i]=s[i].x/s[i].y;i+=1;}
}
export void longPair(u64* d, Long* s, u32 n) {
 u32 i=0;while(i<n){d[i]=s[i].x^s[i].y;i+=1;}
}
export u32 dot(Pair* s,u32 n,u32 seed) {
 u32 i=0;while(i<n){seed+=s[i].x*s[i].y;i+=1;}return seed;
}
export void sparse(u32* d, Pair* s, u32 n) {
 u32 i=0;while(i<n){d[i]=s[i].x*s[i].x;i+=1;}
}
export void mixed(u32* d, Pair* a, Pair* b,u32 n) {
 u32 i=0;while(i<n){d[i]=a[i].x+b[i].y;i+=1;}
}
export void shortLoop(u32* d, Pair* s) {
 u32 i=0;while(i<8){d[i]=s[i].x+s[i].y;i+=1;}
}
export void dependent(u32* d, Pair* s, u32 n) {
 u32 i=1;while(i<n){d[i]=s[i].x+d[i-1]+s[i].y;i+=1;}
}
`

func TestSoASelection(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	reports := map[string]bool{}
	opts.ReportLoop = func(d LoopDecision) { reports[d.Function] = d.SoA && d.Vectorized }
	code := listingsOf(t, soaSource, opts)
	for name, want := range map[string]int{"norm": 2, "pair": 2, "triple": 6, "quad": 8, "wide": 2, "longPair": 2, "dot": 2, "sparse": 0, "mixed": 0, "shortLoop": 0, "dependent": 0} {
		if got := strings.Count(code[name], "i8x16.shuffle"); got != want || reports[name] != (want != 0) {
			t.Errorf("%s: %d shuffles, reported %t: %s", name, got, reports[name], code[name])
		}
	}
	for _, variant := range []Options{{}, {OptimizeLoops: true, Shrink: true}, {OptimizeLoops: true, Safe: true}} {
		variant.MemoryPages = testMemoryPages
		for name, body := range listingsOf(t, soaSource, variant) {
			if strings.Contains(body, "i8x16.shuffle") {
				t.Errorf("unexpected SoA conversion in %s", name)
			}
		}
	}
}

func TestSoAExecution(t *testing.T) {
	runProgramWith(t, soaSource, Options{OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const buf=exports.memory.buffer, view=new DataView(buf);
const bytes=new Uint8Array(buf,512,1024);
const cases=[
 [exports.pair,2,(x,y)=>y-3*x],
 [exports.triple,3,(x,y,z)=>z+2*x-y],
 [exports.quad,4,(x,y,z,w)=>w+2*x-z+y]
];
for(const [fn,width,apply] of cases){
 for(const delta of [-97,-4,-1,0,1,4,8,13,36,96,384]){
  for(const start of [0,1,3]){
   for(const n of [0,1,3,4,5,8,15,20]){
    for(let j=0;j<bytes.length;j++)bytes[j]=(j*11+33)^j;
    const want=bytes.slice(), ref=new DataView(want.buffer), s=257, d=s+delta;
    for(let i=start;i<n;i++){
     const fields=Array.from({length:width},(_,k)=>ref.getUint32(s+(i*width+k)*4,true));
     ref.setUint32(d+i*4,apply(...fields),true);
    }
    fn(d+512,s+512,start,n);
    assert.deepEqual(bytes,want);
   }
  }
 }
}

for(const n of [0,1,2,3,4,9,16,17]){
 const x=new Float32Array(buf,2048,48),y=new Float32Array(buf,3072,32);
 for(let i=0;i<x.length;i++) x[i]=(i-4)/13;
 exports.norm(3072,2048,n);
 for(let i=0;i<n;i++){
  const a=x[2*i], b=x[2*i+1], f=Math.fround;
  assert.equal(y[i],f(f(a*a)+f(b*b)));
 }
 const s=new Float64Array(buf,2048,48),d=new Float64Array(buf,3072,32);
 for(let i=0;i<s.length;i++)s[i]=(i-3)/19;
 exports.wide(3072,2048,n);
 for(let i=0;i<n;i++) assert.equal(d[i],s[2*i]/s[2*i+1]);
 const sx=new BigUint64Array(buf,2048,48),dx=new BigUint64Array(buf,3072,32);
 exports.longPair(3072,2048,n);
 for(let i=0;i<n;i++)assert.equal(dx[i],sx[2*i]^sx[2*i+1]);
 const u=new Uint32Array(buf,2048,48);
 let acc=123;
 for(let i=0;i<n;i++)acc=(acc+Math.imul(u[2*i],u[2*i+1]))|0;
 assert.equal(exports.dot(2048,n,123),acc);
}
// Both a failed address proof and the tail preserve scalar order.
const end=buf.byteLength;
for(let i=0;i<16;i++)view.setUint32(2048+4*i,i+1,true);
assert.throws(()=>exports.pair(end-12,2048,0,8),WebAssembly.RuntimeError);
assert.deepEqual([...new Int32Array(buf,end-12,3)],[-1,-5,-9]);
for(let i=0;i<7;i++)view.setUint32(end-28+4*i,i+1,true);
new Int32Array(buf,3072,4).fill(7);
assert.throws(()=>exports.pair(3072,end-28,0,8),WebAssembly.RuntimeError);
assert.deepEqual([...new Int32Array(buf,3072,4)],[-1,-5,-9,7]);
exports.pair(-1,-1,0,0);
exports.pair(3076,2056,-1,6);
assert.equal(view.getInt32(3072,true),-1);
exports.triple(3072,2048,0x40000000,0x40000008);
for(let i=0;i<5;i++)assert.equal(view.getUint32(3072+i*4,true),3+6*i);
`)
}

func TestSoAProofsAndBudget(t *testing.T) {
	const source = `
struct Pair { u32 x; u32 y; }
Pair[64] src;
u32[64] dst;
export void pack(Pair* a,u32 n){
 u32 i=0;while(i<n){cast(u32*,a)[i]=a[i].x*a[i].y;i+=1;}
}
export u32 fixed(){
 u32 i=0;while(i<64){src[i].x=i;src[i].y=i+17;i+=1;}
 i=0;while(i<64){dst[i]=src[i].x+src[i].y;i+=1;}
 return dst[63];
}
export void capped(Pair* a,u32* b,u32 n){
 u32 i=0;
 while(i<n){b[i]=a[i].x+a[i].y;i+=1;}
 i=0;while(i<n){b[i]=a[i].x-a[i].y;i+=1;}
 i=0;while(i<n){b[i]=a[i].x*a[i].y;i+=1;}
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	for name, checks := range map[string]int{"fixed": 0, "pack": 1} {
		if got := strings.Count(code[name], "memory.size"); got != checks || strings.Count(code[name], "i8x16.shuffle") != 2 {
			t.Errorf("%s: expected %d range checks: %s", name, checks, code[name])
		}
	}
	if count := strings.Count(code["capped"], "i8x16.shuffle"); count == 0 || count >= 6 {
		t.Error(code["capped"])
	}
	runProgramWith(t, source, opts, "", `
assert.equal(exports.fixed(),143);
const data=new Uint32Array(exports.memory.buffer,1024,128);
for(let i=0;i<64;i++) data[i]=i+1;
const initial=data.slice();
exports.pack(1024,31);
for(let i=0;i<31;i++)assert.equal(data[i],initial[2*i]*initial[2*i+1]);
assert.deepEqual(data.slice(31),initial.slice(31));
data.set(initial);
exports.capped(1024,1280,31);
for(let i=0;i<31;i++)assert.equal(data[64+i],initial[2*i]*initial[2*i+1]);
`)
}
