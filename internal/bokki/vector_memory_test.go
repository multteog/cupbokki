package bokki

import (
	"strconv"
	"strings"
	"testing"
)

// The built-ins that read and write memory, for every lane type, at addresses that are not
// aligned: a vector may lie anywhere.
func TestVectorLoadsAndStores(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	source.WriteString("export void copy_v128(u8* from, f64* to) { v128.store(to, v128.load(from)); }\n")
	for _, lanes := range laneTypeNames {
		element := elementNameOf(lanes)
		source.WriteString("export void copy_" + lanes + "(" + element + "* from, " + element + "* to) { " + lanes + ".store(to, " + lanes + ".load(from)); }\n")
		source.WriteString("export void splat_" + lanes + "(" + element + "* from, " + lanes + "* out) { *out = " + lanes + ".load_splat(from); }\n")
		source.WriteString("export void pointer_" + lanes + "(" + lanes + "* from, " + lanes + "* to) { to[1] = *from; *to = from[1]; }\n")
		if laneBitsOf(lanes) >= 32 {
			source.WriteString("export void zero_" + lanes + "(" + element + "* from, " + lanes + "* out) { *out = " + lanes + ".load_zero(from); }\n")
		}
		if laneBitsOf(lanes) >= 16 && !hasRealLanesNamed(lanes) {
			narrow := kindTable[halfWidthElement(laneTable[laneKind(lanes)].element)].name
			source.WriteString("export void extend_" + lanes + "(" + narrow + "* from, " + lanes + "* out) { *out = " + lanes + "." + instructionsOf(laneKind(lanes)).loadExtendName + "(from); }\n")
		}
		for lane := 0; lane < laneCountOf(lanes); lane++ {
			suffix := lanes + "_" + strconv.Itoa(lane)
			source.WriteString("export void load_lane_" + suffix + "(" + element + "* from, " + lanes + "* v, " + lanes + "* out) { *out = " + lanes + ".load_lane(from, *v, " + strconv.Itoa(lane) + "); }\n")
			source.WriteString("export void store_lane_" + suffix + "(" + element + "* to, " + lanes + "* v) { " + lanes + ".store_lane(to, *v, " + strconv.Itoa(lane) + "); }\n")
		}
	}
	runProgram(test, source.String(), vectorScript+`
const types = `+quoted(laneTypeNames)+`;
const bytes = () => new Uint8Array(exports.memory.buffer);
const ODD = SCRATCH + 1, FAR = SCRATCH + 67;
// putOdd writes lanes at an address that is not aligned, getOdd reads them back.
const putOdd = (type, address, lanes) => { put(type, A, lanes); bytes().copyWithin(address, A, A + 16); };
const getOdd = (type, address) => { bytes().copyWithin(C, address, address + 16); return get(type, C); };
const narrowOf = { i16x8: 'i8x16', u16x8: 'u8x16', i32x4: 'i16x8', u32x4: 'u16x8', i64x2: 'i32x4', u64x2: 'u32x4' };
const zero = (type) => isWide(type) ? 0n : 0;
for (const type of types) {
  for (let round = 0; round < 8; round++) {
    const a = sample(type, round), b = sample(type, round + 3);
    putOdd(type, ODD, a);
    bytes().fill(0xEE, FAR - 1, FAR + 17);
    exports['copy_' + type](ODD, FAR);
    same(getOdd(type, FAR), a, 'copy_' + type);
    assert.strictEqual(bytes()[FAR - 1], 0xEE, 'the byte before the store');
    assert.strictEqual(bytes()[FAR + 16], 0xEE, 'the byte after the store');
    exports.copy_v128(ODD, FAR + 32);
    same(getOdd(type, FAR + 32), a, 'copy_v128');

    exports['splat_' + type](ODD, OUT);
    same(get(type, OUT), new Array(laneCount(type)).fill(a[0]), 'load_splat of ' + type);

    put(type, SCRATCH + 128, a); put(type, SCRATCH + 144, b);
    put(type, SCRATCH + 192, b); put(type, SCRATCH + 208, b);
    exports['pointer_' + type](SCRATCH + 128, SCRATCH + 192);
    same(get(type, SCRATCH + 208), a, 'to[1] = *from');
    same(get(type, SCRATCH + 192), b, '*to = from[1]');

    if (laneBits(type) >= 32) {
      exports['zero_' + type](ODD, OUT);
      same(get(type, OUT), [a[0]].concat(new Array(laneCount(type) - 1).fill(zero(type))), 'load_zero of ' + type);
    }
    if (narrowOf[type]) {
      const narrow = sample(narrowOf[type], round);
      putOdd(narrowOf[type], ODD, narrow);
      exports['extend_' + type](ODD, OUT);
      same(get(type, OUT), wrap(type, narrow.slice(0, laneCount(type)).map((x) => isWide(type) ? BigInt(x) : x)), 'widening load of ' + type);
      putOdd(type, ODD, a);
    }
    for (let lane = 0; lane < laneCount(type); lane++) {
      put(type, B, b);
      exports['load_lane_' + type + '_' + lane](ODD, B, OUT);
      const loaded = b.slice(); loaded[lane] = a[0];
      same(get(type, OUT), loaded, 'load_lane ' + lane + ' of ' + type);
      putOdd(type, FAR, a);
      exports['store_lane_' + type + '_' + lane](FAR, B);
      const stored = a.slice(); stored[0] = b[lane];
      same(getOdd(type, FAR), stored, 'store_lane ' + lane + ' of ' + type);
    }
  }
}
`)
}

