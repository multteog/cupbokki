package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

// stackScript gives the scripts of this file a fresh instance for every call that may trap,
// because a trap leaves the frames of the calls it ended on the stack, and a check that a call
// ends with the trap of unreachable and with nothing else.
const stackScript = `
const fresh = () => new WebAssembly.Instance(compiled, {}).exports;
const overflows = (call, message) => assert.throws(call, (error) => {
    assert.ok(error instanceof WebAssembly.RuntimeError, message + ': ' + error);
    assert.match(error.message, /unreachable/, message);
    return true;
});
`

// stackTopOf repeats the rule of the memory layout: the top of the stack is the stack size
// rounded up to a multiple of 16, lowered by 16 when that is a multiple of 32.
func stackTopOf(stackSize uint32) uint32 {
	top := (stackSize + 15) / 16 * 16
	if top%32 != 16 {
		top -= 16
	}
	return top
}

// A function with a frame checks that the frame fits before it takes it. Recursion traps with
// unreachable at exactly the depth at which the next frame would reach below address 16, for
// small, odd, default and the largest stack sizes, with inlining off and on.
func TestStackOverflowTrapsAtTheExactDepth(test *testing.T) {
	test.Parallel()
	for _, layout := range []struct {
		stackSize     uint32
		arrayBytes    uint32
		wantedLowest  uint32
		wantedFitting uint32
	}{
		{stackSize: 64, arrayBytes: 32, wantedLowest: 16, wantedFitting: 1},
		{stackSize: 96, arrayBytes: 32, wantedLowest: 16, wantedFitting: 2},
		{stackSize: 96, arrayBytes: 40, wantedLowest: 16, wantedFitting: 1},
		{stackSize: 112, arrayBytes: 32, wantedLowest: 16, wantedFitting: 3},
		{stackSize: 1000, arrayBytes: 40, wantedLowest: 48, wantedFitting: 15},
		{stackSize: 4096, arrayBytes: 32, wantedLowest: 16, wantedFitting: 127},
		{stackSize: 0, arrayBytes: 32, wantedLowest: 16, wantedFitting: 2047},
		{stackSize: 0, arrayBytes: 1000, wantedLowest: 1008, wantedFitting: 63},
		{stackSize: 0, arrayBytes: 65504, wantedLowest: 16, wantedFitting: 1},
		{stackSize: 1 << 20, arrayBytes: 4096, wantedLowest: 4080, wantedFitting: 255},
		{stackSize: 1 << 30, arrayBytes: 1 << 20, wantedLowest: (1 << 20) - 16, wantedFitting: 1023},
		{stackSize: 1 << 30, arrayBytes: (1 << 30) - 32, wantedLowest: 16, wantedFitting: 1},
	} {
		stackSize := layout.stackSize
		if stackSize == 0 {
			stackSize = defaultStackSize
		}
		frameBytes := alignUp(layout.arrayBytes, frameAlignment)
		fitting := (stackTopOf(stackSize) - guardSize) / frameBytes
		lowest := stackTopOf(stackSize) - fitting*frameBytes
		if fitting != layout.wantedFitting || lowest != layout.wantedLowest {
			test.Fatalf("stack size %d, array of %d bytes: %d frames fit and the lowest is at %d", layout.stackSize, layout.arrayBytes, fitting, lowest)
		}
		arrayBytes := unsignedText(uint64(layout.arrayBytes))
		source := `
u32 lastIndex(u32 count) { return count - 1; }
export u32 deep(u32 level) {
    u8[` + arrayBytes + `] buffer;
    buffer[0] = 1;
    buffer[lastIndex(` + arrayBytes + `)] = 2;
    if (level == 0) { return cast(u32, cast(u8*, buffer)); }
    return deep(level - 1);
}
`
		script := stackScript + `
const fitting = ` + unsignedText(uint64(fitting)) + `, lowest = ` + unsignedText(uint64(lowest)) + `;
const full = fresh();
assert.strictEqual(full.deep(fitting - 1), lowest, 'the deepest frame that fits');
assert.strictEqual(full.deep(fitting - 1), lowest, 'every return gave its frame back');
overflows(() => fresh().deep(fitting), 'one frame more than fits');
overflows(() => fresh().deep(fitting + 1), 'two frames more than fit');
const kept = fresh();
overflows(() => kept.deep(fitting), 'one frame more than fits');
overflows(() => kept.deep(0), 'the frames of the trapped calls are not given back');
`
		runProgramWith(test, source, Options{StackSize: layout.stackSize}, "", script)
	}
}

