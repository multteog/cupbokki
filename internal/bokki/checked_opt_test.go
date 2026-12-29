package bokki

import (
	"strings"
	"testing"
)

const checkedLoopSource = `
export void copyChecked(i32[] dst, i32[] src, i32 start, i32 n) {
  while(start<n){dst[start]=src[start]+7;start+=1;}
}
export void scaleChecked(f32* dst,u32 n) {
  u32 i=0;while(n>i){dst[i]*=2.0;i+=1;}
}
i32[9] cells;
export void writeArray(i32* dst, u32 n) {
  u32 i=0;while(i<n){dst[i]=cells[i]+3;i+=1;}
}
export void reversed(i32* dst, i32[] src,u32 n) {
  u32 i=0;while(i<n){dst[i]=src[n-i-1];i+=1;}
}
export void shortening(i32[] dst,u32 n) {
  u32 i=0;while(i<n){dst[i]=9;dst=slice(dst.address,i);i+=1;}
}
export i32 twice(i32[] src,i32 i) {return src[i]+src[i];}
export i32 changed(i32[] src,i32 i) {i32 x=src[i]; i+=1; return x+src[i];}
export i32 repeated(i32* src,u32 i){src[i]=21;return src[i]+src[i];}
export i32 shrink(i32[] src,u32 i) {i32 x=src[i];src=slice(src.address,i);return x+src[i];}
u32 pos=0;
void step(){pos+=1;}
export i32 changedGlobal(i32[] src){pos=0;i32 x=src[pos];step();return x+src[pos];}
export void halfWords(u16[] dst,u32 n){u32 i=0;while(i<n){dst[i]=dst[i]+7;i+=1;}}
export void wideChecked(i64* dst,u32 n){u32 i=0;while(i<n){dst[i]=dst[i]+cast(i64,5);i+=1;}}
`

func TestCheckedSelection(t *testing.T) {
	options := Options{Safe: true, OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, checkedLoopSource, options)
	for _, name := range []string{"copyChecked", "scaleChecked", "writeArray", "halfWords", "wideChecked"} {
		if !strings.Contains(code[name], "v128.store") || !strings.Contains(code[name], "unreachable") {
			t.Errorf("missing guarded loop for %s: %s", name, code[name])
		}
	}
	for _, name := range []string{"reversed", "shortening"} {
		if strings.Contains(code[name], "v128.store") {
			t.Errorf("unsafe vectorization for %s", name)
		}
	}
	for name, want := range map[string]int{"twice": 1, "changed": 2, "repeated": 1, "shrink": 2, "changedGlobal": 2} {
		if strings.Count(code[name], "i64.gt_u") != want {
			t.Errorf("incorrect checks for %s: %s", name, code[name])
		}
	}
	options.Unoptimized = true
	code = listingsOf(t, checkedLoopSource, options)
	if strings.Count(code["twice"], "i64.gt_u") != 2 || strings.Contains(code["copyChecked"], "v128.store") {
		t.Fatal("unexpected optimization")
	}
}

func TestCheckedLoopExecution(t *testing.T) {
	runProgramWith(t, checkedLoopSource, Options{Safe: true, OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const {copyChecked:copy,scaleChecked:scale,writeArray,shortening,twice,changed,repeated,memory}=exports;
const trap=fn=>assert.throws(fn,WebAssembly.RuntimeError);
const src=1024,dst=2048;
const input=new Int32Array(memory.buffer,src,32), out=new Int32Array(memory.buffer,dst,32);
input.fill(3);
copy(0,0,0,0,8,8);
scale(0,0);
trap(()=>scale(0,32));
trap(()=>copy(0,32,src,32,0,17));
trap(()=>copy(dst,32,0,32,0,17));
trap(()=>copy(dst,32,src,32,-1,17));
trap(()=>copy(-4,32,src,32,1,17));
assert.ok(out.every(x=>x===0));
copy(dst,32,src,32,1,18);
assert.ok(out.every((x,i)=>x===(i>=1&&i<18 ? 10:0)));
for (const [a,b] of [[7,32],[32,5],[0,0]]) {
  out.fill(0); trap(()=>copy(dst,a,src,b,0,17));
  assert.ok(out.every((x,i)=>x===(i<Math.min(a,b)?10:0)));
}
out.fill(0);
trap(()=>writeArray(dst,19));
assert.ok(out.every((x,i)=>x===(i<9?3:0)));
out.fill(0);
trap(()=>shortening(dst,32,20));
assert.ok(out.every((x,i)=>x===(i===0?9:0)));
const end=memory.buffer.byteLength;
const last=new Float32Array(memory.buffer,end-12,3);last.fill(3);
trap(()=>scale(end-12,8));
assert.ok(last.every(x=>x===6));
const floats=new Float32Array(memory.buffer,dst,17);floats.fill(1.25);
scale(dst,17);
assert.ok(floats.every(x=>x===2.5));
input.fill(1);
copy(src+4,19,src,19,0,19);
assert.ok(input.slice(0,20).every((x,i)=>x===1+7*i));
assert.equal(twice(src,1,0),2);
assert.equal(repeated(src,0),42);
trap(()=>changed(src,1,0));
trap(()=>twice(src,0,0));
trap(()=>repeated(0,0));
trap(()=>exports.shrink(src,1,0));
trap(()=>exports.changedGlobal(src,1));
const words=new Uint16Array(memory.buffer,dst,19);
words.fill(65535);
exports.halfWords(dst,19,19);
assert.ok(words.every(x=>x===6));
const wide=new BigInt64Array(memory.buffer,dst,7);
wide.fill(22n);
exports.wideChecked(dst,7);
assert.ok(wide.every(x=>x===27n));
`)
}
