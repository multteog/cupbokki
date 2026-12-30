package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

var defaultInlining = Options{InlineLimit: defaultInlineLimit, MemoryPages: testMemoryPages}

func callCount(listed string) int {
	return strings.Count(listed, "call ")
}

// largeHelperBody is far more code than the inline limit allows.
const largeHelperBody = `
    u32 mixed = value;
    mixed = (mixed ^ (mixed >> 16)) * 73244475;
    mixed = (mixed ^ (mixed >> 15)) * 2146121005;
    mixed = (mixed ^ (mixed >> 13)) * 1935289751;
    mixed = (mixed ^ (mixed >> 16)) * 73244475;
    mixed = (mixed ^ (mixed >> 15)) * 2146121005;
    mixed = (mixed ^ (mixed >> 13)) * 1935289751;
    mixed = (mixed ^ (mixed >> 16)) * 73244475;
    mixed = (mixed ^ (mixed >> 15)) * 2146121005;
    return mixed ^ (mixed >> 16);
`

func TestMarkedFunctionIsInlinedAtEveryCall(test *testing.T) {
	source := `
inline u32 scramble(u32 value) {` + largeHelperBody + `}
u32 plain(u32 value) {` + largeHelperBody + `}
export u32 marked(u32 a, u32 b) { return scramble(a) + scramble(b) + scramble(a ^ b); }
export u32 unmarked(u32 a, u32 b) { return plain(a) + plain(b) + plain(a ^ b); }
`
	module := compileModule(test, source, defaultInlining)
	if names := emittedFunctions(module); names != "plain marked unmarked" {
		test.Errorf("the module has the functions %q", names)
	}
	found := listingsOf(test, source, defaultInlining)
	if callCount(found["marked"]) != 0 || callCount(found["unmarked"]) != 3 {
		test.Errorf("marked: %s\nunmarked: %s", found["marked"], found["unmarked"])
	}
	withoutInlining := listingsOf(test, source, Options{MemoryPages: testMemoryPages})
	if callCount(withoutInlining["marked"]) != 3 {
		test.Errorf("with the inline limit 0 a marked function is called: %s", withoutInlining["marked"])
	}
	runProgram(test, source, `
assert.notStrictEqual(exports.marked(1, 2), 0);
for (const [a, b] of [[0, 0], [1, 2], [0xdeadbeef, 77], [0xffffffff, 0x80000000]]) {
  assert.strictEqual(exports.marked(a, b), exports.unmarked(a, b));
}
`)
}

