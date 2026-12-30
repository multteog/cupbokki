package bokki

import (
	"strings"
	"testing"
)

// Blocks that lie next to each other may declare the same name, with different types.
func TestSiblingBlocksReuseNames(test *testing.T) {
	test.Parallel()
	runProgram(test, `
export f32 total(u32 count) {
    f32 sum = 0.0;
    u32 index = 0;
    while (index < count) { u32 step = index * 2; sum += cast(f32, step); index += 1; }
    index = 0;
    while (index < count) { f32 step = 0.5; sum += step; index += 1; }
    if (count > 100) { i64 step = 7; sum += cast(f32, step); } else { f64 step = 0.25; sum += cast(f32, step); }
    { u32 step; sum += cast(f32, step); }
    return sum;
}
export u32 addresses() {
    u32 result = 0;
    { u32 value = 3; u32* pointer = &value; *pointer += 1; result += value; }
    { f32 value = 2.5; result += cast(u32, value * 2.0); }
    { u32[4] value; value[1] = 9; result += value[1] + value[0]; }
    { u32 value; result += value; }
    return result;
}
export u32 zeroed(u32 rounds) {
    u32 result = 0;
    u32 round = 0;
    while (round < rounds) {
        { u32 fresh; result += fresh; fresh = 5; }
        { u32 fresh; result += fresh; fresh = 7; }
        round += 1;
    }
    return result;
}
`, `
assert.strictEqual(exports.total(3), 0 + 2 + 4 + 1.5 + 0.25);
assert.strictEqual(exports.total(101), 10100 + 50.5 + 7);
assert.strictEqual(exports.addresses(), 4 + 5 + 9);
assert.strictEqual(exports.zeroed(3), 0);
`)
}

// A variable or a parameter hides a function, a global, a constant or an import of the file
// from its declaration to the end of its block; its own initial value still sees the file.
func TestLocalsHideNamesOfTheFile(test *testing.T) {
	test.Parallel()
	runProgram(test, `
const u32 limit = 10;
u32 count = 100;
u32 length(u32 value) { return value + 1; }
u32 scale(u32 value) { return value * 3; }
export u32 initializerSeesTheFunction(u32 value) {
    u32 length = length(value);
    return length;
}
export u32 parameterHides(u32 scale, u32 count) {
    return scale + count;
}
export u32 hiddenUntilTheBlockEnds(u32 value) {
    u32 result = 0;
    {
        u32 count = count + value;
        u32 limit = limit * 2;
        result = count + limit;
    }
    return result + count + limit + scale(1);
}
export u32 globalStaysUntouched() {
    { u32 count = 5; count += 1; u32* pointer = &count; *pointer += 1; }
    return count;
}
`, `
assert.strictEqual(exports.initializerSeesTheFunction(4), 5);
assert.strictEqual(exports.parameterHides(2, 3), 5);
assert.strictEqual(exports.hiddenUntilTheBlockEnds(1), 101 + 20 + 100 + 10 + 3);
assert.strictEqual(exports.globalStaysUntouched(), 100);
`)
}

// A name that stands for a variable keeps the function and the global of the same name out of
// the module when nothing else uses them.
func TestHiddenNamesAreNotLive(test *testing.T) {
	test.Parallel()
	module := compileModule(test, `
u32 count = 7;
u32 length(u32 value) { return value + 1; }
export u32 f(u32 length) {
    u32 count = length;
    u32* pointer = &count;
    return *pointer + count;
}
`, Options{})
	if names := functionNames(module); !sameNames(names, "f") {
		test.Errorf("the functions are %v, expected only f", names)
	}
	if len(module.Globals) != 1 || module.Globals[0].Identifier != stackPointerName {
		test.Errorf("the hidden global was kept: %+v", module.Globals)
	}
	module = compileModule(test, `
u32 count = 7;
u32 length(u32 value) { return value + 1; }
export u32 f(u32 value) {
    u32 result = length(value) + count;
    { u32 length = 1; u32 count = 2; result += length + count; }
    return result + length(count);
}
`, Options{})
	if names := functionNames(module); !sameNames(names, "length", "f") {
		test.Errorf("the functions are %v, expected length and f", names)
	}
	if len(module.Globals) != 1 || module.Globals[0].Identifier != "count" {
		test.Errorf("the global count is missing: %+v", module.Globals)
	}
}

