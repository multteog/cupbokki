package bokki

import (
	"strings"
	"testing"
)

const recordUpdateSource = `struct Particle { f32 x; f32 y; f32 vx; f32 vy; }
struct Simulation { Particle* particles; u32 count; f32 gravity; f32 damping; }
export void update(Simulation* sim, f32 dt) {
    for (u32 i = 0; i < sim.count; i += 1) {
        Particle* p = sim.particles + i;
        p.vy += sim.gravity * dt;
        p.vx *= sim.damping;
        p.vy *= sim.damping;
        p.x += p.vx * dt;
        p.y += p.vy * dt;
    }
}
export void advance(Particle* particles,u32 n,f32 dt){
 u32 i=0;while(i<n){
 Particle* p=particles+i;
 p.x+=p.vx*dt;
 p.y+=p.vy*dt;
 i+=1;
 }
}
struct Columns { f32* x; f32* y; f32* vx; f32* vy; u32 count; }
export void move(Columns* p,f32 dt){
 u32 i=0;while(i<p.count){p.x[i]+=p.vx[i]*dt;p.y[i]+=p.vy[i]*dt;i+=1;}
}
export void suffix(Columns* p,u32 i,f32 dt){
 while(i<p.count){p.x[i]+=p.vx[i]*dt;p.y[i]+=p.vy[i]*dt;i+=1;}
}
export void accel(Particle* particles,u32 n,f32 dt,f32 gravity,f32 damping){
 u32 i=0;while(i<n){
 Particle* p=particles+i;
 p.vy += gravity * dt;
 p.vx *= damping;
 p.vy *= damping;
 p.x += p.vx * dt;
 p.y += p.vy * dt;
 i+=1;
 }
}
export void direct(Particle* a,u32 n,f32 dt){
 for(u32 i=0;i<n;i+=1){
  a[i].x+=a[i].vx*dt;
  a[i].y+=a[i].vy*dt;
 }
}
export void assign(Particle* a,u32 n,f32 dt){
 for(u32 i=0;i<n;i+=1){
  a[i].x=a[i].x+a[i].vx*dt;
  a[i].y=a[i].y+a[i].vy*dt;
 }
}
export void simstep(Simulation* sim,f32 dt){
 u32 n=sim.count;
 for(u32 i=0;i<n;i+=1){
  sim.particles[i].x+=sim.particles[i].vx*dt;
  sim.particles[i].y+=sim.particles[i].vy*dt;
 }
}
export Particle* last(Particle* a,u32 n,f32 dt){
 Particle* p=null;
 for(u32 i=0;i<n;i+=1){
  p=a+i;
  p.x+=p.vx*dt;
  p.y+=p.vy*dt;
 }
 return p;
}
export void coupled(Particle* a,u32 n){
 for(u32 i=0;i<n;i+=1){
  Particle* p=a+i;
  p.x+=p.y;
  p.y+=p.x;
 }
}
`

func TestRecordUpdates(t *testing.T) {
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	listing := listingsOf(t, recordUpdateSource, opts)
	for _, name := range []string{"update", "move", "suffix", "advance", "accel", "direct", "assign", "simstep"} {
		if !strings.Contains(listing[name], "f32x4.mul") {
			t.Errorf("%s stayed scalar: %s", name, listing[name])
		}
	}
	for _, name := range []string{"last", "coupled"} {
		if strings.Contains(listing[name], "v128.store") {
			t.Errorf("unsafe rewrite of %s", name)
		}
	}
	if strings.Count(listing["move"], "memory.size") != 1 {
		t.Errorf("descriptor and stream checks should share memory size: %s", listing["move"])
	}
	opts.Shrink = true
	for name, body := range listingsOf(t, recordUpdateSource, opts) {
		if strings.Contains(body, "v128.store") {
			t.Errorf("unexpected size-mode path for %s", name)
		}
	}
}

