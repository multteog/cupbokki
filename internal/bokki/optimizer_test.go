package bokki

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

// A real constant is written in its shortest form and still has exactly the same value.
func TestShortRealConstants(test *testing.T) {
	literals := []string{
		"0.0", "-0.0", "1.0", "-1.0", "2.0", "63.0", "64.0", "-64.0", "-65.0", "8191.0", "8192.0", "-8192.0", "-8193.0",
		"100000.0", "16777216.0", "16777217.0", "2147483647.0", "2147483648.0", "-2147483648.0", "-2147483649.0", "4294967296.0",
		"0.5", "-0.5", "0.1", "1.5", "0.75", "3.141592653589793", "1.0e10", "1.0e-10", "1.0e38", "3.5e38", "1.0e39", "1.0e300", "5.0e-324",
		"1.401298464324817e-45", "0.3333333432674408", "2.5e-3", "1.0e300 * 1.0e300", "-1.0e300 * 1.0e300", "0.0 / 0.0",
	}
	var source, script strings.Builder
	for index, literal := range literals {
		name := unsignedText(uint64(index))
		source.WriteString("export f64 double" + name + "() { return " + literal + "; }\n")
		script.WriteString("assert.ok(Object.is(exports.double" + name + "(), " + literal + "), 'f64 " + literal + "');\n")
		isSingle := !strings.Contains(literal, "e300") && !strings.Contains(literal, "e39") && !strings.Contains(literal, "3.5e38") && !strings.Contains(literal, "e-324")
		if isSingle {
			source.WriteString("export f32 single" + name + "() { return " + literal + "; }\n")
			source.WriteString("export f32 sum" + name + "(f32 a) { return a + " + literal + "; }\n")
			script.WriteString("assert.ok(Object.is(exports.single" + name + "(), Math.fround(" + literal + ")), 'f32 " + literal + "');\n")
			script.WriteString("assert.ok(Object.is(exports.sum" + name + "(0.25), Math.fround(0.25 + Math.fround(" + literal + "))), 'f32 sum " + literal + "');\n")
		}
	}
	runProgram(test, source.String(), script.String())
	runProgramWith(test, source.String(), Options{Shrink: true}, "", script.String())

	const shapes = `
export f64 whole() { return 3.0; }
export f64 negative() { return -100000.0; }
export f64 largest() { return 2147483647.0; }
export f64 tooLarge() { return 2147483648.0; }
export f64 half() { return 0.5; }
export f64 tenth() { return 0.1; }
export f64 negativeZero() { return -0.0; }
export f32 small() { return 8191.0; }
export f32 notShorter() { return 8192.0; }
export f32 singleHalf() { return 0.5; }
export f32 singleNegativeZero() { return -0.0; }
`
	expectListings(test, listingsOf(test, shapes, Options{}), map[string]string{
		"whole":              "i32.const 3; f64.convert_i32_s",
		"negative":           "i32.const -100000; f64.convert_i32_s",
		"largest":            "i32.const 2147483647; f64.convert_i32_s",
		"tooLarge":           "f32.const 2.1474836e+09; f64.promote_f32",
		"half":               "f32.const 0.5; f64.promote_f32",
		"tenth":              "f64.const 0.1",
		"negativeZero":       "f32.const -0; f64.promote_f32",
		"small":              "f32.const 8191",
		"notShorter":         "f32.const 8192",
		"singleHalf":         "f32.const 0.5",
		"singleNegativeZero": "f32.const -0",
	})
	expectListings(test, listingsOf(test, shapes, Options{Unoptimized: true}), map[string]string{
		"whole": "f64.const 3", "negative": "f64.const -100000", "largest": "f64.const 2.147483647e+09", "tooLarge": "f64.const 2.147483648e+09",
		"half": "f64.const 0.5", "tenth": "f64.const 0.1", "negativeZero": "f64.const -0",
		"small": "f32.const 8191", "notShorter": "f32.const 8192", "singleHalf": "f32.const 0.5", "singleNegativeZero": "f32.const -0",
	})
}

