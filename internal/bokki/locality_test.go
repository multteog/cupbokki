package bokki

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

const localityCases = `
u32[128] pixels;
export u32 fresh(u32* a,u32 h,u32 w) {
 u32 x=0;u32 y=0;u32 s=0;
 while(x<w){y=0;while(y<h){s+=a[y*w+x];y+=1;}x+=1;}
 return s+7*x+19*y;
}
export u32 fixed(u32* a) {
 u32 x=0;u32 y=0;u32 s=0;
 while(x<16){y=0;while(y<8){s+=a[y*16+x];y+=1;}x+=1;}
 return s+x+y;
}
export u32 sum(u32* a,u32 x,u32 h,u32 w) {
 u32 s=77;u32 y=23;
 while(x<w){ y=0;while(y<h){s+=a[y*w+x];y+=1;}x+=1; }
 return s+x*7+y*19;
}
export i32 signedSum(i32* a,i32 x,i32 h,i32 w) {
 i32 s=0;i32 y=13;
 while(x<w){ y=0;while(y<h){s+=a[y*w+x];y+=1;}x+=1; }
 return s+x*5+y*17;
}
export u32 dot(u32* a,u32* b,u32 h,u32 w) {
 u32 s=5;u32 x=0;
 while(x<w){u32 y=0;while(y<h){s+=a[w*y+x]*b[x+y*w];y+=1;}x+=1;}
 return s;
}
export u32 checksum(u8* a,u32 h,u32 w) {
 u32 s=3;u32 x=0;
 while(x<w){u32 y=0;while(y<h){s^=cast(u32,a[y*w+x]);y+=1;}x+=1;}
 return s;
}
export u32 shorts(u16* a) {
 u32 s=17;u32 x=0;
 while(x<16){u32 y=0;while(y<8){s+=cast(u32,a[y*16+x]);y+=1;}x+=1;}
 return s;
}
export u32 paint(u32 x,u32 i) {
 while(x<16){u32 y=0;while(y<8){pixels[y*16+x]=x*7+y*19;y+=1;}x+=1;}
 return pixels[i];
}
export void store(u32* a,u32 h,u32 w) {
 u32 x=0;
 while(x<w){u32 y=0;while(y<h){a[y*w+x]=1+x+y;y+=1;}x+=1;}
}
export void alias(u32* a,u32* b) {
 u32 x=0;
 while(x<16){u32 y=0;while(y<8){a[y*16+x]=b[y*16+x]+1;y+=1;}x+=1;}
}
export void divide(u32 d) {
 u32 x=0;
 while(x<16){u32 y=0;while(y<8){pixels[y*16+x]=x/(d-y);y+=1;}x+=1;}
}
export u32 rows(u32* a,u32 h,u32 w) {
 u32 x=0;u32 s=0;
 while(x<w){u32 y=0;while(y<h){s+=a[x*h+y];y+=1;}x+=1;}
 return s;
}
export u32 recurrence(u32* a,u32 h,u32 w) {
 u32 x=0;u32 s=0;
 while(x<w){u32 y=0;while(y<h){s=s*3+a[y*w+x];y+=1;}x+=1;}
 return s;
}
export u32 changing(u32* a,u32 h,u32 w) {
 u32 x=0;
 while(x<w){u32 y=0;while(y<h){h+=a[y*w+x];y+=1;}x+=1;}
 return h;
}
export f32 ordered(f32* a,u32 h,u32 w) {
 u32 x=0;f32 s=0.0;
 while(x<w){u32 y=0;while(y<h){s+=a[y*w+x];y+=1;}x+=1;}
 return s;
}
`

