package bokki

import (
	"strings"
	"testing"
)

const memoryView = `
const view = () => new DataView(exports.memory.buffer);
`

// Loads and stores of every type that can lie in memory, through pointers and indices.
func TestPointerLoadsAndStores(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	for _, typeName := range []string{"i8", "u8", "i16", "u16", "i32", "u32", "i64", "u64", "f32", "f64"} {
		valueType := typeName
		switch typeName {
		case "i8", "i16":
			valueType = "i32"
		case "u8", "u16":
			valueType = "u32"
		}
		source.WriteString("export " + valueType + " load_" + typeName + "(" + typeName + "* p) { return *p; }\n")
		source.WriteString("export void store_" + typeName + "(" + typeName + "* p, " + valueType + " v) { *p = v; }\n")
		source.WriteString("export " + valueType + " at_" + typeName + "(" + typeName + "* p, u32 i) { return p[i]; }\n")
		source.WriteString("export " + valueType + " signed_" + typeName + "(" + typeName + "* p, i32 i) { return p[i]; }\n")
		source.WriteString("export void put_" + typeName + "(" + typeName + "* p, u32 i, " + valueType + " v) { p[i] = v; }\n")
		source.WriteString("export void bump_" + typeName + "(" + typeName + "* p, " + valueType + " v) { *p += v; p[1] -= v; }\n")
		source.WriteString("export " + valueType + " third_" + typeName + "(" + typeName + "* p) { return p[3]; }\n")
		source.WriteString("export " + typeName + "* step_" + typeName + "(" + typeName + "* p, u32 n) { return p + n; }\n")
		source.WriteString("export " + typeName + "* back_" + typeName + "(" + typeName + "* p, i32 n) { return p - n; }\n")
		source.WriteString("export " + typeName + "* next_" + typeName + "(" + typeName + "* p) { p += 1; p -= 3; return p + 4; }\n")
		source.WriteString("export u32 size_" + typeName + "() { return size(" + typeName + "); }\n")
	}
	source.WriteString(`
export u32 indirect(u8** table, u32 row, u32 column) { return table[row][column]; }
export u32 twice(u16** p) { return **p; }
export i32 less(f64* a, f64* b) { return a < b; }
export i32 equal(f64* a, f64* b) { if (a == b) { return 1; } return 0; }
export i32 isNull(f64* a) { return a == null; }
export i32 notNull(f64* a) { if (null != a) { return 1; } return 0; }
export u8* nothing() { return null; }
export i32 addressOfElement(i32* p, u32 i) { return *&p[i]; }
export i32* elementAddress(i32* p, u32 i) { return &p[i]; }
`)
	runProgram(test, source.String(), memoryView+`
const types = {
  i8: [1, 'Int8'], u8: [1, 'Uint8'], i16: [2, 'Int16'], u16: [2, 'Uint16'], i32: [4, 'Int32'], u32: [4, 'Uint32'],
  i64: [8, 'BigInt64'], u64: [8, 'BigUint64'], f32: [4, 'Float32'], f64: [8, 'Float64'],
};
const base = 70000;
for (const [type, [size, accessor]] of Object.entries(types)) {
  const get = (address) => view()['get' + accessor](address, true);
  const set = (address, value) => view()['set' + accessor](address, value, true);
  const wide = accessor.startsWith('Big');
  const number = (value) => wide ? BigInt(value) : value;
  const unsigned = (value) => (type === 'u32') ? value >>> 0 : (type === 'u64' ? BigInt.asUintN(64, value) : value);
  const samples = type[0] === 'f' ? [1.5, -2.25, 0] : [1, 100, -1, -128, 255, 65535, -32768];
  assert.strictEqual(exports['size_' + type](), size);
  for (const sample of samples) {
    set(base, number(sample));
    const stored = get(base);
    assert.strictEqual(unsigned(exports['load_' + type](base)), stored, 'load ' + type + ' ' + sample);
    exports['store_' + type](base + 64, number(sample));
    assert.strictEqual(get(base + 64), stored, 'store ' + type + ' ' + sample);
    exports['put_' + type](base, 5, number(sample));
    assert.strictEqual(get(base + 5 * size), stored, 'put ' + type);
    assert.strictEqual(unsigned(exports['at_' + type](base, 5)), stored, 'at ' + type);
    assert.strictEqual(unsigned(exports['signed_' + type](base + 6 * size, -1)), stored, 'negative index ' + type);
    set(base + 3 * size, number(sample));
    assert.strictEqual(unsigned(exports['third_' + type](base)), stored, 'third ' + type);
  }
  set(base, number(10)); set(base + size, number(10));
  exports['bump_' + type](base, number(3));
  assert.strictEqual(get(base), number(13));
  assert.strictEqual(get(base + size), number(7));
  assert.strictEqual(exports['step_' + type](1000, 3), 1000 + 3 * size);
  assert.strictEqual(exports['back_' + type](1000, 3), 1000 - 3 * size);
  assert.strictEqual(exports['back_' + type](1000, -2), 1000 + 2 * size);
  assert.strictEqual(exports['next_' + type](1000), 1000 + 2 * size);
}
view().setUint32(base, base + 100, true); view().setUint32(base + 4, base + 200, true);
view().setUint8(base + 203, 77);
assert.strictEqual(exports.indirect(base, 1, 3), 77);
view().setUint16(base + 100, 4242, true);
assert.strictEqual(exports.twice(base), 4242);
assert.strictEqual(exports.less(8, 16), 1);
assert.strictEqual(exports.less(-8, 16), 0, 'pointers compare without a sign');
assert.strictEqual(exports.equal(8, 8), 1);
assert.strictEqual(exports.isNull(0), 1);
assert.strictEqual(exports.notNull(0), 0);
assert.strictEqual(exports.notNull(4), 1);
assert.strictEqual(exports.nothing(), 0);
view().setInt32(base + 12, -9, true);
assert.strictEqual(exports.addressOfElement(base, 3), -9);
assert.strictEqual(exports.elementAddress(base, 3), base + 12);
assert.throws(() => exports.load_i32(-4), WebAssembly.RuntimeError);
`)
}