func TestShrinkLoopConstants(t *testing.T) {
	const source = `
export f64 selectValue(u32 n) {
    while (n > 0) {
        if (n == 1) { return -0.0; }
        if (n == 2) { return 0.1; }
        return 2147483648.0;
    }
    return 0.0;
}
export f64 update(u32 n, f64 x) {
    while (n > 0) { x = x * 0.5 + 3.0; n -= 1; }
    return x;
}`
	shrink := Options{Shrink: true}
	got := listingsOf(t, source, shrink)
	if !strings.Contains(got["selectValue"], "f64.const 0.1") {
		t.Fatalf("inexact constant was narrowed: %s", got["selectValue"])
	}
	if !strings.Contains(got["update"], "f32.const 0.5; f64.promote_f32; f64.mul; i32.const 3; f64.convert_i32_s") {
		t.Fatalf("expected compact loop constants: %s", got["update"])
	}
	runProgramWith(t, source, shrink, "", `
assert.ok(Object.is(exports.selectValue(1), -0));
assert.equal(exports.selectValue(2), 0.1);
assert.equal(exports.selectValue(3), 2147483648);
assert.equal(exports.update(3, 2), 5.5);
`)
	shrink.Unoptimized = true
	plain := listingsOf(t, source, shrink)
	if !strings.Contains(plain["update"], "f64.const 0.5; f64.mul; f64.const 3") {
		t.Fatalf("unoptimized constants changed: %v", plain)
	}
}

// A declaration that stores zero in a local that is still zero writes nothing; inside a loop
// and inside an inlined body the store stays, because the local may hold an older value.
func TestRedundantZeroInitializers(test *testing.T) {
	const source = `
struct Pair { f32 x; u8 small; i64 wide; }
u32 helper(u32 a) { u32 total = 0; total += a; total += a; total += a; return total * total * total + total; }
export u32 plain(u32 a) { u32 x = 0; i64 wide = 0; f32 single = 0.0; f64 double = 0.0; u8[] text = slice(cast(u8*, null), 0); return x + a; }
export f64 notZero(u32 a) { u32 x = 1; f64 negative = -0.0; f32 one = 1.0; return negative; }
export i64 structure() { Pair pair = Pair.make(0.0, 0, 0); return pair.wide; }
export i64 structureWithValue() { Pair pair = Pair.make(0.0, 3, 0); return pair.wide + cast(i64, pair.small); }
export u32 looped(u32 a) {
    u32 total = 0;
    u32 index = 0;
    while (index < a) { u32 fresh = 0; fresh += index; total += fresh; index += 1; }
    return total;
}
export u32 block(u32 a) { if (a > 1) { u32 inner = 0; inner += a; return inner; } return 0; }
export u32 inlined(u32 a) { return helper(a) + 1; }
export u32 viaFrame(u32 a) { u32 inFrame = 0; u32* pointer = &inFrame; *pointer += a; u32 after = 0; return inFrame + after; }
`
	found := listingsOf(test, source, Options{InlineLimit: 100000, Unoptimized: false})
	for name, wanted := range map[string]string{
		"plain":              "local.get 1; local.get 0; i32.add",
		"notZero":            "i32.const 1; drop; f32.const -0; f64.promote_f32; local.set 1; f32.const 1; drop; local.get 1",
		"structure":          "local.get 0",
		"structureWithValue": "f32.const 0; i32.const 3; i64.const 0; local.set 0; local.set 1; drop; local.get 0; local.get 1; i64.extend_i32_u; i64.add",
		"looped":             "loop; local.get 2; local.get 0; i32.lt_u; if; i32.const 0; local.tee 3; local.get 2; i32.add; local.set 3; local.get 1; local.get 3; i32.add; local.set 1; local.get 2; i32.const 1; i32.add; local.set 2; br 1; end; end; local.get 1",
		"block":              "local.get 0; i32.const 1; i32.gt_u; if; local.get 1; local.get 0; i32.add; local.tee 1; return; end; i32.const 0",
	} {
		if found[name] != wanted {
			test.Errorf("%s:\n  found  %s\n  wanted %s", name, found[name], wanted)
		}
	}
	if !strings.Contains(found["inlined"], "i32.const 0; local.tee") || strings.Contains(found["inlined"], "call") {
		test.Errorf("an inlined body must set its local to zero: %s", found["inlined"])
	}
	if !strings.Contains(found["viaFrame"], "i32.const 0; i32.store") {
		test.Errorf("a variable in the frame must be set to zero: %s", found["viaFrame"])
	}
	runProgram(test, source, `
assert.strictEqual(exports.plain(5), 5);
assert.ok(Object.is(exports.notZero(1), -0));
assert.strictEqual(exports.structure(), 0n);
assert.strictEqual(exports.structureWithValue(), 3n);
assert.strictEqual(exports.looped(10), 45);
assert.strictEqual(exports.block(7), 7);
assert.strictEqual(exports.block(1), 0);
const helper = (a) => { const total = 3 * a; return (Math.imul(Math.imul(total, total), total) + total) >>> 0; };
for (const a of [0, 1, 7, 1000]) assert.strictEqual(exports.inlined(a) >>> 0, (helper(a) + 1) >>> 0);
assert.strictEqual(exports.viaFrame(9), 9);
assert.strictEqual(exports.viaFrame(9), 9);
`)
}