func TestLocalityInterchange(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	var seen []string
	opts.ReportLoop = func(d LoopDecision) {
		if d.Interchanged {
			seen = append(seen, d.Function)
		}
	}
	code := listingsOf(t, localityCases, opts)
	want := []string{"fresh", "fixed", "sum", "signedSum", "dot", "checksum", "shorts", "paint"}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("interchanged %v, want %v", seen, want)
	}
	for _, name := range want {
		if !strings.Contains(code[name], "br_if 0") {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	first := compileBytes(t, localityCases, opts)
	direct := opts
	direct.ReportLoop = nil
	if !bytes.Equal(first, compileBytes(t, localityCases, direct)) {
		t.Fatal("requesting a report changed the code")
	}
	for _, mode := range []string{"default", "shrink", "safe", "plain"} {
		variant := opts
		variant.OptimizeLoops = mode != "default"
		variant.Safe = mode == "safe"
		variant.Shrink = mode == "shrink"
		variant.Unoptimized = mode == "plain"
		seen = nil
		compileModule(t, localityCases, variant)
		if len(seen) != 0 {
			t.Fatalf("%s interchanged %v", mode, seen)
		}
	}
}

func TestLocalityExecution(t *testing.T) {
	runProgramWith(t, localityCases, Options{OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const buf=exports.memory.buffer, bytes=new Uint8Array(buf), data=new DataView(buf);
for(let i=0;i<2048;i++)bytes[i]=Math.imul(i+53,0x9e3779b1)>>>22;
const p=517, word=i=>data.getInt32(p+(i<<2),true);
assert.equal(exports.fresh(-1,0,77),77*7);
assert.equal(exports.fresh(-1,100,0),0);
let full=0;
for(let i=0;i<128;i++)full=(full+word(i))|0;
assert.equal(exports.fresh(p,8,16),(full+16*7+8*19)|0);
assert.equal(exports.fixed(p),(full+24)|0);
for(const [x,h,w] of [[0,0,0],[1,0,9],[6,2,3],[0,7,1],[0,4,23],[5,7,14],[0xfffffffe,3,0xffffffff]]){
 let i=x,j=23,s=77;
 for(;i<w;i++)for(j=0;j<h;j++)s=(s+word(Math.imul(j,w)+i))|0;
 assert.equal(exports.sum(p,x,h,w),(s+7*i+19*j)|0);
}
for(const [x,h,w] of [[-2,3,5],[-1,-1,4],[1,6,-2],[0,0,5],[5,3,11]]){
 let i=x,j=13,s=0;
 for(;i<w;i++)for(j=0;j<h;j++)s=(s+word(j*w+i))|0;
 assert.equal(exports.signedSum(p,x,h,w),(s+5*i+17*j)|0);
}
for(const offset of [0,1,4]){
 let s=5;
 for(let i=0;i<93;i++)s=(s+Math.imul(word(i),data.getInt32(p+offset+4*i,true)))|0;
 assert.equal(exports.dot(p,p+offset,3,31),s);
}
let checksum=3,shorts=17;
for(let i=0;i<128;i++){checksum^=bytes[p+i];shorts+=data.getUint16(p+2*i,true)}
assert.equal(exports.checksum(p,8,16),checksum);
assert.equal(exports.shorts(p),shorts);
for(let i=0;i<128;i++)assert.equal(exports.paint(2,i), i%16<2?0:7*(i%16)+19*(i>>4));
assert.throws(()=>exports.divide(2),WebAssembly.RuntimeError);
assert.equal(exports.paint(16,2),14);
assert.equal(exports.sum(-1,0,0,5),112);
assert.equal(exports.sum(-1,0,8,0),514);
assert.throws(()=>exports.sum(buf.byteLength-8,0,2,4),WebAssembly.RuntimeError);
// The original strided first column traps before writing the second cell.
const tail=new Uint32Array(buf,buf.byteLength-8,2);
tail.fill(0);
assert.throws(()=>exports.store(tail.byteOffset,2,4),WebAssembly.RuntimeError);
assert.deepEqual([...tail],[1,0]);
const a=new Uint32Array(buf,4096,129);
for(let i=0;i<a.length;i++)a[i]=i*7;
const ref=a.slice();
for(let x=0;x<16;x++)for(let y=0;y<8;y++)ref[y*16+x+1]=ref[y*16+x]+1;
exports.alias(4100,4096);
assert.deepEqual(a,ref);
`)
}
