package bokki

import (
	"strings"
	"testing"
)

const affineSource = `
u32* data=null;
export void copy(u32* d,u32 dst,u32 src,u32 i,u32 n){
 data=d; while(i<n){data[dst+i]=data[i+src]+1;i+=1;}
}
export void roundUp(f32* d,f32* x,u32 n,u32 offset) {
 u32 i=0;while(i<n){d[i]=f32.ceil(x[offset+i]);i+=1;}
}
export u32 dot(u32* a,u32* b,u32 i,u32 n,u32 seed){
 while(i<n){seed+=a[i]*b[i]; i+=1;}return seed;
}
export u32 checksum(u32* x,u32 n,u32 start){
 u32 i=0;u32 s=11;while(i<n){s^=x[i+start];i+=1;}return s;
}
export u32 allBits(u32* x,u32 n){
 u32 i=0;u32 s=255;while(i<n){s&=x[i];i+=1;}return s;
}
export u32 anyBits(u32* x,u32 n){
 u32 i=0;u32 s=8;while(i<n){s|=x[i];i+=1;}return s;
}
export u32 recurrent(u32* x,u32 n){
 u32 i=0;u32 s=0;while(i<n){s+=x[i]*s;i+=1;}return s;
}
export u32 changingBound(u32* x,u32 n){
 u32 i=0;while(i<n){n+=x[i];i+=1;}return n;
}
export f32 ordered(f32* x,u32 n){
 u32 i=0;f32 s=0.0;while(i<n){s+=x[i];i+=1;}return s;
}
`