// "local.set n; local.get n" becomes "local.tee n", also across the boundary of two statements
// and where an operand was moved in front of another.
func TestSetAndGetBecomeTee(test *testing.T) {
	const source = `
export u32 chain(u32 a) { u32 x = a * 3; u32 y = x + 1; return 5 - y; }
export u32 reversed(u32 a) { u32 x = a * 3; return 5 - x; }
export u32 other(u32 a) { u32 x = a * 3; u32 y = a + 1; return x - y; }
export u32 looped(u32 a) { u32 x = 1; while (x < a) { x = x * 2; } return x; }
export u32 branches(u32 a) { u32 x = a + 1; if (x > 3) { x = x + 2; } return x; }
`
	expectListings(test, listingsOf(test, source, Options{}), map[string]string{
		"chain":    "local.get 0; i32.const 3; i32.mul; i32.const 1; i32.add; local.set 1; i32.const 5; local.get 1; i32.sub",
		"reversed": "local.get 0; i32.const 3; i32.mul; local.set 1; i32.const 5; local.get 1; i32.sub",
		"other":    "local.get 0; i32.const 3; i32.mul; local.set 1; local.get 0; i32.const 1; i32.add; local.set 2; local.get 1; local.get 2; i32.sub",
		"looped":   "i32.const 1; local.set 1; loop; local.get 1; local.get 0; i32.lt_u; if; local.get 1; i32.const 1; i32.shl; local.set 1; br 1; end; end; local.get 1",
		"branches": "local.get 0; i32.const 1; i32.add; local.tee 1; i32.const 3; i32.gt_u; if; local.get 1; i32.const 2; i32.add; local.set 1; end; local.get 1",
	})
	runProgram(test, source, `
for (const a of [0, 1, 2, 3, 9, 100, 0xFFFFFFFF]) {
  const x = Math.imul(a, 3) >>> 0;
  assert.strictEqual(exports.chain(a) >>> 0, (5 - (x + 1)) >>> 0);
  assert.strictEqual(exports.reversed(a) >>> 0, (5 - x) >>> 0);
  assert.strictEqual(exports.other(a) >>> 0, (x - (a + 1)) >>> 0);
  const next = (a + 1) >>> 0;
  assert.strictEqual(exports.branches(a) >>> 0, next > 3 ? (next + 2) >>> 0 : next);
}
assert.strictEqual(exports.looped(100), 128);
`)
}

const logicalShapes = `
import host "env" { i32 note(i32 value); }
i32[4] table = { 1, 2, 3, 4 };
export i32 flatAnd(i32 a, i32 b) { if (a < 3 && b > 4) { return 1; } return 0; }
export i32 flatOr(i32 a, i32 b) { if (a < 3 || b > 4) { return 1; } return 0; }
export i32 flatValue(i32 a, i32 b) { return a < 3 && b; }
export i32 flatTruth(i32 a, i32 b) { if (a && b) { return 1; } return 0; }
export i32 flatOrValue(i32 a, i32 b) { return a || b; }
export i32 nested(i32 a, i32 b) { if (a < 3 && host.note(b) != 0 && table[a] == 2) { return 1; } return 0; }
export i32 withElse(i32 a, i32 b) { if (a < 3 && host.note(b) != 0) { return 1; } else { return 2; } }
export i32 orCall(i32 a, i32 b) { if (a < 3 || host.note(b) != 0) { return 1; } return 0; }
export i32 valueCall(i32 a, i32 b) { return a < 3 && host.note(b) != 0; }
export i32 loopAnd(i32 a, i32 b) { i32 i = 0; while (i < a && table[i] != b) { i += 1; } return i; }
export i32 loopOr(i32 a, i32 b) { i32 i = 0; while (i < a || host.note(i) < b) { i += 1; } return i; }
export i32 loopMixed(i32 a, i32 b) { i32 i = 0; while (i < 10 && (table[i & 3] != b || host.note(i) != 0) && !(i == a)) { i += 1; } return i; }
export i32 jumps(i32 a, i32 b) {
    i32 i = 0;
    i32 total = 0;
    while (true) {
        i += 1;
        if (i > a) { break; }
        if (i == b) { continue; }
        if (i > 5 && host.note(i) == 0) { break; }
        if (i == 3 || host.note(i) == 1) { continue; }
        total += i;
    }
    return total;
}
i32 counter = 0;
export void early(i32 a) { if (a == 0) { return; } counter += a; if (a > 5 && host.note(a) != 0) { return; } counter += 1; }
export i32 count() { return counter; }
`

