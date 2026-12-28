package bokki

import (
	"strings"
	"testing"
)

// reductionProgram writes, for every lane type, the exported functions the test of the
// reductions, of T.lane and of T.select calls.
func reductionProgram() string {
	var program strings.Builder
	for _, name := range laneTypeNames {
		value := laneValueNameOf(name)
		mask := maskNameOf(name)
		// WebAssembly orders 64 bit lanes as signed numbers only.
		comparison := "<"
		if name == "u64x2" {
			comparison = "!="
		}
		program.WriteString("export " + value + " add_" + name + "(" + name + "* a) { return " + name + ".reduce_add(*a); }\n")
		program.WriteString("export " + value + " min_" + name + "(" + name + "* a) { return " + name + ".reduce_min(*a); }\n")
		program.WriteString("export " + value + " max_" + name + "(" + name + "* a) { return " + name + ".reduce_max(*a); }\n")
		program.WriteString("export " + value + " lane_" + name + "(" + name + "* a, u32 index) { return " + name + ".lane(*a, index); }\n")
		program.WriteString("export " + value + " signed_lane_" + name + "(" + name + "* a, i32 index) { " + name + " held = *a; return " + name + ".lane(held, index); }\n")
		program.WriteString("export " + value + " fixed_lane_" + name + "(" + name + "* a) { return " + name + ".lane(*a, 1) ; }\n")
		program.WriteString("export " + value + " wrapped_lane_" + name + "(" + name + "* a) { return " + name + ".lane(*a, 33) ; }\n")
		program.WriteString("export void select_" + name + "(" + name + "* a, " + name + "* b, " + mask + "* mask, " + name + "* out) { *out = " + name + ".select(*a, *b, *mask); }\n")
		program.WriteString("export void smaller_" + name + "(" + name + "* a, " + name + "* b, " + name + "* out) { *out = " + name + ".select(*a, *b, *a " + comparison + " *b); }\n")
	}
	return program.String()
}

const reductionScript = `
const f = Math.fround;
const fold = (lanes, combine) => { let level = lanes; while (level.length > 1) { const next = []; for (let at = 0; at < level.length; at += 2) next.push(combine(level[at], level[at + 1])); level = next; } return level[0]; };
const asResult = (type, x) => {
  if (isReal(type)) return x;
  if (isWide(type)) return isSigned(type) ? BigInt.asIntN(64, x) : BigInt.asUintN(64, x);
  return isSigned(type) ? x | 0 : x >>> 0;
};
const fromExport = (type, x) => {
  if (isReal(type)) return x;
  if (isWide(type)) return isSigned(type) ? BigInt.asIntN(64, x) : BigInt.asUintN(64, x);
  return isSigned(type) ? x | 0 : x >>> 0;
};
const sum = (type, lanes) => {
  if (type === 'f32x4') return fold(lanes, (x, y) => f(x + y));
  if (type === 'f64x2') return lanes[0] + lanes[1];
  if (isWide(type)) return asResult(type, lanes[0] + lanes[1]);
  return asResult(type, lanes.reduce((x, y) => x + y, 0));
};
const least = (x, y) => Number.isNaN(x) || Number.isNaN(y) ? NaN : x === 0 && y === 0 ? (Object.is(x, -0) || Object.is(y, -0) ? -0 : 0) : (x < y ? x : y);
const most = (x, y) => Number.isNaN(x) || Number.isNaN(y) ? NaN : x === 0 && y === 0 ? (Object.is(x, 0) || Object.is(y, 0) ? 0 : -0) : (x > y ? x : y);
const sameNumber = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ': found ' + String(found) + ', wanted ' + String(wanted));
for (const type of types) {
  for (let round = 0; round < ROUNDS; round++) {
    const a = sample(type, round), b = sample(type, round + 5);
    put(type, A, a); put(type, B, b);
    const label = type + ' ' + String(a);
    sameNumber(fromExport(type, exports['add_' + type](A)), sum(type, a), 'reduce_add ' + label);
    sameNumber(fromExport(type, exports['min_' + type](A)), isReal(type) ? fold(a, least) : a.reduce((x, y) => x < y ? x : y), 'reduce_min ' + label);
    sameNumber(fromExport(type, exports['max_' + type](A)), isReal(type) ? fold(a, most) : a.reduce((x, y) => x > y ? x : y), 'reduce_max ' + label);
    for (const index of [0, 1, 2, 3, 5, 7, 15, 16, 17, 31, 64, 255, 256, 0x7fffffff, 0xffffffff]) {
      const wanted = a[index % laneCount(type)];
      sameNumber(fromExport(type, exports['lane_' + type](A, index)), wanted, 'lane ' + index + ' of ' + label);
      sameNumber(fromExport(type, exports['signed_lane_' + type](A, index | 0)), wanted, 'lane ' + (index | 0) + ' of ' + label);
    }
    sameNumber(fromExport(type, exports['fixed_lane_' + type](A)), a[1], 'lane 1 of ' + label);
    sameNumber(fromExport(type, exports['wrapped_lane_' + type](A)), a[33 % laneCount(type)], 'lane 33 of ' + label);
    const maskType = maskOf(type);
    const chosen = a.map(() => random() % 2 === 0);
    put(maskType, C, chosen.map((isSet) => isWide(maskType) ? (isSet ? -1n : 0n) : (isSet ? -1 : 0)));
    exports['select_' + type](A, B, C, OUT);
    same(get(type, OUT), a.map((x, lane) => chosen[lane] ? x : b[lane]), 'select ' + label);
    exports['smaller_' + type](A, B, OUT);
    same(get(type, OUT), a.map((x, lane) => (type === 'u64x2' ? x !== b[lane] : x < b[lane]) ? x : b[lane]), 'select by comparison ' + label);
  }
}
`

