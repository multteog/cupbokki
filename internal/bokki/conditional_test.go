package bokki

import (
	"strings"
	"testing"
)

const predicatedLoops = `
export void choose(i32* dst, i32* x, i32* y, u32 n){
 u32 i=0;
 while(i<n){dst[i]=i32.select(x[i],y[i],x[i]<y[i]); i+=1;}
}
export void unsignedPick(u32* dst,u32* x,u32* y,u32 n){
 u32 i=0;while(i<n){dst[i]=u32.select(x[i],y[i],x[i]>=y[i]);i+=1;}
}
export void counts(i32* dst,i32* x,u32 n) {
 u32 i=0;while(i<n){dst[i]=i32.popcnt(x[i]);i+=1;}
}
export void mask(i32* dst, i32* x, i32* m) {
 i32x4 v=i32x4.load(x);
 i32x4.store(dst,v128.bitselect(v,i32x4.splat(0),i32x4.load(m)));
}
export i32 branch(i32 x, i32 n) {
 i32 i=0;while(i<n){
  if (i<x){x-=2;}
  if (x==0){x=7;}else{x+=1;}
  i+=1;
 }
 return x;
}
export i32 lazy(i32* x,i32 k,i32 n) {
 i32 i=0;i32 s=3;
 while(i<n){
  if(i<k){s=x[i];}else{s+=1;}
  if(i>k){s=10/k;}else{s-=1;}
  i+=1;
 }
 return s;
}
export void repeat(f32* x,f32* y,u32 n,f32 a,f32 b) {
 u32 i=0;while(i<n){
  x[i]=x[i]*(a*b)+y[i]*(a*b); i+=1;
 }
}
`

