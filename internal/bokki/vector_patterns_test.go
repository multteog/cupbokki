package bokki

import (
	"strings"
	"testing"
)

const vectorPatterns = `export void nested(f32* a,f32* b,u32 w,u32 h){
 u32 y=0;while(y<h){u32 x=0;while(x<w){u32 i=y*w+x; a[i]=b[i]*3.0+1.0; x+=1;}y+=1;}
}
export void cond(f32* a,f32* b,u32 n){u32 i=0;while(i<n){if(b[i]>0.0){a[i]=b[i]*2.0;}else{a[i]=1.0;}i+=1;}}
export void mask(i32* a,i32* b,u32 n){u32 i=0;while(i<n){if(b[i]>0){a[i]=b[i]*2;}i+=1;}}
export void gather(i32* a,i32* b,u32* ix,u32 n){u32 i=0;while(i<n){a[i]=b[ix[i]&255]*3+2;i+=1;}}
export i32 sum(i32* b,u32* ix,u32 n){u32 i=0;i32 s=0;while(i<n){s+=b[ix[i]]*3+2;i+=1;}return s;}

export void small(i32* a,i32* b,u32* ix){
 u32 i=0;while(i<4){a[i]=b[ix[i]&15]*3+2;i+=1;}
}
export void floatTable(f32* a,f32* b,u32* ix,u32 n){
 u32 i=0;while(i<n){a[i]=b[ix[i]&255]*3.0+2.0;i+=1;}
}
export void unsafeTable(f32* a,f32* b,u32* ix,u32 n){
 u32 i=0;while(i<n){a[i]=b[ix[i]]*3.0+2.0;i+=1;}
}
export void splitDest(i32* a,i32* b,u32 n){
 u32 i=0;while(i<n){if(b[i]>0){a[i]=2;}else{b[i]=1;}i+=1;}
}
export u32 live(i32* a,i32* b,u32 n,u32 row){
 u32 i=0;u32 k=0;while(i<n){k=row+i;a[k]=b[k]*2;i+=1;}return k;
}
export void doubles(f64* a,f64* b,u32 n){
 u32 i=0;while(i<n){if(b[i]<=0.0){a[i]=b[i];}else{a[i]=1.0;}i+=1;}
}
`

func TestVectorPatterns(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	listings := listingsOf(t, vectorPatterns, opts)
	for name, op := range map[string]string{"nested": "f32x4.mul", "cond": "f32x4.gt", "mask": "v128.bitselect", "doubles": "f64x2.le", "gather": "v128.load32_lane", "sum": "v128.load32_lane", "floatTable": "v128.load32_lane"} {
		if !strings.Contains(listings[name], op) {
			t.Errorf("%s missing %s: %s", name, op, listings[name])
		}
	}
	for _, name := range []string{"small", "unsafeTable", "splitDest", "live"} {
		if strings.Contains(listings[name], "v128") {
			t.Errorf("unexpected SIMD: %s", listings[name])
		}
	}
	opts.Shrink = true
	for name, body := range listingsOf(t, vectorPatterns, opts) {
		if strings.Contains(body, "v128") {
			t.Errorf("size policy: %s: %s", name, body)
		}
	}
}

func TestVectorPatternExecution(t *testing.T) {
	runProgramWith(t, vectorPatterns, Options{OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const buf=exports.memory.buffer, end=buf.byteLength;
const a=1024,b=4096,c=8192;
const x=new Int32Array(buf,a,256),y=new Int32Array(buf,b,256),ix=new Uint32Array(buf,c,256);
const f=new Float32Array(buf,a,256),g=new Float32Array(buf,b,256);
for(const n of [0,1,3,4,5,8,19,64]){
 for(let i=0;i<256;i++){g[i]=i%7-3;ix[i]=i*23%256}
 f.fill(-11);exports.nested(a,b,n,3)
 for(let i=0;i<=3*n;i++)assert.equal(f[i],i<3*n?g[i]*3+1:-11)
 exports.floatTable(a,b,c,n)
 for(let i=0;i<n;i++)assert.equal(f[i],g[ix[i]]*3+2)
 g.set([NaN,0,-0,Infinity,-Infinity,2,-1,3])
 exports.cond(a,b,n)
 for(let i=0;i<n;i++)assert.equal(f[i],g[i]>0?g[i]*2:1)
 const d=new Float64Array(buf,b,64),r=new Float64Array(buf,a,64)
 d.set([NaN,-0,-2,3]);exports.doubles(a,b,n)
 for(let i=0;i<n;i++)assert.equal(r[i],d[i]<=0?d[i]:1)
 for(let i=0;i<256;i++)y[i]=Math.imul(i,123456789)
 x.fill(-11);exports.mask(a,b,n)
 for(let i=0;i<n;i++)assert.equal(x[i],y[i]>0?y[i]*2|0:-11)
 let s=0;for(let i=0;i<n;i++)s=(s+y[ix[i]]*3+2)|0
 assert.equal(exports.sum(b,c,n),s)
 for(let i=0;i<n;i++)ix[i]+=256
 exports.gather(a,b,c,n)
 for(let i=0;i<n;i++)assert.equal(x[i],y[ix[i]&255]*3+2|0)
 assert.equal(exports.live(a,b,n,3),n?n+2:0)
}
// Partial-byte overlap with an indirect read, including a forward dependence.
for(const delta of [-1,0,1,4,8]){
 const bytes=new Uint8Array(buf,b-8,1040)
 for(let i=0;i<bytes.length;i++)bytes[i]=i
 ix.fill(0)
 const ref=bytes.slice(),v=new DataView(ref.buffer)
 for(let i=0;i<17;i++)v.setInt32(8+delta+i*4,v.getInt32(8,true)*3+2,true)
 exports.gather(b+delta,b,c,17)
 assert.deepStrictEqual(bytes,ref)
}
// No speculative traps for masked-off writes. A real trap must leave the prefix.
y.fill(-1);exports.mask(end,b,16)
y.fill(1);assert.throws(()=>exports.mask(end-4,b,16),WebAssembly.RuntimeError)
assert.equal(new Int32Array(buf,end-4)[0],2)
ix.fill(0);ix[2]=1;x.fill(0)
assert.throws(()=>exports.gather(a,end-4,c,16),WebAssembly.RuntimeError)
assert.deepStrictEqual([...x.slice(0,3)],[8,8,0])
assert.throws(()=>exports.sum(end-4,c,16),WebAssembly.RuntimeError)
`)
}
