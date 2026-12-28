package bokki

import "testing"

func TestControlFlow(test *testing.T) {
	test.Parallel()
	runProgram(test, `
i32 calls;
i32 touch(i32 result) { calls += 1; return result; }
export i32 callCount() { i32 count = calls; calls = 0; return count; }

export i32 classify(i32 value) {
    if (value < 0) { return -1; } else if (value == 0) { return 0; } else if (value < 10) { return 1; } else { return 2; }
}
export i32 chain(i32 value) {
    i32 result = 0;
    if (value > 5) { result = 1; }
    if (value > 10) { result += 10; } else { result += 100; }
    return result;
}
export i32 both(i32 a, i32 b) { return touch(a) && touch(b); }
export i32 either(i32 a, i32 b) { return touch(a) || touch(b); }
export i32 bothBranch(i32 a, i32 b) { if (touch(a) && touch(b)) { return 7; } return 8; }
export i32 eitherBranch(i32 a, i32 b) { if (touch(a) || touch(b)) { return 7; } return 8; }
export i32 mixed(i32 a, i32 b, i32 c) { return a && b || c && !a; }
export i32 not(i32 a) { return !a; }
export i32 notNot(i32 a) { return !!a; }
export i32 notBranch(i32 a) { if (!(a > 3)) { return 1; } return 0; }
export i32 constantLeft(i32 a) { return (true && a) + (false && touch(a)) * 10 + (true || touch(a)) * 100 + (false || a) * 1000; }
export u32 sumTo(u32 limit) {
    u32 total = 0;
    u32 index = 0;
    while (index <= limit) { total += index; index += 1; }
    return total;
}
export u32 breaks(u32 limit) {
    u32 index = 0;
    while (true) {
        if (index == limit) { break; }
        index += 1;
    }
    return index;
}
export u32 continues(u32 limit) {
    u32 oddSum = 0;
    u32 index = 0;
    while (index < limit) {
        index += 1;
        if (index % 2 == 0) { continue; }
        oddSum += index;
    }
    return oddSum;
}
export u32 nested(u32 rows, u32 columns) {
    u32 count = 0;
    u32 row = 0;
    while (row < rows) {
        u32 column = 0;
        while (true) {
            if (column >= columns) { break; }
            column += 1;
            if (column == row) { continue; }
            if (row == 3) { break; }
            count += 1;
        }
        row += 1;
        if (row == 5) { break; }
    }
    return count;
}
export u32 deep(u32 limit) {
    u32 count = 0;
    u32 index = 0;
    while (index < limit) {
        { { if (index == 2) { if (true) { index += 2; continue; } } } }
        if (index > 7) { { break; } }
        count += index;
        index += 1;
    }
    return count;
}
export i32 forever(i32 start) {
    while (true) {
        start += 3;
        if (start > 100) { return start; }
    }
}
export i32 never() { while (false) { return 1; } return 2; }
export i32 fresh(i32 turns) {
    i32 total = 0;
    while (turns > 0) {
        i32 zero;
        i64 wide;
        f64 real;
        u8* pointer;
        total += zero + cast(i32, wide) + cast(i32, real) + cast(i32, cast(u32, pointer));
        zero = 5; wide = 6; real = 7.0; pointer = cast(u8*, 8);
        turns -= 1;
    }
    return total;
}
export i32 scopes(i32 value) {
    i32 result = 0;
    { i32 inner = value * 2; result += inner; }
    { i32 other = value * 3; result += other; }
    return result;
}
export i32 early(i32 value) {
    if (value == 1) { return 10; }
    while (value > 5) { if (value == 7) { return 70; } value -= 1; }
    return value;
}
export void nothing() { return; }
export void implicit() { }
export i32 trap(i32 value) { if (value == 0) { unreachable(); } return value; }
export i32 trapOnly() { unreachable(); }
export i32 trapElse(i32 value) { if (value > 0) { return 1; } else { unreachable(); } }
export u32 factorial(u32 n) { if (n <= 1) { return 1; } return n * factorial(n - 1); }
export u32 fibonacci(u32 n) { if (n < 2) { return n; } return fibonacci(n - 1) + fibonacci(n - 2); }
export i32 even(u32 n) { if (n == 0) { return 1; } return odd(n - 1); }
i32 odd(u32 n) { if (n == 0) { return 0; } return even(n - 1); }
export i32 discard() { touch(1); factorial(3); return calls; }
export i64 wideCondition(i64 value) { if (value != 0) { return 1; } if (value == 0) { return 2; } return 3; }
export i32 zeroTests(u32 a, u8* p) {
    i32 result = 0;
    if (a != 0) { result += 1; }
    if (a == 0) { result += 2; }
    if (p != null) { result += 4; }
    if (p == null) { result += 8; }
    result += (a != 0) * 16 + (a == 0) * 32;
    while (a != 0) { a -= 1; result += 64; }
    return result;
}
`, `
assert.deepStrictEqual([-5, 0, 3, 50].map(exports.classify), [-1, 0, 1, 2]);
assert.deepStrictEqual([1, 7, 20].map(exports.chain), [100, 101, 11]);
const logic = (name, a, b) => [exports[name](a, b), exports.callCount()];
assert.deepStrictEqual(logic('both', 0, 5), [0, 1]);
assert.deepStrictEqual(logic('both', 2, 0), [0, 2]);
assert.deepStrictEqual(logic('both', 2, 5), [1, 2], '&& gives 1, not its right operand');
assert.deepStrictEqual(logic('either', 3, 5), [1, 1]);
assert.deepStrictEqual(logic('either', 0, 5), [1, 2], '|| gives 1, not its right operand');
assert.deepStrictEqual(logic('either', 0, 0), [0, 2]);
assert.deepStrictEqual(logic('bothBranch', 0, 5), [8, 1]);
assert.deepStrictEqual(logic('bothBranch', 2, 5), [7, 2]);
assert.deepStrictEqual(logic('eitherBranch', 3, 0), [7, 1]);
assert.deepStrictEqual(logic('eitherBranch', 0, 0), [8, 2]);
for (const a of [0, 1, 2]) for (const b of [0, 3]) for (const c of [0, 4]) assert.strictEqual(exports.mixed(a, b, c), ((a && b) || (c && !a)) ? 1 : 0);
assert.deepStrictEqual([0, 1, 5].map(exports.not), [1, 0, 0]);
assert.deepStrictEqual([0, 1, 5].map(exports.notNot), [0, 1, 1]);
assert.deepStrictEqual([3, 4].map(exports.notBranch), [1, 0]);
assert.strictEqual(exports.constantLeft(5), 1 + 0 + 100 + 1000);
assert.strictEqual(exports.callCount(), 0, "an operand that a constant makes needless is not evaluated");
assert.strictEqual(exports.constantLeft(0), 0 + 0 + 100 + 0);
exports.callCount();
assert.strictEqual(exports.sumTo(100), 5050);
assert.strictEqual(exports.breaks(17), 17);
assert.strictEqual(exports.continues(10), 25);
assert.strictEqual(exports.nested(6, 4), 4 + 3 + 3 + 0 + 3);
assert.strictEqual(exports.deep(100), 0 + 1 + 4 + 5 + 6 + 7);
assert.strictEqual(exports.forever(0), 102);
assert.strictEqual(exports.never(), 2);
assert.strictEqual(exports.fresh(3), 0, 'a declaration without a value gives zero on every turn');
assert.strictEqual(exports.scopes(2), 10);
assert.deepStrictEqual([1, 9, 6, 3].map(exports.early), [10, 70, 5, 3]);
assert.strictEqual(exports.nothing(), undefined);
assert.strictEqual(exports.implicit(), undefined);
assert.strictEqual(exports.trap(4), 4);
assert.throws(() => exports.trap(0), WebAssembly.RuntimeError);
assert.throws(() => exports.trapOnly(), WebAssembly.RuntimeError);
assert.strictEqual(exports.trapElse(1), 1);
assert.throws(() => exports.trapElse(0), WebAssembly.RuntimeError);
assert.strictEqual(exports.factorial(10), 3628800);
assert.strictEqual(exports.fibonacci(20), 6765);
assert.deepStrictEqual([exports.even(10), exports.even(7)], [1, 0]);
assert.strictEqual(exports.discard(), 1);
assert.deepStrictEqual([5n, 0n].map(exports.wideCondition), [1n, 2n]);
assert.strictEqual(exports.zeroTests(2, 5), 1 + 4 + 16 + 128);
assert.strictEqual(exports.zeroTests(0, 0), 2 + 8 + 32);
`)
}

