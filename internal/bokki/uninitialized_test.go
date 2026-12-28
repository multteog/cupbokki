package bokki

import (
	"strings"
	"testing"
)

func TestUninitializedLocalsAreNotFilled(test *testing.T) {
	source := `
struct Node { u32 count; i32[30] slots; }
struct Pair { i32 a; f64 b; }
export i32 zeroed(i32 depth) {
    i32[128] stack;
    stack[0] = depth;
    return stack[0] + stack[127];
}
export i32 raw(i32 depth) {
    i32[128] stack = uninitialized;
    u32 top = 0;
    while (depth > 0) { stack[top] = depth; top += 1; depth -= 1; }
    i32 total = 0;
    while (top > 0) { top -= 1; total += stack[top]; }
    return total;
}
export u32 node(u32 count) {
    Node node = uninitialized;
    node.count = count;
    node.slots[29] = 5;
    return node.count + cast(u32, node.slots[29]);
}
export i32 pair(i32 a) {
    Pair pair = uninitialized;
    pair.a = a;
    pair.b = 2.5;
    return pair.a + cast(i32, pair.b);
}
export i32 inLoop(i32 rounds) {
    i32 total = 0;
    while (rounds > 0) {
        i32[4] window = uninitialized;
        window[rounds & 3] = rounds;
        total += window[rounds & 3];
        rounds -= 1;
    }
    return total;
}
`
	found := listingsOf(test, source, Options{})
	if !strings.Contains(found["zeroed"], "memory.fill") {
		test.Errorf("an array without an initial value is filled with zeros: %s", found["zeroed"])
	}
	for _, name := range []string{"raw", "node", "pair", "inLoop"} {
		if strings.Contains(found[name], "memory.fill") || strings.Contains(found[name], "const 0; local.set") {
			test.Errorf("%s fills its uninitialized variable: %s", name, found[name])
		}
	}
	runProgram(test, source, `
assert.strictEqual(exports.zeroed(7), 7);
assert.strictEqual(exports.raw(10), 55);
assert.strictEqual(exports.raw(0), 0);
assert.strictEqual(exports.node(3), 8);
assert.strictEqual(exports.pair(4), 6);
assert.strictEqual(exports.inLoop(5), 15);
`)
}

// Where the program declares the name, uninitialized stands for that declaration.
func TestUninitializedStaysAnOrdinaryName(test *testing.T) {
	runProgram(test, `
struct Pair { i32 a; i32 b; }
export i32 local(i32 x) {
    i32 uninitialized = x + 1;
    i32 copy = uninitialized;
    return copy;
}
export i32 parameter(i32 uninitialized) { i32 copy = uninitialized; return copy * 2; }
export i32 structure(i32 x) {
    Pair uninitialized = Pair.make(x, 3);
    Pair copy = uninitialized;
    return copy.a + copy.b;
}
`, `
assert.strictEqual(exports.local(4), 5);
assert.strictEqual(exports.parameter(4), 8);
assert.strictEqual(exports.structure(4), 7);
`)
	runProgram(test, `
struct Pair { i32 a; i32 b; }
Pair uninitialized;
export i32 global() { uninitialized.a = 6; uninitialized.b = 7; Pair copy = uninitialized; uninitialized.a = 0; return copy.a * copy.b; }
`, `assert.strictEqual(exports.global(), 42);`)
}

func TestUninitializedErrors(test *testing.T) {
	cases := []struct {
		source  string
		code    string
		message string
	}{
		{"export i32 f() { i32 x = uninitialized; return x; }", CodeTypeMisuse, "'uninitialized' leaves a local array or structure without its zeros, but 'x' has the type i32"},
		{"export f32 f() { f32x4 v = uninitialized; return v[0]; }", CodeTypeMisuse, "'uninitialized' leaves a local array or structure without its zeros, but 'v' has the type f32x4"},
		{"export i32 f() { i32[4] a = (uninitialized); return a[0]; }", CodeNotAssignable, ""},
		{"i32[4] table = uninitialized;\nexport i32 f() { return table[0]; }", "", ""},
		{"export i32 f() { i32[4] a; a[0] = uninitialized; return a[0]; }", CodeUndefinedName, ""},
	}
	for _, item := range cases {
		_, found := Compile([]byte(item.source), Options{})
		isWanted := len(found) != 0 && (item.code == "" || found[0].Code == item.code) && (item.message == "" || found[0].Message == item.message)
		if !isWanted {
			test.Errorf("%s\nfound %s\nwanted %s: %s", item.source, describeDiagnostics(found), item.code, item.message)
		}
	}
}