// The layout rules of structures: every field at a multiple of its alignment, the size a
// multiple of the largest alignment, and one "." for fields also through pointers.
func TestStructureLayout(test *testing.T) {
	test.Parallel()
	runProgram(test, `
struct Mixed { u8 a; u32 b; u16 c; f64 d; i8 e; i64 f; u8* g; u8[] h; u8[3] i; f32 j; }
struct Inner { u16 x; u8 y; }
struct Outer { u8 tag; Inner inner; Inner[2] many; u32 last; }
struct Bytes { u8 a; i8 b; u8 c; }
struct Empty { }
struct Node { Node* next; Node[] children; i32 value; }
const u32 TWICE = size(Mixed) * 2 + 1;
export u32 sizeMixed() { return size(Mixed); }
export u32 sizeInner() { return size(Inner); }
export u32 sizeOuter() { return size(Outer); }
export u32 sizeBytes() { return size(Bytes); }
export u32 sizeEmpty() { return size(Empty); }
export u32 sizeNode() { return size(Node); }
export u32 sizePointer() { return size(Mixed*) + size(u8[]) + size(f32[5]) + size(Inner[3]); }
export u32 twice() { return TWICE; }
export void fill(Mixed* m) {
    m.a = 1; m.b = 2; m.c = 3; m.d = 4.5; m.e = -5; m.f = -6; m.g = cast(u8*, 7);
    m.h = slice(cast(u8*, 8), 9);
    m.i[0] = 10; m.i[1] = 11; m.i[2] = 12; m.j = 13.5;
}
export f64 total(Mixed* m) {
    return cast(f64, m.a) + cast(f64, m.b) + cast(f64, m.c) + m.d + cast(f64, m.e) + cast(f64, m.f)
         + cast(f64, cast(u32, m.g)) + cast(f64, cast(u32, m.h.address)) + cast(f64, m.h.length)
         + cast(f64, m.i[0] + m.i[1] + m.i[2]) + cast(f64, m.j);
}
export void nest(Outer* o) {
    o.tag = 0xAA; o.inner.x = 0x1234; o.inner.y = 0x56;
    o.many[0].x = 1; o.many[1].x = 2; o.many[1].y = 3; o.last = 0xDEADBEEF;
    Inner* second = &o.many[1];
    second.y += 4;
}
export u32 readNested(Outer* o, u32 index) { return o.many[index].x + o.many[index].y; }
export i32 walk(Node* node) {
    i32 sum = 0;
    while (node != null) { sum += node.value; node = node.next; }
    return sum;
}
export i32 child(Node* node, u32 index) { return node.children[index].value + cast(i32, node.children.length); }
`, memoryView+`
assert.strictEqual(exports.sizeMixed(), 64);
assert.strictEqual(exports.sizeInner(), 4);
assert.strictEqual(exports.sizeOuter(), 20);
assert.strictEqual(exports.sizeBytes(), 3);
assert.strictEqual(exports.sizeEmpty(), 0);
assert.strictEqual(exports.sizeNode(), 16);
assert.strictEqual(exports.sizePointer(), 4 + 8 + 20 + 12);
assert.strictEqual(exports.twice(), 129);
const base = 80000;
exports.fill(base);
const data = view();
assert.strictEqual(data.getUint8(base), 1);
assert.strictEqual(data.getUint32(base + 4, true), 2);
assert.strictEqual(data.getUint16(base + 8, true), 3);
assert.strictEqual(data.getFloat64(base + 16, true), 4.5);
assert.strictEqual(data.getInt8(base + 24), -5);
assert.strictEqual(data.getBigInt64(base + 32, true), -6n);
assert.strictEqual(data.getUint32(base + 40, true), 7);
assert.strictEqual(data.getUint32(base + 44, true), 8);
assert.strictEqual(data.getUint32(base + 48, true), 9);
assert.deepStrictEqual([data.getUint8(base + 52), data.getUint8(base + 53), data.getUint8(base + 54)], [10, 11, 12]);
assert.strictEqual(data.getFloat32(base + 56, true), 13.5);
assert.strictEqual(exports.total(base), 1 + 2 + 3 + 4.5 - 5 - 6 + 7 + 8 + 9 + 33 + 13.5);
exports.nest(base + 100);
assert.strictEqual(data.getUint8(base + 100), 0xAA);
assert.strictEqual(data.getUint16(base + 102, true), 0x1234);
assert.strictEqual(data.getUint8(base + 104), 0x56);
assert.strictEqual(data.getUint16(base + 106, true), 1);
assert.strictEqual(data.getUint16(base + 110, true), 2);
assert.strictEqual(data.getUint8(base + 112), 7);
assert.strictEqual(data.getUint32(base + 116, true), 0xDEADBEEF);
assert.strictEqual(exports.readNested(base + 100, 1), 9);
const node = (address, next, children, count, value) => {
  data.setUint32(address, next, true); data.setUint32(address + 4, children, true);
  data.setUint32(address + 8, count, true); data.setInt32(address + 12, value, true);
};
node(base + 200, base + 216, base + 216, 2, 5); node(base + 216, base + 232, 0, 0, 7); node(base + 232, 0, 0, 0, -20);
assert.strictEqual(exports.walk(base + 200), -8);
assert.strictEqual(exports.child(base + 200, 1), -18);
`)
}

