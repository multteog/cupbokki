package bokki

import "testing"

// Value structures live in WebAssembly values: parameters and results are flattened into one
// value for each field, and locals never touch memory.
func TestValueStructures(test *testing.T) {
	test.Parallel()
	runProgram(test, `
struct Vec2 { f32 x; f32 y; }
struct Segment { Vec2 from; Vec2 to; u32 color; }
struct Mixed { i64 wide; u8 small; f64 real; i16 short; u8[] text; Vec2* pointer; }
struct Flags { u8 low; i8 high; u16 word; i16 signed; }
Vec2 origin;
Segment stored;
Vec2[2] pair;

export Vec2 make(f32 x, f32 y) { return Vec2.make(x, y); }
export Vec2 add(Vec2 a, Vec2 b) { return Vec2.make(a.x + b.x, a.y + b.y); }
export f32 cross(Vec2 a, Vec2 b) { return a.x * b.y - a.y * b.x; }
export Vec2 swap(Vec2 v) {
    Vec2 result;
    result.x = v.y;
    result.y = v.x;
    return result;
}
export Segment segment(f32 a, f32 b, f32 c, f32 d, u32 color) {
    Segment s = Segment.make(Vec2.make(a, b), make(c, d), color);
    return s;
}
export Vec2 middle(Segment s) {
    Vec2 sum = add(s.from, s.to);
    sum.x /= 2.0;
    sum.y = sum.y / 2;
    return sum;
}
export f32 fromCall(f32 x, f32 y) { return make(x, y).y + swap(make(x, y)).y * 10.0 + segment(1.0, 2.0, x, y, 7).to.x * 100.0; }
export u32 colorOf(f32 x) { return segment(x, x, x, x, 99).color; }
export Segment reversed(Segment s) {
    Segment r = s;
    r.from = s.to;
    r.to = s.from;
    r.color = ~s.color;
    return r;
}
export void store(Segment* target, Segment s) { *target = s; }
export Segment load(Segment* source) { return *source; }
export Vec2 loadTo(Segment* source) { return source.to; }
export void storeTo(Segment* target, Vec2 v) { target.to = v; }
export void copy(Segment* target, Segment* source) { *target = *source; }
export void copyPart(Segment* target, Segment* source) { target.from = source.to; }
export f32 globals(f32 x, f32 y) {
    origin = Vec2.make(x, y);
    stored.to = origin;
    stored.from = swap(origin);
    stored.color = 5;
    Segment copied = stored;
    pair[1] = copied.from;
    pair[0] = pair[1];
    return copied.from.x + copied.to.x * 10.0 + origin.y * 100.0 + pair[0].y * 1000.0;
}
export Mixed mixed(i64 wide, u32 small, f64 real, i32 short, u8* address, u32 length, Vec2* pointer) {
    return Mixed.make(wide, small, real, short, slice(address, length), pointer);
}
export f64 mixedSum(Mixed m) {
    return cast(f64, m.wide) + cast(f64, m.small) + m.real + cast(f64, m.short) + cast(f64, m.text.length) + cast(f64, cast(u32, m.text.address)) + cast(f64, cast(u32, m.pointer));
}
export void storeMixed(Mixed* target, Mixed m) { *target = m; }
export Mixed loadMixed(Mixed* source) { Mixed m = *source; return m; }
export Flags flags(u32 low, i32 high, u32 word, i32 signed) { return Flags.make(low, high, word, signed); }
export Flags setFlags(u32 low, i32 high, u32 word, i32 signed) {
    Flags f;
    f.low = low; f.high = high; f.word = word; f.signed = signed;
    f.low += 1;
    return f;
}
export f32 addressTaken(f32 x, f32 y) {
    Vec2 v = Vec2.make(x, y);
    Vec2* p = &v;
    p.x += 1.0;
    f32* q = &v.y;
    *q = *q * 2.0;
    Vec2 w = *p;
    return w.x + w.y + v.x;
}
export f32 parameterAddress(Vec2 v, f32 scale) {
    Vec2* p = &v;
    f32* s = &scale;
    p.y = *s;
    *s = 3.0;
    return v.x + v.y + scale;
}
export u32 inLoop(u32 count) {
    u32 total = 0;
    u32 index = 0;
    while (index < count) {
        Segment s;
        total += s.color;
        s.color = index + 1;
        total += s.color;
        index += 1;
    }
    return total;
}
`, memoryView+`
assert.deepStrictEqual(exports.make(1.5, 2.5), [1.5, 2.5]);
assert.deepStrictEqual(exports.add(1, 2, 10, 20), [11, 22]);
assert.strictEqual(exports.cross(1, 2, 3, 4), -2);
assert.deepStrictEqual(exports.swap(1, 2), [2, 1]);
assert.deepStrictEqual(exports.segment(1, 2, 3, 4, 5), [1, 2, 3, 4, 5]);
assert.deepStrictEqual(exports.middle(1, 2, 3, 6, 0), [2, 4]);
assert.strictEqual(exports.fromCall(3, 4), 4 + 30 + 300);
assert.strictEqual(exports.colorOf(1), 99);
assert.deepStrictEqual(exports.reversed(1, 2, 3, 4, 0), [3, 4, 1, 2, -1]);
const base = 90000;
exports.store(base, 1, 2, 3, 4, 5);
const data = view();
assert.deepStrictEqual([0, 4, 8, 12].map((offset) => data.getFloat32(base + offset, true)), [1, 2, 3, 4]);
assert.strictEqual(data.getUint32(base + 16, true), 5);
assert.deepStrictEqual(exports.load(base), [1, 2, 3, 4, 5]);
assert.deepStrictEqual(exports.loadTo(base), [3, 4]);
exports.storeTo(base, 30, 40);
assert.deepStrictEqual(exports.load(base), [1, 2, 30, 40, 5]);
exports.copy(base + 100, base);
assert.deepStrictEqual(exports.load(base + 100), [1, 2, 30, 40, 5]);
exports.copyPart(base + 100, base);
assert.deepStrictEqual(exports.load(base + 100), [30, 40, 30, 40, 5]);
assert.strictEqual(exports.globals(1, 2), 2 + 10 + 200 + 1000);
const mixed = exports.mixed(-5n, 0x1FF, 2.5, 0x18001, 1000, 20, 3000);
assert.deepStrictEqual(mixed, [-5n, 0xFF, 2.5, -32767, 1000, 20, 3000]);
assert.strictEqual(exports.mixedSum(-5n, 7, 2.5, -3, 1000, 20, 3000), -5 + 7 + 2.5 - 3 + 20 + 1000 + 3000);
exports.storeMixed(base + 200, -5n, 7, 2.5, -3, 1000, 20, 3000);
assert.strictEqual(data.getBigInt64(base + 200, true), -5n);
assert.strictEqual(data.getUint8(base + 208), 7);
assert.strictEqual(data.getFloat64(base + 216, true), 2.5);
assert.strictEqual(data.getInt16(base + 224, true), -3);
assert.strictEqual(data.getUint32(base + 228, true), 1000);
assert.strictEqual(data.getUint32(base + 232, true), 20);
assert.strictEqual(data.getUint32(base + 236, true), 3000);
assert.deepStrictEqual(exports.loadMixed(base + 200), [-5n, 7, 2.5, -3, 1000, 20, 3000]);
assert.deepStrictEqual(exports.flags(0x1FF, 0x80, 0x12345, 0x8000), [0xFF, -128, 0x2345, -32768]);
assert.deepStrictEqual(exports.setFlags(0xFF, 0x17F, 0x10001, -1), [0, 127, 1, -1]);
assert.strictEqual(exports.addressTaken(1, 2), 2 + 4 + 2);
assert.strictEqual(exports.parameterAddress(1, 2, 5), 1 + 5 + 3);
assert.strictEqual(exports.inLoop(4), 1 + 2 + 3 + 4);
`)
}