func TestRecordUpdateExecution(t *testing.T) {
	runProgramWith(t, recordUpdateSource, Options{OptimizeLoops: true, MemoryPages: testMemoryPages}, "", `
const buf=exports.memory.buffer,end=buf.byteLength;
const words=new Uint32Array(buf), f=new Float32Array(buf);
const h=1024,b=4096,round=Math.fround;
for(const n of [0,1,7,8,9,16,37]){
 for(const name of ["advance","update","direct","assign","simstep","accel"]){
  const data=new Float32Array(buf,b,160);
  for(let i=0;i<data.length;i++)data[i]=(i%27-13)/11;
  data[2]=-0;
  const ref=data.slice(),dt=round(0.03),gravity=round(9.8),drag=round(.99);
  words.set([b,n],h/4); f.set([gravity,drag],h/4+2);
  for(let j=0;j<4*n;j+=4){
   if(name==="update"||name==="accel"){
    ref[j+3]+=round(gravity*dt);
    ref[j+2]*=drag;
    ref[j+3]*=drag;
   }
   ref[j]+=round(ref[j+2]*dt);
   ref[j+1]+=round(ref[j+3]*dt);
  }
  if(name==="update"||name==="simstep")exports[name](h,dt);
  else exports[name](b,n,dt,gravity,drag);
  assert.deepStrictEqual(data,ref,name);
 }
 assert.equal(exports.last(b,n,1),n?b+16*(n-1):0);
}
// Adjacent descriptor and destination ranges do not overlap. The
// unsigned starting index may also be well beyond the limit.
for (const start of [0,1,8,9,16,17,0xffffffff]){
 const n=16,x=h-4*n,y=h+20,u=b+256,v=b+512;
 words.set([x,y,u,v,n],h/4);
 f.fill(1,x/4,x/4+n); f.fill(2,y/4,y/4+n);
 f.fill(4,u/4,u/4+n); f.fill(8,v/4,v/4+n);
 exports.suffix(h,start,0.25);
 for(let j=0;j<n;j++){
  assert.equal(f[x/4+j],j<start?1:2);
  assert.equal(f[y/4+j],j<start?2:4);
 }
}
// Pointer fields can alias each other even at non-word offsets.
for(const delta of [-16,-4,-1,0,1,4,16,256]){
 const x=b+64,y=b+512,u=x+delta,v=b+768;
 words.set([x,y,u,v,19],h/4);
 const data=new Uint8Array(buf,b,1024);
 for(let i=0;i<data.length;i++)data[i]=i%53;
 const ref=data.slice(),view=new DataView(ref.buffer);
 for(let i=0;i<19;i++){
  const get=p=>view.getFloat32(p-b+4*i,true);
  view.setFloat32(x-b+4*i,get(x)+round(get(u)*0.25),true);
  view.setFloat32(y-b+4*i,get(y)+round(get(v)*0.25),true);
 }
 exports.move(h,0.25);
 assert.deepStrictEqual(data,ref);
}
// The first update clears the descriptor count. A cached limit would
// incorrectly update more elements, or read through an obsolete pointer.
words.set([h+16,b,b+256,b+512,16],h/4);
words[b/4+64]=0x80000010;
f.fill(0,b/4,b/4+16); f.fill(1,b/4+128,b/4+144);
exports.move(h,1);
assert.equal(words[h/4+4],0);
assert.equal(f[b/4],1);assert.equal(f[b/4+1],0);
words.set([h-8,16,0,0],h/4);
f[h/4+4]=17;
exports.update(h,1);
assert.equal(words[h/4+1],0);assert.equal(f[h/4+4],17);
// A zero-trip loop must not read the settings beyond the valid count.
words[end/4-1]=0;
exports.update(end-8,1);
// A partial record must preserve completed writes before trapping.
f.fill(1,end/4-7);
assert.throws(()=>exports.advance(end-28,10,1),WebAssembly.RuntimeError);
assert.deepStrictEqual([...f.slice(-7)],[2,2,1,1,2,1,1]);
`)
}