// The stack: frames of nested and recursive calls are separate, a return gives the frame back,
// and running out of stack traps.
func TestStackFrames(test *testing.T) {
	test.Parallel()
	source := `
u32 fill(u32* values, u32 count, u32 seed) {
    u32 index = 0;
    while (index < count) { values[index] = seed + index; index += 1; }
    return values[count - 1];
}
export u32 depth(u32 level) {
    u32[4] mine;
    fill(mine, 4, level * 10);
    if (level > 0) { depth(level - 1); }
    return mine[0] + mine[3];
}
export u32 twoArrays() {
    u8[3] small;
    u64[2] wide;
    u16[5] middle;
    small[2] = 9; wide[1] = 0x1122334455667788; middle[4] = 7;
    return small[2] + cast(u32, wide[1] >> 56) + middle[4] + cast(u32, cast(u8*, wide)) % 8 + cast(u32, cast(u8*, middle)) % 2;
}
export u32 earlyReturn(u32 choice) {
    u32[8] buffer;
    buffer[choice] = 5;
    if (choice == 1) { return buffer[1] + 1; }
    while (true) {
        if (choice == 2) { return buffer[2] + 2; }
        break;
    }
    return buffer[choice] + 3;
}
export u32 frameAddress() { u8[16] buffer; return cast(u32, cast(u8*, buffer)); }
export u32 swap(u32 a, u32 b) {
    u32* first = &a;
    u32* second = &b;
    u32 kept = *first;
    *first = *second;
    *second = kept;
    return a * 1000 + b;
}
void increment(u32* value) { *value += 1; }
export u32 out() {
    u32 result = 40;
    increment(&result);
    increment(&result);
    return result;
}
export u32 deepRecursion(u32 level) {
    u8[1024] page;
    page[0] = 1;
    if (level == 0) { return 0; }
    return deepRecursion(level - 1) + page[0];
}
export u32 huge() { u8[60000] most; most[59999] = 3; return most[59999] + most[0]; }
`
	script := `
assert.strictEqual(exports.depth(3), 30 + 33);
assert.strictEqual(exports.twoArrays(), 9 + 0x11 + 7);
assert.deepStrictEqual([1, 2, 5].map(exports.earlyReturn), [6, 7, 8]);
const first = exports.frameAddress();
exports.depth(5);
assert.strictEqual(exports.frameAddress(), first, 'every return gives its frame back');
assert.ok(first >= 16 && first < 65536, 'the stack lies below the static data');
assert.strictEqual(first, 65536 - 16 - 32, 'the first frame of 32 bytes ends at the top of the stack, 16 below the static data');
assert.strictEqual(exports.swap(3, 4), 4003);
assert.strictEqual(exports.out(), 42);
assert.strictEqual(exports.deepRecursion(50), 50);
assert.strictEqual(exports.huge(), 3);
assert.throws(() => exports.deepRecursion(70), WebAssembly.RuntimeError, 'running out of stack traps');
`
	runProgram(test, source, script)
}