func TestMarkedFunctionMayContainLoops(test *testing.T) {
	source := `
u32 counter;
inline u32 sumBelow(u32 limit) {
    u32 total = 0;
    u32 index = 0;
    while (index < limit) {
        index += 1;
        if (index % 3 == 0) { continue; }
        if (index > 50) { break; }
        total += index;
    }
    return total;
}
inline i32 firstAbove(i32* values, u32 count, i32 threshold) {
    u32 index = 0;
    while (index < count) {
        if (values[index] > threshold) { return cast(i32, index); }
        index += 1;
    }
    return -1;
}
inline void countDown(u32 times) {
    while (times > 0) { counter += 1; times -= 1; }
}
inline u32 forever(u32 start) {
    while (true) { if (start % 7 == 0) { return start; } start += 1; }
}
i32[8] table = { 3, 9, 1, 14, 2, 30, 7, 5 };
export u32 sums(u32 a, u32 b) { return sumBelow(a) * 1000 + sumBelow(b); }
export i32 search(i32 threshold) { return firstAbove(&table[0], 8, threshold) * 10 + firstAbove(&table[2], 3, threshold); }
export u32 nested(u32 rounds) {
    u32 total = 0;
    u32 round = 0;
    while (round < rounds) {
        total += sumBelow(round) + forever(round + 1);
        if (firstAbove(&table[0], 8, cast(i32, round)) < 0) { break; }
        round += 1;
    }
    return total;
}
export u32 counted(u32 times) { counter = 0; countDown(times); countDown(2); return counter; }
`
	for name, listed := range listingsOf(test, source, defaultInlining) {
		if callCount(listed) != 0 {
			test.Errorf("%s still calls: %s", name, listed)
		}
	}
	if names := emittedFunctions(compileModule(test, source, defaultInlining)); names != "sums search nested counted" {
		test.Errorf("the module has the functions %q", names)
	}
	runProgram(test, source, `
function sumBelow(limit) { let total = 0; for (let index = 1; index <= limit; index++) { if (index % 3 === 0) continue; if (index > 50) break; total += index; } return total; }
const table = [3, 9, 1, 14, 2, 30, 7, 5];
function firstAbove(values, threshold) { return values.findIndex(value => value > threshold); }
function forever(start) { while (start % 7 !== 0) start++; return start; }
for (const [a, b] of [[0, 1], [10, 49], [200, 51]]) {
  assert.strictEqual(exports.sums(a, b), sumBelow(a) * 1000 + sumBelow(b));
}
for (const threshold of [-5, 2, 8, 13, 29, 30]) {
  assert.strictEqual(exports.search(threshold), firstAbove(table, threshold) * 10 + firstAbove(table.slice(2, 5), threshold));
}
for (const rounds of [0, 1, 5, 40]) {
  let total = 0;
  for (let round = 0; round < rounds; round++) {
    total += sumBelow(round) + forever(round + 1);
    if (firstAbove(table, round) < 0) break;
  }
  assert.strictEqual(exports.nested(rounds) >>> 0, total >>> 0);
}
assert.strictEqual(exports.counted(5), 7);
`)
}

func TestMarkedFunctionsAcrossModulesAndExports(test *testing.T) {
	library := `
export inline u32 twice(u32 value) { u32 index = 0; while (index < 1) { value += value; index += 1; } return value; }
`
	source := `
import helper "helper.bokki";
export inline u32 own(u32 value) { return helper.twice(value) + 1; }
export u32 both(u32 value) { return own(value) + helper.twice(value); }
`
	options := defaultInlining
	options.Path = "main.bokki"
	options.ReadFile = func(location string) ([]byte, bool) {
		return []byte(library), strings.HasSuffix(location, "helper.bokki")
	}
	module := compileModule(test, source, options)
	if names := emittedFunctions(module); names != "own both" {
		test.Errorf("the module has the functions %q", names)
	}
	runProgramWith(test, source, options, "", `
assert.strictEqual(exports.own(5), 11);
assert.strictEqual(exports.both(5), 21);
`)
}

func TestMarkedFunctionErrors(test *testing.T) {
	cases := []struct {
		source  string
		code    string
		message string
	}{
		{"inline u32 again(u32 x) { if (x == 0) { return 0; } return again(x - 1); }\nexport u32 f(u32 x) { return again(x); }", CodeInlineImpossible, "the function 'again' is marked inline, but it calls itself, directly or through other functions"},
		{"inline u32 ping(u32 x) { return pong(x); }\nu32 pong(u32 x) { if (x == 0) { return 0; } return ping(x - 1); }\nexport u32 f(u32 x) { return ping(x); }", CodeInlineImpossible, "the function 'ping' is marked inline, but it calls itself, directly or through other functions"},
		{"inline u32 framed(u32 x) { u32[4] buffer; buffer[x & 3] = x; return buffer[0]; }\nexport u32 f(u32 x) { return framed(x); }", CodeInlineImpossible, "the function 'framed' is marked inline, but it needs stack memory: it declares an array or a structure with an array, or takes the address of a variable"},
		{"inline u32 addressed(u32 x) { u32* p = &x; return *p; }\nexport u32 f(u32 x) { return addressed(x); }", CodeInlineImpossible, "the function 'addressed' is marked inline, but it needs stack memory: it declares an array or a structure with an array, or takes the address of a variable"},
		{"inline u32 counter;\nexport u32 f() { return counter; }", CodeInlineMisplaced, "'inline' marks a function, but this declares a variable"},
		{"inline const u32 LIMIT = 3;\nexport u32 f() { return LIMIT; }", CodeInlineMisplaced, "'inline' marks a function, but 'const' follows"},
		{"inline struct Pair { u32 a; u32 b; }\nexport u32 f() { return 1; }", CodeInlineMisplaced, "'inline' marks a function, but 'struct' follows"},
		{"inline export u32 f() { return 1; }", CodeInlineMisplaced, "'inline' marks a function, but 'export' follows"},
		{"inline function u32 Unary(u32 x);\nexport u32 f() { return 1; }", CodeInlineMisplaced, "'inline' marks a function, but 'function' follows"},
	}
	for _, item := range cases {
		_, found := Compile([]byte(item.source), Options{InlineLimit: defaultInlineLimit})
		if len(found) == 0 || found[0].Code != item.code || found[0].Message != item.message {
			test.Errorf("%s\nfound %s\nwanted %s: %s", item.source, describeDiagnostics(found), item.code, item.message)
		}
	}
}

