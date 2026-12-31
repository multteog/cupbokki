package tests

import (
	"bytes"
	"testing"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

func TestStructuredControl(t *testing.T) {
	const program = `import state "state.bokki";
enum Mode { Cold = -1, Idle, Move = 7, Pause, }
struct Sample { i8 key; i64 id; u16 count; Mode mode; }
Sample initial = {255, 0x1122334455667788, 42, Mode.Pause};
i32 reads;
i32 updates;
i32 note(i32 v){reads+=1;return v;}
void count(){ updates+=1; }
export i32 run(i32 n){
  i32 sum;
  for(i32 i=0;i<n;i+=1){
    Sample s = {initial.key,initial.id,initial.count,Mode.Move};
    switch(note(i)){
      case Mode.Idle: continue;
      default: i32 j=1; sum+=j;
      case 1: i32 j=10; sum+=j;break;
      case 2:
        switch(i){case 2: sum+=20; continue;}
      case 3: if(i==3){break;} sum+=99;
      case 4:
        for(i32 k=0;k<4;k+=1){ if(k==2){break;} sum+=k;}
        sum+=40;
    }
    sum+=s.mode;
  }
  for(i32 i=0; i<2; i+=1){sum+=i;}
  return sum;
}
export i32 readCount(){return reads;}
export i32 steps(){
  for(;;count()){if(updates==4){break;}continue;}
  return updates;
}
export i32 forever(){for(;;){return 9;}}
export i32 fromModule(state.Kind v){
 switch(v){case state.Kind.Left: return -11; case state.Kind.Right:return 12;default:return 5;}
}
export i64 choose(i64 x){
 switch(x){case -1: return initial.id;case 4294967296: return cast(i64,initial.key);default: return cast(i64,initial.count);}
}
export i32 frame(){
 Sample p={note(1), 3, 4, Mode.Cold};
 Sample* ptr=&p;
 return ptr.key+ptr.mode+initial.mode;
}
export i32 checkStepScope(){
 i32 x;
 for(Sample s={0,0,0,Mode.Idle}; s.mode<3; s.mode+=1){
   x+=s.mode;
 }
 return x;
}
`
	const check = `
assert.equal(exports.run(6), 101);
assert.equal(exports.readCount(),6);
assert.equal(exports.steps(),4);
assert.equal(exports.forever(),9);
assert.equal(exports.fromModule(-1),-11);
assert.equal(exports.fromModule(0),12);
assert.equal(exports.fromModule(1),5);
assert.equal(exports.choose(-1n),0x1122334455667788n);
assert.equal(exports.choose(4294967296n),-1n);
assert.equal(exports.choose(3n),42n);
assert.equal(exports.frame(),8);
assert.equal(exports.checkStepScope(),3);
`
	for _, mode := range []string{"default", "no-opt", "loops", "safe", "shrink", "debug"} {
		t.Run(mode, func(t *testing.T) {
			opt := cupbokki.DefaultOptions()
			opt.Path = "example.bokki"
			opt.ReadFile = func(s string) ([]byte, bool) {
				return []byte("export enum Kind { Left=-1, Right }"), s == "state.bokki"
			}
			opt.Unoptimized = mode == "no-opt"
			opt.OptimizeLoops = mode == "loops" || mode == "safe"
			opt.Safe = mode == "safe"
			opt.Shrink = mode == "shrink"
			opt.Debug = mode == "debug"
			verify.Module(t, compileProgram(t, program, opt), "", check)
		})
	}
}

func TestForAndWhileProduceSameModule(t *testing.T) {
	for _, safe := range []bool{false, true} {
		o := cupbokki.DefaultOptions()
		o.OptimizeLoops = true
		o.Safe = safe
		const start = "export void scale(f32* data,u32 n){"
		f := compileProgram(t, start+"for(u32 i=0; i<n; i+=1){data[i]*=2.0;}}", o)
		w := compileProgram(t, start+"u32 i=0; while(i<n){data[i]*=2.0; i+=1;}}", o)
		if !bytes.Equal(f, w) {
			t.Fatalf("for and while produced different binaries (safe=%t)", safe)
		}
	}
}