func TestVectorLoadInstructions(test *testing.T) {
	source := `
export void f(u8* bytes, i16* words, f32* reals, u64* wide, u8x16* a, i32x4* b, f32x4* c, u64x2* d) {
    *a = u8x16.load(bytes);
    *a = u8x16.load_splat(bytes);
    *b = i32x4.load16x4(words);
    *b = i32x4.load_zero(cast(i32*, words));
    *c = f32x4.load_lane(reals, *c, 3);
    f32x4.store_lane(reals, *c, 2);
    *d = u64x2.load32x2(cast(u32*, wide));
    u64x2.store(wide, *d);
}
`
	listed := functionListing(test, source, "f")
	for _, wanted := range []string{"v128.load;", "v128.load8_splat", "v128.load16x4_s", "v128.load32_zero", "v128.load32_lane", "v128.store32_lane", "v128.load32x2_u", "v128.store"} {
		if !strings.Contains(listed, wanted) {
			test.Errorf("%s is missing in: %s", wanted, listed)
		}
	}
}

// Vectors as fields of structures, as elements of arrays, in value structures held in locals,
// in globals, as parameters and as the several results of a function.
func TestVectorsInsideOtherTypes(test *testing.T) {
	test.Parallel()
	runProgram(test, `
struct Particle { f32x4 position; f32 mass; u8 kind; }
struct Pair { i32x4 low; u8x16 high; }
struct Body { Pair pair; f64x2 extra; u32 count; }
struct Mixed { u8 tag; i16x8 lanes; }

f32x4 globalVector;
Pair globalPair;
Particle globalParticle;
i32x4[3] globalArray;
u32 calls;

export u32 sizes(u32 which) {
    if (which == 0) { return size(Particle); }
    if (which == 1) { return size(Pair); }
    if (which == 2) { return size(Body); }
    if (which == 3) { return size(Mixed); }
    if (which == 4) { return size(f32x4[5]); }
    if (which == 5) { return size(v128); }
    return size(u64x2*);
}

Pair swap(Pair pair) {
    calls += 1;
    return Pair.make(i32x4.reinterpret(pair.high), u8x16.reinterpret(pair.low));
}
Body grow(Body body, i32x4 step) {
    body.pair.low += step;
    body.count += 1;
    body.extra[1] = cast(f64, body.count);
    return body;
}
export void swapInMemory(Pair* pair) { *pair = swap(*pair); }
export void swapTwice(Pair* pair) {
    Pair local = *pair;
    local = swap(swap(local));
    local.low[0] = 77;
    *pair = local;
}
export void growInMemory(Body* body, i32x4* step, u32 times) {
    Body local = *body;
    u32 index = 0;
    while (index < times) { local = grow(local, *step); index += 1; }
    *body = local;
}
export void particles(Particle* list, u32 count, f32x4* shift) {
    u32 index = 0;
    while (index < count) {
        list[index].position += *shift;
        list[index].position[3] = list[index].mass;
        list[index].kind += 1;
        index += 1;
    }
}
export void globals(f32x4* in, f32x4* out, Pair* pair) {
    globalVector = *in + globalVector;
    *out = globalVector;
    globalPair = swap(*pair);
    globalPair.low[1] = 5;
    *pair = globalPair;
    globalParticle.position = globalVector;
    globalParticle.position[0] = 9.0;
    out[1] = globalParticle.position;
}
export void arrays(i32x4* in, i32x4* out) {
    i32x4[4] local;
    u32 index = 0;
    while (index < 4) {
        local[index] = *in << index;
        index += 1;
    }
    globalArray[2] = local[3];
    globalArray[1][2] = local[1][2] + 1;
    out[0] = local[0] + local[1] + local[2] + local[3];
    out[1] = globalArray[0] + globalArray[1] + globalArray[2];
}
export void addressed(f32x4* in, f32x4* out) {
    f32x4 local = *in;
    f32x4* pointer = &local;
    pointer[0] = *pointer * local;
    local[1] = 100.0;
    *out = *pointer;
}
export void zeroed(u32 rounds, u8x16* out) {
    u32 index = 0;
    while (index < rounds) {
        u8x16 fresh;
        Pair pair;
        *out = fresh | pair.high;
        fresh = u8x16.splat(255);
        pair.high = fresh;
        index += 1;
    }
}
export u32 callCount() { return calls; }
`, vectorScript+`
same([0, 1, 2, 3, 4, 5, 6].map((which) => exports.sizes(which)), [32, 32, 64, 32, 80, 16, 4], 'sizes');

put('i32x4', A, [1, 2, 3, 4]);
put('u8x16', A + 16, [1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0, 255, 0, 0, 0]);
exports.swapInMemory(A);
same(get('i32x4', A), [1, 2, 3, 255], 'the high field arrives in low');
same(get('i32x4', A + 16), [1, 2, 3, 4], 'the low field arrives in high');
exports.swapTwice(A);
same(get('i32x4', A), [77, 2, 3, 255], 'swapped twice, then one lane written');
assert.strictEqual(exports.callCount(), 3);

const BODY = SCRATCH + 256;
put('i32x4', BODY, [10, 20, 30, 40]); put('u8x16', BODY + 16, new Array(16).fill(7)); put('f64x2', BODY + 32, [1.5, 2.5]);
new Uint32Array(exports.memory.buffer, BODY + 48, 1)[0] = 5;
put('i32x4', B, [1, -1, 100, 0]);
exports.growInMemory(BODY, B, 3);
same(get('i32x4', BODY), [13, 17, 330, 40], 'the vector field of a value structure');
same(get('u8x16', BODY + 16), new Array(16).fill(7), 'the untouched field');
same(get('f64x2', BODY + 32), [1.5, 8], 'a lane of a field of a value structure');
assert.strictEqual(new Uint32Array(exports.memory.buffer, BODY + 48, 1)[0], 8);

const view = new DataView(exports.memory.buffer);
for (let index = 0; index < 3; index++) {
  put('f32x4', SCRATCH + 32 * index, [index, 2 * index, 3 * index, -1]);
  view.setFloat32(SCRATCH + 32 * index + 16, 0.5 + index, true);
  view.setUint8(SCRATCH + 32 * index + 20, 254 + index);
}
put('f32x4', B, [1, 10, 100, 1000]);
exports.particles(SCRATCH, 3, B);
for (let index = 0; index < 3; index++) {
  same(get('f32x4', SCRATCH + 32 * index), [index + 1, 2 * index + 10, 3 * index + 100, 0.5 + index], 'particle ' + index);
  assert.strictEqual(view.getUint8(SCRATCH + 32 * index + 20), (255 + index) & 255);
}

put('f32x4', A, [1, 2, 3, 4]);
put('i32x4', B, [1, 2, 3, 4]); put('u8x16', B + 16, new Array(16).fill(9));
exports.globals(A, OUT, B);
exports.globals(A, OUT, B);
same(get('f32x4', OUT), [2, 4, 6, 8], 'a global vector keeps its value between calls');
same(get('f32x4', OUT + 16), [9, 4, 6, 8], 'a vector field of a global structure');
same(get('i32x4', B).slice(1, 2), [5], 'a lane of a field of a global structure');

put('i32x4', A, [1, 2, 3, -4]);
exports.arrays(A, OUT);
same(get('i32x4', OUT), [15, 30, 45, -60], 'an array of vectors on the stack');
same(get('i32x4', OUT + 16), [8, 16, 24 + 7, -32], 'a global array of vectors');

put('f32x4', A, [1, 2, 3, 4]);
exports.addressed(A, OUT);
same(get('f32x4', OUT), [1, 100, 9, 16], 'a vector whose address is taken lives in the frame');

put('u8x16', OUT, new Array(16).fill(1));
exports.zeroed(3, OUT);
same(get('u8x16', OUT), new Array(16).fill(0), 'a vector declared in a loop starts as zero every time');
`)
}