// inline is a name like any other wherever it does not stand in front of a function.
func TestInlineStaysAnOrdinaryName(test *testing.T) {
	source := `
struct inline { u32 count; }
inline shared;
inline make(u32 count) { return inline.make(count); }
inline* address() { return &shared; }
u32 inline2(u32 value) { return value + 1; }
export u32 run(u32 count) {
    inline local = make(count);
    shared.count = local.count + 1;
    u32 inlined = address().count;
    return inline2(inlined);
}
`
	runProgram(test, source, `assert.strictEqual(exports.run(5), 7);`)
	runProgram(test, `
struct inline { u32 count; }
inline inline twice(inline value) { return inline.make(value.count * 2); }
export u32 run(u32 count) { return twice(inline.make(count)).count; }
`, `assert.strictEqual(exports.run(5), 10);`)
}

func TestCallsInLoopsAreInlinedForSpeed(test *testing.T) {
	// The helper is too large to be inlined at three calls by the rule of the smaller module,
	// and small enough for the inline limit.
	source := `
u32 mix(u32 value, u32 salt) {
    value = (value ^ salt) * 73244475;
    value = (value ^ (value >> 15)) * 2146121005;
    value = (value ^ (value >> 13)) + salt * 31;
    return value ^ (value >> 16);
}
u32 outer(u32 value) { return mix(value, 9) + 1; }
export u32 cold(u32 a) { return mix(a, 1) + mix(a, 2) + mix(a, 3); }
export u32 hot(u32 count) {
    u32 total = 0;
    u32 index = 0;
    while (index < count) { total += mix(index, total); index += 1; }
    return total;
}
export u32 hotCondition(u32 count) {
    u32 total = 0;
    while (mix(total, 5) % 16 != 0 && total < count) { total += 1; }
    return total;
}
export u32 hotThroughHelper(u32 count) {
    u32 total = outer(count);
    u32 index = 0;
    while (index < count) { total += outer(index); index += 1; }
    return total;
}
`
	found := listingsOf(test, source, defaultInlining)
	if callCount(found["cold"]) != 3 {
		test.Errorf("cold: %s", found["cold"])
	}
	for _, name := range []string{"hot", "hotCondition"} {
		if callCount(found[name]) != 0 {
			test.Errorf("%s still calls inside its loop: %s", name, found[name])
		}
	}
	if callCount(found["hotThroughHelper"]) != 1 {
		test.Errorf("hotThroughHelper keeps the one call outside its loop: %s", found["hotThroughHelper"])
	}
	if _, isEmitted := found["mix"]; !isEmitted {
		test.Errorf("mix is still called by cold and has to stay")
	}
	runProgram(test, source, `
function mix(value, salt) {
  value = Math.imul(value ^ salt, 73244475) >>> 0;
  value = Math.imul(value ^ (value >>> 15), 2146121005) >>> 0;
  value = ((value ^ (value >>> 13)) + Math.imul(salt, 31)) >>> 0;
  return (value ^ (value >>> 16)) >>> 0;
}
const outer = value => (mix(value, 9) + 1) >>> 0;
assert.strictEqual(exports.cold(77) >>> 0, (mix(77, 1) + mix(77, 2) + mix(77, 3)) >>> 0);
for (const count of [0, 1, 9, 100]) {
  let total = 0;
  for (let index = 0; index < count; index++) total = (total + mix(index, total)) >>> 0;
  assert.strictEqual(exports.hot(count) >>> 0, total);
  let searched = 0;
  while (mix(searched, 5) % 16 !== 0 && searched < count) searched++;
  assert.strictEqual(exports.hotCondition(count), searched);
  let helped = outer(count);
  for (let index = 0; index < count; index++) helped = (helped + outer(index)) >>> 0;
  assert.strictEqual(exports.hotThroughHelper(count) >>> 0, helped);
}
`)
}

