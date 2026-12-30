package bokki

import (
	"strings"
	"testing"
)

func TestIndirectAddressParts(t *testing.T) {
	const source = `
export u32 sum(u32* a,u32* b,u32* c,u32* ids) {
 u32 i=ids[0];
 u32 j=ids[1];
 return a[i]+a[j]+b[i]+b[j]+c[i]+c[j];
}
export u32 change(u32* a,u32* b,u32* c,u32 i) {
 u32 x=a[i]+b[i]+c[i];
 i+=1;
 a[i]=x;
 return a[i]+b[i]+c[i];
}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	if strings.Count(code["sum"], "i32.shl") != 2 {
		t.Error(code["sum"])
	}
	runProgramWith(t, source, opts, "", `
const buf=exports.memory.buffer, x=new Uint32Array(buf,1024,32);
for(let i=0;i<x.length;i++)x[i]=i+1;
const ids=new Uint32Array(buf,512,2);
for(const i of [0,1,3,0x40000001]){
 ids.set([i,2]);
 assert.equal(exports.sum(1024,1040,1056,512),36+3*(i&3));
}
ids.set([0,32]);
assert.throws(()=>exports.sum(buf.byteLength-4,1040,1056,512),WebAssembly.RuntimeError);
assert.equal(exports.change(1024,1040,1056,0),31);
assert.equal(x[1],15);
`)
}
