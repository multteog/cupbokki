package bokki

import (
	"strings"
	"testing"
)

const loopSource = `
export void add(f32* dst, f32* x, f32* y, u32 n, f32 a, f32 b) {
 u32 i = 0; while (i < n) { dst[i] = x[i]*(a*b)+y[i]; i += 1; }
}
export void copyPlus(i32* dst, i32* src, i32 i, i32 n) {
 while (i<n){ dst[i] = src[i]+5; i+=1; }
}
export void scale(f64* dst, u32 n, f64 a) {
 u32 i=0; while(i<n){dst[i]=dst[i]*a; i+=1;}
}
export void wide(i64* dst, u32 n, i64 a) {
 u32 i=0; while(i<n){dst[i]=dst[i]+a; i+=1;}
}
export void bytes(u8* dst, u32 n, u32 a) {
 u32 i=0; while(i<n){dst[i]=dst[i]^a; i+=1;}
}
export void shorts(u16* dst, u32 n, u32 a) {
 u32 i=0; while(i<n){dst[i]=dst[i]+a; i+=1;}
}
export i32 nested(i32 rows, i32 width, i32 factor) {
 i32 result=0;
 while(rows>0){
  i32 col=0;
  while(col<width){result+=rows*factor+col;col+=1;}
  rows-=1;
 }
 return result;
}
export i32 divide(i32 n,i32 a,i32 b){
 i32 s=0;while(n>0){s+=a/b;n-=1;}return s;
}
i32 state=0;
void advance(){state+=1;}
export i32 changing(i32 n){
 i32 s=0;while(n>0){s+=state*3;advance();n-=1;}return s;
}
export i32 loading(i32* p,i32 n){
 i32 s=0;while(n>0){s+=p[0]*3;p[0]+=1;n-=1;}return s;
}
export i32 varying(i32 n,i32 a,i32 b){
 i32 s=0;while(n>0){s+=a*b;a+=1;n-=1;}return s;
}
export void recurrence(i32* dst,i32 n){
 i32 i=1;while(i<n){dst[i]=dst[i-1]+1;i+=1;}
}
`

func TestLoopSelection(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, loopSource, opts)
	for name, want := range map[string]string{"add": "f32x4.mul", "copyPlus": "i32x4.add", "scale": "f64x2.mul", "wide": "i64x2.add", "bytes": "v128.xor", "shorts": "i16x8.add"} {
		if !strings.Contains(code[name], want) {
			t.Errorf("%s: missing %s in %s", name, want, code[name])
		}
	}
	if !strings.Contains(strings.Split(code["add"], "loop")[0], "f32.mul") {
		t.Error(code["add"])
	}
	if strings.Contains(code["recurrence"], "v128") || strings.Contains(strings.Split(code["varying"], "loop")[0], "i32.mul") {
		t.Error("loop-carried dependency optimized")
	}
	for _, mode := range []Options{{MemoryPages: testMemoryPages}, {MemoryPages: testMemoryPages, OptimizeLoops: true, Unoptimized: true}} {
		if strings.Contains(listingsOf(t, loopSource, mode)["add"], "v128") {
			t.Error("unexpected SIMD")
		}
	}
}

func TestLoopExecution(t *testing.T) {
	runProgramWith(t, loopSource, Options{OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const buffer = exports.memory.buffer;
const view = new DataView(buffer);
for (const delta of [-16,-3, ...Array.from({length:17},(_,i)=>i),24,128]) {
 for (const n of [0,1,3,4,5,16,19]) {
  const src = 1024, dst = src + delta;
  const bytes = new Uint8Array(buffer, 960, 320);
  for (let i=0;i<bytes.length;i++) bytes[i]=i;
  const expected = bytes.slice();
  const ref = new DataView(expected.buffer);
  for (let i=0;i<n;i++) ref.setInt32(64+delta+4*i,ref.getInt32(64+4*i,true)+5,true);
  exports.copyPlus(dst,src,0,n);
  assert.deepStrictEqual(bytes,expected);
 }
}
view.setInt32(1020,17,true);
exports.copyPlus(2048,1024,-1,8);
assert.equal(view.getInt32(2044,true),22);
exports.copyPlus(-4,1024,1,7);
assert.equal(view.getInt32(0,true),view.getInt32(1028,true)+5);
const end = buffer.byteLength;
assert.throws(()=>exports.copyPlus(end-12,1024,0,8),WebAssembly.RuntimeError);
for(let i=0;i<3;i++) assert.equal(view.getInt32(end-12+4*i,true),view.getInt32(1024+4*i,true)+5);
assert.equal(exports.nested(3,4,2),66);
assert.equal(exports.divide(0,1,0),0);
assert.throws(()=>exports.divide(1,1,0),WebAssembly.RuntimeError);
assert.equal(exports.changing(4),18);
assert.equal(exports.loading(-1,0),0);
view.setInt32(1024,0,true);
assert.equal(exports.loading(1024,4),18);
assert.equal(exports.varying(3,2,3),27);
const floats=new Float32Array(buffer,1024,19);
floats.fill(3);
exports.add(1024,1024,1024,19,2,4);
assert.ok(floats.every(x=>x===27));
for(const [Type,fn,val,expected] of [
 [Uint8Array,exports.bytes,255,252],[Uint16Array,exports.shorts,65535,2],
 [Float64Array,exports.scale,2.5,7.5],[BigInt64Array,exports.wide,5n,8n]
]){
 const cells=new Type(buffer,1024,35);
 cells.fill(val);
 fn(1024,35,Type===BigInt64Array?3n:3);
 assert.ok(cells.every(x=>x===expected));
}
`)
}
