package bokki

import "testing"

// Constant and dynamic indices have the same wrapping semantics. Checked
// indexing traps on overflow, but explicit pointer addition still wraps
// before the computed pointer is checked for null.
func TestWrappingAddressArithmetic(t *testing.T) {
	const source = `
f32 read(f32* p, u32 i) { return p[i]; }
export f32 fixed(f32* p) { return p[3]; }
export f32 indirect(f32* p) { return read(p, 3); }
export f32 variable(f32* p, u32 i) { return p[i]; }
export f32 view(f32[] a) { return a[3]; }
export f32 plain(f32* p) { return *(p + 3); }
export f32 negative(f32* p) { return p[-1]; }
export f32 big(f32* p) { return p[1073741825]; }
export void change(f32* p) { p[3] += 1.0; }
export f32 load(f32* p) { f32x4 a = f32x4.load(p + 3); return a[3]; }
export f32 splat(f32* p) { f32x4 a = f32x4.load_splat(p + 3); return a[1]; }
export f32 lane(f32* p) { f32x4 a = f32x4.load_lane(p + 3, f32x4.splat(0.0), 2); return a[2]; }
export void store(f32* p) { f32x4.store(p + 3, f32x4.splat(2.0)); }
export void single(f32* p) { f32x4.store_lane(p + 3, f32x4.splat(5.0), 1); }
`
	const common = `
const m = new Float32Array(exports.memory.buffer);
const trap = f => assert.throws(f, WebAssembly.RuntimeError);
const end = m.byteLength;
m[2] = 6.25;
m[5] = 7.75;
assert.equal(exports.plain(-4), 6.25);
assert.equal(exports.load(-4), 7.75);
assert.equal(exports.splat(-4), 6.25);
assert.equal(exports.lane(-4), 6.25);
exports.single(-4);
assert.equal(m[2], 5);
exports.store(-4);
assert.deepEqual(Array.from(m.slice(2, 6)), [2, 2, 2, 2]);
exports.store(end - 28);
assert.equal(exports.load(end - 28), 2);
exports.single(end - 16);
assert.equal(exports.fixed(end - 16), 5);
for (const p of [-16, end - 12]) {
    trap(() => exports.fixed(p));
    trap(() => exports.variable(p, 3));
    trap(() => exports.change(p));
    trap(() => exports.lane(p));
    trap(() => exports.single(p));
}
const before = m.slice();
trap(() => exports.store(end - 24));
trap(() => exports.load(end - 24));
assert.deepEqual(m, before);
`
	const unchecked = `
assert.equal(exports.fixed(-4), 2);
assert.equal(exports.indirect(-4), 2);
assert.equal(exports.variable(-4, 3), 2);
assert.equal(exports.view(-4, 4), 2);
assert.equal(exports.negative(12), 2);
assert.equal(exports.big(4), 2);
exports.change(-4);
assert.equal(m[2], 3);
m[0] = 9;
assert.equal(exports.fixed(-12), 9);
assert.equal(exports.splat(-12), 9);
`
	const checked = `
trap(() => exports.fixed(-4));
trap(() => exports.indirect(-4));
trap(() => exports.variable(-4, 3));
trap(() => exports.view(-4, 4));
trap(() => exports.big(4));
trap(() => exports.change(-4));
trap(() => exports.splat(-12));
assert.equal(m[2], 2);
`
	for _, loops := range []bool{false, true} {
		options := Options{MemoryPages: testMemoryPages, OptimizeLoops: loops}
		runProgramWith(t, source, options, "", common+unchecked)
		options.Safe = true
		runProgramWith(t, source, options, "", common+checked)
	}
}
