package bokki

import (
	"strings"
	"testing"
)

const loopStrengthSource = `
export void scale(f32* d, u32 n, f32 a) {
 u32 i=0; while (i<n) { d[i]*=a; i+=1; }
}
export void reverse(i32* d, i32 n) {
 i32 i=0; while (n>i) { d[i]*=8; i+=1; }
}
export void divide(u64* d, u32 n) {
 u32 i=0; while (i<n) { d[i]/=16; i+=1; }
}
export void shift(i64* d, u32 n, i64 k) {
 u32 i=0; while (i<n) { d[i] >>= k; i+=1; }
}
export void small(i32* d) {
 u32 i=0; while (i<3) { d[i]+=1; i+=1; }
}
export void blend(i32* d, i32* s, u32 n) {
 u32 i=0; while (i<n) { d[i]+=s[i]; i+=1; }
}
u32 calls=0;
u32 step(u32 i) { calls+=1; return i; }
export u32 effects(i32* d, u32 n) {
 u32 i=0; while (i<n) { d[step(i)]+=1; i+=1; }
 return calls;
}
`

func TestLoopStrength(t *testing.T) {
	for _, safe := range []bool{false, true} {
		testLoopStrength(t, Options{OptimizeLoops: true, Safe: safe, MemoryPages: testMemoryPages})
	}
}

func testLoopStrength(t *testing.T, opts Options) {
	t.Helper()
	code := listingsOf(t, loopStrengthSource, opts)
	for name, op := range map[string]string{"scale": "f32x4.mul", "reverse": "i32x4.shl", "divide": "i64x2.shr_u", "shift": "i64x2.shr_s", "blend": "i32x4.add"} {
		if !strings.Contains(code[name], op) {
			t.Errorf("%s: missing %s in %s", name, op, code[name])
		}
	}
	for _, name := range []string{"small", "effects"} {
		if strings.Contains(code[name], "v128") {
			t.Errorf("unexpected SIMD for %s", name)
		}
	}
	runProgramWith(t, loopStrengthSource, opts, "", `
const buf = exports.memory.buffer;
const f = new Float32Array(buf,1024,32);
const x = new Int32Array(buf,1024,32);
const u = new BigUint64Array(buf,1024,32);
const signed = new BigInt64Array(buf,1024,32);
for (const n of [0,1,2,3,4,5,9,16,17,31]) {
 f.fill(2.5);
 exports.scale(1024,n,-3);
 assert.ok(f.every((a,i)=>a===(i<n?-7.5:2.5)));
 x.fill(-2147483647);
 exports.reverse(1024,n);
 assert.ok(x.every((a,i)=>a===(i<n?8:-2147483647)));
 u.fill(0xffffffffffffffffn);
 exports.divide(1024,n);
 assert.ok(u.every((a,i)=>a===(i<n?(1n<<60n)-1n:0xffffffffffffffffn)));
 signed.fill(-9n);
 exports.shift(1024,n,0x100000042n);
 assert.ok(signed.every((a,i)=>a===(i<n?-3n:-9n)));
 x.fill(1);
 exports.blend(1028,1024,n);
 assert.ok(x.every((a,i)=>a===(i<=n?i+1:1)));
}
x.fill(2);
assert.equal(exports.effects(1024,19),19);
assert.ok(x.every((a,i)=>a===(i<19?3:2)));
const last = new Float32Array(buf,buf.byteLength-20,5);
last.fill(2);
assert.throws(()=>exports.scale(buf.byteLength-20,8,3),WebAssembly.RuntimeError);
assert.ok(last.every(a=>a===6));
`)
}

func TestIntegerStrength(t *testing.T) {
	const source = `
export u32 div(u32 x){return ((x*1)+0)/8;}
export u64 rem(u64 x){return (x^0)%32;}
export i32 signed(i32 x){return x/8;}
export i32 neg(i32 x){return x/-1;}
export u32 zero(u32 x){return x/0;}
export u32 trap(u32 x){return (1/x)%1;}
export f32 real(f32 x){return x+0.0;}
`
	optimized := listingsOf(t, source, Options{})
	if optimized["div"] != "local.get 0; i32.const 3; i32.shr_u" ||
		optimized["rem"] != "local.get 0; i64.const 31; i64.and" {
		t.Error(optimized)
	}
	if !strings.Contains(listingsOf(t, source, Options{Unoptimized: true})["div"], "i32.div_u") {
		t.Error("optimized at level 0")
	}
	runProgramWith(t, source, Options{}, "", `
assert.equal(exports.div(-1),0x1fffffff);
assert.equal(exports.rem(-1n),31n);
assert.equal(exports.signed(-15),-1);
assert.throws(()=>exports.neg(-2147483648),WebAssembly.RuntimeError);
assert.throws(()=>exports.zero(7),WebAssembly.RuntimeError);
assert.throws(()=>exports.trap(0),WebAssembly.RuntimeError);
assert.ok(Object.is(exports.real(-0),0));
`)
}
