package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

func TestParserDeclarations(test *testing.T) {
	source := `import matrix "library/matrix.bokki";
import environment "env" {
    f64 now();
    void print(u8[] message, u32 level);
}
import nothing "empty" { }
const u32 LIMIT = 1000;
export const f32 HALF = 0.5;
const u8[] NAME = "bokki";
struct Empty { }
export struct Range { u32 first; geometry.Point* corner; f32[16] cells; u8** table; u8[] name; }
u32 counter;
export f32 ratio = 0.5;
f32[4] weights = { 1.0, 2.0, 3.0, 4.0 };
Range* current = null;
void nothing() { }
export u32 add(u32 a, u32 b) { return a + b; }
geometry.Point* origin(geometry.Point[] points) { return points.address; }
`
	want := `(import matrix "library/matrix.bokki")
(import environment "env" host (prototype f64 now ()) (prototype void print ((slice u8) message, u32 level)))
(import nothing "empty" host)
(const u32 LIMIT 1000)
export (const f32 HALF 0.5)
(const (slice u8) NAME "bokki")
(struct Empty ())
export (struct Range (u32 first, (pointer geometry.Point) corner, (array f32 16) cells, (pointer (pointer u8)) table, (slice u8) name))
(global u32 counter)
export (global f32 ratio 0.5)
(global (array f32 4) weights (list 1.0 2.0 3.0 4.0))
(global (pointer Range) current null)
(function void nothing () { })
export (function u32 add (u32 a, u32 b) { (return (+ a b)) })
(function (pointer geometry.Point) origin ((slice geometry.Point) points) { (return (member points address)) })`
	got := parseClean(test, source).module()
	if got != want {
		test.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestParserTypes(test *testing.T) {
	cases := []struct{ written, want string }{
		{"u32", "u32"},
		{"f32*", "(pointer f32)"},
		{"u8**", "(pointer (pointer u8))"},
		{"u8[]", "(slice u8)"},
		{"f32[16]", "(array f32 16)"},
		{"f32[COUNT * 2 + 1]", "(array f32 (+ (* COUNT 2) 1))"},
		{"f32[size(Mat4)]", "(array f32 (size Mat4))"},
		{"geometry.Point", "geometry.Point"},
		{"geometry.Point*", "(pointer geometry.Point)"},
		{"u8*[]", "(slice (pointer u8))"},
		{"geometry.Point**[4]", "(array (pointer (pointer geometry.Point)) 4)"},
	}
	for _, item := range cases {
		dump := parseClean(test, item.written+" value;")
		got := dump.typeText(dump.tree.Variables[0].Type)
		if got != item.want {
			test.Errorf("%s: got %s, want %s", item.written, got, item.want)
		}
		sized := expressionDump(test, "size("+item.written+")")
		if sized != "(size "+item.want+")" {
			test.Errorf("size(%s): got %s", item.written, sized)
		}
	}
}

func TestParserStatements(test *testing.T) {
	cases := []struct{ written, want string }{
		{"u32 x;", "(local u32 x)"},
		{"u32 x = 1;", "(local u32 x 1)"},
		{"f32[4] v = { 1.0, 2.0 };", "(local (array f32 4) v (list 1.0 2.0))"},
		{"a * b;", "(local (pointer a) b)"},
		{"a.B * c = null;", "(local (pointer a.B) c null)"},
		{"u8[] text = \"x\";", "(local (slice u8) text \"x\")"},
		{"Point[count * 2] points;", "(local (array Point (* count 2)) points)"},
		{"x = 1;", "(= x 1)"},
		{"x += 1;", "(+= x 1)"},
		{"x -= 1;", "(-= x 1)"},
		{"x *= 1;", "(*= x 1)"},
		{"x /= 1;", "(/= x 1)"},
		{"x %= 1;", "(%= x 1)"},
		{"x &= 1;", "(&= x 1)"},
		{"x |= 1;", "(|= x 1)"},
		{"x ^= 1;", "(^= x 1)"},
		{"x <<= 1;", "(<<= x 1)"},
		{"x >>= 1;", "(>>= x 1)"},
		{"*p = 1;", "(= (* p) 1)"},
		{"**p = 1;", "(= (* (* p)) 1)"},
		{"p[i] = 1;", "(= (index p i) 1)"},
		{"a.b = 1;", "(= (member a b) 1)"},
		{"a.b.c[1].d = 1;", "(= (member (index (member (member a b) c) 1) d) 1)"},
		{"v[2] = x;", "(= (index v 2) x)"},
		{"*p.q[1] += 2;", "(+= (* (index (member p q) 1)) 2)"},
		{"(x) = 1;", "(= (group x) 1)"},
		{"x = a == b;", "(= x (== a b))"},
		{"f();", "(call f)"},
		{"a.b(1, 2);", "(call (member a b) 1 2)"},
		{"f(1)(2);", "(call (call f 1) 2)"},
		{"t[0](x);", "(call (index t 0) x)"},
		{"unreachable();", "(call unreachable)"},
		{"memory.copy(to, from, count);", "(call (member memory copy) to from count)"},
		{"if (a) { }", "(if a { })"},
		{"if (a) { x = 1; } else { x = 2; }", "(if a { (= x 1) } else { (= x 2) })"},
		{"if (a) { } else if (b) { } else if (c) { } else { f(); }", "(if a { } else (if b { } else (if c { } else { (call f) })))"},
		{"if (a) { if (b) { } } else { }", "(if a { (if b { }) } else { })"},
		{"while (i < n) { i += 1; }", "(while (< i n) { (+= i 1) })"},
		{"while (1) { break; continue; }", "(while 1 { (break) (continue) })"},
		{"return;", "(return)"},
		{"return a + 1;", "(return (+ a 1))"},
		{"{ }", "{ }"},
		{"{ u32 a; { a = 1; } }", "{ (local u32 a) { (= a 1) } }"},
	}
	for _, item := range cases {
		got := statementDump(test, item.written)
		want := "{ " + item.want + " }"
		if got != want {
			test.Errorf("%s: got %s, want %s", item.written, got, want)
		}
	}
}

func TestParserPrecedence(test *testing.T) {
	cases := []struct{ written, want string }{
		{"a || b && c", "(|| a (&& b c))"},
		{"a && b || c", "(|| (&& a b) c)"},
		{"a && b | c", "(&& a (| b c))"},
		{"a | b && c", "(&& (| a b) c)"},
		{"a | b ^ c", "(| a (^ b c))"},
		{"a ^ b | c", "(| (^ a b) c)"},
		{"a ^ b & c", "(^ a (& b c))"},
		{"a & b ^ c", "(^ (& a b) c)"},
		{"a & b == c", "(& a (== b c))"},
		{"a != b & c", "(& (!= a b) c)"},
		{"a == b < c", "(== a (< b c))"},
		{"a >= b != c", "(!= (>= a b) c)"},
		{"a < b << c", "(< a (<< b c))"},
		{"a >> b > c", "(> (>> a b) c)"},
		{"a <= b >> c", "(<= a (>> b c))"},
		{"a << b + c", "(<< a (+ b c))"},
		{"a - b >> c", "(>> (- a b) c)"},
		{"a + b * c", "(+ a (* b c))"},
		{"a * b + c", "(+ (* a b) c)"},
		{"a - b / c", "(- a (/ b c))"},
		{"a % b - c", "(- (% a b) c)"},
		{"a * -b", "(* a (- b))"},
		{"-a * b", "(* (- a) b)"},
		{"!a && ~b", "(&& (! a) (~ b))"},
		{"a - -b", "(- a (- b))"},
		{"a * *p", "(* a (* p))"},
		{"a & &b", "(& a (& b))"},
		{"-a.b", "(- (member a b))"},
		{"-a[1]", "(- (index a 1))"},
		{"-f()", "(- (call f))"},
		{"*p.x", "(* (member p x))"},
		{"&a[i]", "(& (index a i))"},
		{"*p[i]", "(* (index p i))"},
		{"- ! ~ * & a", "(- (! (~ (* (& a)))))"},
		{"a.b[c](d).e", "(member (call (index (member a b) c) d) e)"},
		{"(a + b) * c", "(* (group (+ a b)) c)"},
		{"a * (b + c)", "(* a (group (+ b c)))"},
		{"((a))", "(group (group a))"},
		{"a || b && c | d ^ e & f == g < h << i + j * -k", "(|| a (&& b (| c (^ d (& e (== f (< g (<< h (+ i (* j (- k)))))))))))"},
		{"-k * j + i << h < g == f & e ^ d | c && b || a", "(|| (&& (| (^ (& (== (< (<< (+ (* (- k) j) i) h) g) f) e) d) c) b) a)"},
		{"a < b < c", "(< (< a b) c)"},
		{"a - b + c", "(+ (- a b) c)"},
		{"a / b * c % d", "(% (* (/ a b) c) d)"},
		{"a == b != c", "(!= (== a b) c)"},
		{"a << b >> c", "(>> (<< a b) c)"},
		{"a < b >= c > d <= e", "(<= (> (>= (< a b) c) d) e)"},
		{"index + 4 <= count", "(<= (+ index 4) count)"},
		{"a.x * b.y - a.y * b.x", "(- (* (member a x) (member b y)) (* (member a y) (member b x)))"},
	}
	for _, item := range cases {
		got := expressionDump(test, item.written)
		if got != item.want {
			test.Errorf("%s: got %s, want %s", item.written, got, item.want)
		}
	}
}

func TestParserEveryBinaryOperatorGroupsFromTheLeft(test *testing.T) {
	operators := []string{"||", "&&", "|", "^", "&", "==", "!=", "<", "<=", ">", ">=", "<<", ">>", "+", "-", "*", "/", "%"}
	for _, operator := range operators {
		got := expressionDump(test, "a "+operator+" b "+operator+" c")
		want := "(" + operator + " (" + operator + " a b) c)"
		if got != want {
			test.Errorf("%s: got %s, want %s", operator, got, want)
		}
	}
}

func TestParserPrimaries(test *testing.T) {
	cases := []struct{ written, want string }{
		{"42", "42"}, {"0xFF", "0xFF"}, {"0b1010", "0b1010"}, {"1.5", "1.5"}, {"2.0e-3", "2.0e-3"},
		{"'A'", "'A'"}, {"'가'", "'가'"}, {`'\n'`, `'\n'`}, {`"text"`, `"text"`},
		{"name", "name"}, {"true", "true"}, {"null", "null"},
		{"size(Particle)", "(size Particle)"},
		{"size(u8*[])", "(size (slice (pointer u8)))"},
		{"cast(f32, a + b)", "(cast f32 (+ a b))"},
		{"cast(Particle*, heap.allocate(size(Particle), 16))", "(cast (pointer Particle) (call (member heap allocate) (size Particle) 16))"},
		{"cast(u8[], x).length", "(member (cast (slice u8) x) length)"},
		{"size + 1", "(+ size 1)"},
		{"x.size", "(member x size)"},
		{"memory.size()", "(call (member memory size))"},
		{"x.cast(1)", "(call (member x cast) 1)"},
		{"slice(text.address + 2, 5)", "(call slice (+ (member text address) 2) 5)"},
		{"Vec2.make(a.x + b.x, a.y + b.y)", "(call (member Vec2 make) (+ (member a x) (member b x)) (+ (member a y) (member b y)))"},
		{"f32x4.shuffle(a, b, 0, 1, 4, 5)", "(call (member f32x4 shuffle) a b 0 1 4 5)"},
		{"f()", "(call f)"},
		{"f(g(1), h(2, 3))", "(call f (call g 1) (call h 2 3))"},
		{"m[row * 4 + column]", "(index m (+ (* row 4) column))"},
	}
	for _, item := range cases {
		got := expressionDump(test, item.written)
		if got != item.want {
			test.Errorf("%s: got %s, want %s", item.written, got, item.want)
		}
	}
}

func TestParserSpans(test *testing.T) {
	source := "export u32  f ( u8*[] a ) {\n  return a + b * (c - 1) ;\n}\nstruct P { f32 [ 4 ] m ; }\nconst u32 K = 1 ;\nu32 g = 2 ;\nimport e \"env\" { void h ( ) ; }"
	dump := parseClean(test, source)
	tree := dump.tree
	text := func(span Span) string { return string(span.Text([]byte(source))) }
	function := tree.Functions[0]
	check := func(what string, got string, want string) {
		if got != want {
			test.Errorf("%s spans %q, want %q", what, got, want)
		}
	}
	check("function", text(function.Span), "export u32  f ( u8*[] a ) {\n  return a + b * (c - 1) ;\n}")
	check("function name", text(function.Name), "f")
	parameter := tree.ParameterList(function.Parameters)[0]
	check("parameter", text(parameter.Span), "u8*[] a")
	check("parameter type", text(tree.Types[parameter.Type].Span), "u8*[]")
	check("pointer type", text(tree.Types[tree.Types[parameter.Type].Element].Span), "u8*")
	body := tree.Statements[function.Body]
	check("body", text(body.Span), "{\n  return a + b * (c - 1) ;\n}")
	returned := tree.Statements[tree.StatementList(body.Children)[0]]
	check("return", text(returned.Span), "return a + b * (c - 1) ;")
	sum := tree.Expressions[returned.Value]
	check("sum", text(sum.Span), "a + b * (c - 1)")
	product := tree.Expressions[sum.Right]
	check("product", text(product.Span), "b * (c - 1)")
	check("group", text(tree.Expressions[product.Right].Span), "(c - 1)")
	check("structure", text(tree.Structures[0].Span), "struct P { f32 [ 4 ] m ; }")
	check("field", text(tree.Fields[0].Span), "f32 [ 4 ] m ;")
	check("array type", text(tree.Types[tree.Fields[0].Type].Span), "f32 [ 4 ]")
	check("constant", text(tree.Constants[0].Span), "const u32 K = 1 ;")
	check("global", text(tree.Variables[0].Span), "u32 g = 2 ;")
	check("import", text(tree.Imports[0].Span), "import e \"env\" { void h ( ) ; }")
	check("import path", text(tree.Imports[0].Path), "\"env\"")
	check("prototype", text(tree.Prototypes[0].Span), "void h ( ) ;")
	for index := 1; index < len(tree.Expressions); index++ {
		if tree.Expressions[index].Length == 0 {
			test.Errorf("expression %d has no length", index)
		}
	}
}

type syntaxErrorCase struct {
	source string
	code   string
	at     string
	// after puts the expected position just past the text of at instead of at its start.
	after bool
}

func checkSyntaxErrors(test *testing.T, cases []syntaxErrorCase, prefix string, suffix string) {
	test.Helper()
	for _, item := range cases {
		source := prefix + item.source + suffix
		_, found := parseText(source)
		if len(found) != 1 {
			test.Errorf("%q: got %d diagnostics, want 1%s", item.source, len(found), describeDiagnostics(found))
			continue
		}
		wantOffset := len(source)
		if item.at != "" {
			wantOffset = len(prefix) + strings.Index(item.source, item.at)
			if item.after {
				wantOffset += len(item.at)
			}
		}
		got := found[0]
		if got.Code != item.code || got.Offset != wantOffset {
			test.Errorf("%q: got %s at offset %d, want %s at offset %d%s", item.source, got.Code, got.Offset, item.code, wantOffset, describeDiagnostics(found))
		}
		wantLine := 1 + strings.Count(source[:wantOffset], "\n")
		if got.Line != wantLine {
			test.Errorf("%q: got line %d, want %d", item.source, got.Line, wantLine)
		}
	}
}

func TestParserTopLevelErrors(test *testing.T) {
	cases := []syntaxErrorCase{
		{"u32 ;", CodeExpectedName, ";", false},
		{"u32 x = ;", CodeExpectedExpression, ";", false},
		{"u32 x = 1", CodeMissingSemicolon, "1", true},
		{"u32 x = 1\nu32 y = 2;", CodeMissingSemicolon, "1", true},
		{"u32 x = 1 u32 y = 2;", CodeMissingSemicolon, "1", true},
		{"const u32 X;", CodeExpectedToken, ";", false},
		{"const u32 = 1;", CodeExpectedName, "=", false},
		{"const X = 1;", CodeExpectedName, "=", false},
		{"struct { u32 a; }", CodeExpectedName, "{", false},
		{"struct P { u32 a }", CodeMissingSemicolon, "a", true},
		{"struct P { u32 a, b; }", CodeSeveralDeclarations, ",", false},
		{"struct P { u32 a = 1; u32 b; }", CodeExpectedToken, "=", false},
		{"struct P { u32 a; };", CodeStrayToken, "}", true},
		{"struct P u32 a;", CodeExpectedToken, "u32", false},
		{"struct P { struct Q q; u32 b; }", CodeExpectedType, "struct Q", false},
		{"struct P { u32 a; u32 f() { } }", CodeMissingSemicolon, "f", true},
		{"u32 f(u32 a,) { }", CodeExpectedType, ")", false},
		{"u32 f(u32) { }", CodeExpectedName, ")", false},
		{"u32 f(a) { }", CodeExpectedName, ")", false},
		{"u32 f(u32 a u32 b) { return a; }", CodeExpectedToken, "u32 b", false},
		{"u32 f();", CodeFunctionWithoutBody, ";", false},
		{"u32 f() return 1;", CodeBodyNeedsBraces, "return", false},
		{"export import a \"b\";", CodeExportMisplaced, "import", false},
		{"export export u32 a;", CodeExportMisplaced, "export u32", false},
		{"export;", CodeExpectedDeclaration, ";", false},
		{"import \"a.bokki\";", CodeExpectedName, "\"", false},
		{"import a;", CodeExpectedToken, ";", false},
		{"import a \"b\" u32 x;", CodeExpectedToken, "u32", false},
		{"import e \"env\" { f64 now() }", CodeMissingSemicolon, ")", true},
		{"import e \"env\" { f64 now() { } void g(); }", CodePrototypeWithBody, "{ }", false},
		{"return 1;", CodeExpectedDeclaration, "return", false},
		{"if (a) { }", CodeExpectedDeclaration, "if", false},
		{"x = 1;", CodeExpectedName, "=", false},
		{"}", CodeStrayToken, "}", false},
		{"u32 a = 0, b = 0;", CodeSeveralDeclarations, ",", false},
		{"u32 a, b;", CodeSeveralDeclarations, ",", false},
		{"f32[4][4] m;", CodeExpectedName, "[4] m", false},
		{"u8[]* p;", CodeExpectedName, "*", false},
		{"u32 a = { };", CodeExpectedExpression, "}", false},
		{"u32[2] a = { 1, };", CodeExpectedExpression, "}", false},
		{"u32[2] a = { 1 2 };", CodeExpectedToken, "2 }", false},
		{"a.1 b;", CodeExpectedName, "1", false},
		{"123;", CodeExpectedDeclaration, "123", false},
		{"enum Color { RED }", CodeMissingSemicolon, "Color", true},
		{"typedef u32 size_type;", CodeMissingSemicolon, "u32", true},
	}
	checkSyntaxErrors(test, cases, "u32 before;\n", "\nu32 after;")
	for _, item := range cases {
		tree, _ := parseText("u32 before;\n" + item.source + "\nu32 after;")
		names := ""
		for _, variable := range tree.Variables {
			names += string(variable.Name.Text([]byte("u32 before;\n"+item.source+"\nu32 after;"))) + " "
		}
		isUnclosed := item.at == ""
		if !strings.HasPrefix(names, "before ") || (!isUnclosed && !strings.HasSuffix(names, "after ")) {
			test.Errorf("%q: the declarations around the error were lost; globals are: %s", item.source, names)
		}
	}
}

func TestParserErrorsAtTheEndOfTheFile(test *testing.T) {
	cases := []syntaxErrorCase{
		{"export", CodeExpectedDeclaration, "", false},
		{"import a \"b\"", CodeExpectedToken, "", false},
		{"import e \"env\" { f64 now(); ", CodeExpectedToken, "", false},
		{"struct P { u32 a;", CodeExpectedToken, "", false},
		{"u32 f(", CodeExpectedType, "", false},
		{"u32 f() {", CodeExpectedToken, "", false},
		{"u32 f() { if (a) { while (b) { ", CodeExpectedToken, "", false},
		{"u32 f() { return a +", CodeExpectedExpression, "", false},
		{"u32", CodeExpectedName, "", false},
		{"const", CodeExpectedType, "", false},
		{"u32 a = cast(u32,", CodeExpectedExpression, "", false},
	}
	checkSyntaxErrors(test, cases, "u32 before;\n", "")
}

func TestParserStatementErrors(test *testing.T) {
	cases := []syntaxErrorCase{
		{"x;", CodeExpectedStatement, ";", false},
		{"a + b;", CodeExpectedStatement, "+", false},
		{"(f());", CodeExpectedStatement, ";", false},
		{"-f();", CodeExpectedStatement, ";", false},
		{"f() + 1;", CodeExpectedStatement, "+", false},
		{"f() g();", CodeMissingSemicolon, "f()", true},
		{"x = ;", CodeExpectedExpression, ";", false},
		{"x += ;", CodeExpectedExpression, ";", false},
		{"x = 1", CodeMissingSemicolon, "1", true},
		{"x = 1\n y = 2;", CodeMissingSemicolon, "1", true},
		{"x = 1 y = 2;", CodeMissingSemicolon, "1", true},
		{"x = a b;", CodeMissingSemicolon, "a", true},
		{"return 1 2;", CodeMissingSemicolon, "1", true},
		{"break", CodeMissingSemicolon, "break", true},
		{"continue x;", CodeMissingSemicolon, "continue", true},
		{"if x { }", CodeExpectedToken, "x", false},
		{"if (x { }", CodeExpectedToken, "{", false},
		{"if (x) y = 1;", CodeBodyNeedsBraces, "y", false},
		{"if (done) return 0;", CodeBodyNeedsBraces, "return", false},
		{"if (x) { } else y = 1;", CodeBodyNeedsBraces, "y", false},
		{"while (x) y();", CodeBodyNeedsBraces, "y", false},
		{"while x { }", CodeExpectedToken, "x", false},
		{"while () { }", CodeExpectedExpression, ")", false},
		{"if (a = b) { }", CodeAssignmentInside, "=", false},
		{"x = y = 1;", CodeAssignmentInside, "= 1", false},
		{"f(a += 1);", CodeAssignmentInside, "+=", false},
		{"else { }", CodeElseWithoutIf, "else", false},
		{"const u32 A = 1;", CodeDeclarationInFunction, "const", false},
		{"struct S { u32 a; }", CodeDeclarationInFunction, "struct", false},
		{"import a \"b\";", CodeDeclarationInFunction, "import", false},
		{"export u32 a;", CodeDeclarationInFunction, "export", false},
		{"i32 g() { return 1; }", CodeDeclarationInFunction, "(", false},
		{";", CodeStrayToken, ";", false},
		{"u32 a = 0, b = 0;", CodeSeveralDeclarations, ",", false},
		{"u32 a b;", CodeMissingSemicolon, "a", true},
		{"a * b += 1;", CodeExpectedToken, "+=", false},
		{"f(1, );", CodeExpectedExpression, ")", false},
		{"f(1 2);", CodeExpectedToken, "2", false},
		{"f(;", CodeExpectedExpression, ";", false},
		{"a[1;", CodeExpectedToken, ";", false},
		{"a[] = 1;", CodeExpectedExpression, "]", false},
		{"a. = 1;", CodeExpectedName, "=", false},
		{"a.if = 1;", CodeExpectedName, "if", false},
		{"x = (1 + 2;", CodeExpectedToken, ";", false},
		{"x = (1 + 2;\n y = 3;", CodeExpectedToken, ";", false},
		{"x = ();", CodeExpectedExpression, ")", false},
		{"x = size(u32;", CodeExpectedToken, ";", false},
		{"x = size(1);", CodeExpectedType, "1", false},
		{"x = cast(u32 y);", CodeExpectedToken, "y", false},
		{"x = cast(u32, );", CodeExpectedExpression, ")", false},
		{"x = cast(, y);", CodeExpectedType, ",", false},
		{"x = (f32)count;", CodeParenthesizedType, "count", false},
		{"x = .5;", CodeExpectedExpression, ".", false},
		{"x = a +;", CodeExpectedExpression, ";", false},
		{"x = a + * ;", CodeExpectedExpression, ";", false},
		{"x = {1};", CodeExpectedExpression, "{", false},
		{"x = a > b ? a : b;", CodeConditionalOperator, "?", false},
		{"x = if;", CodeExpectedExpression, "if", false},
		{"u32 while = 1;", CodeExpectedName, "while", false},
		{"for (i = 0; i < n; i += 1) { f(); }", CodeAbsentConstruct, "for", false},
		{"switch (x) { }", CodeMissingSemicolon, ")", true},
		{"{ x = 1;", CodeExpectedToken, "", false},
	}
	checkSyntaxErrors(test, cases, "void f() {\n", "\n}\nu32 after;")
}

func TestParserHelpLines(test *testing.T) {
	cases := []struct{ source, help string }{
		{"void f() { if (a = b) { } }", "=="},
		{"void f() { if (x) return; }", "{ }"},
		{"void f() { x = (f32)count; }", "cast(f32, value)"},
		{"void f() { for (i = 0; i < n; i += 1) { } }", "while"},
		{"void f() { switch (x) { } }", "if and else"},
		{"void f() { i32 a = 0, b = 0; }", "separate declaration"},
		{"void f() { x = .5; }", "0.5"},
		{"struct P { u32 a; };", "does not end with ';'"},
		{"f32[4][4] m;", "m[row * 4 + column]"},
		{"struct P { struct Q q; }", "without 'struct'"},
		{"u32 f();", "host import block"},
		{"enum Color { RED }", "const"},
	}
	for _, item := range cases {
		_, found := parseText(item.source)
		if len(found) != 1 || !strings.Contains(found[0].Help, item.help) {
			test.Errorf("%q: want one diagnostic whose help mentions %q, got%s", item.source, item.help, describeDiagnostics(found))
		}
	}
}

func TestParserReportsSeveralErrorsWithoutCascades(test *testing.T) {
	source := `u32 a = ;
struct P { u32 x u32 y; f32 z; }
u32 f(u32 n) {
    u32 total = (n + ;
    while (n > 0) {
        total += n
        n -= 1;
        if (n == 3) break;
    }
    return total;
}
u32 g() { return 1 }
import e "env" { void h() }
u32 last = 1;
`
	tree, found := parseText(source)
	want := []struct {
		code string
		line int
	}{
		{CodeExpectedExpression, 1},
		{CodeMissingSemicolon, 2},
		{CodeExpectedExpression, 4},
		{CodeMissingSemicolon, 6},
		{CodeBodyNeedsBraces, 8},
		{CodeMissingSemicolon, 12},
		{CodeMissingSemicolon, 13},
	}
	if len(found) != len(want) {
		test.Fatalf("got %d diagnostics, want %d%s", len(found), len(want), describeDiagnostics(found))
	}
	for index, item := range want {
		if found[index].Code != item.code || found[index].Line != item.line {
			test.Errorf("diagnostic %d: got %s on line %d, want %s on line %d", index, found[index].Code, found[index].Line, item.code, item.line)
		}
	}
	if len(tree.Functions) != 2 || len(tree.Imports) != 1 {
		test.Errorf("got %d functions and %d imports, want 2 and 1", len(tree.Functions), len(tree.Imports))
	}
	lastGlobal := tree.Variables[len(tree.Variables)-1]
	if string(lastGlobal.Name.Text([]byte(source))) != "last" || !lastGlobal.IsGlobal {
		test.Errorf("the declaration after the errors was lost")
	}
}

func TestParserSkipsWhatTheTokenizerReported(test *testing.T) {
	cases := []struct {
		source string
		code   string
	}{
		{"void f() { i++; x = 1; }", CodeIncrementOperator},
		{"void f() { x = a ? b : c; y = 2; }", CodeConditionalOperator},
		{"void f() { x = \"open;\n y = 2; }", CodeUnterminatedString},
		{"void f() { x = @; y = 2; }", CodeUnexpectedCharacter},
		{"u32 a = 1_000; u32 b = 017;", CodeNumberSuffix},
		{"void f() { p->x = 1; }", CodeArrowOperator},
		{"void f() { /* note */ x = 1; }", CodeBlockComment},
	}
	for _, item := range cases {
		_, found := parseText(item.source)
		for _, reported := range found {
			isLexical := strings.HasPrefix(reported.Code, "B00")
			if !isLexical {
				test.Errorf("%q: the parser reported again%s", item.source, describeDiagnostics(found))
				break
			}
		}
		if len(found) == 0 || found[0].Code != item.code {
			test.Errorf("%q: want %s first, got%s", item.source, item.code, describeDiagnostics(found))
		}
	}
	dump, found := parseText("void f() { p->x = 1; }")
	if len(found) != 1 {
		test.Fatalf("want one diagnostic for '->'")
	}
	got := treeDump{tree: dump, source: []byte("void f() { p->x = 1; }")}.module()
	if got != "(function void f () { (= (member p x) 1) })" {
		test.Errorf("'->' should parse like '.', got %s", got)
	}
}

func TestParserNestingLimit(test *testing.T) {
	deep := "u32 a = " + strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000) + ";\nu32 b = 2;"
	tree, found := parseText(deep)
	if len(found) != 1 || found[0].Code != CodeNestingTooDeep {
		test.Fatalf("want one nesting diagnostic, got%s", describeDiagnostics(found))
	}
	if len(tree.Variables) != 1 {
		test.Errorf("the declaration after the deep one was lost")
	}
	allowed := "u32 a = " + strings.Repeat("(", 200) + "1" + strings.Repeat(")", 200) + ";"
	parseClean(test, allowed)
	blocks := "void f() " + strings.Repeat("{", 300) + strings.Repeat("}", 300)
	parseClean(test, blocks)
	chain := "void f() { if (a) { }" + strings.Repeat(" else if (a) { }", 400) + " }"
	parseClean(test, chain)
}

func TestParseAcceptsTokensWithoutEnd(test *testing.T) {
	source := []byte("u32 a = 1;")
	tokens, _ := tokenizeText(string(source))
	tree := Parse(source, tokens[:len(tokens)-1], testFileName, &diagnostic.List{})
	if len(tree.Variables) != 1 {
		test.Fatalf("got %d variables", len(tree.Variables))
	}
	empty := Parse(nil, nil, testFileName, &diagnostic.List{})
	if len(empty.Declarations) != 0 {
		test.Fatalf("an empty file has no declarations")
	}
}