func TestUnsignedZeroComparisons(t *testing.T) {
	const source = `
export i32 positive(u32 x) { return x > 0; }
export i32 zero(u32 x) { return x < 1; }
export i32 wide(u64 x) { return x >= 1; }
export i32 wideZero(u64 x) { return x <= 0; }
export i32 signed(i32 x) { return x > 0; }
export i32 branch(u32 x) { if (x >= 1) { return 7; } return 9; }
export i32 inverted(u32 x) { if (!(x > 0)) { return 7; } return 9; }
export i32 pair(u32 x, u32 y) { return x > 0 && y >= 1; }
export i32 either(u32 x, u32 y) { if (x != 0 || y > 0) { return 1; } return 0; }
export i32 guarded(u32 x, u32 y) { return x > 0 && 1 / y != 0; }
`
	found := listingsOf(t, source, Options{})
	for name, want := range map[string]string{
		"positive": "local.get 0; i32.eqz; i32.eqz",
		"zero":     "local.get 0; i32.eqz",
		"wide":     "local.get 0; i64.eqz; i32.eqz",
		"wideZero": "local.get 0; i64.eqz",
		"signed":   "local.get 0; i32.const 0; i32.gt_s",
		"branch":   "local.get 0; if; i32.const 7; return; end; i32.const 9",
		"inverted": "local.get 0; i32.eqz; if; i32.const 7; return; end; i32.const 9",
	} {
		if found[name] != want {
			t.Errorf("%s: got %s, want %s", name, found[name], want)
		}
	}
	runProgram(t, source, `
const inputs = [0, 1, 2, 65536, 0x80000000, 0xffffffff];
for (const x of inputs) {
  assert.equal(exports.positive(x), Number(x > 0));
  assert.equal(exports.zero(x), Number(x === 0));
  assert.equal(exports.signed(x), Number((x | 0) > 0));
  assert.equal(exports.branch(x), x ? 7 : 9);
  assert.equal(exports.inverted(x), x ? 9 : 7);
  for (const y of inputs) {
    assert.equal(exports.pair(x, y), Number(x > 0 && y > 0));
    assert.equal(exports.either(x, y), Number(x > 0 || y > 0));
  }
}
for (const x of [0n, 1n, 1n << 32n, 1n << 63n, (1n << 64n) - 1n]) {
  assert.equal(exports.wide(x), Number(x !== 0n));
  assert.equal(exports.wideZero(x), Number(x === 0n));
}
assert.equal(exports.guarded(0, 0), 0);
assert.equal(exports.guarded(0x80000000, 1), 1);
assert.throws(() => exports.guarded(2, 0), WebAssembly.RuntimeError);
`)
}

