package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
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

func TestUnchangedLoopsReuseBody(t *testing.T) {
	var body wasm.Body
	var offsets []int
	for i := 0; i < 3; i++ {
		body.Op(wasm.OpNop)
		offsets = append(offsets, body.Length())
		body.OpBlock(wasm.OpLoop, wasm.BlockType{})
		body.OpI32(wasm.OpI32Const, 0)
		body.OpIndex(wasm.OpBrIf, 0)
		body.Op(wasm.OpEnd)
	}
	g := generator{compilation: &compilation{options: Options{OptimizeLoops: true, ReportLoop: func(LoopDecision) {}}}}
	code := body.Bytes()
	got := g.optimizeLoops(code)
	if len(got) != len(code) || &got[0] != &code[0] {
		t.Fatal("unchanged loops copied")
	}
	if len(g.decisions) != len(offsets) {
		t.Fatal(g.decisions)
	}
	for i, d := range g.decisions {
		if d.Offset != offsets[i] || d.Vectorized || d.Hoisted != 0 {
			t.Fatal(d)
		}
	}
}

func TestMixedLoopRewrites(t *testing.T) {
	const source = `export i32 mixed(i32* dst,u32 n,i32 x,i32 y){
 u32 k=n; i32 s=0;
 while(k>0){s+=x; k-=1;}
 u32 i=0;
 while(i<n){dst[i]=x*y; i+=1;}
 while(i>0){s+=y; i-=1;}
 while(i<n){dst[i]=dst[i]+s;i+=1;}
 while(i>0){s+=1;i-=1;}
 return s;
}`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	if !strings.Contains(listingsOf(t, source, opts)["mixed"], "i32x4.add") {
		t.Fatal("expected a vectorized update between scalar loops")
	}
	runProgramWith(t, source, opts, "", `
const a=new Int32Array(exports.memory.buffer,1024,48);
for (const n of [0,1,3,4,7,11,32,47]){
  a.fill(-1);
  assert.equal(exports.mixed(1024,n,3,5),9*n);
  assert.ok(a.slice(0,n).every(v=>v===15+8*n));
  assert.equal(a[n],-1);
}
`)
}

