package bokki

import (
	"strings"
	"testing"
)

const slpSource = `
export void blend(i32* d,u32 i,i32 m,i32 a) {
 d[i]=d[i]*m+a;
 d[i+1]=d[i+1]*m+a;
 d[i+2]=d[i+2]*m+a;
 d[i+3]=d[i+3]*m+a;
}
export void scale(i32* d,i32* x,i32 m,i32 a) {
 d[0]=x[0]*m+a;
 d[1]=x[1]*m+a;
 d[2]=x[2]*m+a;
 d[3]=x[3]*m+a;
}
export void inplace(f32* d,f32 f) {
 d[0]=d[0]*f+1.0;
 d[1]=d[1]*f+2.0;
 d[2]=d[2]*f+3.0;
 d[3]=d[3]*f+4.0;
}
export void fixed(f64 amount) {
 cast(f64*,1024)[0]=cast(f64*,1040)[0]+amount;
 cast(f64*,1024)[1]=cast(f64*,1040)[1]+amount;
}
export void partial(i32* d) {
 d[1]=d[0]+1;
 d[2]=d[1]+1;
 d[3]=d[2]+1;
 d[4]=d[3]+1;
}
export void gap(i32* d) {
 d[0]=d[0]+3;
 d[1]=d[1]+3;
 d[3]=d[3]+3;
 d[4]=d[4]+3;
}
export void divide(i32* d,i32 x) {
 d[0]=x/d[0];
 d[1]=x/d[1];
 d[2]=x/d[2];
 d[3]=x/d[3];
}
`

func TestSLP(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, slpSource, opts)
	for name, op := range map[string]string{"blend": "i32x4.mul", "scale": "i32x4.mul", "inplace": "f32x4.add", "fixed": "f64x2.add"} {
		if !strings.Contains(code[name], op) || !strings.Contains(code[name], "v128.store") {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	if strings.Contains(code["fixed"], "memory.size") {
		t.Error(code["fixed"])
	}
	if strings.Count(code["blend"], "i32.const 2; i32.shl") != 1 || strings.Contains(code["blend"], "i64.extend") {
		t.Error("did not share the guarded address", code["blend"])
	}
	for _, name := range []string{"gap", "partial", "divide"} {
		if strings.Contains(code[name], "v128") {
			t.Error(code[name])
		}
	}
	for _, mode := range []Options{{}, {OptimizeLoops: true, Shrink: true}, {OptimizeLoops: true, Safe: true}} {
		if listing := listingsOf(t, slpSource, mode)["scale"]; strings.Contains(listing, "v128") {
			t.Error(listing)
		}
	}
	runProgramWith(t, slpSource, opts, "", `
const buf=exports.memory.buffer, bytes=new Uint8Array(buf,1024,128);
for(let delta=-17;delta<=17;delta++){
 for(let i=0;i<bytes.length;i++)bytes[i]=i*13+7;
 const ref=bytes.slice(), v=new DataView(ref.buffer);
 for(let j=0;j<16;j+=4)v.setInt32(48+delta+j,Math.imul(v.getInt32(48+j,true),17)-101,true);
 exports.scale(1072+delta,1072,17,-101);
 assert.deepEqual(bytes,ref);
}
const f=new Float32Array(buf,1024,4);
f.set([1,-2,0,1e-20]);exports.inplace(1024,3);
assert.deepEqual([...f],[4,-4,3,4]);
const q=new Float64Array(buf,1024,4);q.set([0,0,2.25,3.5]);
exports.fixed(1.5);assert.deepEqual([...q],[3.75,5,2.25,3.5]);
const a=new Int32Array(buf,1024,5);a.set([1,2,3,4,5]);
const tail=new Int32Array(buf,buf.byteLength-12,3);
exports.blend(1028,-1,3,-1);
assert.deepEqual([...a],[2,5,8,11,5]);
tail.set([1,2,3]);
assert.throws(()=>exports.blend(tail.byteOffset-4,1,3,-1),WebAssembly.RuntimeError);
assert.deepEqual([...tail],[2,5,8]);
a.set([1,2,3,4,5]);
tail.fill(-1);
assert.throws(()=>exports.scale(tail.byteOffset,1024,2,1),WebAssembly.RuntimeError);
assert.deepEqual([...tail],[3,5,7]);
assert.throws(()=>exports.scale(1024,tail.byteOffset,2,1),WebAssembly.RuntimeError);
assert.deepEqual([...a],[7,11,15,4,5]);
exports.partial(1024);assert.deepEqual([...a],[7,8,9,10,11]);
const exact=new Int32Array(buf,buf.byteLength-16,4);
exact.set([1,2,3,4]);
exports.blend(exact.byteOffset,0,3,-1);
assert.deepEqual([...exact],[2,5,8,11]);
a[2]=0;assert.throws(()=>exports.divide(1024,56),WebAssembly.RuntimeError);
assert.deepEqual([...a],[8,7,0,10,11]);
`)
}
