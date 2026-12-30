package bokki

import (
	"strings"
	"testing"
)

func TestJoinAndLoopDefinitions(t *testing.T) {
	const src = `
 export i32 join(i32 k, i32 n) {
   i32 s=123456;
   if(k==0){s=n+3;}else{s=n-2;}
   i32 i=0;
   while(i<n){
     i+=1;
     if(i==k){s+=4;continue;}
     if(s>100){s-=2;break;}
     if(i<k){s=s*2;}else{s+=3;}
   }
   return s;
 }
 export i32 early(i32* bad,i32 k) {
   i32 s=bad[0];if(k!=0){s=1;}else{s=2;}return s;
 }
 export i32 outer(i32 n) {
   i32 a=1; i32 b=2; i32 c=3; i32 i=0;
   while(i<n){
     i+=1;
     i32 j=0;
     while(j<i){
       if(j>3){break;}
       j+=1;
       if(i==2){b+=j;continue;}
       a+=b;
     }
     c+=a;
   }
   return c;
 }
 `
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, src, opts)
	if strings.Contains(code["join"], "123456") {
		t.Error(code["join"])
	}
	runProgramWith(t, src, opts, "", `
for(let n=-1;n<25;n++){
 for(let k=-1;k<15;k++){
  let s=k===0?n+3:n-2;
  for(let i=1;i<=n;i++){
   if(i===k){s+=4;continue;}
   if(s>100){s-=2;break;}
   if(i<k)s*=2;else s+=3;
  }
  assert.equal(exports.join(k,n),s);
 }
 let a=1,b=2,c=3;
 for(let i=1;i<=n;i++){
  for(let j=1;j<=Math.min(i,4);j++){if(i===2)b+=j;else a+=b}
  c+=a;
 }
 assert.equal(exports.outer(n),c);
}
assert.throws(()=>exports.early(-1,1),WebAssembly.RuntimeError);
`)
}