func TestAffineAndReductionLoops(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, affineSource, opts)
	for name, op := range map[string]string{"copy": "v128.store", "roundUp": "f32x4.ceil", "dot": "i32x4.mul", "checksum": "v128.xor"} {
		if !strings.Contains(code[name], op) || strings.Count(code[name], "memory.size") != 1 {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	for name, op := range map[string]string{"allBits": "v128.and", "anyBits": "v128.or"} {
		body := code[name]
		if !strings.Contains(body, op) || strings.Contains(body, "memory.size") || !strings.Contains(body, "i32.shr_u") || !strings.Contains(body, "i32.ge_u") {
			t.Errorf("%s: %s", name, body)
		}
	}
	for _, name := range []string{"recurrent", "changingBound", "ordered"} {
		if strings.Contains(code[name], "v128") {
			t.Error(name, code[name])
		}
	}
	opts.Shrink = true
	small := listingsOf(t, affineSource, opts)
	if strings.Contains(small["dot"], "v128") || strings.Contains(small["copy"], "v128") {
		t.Fatal("expanded a size-sensitive loop")
	}
}

func TestAffineExecution(t *testing.T) {
	runProgramWith(t, affineSource, Options{OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const buf=exports.memory.buffer, x=new Uint32Array(buf,512,96);
for(const n of [0,1,2,3,4,5,7,8,11,16,31,32,33]){
 for(const dist of [-4,-1,0,1,2,3,4,7,32]){
  for(let i=0;i<x.length;i++) x[i]=i*57;
  const ref=x.slice();
  for(let i=1;i<n;i++)ref[16+dist+i]=ref[16+i]+1;
  exports.copy(512,16+dist,16,1,n);
  assert.deepEqual(x,ref);
 }
 for(let i=0;i<x.length;i++)x[i]=Math.imul(i+1,0x9e3779b1);
 for(const start of [0,1,3,8]){
  let sum=123456;
  for(let i=start;i<n;i++)sum=(sum+Math.imul(x[i],x[4+i]))|0;
  assert.equal(exports.dot(512,528,start,n,123456),sum);
 }
 let xor=11, a=255, o=8;
 for(let i=0;i<n;i++){xor^=x[i+2];a&=x[i];o|=x[i]}
 assert.equal(exports.checksum(512,n,2),xor);
 assert.equal(exports.allBits(512,n),a);
 assert.equal(exports.anyBits(512,n),o);
}
assert.equal(exports.dot(-1,-1,5,0,19),19);
assert.throws(()=>exports.dot(buf.byteLength-8,512,0,4,19),WebAssembly.RuntimeError);
exports.copy(-4,141,129,0,8);
for(let i=0;i<8;i++)assert.equal(x[12+i],(x[i]+1)>>>0);
const tail=new Uint32Array(buf,buf.byteLength-12,3);
tail.fill(0);
assert.throws(()=>exports.copy(512,(buf.byteLength-524)/4,0,0,8),WebAssembly.RuntimeError);
for(let i=0;i<3;i++)assert.equal(tail[i],(x[i]+1)>>>0);
const floats = new Float32Array(buf,2048,10);
floats.set([1.4,-0.5,3.75,-19.625,Infinity,-Infinity,NaN,-0,3.2,0]);
exports.roundUp(3072,2044,10,1);
assert.deepStrictEqual(new Float32Array(buf,3072,10),floats.map(Math.ceil));
`)
}

const memoryLoopSource = `
export u32 square(u32* x,u32 n) {
 u32 i=0;u32 s=0;while(i<n){s+=x[i]*x[i];i+=1;}return s;
}
export u32 alias(u32* x,u32* y,u32 n) {
 u32 i=0;u32 s=0;while(i<n){s+=x[i];y[i]=5;s+=x[i];i+=1;}return s;
}
export void clear(u32* x,u32 start,u32 i,u32 n) {
 while(i<n){x[start+i]=0;i+=1;}
}
export void ones(u32* x,u32 n) {
 u32 i=0;while(i<n){x[i]=0xffffffff;i+=1;}
}
export void nonUniform(u32* x,u32 n) {
 u32 i=0;while(i<n){x[i]=255;i+=1;}
}
`

func TestLoopMemoryOperations(t *testing.T) {
	opts := Options{MemoryPages: testMemoryPages}
	for _, level := range []bool{false, true} {
		opts.OptimizeLoops = level
		code := listingsOf(t, memoryLoopSource, opts)
		if strings.Count(code["square"], "i32.load") != 1 || strings.Count(code["alias"], "i32.load") != 2 {
			t.Error(code)
		}
		if strings.Contains(code["nonUniform"], "memory.fill") || strings.Contains(code["clear"], "memory.fill") != level || strings.Contains(code["ones"], "memory.fill") != level {
			t.Error(code)
		}
		runProgramWith(t, memoryLoopSource, opts, "", `
const b=exports.memory.buffer;
const cells=new Uint32Array(b,1024,128);
cells.fill(7);
assert.equal(exports.square(1024,63),63*49);
assert.equal(exports.square(-1,0),0);
assert.throws(()=>exports.square(b.byteLength,1),WebAssembly.RuntimeError);
assert.equal(exports.alias(1024,1024,63),63*12);
exports.ones(1024,128);
exports.clear(1024,4,3,90);
assert.ok(cells.every((x,i)=>x===(i>=7&&i<94?0:0xffffffff)));
exports.nonUniform(1024,128);
assert.ok(cells.every(x=>x===255));
exports.clear(-1,0,9,5);
const end=new Uint32Array(b,b.byteLength-12,3);
end.fill(99);
assert.throws(()=>exports.clear(b.byteLength-16,1,0,16),WebAssembly.RuntimeError);
assert.ok(end.every(x=>x===0));
`)
	}
}

func TestLoadReuseBarriers(t *testing.T) {
	src := `
import host "env" {u32 change();}
export u32 call(u32* x,u32 n) {
 u32 i=0;u32 s=0;while(i<n){s+=x[i]+host.change()+x[i];i+=1;}return s;
}
export u32 branch(u32* x,u32 n) {
 u32 i=0;u32 s=0;while(i<n){if(x[i]!=0){s+=x[i];}i+=1;}return s;
}
export u32 next(u32* x,u32 n) {
 u32 i=0;u32 s=0;while(i<n){s+=x[i];i+=1;s+=x[i];}return s;
}`
	code := listingsOf(t, src, Options{MemoryPages: testMemoryPages})
	for _, name := range []string{"call", "branch", "next"} {
		if strings.Count(code[name], "i32.load") != 2 {
			t.Errorf("%s: %s", name, code[name])
		}
	}
}

func TestLoopExpansionCost(t *testing.T) {
	code := listingsOf(t, `
u32* arena=null;
export void histogram(u32* x,u32 start){
 u32 i=0;while(i<256){x[i+start]=0;i+=1;}
}
export void globalFill(){
 u32 i=16;while(i<65552){arena[i]=0;i+=1;}
}
export void copyRange(u32* x,u32 start,u32 n){
 u32 i=0;while(i<n){x[start+i]=x[i];i+=1;}
}
export void clearRange(u32* x,u32 start){
 u32 i=0;while(i<65536){x[start+i]=0;i+=1;}
}
`, Options{OptimizeLoops: true, MemoryPages: testMemoryPages})
	for _, name := range []string{"histogram", "globalFill", "copyRange"} {
		if strings.Contains(code[name], "memory.fill") || strings.Contains(code[name], "v128") {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	if !strings.Contains(code["clearRange"], "memory.fill") {
		t.Error(code["clearRange"])
	}
}

func TestSignedReductionFallback(t *testing.T) {
	runProgramWith(t, `
export i32 sum(i32* x,i32 i,i32 n) {
 i32 s=9;while(i<n){s+=x[i];i+=1;}return s;
}
`, Options{OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const a=new Int32Array(exports.memory.buffer,1024,32);
for(let i=0;i<a.length;i++)a[i]=i+1;
assert.equal(exports.sum(1028,-1,7),45);
assert.equal(exports.sum(-1,-1,-5),9);
assert.equal(exports.sum(1024,2,11),72);
`)
}