// A function whose every call stands in a loop leaves the module, although the rule of the
// smaller module alone would have kept it.
func TestFunctionCalledOnlyInLoopsLeavesTheModule(test *testing.T) {
	source := `
u32 mix(u32 value, u32 salt) {
    value = (value ^ salt) * 73244475;
    value = (value ^ (value >> 15)) * 2146121005;
    value = (value ^ (value >> 13)) + salt * 31;
    return value ^ (value >> 16);
}
export u32 first(u32 count) { u32 total = 0; while (count > 0) { total += mix(count, 1) + mix(total, 2); count -= 1; } return total; }
export u32 second(u32 count) { u32 total = 0; while (count > 0) { total ^= mix(count, 3); count -= 1; } return total; }
`
	if names := emittedFunctions(compileModule(test, source, defaultInlining)); names != "first second" {
		test.Errorf("the module has the functions %q", names)
	}
	runProgram(test, source, `
assert.strictEqual(exports.first(0), 0);
assert.strictEqual(exports.second(1) !== 0, true);
`)
}

func TestVectorConstantsCountTowardDuplicationBudget(test *testing.T) {
	source := `
f32x4 mixLanes(f32x4 value) {
    f32x4 scaled = value * f32x4.make(0.5, 0.25, 0.125, 2.0) + f32x4.make(1.0, 2.0, 3.0, 4.0);
    f32x4 turned = f32x4.shuffle(scaled, scaled, 3, 2, 1, 0) * f32x4.make(3.0, 5.0, 7.0, 9.0);
    return f32x4.max(turned, f32x4.splat(1.5)) - f32x4.make(0.5, 0.5, 1.5, 2.5);
}
export f32 once(f32 a) { return mixLanes(f32x4.splat(a))[0]; }
export f32 twice(f32 a) { return mixLanes(mixLanes(f32x4.splat(a)))[1]; }
export f32 thrice(f32 a) { return mixLanes(f32x4.make(a, 1.0, 2.0, 3.0))[2] + mixLanes(f32x4.splat(a))[3]; }
`
	found := listingsOf(test, source, defaultInlining)
	if _, emitted := found["mixLanes"]; !emitted || callCount(found["once"]) != 1 ||
		callCount(found["twice"]) != 2 || callCount(found["thrice"]) != 2 {
		test.Errorf("expected one shared body and five calls: %v", found)
	}
	// The discounted instruction cost still admits a single use. Only
	// duplication pays for each sixteen-byte immediate at its actual size.
	once, _, _ := strings.Cut(source, "export f32 twice")
	if one := listingsOf(test, once, defaultInlining); callCount(one["once"]) != 0 {
		test.Errorf("single call should inline: %v", one)
	}
	runProgram(test, source, `
const f = Math.fround;
function mixLanes(v) {
  const k1 = [0.5, 0.25, 0.125, 2], k2 = [1, 2, 3, 4], k3 = [3, 5, 7, 9], k4 = [0.5, 0.5, 1.5, 2.5];
  const scaled = v.map((x, i) => f(f(x * k1[i]) + k2[i]));
  const turned = [3, 2, 1, 0].map((from, i) => f(scaled[from] * k3[i]));
  return turned.map((x, i) => f(Math.max(x, 1.5) - k4[i]));
}
for (const a of [0, 1, -3.5, 100.25]) {
  assert.strictEqual(exports.once(a), mixLanes([a, a, a, a])[0]);
  assert.strictEqual(exports.twice(a), mixLanes(mixLanes([a, a, a, a]))[1]);
  assert.strictEqual(exports.thrice(a), f(mixLanes([a, 1, 2, 3])[2] + mixLanes([a, a, a, a])[3]));
}
`)
}

