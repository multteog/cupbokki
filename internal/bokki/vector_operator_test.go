package bokki

import (
	"strconv"
	"strings"
	"testing"
)

type vectorOperator struct {
	symbol string
	word   string
}

var vectorBinaryOperators = []vectorOperator{
	{"+", "add"}, {"-", "sub"}, {"*", "mul"}, {"/", "div"}, {"%", "rem"}, {"&", "and"}, {"|", "or"}, {"^", "xor"},
	{"==", "eq"}, {"!=", "ne"}, {"<", "lt"}, {"<=", "le"}, {">", "gt"}, {">=", "ge"},
}

func isComparisonWord(word string) bool {
	switch word {
	case "eq", "ne", "lt", "le", "gt", "ge":
		return true
	}
	return false
}

// operatorApplies states the operator table, on its own: "+ -" for
// every lane type, "*" except for 8 bit lanes, "/" for real lanes, "& | ^ ~ << >>" for integer
// lanes, and the comparisons WebAssembly has, which leaves out the ordering of unsigned 64 bit lanes.
func operatorApplies(word string, lanes string) bool {
	isReal := hasRealLanesNamed(lanes)
	switch word {
	case "add", "sub", "eq", "ne":
		return true
	case "mul":
		return laneBitsOf(lanes) != 8
	case "div":
		return isReal
	case "rem":
		return false
	case "and", "or", "xor", "not", "shl", "shr":
		return !isReal
	case "neg":
		return !isUnsignedNamed(lanes)
	}
	return lanes != "u64x2"
}

