package bokki

import (
	"strings"
	"testing"
)

const tailSource = `
export void direct(f32* a,u32 n) {
 u32 i=0;
 while(i+4<=n){f32x4.store(a+i,f32x4.splat(2.0)); i+=4;}
 while(i<n){a[i]=3.0; i+=1;}
}
export void aligned(f32* a,u32 n) {
 u32 i=0; u32 stop=n & ~3;
 while(i<stop){f32x4.store(a+i,f32x4.splat(2.0)); i+=4;}
 while(i<n){a[i]=3.0; i+=1;}
}
export void reset(f32* a,u32 n) {
 u32 i=0;
 while(i+4<=n){f32x4.store(a+i,f32x4.splat(2.0)); i+=4;}
 i=0;
 while(i<n){a[i]=3.0; i+=1;}
}
export void larger(f32* a,u32 n,u32 m) {
 u32 i=0;
 while(i+4<=n){f32x4.store(a+i,f32x4.splat(2.0)); i+=4;}
 while(i<m){a[i]=3.0; i+=1;}
}
export void wider(f32* a,u32 n) {
 u32 i=0;
 while(i+8<=n){
  f32x4.store(a+i,f32x4.splat(2.0));
  f32x4.store(a+i+4,f32x4.splat(2.0));
  i+=8;
 }
 while(i<n){a[i]=3.0; i+=1;}
}
`

func TestScalarRemainder(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, tailSource, opts)
	for name, stores := range map[string]int{"direct": 1, "aligned": 1, "reset": 2, "larger": 2, "wider": 3} {
		if strings.Count(code[name], "v128.store") != stores || !strings.Contains(code[name], "f32.store") {
			t.Errorf("%s: expected %d vector stores and a scalar tail: %s", name, stores, code[name])
		}
	}
	runProgramWith(t, tailSource, opts, "", `
const a=new Float32Array(exports.memory.buffer,4096,64);
for(const name of ["direct","aligned","larger","reset","wider"]){
 for(let n=0;n<=33;n++){
  a.fill(-1);
  const width=name==="wider"?8:4;
  const bulk=name==="reset"?0:n-n%width;
  const end=name==="larger"?n+12:n;
  exports[name](4096,n,end);
  for(let i=0;i<a.length;i++)assert.equal(a[i],i<bulk?2:i<end?3:-1,name+" "+n+" "+i);
 }
}
`)
}