// && and || need no branch when the right operand is pure, become nested ifs and separate exits
// of a loop otherwise, and a condition around nothing but a jump becomes br_if. The right
// operand runs exactly when the left one does not decide.
func TestLogicalOperatorsAsBranches(test *testing.T) {
	found := listingsOf(test, logicalShapes, Options{})
	for name, wanted := range map[string]string{
		"early":       "local.get 0; i32.eqz; br_if 0; global.get 0; local.get 0; i32.add; global.set 0; local.get 0; i32.const 5; i32.gt_s; if; local.get 0; call 0; br_if 1; end; global.get 0; i32.const 1; i32.add; global.set 0",
		"flatAnd":     "local.get 0; i32.const 3; i32.lt_s; local.get 1; i32.const 4; i32.gt_s; i32.and; if; i32.const 1; return; end; i32.const 0",
		"flatOr":      "local.get 0; i32.const 3; i32.lt_s; local.get 1; i32.const 4; i32.gt_s; i32.or; if; i32.const 1; return; end; i32.const 0",
		"flatOrValue": "local.get 0; i32.eqz; i32.eqz; local.get 1; i32.eqz; i32.eqz; i32.or",
		"flatTruth":   "local.get 0; i32.eqz; i32.eqz; local.get 1; i32.mul; if; i32.const 1; return; end; i32.const 0",
		"flatValue":   "local.get 0; i32.const 3; i32.lt_s; local.get 1; i32.eqz; i32.eqz; i32.and",
		"jumps":       "block; loop; local.get 2; i32.const 1; i32.add; local.tee 2; local.get 0; i32.gt_s; br_if 1; local.get 2; local.get 1; i32.eq; br_if 0; local.get 2; i32.const 5; i32.gt_s; if; local.get 2; call 0; i32.eqz; br_if 2; end; local.get 2; i32.const 3; i32.eq; br_if 0; local.get 2; call 0; i32.const 1; i32.eq; br_if 0; local.get 3; local.get 2; i32.add; local.set 3; br 0; end; end; local.get 3",
		"loopAnd":     "loop; local.get 2; local.get 0; i32.lt_s; if; local.get 2; i32.const 2; i32.shl; i32.const 65536; i32.add; i32.load; local.get 1; i32.ne; if; local.get 2; i32.const 1; i32.add; local.set 2; br 2; end; end; end; local.get 2",
		"loopMixed":   "block; loop; local.get 2; i32.const 10; i32.ge_s; br_if 1; local.get 2; i32.const 3; i32.and; i32.const 2; i32.shl; i32.load offset=65536; local.get 1; i32.eq; if; local.get 2; call 0; i32.eqz; br_if 2; end; local.get 2; local.get 0; i32.eq; br_if 1; local.get 2; i32.const 1; i32.add; local.set 2; br 0; end; end; local.get 2",
		"loopOr":      "block; loop; local.get 2; local.get 0; i32.ge_s; if; local.get 2; call 0; local.get 1; i32.ge_s; br_if 2; end; local.get 2; i32.const 1; i32.add; local.set 2; br 0; end; end; local.get 2",
		"nested":      "local.get 0; i32.const 3; i32.lt_s; if; local.get 1; call 0; if; local.get 0; i32.const 2; i32.shl; i32.const 65536; i32.add; i32.load; i32.const 2; i32.eq; if; i32.const 1; return; end; end; end; i32.const 0",
		"orCall":      "local.get 0; i32.const 3; i32.lt_s; if i32; i32.const 1; else; local.get 1; call 0; end; if; i32.const 1; return; end; i32.const 0",
		"valueCall":   "local.get 0; i32.const 3; i32.lt_s; if i32; local.get 1; call 0; i32.eqz; i32.eqz; else; i32.const 0; end",
		"withElse":    "local.get 0; i32.const 3; i32.lt_s; if i32; local.get 1; call 0; else; i32.const 0; end; if; i32.const 1; return; else; i32.const 2; return; end; unreachable",
	} {
		if found[name] != wanted {
			test.Errorf("%s:\n  found  %s\n  wanted %s", name, found[name], wanted)
		}
	}
	const imports = `{ env: { note: (value) => { globalThis.noted.push(value); return value % 3; } } }`
	runProgramWith(test, logicalShapes, Options{}, "(globalThis.noted = [], "+imports+")", `
const table = [1, 2, 3, 4];
let wantedNotes = [];
const note = (value) => { wantedNotes.push(value); return value % 3; };
const reference = {
  flatAnd: (a, b) => (a < 3 && b > 4) ? 1 : 0,
  flatOr: (a, b) => (a < 3 || b > 4) ? 1 : 0,
  flatValue: (a, b) => (a < 3 && b !== 0) ? 1 : 0,
  flatTruth: (a, b) => (a && b) ? 1 : 0,
  flatOrValue: (a, b) => (a || b) ? 1 : 0,
  nested: (a, b) => (a < 3 && note(b) !== 0 && table[a] === 2) ? 1 : 0,
  withElse: (a, b) => (a < 3 && note(b) !== 0) ? 1 : 2,
  orCall: (a, b) => (a < 3 || note(b) !== 0) ? 1 : 0,
  valueCall: (a, b) => (a < 3 && note(b) !== 0) ? 1 : 0,
  loopAnd: (a, b) => { let i = 0; while (i < a && table[i] !== b) i++; return i; },
  loopOr: (a, b) => { let i = 0; while (i < a || note(i) < b) i++; return i; },
  loopMixed: (a, b) => { let i = 0; while (i < 10 && (table[i & 3] !== b || note(i) !== 0) && !(i === a)) i++; return i; },
  jumps: (a, b) => {
    let i = 0, total = 0;
    while (true) {
      i++;
      if (i > a) break;
      if (i === b) continue;
      if (i > 5 && note(i) === 0) break;
      if (i === 3 || note(i) === 1) continue;
      total += i;
    }
    return total;
  },
};
const values = [0, 1, 2, 3, 4, 5, 7, 12, 65536, -1];
for (const name of Object.keys(reference)) {
  for (const a of values) {
    for (const b of values) {
      const isBounded = !(name === 'loopOr' && b > 2) && !(name === 'loopAnd' && a > 4) && !(name.startsWith('loop') && a > 100) && !(name === 'jumps' && a > 100);
      if (!isBounded || (name === 'nested' && (a < 0 || a > 3))) continue;
      globalThis.noted.length = 0;
      wantedNotes = [];
      assert.strictEqual(exports[name](a, b), reference[name](a, b), name + '(' + a + ', ' + b + ')');
      assert.deepStrictEqual(globalThis.noted, wantedNotes, 'the calls of ' + name + '(' + a + ', ' + b + ')');
    }
  }
}
let wantedCount = 0;
for (const a of [0, 3, 6, 7, 9, 0, 12]) {
  globalThis.noted.length = 0;
  exports.early(a);
  if (a !== 0) { wantedCount += a; if (!(a > 5 && a % 3 !== 0)) wantedCount += 1; }
  assert.deepStrictEqual(globalThis.noted, a > 5 ? [a] : []);
  assert.strictEqual(exports.count(), wantedCount);
}
`)
}