// The standard library uses "text" as the name of parameters; a file that imports a module
// under that name may do the same.
func TestParameterHidesImport(test *testing.T) {
	test.Parallel()
	files := map[string]string{"text.bokki": `export u32 twice(u32 value) { return value * 2; }`}
	source := `
import text "text.bokki";
export u32 f(u32 value) { return text.twice(value); }
export u32 g(u8[] text) { return text.length; }
export u32 h(u32 value) { u32 result = text.twice(value); u8[] text = "abc"; return result + text.length; }
`
	module, found := Compile([]byte(source), Options{Path: "main.bokki", ReadFile: fileReader(files)})
	if len(found) != 0 || module == nil {
		test.Fatalf("unexpected diagnostics:\n%s", describeDiagnostics(found))
	}
}

func TestLocalScopeDiagnostics(test *testing.T) {
	test.Parallel()
	for _, item := range []struct {
		source  string
		code    string
		message string
	}{
		{`u32 length(u32 v) { return v; } void f() { u32 length = 1; length(2); }`, CodeNotCallable, "the variable 'length' cannot be called"},
		{`void f(u32 a) { { u32 a; } }`, CodeDuplicateName, "'a' is declared twice in the function 'f'"},
		{`void f() { u32 a; u32 a; }`, CodeDuplicateName, "'a' is declared twice in the function 'f'"},
		{`void f() { { u32 a; } a = 1; }`, CodeOutOfScope, "'a' is not visible here"},
		{`struct S { u32 a; } void f() { u32 S; }`, CodeShadowedName, "the variable 'S' has the name of a type of the file"},
		{`struct S { u32 a; } void f(u32 S) { }`, CodeShadowedName, "the parameter 'S' has the name of a type of the file"},
		{`void f() { u32 a = a; }`, CodeUndefinedName, "'a' is not defined"},
	} {
		_, found := Compile([]byte(item.source), Options{})
		found = errorsAmong(found)
		if len(found) != 1 || found[0].Code != item.code || !strings.Contains(found[0].Message, item.message) {
			test.Errorf("%s\nexpected %s %q, found:\n%s", item.source, item.code, item.message, describeDiagnostics(found))
		}
	}
}

// These identifiers share the same first byte and length. The scope filter
// must never let one declaration stand in for another, even across kinds.
func TestScopeFilterCollisions(t *testing.T) {
	t.Parallel()
	files := map[string]string{"geo.bokki": "export u32 bump(u32 x) { return x+1; }"}
	const source = `
import gmod "geo.bokki";
struct gvec { u32 x; }
u32 gone = 11;
u32 gval = 7;
u32 gfun(u32 x) { return x+gval; }
u32 gdel(u32 x) { return x+gone; }
export u32 gsum(u32 gdel) {
    u32 gone = gdel+1;
    u32 gtmp = gmod.bump(gone);
    { u32 gmod = 3; gtmp += gmod; }
    return gfun(gtmp);
}
`
	opts := Options{Path: "main.bokki", ReadFile: fileReader(files)}
	module := compileModule(t, source, opts)
	if names := globalNames(module); names != "gval" {
		t.Fatalf("live globals: %s", names)
	}
	if names := functionNames(module); len(names) != 3 || !strings.Contains(strings.Join(names, " "), "bump") {
		t.Fatalf("live functions: %v", names)
	}
	for _, decl := range []string{
		"export u32 bad(u32 gvec) { return gvec; }",
		"export u32 bad() { u32 gvec = 1; return gvec; }",
	} {
		_, found := Compile([]byte(source+decl), opts)
		errs := errorsAmong(found)
		if len(errs) != 1 || errs[0].Code != CodeShadowedName {
			t.Fatalf("expected a type shadow diagnostic for %s: %v", decl, found)
		}
	}
}
