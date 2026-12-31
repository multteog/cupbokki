package bokki

import "testing"

func TestStructuredSyntax(t *testing.T) {
	for _, c := range []struct{ code, source string }{
		{CodeDuplicateName, "enum E { A, A }"},
		{CodeLiteralRange, "enum E { A = 2147483647, B }"},
		{CodeLiteralRange, "enum E { A = -2147483649 }"},
		{CodeLiteralRange, "enum E { A=300 } export i32 f(){ i8[1] a; a[0]=E.A;return a[0]; }"},
		{CodeLiteralRange, "enum E { A=300 } struct S {i8 x;} export i32 f(){ S a={E.A}; return a.x; }"},
		{CodeConstantArithmetic, "enum E { A } export i32 f(){return 1/E.A;}"},
		{CodeDuplicateName, "void f(i32 x){switch(x){case 4: break;case 2+2: break;}}"},
		{CodeTypeMisuse, "void f(f32 x){switch(x){default:break;}}"},
		{CodeNotConstant, "void f(i32 x){switch(x){case x:break;}}"},
		{CodeDuplicateName, "void f(i32 x){switch(x){default:break;default:break;}}"},
		{CodeJumpOutsideLoop, "void f(i32 x){switch(x){case 1:continue;}}"},
		{CodeArgumentCount, "struct S {i32 x;i32 y;} void f(){S s={1};}"},
		{CodeListInitializer, "struct S {i32 x;i32 y;} S s={1};"},
		{CodeOutOfScope, "export i32 f(){for(i32 i=0;i<1;i+=1){}return i;}"},
		{CodeOutOfScope, "export i32 f(){for(i32 i=0;i<1;i+=j){i32 j=1;}return 0;}"},
		{CodeOutOfScope, "export i32 f(i32 x){switch(x){case 1:i32 a=1;default:return a;}return 0;}"},
	} {
		_, ds := Compile([]byte(c.source), Options{Path: "main.bokki"})
		if len(ds) == 0 || ds[0].Code != c.code {
			t.Errorf("%s: want %s, got %s", c.source, c.code, describeWithSeverity(ds))
		}
	}
}

func TestStructuredKeywords(t *testing.T) {
	const source = "i32 for(i32 x){return x;} i32 switch(i32 x){return x;} void case(){} export i32 f(){i32 enum=1; i32 default=2;case();switch(0);return for(switch(enum+default));}"
	_, ds := Compile([]byte(source), Options{Path: "main.bokki"})
	if len(ds) != 0 {
		t.Fatal(describeWithSeverity(ds))
	}
}