func TestVectorBatchEntry(t *testing.T) {
	const source = `
export i32 dynamic(i32* d,i32* s,i32 n){
 i32 i=0;while(i<n){d[i]=s[i]+7;i+=1;}return i;
}
export i32 fixed(i32* d,i32* s,i32 i){
 while(i<17){d[i]=s[i]+7;i+=1;}return i;
}
export u32 resumed(u32* d,u32* s,u32 i,u32 n){
 while(i<n){d[i]=s[i]+7;i+=1;}return i;
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	for _, name := range []string{"dynamic", "fixed"} {
		_, tail, ok := strings.Cut(code[name], "v128.store")
		step, _, _ := strings.Cut(tail, "end")
		if !ok || !strings.Contains(step, "br_if 0") {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	runProgramWith(t, source, opts, "", `
const data=new Int32Array(exports.memory.buffer);
for(let i=-8;i<40;i++)data[256+i]=3*i;
function check(start,end,run) {
 data.fill(-99,504,552);
 assert.equal(run(), Math.max(start,end));
 for(let i=-8;i<40;i++)assert.equal(data[512+i],i>=start&&i<end?3*i+7:-99);
}
for(const n of [-2147483648,-1,0,1,3,4,5,7,8,17,31]){
 check(0,n,()=>exports.dynamic(2048,1024,n));
}
for(const i of [-7,-1,0,1,12,13,14,16,17,18]){
 check(i,17,()=>exports.fixed(2048,1024,i));
 if(i>=0)check(i,17,()=>exports.resumed(2048,1024,i,17));
}
assert.equal(exports.resumed(-1,-1,0xfffffffe,17),-2);
const end=data.byteLength;
assert.throws(()=>exports.dynamic(end-12,1024,8),WebAssembly.RuntimeError);
assert.deepEqual([...data.slice(-3)],[7,10,13]);
`)
}

func TestDelayMaskDependency(t *testing.T) {
	const src = `
export void nearest(f32* out,f32* distances,f32* weights,u32 n) {
 f32x4 zero=f32x4.splat(0.0);
 f32x4 one=f32x4.splat(1.0);
 f32x4 best=f32x4.splat(100.0);
 u32 i=0;
 while(i<n){
  f32x4 d=f32x4.load(distances+i);
  f32x4 w=f32x4.load(weights+i);
  i32x4 hit=(d>zero)&(d<best)&(w>=zero)&(w<=one);
  best=v128.bitselect(d,best,hit);
  i+=4;
 }
 f32x4.store(out,best);
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	for _, op := range []string{"&", "|", "^"} {
		code := listingsOf(t, strings.ReplaceAll(src, "&", op), opts)["nearest"]
		if strings.Index(code, "f32x4.lt") <= strings.Index(code, "f32x4.le") || !strings.Contains(code, "f32x4.le") {
			t.Fatalf("%s: %s", op, code)
		}
	}
	// A mixed chain cannot move the comparison across the final OR.
	mixed := strings.Replace(src, "&(w>=zero)", "|(w>=zero)", 1)
	code := listingsOf(t, mixed, opts)["nearest"]
	if strings.Index(code, "f32x4.lt") >= strings.Index(code, "f32x4.ge") {
		t.Fatal(code)
	}
	runProgramWith(t, src, opts, "", `
const d=new Float32Array(exports.memory.buffer,1024,16);
const w=new Float32Array(exports.memory.buffer,2048,16);
const out=new Float32Array(exports.memory.buffer,3072,4);
d.set([9,8,7,6, 3,4,5,1, 0,-0,Infinity,NaN, 1,1,1,1]);
w.set([1,0,1,0, 0.5,-1,2,NaN, 0,1,0,1, -Infinity,Infinity,1,0]);
for(const n of [0,4,8,12,16]){
 const ref=[100,100,100,100];
 for(let i=0;i<n;i++)if(d[i]>0&&d[i]<ref[i%4]&&w[i]>=0&&w[i]<=1)ref[i%4]=d[i];
 exports.nearest(3072,1024,2048,n);
 assert.deepEqual([...out],ref);
}
assert.throws(()=>exports.nearest(3072,1024,exports.memory.buffer.byteLength-8,4),WebAssembly.RuntimeError);
`)
}

func TestMaskedMinimum(t *testing.T) {
	const src = `
export void pick(f32* current, f32* values, i32* flags, i32* hits, u32 n) {
 f32x4 best = f32x4.load(current);
 i32x4 zero = i32x4.splat(0);
 u32 i = 0;
 while(i < n) {
  f32x4 value = f32x4.load(values + i);
  i32x4 active = i32x4.load(flags + i);
  i32x4 hit = (active > zero) & (value < best);
  best = v128.bitselect(value,best,hit);
  i32x4.store(hits + i,hit);
  i += 4;
 }
 f32x4.store(current,best);
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, src, opts)["pick"]
	if !strings.Contains(code, "f32x4.pmin") || !strings.Contains(code, "v128.andnot") {
		t.Fatal(code)
	}
	for _, variant := range []string{
		strings.Replace(src, "(active > zero)", "active", 1),
		strings.Replace(src, "value < best", "value <= best", 1),
		strings.Replace(src, "value,best,hit", "best,value,hit", 1),
		strings.Replace(src, " & ", " | ", 1),
	} {
		if strings.Contains(listingsOf(t, variant, opts)["pick"], "f32x4.pmin") {
			t.Fatal(variant)
		}
	}
	runProgramWith(t, src, opts, "", `
const b = exports.memory.buffer;
const current = new Uint32Array(b, 1024, 4);
const values = new Uint32Array(b, 2048, 8);
const flags = new Int32Array(b, 3072, 8);
const hits = new Int32Array(b, 4096, 8);
const bits = [0, 0x80000000, 1, 0x80000001, 0x7f800000, 0xff800000,
  0x7fc12345, 0xff800001, 0x7f800123, 0x3f800000, 0xbf800000];
const view = new DataView(b, 512, 4);
function float(n) { view.setUint32(0,n,true); return view.getFloat32(0,true); }
for (const x of bits) for (const y of bits) {
  current.fill(x);
  values.set([y,y,y,y,x,x,x,x]);
  flags.set([1,0,-1,2,0,3,1,-1]);
  const want = [...current];
  const masks = Array.from(values, (v,i)=>{
    if (flags[i] <= 0 || !(float(v) < float(want[i%4]))) return 0;
    want[i%4]=v;
    return -1;
  });
  exports.pick(1024,2048,3072,4096,8);
  assert.deepEqual([...current],want);
  assert.deepEqual([...hits],masks);
}
`)
}

func TestIntegerReductionBatches(t *testing.T) {
	const source = `
u32[32] values;
export void set(u32 i,u32 x){values[i]=x;}
export u32 tinyProduct(u32* p,u32 seed) {
 u32 i=0; while(i<4){seed*=p[i];i+=1;} return seed;
}
export u32 rangeProduct(u32* p,u32 i,u32 n,u32 seed) {
 while(i<n){seed*=p[i];i+=1;} return seed;
}
export u32 product(u32 seed) {
 u32 i=0; while(i<32){seed*=values[i];i+=1;} return seed;
}
export u32 total(u32 seed) {
 u32 i=0; while(i<32){seed+=values[i];i+=1;} return seed;
}
export u32 dynamic(u32* p, i32 n, u32 seed) {
 i32 i=0; while(i<n){seed*=p[i];i+=1;} return seed;
}
export u32 repeated(u32* p, u32 n, u32 seed) {
 u32 k=0;
 while(k<3){
  u32 i=0; while(i<n){seed^=p[i];i+=1;}
  seed+=k; k+=1;
 }
 return seed;
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	if body := code["tinyProduct"]; strings.Contains(body, "v128") || !strings.Contains(body, "i32.load") {
		t.Fatalf("single product batch should stay scalar: %s", body)
	}
	if body := code["product"]; !strings.Contains(body, "v128.load") || strings.Contains(body, "i32.load") {
		t.Fatalf("expected complete SIMD batches for product: %s", body)
	}
	if !strings.Contains(code["dynamic"], "i32x4.mul") || !strings.Contains(code["repeated"], "v128.xor") {
		t.Fatalf("missing vector reductions: %v", code)
	}
	runProgramWith(t, source, opts, "", `
const buf = exports.memory.buffer, p = new Uint32Array(buf, 1024, 32);
for (let i=0;i<32;i++) {
 p[i]=Math.imul(i*2+7,0x79abcde1);
 exports.set(i,p[i]);
}
for(const seed of [0,1,7,0x80000000,0xffffffff]){
 assert.equal(exports.tinyProduct(1024,seed),p.subarray(0,4).reduce(Math.imul,seed)|0);
 assert.equal(exports.rangeProduct(1024,0x40000000,0x40000010,seed),p.subarray(0,16).reduce(Math.imul,seed)|0);
 assert.equal(exports.product(seed),p.reduce(Math.imul,seed)|0);
 assert.equal(exports.total(seed),p.reduce((a,b)=>a+b,seed)|0);
 for(const n of [-1,0,1,3,4,5,7,8,11,16,31,32]){
  const a=p.subarray(0,Math.max(0,n));
  assert.equal(exports.dynamic(1024,n,seed),a.reduce(Math.imul,seed)|0);
  let x=seed;
  for(let k=0;k<3;k++)x=(a.reduce((a,b)=>a^b,x)+k)|0;
  assert.equal(exports.repeated(1024,a.length,seed),x);
 }
}
const end=buf.byteLength;
for(let i=1;i<=31;i++)assert.throws(()=>exports.dynamic(end-i,8,0),WebAssembly.RuntimeError);
assert.throws(()=>exports.dynamic(end-15,4,0), WebAssembly.RuntimeError);
assert.equal(exports.dynamic(end,-1,17),17);
`)
}

func TestProductGrowthBudget(t *testing.T) {
	const loop = "i=0;while(i<n){seed*=p[i];i+=1;}"
	source := "export u32 many(u32* p,u32 n,u32 seed){u32 i=0;" + strings.Repeat(loop, 8) + "return seed;}"
	code := listingsOf(t, source, Options{OptimizeLoops: true, MemoryPages: testMemoryPages})["many"]
	if count := strings.Count(code, "i32x4.mul"); count < 1 || count > 3 || strings.Count(code, "i32.load") != 8 {
		t.Fatalf("unexpected product expansion: %s", code)
	}
}