// Slices are a pointer and a length; strings are u8 slices into static data.
func TestSlicesAndStrings(test *testing.T) {
	test.Parallel()
	runProgram(test, `
const u8[] GREETING = "hello";
const u8[] SAME = "hello";
u8[] current = "안녕, wasm";
u8[] empty;
struct Entry { u8[] name; u32 value; }
struct Vec2 { f32 x; f32 y; }
Entry entry;

export u8[] greeting() { return GREETING; }
export u8[] same() { return SAME; }
export u8[] again() { return "hello"; }
export u8[] other() { return "hello!"; }
export u8[] korean() { return current; }
export u8[] none() { return empty; }
export u8[] escapes() { return "a\n\t\r\0\\\"\'\x7F\xFF\u{1F600}b"; }
export u8[] nothing() { return ""; }
export u32 lengthOf(u8[] text) { return text.length; }
export u8* addressOf(u8[] text) { return text.address; }
export u32 byteAt(u8[] text, u32 index) { return text[index]; }
export u32 literalByte(u32 index) { return "abcdef"[index] + "abcdef"[1] + GREETING[4] + GREETING.length; }
export u8[] part(u8[] text, u32 start, u32 count) { return slice(text.address + start, count); }
export u32 sum(u32[] values) {
    u32 total = 0;
    u32 index = 0;
    while (index < values.length) { total += values[index]; index += 1; }
    return total;
}
export u32 sumOf(u32* values, u32 count) { return sum(slice(values, count)); }
export void fill(u16[] values, u32 value) {
    u32 index = 0;
    while (index < values.length) { values[index] = value + index; index += 1; }
}
export f32 structures(Vec2[] points) {
    points[1].x = points[0].x + points[0].y;
    Vec2 last = points[points.length - 1];
    return last.x + last.y;
}
export u32 change(u8[] text) {
    text.length = text.length - 1;
    text.address = text.address + 1;
    u8[] copied = text;
    copied.length -= 1;
    return copied.length * 1000 + cast(u32, copied.address) + text.length * 100000;
}
export u32 setEntry(u8* address, u32 count) {
    entry.name = slice(address, count);
    entry.value = entry.name.length * 2;
    Entry* pointer = &entry;
    pointer.name.length += 1;
    u8[] name = pointer.name;
    return name.length + entry.value + cast(u32, entry.name.address);
}
export u32 keep() { return slice(cast(u8*, 100), 7).length + cast(u32, slice(cast(u8*, 100), 7).address); }
export u32 compare(u8[] left, u8[] right) {
    if (left.length != right.length) { return 0; }
    u32 index = 0;
    while (index < left.length) {
        if (left[index] != right[index]) { return 0; }
        index += 1;
    }
    return 1;
}
export u32 equalsGreeting(u8[] text) { return compare(text, "hello"); }
`, memoryView+`
const text = ([address, length]) => Buffer.from(exports.memory.buffer, address, length).toString('latin1');
const utf8 = ([address, length]) => Buffer.from(exports.memory.buffer, address, length).toString('utf8');
assert.strictEqual(text(exports.greeting()), 'hello');
assert.deepStrictEqual(exports.same(), exports.greeting(), 'equal strings are stored once');
assert.deepStrictEqual(exports.again(), exports.greeting());
assert.notDeepStrictEqual(exports.other(), exports.greeting());
assert.strictEqual(text(exports.other()), 'hello!');
assert.strictEqual(utf8(exports.korean()), '안녕, wasm');
assert.strictEqual(exports.korean()[1], 12, 'the length counts bytes');
assert.deepStrictEqual(exports.none(), [0, 0]);
assert.deepStrictEqual([...Buffer.from(exports.memory.buffer, ...exports.escapes())], [97, 10, 9, 13, 0, 92, 34, 39, 0x7F, 0xFF, 0xF0, 0x9F, 0x98, 0x80, 98]);
assert.strictEqual(exports.nothing()[1], 0);
assert.ok(exports.greeting()[0] >= 65536, 'static data lies above the stack');
assert.strictEqual(exports.lengthOf(500, 9), 9);
assert.strictEqual(exports.addressOf(500, 9), 500);
const [hello] = exports.greeting();
assert.strictEqual(exports.byteAt(hello, 5, 1), 101);
assert.strictEqual(exports.literalByte(2), 99 + 98 + 111 + 5);
assert.deepStrictEqual(exports.part(hello, 5, 1, 3), [hello + 1, 3]);
const base = 100000;
const data = view();
[5, 6, 7, 8].forEach((value, index) => data.setUint32(base + index * 4, value, true));
assert.strictEqual(exports.sum(base, 4), 26);
assert.strictEqual(exports.sumOf(base, 3), 18);
exports.fill(base + 100, 3, 65535);
assert.deepStrictEqual([0, 2, 4, 6].map((offset) => data.getUint16(base + 100 + offset, true)), [65535, 0, 1, 0]);
[1.5, 2.5, 0, 4, 10, 20].forEach((value, index) => data.setFloat32(base + 200 + index * 4, value, true));
assert.strictEqual(exports.structures(base + 200, 3), 30);
assert.strictEqual(data.getFloat32(base + 208, true), 4);
assert.strictEqual(exports.change(1000, 10), 8 * 1000 + 1001 + 9 * 100000);
assert.strictEqual(exports.setEntry(2000, 4), 5 + 8 + 2000);
assert.strictEqual(exports.keep(), 107);
Buffer.from(exports.memory.buffer).write('hello', base + 300, 'latin1');
assert.strictEqual(exports.equalsGreeting(base + 300, 5), 1);
assert.strictEqual(exports.equalsGreeting(base + 300, 4), 0);
assert.strictEqual(exports.equalsGreeting(base + 301, 5), 0);
`)
}