// A frame that is larger than the whole stack traps in the first call. The compiler reports
// such a frame of local variables itself (B0503), so the frame here holds a parameter.
func TestFrameLargerThanTheStackTrapsInTheFirstCall(test *testing.T) {
	test.Parallel()
	source := `
export u32 first(u32 a) {
    u32* pointer = &a;
    *pointer += 1;
    return a;
}
`
	runProgramWith(test, source, Options{StackSize: 32}, "", stackScript+`
overflows(() => exports.first(1), 'a stack of no bytes holds no frame');
overflows(() => exports.first(1), 'the second call traps as well');
assert.deepStrictEqual([...new Uint8Array(exports.memory.buffer, 0, 64)], new Array(64).fill(0));
`)
	runProgramWith(test, source, Options{StackSize: 64}, "", `
assert.strictEqual(exports.first(1), 2);
assert.strictEqual(exports.first(7), 8);
`)
}

// Before the check, a frame that did not fit put the stack pointer just below 4 GiB. A load or
// a store in the frame trapped there, but an address that is computed by an addition came out in
// low memory again: a local array that lies behind the wrap was set to zero over the guard and
// the frames of the callers, and a callee that wrote through the address of that array changed
// the static data, all without a trap. Now the call that has no room ends with unreachable
// before it writes anything, and the memory is as it was.
func TestStackOverflowNeverWritesIntoLowMemory(test *testing.T) {
	test.Parallel()
	source := `
u32[4] canary = { 0x11111111, 0x22222222, 0x33333333, 0x44444444 };
void storeAt(u8* target, u32 index) { target[index] = 0xAA; }
void fillAt(u8* target, u32 count) { memory.fill(target, 0xAA, count); }
void storeWord(u32* target) { *target = 0xDEADBEEF; }
export u32 passArray(u32 level, u32 reach) {
    if (level > 1000) { u8[32704] unused; unused[0] = 1; }
    u8[32] behind;
    if (level > 0) { return passArray(level - 1, reach); }
    storeAt(behind, reach);
    return canary[0];
}
export u32 fillArray(u32 level, u32 reach) {
    if (level > 1000) { u8[32704] unused; unused[0] = 1; }
    u8[32] behind;
    if (level > 0) { return fillArray(level - 1, reach); }
    memory.fill(behind, 0xAA, 32);
    fillAt(behind, reach);
    return canary[0];
}
export u32 decayed(u32 level, u32 reach) {
    if (level > 1000) { u8[32704] unused; unused[0] = 1; }
    u32[8] behind;
    if (level > 0) { return decayed(level - 1, reach); }
    u32* words = behind;
    storeWord(words + reach / 4);
    return canary[0];
}
export u32 addressOfLocal(u32 level, u32 reach) {
    if (level > 1000) { u8[32704] unused; unused[0] = 1; }
    u8[24] behind;
    u32 value = 5;
    u32* pointer = &value;
    if (level > 0) { return addressOfLocal(level - 1, reach); }
    storeWord(pointer + reach / 4);
    return canary[0] + behind[0];
}
export u32 addressOfParameter(u32 level, u32 reach) {
    if (level > 1000) { u8[32704] unused; unused[0] = 1; }
    u8[24] behind;
    u32* pointer = &level;
    if (*pointer > 0) { return addressOfParameter(level - 1, reach); }
    storeWord(pointer + reach / 4);
    return canary[0] + behind[0];
}
export u32 canaryAddress() { return cast(u32, cast(u8*, canary)); }
`
	script := stackScript + `
const marked = (exports) => {
    const memory = new Uint8Array(exports.memory.buffer);
    memory.fill(0x55, 16, 48);
    return exports;
};
const untouched = (exports, message) => {
    const memory = new Uint8Array(exports.memory.buffer);
    assert.deepStrictEqual([...memory.subarray(0, 16)], new Array(16).fill(0), message + ': the guard');
    assert.deepStrictEqual([...memory.subarray(16, 48)], new Array(32).fill(0x55), message + ': the lowest 32 bytes of the stack');
    const base = exports.canaryAddress();
    assert.strictEqual(base, 65536);
    assert.deepStrictEqual([...new Uint32Array(exports.memory.buffer, base, 4)], [0x11111111, 0x22222222, 0x33333333, 0x44444444], message + ': the static data');
    assert.ok(!memory.subarray(48, 32784).includes(0xAA) && !memory.subarray(65552).includes(0xAA), message + ': 0xAA was written');
    assert.ok(!memory.subarray(48, 32784).includes(0xDE) && !memory.subarray(65552).includes(0xDE), message + ': 0xDEADBEEF was written');
};
// Every frame is 32736 bytes. Two fit a stack of 65504 bytes and leave the 32 bytes from 16 on;
// the third would begin 32688 bytes below zero, and its array 'behind' would lie at address 16.
for (const reach of [0, 4, 32, 32768, 65520, 65524, 65532, 100000, 131052, 0x7FFFFFF0, 0xFFFFFFF0]) {
    for (const name of ['passArray', 'fillArray', 'decayed', 'addressOfLocal', 'addressOfParameter']) {
        assert.strictEqual(fresh()[name](1, 0), 0x11111111, name + ' with two frames');
        const instance = marked(fresh());
        overflows(() => instance[name](2, reach), name + ' with three frames, reach ' + reach);
        untouched(instance, name + ' with three frames, reach ' + reach);
        const deeper = marked(fresh());
        overflows(() => deeper[name](9, reach), name + ' with ten frames, reach ' + reach);
        untouched(deeper, name + ' with ten frames, reach ' + reach);
    }
}
`
	runProgramWith(test, source, Options{}, "", script)
}

