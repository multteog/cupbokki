package bokki

import (
	"strconv"
	"strings"
	"testing"
)

func numbered(prefix string, count int, separator string) string {
	parts := make([]string, count)
	for index := range parts {
		parts[index] = prefix + strconv.Itoa(index)
	}
	return strings.Join(parts, separator)
}

// constantLanes gives literals for the lanes of a vector constant of a lane type.
func constantLanes(lanes string) []string {
	literals := make([]string, laneCountOf(lanes))
	for lane := range literals {
		switch {
		case hasRealLanesNamed(lanes):
			literals[lane] = strconv.Itoa(lane-1) + ".25"
		case isUnsignedNamed(lanes):
			literals[lane] = strconv.Itoa(200 + lane)
		default:
			literals[lane] = strconv.Itoa(lane*9 - 20)
		}
	}
	return literals
}

func TestSplatAndMake(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	var constants []string
	for _, lanes := range laneTypeNames {
		value := laneValueNameOf(lanes)
		count := laneCountOf(lanes)
		literals := constantLanes(lanes)
		constants = append(constants, strconv.Quote(lanes)+": ["+strings.Join(literals, ", ")+"]")
		source.WriteString("export void splat_" + lanes + "(" + value + " x, " + lanes + "* out) { *out = " + lanes + ".splat(x); }\n")
		source.WriteString("export void splat_constant_" + lanes + "(" + lanes + "* out) { *out = " + lanes + ".splat(" + literals[1] + "); }\n")
		source.WriteString("export void make_" + lanes + "(" + numbered(value+" x", count, ", ") + ", " + lanes + "* out) { *out = " + lanes + ".make(" + numbered("x", count, ", ") + "); }\n")
		source.WriteString("export void make_constant_" + lanes + "(" + lanes + "* out) { *out = " + lanes + ".make(" + strings.Join(literals, ", ") + "); }\n")
		mixed := append([]string(nil), literals...)
		mixed[0] = "x"
		mixed[count-1] = "y"
		source.WriteString("export void make_mixed_" + lanes + "(" + value + " x, " + value + " y, " + lanes + "* out) { *out = " + lanes + ".make(" + strings.Join(mixed, ", ") + "); }\n")
	}
	source.WriteString(`
u32 counter;
i32 next() { counter += 1; return cast(i32, counter); }
export void order(i32x4* out) {
    counter = 0;
    out[0] = i32x4.make(next(), 50, next(), next());
    out[1] = i32x4.make(7, next(), 8, next());
    out[2] = i32x4.make(next(), next(), next(), next());
    out[3] = i32x4.make(next() - next(), 2 + 3, -3, cast(i32, size(i32x4)));
}
`)
	program := source.String()
	runProgram(test, program, vectorScript+`
const types = `+quoted(laneTypeNames)+`;
const constants = {`+strings.Join(constants, ", ")+`};
const lane = (type, x) => isWide(type) ? BigInt(x) : x;
for (const type of types) {
  const literals = wrap(type, constants[type].map((x) => lane(type, x)));
  exports['splat_constant_' + type](OUT);
  same(get(type, OUT), new Array(laneCount(type)).fill(literals[1]), 'splat_constant_' + type);
  exports['make_constant_' + type](OUT);
  same(get(type, OUT), literals, 'make_constant_' + type);
  for (let round = 0; round < 8; round++) {
    const a = sample(type, round);
    exports['splat_' + type](a[0], OUT);
    same(get(type, OUT), new Array(laneCount(type)).fill(a[0]), 'splat_' + type);
    exports['make_' + type](...a, OUT);
    same(get(type, OUT), a, 'make_' + type);
    const mixed = literals.slice(); mixed[0] = a[1]; mixed[mixed.length - 1] = a[0];
    exports['make_mixed_' + type](a[1], a[0], OUT);
    same(get(type, OUT), mixed, 'make_mixed_' + type);
  }
}
// A small lane takes the low bits of its 32 bit value.
exports.splat_i8x16(0x17F, OUT);
same(get('i8x16', OUT), new Array(16).fill(127), 'the low 8 bits');
exports.splat_u16x8(0x12345, OUT);
same(get('u16x8', OUT), new Array(8).fill(0x2345), 'the low 16 bits');
// The arguments of make are evaluated from left to right, whichever of them are constants.
exports.order(SCRATCH);
same(get('i32x4', SCRATCH), [1, 50, 2, 3], 'constant in the middle');
same(get('i32x4', SCRATCH + 16), [7, 4, 8, 5], 'constant first');
same(get('i32x4', SCRATCH + 32), [6, 7, 8, 9], 'no constant');
same(get('i32x4', SCRATCH + 48), [-1, 5, -3, 16], 'constant expressions');
`)

	// All lanes constant: one v128.const and nothing else.
	for _, name := range []string{"make_constant_f32x4", "make_constant_i8x16", "splat_constant_u64x2"} {
		if listed := functionListing(test, program, name); listed != "local.get 0; v128.const; v128.store" {
			test.Errorf("%s: %s", name, listed)
		}
	}
	// No lane constant: the first one is splat, the others are put in.
	if listed := functionListing(test, program, "make_f32x4"); listed != "local.get 4; local.get 0; f32x4.splat; local.get 1; f32x4.replace_lane; local.get 2; f32x4.replace_lane; local.get 3; f32x4.replace_lane; v128.store" {
		test.Errorf("make_f32x4: %s", listed)
	}
	// Some lanes constant: they are one v128.const, and the others are put in.
	if listed := functionListing(test, program, "make_mixed_i32x4"); listed != "local.get 2; v128.const; local.get 0; i32x4.replace_lane; local.get 1; i32x4.replace_lane; v128.store" {
		test.Errorf("make_mixed_i32x4: %s", listed)
	}
	if listed := functionListing(test, program, "splat_u8x16"); listed != "local.get 1; local.get 0; i8x16.splat; v128.store" {
		test.Errorf("splat_u8x16: %s", listed)
	}
}