func TestVectorOperatorsComputeLikeJavaScript(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	var cases []string
	addCase := func(name string, lanes string, word string, form string, result string) {
		cases = append(cases, "{name: "+strconv.Quote(name)+", type: "+strconv.Quote(lanes)+", word: "+strconv.Quote(word)+", form: "+strconv.Quote(form)+", result: "+strconv.Quote(result)+"}")
	}
	for _, lanes := range laneTypeNames {
		for _, operator := range vectorBinaryOperators {
			if !operatorApplies(operator.word, lanes) {
				continue
			}
			result := lanes
			if isComparisonWord(operator.word) {
				result = maskNameOf(lanes)
			}
			name := operator.word + "_" + lanes
			source.WriteString("export void " + name + "(" + lanes + "* a, " + lanes + "* b, " + result + "* out) { *out = *a " + operator.symbol + " *b; }\n")
			addCase(name, lanes, operator.word, "binary", result)
			if isComparisonWord(operator.word) {
				continue
			}
			source.WriteString("export void " + name + "_memory(" + lanes + "* a, " + lanes + "* b) { *a " + operator.symbol + "= *b; }\n")
			addCase(name+"_memory", lanes, operator.word, "compound", lanes)
			source.WriteString("export void " + name + "_local(" + lanes + "* a, " + lanes + "* b) { " + lanes + " v = *a; v " + operator.symbol + "= *b; *a = v; }\n")
			addCase(name+"_local", lanes, operator.word, "compound", lanes)
		}
		if operatorApplies("shl", lanes) {
			for _, shift := range []vectorOperator{{"<<", "shl"}, {">>", "shr"}} {
				name := shift.word + "_" + lanes
				source.WriteString("export void " + name + "(" + lanes + "* a, u32 count, " + lanes + "* out) { *out = *a " + shift.symbol + " count; }\n")
				addCase(name, lanes, shift.word, "shift", lanes)
				source.WriteString("export void " + name + "_three(" + lanes + "* a, " + lanes + "* out) { *out = *a " + shift.symbol + " 3; }\n")
				addCase(name+"_three", lanes, shift.word, "shiftThree", lanes)
				source.WriteString("export void " + name + "_assign(" + lanes + "* a, u32 count) { *a " + shift.symbol + "= count; }\n")
				addCase(name+"_assign", lanes, shift.word, "shiftAssign", lanes)
			}
			source.WriteString("export void not_" + lanes + "(" + lanes + "* a, " + lanes + "* out) { *out = ~*a; }\n")
			addCase("not_"+lanes, lanes, "not", "unary", lanes)
		}
		if operatorApplies("neg", lanes) {
			source.WriteString("export void neg_" + lanes + "(" + lanes + "* a, " + lanes + "* out) { *out = -*a; }\n")
			addCase("neg_"+lanes, lanes, "neg", "unary", lanes)
		}
	}
	runProgram(test, source.String(), vectorScript+`
const cases = [`+strings.Join(cases, ",\n")+`];
const truth = (type, holds) => (x, y) => laneBits(type) === 64 ? (holds(x, y) ? -1n : 0n) : (holds(x, y) ? -1 : 0);
const reference = {
  add: (type) => (x, y) => x + y,
  sub: (type) => (x, y) => x - y,
  mul: (type) => laneBits(type) === 32 && !isReal(type) ? Math.imul : (x, y) => x * y,
  div: (type) => (x, y) => x / y,
  and: (type) => (x, y) => x & y,
  or: (type) => (x, y) => x | y,
  xor: (type) => (x, y) => x ^ y,
  eq: (type) => truth(type, (x, y) => x === y),
  ne: (type) => truth(type, (x, y) => x !== y),
  lt: (type) => truth(type, (x, y) => x < y),
  le: (type) => truth(type, (x, y) => x <= y),
  gt: (type) => truth(type, (x, y) => x > y),
  ge: (type) => truth(type, (x, y) => x >= y),
  not: (type) => (x) => ~x,
  neg: (type) => (x) => -x,
};
const shifted = (type, word, count) => (x) => {
  const by = count % laneBits(type);
  if (isWide(type)) return word === 'shl' ? x << BigInt(by) : x >> BigInt(by);
  if (word === 'shl') return x << by;
  return isSigned(type) ? x >> by : x >>> by;
};
let checks = 0;
for (const item of cases) {
  const type = item.type;
  assert.strictEqual(typeof exports[item.name], 'function', item.name);
  for (let round = 0; round < ROUNDS; round++) {
    const a = sample(type, round), b = sample(type, round + 5);
    put(type, A, a);
    put(type, B, b);
    const counts = [0, 1, 3, laneBits(type) - 1, laneBits(type), laneBits(type) + 5, 255, 4294967295];
    switch (item.form) {
      case 'binary':
        exports[item.name](A, B, OUT);
        same(get(item.result, OUT), wrap(item.result, a.map((x, lane) => reference[item.word](type)(x, b[lane]))), item.name);
        same(get(type, A), a, item.name + ' leaves its operand');
        break;
      case 'compound':
        exports[item.name](A, B);
        same(get(type, A), wrap(type, a.map((x, lane) => reference[item.word](type)(x, b[lane]))), item.name);
        same(get(type, B), b, item.name + ' leaves its operand');
        break;
      case 'unary':
        exports[item.name](A, OUT);
        same(get(type, OUT), wrap(type, a.map(reference[item.word](type))), item.name);
        break;
      case 'shift':
        for (const count of counts) {
          exports[item.name](A, count, OUT);
          same(get(type, OUT), wrap(type, a.map(shifted(type, item.word, count))), item.name + ' by ' + count);
        }
        break;
      case 'shiftThree':
        exports[item.name](A, OUT);
        same(get(type, OUT), wrap(type, a.map(shifted(type, item.word, 3))), item.name);
        break;
      case 'shiftAssign':
        for (const count of counts) {
          put(type, A, a);
          exports[item.name](A, count);
          same(get(type, A), wrap(type, a.map(shifted(type, item.word, count))), item.name + ' by ' + count);
        }
        break;
      default:
        assert.fail(item.form);
    }
    checks++;
  }
}
assert.ok(checks > 4000, 'only ' + checks + ' checks ran');
// The comparison of reals is false for NaN in every lane, except "!=".
put('f32x4', A, [NaN, 1, NaN, -0]);
put('f32x4', B, [NaN, NaN, 2, 0]);
exports.eq_f32x4(A, B, OUT);
same(get('i32x4', OUT), [0, 0, 0, -1], 'eq with NaN');
exports.ne_f32x4(A, B, OUT);
same(get('i32x4', OUT), [-1, -1, -1, 0], 'ne with NaN');
exports.le_f32x4(A, B, OUT);
same(get('i32x4', OUT), [0, 0, 0, -1], 'le with NaN');
// Rule 4: the same bits compare and shift by the sign of the lane type.
put('u8x16', A, new Array(16).fill(200));
put('u8x16', B, new Array(16).fill(100));
exports.gt_u8x16(A, B, OUT);
same(get('i8x16', OUT), new Array(16).fill(-1), '200 > 100 as u8');
exports.gt_i8x16(A, B, OUT);
same(get('i8x16', OUT), new Array(16).fill(0), '-56 > 100 as i8');
exports.shr_u8x16(A, 1, OUT);
same(get('u8x16', OUT), new Array(16).fill(100), 'u8x16 >> is shr_u');
exports.shr_i8x16(A, 1, OUT);
same(get('u8x16', OUT), new Array(16).fill(228), 'i8x16 >> is shr_s');
`)
}