// The check costs nine bytes in a function with a frame and nothing anywhere else: a function
// without a frame, and a module without any frame, are as they were before the check.
func TestStackCheckIsOnlyInFunctionsWithFrames(test *testing.T) {
	test.Parallel()
	source := `
u32 total = 0;
u32 twice(u32 a) { return a + a; }
export u32 plain(u32 a, u32 b) { return a * b + 1; }
export u32 looped(u32 limit) {
    u32 sum = 0;
    u32 index = 0;
    while (index < limit) { sum += twice(index); index += 1; }
    return sum;
}
export u32 recursive(u32 level) { if (level == 0) { return 0; } return recursive(level - 1) + 1; }
export void counted() { total += 1; }
export u32 loaded(u32* values) { return values[1]; }
`
	framed := `
export u32 framed(u32 a) { u32[2] pair; pair[1] = a; return pair[1]; }
export u32 early(u32 a) { u32[2] pair; if (a == 0) { return 1; } pair[0] = a; return pair[0]; }
`
	wantedPlain := map[string]string{
		"twice":     "local.get 0; local.get 0; i32.add",
		"plain":     "local.get 0; local.get 1; i32.mul; i32.const 1; i32.add",
		"looped":    "loop; local.get 2; local.get 0; i32.lt_u; if; local.get 1; local.get 2; call 0; i32.add; local.set 1; local.get 2; i32.const 1; i32.add; local.set 2; br 1; end; end; local.get 1",
		"recursive": "local.get 0; i32.eqz; if; i32.const 0; return; end; local.get 0; i32.const 1; i32.sub; call 3; i32.const 1; i32.add",
		"counted":   "global.get 0; i32.const 1; i32.add; global.set 0",
		"loaded":    "local.get 0; i32.const 4; i32.add; i32.load",
	}
	const wantedPrologue = "global.get 1; i32.const 32; i32.sub; local.tee 1; global.get 1; i32.gt_u; if; unreachable; end; local.get 1; global.set 1; "
	wantedFramed := map[string]string{
		"framed": wantedPrologue + "local.get 1; i64.const 0; i64.store; local.get 1; local.get 0; i32.store offset=4; local.get 1; i32.load offset=4; local.get 1; i32.const 32; i32.add; global.set 1",
		"early":  wantedPrologue + "local.get 1; i64.const 0; i64.store; local.get 0; i32.eqz; if; i32.const 1; local.get 1; i32.const 32; i32.add; global.set 1; return; end; local.get 1; local.get 0; i32.store; local.get 1; i32.load; local.get 1; i32.const 32; i32.add; global.set 1",
	}
	prologueBytes := []byte{
		0x23, 0x01, // global.get 1
		0x41, 0x20, // i32.const 32
		0x6B,       // i32.sub
		0x22, 0x01, // local.tee 1
		0x23, 0x01, // global.get 1          the check begins here
		0x4B,       // i32.gt_u
		0x04, 0x40, // if
		0x00,       // unreachable
		0x0B,       // end
		0x20, 0x01, // local.get 1           the check ends here
		0x24, 0x01, // global.set 1
	}
	const checkBytes = 9
	const prologueBytesBeforeTheCheck = 9

	without := compileModule(test, source, Options{})
	if len(without.Globals) != 1 || len(without.Functions) != len(wantedPlain) {
		test.Fatalf("a module without frames has %d globals and %d functions", len(without.Globals), len(without.Functions))
	}
	with := compileModule(test, source+framed, Options{})
	if len(with.Globals) != 2 || with.Globals[1].Identifier != stackPointerName {
		test.Fatalf("a module with frames has %d globals", len(with.Globals))
	}
	for _, module := range []*wasm.Module{without, with} {
		for index := range module.Functions {
			function := &module.Functions[index]
			listed := listing(test, function.Code)
			if wanted, isPlain := wantedPlain[function.Identifier]; isPlain {
				if listed != wanted {
					test.Errorf("%s:\n  found  %s\n  wanted %s", function.Identifier, listed, wanted)
				}
				continue
			}
			if listed != wantedFramed[function.Identifier] {
				test.Errorf("%s:\n  found  %s\n  wanted %s", function.Identifier, listed, wantedFramed[function.Identifier])
			}
			if !bytes.HasPrefix(function.Code, prologueBytes) || len(prologueBytes) != prologueBytesBeforeTheCheck+checkBytes {
				test.Errorf("%s begins with % X", function.Identifier, function.Code)
			}
			if strings.Count(listed, "unreachable") != 1 || strings.Count(listed, "i32.gt_u") != 1 {
				test.Errorf("%s holds more than one check: %s", function.Identifier, listed)
			}
		}
	}
}

