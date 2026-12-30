package bokki

import (
	"strings"
	"testing"
)

const distributionSource = `
export u32 motion(f32* x,f32* y,f32* vx,f32* vy,u32 i,u32 n,f32 dt){
 while(i<n){
   x[i]+=vx[i]*dt;
   y[i]+=vy[i]*dt;
   i+=1;
 }
 return i;
}
export i32 scale(i32* x,i32* y,i32 i,i32 n){
 while(n>i){
   x[i]=x[i]*3+7;
   y[i]=y[i]+1;
   i+=1;
 }
 return i;
}
export void tied(i32* a,i32* b,u32 n) {
 u32 i=0;while(i<n){a[i]=a[i]*2;b[i]=a[i]+3;i+=1;}
}
export void tiny(i32* x,i32* y) {
 u32 i=0;while(i<4){x[i]+=1;y[i]+=2;i+=1;}
}
export void fault(i32* x,i32* y,u32 n,i32 divisor){
 u32 i=0;while(i<n){x[i]+=2;y[i]=y[i]/divisor;i+=1;}
}
export void mixed(i32* x,u8* y,u32 n) {
 u32 i=0;while(i<n){x[i]+=1;y[i]+=2;i+=1;}
}
export void bytes(u8* x,u8* y,u32 n) {
 u32 i=0;while(i<n){x[i]+=1;y[i]+=2;i+=1;}
}
export void doubles(f64* x,f64* y,f64* z,u32 n) {
 u32 i=0;while(i<n){x[i]+=z[i];y[i]-=z[i];i+=1;}
}
export void three(u32* x,u32* y,u32* z,u32 n) {
 u32 i=0;while(i<n){x[i]+=1;y[i]+=2;z[i]+=3;i+=1;}
}
`

func TestDistribution(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	var decisions []LoopDecision
	opts.ReportLoop = func(d LoopDecision) { decisions = append(decisions, d) }
	code := listingsOf(t, distributionSource, opts)
	opts.ReportLoop = nil
	for _, d := range decisions {
		want := d.Function == "motion" || d.Function == "scale" || d.Function == "bytes" || d.Function == "doubles"
		if d.Distributed != want || d.Vectorized != want || d.SoA || d.Interchanged {
			t.Errorf("incorrect distribution report %+v", d)
		}
	}
	if len(decisions) != 9 {
		t.Errorf("expected nine loop decisions, got %d", len(decisions))
	}
	for _, name := range []string{"motion", "scale", "bytes", "doubles"} {
		if strings.Count(code[name], "v128.store") != 2 || strings.Count(code[name], "loop") != 3 {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	for _, name := range []string{"tied", "tiny", "fault", "mixed", "three"} {
		if strings.Contains(code[name], "v128") {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	for _, mode := range []Options{{MemoryPages: testMemoryPages}, {MemoryPages: testMemoryPages, OptimizeLoops: true, Shrink: true}, {MemoryPages: testMemoryPages, OptimizeLoops: true, Safe: true}} {
		if strings.Contains(listingsOf(t, distributionSource, mode)["motion"], "v128") {
			t.Error("distribution in disabled mode")
		}
	}
	runProgramWith(t, distributionSource, opts, "", `
const buf=exports.memory.buffer, data=new DataView(buf);
const b=new Uint8Array(buf,1024,256);
b.fill(255);
exports.bytes(1024,1152,83);
assert.ok(b.slice(0,83).every(x=>x===0));
assert.ok(b.slice(128,211).every(x=>x===1));
const d=new Float64Array(buf,1024,192);
d.fill(1);
exports.doubles(1024,1536,2048,53);
assert.ok(d.slice(0,53).every(x=>x===2));
assert.ok(d.slice(64,117).every(x=>x===0));
assert.ok(d.slice(128).every(x=>x===1));
// A later iteration of the first store depends on an earlier second store.
for(const z of [1,8,47,68,120]){
 for(let i=0;i<d.length;i++)d[i]=(i+1)*0.5;
 const expected=d.slice();
 for(let i=0;i<53;i++){
   expected[i]+=expected[z+i];
   expected[64+i]-=expected[z+i];
 }
 exports.doubles(1024,1536,1024+8*z,53);
 assert.deepStrictEqual(d,expected);
}

for(const n of [0,1,15,16,17,18,31,32,33,76]){
 for(const i of [0,1,7,19]){
  const m=new Float32Array(buf,1024,512);
  for(let k=0;k<m.length;k++)m[k]=k+1;
  const expected=m.slice();
  for(let j=i;j<n;j++){
   expected[j]+=expected[256+j]*0.25;
   expected[128+j]+=expected[384+j]*0.25;
  }
  assert.equal(exports.motion(1024,1536,2048,2560,i,n,0.25),Math.max(i,n));
  assert.deepStrictEqual(m,expected);
 }
}
// Cross-iteration dependence can span more than one vector. Exercise it in
// both directions and include unaligned aliases within a single element.
for(const delta of [-106,-80,-16,-2,0,1,4,16,64,120,256]){
 for(const start of [-1,0,4]){
  const u=new Uint8Array(buf,1024,640);
  for(let j=0;j<u.length;j++)u[j]=j*17;
  const expected=u.slice(),v=new DataView(expected.buffer);
  for(let j=start;j<41;j++){
   const a=160+j*4,b=a+delta;
   v.setInt32(a,v.getInt32(a,true)*3+7,true);
   v.setInt32(b,v.getInt32(b,true)+1,true);
  }
  assert.equal(exports.scale(1184,1184+delta,start,41),41);
  assert.deepStrictEqual(u,expected);
 }
}
assert.equal(exports.scale(-1,-1,0,-1),0);
assert.equal(exports.scale(-1,-1,-3,-7),-3);
// i32 indexing wraps at 2^32 before adding the base.
new Uint8Array(buf).fill(0);
assert.equal(exports.scale(1024,2048,0x40000000,0x40000020),0x40000020);
assert.equal(data.getInt32(1024,true),7);
assert.equal(data.getInt32(2048,true),1);
const end=buf.byteLength;
for(const [x,y,done] of [[end-20,1024,5],[1024,end-20,6]]){
 new Uint8Array(buf).fill(0);
 assert.throws(()=>exports.scale(x,y,0,64),WebAssembly.RuntimeError);
 for(let i=0;i<done;i++)assert.equal(data.getInt32(x+i*4,true),7);
 for(let i=0;i<5;i++)assert.equal(data.getInt32(y+i*4,true),1);
 assert.equal(data.getInt32(1024+done*4,true),0);
}
`)
}

func TestDistributionBudget(t *testing.T) {
	const source = `
export void twice(i32* x,i32* y,u32 n){
 u32 i=0;
 while(i<n){x[i]+=3;y[i]+=2;i+=1;}
 i=0;
 while(i<n){x[i]+=1;y[i]+=4;i+=1;}
}
`
	var loops []LoopDecision
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages, ReportLoop: func(d LoopDecision) { loops = append(loops, d) }}
	code := listingsOf(t, source, opts)["twice"]
	if len(loops) != 2 || !loops[0].Distributed || loops[1].Distributed || strings.Count(code, "v128.store") != 2 {
		t.Fatalf("distribution budget did not bound growth: %+v, %s", loops, code)
	}
}
