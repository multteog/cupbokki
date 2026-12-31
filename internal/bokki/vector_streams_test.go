package bokki

import (
	"strings"
	"testing"
)

const streamSource = `
export void pair(f64* a,f64* b,f64* u,f64* v,u32 n) {
 u32 i=0;
 while(i<n){
  f64 x=u[i]*2.0+v[i];
  f64 y=v[i]*3.0-u[i];
  a[i]=x+y;
  b[i]=x-y;
  i+=1;
 }
}
export void filter(f32* dst,f32* a,f32* b,f32* c,f32* d,f32 x,f32 y,u32 n){
 u32 i=0;
 while(i<n){
  f32 lo=a[i]*(1.0-x)+b[i]*x;
  f32 hi=c[i]*(1.0-x)+d[i]*x;
  dst[i]=lo*(1.0-y)+hi*y;
  i+=1;
 }
}
export f32 energy(f32* a,f32* b,u32 n,f32 sum){
 u32 i=0;
 while(i<n){
  sum+=f32.sqrt(a[i]*a[i]+b[i]*b[i]);
  i+=1;
 }
 return sum;
}
export u32 shortScan(u32* a,u32 sum){
 u32 i=0;
 while(i<256){u32 count=a[i];a[i]=sum;sum+=count;i+=1;}
 return sum;
}
export f64 live(f64* dst,f64* a,u32 n){
 f64 x=0.0;
 u32 i=0;
 while(i<n){x=a[i]*2.0+1.0;dst[i]=x*x+x;i+=1;}
 return x;
}
export void recurrence(f32* a,u32 n){
 f32 left=0.0;
 u32 i=0;
 while(i<n){left=(left+a[i])*0.7+1.0;a[i]=left;i+=1;}
}
`

func TestVectorStreams(t *testing.T) {
	opts := Options{MemoryPages: testMemoryPages, OptimizeLoops: true}
	code := listingsOf(t, streamSource, opts)
	for _, name := range []string{"pair", "filter"} {
		if !strings.Contains(code[name], "v128.store") {
			t.Errorf("%s stayed scalar: %s", name, code[name])
		}
	}
	for _, name := range []string{"live", "shortScan", "recurrence"} {
		if strings.Contains(code[name], "v128.store") {
			t.Errorf("%s: unexpected SIMD", name)
		}
	}
	if !strings.Contains(code["energy"], "f32x4.sqrt") {
		t.Fatal(code["energy"])
	}
	opts.Shrink = true
	for name, body := range listingsOf(t, streamSource, opts) {
		if strings.Contains(body, "v128.store") {
			t.Errorf("%s: size mode grew", name)
		}
	}
}

func TestVectorStreamOrder(t *testing.T) {
	runProgramWith(t, streamSource, Options{MemoryPages: testMemoryPages, OptimizeLoops: true}, "", `
const buf=exports.memory.buffer, view=new DataView(buf),end=buf.byteLength;
const bytes=new Uint8Array(buf,1024,2048);
for(const n of [0,1,4,17,32,35]){
 for(const [a,b] of [[1024,1536],[1024,1024],[1024,1031],[1032,1024],[2049,1536],[2056,1536],[2064,1536],[2040,1536],[2048,2560]]){
  for(let j=0;j<bytes.length;j+=8)view.setFloat64(1024+j,(j%29)-14,true);
  const expected=bytes.slice(),ref=new DataView(expected.buffer);
  for(let i=0;i<n;i++){
   const u=ref.getFloat64(1024+i*8,true),v=ref.getFloat64(1536+i*8,true);
   const x=u*2+v,y=v*3-u;
   ref.setFloat64(a-1024+i*8,x+y,true);
   ref.setFloat64(b-1024+i*8,x-y,true);
  }
  exports.pair(a,b,2048,2560,n);
  assert.deepStrictEqual(bytes,expected);
 }
 const f=new Float32Array(buf,1024,512);
 for(let j=0;j<f.length;j++)f[j]=j%29;
 exports.filter(1024,1280,1536,1792,2048,0.25,0.5,n);
 for(let j=0;j<n;j++){
  const lo=f[j+64]*0.75+f[j+128]*0.25,hi=f[j+192]*0.75+f[j+256]*0.25;
  assert.equal(f[j],(lo+hi)/2);
 }
}
const u=new Float32Array(buf,4096,128),v=new Float32Array(buf,8192,128);
for(let j=0;j<128;j++){u[j]=j/13;v[j]=1-j/43}
for(const n of [0,1,4,5,31,123]){
 let sum=1e7;
 const f=Math.fround;
 for(let j=0;j<n;j++)sum=f(sum+f(Math.sqrt(f(f(u[j]*u[j])+f(v[j]*v[j])))));
 assert.equal(exports.energy(4096,8192,n,1e7),sum);
}
assert.throws(()=>exports.energy(end-8,8192,16,1),WebAssembly.RuntimeError);
new Float64Array(buf,2048,32).fill(2);
new Float64Array(buf,2560,32).fill(1);
new Float64Array(buf,1024,32).fill(-1);
assert.throws(()=>exports.pair(1024,end-8,2048,2560,32),WebAssembly.RuntimeError);
assert.deepStrictEqual([...new Float64Array(buf,1024,3)],[6,6,-1]);
`)
}