// The small helpers of value structures become straight-line code at every call, whatever
// that costs in bytes; a constant in a loop keeps its plain form.
func TestSmallBodiesAreAlwaysInlined(test *testing.T) {
	const source = `
struct V { f32 x; f32 y; f32 z; }
V load(f32* p) { return V.make(p[0], p[1], p[2]); }
V add(V a, V b) { return V.make(a.x + b.x, a.y + b.y, a.z + b.z); }
f32 dot(V a, V b) { return a.x * b.x + a.y * b.y + a.z * b.z; }
V cross(V a, V b) { return V.make(a.y * b.z - a.z * b.y, a.z * b.x - a.x * b.z, a.x * b.y - a.y * b.x); }
f32[12] data = { 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0, 11.0, 13.0 };
export f32 run() {
    V a = load(&data[0]);
    V b = load(&data[3]);
    V c = load(&data[6]);
    V d = load(&data[9]);
    return dot(cross(add(a, b), c), d) + dot(cross(a, c), add(b, d)) + dot(a, b);
}
export f64 inLoop(u32 count) {
    f64 total = 2.0;
    u32 index = 0;
    while (index < count) { total = total * 0.5 + 3.0; index += 1; }
    return total + 1.0;
}
`
	found := listingsOf(test, source, Options{InlineLimit: defaultInlineLimit})
	if len(found) != 2 || strings.Contains(found["run"], "call") || strings.Contains(found["run"], "block") {
		test.Fatalf("the helpers are not straight-line code: %v", found)
	}
	wanted := "i32.const 2; f64.convert_i32_s; local.set 1; loop; local.get 2; local.get 0; i32.lt_u; if; local.get 1; f64.const 0.5; f64.mul; f64.const 3; f64.add; local.set 1; local.get 2; i32.const 1; i32.add; local.set 2; br 1; end; end; local.get 1; i32.const 1; f64.convert_i32_s; f64.add"
	if found["inLoop"] != wanted {
		test.Errorf("inLoop:\n  found  %s\n  wanted %s", found["inLoop"], wanted)
	}
	runProgram(test, source, `
const f = Math.fround;
const add = (a, b) => a.map((value, index) => f(value + b[index]));
const dot = (a, b) => f(f(f(a[0] * b[0]) + f(a[1] * b[1])) + f(a[2] * b[2]));
const cross = (a, b) => [f(f(a[1] * b[2]) - f(a[2] * b[1])), f(f(a[2] * b[0]) - f(a[0] * b[2])), f(f(a[0] * b[1]) - f(a[1] * b[0]))];
const a = [1, 2, 3], b = [4, 5, 6], c = [7, 8, 9], d = [10, 11, 13];
assert.strictEqual(exports.run(), f(f(dot(cross(add(a, b), c), d) + dot(cross(a, c), add(b, d))) + dot(a, b)));
assert.strictEqual(exports.inLoop(3), ((2 * 0.5 + 3) * 0.5 + 3) * 0.5 + 3 + 1);
`)
}