func TestMemoryBuiltins(test *testing.T) {
	test.Parallel()
	output := runProgramWith(test, `
u32[4] table = { 1, 2, 3, 4 };
export u32 pages() { return memory.size(); }
export i32 grow(u32 count) { return memory.grow(count); }
export u8* heap() { return memory.heap(); }
export void copy(u8* to, u8* from, u32 count) { memory.copy(to, from, count); }
export void copyTyped(u32* to, f64* from) { memory.copy(to, from, size(f64)); }
export void fill(u8* to, u32 value, u32 count) { memory.fill(to, value, count); }
export u32 tableEnd() { return cast(u32, cast(u8*, table)) + size(u32[4]); }
export u32* allocate(u32 count) {
    u32* block = cast(u32*, memory.heap());
    block[count - 1] = 99;
    return block;
}
`, Options{}, "", memoryView+`
assert.strictEqual(exports.pages(), 2);
assert.strictEqual(exports.heap(), 65536 + 16);
assert.strictEqual(exports.tableEnd(), 65536 + 16);
assert.strictEqual(exports.grow(3), 2);
assert.strictEqual(exports.pages(), 5);
assert.strictEqual(exports.grow(70000), -1);
const base = 200000;
const bytes = () => new Uint8Array(exports.memory.buffer);
bytes().set([1, 2, 3, 4, 5, 6, 7, 8], base);
exports.copy(base + 2, base, 6);
assert.deepStrictEqual([...bytes().slice(base, base + 8)], [1, 2, 1, 2, 3, 4, 5, 6], 'overlapping copies are safe');
exports.copy(base, base + 2, 6);
assert.deepStrictEqual([...bytes().slice(base, base + 8)], [1, 2, 3, 4, 5, 6, 5, 6]);
exports.fill(base, 0x1FF, 3);
assert.deepStrictEqual([...bytes().slice(base, base + 4)], [255, 255, 255, 4], 'fill uses the low 8 bits');
view().setFloat64(base + 16, 1.5, true);
exports.copyTyped(base + 32, base + 16);
assert.strictEqual(view().getFloat64(base + 32, true), 1.5);
assert.strictEqual(exports.allocate(10), exports.heap());
assert.strictEqual(view().getUint32(exports.heap() + 36, true), 99);
console.log('done');
`)
	if output != "done" {
		test.Fatalf("the script did not finish: %q", output)
	}
}