// Arrays: global with and without a list, local on the stack, inside structures, and their
// names as pointers to the first element.
func TestArrays(test *testing.T) {
	test.Parallel()
	runProgram(test, `
const u32 COUNT = 4;
u32[COUNT] numbers = { 10, 20, 30 };
i8[3] small = { -1, 2, -3 };
u16[2] words = { 65535, 258 };
i64[2] wide = { -1, 1311768467463790320 };
f32[3] reals = { 1.5, 2, -0.25 };
f64[2] doubles = { 1.0e100, -2.5 };
u8*[2] pointers = { null, cast(u8*, 12) };
u32[COUNT * 2 + 1] zeros;
struct Vec2 { f32 x; f32 y; }
Vec2[3] points;
struct Table { u32 count; u16[4] items; }
Table table;

u32 sum(u32* values, u32 count) {
    u32 total = 0;
    u32 index = 0;
    while (index < count) { total += values[index]; index += 1; }
    return total;
}
export u32 sumNumbers() { return sum(numbers, COUNT); }
export u32 number(u32 index) { return numbers[index]; }
export void setNumber(u32 index, u32 value) { numbers[index] = value; }
export u32 first() { return *numbers + numbers[0]; }
export u32* address() { return numbers; }
export u32* addressOfThird() { return &numbers[2]; }
export i32 smallAt(u32 index) { return small[index]; }
export u32 wordAt(u32 index) { return words[index]; }
export i64 wideAt(u32 index) { return wide[index]; }
export f32 realAt(u32 index) { return reals[index]; }
export f64 doubleAt(u32 index) { return doubles[index]; }
export u8* pointerAt(u32 index) { return pointers[index]; }
export u32 zeroAt(u32 index) { return zeros[index] + size(u32[COUNT * 2 + 1]); }
export f32 point(u32 index, f32 x, f32 y) {
    points[index] = Vec2.make(x, y);
    points[2].y = points[index].x;
    Vec2 copy = points[index];
    return copy.x + copy.y + points[2].y;
}
export u32 tableItem(u32 index, u32 value) {
    table.items[index] = value;
    table.count += 1;
    u16* items = table.items;
    return items[index] + table.count * 100000;
}
export u32 localArray(u32 seed) {
    u32[5] values;
    u32 index = 0;
    while (index < 5) { values[index] += seed + index; index += 1; }
    return sum(values, 5) + values[4];
}
export u32 localInLoop() {
    u32 total = 0;
    u32 round = 0;
    while (round < 3) {
        u8[4] bytes;
        total += bytes[0] + bytes[3];
        bytes[0] = 200; bytes[3] = 100;
        round += 1;
    }
    return total;
}
export i32 localStructures() {
    Table one;
    Table two;
    one.count = 3; one.items[0] = 7; one.items[3] = 9;
    two = one;
    one.items[3] = 1;
    table = two;
    Table* pointer = &two;
    Table three;
    three = *pointer;
    return cast(i32, three.items[0] + three.items[3] + table.items[3] + one.items[3] + three.count);
}
`, memoryView+`
assert.strictEqual(exports.sumNumbers(), 60);
assert.strictEqual(exports.number(3), 0);
exports.setNumber(3, 5);
assert.strictEqual(exports.sumNumbers(), 65);
assert.strictEqual(exports.first(), 20);
const address = exports.address();
assert.strictEqual(address % 4, 0);
assert.strictEqual(view().getUint32(address + 8, true), 30);
assert.strictEqual(exports.addressOfThird(), address + 8);
assert.deepStrictEqual([0, 1, 2].map(exports.smallAt), [-1, 2, -3]);
assert.deepStrictEqual([0, 1].map(exports.wordAt), [65535, 258]);
assert.deepStrictEqual([0, 1].map(exports.wideAt), [-1n, 1311768467463790320n]);
assert.deepStrictEqual([0, 1, 2].map(exports.realAt), [1.5, 2, -0.25]);
assert.deepStrictEqual([0, 1].map(exports.doubleAt), [1e100, -2.5]);
assert.deepStrictEqual([0, 1].map(exports.pointerAt), [0, 12]);
assert.strictEqual(exports.zeroAt(8), 36);
assert.strictEqual(exports.point(1, 1.5, 2.5), 5.5);
assert.strictEqual(exports.tableItem(2, 70000), (70000 & 0xFFFF) + 100000);
assert.strictEqual(exports.localArray(10), 10 + 11 + 12 + 13 + 14 + 14);
assert.strictEqual(exports.localArray(1), 1 + 2 + 3 + 4 + 5 + 5, 'a local array starts as zero on every call');
assert.strictEqual(exports.localInLoop(), 0, 'a local array starts as zero on every turn of a loop');
assert.strictEqual(exports.localStructures(), 7 + 9 + 9 + 1 + 3);
`)
}