func TestInlineCostCountsWideImmediatesAsShortInstructions(test *testing.T) {
	var body wasm.Body
	body.OpIndex(wasm.OpLocalGet, 0)
	body.OpBytes16(wasm.OpV128Const, [16]byte{1})
	body.Op(wasm.OpF32x4Add)
	body.OpIndex(wasm.OpLocalGet, 0)
	body.OpBytes16(wasm.OpI8x16Shuffle, [16]byte{})
	code := body.Bytes()
	wanted := len(code) - 2*(18-wideImmediateCost)
	if _, found := finishBody(code, false, foldShifts); found != wanted {
		test.Errorf("the cost is %d, wanted %d for %d bytes", found, wanted, len(code))
	}
}

func TestFinishBodyUsesFinalSizeAndInstructionBoundaries(t *testing.T) {
	// Local opcodes in the immediate must never be interpreted as instructions.
	data := [16]byte{byte(wasm.OpLocalSet), 1, byte(wasm.OpLocalGet), 1}
	body := func(fused bool) []byte {
		var b wasm.Body
		for _, id := range []uint32{0, 127, 128, 16384} {
			b.OpBytes16(wasm.OpV128Const, data)
			if fused {
				b.OpIndex(wasm.OpLocalTee, id)
			} else {
				b.OpIndex(wasm.OpLocalSet, id)
				b.OpIndex(wasm.OpLocalGet, id)
			}
			b.OpIndex(wasm.OpLocalSet, id)
			b.OpIndex(wasm.OpLocalGet, id+1)
			b.OpIndex(wasm.OpLocalSet, id)
			b.Op(wasm.OpNop)
			b.OpIndex(wasm.OpLocalGet, id)
			b.Op(wasm.OpDrop)
		}
		return b.Bytes()
	}
	for _, optimize := range []bool{false, true} {
		want := body(optimize)
		got, cost := finishBody(body(false), optimize, foldShifts)
		if !bytes.Equal(got, want) || cost != len(want)-4*(18-wideImmediateCost) {
			t.Fatalf("optimize=%t: cost=%d, body=%x, want %x", optimize, cost, got, want)
		}
	}
}

func TestMarkedAndLoopInliningIsDeterministic(test *testing.T) {
	source := `
inline u32 scramble(u32 value) {` + largeHelperBody + `}
u32 mix(u32 value, u32 salt) {
    value = (value ^ salt) * 73244475;
    value = (value ^ (value >> 15)) * 2146121005;
    value = (value ^ (value >> 13)) + salt * 31;
    return value ^ (value >> 16);
}
export u32 a(u32 x) { return mix(x, 1) + mix(x, 2) + scramble(x); }
export u32 b(u32 x) { u32 t = 0; while (x > 0) { t += mix(x, t) + scramble(t); x -= 1; } return t; }
export u32 c(u32 x) { return scramble(mix(x, 3)); }
`
	var first []byte
	for _, pool := range testPools() {
		options := defaultInlining
		options.Pool = pool
		encoded := compileBytes(test, source, options)
		if first == nil {
			first = encoded
		}
		if !bytes.Equal(first, encoded) {
			test.Errorf("the module depends on the number of workers")
		}
	}
}