// shufflePatterns gives lane choices for a shuffle of a lane type: the first operand as it is,
// the second operand, the first reversed, both interleaved, and three scattered choices.
func shufflePatterns(lanes string) [][]int {
	count := laneCountOf(lanes)
	patterns := make([][]int, 7)
	for lane := 0; lane < count; lane++ {
		patterns[0] = append(patterns[0], lane)
		patterns[1] = append(patterns[1], count+lane)
		patterns[2] = append(patterns[2], count-1-lane)
		patterns[3] = append(patterns[3], lane/2+(lane%2)*count)
		patterns[4] = append(patterns[4], (lane*7+3)%(2*count))
		patterns[5] = append(patterns[5], (lane*5+count+1)%(2*count))
		patterns[6] = append(patterns[6], 2*count-1)
	}
	return patterns
}

func TestShuffleChoosesLanes(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	var cases []string
	for _, lanes := range laneTypeNames {
		for number, pattern := range shufflePatterns(lanes) {
			chosen := make([]string, len(pattern))
			for index, lane := range pattern {
				chosen[index] = strconv.Itoa(lane)
			}
			name := "shuffle_" + lanes + "_" + strconv.Itoa(number)
			source.WriteString("export void " + name + "(" + lanes + "* a, " + lanes + "* b, " + lanes + "* out) { *out = " + lanes + ".shuffle(*a, *b, " + strings.Join(chosen, ", ") + "); }\n")
			cases = append(cases, "{name: "+strconv.Quote(name)+", type: "+strconv.Quote(lanes)+", chosen: ["+strings.Join(chosen, ", ")+"]}")
		}
	}
	source.WriteString(`
const u32 LAST = 7;
export void constants(f32x4* a, f32x4* b, f32x4* out) { *out = f32x4.shuffle(*a, *b, LAST - 4, cast(u32, 1), 2 * 2, size(u8)); }
export void same(u16x8* a, u16x8* out) { *out = u16x8.shuffle(*a, *a, 1, 0, 3, 2, 5, 4, 7, 6); }
`)
	program := source.String()
	runProgram(test, program, vectorScript+`
const cases = [`+strings.Join(cases, ",\n")+`];
for (const item of cases) {
  for (let round = 0; round < 6; round++) {
    const a = sample(item.type, round), b = sample(item.type, round + 11);
    put(item.type, A, a); put(item.type, B, b);
    exports[item.name](A, B, OUT);
    same(get(item.type, OUT), item.chosen.map((lane) => a.concat(b)[lane]), item.name);
  }
}
put('f32x4', A, [1, 2, 3, 4]); put('f32x4', B, [5, 6, 7, 8]);
exports.constants(A, B, OUT);
same(get('f32x4', OUT), [4, 2, 5, 2], 'lane numbers that are constant expressions');
put('u16x8', A, [1, 2, 3, 4, 5, 6, 7, 8]);
exports.same(A, OUT);
same(get('u16x8', OUT), [2, 1, 4, 3, 6, 5, 8, 7], 'one vector twice');
`)
	listed := functionListing(test, program, "shuffle_f64x2_1")
	if !strings.Contains(listed, "i8x16.shuffle") {
		test.Errorf("a shuffle is not i8x16.shuffle: %s", listed)
	}
}