func TestVectorOperatorInstructions(test *testing.T) {
	source := `
export void f(u8x16* a, u8x16* b, i16x8* c, f64x2* d, i64x2* e) {
    *a = *a >> 2;
    *a = *a + *b & ~*b;
    *c = -*c * *c;
    *d = *d / -*d;
    *e = cast(i64x2, *e <= *e) ^ *e;
}
`
	listed := functionListing(test, source, "f")
	for _, wanted := range []string{"i8x16.shr_u", "i8x16.add", "v128.not", "v128.and", "i16x8.neg", "i16x8.mul", "f64x2.neg", "f64x2.div", "i64x2.le_s", "v128.xor"} {
		if !strings.Contains(listed, wanted) {
			test.Errorf("%s is missing in: %s", wanted, listed)
		}
	}
}

// Every lane of every lane type is read and written: in a local, through a pointer, in a
// global, and as part of a value that is no place.
func TestLanesAreReadAndWritten(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	for _, lanes := range laneTypeNames {
		value := laneValueNameOf(lanes)
		source.WriteString(lanes + " global_" + lanes + ";\n")
		source.WriteString("export void keep_" + lanes + "(" + lanes + "* p) { global_" + lanes + " = *p; }\n")
		source.WriteString("export void show_" + lanes + "(" + lanes + "* p) { *p = global_" + lanes + "; }\n")
		for lane := 0; lane < laneCountOf(lanes); lane++ {
			suffix := lanes + "_" + strconv.Itoa(lane)
			index := "[" + strconv.Itoa(lane) + "]"
			source.WriteString("export " + value + " local_get_" + suffix + "(" + lanes + "* p) { " + lanes + " v = *p; return v" + index + "; }\n")
			source.WriteString("export " + value + " memory_get_" + suffix + "(" + lanes + "* p) { return (*p)" + index + "; }\n")
			source.WriteString("export " + value + " global_get_" + suffix + "() { return global_" + lanes + index + "; }\n")
			source.WriteString("export " + value + " value_get_" + suffix + "(" + lanes + "* p) { return (*p + *p)" + index + "; }\n")
			source.WriteString("export void local_set_" + suffix + "(" + lanes + "* p, " + value + " x) { " + lanes + " v = *p; v" + index + " = x; *p = v; }\n")
			source.WriteString("export void memory_set_" + suffix + "(" + lanes + "* p, " + value + " x) { p[0]" + index + " = x; }\n")
			source.WriteString("export void global_set_" + suffix + "(" + value + " x) { global_" + lanes + index + " = x; }\n")
			source.WriteString("export void local_add_" + suffix + "(" + lanes + "* p, " + value + " x) { " + lanes + " v = *p; v" + index + " += x; *p = v; }\n")
			source.WriteString("export void memory_add_" + suffix + "(" + lanes + "* p, " + value + " x) { (*p)" + index + " += x; }\n")
			source.WriteString("export void global_add_" + suffix + "(" + value + " x) { global_" + lanes + index + " += x; }\n")
		}
	}
	runProgram(test, source.String(), vectorScript+`
const types = `+quoted(laneTypeNames)+`;
// What JavaScript sees of a lane: u32 lanes arrive as signed numbers, u64 lanes as signed BigInt.
const seen = (type, x) => isReal(type) ? x : isWide(type) ? BigInt.asIntN(64, x) : x | 0;
// What a 32 bit argument becomes when it is stored into a narrower lane.
const stored = (type, x) => wrap(type, [x])[0];
for (const type of types) {
  for (let round = 0; round < 6; round++) {
    const a = sample(type, round), fresh = sample(type, round + 9);
    for (let lane = 0; lane < laneCount(type); lane++) {
      const suffix = type + '_' + lane;
      const x = fresh[lane];
      const changed = a.slice(); changed[lane] = x;
      const added = wrap(type, a.map((old, at) => at === lane ? old + x : old));

      put(type, A, a);
      same(exports['local_get_' + suffix](A), seen(type, a[lane]), 'local_get_' + suffix);
      same(exports['memory_get_' + suffix](A), seen(type, a[lane]), 'memory_get_' + suffix);
      same(exports['value_get_' + suffix](A), seen(type, wrap(type, [a[lane] + a[lane]])[0]), 'value_get_' + suffix);
      exports['keep_' + type](A);
      same(exports['global_get_' + suffix](), seen(type, a[lane]), 'global_get_' + suffix);

      exports['local_set_' + suffix](A, x);
      same(get(type, A), changed, 'local_set_' + suffix);
      put(type, A, a);
      exports['memory_set_' + suffix](A, x);
      same(get(type, A), changed, 'memory_set_' + suffix);
      exports['global_set_' + suffix](x);
      exports['show_' + type](OUT);
      same(get(type, OUT), changed, 'global_set_' + suffix);

      put(type, A, a);
      exports['local_add_' + suffix](A, x);
      same(get(type, A), added, 'local_add_' + suffix);
      put(type, A, a);
      exports['memory_add_' + suffix](A, x);
      same(get(type, A), added, 'memory_add_' + suffix);
      put(type, A, a);
      exports['keep_' + type](A);
      exports['global_add_' + suffix](x);
      exports['show_' + type](OUT);
      same(get(type, OUT), added, 'global_add_' + suffix);
    }
  }
}
// A small lane takes the low bits of the 32 bit value, and reads back with the sign of its type.
put('i8x16', A, new Array(16).fill(0));
exports.local_set_i8x16_3(A, 0x1F0);
assert.strictEqual(exports.local_get_i8x16_3(A), -16);
assert.strictEqual(exports.memory_get_i8x16_3(A), -16);
put('u8x16', A, new Array(16).fill(0));
exports.global_set_u8x16_15(0x1F0);
assert.strictEqual(exports.global_get_u8x16_15(), 240);
put('u16x8', A, new Array(8).fill(0));
exports.memory_set_u16x8_7(A, 0x1FFFE);
assert.strictEqual(exports.local_get_u16x8_7(A), 65534);
put('i16x8', A, new Array(8).fill(0));
exports.local_set_i16x8_0(A, 0x18000);
assert.strictEqual(exports.memory_get_i16x8_0(A), -32768);
`)
}

// The right side of a lane assignment is evaluated before the vector is read again, so a call
// that changes the same global vector is not undone.
func TestLaneAssignmentKeepsWhatTheValueChanges(test *testing.T) {
	test.Parallel()
	runProgram(test, `
i32x4 state;
i32 bump() { state[0] = state[0] + 100; return 7; }
export void run(i32x4* out) {
    state = i32x4.make(1, 2, 3, 4);
    state[2] = bump();
    state[3] += bump();
    *out = state;
}
`, vectorScript+`
exports.run(OUT);
same(get('i32x4', OUT), [201, 2, 7, 11], 'lanes');
`)
}
