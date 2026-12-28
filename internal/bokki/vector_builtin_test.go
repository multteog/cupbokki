package bokki

import (
	"strconv"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func isRelaxedRow(row *vectorBuiltin) bool {
	instruction, _ := wasm.Describe(row.opcode)
	return instruction.Relaxed
}

// rowProgram writes one exported function for every row of the vector built-in table that is
// (or is not) relaxed, and the JavaScript description of the rows.
func rowProgram(relaxed bool) (source string, rows string) {
	var program strings.Builder
	var described []string
	for index := range vectorBuiltinTable {
		row := &vectorBuiltinTable[index]
		if isRelaxedRow(row) != relaxed {
			continue
		}
		parameters, parameterCount, result := row.signature()
		name := "row_" + strconv.Itoa(index)
		namespace := kindTable[row.namespace].name
		var declared, passed, types []string
		for position := 0; position < parameterCount; position++ {
			letter := string(rune('a' + position))
			declared = append(declared, kindTable[parameters[position]].name+"* "+letter)
			passed = append(passed, "*"+letter)
			types = append(types, kindTable[parameters[position]].name)
		}
		call := namespace + "." + row.name + "(" + strings.Join(passed, ", ") + ")"
		resultName := kindTable[result].name
		if plainType(result).isVector() {
			program.WriteString("export void " + name + "(" + strings.Join(declared, ", ") + ", " + resultName + "* out) { *out = " + call + "; }\n")
		} else {
			program.WriteString("export " + resultName + " " + name + "(" + strings.Join(declared, ", ") + ") { return " + call + "; }\n")
		}
		described = append(described, "{export: "+strconv.Quote(name)+", name: "+strconv.Quote(row.name)+", namespace: "+strconv.Quote(namespace)+", parameters: "+quoted(types)+", result: "+strconv.Quote(resultName)+"}")
	}
	return program.String(), "[" + strings.Join(described, ",\n") + "]"
}

// rowReferences computes in JavaScript what every built-in of the table has to give. A
// reference takes the row and the lanes of the arguments and returns the lanes of the result,
// or a number when the result is no vector.
const rowReferences = `
const saturate = (type, x) => {
  const bits = laneBits(type);
  const low = isSigned(type) ? -(2 ** (bits - 1)) : 0;
  const high = isSigned(type) ? 2 ** (bits - 1) - 1 : 2 ** bits - 1;
  return Math.min(high, Math.max(low, x));
};
const nearest = (x) => {
  if (!Number.isFinite(x) || x === 0) return x;
  const below = Math.floor(x), part = x - below;
  const rounded = part < 0.5 ? below : part > 0.5 ? below + 1 : (below % 2 === 0 ? below : below + 1);
  return rounded === 0 && x < 0 ? -0 : rounded;
};
const truncateSaturated = (type, x) => Number.isNaN(x) ? 0 : saturate(type, Math.trunc(x));
const isNegativeLane = (type, x) => wrap(maskOf(type), [x])[0] < 0;
const half = (row, lanes, high) => { const count = lanes.length / 2; return high ? lanes.slice(count) : lanes.slice(0, count); };
const widen = (row, x) => isWide(row.namespace) ? BigInt(x) : x;
const pairs = (lanes, combine) => lanes.filter((_, at) => at % 2 === 0).map((_, at) => combine(lanes[2 * at], lanes[2 * at + 1], at));
const lanewise = (apply) => (row, a, b, c) => a.map((x, lane) => apply(x, b && b[lane], c && c[lane], row));
const references = {
  abs: lanewise((x) => x < 0 ? -x : (Object.is(x, -0) ? 0 : x)),
  neg: lanewise((x) => -x),
  popcnt: lanewise((x) => { let count = 0; for (let bit = 0; bit < 8; bit++) count += (x >> bit) & 1; return count; }),
  sqrt: lanewise(Math.sqrt),
  ceil: lanewise(Math.ceil),
  floor: lanewise(Math.floor),
  trunc: lanewise(Math.trunc),
  nearest: lanewise(nearest),
  add_sat: lanewise((x, y, _, row) => saturate(row.namespace, x + y)),
  sub_sat: lanewise((x, y, _, row) => saturate(row.namespace, x - y)),
  min: lanewise((x, y, _, row) => isReal(row.namespace) ? Math.min(x, y) : (x < y ? x : y)),
  max: lanewise((x, y, _, row) => isReal(row.namespace) ? Math.max(x, y) : (x > y ? x : y)),
  pmin: lanewise((x, y) => y < x ? y : x),
  pmax: lanewise((x, y) => x < y ? y : x),
  avgr: lanewise((x, y) => (x + y + 1) >> 1),
  q15mulr_sat: lanewise((x, y) => saturate('i16x8', (x * y + 0x4000) >> 15)),
  swizzle: (row, a, s) => s.map((index) => (index & 0xFF) < 16 ? a[index & 0xFF] : 0),
  all_true: (row, a) => a.every((x) => x != 0) ? 1 : 0,
  bitmask: (row, a) => a.reduce((bits, x, lane) => bits | (isNegativeLane(row.parameters[0], x) ? 1 << lane : 0), 0),
  extend_low: (row, a) => half(row, a, false).map((x) => widen(row, x)),
  extend_high: (row, a) => half(row, a, true).map((x) => widen(row, x)),
  extadd_pairwise: (row, a) => pairs(a, (x, y) => x + y),
  promote_low: (row, a) => [a[0], a[1]],
  demote_zero: (row, a) => [a[0], a[1], 0, 0],
  trunc_sat_zero: (row, a) => [truncateSaturated(row.namespace, a[0]), truncateSaturated(row.namespace, a[1]), 0, 0],
  convert_low: (row, a) => [a[0], a[1]],
  narrow: (row, a, b) => a.concat(b).map((x) => saturate(row.namespace, x)),
  extmul_low: (row, a, b) => half(row, a, false).map((x, lane) => isWide(row.namespace) ? BigInt(x) * BigInt(b[lane]) : x * b[lane]),
  extmul_high: (row, a, b) => half(row, a, true).map((x, lane) => isWide(row.namespace) ? BigInt(x) * BigInt(half(row, b, true)[lane]) : x * half(row, b, true)[lane]),
  dot: (row, a, b) => pairs(a, (x, y, at) => x * b[2 * at] + y * b[2 * at + 1]),

  relaxed_swizzle: (row, a, s) => s.map((index) => a[index]),
  relaxed_trunc: (row, a) => a.map(Math.trunc),
  relaxed_trunc_zero: (row, a) => [Math.trunc(a[0]), Math.trunc(a[1]), 0, 0],
  relaxed_madd: lanewise((x, y, z) => x * y + z),
  relaxed_nmadd: lanewise((x, y, z) => -(x * y) + z),
  relaxed_laneselect: lanewise((x, y, mask) => mask ? x : y),
  relaxed_min: lanewise((x, y) => Math.min(x, y)),
  relaxed_max: lanewise((x, y) => Math.max(x, y)),
  relaxed_q15mulr: lanewise((x, y) => (x * y + 0x4000) >> 15),
  relaxed_dot: (row, a, b) => pairs(a, (x, y, at) => x * b[2 * at] + y * b[2 * at + 1]),
  relaxed_dot_add: (row, a, b, c) => c.map((sum, lane) => sum + a[4 * lane] * b[4 * lane] + a[4 * lane + 1] * b[4 * lane + 1] + a[4 * lane + 2] * b[4 * lane + 2] + a[4 * lane + 3] * b[4 * lane + 3]),
};
const addresses = [A, B, C];
const checkRow = (row, inputs) => {
  inputs.forEach((lanes, position) => put(row.parameters[position], addresses[position], lanes));
  const reference = references[row.name];
  assert.ok(reference, 'no reference for ' + row.name);
  const wanted = reference(row, ...inputs);
  const label = row.namespace + '.' + row.name + '(' + inputs.map((lanes) => '[' + lanes + ']').join(', ') + ')';
  if (shapes[row.result]) {
    exports[row.export](...addresses.slice(0, inputs.length), OUT);
    same(get(row.result, OUT), wrap(row.result, wanted), label);
  } else {
    same(exports[row.export](...addresses.slice(0, inputs.length)), wanted, label);
  }
};
`

func TestEveryVectorBuiltinRowComputesLikeJavaScript(test *testing.T) {
	test.Parallel()
	source, rows := rowProgram(false)
	runProgram(test, source, vectorScript+rowReferences+`
const rows = `+rows+`;
assert.ok(rows.length > 100);
for (const row of rows) {
  for (let round = 0; round < ROUNDS; round++) {
    checkRow(row, row.parameters.map((type, position) => sample(type, round + 3 * position)));
  }
  // The same vector in every argument, and vectors of one repeated lane.
  for (let round = 0; round < 8; round++) {
    const first = sample(row.parameters[0], round);
    if (row.parameters.every((type) => type === row.parameters[0])) checkRow(row, row.parameters.map(() => first));
    checkRow(row, row.parameters.map((type) => wrap(type, new Array(laneCount(type)).fill(edges(type)[round]))));
  }
}
// Edges that the random rounds may miss, stated outright.
const byName = (namespace, name, first) => rows.find((row) => row.namespace === namespace && row.name === name && (!first || row.parameters[0] === first));
const run = (namespace, name, inputs, first) => {
  const row = byName(namespace, name, first);
  inputs.forEach((lanes, position) => put(row.parameters[position], addresses[position], lanes));
  if (!shapes[row.result]) return exports[row.export](...addresses.slice(0, inputs.length));
  exports[row.export](...addresses.slice(0, inputs.length), OUT);
  return get(row.result, OUT);
};
const fill = (type, lane) => new Array(laneCount(type)).fill(lane);
same(run('i8x16', 'add_sat', [fill('i8x16', 100), fill('i8x16', 100)]), fill('i8x16', 127), 'signed saturation up');
same(run('i8x16', 'sub_sat', [fill('i8x16', -100), fill('i8x16', 100)]), fill('i8x16', -128), 'signed saturation down');
same(run('u8x16', 'add_sat', [fill('u8x16', 200), fill('u8x16', 100)]), fill('u8x16', 255), 'unsigned saturation up');
same(run('u8x16', 'sub_sat', [fill('u8x16', 100), fill('u8x16', 200)]), fill('u8x16', 0), 'unsigned saturation down');
same(run('u16x8', 'add_sat', [fill('u16x8', 65000), fill('u16x8', 1000)]), fill('u16x8', 65535), 'u16 saturation');
same(run('i16x8', 'q15mulr_sat', [fill('i16x8', -32768), fill('i16x8', -32768)]), fill('i16x8', 32767), 'q15mulr_sat saturates');
same(run('u8x16', 'narrow', [[300, -5, 255, 256, 0, 1, 32767, -32768], fill('i16x8', 77)]), [255, 0, 255, 255, 0, 1, 255, 0, 77, 77, 77, 77, 77, 77, 77, 77], 'narrow to unsigned');
same(run('i8x16', 'narrow', [[300, -5, 127, 128, -128, -129, 32767, -32768], fill('i16x8', -77)]), [127, -5, 127, 127, -128, -128, 127, -128, -77, -77, -77, -77, -77, -77, -77, -77], 'narrow to signed');
same(run('u16x8', 'narrow', [[70000, -1, 65535, 65536], [0, 1, 2, 3]]), [65535, 0, 65535, 65535, 0, 1, 2, 3], 'narrow i32x4 to u16x8');
same(run('f32x4', 'nearest', [[0.5, 1.5, 2.5, -0.5]]), [0, 2, 2, -0], 'nearest rounds ties to even');
same(run('f64x2', 'nearest', [[-2.5, 3.5]]), [-2, 4], 'nearest rounds ties to even');
same(run('f32x4', 'min', [[0, NaN, 1, -0], [-0, 1, NaN, 0]]), [-0, NaN, NaN, -0], 'min');
same(run('f32x4', 'pmin', [[0, NaN, 1, -0], [-0, 1, NaN, 0]]), [0, NaN, 1, -0], 'pmin gives the first operand unless the second is smaller');
same(run('f32x4', 'pmax', [[0, NaN, 1, -0], [-0, 1, NaN, 0]]), [0, NaN, 1, -0], 'pmax');
same(run('i32x4', 'trunc_sat_zero', [[NaN, 1e300]]), [0, 2147483647, 0, 0], 'trunc_sat_zero of f64x2');
same(run('u32x4', 'trunc_sat_zero', [[-5.5, 4294967295.9]]), wrap('u32x4', [0, 4294967295, 0, 0]), 'unsigned trunc_sat_zero');
same(run('f64x2', 'convert_low', [[-1, 7, 9, 9]], 'i32x4'), [-1, 7], 'convert_low of i32x4');
same(run('f64x2', 'convert_low', [[4294967295, 7, 9, 9]], 'u32x4'), [4294967295, 7], 'convert_low of u32x4');
same(run('u16x8', 'extend_low', [[255, 128, 1, 0, 9, 9, 9, 9, 7, 7, 7, 7, 7, 7, 7, 7]]), [255, 128, 1, 0, 9, 9, 9, 9], 'unsigned extend');
same(run('i16x8', 'extend_high', [[0, 0, 0, 0, 0, 0, 0, 0, -1, -128, 127, 1, 2, 3, 4, 5]]), [-1, -128, 127, 1, 2, 3, 4, 5], 'signed extend');
same(run('i32x4', 'dot', [[1, 2, 3, 4, -32768, -32768, 7, 8], [10, 20, 30, 40, -32768, -32768, 1, 1]]), [50, 250, -2147483648, 15], 'dot');
same(run('u8x16', 'avgr', [fill('u8x16', 255), fill('u8x16', 254)]), fill('u8x16', 255), 'avgr rounds up');
same(run('i8x16', 'bitmask', [[-1, 0, -1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, -128]]), 0x8005, 'bitmask');
same(run('u64x2', 'bitmask', [[1n, 0x8000000000000000n]]), 2, 'bitmask of u64x2');
same(run('i32x4', 'all_true', [[1, 2, 3, 0]]), 0, 'all_true');
same(run('i32x4', 'all_true', [[1, 2, 3, -4]]), 1, 'all_true');
same(run('i8x16', 'swizzle', [[10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25], [15, 0, 16, -1, 1, 1, 2, 3, 4, 5, 6, 7, 8, 9, 127, 14]]), [25, 10, 0, 0, 11, 11, 12, 13, 14, 15, 16, 17, 18, 19, 0, 24], 'swizzle');
`)
}

func TestRelaxedBuiltinsCompute(test *testing.T) {
	test.Parallel()
	source, rows := rowProgram(true)
	output := runProgramWith(test, source, Options{MemoryPages: testMemoryPages, RelaxedSimd: true}, "", vectorScript+rowReferences+`
const rows = `+rows+`;
// The relaxed instructions may differ between engines at the edges. The inputs here stay away
// from every edge, so that one result is right everywhere.
const whole = (limit) => (random() % (2 * limit + 1)) - limit;
const lanesOf = (type, lane) => { const lanes = []; for (let at = 0; at < laneCount(type); at++) lanes.push(lane(at)); return wrap(type, lanes); };
const benign = {
  relaxed_swizzle: (row) => [sample(row.namespace, random()), lanesOf(row.namespace, () => random() % 16)],
  relaxed_trunc: (row) => [lanesOf('f32x4', () => isSigned(row.namespace) ? whole(100000) + 0.25 : random() % 100000 + 0.75)],
  relaxed_trunc_zero: (row) => [lanesOf('f64x2', () => isSigned(row.namespace) ? whole(1000000) + 0.5 : random() % 1000000 + 0.5)],
  relaxed_madd: (row) => [0, 1, 2].map(() => lanesOf(row.namespace, () => whole(1000))),
  relaxed_nmadd: (row) => [0, 1, 2].map(() => lanesOf(row.namespace, () => whole(1000))),
  relaxed_laneselect: (row) => [sample(row.namespace, random()), sample(row.namespace, random()), lanesOf(maskOf(row.namespace), () => random() % 2 ? (laneBits(row.namespace) === 64 ? -1n : -1) : (laneBits(row.namespace) === 64 ? 0n : 0))],
  relaxed_min: (row) => [lanesOf(row.namespace, (at) => at + 1.5), lanesOf(row.namespace, (at) => 3.25 - at)],
  relaxed_max: (row) => [lanesOf(row.namespace, (at) => at + 1.5), lanesOf(row.namespace, (at) => 3.25 - at)],
  relaxed_q15mulr: (row) => [lanesOf('i16x8', () => whole(30000)), lanesOf('i16x8', () => whole(30000))],
  relaxed_dot: (row) => [sample('i8x16', random()), lanesOf('i8x16', () => random() % 128)],
  relaxed_dot_add: (row) => [sample('i8x16', random()), lanesOf('i8x16', () => random() % 128), lanesOf('i32x4', () => whole(1000000))],
};
let count = 0;
for (const row of rows) {
  assert.ok(benign[row.name], 'no inputs for ' + row.name);
  for (let round = 0; round < ROUNDS; round++) { checkRow(row, benign[row.name](row)); count++; }
}
console.log(rows.length);
`)
	if output != "27" {
		test.Errorf("the relaxed rows that ran: %s, wanted 27", output)
	}
}

func TestRelaxedBuiltinsNeedTheOption(test *testing.T) {
	for index := range vectorBuiltinTable {
		row := &vectorBuiltinTable[index]
		if !isRelaxedRow(row) {
			if strings.HasPrefix(row.name, "relaxed_") {
				test.Errorf("%s is not marked relaxed by the instruction table", row.name)
			}
			continue
		}
		if !strings.HasPrefix(row.name, "relaxed_") {
			test.Errorf("the relaxed row %s has another name", row.name)
		}
		parameters, parameterCount, _ := row.signature()
		var declared, passed []string
		for position := 0; position < parameterCount; position++ {
			letter := string(rune('a' + position))
			declared = append(declared, kindTable[parameters[position]].name+" "+letter)
			passed = append(passed, letter)
		}
		namespace := kindTable[row.namespace].name
		body := "void f(" + strings.Join(declared, ", ") + ") { " + namespace + " r = " + namespace + "."
		checkErrorCase(test, errorCase{CodeRelaxedSimdDisabled, body + "⟪" + row.name + "⟫(" + strings.Join(passed, ", ") + "); }\n"}, Options{})
		compileModule(test, body+row.name+"("+strings.Join(passed, ", ")+"); }\nexport void g() { }\n", Options{RelaxedSimd: true})
	}
	// Without relaxed built-ins the option changes nothing.
	plain := compileBytes(test, designDotProduct, Options{})
	relaxed := compileBytes(test, designDotProduct, Options{RelaxedSimd: true})
	if string(plain) != string(relaxed) {
		test.Error("the option alone changes the module")
	}
	// No module made without the option holds a relaxed instruction.
	source, _ := rowProgram(false)
	module := compileModule(test, source, Options{})
	for index := range module.Functions {
		code := module.Functions[index].Code
		for offset := 0; offset < len(code); {
			decoded, next, isWellFormed := wasm.Decode(code, offset)
			if !isWellFormed {
				test.Fatal("malformed code")
			}
			if decoded.Instruction.Relaxed {
				test.Fatalf("%s is generated without the option", decoded.Instruction.Name)
			}
			offset = next
		}
	}
}

// The table against the instruction table of the wasm package: every row names an instruction
// whose WebAssembly name starts with the lane shape of the name space and contains the name,
// has as many vector operands as the row has parameters, and no instruction is listed twice
// for one name space. Every SIMD instruction is reached by a row, an operator or a built-in
// generated by code.
func TestVectorBuiltinTableMatchesInstructions(test *testing.T) {
	type key struct {
		namespace typeKind
		name      string
		operand   typeKind
	}
	seen := make(map[key]bool)
	reached := make(map[wasm.Opcode]bool)
	for index := range vectorBuiltinTable {
		row := &vectorBuiltinTable[index]
		instruction, isKnown := wasm.Describe(row.opcode)
		if !isKnown {
			test.Fatalf("row %d has no instruction", index)
		}
		reached[row.opcode] = true
		identity := key{row.namespace, row.name, row.operand}
		if seen[identity] {
			test.Errorf("%s.%s is listed twice", kindTable[row.namespace].name, row.name)
		}
		seen[identity] = true
		shape := "i" + kindTable[row.namespace].name[1:]
		if hasRealLanesNamed(kindTable[row.namespace].name) {
			shape = kindTable[row.namespace].name
		}
		if row.form == formTruth || row.form == formBits {
			shape = "i" + kindTable[row.operand].name[1:]
		}
		if row.form == formSelect {
			shape = "i" + kindTable[row.namespace].name[1:]
		}
		words := strings.Split(strings.TrimPrefix(row.name, "relaxed_"), "_")
		isNamed := strings.HasPrefix(instruction.Name, shape+".")
		for _, word := range words {
			isNamed = isNamed && strings.Contains(instruction.Name, word)
		}
		if strings.HasPrefix(row.name, "relaxed_") != strings.Contains(instruction.Name, ".relaxed_") {
			isNamed = false
		}
		if !isNamed {
			test.Errorf("%s.%s stands for %s", kindTable[row.namespace].name, row.name, instruction.Name)
		}
		isUnsignedInstruction := strings.HasSuffix(instruction.Name, "_u") || strings.Contains(instruction.Name, "_u_")
		isSignedInstruction := strings.HasSuffix(instruction.Name, "_s") || strings.Contains(instruction.Name, "_s_")
		hasOtherSign := isUnsignedInstruction && kindTable[row.namespace].isSigned || isSignedInstruction && !kindTable[row.namespace].isSigned
		if hasOtherSign && plainType(row.namespace).hasIntegerLanes() {
			test.Errorf("%s.%s stands for %s, which has the other sign", kindTable[row.namespace].name, row.name, instruction.Name)
		}
		_, parameterCount, result := row.signature()
		if len(instruction.Parameters) != parameterCount {
			test.Errorf("%s.%s takes %d arguments, %s takes %d", kindTable[row.namespace].name, row.name, parameterCount, instruction.Name, len(instruction.Parameters))
		}
		for _, parameter := range instruction.Parameters {
			if parameter != wasm.V128 {
				test.Errorf("%s has an operand that is no vector", instruction.Name)
			}
		}
		if len(instruction.Results) != 1 || instruction.Results[0] != kindTable[result].wasmType {
			test.Errorf("%s.%s gives %s, %s does not", kindTable[row.namespace].name, row.name, kindTable[result].name, instruction.Name)
		}
	}
	for family := familyInteger8; family <= familyReal64; family++ {
		instructions := &familyTable[family]
		for _, opcode := range []wasm.Opcode{
			instructions.splat, instructions.extractSigned, instructions.extractUnsigned, instructions.replace,
			instructions.add, instructions.subtract, instructions.multiply, instructions.divide, instructions.negate,
			instructions.shiftLeft, instructions.shiftRightSigned, instructions.shiftRightUnsigned, instructions.equal, instructions.notEqual,
			instructions.lessSigned, instructions.lessUnsigned, instructions.greaterSigned, instructions.greaterUnsigned,
			instructions.lessEqualSigned, instructions.lessEqualUnsigned, instructions.greaterEqualSigned, instructions.greaterEqualUnsigned,
			instructions.loadSplat, instructions.loadZero, instructions.loadLane, instructions.storeLane, instructions.loadExtendSigned, instructions.loadExtendUnsigned,
		} {
			reached[opcode] = true
		}
	}
	for _, opcode := range []wasm.Opcode{
		wasm.OpV128Load, wasm.OpV128Store, wasm.OpV128Const, wasm.OpI8x16Shuffle, wasm.OpV128Not, wasm.OpV128And, wasm.OpV128Andnot, wasm.OpV128Or,
		wasm.OpV128Xor, wasm.OpV128Bitselect, wasm.OpV128AnyTrue, wasm.OpF32x4ConvertI32x4S, wasm.OpF32x4ConvertI32x4U, wasm.OpI32x4TruncSatF32x4S, wasm.OpI32x4TruncSatF32x4U,
	} {
		reached[opcode] = true
	}
	count := 0
	for _, instruction := range wasm.Instructions() {
		if instruction.Opcode.Prefix() != 0xFD {
			continue
		}
		count++
		if !reached[instruction.Opcode] {
			test.Errorf("no operator and no built-in generates %s", instruction.Name)
		}
	}
	if count != 236+20 {
		test.Errorf("the instruction table has %d SIMD instructions, wanted 236 and 20 relaxed ones", count)
	}
}