func castIsAllowed(from string, to string) bool {
	if from == to || from == "v128" || to == "v128" {
		return true
	}
	isSignPair := from[1:] == to[1:] && from[0] != 'f' && to[0] != 'f'
	isValueCast := (from == "f32x4" && (to == "i32x4" || to == "u32x4")) || (to == "f32x4" && (from == "i32x4" || from == "u32x4"))
	return isSignPair || isValueCast
}

func TestVectorCastsAndReinterpret(test *testing.T) {
	test.Parallel()
	all := append([]string{"v128"}, laneTypeNames...)
	var source strings.Builder
	var allowed, refused []string
	for _, from := range all {
		for _, to := range all {
			pair := from + "_" + to
			source.WriteString("export void bits_" + pair + "(" + from + "* a, " + to + "* out) { *out = " + to + ".reinterpret(*a); }\n")
			if castIsAllowed(from, to) {
				source.WriteString("export void cast_" + pair + "(" + from + "* a, " + to + "* out) { *out = cast(" + to + ", *a); }\n")
				allowed = append(allowed, "["+strconv.Quote(from)+", "+strconv.Quote(to)+"]")
			} else {
				refused = append(refused, "void f("+from+" a) { "+to+" b = ⟪cast("+to+", a)⟫; }")
			}
		}
	}
	runProgram(test, source.String(), vectorScript+`
const all = `+quoted(all)+`;
const allowed = [`+strings.Join(allowed, ", ")+`];
const bytes = (address) => Array.from(new Uint8Array(exports.memory.buffer, address, 16));
const truncated = (type, x) => {
  if (Number.isNaN(x)) return 0;
  const low = isSigned(type) ? -2147483648 : 0, high = isSigned(type) ? 2147483647 : 4294967295;
  return Math.min(high, Math.max(low, Math.trunc(x)));
};
for (let round = 0; round < ROUNDS; round++) {
  const pattern = sample('u8x16', round);
  for (const from of all) for (const to of all) {
    put('u8x16', A, pattern);
    exports['bits_' + from + '_' + to](A, OUT);
    same(bytes(OUT), pattern, to + '.reinterpret of ' + from);
  }
  for (const [from, to] of allowed) {
    const isValueCast = from !== to && isReal(from) !== isReal(to) && from !== 'v128' && to !== 'v128';
    if (!isValueCast) {
      put('u8x16', A, pattern);
      exports['cast_' + from + '_' + to](A, OUT);
      same(bytes(OUT), pattern, 'cast of ' + from + ' to ' + to + ' keeps the bits');
      continue;
    }
    const a = sample(from, round);
    put(from, A, a);
    exports['cast_' + from + '_' + to](A, OUT);
    const wanted = isReal(to) ? wrap(to, a) : wrap(to, a.map((x) => truncated(to, x)));
    same(get(to, OUT), wanted, 'cast of ' + from + ' to ' + to + ' converts every lane');
  }
}
assert.strictEqual(allowed.length, 11 + 20 + 8 + 4);
put('f32x4', A, [NaN, -1e20, 3e9, -7.9]);
exports.cast_f32x4_i32x4(A, OUT);
same(get('i32x4', OUT), [0, -2147483648, 2147483647, -7], 'NaN is 0, out of range is the end of the range, the rest goes towards zero');
exports.cast_f32x4_u32x4(A, OUT);
same(get('u32x4', OUT), [0, 0, 3000000000, 0], 'the sign of the target chooses the instruction');
put('u32x4', A, [4294967295, 1, 2147483648, 16777217]);
exports.cast_u32x4_f32x4(A, OUT);
same(get('f32x4', OUT), [4294967296, 1, 2147483648, 16777216], 'the sign of the source chooses the instruction');
exports.cast_i32x4_f32x4(A, OUT);
same(get('f32x4', OUT), [-1, 1, -2147483648, 16777216], 'the sign of the source chooses the instruction');
`)
	for _, item := range refused {
		checkErrorCase(test, errorCase{CodeInvalidCast, item + "\n"}, Options{})
	}
	if len(refused) != 121-43 {
		test.Errorf("%d casts are refused", len(refused))
	}
	listed := functionListing(test, source.String(), "cast_i8x16_u8x16")
	if listed != "local.get 1; local.get 0; v128.load; v128.store" {
		test.Errorf("a cast that keeps the bits generates code: %s", listed)
	}
}

