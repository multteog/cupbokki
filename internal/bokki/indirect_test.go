package bokki

import (
	"bytes"
	"testing"

	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
)

// Inject the individual loop counts after ordinary lowering. The control
// and transformed modules execute the same aliasing and boundary cases.
func TestIndirectFeedback(t *testing.T) {
	for _, tc := range []struct {
		name, source, script string
		visits               []loopVisit
	}{
		{"shift", `export u32 work(u32* a,u32* b,u32 n,u32 x){
       while(n>0){u32 v=a[n-1];if(v<=x){break;}a[n]=v;b[n]=b[n-1];n-=1;}return n;
    }`, `
      const v=new Uint32Array(exports.memory.buffer);
      assert.equal(exports.work(v.byteLength,v.byteLength,0,0),0);
      v.set([1,2,3],32);v.set([10,20,30],64);
      assert.equal(exports.work(128,256,3,1),1);
      assert.deepEqual([...v.slice(32,36)],[1,2,2,3]);
      assert.deepEqual([...v.slice(64,68)],[10,20,20,30]);
      assert.equal(exports.work(128,128,3,0),0);
      assert.throws(()=>exports.work(v.byteLength,128,1,0),WebAssembly.RuntimeError);
    `, []loopVisit{{2000, 6000}}},
		{"lanes", `export f32 work(f32* a,u32 n,u32 lane){
      f32 sum=0.0;while(n>0){sum+=f32x4.lane(f32x4.load(a),lane);lane=(lane+1)&3;n-=1;}return sum;
    }`, `
      new Float32Array(exports.memory.buffer,128,4).set([1,-2,4,5]);
      for(let j=0;j<4;j++)assert.equal(exports.work(128,5,j),[9,6,12,13][j]);
    `, []loopVisit{{10, 5000}}},
		{"pairs", `export u32 work(u32 a,u32 b,u32 n){
      u32x4 v=u32x4.make(a,b,n,0);
      u32 i=0;u32 sum=0;
      while(i+1<n){
        u32 j=i+1;
        while(j<n){j+=1;if(j==3){continue;}sum+=v[0]+v[1];}
        i+=1;
      }return sum;
    }`, `
      for(const n of [0,1,2,3,10])assert.equal(exports.work(1,3,n),(n*(n-1)/2-(n>=3?2:0))*4);
    `, []loopVisit{{5000, 6000}, {1000, 3000}}},
		{"sparse", `export u32 work(u32 a,u32 b,u32 n){
      u32x4 v=u32x4.make(a,b,n,0);
      u32 i=0;u32 sum=0;
      while(i+1<n){sum+=v[0]+v[1];i+=1;}return sum;
    }`, `
      for(const n of [0,1,2,10])assert.equal(exports.work(1,3,n),Math.max(0,n-1)*4);
    `, []loopVisit{{5000, 6000}}},
		{"search", `export u32 work(u32* a,u32 n){
      u32 sum=0;while(true){
        u32 found=0;
        while(n>0){n-=1;if(a[n]>3){sum+=1;found=1;break;}}
        if(found==0){break;}
      }
      return sum;
    }`, `
      new Uint32Array(exports.memory.buffer,128,5).set([4,1,5,0,9]);
      assert.equal(exports.work(128,5),3);
      assert.equal(exports.work(128,0),0);
    `, []loopVisit{{10, 6000}, {6000, 7000}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := compileModule(t, tc.source, Options{OptimizeLoops: true})
			f := &m.Functions[0]
			original := bytes.Clone(f.Code)
			verify.Module(t, wasm.Encode(m, wasm.EncodeOptions{}, nil), "", tc.script)
			if !bytes.Equal(optimizeIndirect(bytes.Clone(original), nil), original) {
				t.Fatal("changed without feedback")
			}
			f.Code = optimizeIndirect(f.Code, tc.visits)
			if bytes.Equal(original, f.Code) {
				t.Fatalf("missed rewrite %x", original)
			}
			if d := wasm.Validate(m, "indirect.wasm", nil); len(d) > 0 {
				t.Fatal(d)
			}
			verify.Module(t, wasm.Encode(m, wasm.EncodeOptions{}, nil), "", tc.script)
		})
	}
}