func TestShrinkRepeatedVectorBits(t *testing.T) {
	const source = `
export f32 zero() { return f32x4.splat(-0.0)[3]; }
export i32 payload() { return i32x4.splat(0x7fc12345)[2]; }
export i32 pair() { return i32x4.make(5, -3, 5, -3)[3]; }
export i32 mixed() { return i32x4.make(5, -3, 5, -4)[3]; }
export i32 repeated(i32 n) {
    i32 sum = 0;
    while (n > 0) { sum += i32x4.splat(3)[0]; n -= 1; }
    return sum;
}
`
	options := Options{Shrink: true, MemoryPages: testMemoryPages}
	for _, mode := range []Options{options, {Shrink: true, Unoptimized: true}, {}} {
		found := listingsOf(t, source, mode)
		for name, want := range map[string]string{
			"zero":     "i32x4.splat",
			"payload":  "i32x4.splat",
			"pair":     "i64x2.splat",
			"mixed":    "v128.const",
			"repeated": "i32x4.splat",
		} {
			if mode.Unoptimized || !mode.Shrink {
				want = "v128.const"
			}
			if !strings.Contains(found[name], want) {
				t.Errorf("%s: expected %s, got %s", name, want, found[name])
			}
		}
	}
	runProgramWith(t, source, options, "", `
assert.ok(Object.is(exports.zero(), -0));
assert.strictEqual(exports.payload(), 0x7fc12345);
assert.strictEqual(exports.pair(), -3);
assert.strictEqual(exports.mixed(), -4);
assert.strictEqual(exports.repeated(7), 21);
`)
}

// Only bounded pointers permit a constant addend to become a memory offset.
func TestVectorAccessFoldsConstantOffsets(test *testing.T) {
	const source = `
f32[16] data = { 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0, 11.0, 12.0, 13.0, 14.0, 15.0, 16.0 };
f32x4 load(f32* p) { return f32x4.load(p + 4); }
export f32 bounded(u32 p) { return f32x4.load(cast(f32*, p & 255) + 4)[0]; }
f32x4 loadPlain(f32* p, u32 index) { return f32x4.load(p + index); }
f32x4 loadBefore(f32* p) { return f32x4.load(p - 1); }
f32x4 splat(f32* p) { return f32x4.load_splat(p + 3); }
void store(f32* p, f32x4 value) { f32x4.store(p + 2, value); }
f32x4 lane(f32* p, f32x4 value) { return f32x4.load_lane(p + 5, value, 1); }
export f32 run() {
    f32* p = &data[0];
    store(p, load(p) + splat(p));
    f32x4 sum = f32x4.load(p + 2) + lane(p, loadPlain(p, 8)) + loadBefore(p + 13);
    return sum[0] + sum[1] * 10.0 + sum[2] * 100.0 + sum[3] * 1000.0;
}
`
	found := listingsOf(test, source, Options{})
	for name, wanted := range map[string]string{
		"load":       "local.get 0; i32.const 16; i32.add; v128.load",
		"bounded":    "local.get 0; i32.const 255; i32.and; v128.load offset=16",
		"loadPlain":  "local.get 0; local.get 1; i32.const 2; i32.shl; i32.add; v128.load",
		"loadBefore": "local.get 0; i32.const 4; i32.sub; v128.load",
		"splat":      "local.get 0; i32.const 12; i32.add; v128.load32_splat",
		"store":      "local.get 0; i32.const 8; i32.add; local.get 1; v128.store",
		"lane":       "local.get 0; i32.const 20; i32.add; local.get 1; v128.load32_lane",
	} {
		if !strings.HasPrefix(found[name], wanted) {
			test.Errorf("%s:\n  found  %s\n  wanted %s", name, found[name], wanted)
		}
	}
	runProgram(test, source, `
const data = Array.from({ length: 16 }, (unused, index) => index + 1);
const load = (at) => data.slice(at, at + 4);
const added = load(4).map((value) => value + data[3]);
added.forEach((value, index) => { data[2 + index] = value; });
const laned = load(8); laned[1] = data[5];
const sum = load(2).map((value, index) => value + laned[index] + data[12 + index]);
assert.strictEqual(exports.run(), Math.fround(sum[0] + sum[1] * 10 + sum[2] * 100 + sum[3] * 1000));
`)
}

