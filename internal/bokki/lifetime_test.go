package bokki

import (
	"strings"
	"testing"
)

func TestWarningsIdentifySiblingDeclarations(t *testing.T) {
	for _, program := range []string{
		"if(n!=0){ i32 x=1; return x; } else { i32 x=2; return n; }",
		"{ i32 x=2; } { i32 x=3; n+=x; } return n;",
		"{ i32 x=2; } return x;",
		"i32 x=2; return n;",
		"switch(n){ default: i32 x=2; return n; case 1: i32 x=3; return x; }",
		"for(i32 x=0; x<n; x+=1){} { i32 x=2; } return n;",
	} {
		source := "i32 x=10; export i32 f(i32 n) { " + program + " }"
		_, found := Compile([]byte(source), Options{})
		if len(found) != 1 || found[0].Code != CodeUnusedVariable || found[0].Offset != strings.Index(source, "x=2") {
			t.Errorf("%s: expected one warning on x=2, got %s", source, describeWithSeverity(found))
		}
	}
}

func TestFrameAliasReturns(t *testing.T) {
	const prefix = "i32[5] global; struct Pair { i32 x; i32 y; } "
	for _, program := range []string{
		"i32* f(){ i32 x; i32* p=&x; return p; }",
		"i32* f(i32 n){ i32* p=&n; i32* q=p; return q; }",
		"i32* f(){ i32[5] a; return a+1; }",
		"i32* f(){ i32[5] a; i32* p=a+2; return &p[1]; }",
		"i32* f(){ i32[5] a; i32* p=a+2; p-=1; return p; }",
		"i32* f(){ Pair pair; Pair* p=&pair; return &p.y; }",
		"i32[] f(){ i32[2] a; i32[] view=slice(a,2); return view; }",
		"i32* f(){ i32[2] a; i32[] view=slice(a,2); return view.address; }",
		"i32* f(){ i32* p; { i32 x; p=&x; } return p; }",
		"u8* f(){ i32 x; i32* p=&x; return cast(u8*,p); }",
		"i32* f(i32 n){ i32 x; i32* p=global; if(n){p=&x;}else{p=&x;} return p; }",
		"i32* f(i32 n){ i32 x; i32* p=&x; if(n){return global;} return p; }",
		"i32* f(i32 n){ while(n){ i32 x; i32* p=&x; return p; } return global; }",
		"i32* f(i32 n){ switch(n){default:i32 x; i32* p=&x; return p;} }",
	} {
		for _, options := range []Options{{}, {Safe: true, OptimizeLoops: true}, {Unoptimized: true}, {Shrink: true}} {
			_, found := Compile([]byte(prefix+"export "+program), options)
			if len(found) != 1 || found[0].Code != CodeLocalAddressReturned {
				t.Errorf("%s: expected a local-address diagnostic, got %s", program, describeWithSeverity(found))
				break
			}
		}
	}
}

func TestFrameAliasesRespectReassignmentAndUnknownOrigins(t *testing.T) {
	const prefix = "i32[5] global; "
	for _, program := range []string{
		"i32* f(i32* input){ i32 x; i32* p=&x; p=input; return p+1; }",
		"i32* f(i32* input){ i32 x; i32* p=&x; { i32* q=p; *q=3; } {i32* q=input; return q;} }",
		"i32* f(i32* input){ i32 x; i32* p=&x; i32** pp=&p; *pp=input; return p; }",
		"i32* f(i32 n){ i32 x; i32* p=&x; if(n){ p=global; } return p; }",
		"i32* f(i32 n){ i32 x; i32* p=global; if(n){ p=&x; } return p; }",
		"i32* f(i32 n){ i32 x; i32* p=&x; while(n){ p=global; break; } return p; }",
		"i32* f(i32 n){ i32 x; i32* p=&x; switch(n){default: p=global;} return p; }",
		"i32* f(){ i32[5] a; i32[] s=slice(a,5); s.address=global; return s.address; }",
		"i32* f(){ i32*[5] a; a[0]=global; return a[0]; }",
		"i32* f(){ i32 x; i32* p=&x; *p=3; return global; }",
	} {
		module, found := Compile([]byte(prefix+"export "+program), Options{})
		if module == nil || len(found) != 0 {
			t.Errorf("%s: unexpected diagnostics %s", program, describeWithSeverity(found))
		}
	}
}
