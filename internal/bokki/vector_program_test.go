package bokki

import (
	"bytes"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

// The dot product: four lanes at a time, then the lanes are added from lane 0 to
// lane 3, then the rest one by one. JavaScript computes the same sums in the same order.
func TestDesignDotProductRuns(test *testing.T) {
	test.Parallel()
	runProgram(test, designDotProduct, `
const left = new Float32Array(exports.memory.buffer, 131072, 32);
const right = new Float32Array(exports.memory.buffer, 131072 + 128, 32);
for (let index = 0; index < 32; index++) { left[index] = Math.sin(index) * 100; right[index] = 1 / (index + 1) - 0.3; }
const reference = (count) => {
  const sum = [0, 0, 0, 0];
  let index = 0;
  for (; index + 4 <= count; index += 4) {
    for (let lane = 0; lane < 4; lane++) sum[lane] = Math.fround(sum[lane] + Math.fround(left[index + lane] * right[index + lane]));
  }
  let total = Math.fround(Math.fround(Math.fround(sum[0] + sum[1]) + sum[2]) + sum[3]);
  for (; index < count; index++) total = Math.fround(total + Math.fround(left[index] * right[index]));
  return total;
};
for (let count = 0; count <= 32; count++) {
  assert.strictEqual(exports.dot(left.byteOffset, right.byteOffset, count), reference(count), 'count ' + count);
}
assert.strictEqual(exports.dot(left.byteOffset + 4, right.byteOffset + 8, 9), (() => {
  const a = left.subarray(1), b = right.subarray(2);
  const sum = [0, 0, 0, 0];
  for (let index = 0; index < 8; index += 4) for (let lane = 0; lane < 4; lane++) sum[lane] = Math.fround(sum[lane] + Math.fround(a[index + lane] * b[index + lane]));
  return Math.fround(Math.fround(Math.fround(Math.fround(sum[0] + sum[1]) + sum[2]) + sum[3]) + Math.fround(a[8] * b[8]));
})(), 'other addresses');
`)
}

const matrixProgram = designVectorMath + `
export void runCross(f32x4* a, f32x4* b, f32x4* out) { *out = cross(*a, *b); }
export void runTransform(Mat4* m, f32x4* v, f32x4* out) { *out = transform(m, *v); }

// The columns of the product are the columns of the right matrix, transformed by the left one.
export void multiply(Mat4* left, Mat4* right, Mat4* out) {
    Mat4 columns;
    columns.x = transform(left, right.x);
    columns.y = transform(left, right.y);
    columns.z = transform(left, right.z);
    columns.w = transform(left, right.w);
    *out = columns;
}

f32x4 apply(Mat4 m, f32x4 v) {
    return m.x * f32x4.splat(v[0]) + m.y * f32x4.splat(v[1]) + m.z * f32x4.splat(v[2]) + m.w * f32x4.splat(v[3]);
}
Mat4 product(Mat4 left, Mat4 right) {
    return Mat4.make(apply(left, right.x), apply(left, right.y), apply(left, right.z), apply(left, right.w));
}
Mat4 transposed(Mat4 m) {
    f32x4 lowLeft = f32x4.shuffle(m.x, m.y, 0, 4, 1, 5);
    f32x4 highLeft = f32x4.shuffle(m.x, m.y, 2, 6, 3, 7);
    f32x4 lowRight = f32x4.shuffle(m.z, m.w, 0, 4, 1, 5);
    f32x4 highRight = f32x4.shuffle(m.z, m.w, 2, 6, 3, 7);
    return Mat4.make(
        f32x4.shuffle(lowLeft, lowRight, 0, 1, 4, 5), f32x4.shuffle(lowLeft, lowRight, 2, 3, 6, 7),
        f32x4.shuffle(highLeft, highRight, 0, 1, 4, 5), f32x4.shuffle(highLeft, highRight, 2, 3, 6, 7));
}
export void multiplyValues(Mat4* left, Mat4* right, Mat4* out) { *out = product(*left, *right); }
export void transpose(Mat4* m) { *m = transposed(*m); }
export void power(Mat4* m, u32 exponent, Mat4* out) {
    Mat4 result = Mat4.make(f32x4.make(1.0, 0.0, 0.0, 0.0), f32x4.make(0.0, 1.0, 0.0, 0.0), f32x4.make(0.0, 0.0, 1.0, 0.0), f32x4.make(0.0, 0.0, 0.0, 1.0));
    while (exponent > 0) {
        result = product(result, *m);
        exponent -= 1;
    }
    *out = result;
}
`

const matrixScript = `
const f = Math.fround;
const LEFT = 131072, RIGHT = LEFT + 64, RESULT = LEFT + 128;
const floats = (address, count) => new Float32Array(exports.memory.buffer, address, count);
let state = 12345;
const random = () => { state = (state * 1103515245 + 12345) >>> 0; return f((state >>> 8) / 65536 - 128); };
const randomMatrix = () => Array.from({ length: 16 }, random);
// Matrices are sixteen numbers, column after column, as Mat4 lies in memory.
const transformed = (m, v) => [0, 1, 2, 3].map((row) => f(f(f(f(m[row] * v[0]) + f(m[4 + row] * v[1])) + f(m[8 + row] * v[2])) + f(m[12 + row] * v[3])));
const multiplied = (left, right) => [0, 1, 2, 3].flatMap((column) => transformed(left, right.slice(4 * column, 4 * column + 4)));
const check = (found, wanted, message) => assert.deepStrictEqual(Array.from(found), wanted, message);
`

func TestMatrixMultiplyMatchesScalarJavaScript(test *testing.T) {
	test.Parallel()
	for _, inlineLimit := range []uint32{0, 64} {
		options := Options{MemoryPages: testMemoryPages, InlineLimit: inlineLimit}
		runProgramWith(test, matrixProgram, options, "", matrixScript+`
for (let round = 0; round < 50; round++) {
  const left = randomMatrix(), right = randomMatrix();
  floats(LEFT, 16).set(left); floats(RIGHT, 16).set(right);
  const wanted = multiplied(left, right);
  exports.multiply(LEFT, RIGHT, RESULT);
  check(floats(RESULT, 16), wanted, 'multiply through pointers');
  floats(RESULT, 16).fill(0);
  exports.multiplyValues(LEFT, RIGHT, RESULT);
  check(floats(RESULT, 16), wanted, 'multiply of value structures');
  exports.multiply(LEFT, RIGHT, LEFT);
  check(floats(LEFT, 16), wanted, 'the result may be an operand');

  const vector = right.slice(0, 4);
  floats(LEFT, 16).set(left); floats(RIGHT, 4).set(vector);
  exports.runTransform(LEFT, RIGHT, RESULT);
  check(floats(RESULT, 4), transformed(left, vector), 'transform');

  exports.transpose(LEFT);
  check(floats(LEFT, 16), left.map((_, at) => left[(at % 4) * 4 + (at >> 2)]), 'transpose');

  const a = left.slice(0, 4), b = right.slice(4, 8);
  floats(LEFT, 4).set(a); floats(RIGHT, 4).set(b);
  exports.runCross(LEFT, RIGHT, RESULT);
  const term = (i, j) => f(f(a[i] * b[j]) - f(a[j] * b[i]));
  check(floats(RESULT, 4), [term(1, 2), term(2, 0), term(0, 1), term(3, 3)], 'cross');
}
floats(LEFT, 4).set([1, 0, 0, 0]); floats(RIGHT, 4).set([0, 1, 0, 0]);
exports.runCross(LEFT, RIGHT, RESULT);
check(floats(RESULT, 4), [0, 0, 1, 0], 'x cross y is z');

const base = [1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1];
floats(LEFT, 16).set(base);
let wanted = [1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1];
for (let exponent = 0; exponent < 6; exponent++) {
  exports.power(LEFT, exponent, RESULT);
  check(floats(RESULT, 16), wanted, 'power ' + exponent);
  wanted = multiplied(wanted, base);
}
`)
	}
}

func TestValueStructureOfVectorsStaysOutOfMemory(test *testing.T) {
	listed := functionListing(test, matrixProgram+"\nexport void entry(Mat4* m) { *m = product(transposed(*m), *m); }\n", "product")
	if strings.Contains(listed, "load") || strings.Contains(listed, "store") || strings.Contains(listed, "global") {
		test.Fatalf("a value structure of vectors touches memory: %s", listed)
	}
	module := compileModule(test, matrixProgram, Options{})
	for index := range module.Functions {
		if module.Functions[index].Identifier != "product" {
			continue
		}
		signature := module.Types[module.Functions[index].TypeIndex]
		isFlattened := len(signature.Parameters) == 8 && len(signature.Results) == 4
		for _, valueType := range append(append([]wasm.ValueType(nil), signature.Parameters...), signature.Results...) {
			isFlattened = isFlattened && valueType == wasm.V128
		}
		if !isFlattened {
			test.Errorf("Mat4 product(Mat4, Mat4) has the type %v -> %v", signature.Parameters, signature.Results)
		}
	}
}

// A physics step over slices: positions += velocities × dt, four at a time and then the rest;
// and a fall with a bounce, which chooses lanes with a comparison.
func TestPhysicsStepMatchesScalarJavaScript(test *testing.T) {
	test.Parallel()
	runProgram(test, `
export void step(f32[] positions, f32[] velocities, f32 dt) {
    f32x4 delta = f32x4.splat(dt);
    u32 index = 0;
    while (index + 4 <= positions.length) {
        f32x4.store(&positions[index], f32x4.load(&positions[index]) + f32x4.load(velocities.address + index) * delta);
        index += 4;
    }
    while (index < positions.length) {
        positions[index] += velocities[index] * dt;
        index += 1;
    }
}

struct Bodies { f32[] heights; f32[] speeds; }

void fallFour(f32* heights, f32* speeds, f32x4 gravity, f32x4 dt) {
    f32x4 speed = f32x4.load(speeds) + gravity * dt;
    f32x4 height = f32x4.load(heights) + speed * dt;
    i32x4 below = height < f32x4.splat(0.0);
    height = v128.bitselect(-height, height, below);
    speed = v128.bitselect(speed * f32x4.splat(-0.5), speed, below);
    f32x4.store(heights, height);
    f32x4.store(speeds, speed);
}
export u32 fall(Bodies bodies, f32 gravity, f32 dt, u32 steps) {
    u32 bounces = 0;
    while (steps > 0) {
        u32 index = 0;
        while (index + 4 <= bodies.heights.length) {
            fallFour(bodies.heights.address + index, bodies.speeds.address + index, f32x4.splat(gravity), f32x4.splat(dt));
            bounces += u32.popcnt(i32x4.bitmask(f32x4.load(bodies.speeds.address + index) > f32x4.splat(0.0)));
            index += 4;
        }
        steps -= 1;
    }
    return bounces;
}
`, `
const f = Math.fround;
const POSITIONS = 131072, VELOCITIES = POSITIONS + 256;
const floats = (address, count) => new Float32Array(exports.memory.buffer, address, count);
for (let count = 0; count <= 19; count++) {
  const positions = Array.from({ length: 24 }, (_, at) => f(at * 1.25 - 7.3));
  const velocities = Array.from({ length: 24 }, (_, at) => f(Math.cos(at) * 33.3));
  floats(POSITIONS, 24).set(positions); floats(VELOCITIES, 24).set(velocities);
  const dt = f(1 / 60);
  for (let step = 0; step < 5; step++) {
    exports.step(POSITIONS, count, VELOCITIES, count, dt);
    for (let at = 0; at < count; at++) positions[at] = f(positions[at] + f(velocities[at] * dt));
    assert.deepStrictEqual(Array.from(floats(POSITIONS, 24)), positions, count + ' positions, step ' + step);
  }
}
const heights = Array.from({ length: 16 }, (_, at) => f(0.01 * at + 0.002));
const speeds = Array.from({ length: 16 }, (_, at) => f(-0.3 * (at % 5)));
floats(POSITIONS, 16).set(heights); floats(VELOCITIES, 16).set(speeds);
const gravity = f(-9.81), dt = f(0.01);
let bounces = 0;
for (let step = 0; step < 40; step++) {
  for (let at = 0; at < 16; at++) {
    speeds[at] = f(speeds[at] + f(gravity * dt));
    heights[at] = f(heights[at] + f(speeds[at] * dt));
    if (heights[at] < 0) { heights[at] = -heights[at]; speeds[at] = f(speeds[at] * f(-0.5)); }
    if (speeds[at] > 0) bounces++;
  }
}
assert.strictEqual(exports.fall(POSITIONS, 16, VELOCITIES, 16, gravity, dt, 40), bounces);
assert.ok(bounces > 10, 'nothing bounced');
assert.deepStrictEqual(Array.from(floats(POSITIONS, 16)), heights);
assert.deepStrictEqual(Array.from(floats(VELOCITIES, 16)), speeds);
`)
}

// vectorEverythingProgram uses every kind of vector construct once. It is compiled with every
// pool, and the mutation test damages it token by token.
const vectorEverythingProgram = `
import environment "env" { void report(f32x4* lanes, u32 count); }
struct Mat2 { f32x4 rows; u8 tag; }
struct Both { Mat2 matrix; i64x2 wide; }
const u32 LANE = 2;
f32x4 accumulator;
u8x16[2] table;
Both both;
v128 raw;
f32x4 scale(f32x4 vector, f32 factor) { return vector * f32x4.splat(factor) - -vector / f32x4.make(1.0, 2.0, factor, 4.0); }
Both mix(Both input, u16x8 words) {
    input.matrix.rows = f32x4.shuffle(input.matrix.rows, accumulator, 0, 5, LANE, 7);
    input.wide[1] += cast(i64, words[3]);
    input.wide = input.wide << 3 >> 1 ^ ~i64x2.reinterpret(words) & input.wide | i64x2.splat(1);
    return input;
}
export u32 run(f32* reals, u8[] bytes, u32 count, i32 signed) {
    f32x4 sum = f32x4.splat(0.0);
    u32 index = 0;
    while (index + 4 <= count) {
        f32x4 loaded = f32x4.load(reals + index);
        sum += scale(loaded, 0.5) * f32x4.sqrt(f32x4.abs(loaded));
        sum[LANE] = sum[0] + loaded[3];
        index += 4;
    }
    accumulator = v128.bitselect(sum, accumulator, sum >= accumulator);
    accumulator[1] *= 2.0;
    u8x16 text = u8x16.load(bytes.address);
    table[1] = u8x16.add_sat(text, u8x16.splat(count)) + table[0];
    table[index % 2][15] = bytes[0];
    i16x8 wide = i16x8.extend_low(i8x16.narrow(i16x8.splat(signed), i16x8.load8x8(cast(i8*, bytes.address))));
    i32x4 whole = cast(i32x4, sum) + i32x4.dot(wide, wide) * i32x4.make(signed, 2, 3, signed);
    raw = cast(v128, whole == cast(i32x4, cast(u32x4, whole)));
    both = mix(both, cast(u16x8, wide));
    Both copied = both;
    Mat2* pointer = &copied.matrix;
    pointer.rows = f32x4.load_lane(reals, pointer.rows, 1);
    f32x4.store_lane(reals, cast(f32x4, whole), 3);
    f32x4.store(reals, scale(pointer.rows, cast(f32, signed)));
    environment.report(&accumulator, cast(u32, v128.any_true(raw)));
    if (i32x4.all_true(whole) || u32x4.bitmask(cast(u32x4, whole)) > 3) { return i8x16.bitmask(table[1] > text); }
    return cast(u32, whole[LANE + 1]) + cast(u32, both.wide[0]) + size(Both) + text[7];
}
`

func TestVectorProgramsAreTheSameForEveryPool(test *testing.T) {
	rows, _ := rowProgram(true)
	plain, _ := rowProgram(false)
	sources := []struct {
		text    string
		options Options
	}{
		{vectorEverythingProgram, Options{}},
		{vectorEverythingProgram, Options{InlineLimit: 64}},
		{matrixProgram, Options{InlineLimit: 64}},
		{plain + rows, Options{RelaxedSimd: true}},
	}
	for _, source := range sources {
		var first []byte
		for _, pool := range testPools() {
			options := source.options
			options.Pool = pool
			for repeat := 0; repeat < 3; repeat++ {
				encoded := compileBytes(test, source.text, options)
				if first == nil {
					first = encoded
				}
				if !bytes.Equal(first, encoded) {
					test.Fatalf("the module differs between pools or runs for:\n%s", source.text)
				}
			}
		}
	}
}

func TestVectorEverythingProgramRuns(test *testing.T) {
	test.Parallel()
	module := compileModule(test, vectorEverythingProgram, Options{MemoryPages: testMemoryPages})
	runProgramWith(test, vectorEverythingProgram, Options{MemoryPages: testMemoryPages}, `(() => {
  globalThis.reported = [];
  return { env: { report: (address, count) => reported.push([address, count]) } };
})()`, `
const reals = new Float32Array(exports.memory.buffer, 131072, 16);
reals.set([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16]);
new Uint8Array(exports.memory.buffer, 131072 + 256, 16).set([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16]);
const first = exports.run(131072, 131072 + 256, 16, 9, -3);
assert.strictEqual(typeof first, 'number');
assert.strictEqual(reported.length, 1);
assert.strictEqual(new Float32Array(exports.memory.buffer, reported[0][0], 4).length, 4);
exports.run(131072, 131072 + 256, 16, 6, 12345);
assert.strictEqual(reported.length, 2);
`)
	if len(module.Imports) != 1 {
		test.Errorf("imports: %d", len(module.Imports))
	}
}

var vectorMutationReplacements = []string{
	"f32x4", "i8x16", "u64x2", "v128", "u16x8", "f64x2", "i32x4", "f32", "u32", "i64", "Mat2", "Both", "0", "1.5", "17", "LANE", "sum", "raw", "table", "both",
	"splat", "make", "shuffle", "load", "store", "load_lane", "bitselect", "reinterpret", "narrow", "relaxed_madd", "all_true", "rows", "wide",
	"*", "&", "-", "~", "!", "[", "]", "(", ")", ".", ",", ";", "=", "+=", "<<", "==", "<", "cast", "size", "export", "return",
}

// Every token of the vector program is deleted, doubled, swapped with its neighbour and
// replaced by every token of a list. Compile must never panic and never give an invalid module.
func TestCompileSurvivesVectorMutations(test *testing.T) {
	var mutants [][]byte
	for _, program := range []string{vectorEverythingProgram, matrixProgram} {
		source := []byte(program)
		tokens := Tokenize(source, testFileName, &diagnostic.List{})
		splice := func(start uint32, end uint32, replacement string) {
			mutant := append([]byte(nil), source[:start]...)
			mutant = append(mutant, ' ')
			mutant = append(mutant, replacement...)
			mutant = append(mutant, ' ')
			mutants = append(mutants, append(mutant, source[end:]...))
		}
		for index, token := range tokens {
			if token.Kind == TokenEnd {
				continue
			}
			text := string(token.Text(source))
			splice(token.Offset, token.Offset+token.Length, "")
			splice(token.Offset, token.Offset+token.Length, text+" "+text)
			if next := index + 1; next < len(tokens) && tokens[next].Kind != TokenEnd {
				splice(token.Offset, tokens[next].Offset+tokens[next].Length, string(tokens[next].Text(source))+" "+text)
			}
			if program != vectorEverythingProgram && index%5 != 0 {
				continue
			}
			for _, replacement := range vectorMutationReplacements {
				splice(token.Offset, token.Offset+token.Length, replacement)
			}
		}
		for length := 0; length < len(source); length += 5 {
			mutants = append(mutants, source[:length])
		}
	}
	var failures, compiled atomic.Int32
	parallel.NewPool(8).Each(len(mutants), func(index int) {
		if failures.Load() < 5 {
			before := test.Failed()
			if compileSurvives(test, mutants[index]) {
				compiled.Add(1)
			}
			if !before && test.Failed() {
				failures.Add(1)
			}
		}
	})
	test.Logf("%d damaged vector programs, %d of them still compile", len(mutants), compiled.Load())
	if compiled.Load() < 100 {
		test.Errorf("only %d damaged programs compile, so the valid ones were hardly checked", compiled.Load())
	}
}

func TestParenthesizedPlacesAndValues(t *testing.T) {
	const source = `
export i32 update(i32* p, i32 x) {
    ((x)) += 1;
    i32x4 v = i32x4.splat(((x)));
    ((v[2])) = ((*p));
    i32x4 twice = ((v)) + v;
    ((*p)) = ((twice[2])) + twice[0];
    return ((*p)) - v[1];
}
`
	for _, opts := range []Options{{}, {OptimizeLoops: true}, {Safe: true, OptimizeLoops: true}} {
		opts.MemoryPages = testMemoryPages
		runProgramWith(t, source, opts, "", `
const dst = new Int32Array(exports.memory.buffer, 1024, 1);
dst[0] = -4;
assert.equal(exports.update(1024, 10), 3);
assert.equal(dst[0], 14);
`)
	}
}