// Long runs of zeros in the static data are not written into the module.
func TestZeroRunsAreLeftOutOfTheData(test *testing.T) {
	const source = `
u32[4] head = { 1, 2, 3, 4 };
u8[100000] large;
u32[4] middle = { 5, 0, 0, 6 };
u8[9] small;
u32[4] tail = { 7, 8, 9, 10 };
export u32 run(u32 index) {
    large[index] = large[index] + 1;
    small[index % 9] = small[index % 9] + 1;
    return head[index & 3] + middle[index & 3] * 100 + tail[index & 3] * 10000 + large[index] + small[index % 9];
}
`
	module := compileModule(test, source, Options{MemoryPages: 4})
	if len(module.Data) < 2 {
		test.Fatalf("%d data segments", len(module.Data))
	}
	if size := len(wasm.Encode(module, wasm.EncodeOptions{}, nil)); size > 300 {
		test.Fatalf("the module has %d bytes", size)
	}
	plain := compileModule(test, source, Options{MemoryPages: 4, Unoptimized: true})
	if len(plain.Data) != 1 {
		test.Fatalf("%d data segments without the optimizations", len(plain.Data))
	}
	runProgramWith(test, source, Options{MemoryPages: 4}, "", `
const large = new Map(), small = new Array(9).fill(0);
for (const index of [0, 1, 2, 3, 99999, 3]) {
  large.set(index, (large.get(index) || 0) + 1);
  small[index % 9] += 1;
  const wanted = [1, 2, 3, 4][index & 3] + [5, 0, 0, 6][index & 3] * 100 + [7, 8, 9, 10][index & 3] * 10000 + large.get(index) + small[index % 9];
  assert.strictEqual(exports.run(index), wanted);
}
console.log(Array.from(new Uint8Array(exports.memory.buffer)).reduce((sum, byte, at) => (sum + byte * (at % 251 + 1)) % 1000000007, 0));
`)
}

func TestShrinkVectorLoopConstants(t *testing.T) {
	const source = `export void put(f32x4* dst,u32 n) {
  u32 i=0;
  while(i<n){dst[i]=f32x4.make(-0.0,1.0,-0.0,1.0); i+=1;}
}`
	opts := Options{MemoryPages: testMemoryPages, Shrink: true}
	if !strings.Contains(listingsOf(t, source, opts)["put"], "v128.const") {
		t.Fatal("expected a single wide literal in the loop")
	}
	runProgramWith(t, source, opts, "", `
exports.put(1024,3);
const bits=new Uint32Array(exports.memory.buffer,1024,12);
for(let i=0;i<bits.length;i++) assert.equal(bits[i],i%2 ? 0x3f800000 : 0x80000000);
`)
	opts.Shrink = false
	opts.OptimizeLoops = true
	if strings.Contains(listingsOf(t, source, opts)["put"], "i64x2.splat") {
		t.Fatal("speed build introduced a loop splat")
	}
}

func TestLoopSplatImmediateBoundary(t *testing.T) {
	for _, width := range []int{4, 8} {
		for _, n := range []int64{-65, -64, -1, 0, 1, 63, 64, 0x3d800000} {
			var literal [16]byte
			for i := 0; i < 16; i += width {
				if width == 4 {
					binary.LittleEndian.PutUint32(literal[i:], uint32(n))
				} else {
					binary.LittleEndian.PutUint64(literal[i:], uint64(n))
				}
			}
			for _, depth := range []int{1, 2} {
				for _, opts := range []Options{{Shrink: true}, {OptimizeLoops: true}, {Shrink: true, Unoptimized: true}} {
					g := generator{compilation: &compilation{options: opts}, loopDepth: depth}
					g.emitVectorConstant(literal)
					d, next, ok := wasm.Decode(g.body.Bytes(), 0)
					if !ok {
						t.Fatal("invalid literal")
					}
					if depth == 1 && opts.Shrink && !opts.Unoptimized && n >= -64 && n <= 63 {
						last, end, valid := wasm.Decode(g.body.Bytes(), next)
						// All-zero and all-one bit patterns also fit a 32-bit splat.
						short32 := width == 4 || n == 0 || n == -1
						exact := d.Opcode == wasm.OpI64Const && d.I64 == n && last.Opcode == wasm.OpI64x2Splat
						if short32 {
							exact = d.Opcode == wasm.OpI32Const && int64(d.I32) == n && last.Opcode == wasm.OpI32x4Splat
						}
						if !valid || !exact || next != 2 || end != g.body.Length() {
							t.Fatalf("width %d, %d: expected a short splat", width, n)
						}
					} else if d.Opcode != wasm.OpV128Const || d.Bytes16 != literal || next != g.body.Length() {
						t.Fatalf("width %d, %d: literal changed", width, n)
					}
				}
			}
		}
	}
}