// The check is the same nine bytes for every frame size and every stack size: it compares the
// new stack pointer with the old one and holds no constant.
func TestStackCheckSizeDoesNotDependOnTheSizes(test *testing.T) {
	test.Parallel()
	for _, layout := range []struct {
		stackSize   uint32
		arrayBytes  string
		wantedStart string
	}{
		{0, "32", "global.get 0; i32.const 32; i32.sub; "},
		{0, "65504", "global.get 0; i32.const 65504; i32.sub; "},
		{1 << 30, "1073741792", "global.get 0; i32.const 1073741792; i32.sub; "},
	} {
		source := "export u32 framed(u32 a) { u8[" + layout.arrayBytes + "] buffer; buffer[a] = 1; return buffer[0]; }\n"
		module := compileModule(test, source, Options{StackSize: layout.stackSize})
		listed := listing(test, module.Functions[0].Code)
		wanted := layout.wantedStart + "local.tee 1; global.get 0; i32.gt_u; if; unreachable; end; local.get 1; global.set 0; "
		if !strings.HasPrefix(listed, wanted) {
			test.Errorf("stack size %d, array of %s bytes:\n  found  %s\n  wanted %s", layout.stackSize, layout.arrayBytes, listed, wanted)
		}
	}
}

// A caller with a frame checks once, whatever is inlined into it, and overflows at the same
// depth as without inlining.
func TestStackCheckInCallersOfInlinedFunctions(test *testing.T) {
	test.Parallel()
	source := `
u32 mix(u32 a, u32 b) { return a * 31 + b; }
void store(u32* target, u32 a) { *target = a; }
u32 early(u32 a) { if (a > 5) { return 5; } return a; }
export u32 deep(u32 level) {
    u32[6] values;
    u32 value = level;
    store(&value, mix(level, early(level)));
    values[early(level)] = value;
    if (level == 0) { return cast(u32, cast(u8*, values)); }
    return deep(level - 1);
}
`
	found := listingsOf(test, source, inlineOptions)
	deep := found["deep"]
	if len(found) != 1 || strings.Count(deep, "call") != 1 || strings.Count(deep, "unreachable") != 1 {
		test.Fatalf("listings: %v", found)
	}
	if !strings.HasPrefix(deep, "global.get 0; i32.const 32; i32.sub; local.tee 1; global.get 0; i32.gt_u; if; unreachable; end; local.get 1; global.set 0; ") {
		test.Fatalf("deep: %s", deep)
	}
	runProgramWith(test, source, Options{StackSize: 4096}, "", stackScript+`
assert.strictEqual(fresh().deep(126), 16, 'the stack is exactly full');
overflows(() => fresh().deep(127), 'one frame more than fits');
`)
}

// The check adds nothing that depends on the number of workers.
func TestStackCheckIsDeterministic(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	for number := 0; number < 40; number++ {
		text := unsignedText(uint64(number))
		source.WriteString("export u32 framed" + text + "(u32 a) { u32[" + unsignedText(uint64(number+1)) + "] values; values[0] = a; if (a > 0) { return framed" + text + "(a - 1); } return values[0] + plain" + text + "(a); }\n")
		source.WriteString("u32 plain" + text + "(u32 a) { return a + " + text + "; }\n")
	}
	var first []byte
	for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
		for position, pool := range testPools() {
			encoded := compileBytes(test, source.String(), Options{InlineLimit: inlineLimit, Pool: pool})
			if position == 0 {
				first = encoded
			}
			if !bytes.Equal(encoded, first) {
				test.Fatalf("inline limit %d: pool %d gives another module", inlineLimit, position)
			}
		}
	}
}