func TestVectorReductionsLanesAndSelect(test *testing.T) {
	runProgram(test, reductionProgram(), "const types = "+quoted(laneTypeNames)+";\n"+vectorScript+reductionScript)
}

func TestVectorReductionListings(test *testing.T) {
	source := `
export f32 sum(f32x4* v) { return f32x4.reduce_add(*v); }
export u32 bytes(u8x16* v) { return u8x16.reduce_add(*v); }
export i64 wide(i64x2* v) { return i64x2.reduce_min(*v); }
export f32 pick(f32x4* v, u32 index) { return f32x4.lane(*v, index); }
export i32 small(i8x16* v, u32 index) { return i8x16.lane(*v, index); }
export f32 fixed(f32x4* v) { return f32x4.lane(*v, 6); }
export void choose(f32x4* a, f32x4* b) { *a = f32x4.select(*a, *b, *a < *b); }
`
	expectListings(test, listingsOf(test, source, Options{}), map[string]string{
		"sum":    "local.get 0; v128.load; local.tee 1; local.get 1; local.get 1; i8x16.shuffle; f32x4.add; local.tee 1; local.get 1; local.get 1; i8x16.shuffle; f32x4.add; f32x4.extract_lane",
		"bytes":  "local.get 0; v128.load; i16x8.extadd_pairwise_i8x16_u; i32x4.extadd_pairwise_i16x8_u; local.tee 1; local.get 1; local.get 1; i8x16.shuffle; i32x4.add; local.tee 1; local.get 1; local.get 1; i8x16.shuffle; i32x4.add; i32x4.extract_lane",
		"wide":   "local.get 0; v128.load; local.tee 1; i64x2.extract_lane; local.get 1; i64x2.extract_lane; local.get 1; i64x2.extract_lane; local.get 1; i64x2.extract_lane; i64.lt_s; select",
		"pick":   "local.get 0; v128.load; local.get 1; i32.const 3; i32.and; i32.const 2; i32.shl; i8x16.splat; v128.const; i8x16.add; i8x16.swizzle; f32x4.extract_lane",
		"small":  "local.get 0; v128.load; local.get 1; i32.const 15; i32.and; i8x16.splat; i8x16.swizzle; i8x16.extract_lane_s",
		"fixed":  "local.get 0; v128.load; f32x4.extract_lane",
		"choose": "local.get 0; local.get 0; v128.load; local.get 1; v128.load; local.get 0; v128.load; local.get 1; v128.load; f32x4.lt; v128.bitselect; v128.store",
	})
}

func TestVectorReductionErrors(test *testing.T) {
	cases := []struct {
		source  string
		code    string
		message string
	}{
		{"export void f(f32x4* p) { f32 x = f32x4.reduce_add(*p, *p); }", CodeArgumentCount, "'f32x4.reduce_add' takes 1 argument, but 2 were given"},
		{"export void f(i32x4* p) { f32 x = f32x4.reduce_min(*p); }", CodeTypeMismatch, ""},
		{"export void f(f32x4* p) { i32 x = f32x4.reduce_max(*p); }", CodeTypeMismatch, ""},
		{"export void f(f32x4* p, f32 index) { f32 x = f32x4.lane(*p, index); }", CodeIndexType, "argument 2 of 'f32x4.lane' has type i32 or u32, not f32"},
		{"export void f(f32x4* p) { f32 x = f32x4.lane(*p); }", CodeArgumentCount, "'f32x4.lane' takes 2 arguments, but 1 were given"},
		{"export void f(f32x4* p) { *p = f32x4.select(*p, *p, *p); }", CodeTypeMismatch, "argument 3 of 'f32x4.select' has type f32x4, expected i32x4"},
		{"export void f(u32x4* p, i32x4* q) { *p = u32x4.select(*p, *q, *q); }", CodeTypeMismatch, "argument 2 of 'u32x4.select' has type i32x4, expected u32x4"},
		{"export void f(v128* p) { *p = v128.select(*p, *p, *p); }", CodeUnknownBuiltin, "there is no built-in function 'v128.select'"},
		{"export void f(v128* p) { u32 x = v128.reduce_add(*p); }", CodeUnknownBuiltin, "there is no built-in function 'v128.reduce_add'"},
		{"export void f(v128* p) { u32 x = v128.lane(*p, 1); }", CodeUnknownBuiltin, "there is no built-in function 'v128.lane'"},
	}
	for _, item := range cases {
		_, found := Compile([]byte(item.source), Options{})
		isWanted := len(found) != 0 && found[0].Code == item.code && (item.message == "" || found[0].Message == item.message)
		if !isWanted {
			test.Errorf("%s\nfound %s\nwanted %s: %s", item.source, describeDiagnostics(found), item.code, item.message)
		}
	}
}