// Globals: WebAssembly globals for the plain ones, static data for arrays, structures and
// globals whose address is taken; constants cost nothing.
func TestGlobalsAndConstants(test *testing.T) {
	test.Parallel()
	runProgram(test, `
const i32 NEGATIVE = -2147483648;
const u32 MASK = 0xFFFFFFFF;
const i64 WIDE = -9223372036854775808;
const u64 LARGEST = 18446744073709551615;
const f32 HALF = 0.5;
const f64 TINY = 2.0e-3;
const f32 WHOLE = 3;
const u32 LETTER = 'A';
const u32 HANGUL = '가';
const i32 BINARY = 0b1010 + 0x10;
const u32 COMPUTED = (MASK >> 28) * size(u64) + cast(u32, TINY * 1000.0) - 1;
const i32 TRUTH = (3 < 4 && !(HALF > 1.0)) || false;
const i32 CHAINED = NEGATIVE + 1 + BINARY;
const u32 LATER = EARLIER + 1;
const u32 EARLIER = 41;

i32 counter;
i32 started = NEGATIVE + 5;
u32 mask = MASK;
i64 wide = WIDE;
u64 largest = LARGEST;
f32 half = HALF;
f64 tiny = -TINY;
u8* pointer = null;
u32* fixed = cast(u32*, 4096);
u8[] text = "global text";
u32 taken = 77;
i64 takenWide = -3;
f32 takenReal = 1.5;

export i32 negative() { return NEGATIVE; }
export u32 maskOf() { return MASK; }
export i64 wideOf() { return WIDE; }
export u64 largestOf() { return LARGEST; }
export f32 halfOf() { return HALF; }
export f64 tinyOf() { return TINY; }
export f32 whole() { return WHOLE; }
export u32 letters() { return LETTER + HANGUL; }
export i32 binary() { return BINARY; }
export u32 computed() { return COMPUTED; }
export i32 truth() { return TRUTH; }
export i32 chained() { return CHAINED; }
export u32 later() { return LATER; }
export i32 count() { counter += 1; return counter; }
export i32 startedAt() { return started; }
export f64 numbers() { return cast(f64, mask) + cast(f64, wide) + cast(f64, largest) + cast(f64, half) + tiny; }
export u32 pointers() { return cast(u32, pointer) + cast(u32, fixed); }
export void setPointer(u8* value) { pointer = value; }
export u8[] textOf() { return text; }
export void setText(u8[] value) { text = value; }
export u32* takenAddress() { return &taken; }
export u32 takenValue() { taken += 1; return taken; }
export i64 takenWideValue() { i64* p = &takenWide; *p -= 1; return takenWide; }
export f32 takenRealValue() { f32* p = &takenReal; return *p + takenReal; }
`, memoryView+`
assert.strictEqual(exports.negative(), -2147483648);
assert.strictEqual(exports.maskOf(), -1);
assert.strictEqual(exports.wideOf(), -9223372036854775808n);
assert.strictEqual(BigInt.asUintN(64, exports.largestOf()), 18446744073709551615n);
assert.strictEqual(exports.halfOf(), 0.5);
assert.strictEqual(exports.tinyOf(), 2.0e-3);
assert.strictEqual(exports.whole(), 3);
assert.strictEqual(exports.letters(), 65 + 0xAC00);
assert.strictEqual(exports.binary(), 26);
assert.strictEqual(exports.computed(), 15 * 8 + 2 - 1);
assert.strictEqual(exports.truth(), 1);
assert.strictEqual(exports.chained(), -2147483648 + 27);
assert.strictEqual(exports.later(), 42);
assert.deepStrictEqual([exports.count(), exports.count(), exports.count()], [1, 2, 3]);
assert.strictEqual(exports.startedAt(), -2147483643);
assert.strictEqual(exports.numbers(), 4294967295 + -9223372036854775808 + 18446744073709551615 + 0.5 - 2.0e-3);
assert.strictEqual(exports.pointers(), 4096);
exports.setPointer(100);
assert.strictEqual(exports.pointers(), 4196);
assert.strictEqual(Buffer.from(exports.memory.buffer, ...exports.textOf()).toString(), 'global text');
exports.setText(5, 6);
assert.deepStrictEqual(exports.textOf(), [5, 6]);
const address = exports.takenAddress();
assert.strictEqual(view().getUint32(address, true), 77, 'a global whose address is taken lies in static data with its initial value');
assert.strictEqual(exports.takenValue(), 78);
assert.strictEqual(view().getUint32(address, true), 78);
assert.strictEqual(exports.takenWideValue(), -4n);
assert.strictEqual(exports.takenRealValue(), 3);
`)
}