func TestPredicatedLoops(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, predicatedLoops, opts)
	for name, op := range map[string]string{"choose": "i32x4.lt_s", "unsignedPick": "i32x4.ge_u", "counts": "i8x16.popcnt", "branch": "select"} {
		if !strings.Contains(code[name], op) {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	if !strings.Contains(code["mask"], "v128.and") {
		t.Error(code["mask"])
	}
	if strings.Contains(code["lazy"], "select") {
		t.Error(code["lazy"])
	}
	if strings.Count(code["repeat"], "f32.mul") != 3 {
		t.Error(code["repeat"])
	}
	runProgramWith(t, predicatedLoops, opts, "", `
const mem=exports.memory.buffer;
const a=new Int32Array(mem,1024,64),b=new Int32Array(mem,2048,64),d=new Int32Array(mem,3072,64);
for(let i=0;i<64;i++){a[i]=Math.imul(i,0x9e3779b1);b[i]=~a[i]}
for(const n of [0,1,3,4,5,8,19,63]){
 for(const [fn,ref] of [[exports.choose,Math.min],[exports.unsignedPick,(x,y)=>Math.max(x>>>0,y>>>0)|0]]){
  d.fill(23);fn(3072,1024,2048,n);
  for(let i=0;i<64;i++)assert.equal(d[i],i<n?ref(a[i],b[i]):23)
 }
 exports.counts(3072,1024,n);
 for(let i=0;i<n;i++)assert.equal(d[i],(a[i]>>>0).toString(2).replaceAll('0','').length);
 let x=7;for(let i=0;i<n;i++){if(i<x)x-=2;x=x===0?7:x+1}
 assert.equal(exports.branch(7,n),x)
}
b.set([0,-1,0x55555555,0x01234567]);
exports.mask(3072,1024,2048);
for(let i=0;i<4;i++)assert.equal(d[i],a[i]&b[i]);
const ref=a.slice();
for(let i=0;i<20;i++)ref[i+1]=Math.min(ref[i],b[i]);
exports.choose(1028,1024,2048,20);
assert.deepEqual(a,ref);
assert.equal(exports.lazy(-1,0,1),3);
assert.throws(()=>exports.lazy(-1,0,2),WebAssembly.RuntimeError);
assert.throws(()=>exports.lazy(-1,1,1),WebAssembly.RuntimeError);
`)
}

func TestCountdownFill(t *testing.T) {
	const source = `
 export u32 fill(u32* d,u32 i,u32 n,u32 v){
  while(n>0){d[i]=v;i+=1;n-=1;}return i+n;
 }
 export u32 bytes(u8* d,u32 i,u32 n,u32 v){
  while(n>0){d[i]=v;i+=1;n-=1;}return i+n;
 }
 export u32 doubles(f64* d,u32 i,u32 n,f64 v){
  while(n>0){d[i]=v;i+=1;n-=1;}return i+n;
 }
 export void changing(u32* d,u32 i,u32 n){
  while(n>0){d[i]=n;i+=1;n-=1;}
 }
 export void signed(i32* d,u32 i,i32 n){
  while(n>0){d[i]=99;i+=1;n-=1;}
 }
 `
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	for _, name := range []string{"fill", "bytes", "doubles"} {
		body := code[name]
		if !strings.Contains(body, "v128.store") || strings.Count(body, "memory.size") != 1 || strings.Index(body, "memory.size") > strings.Index(body, "loop") {
			t.Errorf("%s: expected one span check before the loop: %s", name, body)
		}
	}
	if strings.Contains(code["changing"], "v128") || strings.Contains(code["signed"], "v128") {
		t.Error(code)
	}
	runProgramWith(t, source, opts, "", `
const buf=exports.memory.buffer;
const a=new Uint32Array(buf,1024,100);
for(let n=0;n<68;n++){
 a.fill(99);assert.equal(exports.fill(1024,2,n,42),2+n);
 assert.ok(a.every((v,i)=>v===(i>=2&&i<2+n?42:99)));
}
exports.changing(1024,0,8);assert.deepEqual([...a.slice(0,8)],[8,7,6,5,4,3,2,1]);
exports.signed(-1,0,-1);
assert.equal(exports.fill(-1,7,0,0),7);
exports.fill(-4,257,8,11);assert.ok(a.slice(0,8).every(x=>x===11));
const tail=new Uint32Array(buf,buf.byteLength-28,7);tail.fill(0);
assert.throws(()=>exports.fill(buf.byteLength-28,0,12,7),WebAssembly.RuntimeError);
assert.ok(tail.every(v=>v===7));
// One byte short of a second batch. Scalar stores must reach the end.
const last=new Uint8Array(buf,buf.byteLength-31,31);
last.fill(0);
assert.throws(()=>exports.bytes(last.byteOffset,0,32,0x1fe),WebAssembly.RuntimeError);
assert.ok(last.every(x=>x===254));
const edge=new Float64Array(buf,buf.byteLength-40,5);
assert.equal(exports.doubles(edge.byteOffset,0,5,-3.25),5);
assert.ok(edge.every(x=>x===-3.25));
// A huge count must not truncate to a short span.
assert.throws(()=>exports.doubles(edge.byteOffset,0,0x20000004,5),WebAssembly.RuntimeError);
assert.ok(edge.every(x=>x===5));
const oldEnd=buf.byteLength;
exports.memory.grow(1);
assert.equal(exports.bytes(oldEnd-31,0,33,42),33);
assert.ok(new Uint8Array(exports.memory.buffer,oldEnd-31,33).every(x=>x===42));
`)
}

// The high field must trap even when the predicate chooses the low one.
func TestSelectNext(t *testing.T) {
	const src = `
struct Node {i32 left; i32 right;}
export i32 walk(Node* p, i32 x, u32 n) {
 while(n>0){n-=1; x=i32.select(p.left,p.right,x==1); continue;}
 return x;
}
export i32 reverse(Node* p, i32 x, u32 n) {
 while(n>0){n-=1; x=i32.select(p.right,p.left,x); continue;}
 return x;
}
export i32 separate(Node* p,Node* q,i32 x,u32 n) {
 while(n>0){n-=1; x=i32.select(p.left,q.right,x); continue;}
 return x;
}
export i32 side(Node* p,i32 x,u32 n) {
 while(n>0){n-=1; x=i32.select(p.left,p.right,11/x); continue;}
 return x;
}
`
	for _, opts := range []Options{{}, {OptimizeLoops: true}, {Shrink: true}, {Unoptimized: true}, {OptimizeLoops: true, Safe: true}} {
		opts.MemoryPages = testMemoryPages
		code := listingsOf(t, src, opts)
		for _, name := range []string{"walk", "reverse", "separate", "side"} {
			want := opts.Unoptimized || opts.Safe || opts.Shrink || name == "separate" || name == "side"
			if strings.Contains(code[name], "select") != want {
				t.Errorf("%s: want select=%t: %s", name, want, code[name])
			}
		}
		if opts.Safe || opts.Shrink || opts.Unoptimized {
			continue
		}
		runProgramWith(t, src, opts, "", `
const buf=exports.memory.buffer, data=new DataView(buf), p=buf.byteLength-8;
for(const base of [p,p-1]){
 data.setInt32(base,0,true);
 data.setInt32(base+4,1,true);
 assert.equal(exports.walk(base,1,1),0);
 assert.equal(exports.walk(base,1,2),1);
 assert.equal(exports.walk(base,-1,1),1);
 assert.equal(exports.reverse(base,0,1),0);
 assert.equal(exports.reverse(base,-1,1),1);
}
for(const bad of [p+1,p+4,-4,-1]){
 assert.equal(exports.walk(bad,1,0),1);
 assert.throws(()=>exports.walk(bad,1,1),WebAssembly.RuntimeError);
 assert.throws(()=>exports.reverse(bad,0,1),WebAssembly.RuntimeError);
 assert.throws(()=>exports.separate(p,bad,1,1),WebAssembly.RuntimeError);
}
assert.throws(()=>exports.side(p,0,1),WebAssembly.RuntimeError);
`)
	}
}