func TestBitSelectAndTruth(test *testing.T) {
	test.Parallel()
	runProgram(test, `
export void smaller(f32x4* a, f32x4* b, f32x4* out) { *out = v128.bitselect(*a, *b, *a < *b); }
export void bits(u8x16* a, u8x16* b, i64x2* mask, u8x16* out) { *out = v128.bitselect(*a, *b, *mask); }
export void untyped(v128* a, v128* b, v128* mask, v128* out) { *out = v128.bitselect(*a, *b, *mask); }
export void clear(u16x8* a, u16x8* b, u16x8* out) { *out = v128.andnot(*a, *b); }
export i32 any(f64x2* a) { return v128.any_true(*a); }
export i32 anyBits(v128* a) { return v128.any_true(*a); }
export i32 some(i32x4* a) {
    if (v128.any_true(*a) && !i32x4.all_true(*a)) { return 1; }
    return 0;
}
export u32 count(u8[] text, u32 wanted) {
    u8x16 pattern = u8x16.splat(wanted);
    u32 found = 0;
    u32 index = 0;
    while (index + 16 <= text.length) {
        found += u32.popcnt(i8x16.bitmask(u8x16.load(&text[index]) == pattern));
        index += 16;
    }
    while (index < text.length) {
        if (text[index] == wanted) { found += 1; }
        index += 1;
    }
    return found;
}
export void clamp(f32[] values, f32 low, f32 high) {
    u32 index = 0;
    while (index + 4 <= values.length) {
        f32x4 lanes = f32x4.load(values.address + index);
        lanes = f32x4.min(f32x4.max(lanes, f32x4.splat(low)), f32x4.splat(high));
        f32x4.store(values.address + index, lanes);
        index += 4;
    }
}
`, vectorScript+`
for (let round = 0; round < ROUNDS; round++) {
  const a = sample('f32x4', round), b = sample('f32x4', round + 3);
  put('f32x4', A, a); put('f32x4', B, b);
  exports.smaller(A, B, OUT);
  same(get('f32x4', OUT), a.map((x, lane) => x < b[lane] ? x : b[lane]), 'bitselect by a comparison');
  const x = sample('u8x16', round), y = sample('u8x16', round + 1), mask = sample('u8x16', round + 2);
  put('u8x16', A, x); put('u8x16', B, y); put('u8x16', C, mask);
  exports.bits(A, B, C, OUT);
  same(get('u8x16', OUT), x.map((bits, lane) => (bits & mask[lane]) | (y[lane] & ~mask[lane] & 255)), 'bitselect bit by bit');
  exports.untyped(A, B, C, OUT);
  same(get('u8x16', OUT), x.map((bits, lane) => (bits & mask[lane]) | (y[lane] & ~mask[lane] & 255)), 'bitselect of v128');
  const p = sample('u16x8', round), q = sample('u16x8', round + 1);
  put('u16x8', A, p); put('u16x8', B, q);
  exports.clear(A, B, OUT);
  same(get('u16x8', OUT), p.map((bits, lane) => bits & ~q[lane] & 65535), 'andnot');
}
put('f64x2', A, [0, 0]);
assert.strictEqual(exports.any(A), 0);
assert.strictEqual(exports.anyBits(A), 0);
put('f64x2', A, [0, -0]);
assert.strictEqual(exports.any(A), 1, 'any_true looks at bits, and -0.0 has one');
assert.strictEqual(exports.anyBits(A), 1);
put('i32x4', A, [0, 0, 0, 0]);
assert.strictEqual(exports.some(A), 0);
put('i32x4', A, [0, 0, 4, 0]);
assert.strictEqual(exports.some(A), 1);
put('i32x4', A, [1, 2, 4, 8]);
assert.strictEqual(exports.some(A), 0);
const text = new Uint8Array(exports.memory.buffer, SCRATCH, 100);
for (let index = 0; index < 100; index++) text[index] = index % 7 === 0 ? 65 : 66 + index % 3;
for (const length of [0, 1, 15, 16, 17, 32, 33, 100]) {
  assert.strictEqual(exports.count(SCRATCH, length, 65), Array.from(text.slice(0, length)).filter((byte) => byte === 65).length, 'count over ' + length);
}
const values = new Float32Array(exports.memory.buffer, SCRATCH + 128, 8);
values.set([-5, 0.5, 2, 9, 1, NaN, -0.25, 1.5]);
exports.clamp(SCRATCH + 128, 8, 0, 1.5);
same(Array.from(values), [0, 0.5, 1.5, 1.5, 1, NaN, 0, 1.5], 'clamp');
`)
}