// A vector may be a parameter and a result of a function of another module, and of an exported
// function of a module that is not the entry file.
func TestVectorsCrossBokkiModules(test *testing.T) {
	test.Parallel()
	options := Options{Path: "main.bokki", MemoryPages: testMemoryPages, ReadFile: fileReader(map[string]string{"vectors.bokki": `
export struct Mat2 { f32x4 rows; }
export f32x4 total;
export f32x4 scaled(f32x4 vector, f32 factor) { total += vector; return vector * f32x4.splat(factor); }
export Mat2 transposed(Mat2 matrix) { return Mat2.make(f32x4.shuffle(matrix.rows, matrix.rows, 0, 2, 1, 3)); }
`})}
	output := runProgramWith(test, `
import vectors "vectors.bokki";
export void run(f32x4* in, f32x4* out) {
    vectors.Mat2 matrix = vectors.transposed(vectors.Mat2.make(vectors.scaled(*in, 2.0)));
    out[0] = matrix.rows;
    out[1] = vectors.total;
}
`, options, "", vectorScript+`
put('f32x4', A, [1, 2, 3, 4]);
exports.run(A, OUT);
exports.run(A, OUT);
same(get('f32x4', OUT), [2, 6, 4, 8], 'scaled and transposed');
same(get('f32x4', OUT + 16), [2, 4, 6, 8], 'the global of the other module');
`)
	if output != "" {
		test.Log(output)
	}
}
