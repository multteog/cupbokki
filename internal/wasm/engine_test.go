package wasm

import (
	"math"
	"strconv"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/verify"
)

// Every instruction with a fixed signature must validate in a real engine when its operands are
// exactly Parameters and the function returns exactly Results.
func TestEveryFixedSignatureValidatesInEngine(test *testing.T) {
	files := map[string][]byte{}
	table := Instructions()
	for position := range table {
		instruction := &table[position]
		if !instruction.HasSignature {
			continue
		}
		var body Body
		for parameter := range instruction.Parameters {
			body.OpIndex(OpLocalGet, uint32(parameter))
		}
		writeWithDefaultImmediates(&body, instruction)
		module := &Module{
			Types:     []FunctionType{{Parameters: instruction.Parameters, Results: instruction.Results}},
			Functions: []Function{{Code: body.Bytes()}},
			Memories:  []Memory{{Limits: Limits{Minimum: 1}}},
			Data:      []DataSegment{{Mode: SegmentPassive, Bytes: []byte{1}}},
		}
		files[instruction.Name+".wasm"] = Encode(module, EncodeOptions{}, nil)
	}
	script := `
import fs from 'node:fs';
const modules = fs.readdirSync('.').filter(name => name.endsWith('.wasm'));
const rejected = modules.filter(name => !WebAssembly.validate(fs.readFileSync(name))).sort();
console.log(modules.length + ' checked, rejected: ' + rejected.join(' '));
`
	output := verify.Node(test, script, files)
	expected := strconv.Itoa(len(files)) + " checked, rejected:"
	if output != expected || len(files) < 400 {
		test.Fatalf("engine answered %q, expected %q", output, expected)
	}
}

// A wrong signature must be rejected, otherwise the test above proves nothing.
func TestEngineRejectsWrongSignature(test *testing.T) {
	var body Body
	body.OpIndex(OpLocalGet, 0)
	body.Op(OpI64Eqz)
	module := &Module{
		Types:     []FunctionType{{Parameters: []ValueType{I64}, Results: []ValueType{I64}}},
		Functions: []Function{{Code: body.Bytes()}},
	}
	output := verify.Node(test, `import { readFileSync } from 'node:fs';
console.log(WebAssembly.validate(readFileSync('wrong.wasm')))`,
		map[string][]byte{"wrong.wasm": Encode(module, EncodeOptions{}, nil)})
	if output != "false" {
		test.Fatalf("engine answered %q", output)
	}
}

func isScalarNumber(valueType ValueType) bool {
	return valueType == I32 || valueType == I64 || valueType == F32 || valueType == F64
}

func hasOnlyScalarNumbers(instruction *Instruction) bool {
	for _, valueType := range instruction.Parameters {
		if !isScalarNumber(valueType) {
			return false
		}
	}
	for _, valueType := range instruction.Results {
		if !isScalarNumber(valueType) {
			return false
		}
	}
	return true
}

// The i32 and f64 families are compared with JavaScript reference results. The i64 and f32
// families use the same name order, and their first opcode is pinned by the validation test.
func TestScalarInstructionsComputeInEngine(test *testing.T) {
	module := &Module{}
	table := Instructions()
	for position := range table {
		instruction := &table[position]
		isPlainOperator := instruction.HasSignature && instruction.Immediate == ImmediateNone && instruction.Opcode.Prefix() == 0
		if !isPlainOperator || !hasOnlyScalarNumbers(instruction) || len(instruction.Results) != 1 {
			continue
		}
		functionType := FunctionType{Parameters: instruction.Parameters, Results: instruction.Results}
		addFunction(module, instruction.Name, functionType, nil, func(body *Body) {
			for parameter := range instruction.Parameters {
				body.OpIndex(OpLocalGet, uint32(parameter))
			}
			body.Op(instruction.Opcode)
		})
	}
	script := `
const unsigned = value => value >>> 0;
const flag = condition => condition ? 1 : 0;
const populationCount = value => { let count = 0; for (value = unsigned(value); value; value >>>= 1) count += value & 1; return count; };
const nearest = value => { const rounded = Math.round(value); return Math.abs(value % 1) === 0.5 && rounded % 2 !== 0 ? rounded - 1 : rounded; };
const families = {
  i32: {
    inputs: [[-7, 3], [0x12345678, 5], [100, 7], [0, 1], [3, 3], [-2147483648, 31], [0x00F0ABCD, 9]],
    operations: {
      eqz: a => flag(a === 0), eq: (a, b) => flag(a === b), ne: (a, b) => flag(a !== b),
      lt_s: (a, b) => flag(a < b), lt_u: (a, b) => flag(unsigned(a) < unsigned(b)),
      gt_s: (a, b) => flag(a > b), gt_u: (a, b) => flag(unsigned(a) > unsigned(b)),
      le_s: (a, b) => flag(a <= b), le_u: (a, b) => flag(unsigned(a) <= unsigned(b)),
      ge_s: (a, b) => flag(a >= b), ge_u: (a, b) => flag(unsigned(a) >= unsigned(b)),
      clz: a => Math.clz32(a), ctz: a => a === 0 ? 32 : 31 - Math.clz32(a & -a), popcnt: a => populationCount(a),
      add: (a, b) => (a + b) | 0, sub: (a, b) => (a - b) | 0, mul: (a, b) => Math.imul(a, b),
      div_s: (a, b) => Math.trunc(a / b) | 0, div_u: (a, b) => Math.floor(unsigned(a) / unsigned(b)) | 0,
      rem_s: (a, b) => (a % b) | 0, rem_u: (a, b) => (unsigned(a) % unsigned(b)) | 0,
      and: (a, b) => a & b, or: (a, b) => a | b, xor: (a, b) => a ^ b,
      shl: (a, b) => a << b, shr_s: (a, b) => a >> b, shr_u: (a, b) => (a >>> b) | 0,
      rotl: (a, b) => ((a << b) | (a >>> (32 - b))) | 0, rotr: (a, b) => ((a >>> b) | (a << (32 - b))) | 0,
      extend8_s: a => (a << 24) >> 24, extend16_s: a => (a << 16) >> 16,
    },
  },
  f64: {
    inputs: [[-2.5, 1.5], [6.25, -0.5], [3.5, 3.5], [-0.75, 2], [2, -0]],
    operations: {
      eq: (a, b) => flag(a === b), ne: (a, b) => flag(a !== b), lt: (a, b) => flag(a < b),
      gt: (a, b) => flag(a > b), le: (a, b) => flag(a <= b), ge: (a, b) => flag(a >= b),
      abs: a => Math.abs(a), neg: a => -a, ceil: a => Math.ceil(a), floor: a => Math.floor(a),
      trunc: a => Math.trunc(a), nearest: a => nearest(a), sqrt: a => Math.sqrt(a),
      add: (a, b) => a + b, sub: (a, b) => a - b, mul: (a, b) => a * b, div: (a, b) => a / b,
      min: (a, b) => Math.min(a, b), max: (a, b) => Math.max(a, b),
      copysign: (a, b) => Math.abs(a) * (b < 0 || Object.is(b, -0) ? -1 : 1),
    },
  },
};
let checked = 0;
for (const [family, { inputs, operations }] of Object.entries(families)) {
  for (const [operation, reference] of Object.entries(operations)) {
    const compiledFunction = exports[family + '.' + operation];
    assert.ok(compiledFunction, family + '.' + operation + ' is not exported');
    for (const input of inputs) {
      const actual = compiledFunction(...input.slice(0, compiledFunction.length));
      const expected = reference(...input);
      assert.ok(Object.is(actual, expected), family + '.' + operation + '(' + input + ') = ' + actual + ', expected ' + expected);
      checked++;
    }
  }
}
console.log(checked);
`
	output := verify.Module(test, Encode(module, EncodeOptions{}, nil), "", script)
	if output != "317" {
		test.Fatalf("checked %s results, expected 317", output)
	}
}

func kitchenSinkModule() *Module {
	module := &Module{Identifier: "kitchen_sink"}
	binaryType := FunctionType{Parameters: []ValueType{I32, I32}, Results: []ValueType{I32}}
	unaryType := FunctionType{Parameters: []ValueType{I32}, Results: []ValueType{I32}}
	producerType := FunctionType{Results: []ValueType{I32}}
	procedureType := FunctionType{}
	binaryTypeIndex := module.TypeIndex(binaryType)
	pairTypeIndex := module.TypeIndex(FunctionType{Results: []ValueType{I32, I32}})

	module.Imports = []Import{
		{Module: "env", Name: "twice", Kind: ExternalFunction, TypeIndex: module.TypeIndex(unaryType), Identifier: "twice"},
		{Module: "env", Name: "base", Kind: ExternalGlobal, Global: GlobalType{Type: I32}, Identifier: "base"},
	}
	const importedTwice = 0
	const importedBase, globalCounter, globalRatio, globalBooted = 0, 1, 2, 3

	module.Memories = []Memory{{Limits: Limits{Minimum: 1, Maximum: 4, HasMaximum: true}}}
	module.Tables = []Table{{Type: TableType{Element: FunctionReference, Limits: Limits{Minimum: 4, Maximum: 8, HasMaximum: true}}}}

	var counterStart Body
	counterStart.OpIndex(OpGlobalGet, importedBase)
	var ratio Body
	ratio.OpF64(OpF64Const, math.Float64bits(2.5))
	module.Globals = []Global{
		{Type: GlobalType{Type: I32, Mutable: true}, Initializer: counterStart.Bytes(), Identifier: "counter"},
		{Type: GlobalType{Type: F64}, Initializer: ratio.Bytes(), Identifier: "ratio"},
		{Type: GlobalType{Type: I32, Mutable: true}, Initializer: constantI32(0), Identifier: "booted"},
	}

	add := addFunction(module, "add", binaryType, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpLocalGet, 1)
		body.Op(OpI32Add)
	})
	subtract := addFunction(module, "subtract", binaryType, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpLocalGet, 1)
		body.Op(OpI32Sub)
	})
	module.Functions[0].LocalNames = []string{"left", "right"}

	addFunction(module, "dispatch", FunctionType{Parameters: []ValueType{I32, I32, I32}, Results: []ValueType{I32}}, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 1)
		body.OpIndex(OpLocalGet, 2)
		body.OpIndex(OpLocalGet, 0)
		body.OpIndexPair(OpCallIndirect, binaryTypeIndex, 0)
	})
	addFunction(module, "swap", FunctionType{Parameters: []ValueType{I32, I64}, Results: []ValueType{I64, I32}}, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 1)
		body.OpIndex(OpLocalGet, 0)
	})
	addFunction(module, "pair_sum", producerType, nil, func(body *Body) {
		body.OpBlock(OpBlock, BlockType{Kind: BlockTypeIndex, Index: pairTypeIndex})
		body.OpI32(OpI32Const, 3)
		body.OpI32(OpI32Const, 4)
		body.Op(OpEnd)
		body.Op(OpI32Add)
	})
	const total, step = 1, 2
	addFunction(module, "sum_to", unaryType, []ValueType{I32, I32, I64, I64, F32, I32}, func(body *Body) {
		body.OpBlock(OpBlock, BlockType{})
		body.OpBlock(OpLoop, BlockType{})
		body.OpIndex(OpLocalGet, step)
		body.OpIndex(OpLocalGet, 0)
		body.Op(OpI32GeS)
		body.OpIndex(OpBrIf, 1)
		body.OpIndex(OpLocalGet, step)
		body.OpI32(OpI32Const, 1)
		body.Op(OpI32Add)
		body.OpIndex(OpLocalTee, step)
		body.OpIndex(OpLocalGet, total)
		body.Op(OpI32Add)
		body.OpIndex(OpLocalSet, total)
		body.OpIndex(OpBr, 0)
		body.Op(OpEnd)
		body.Op(OpEnd)
		body.OpIndex(OpLocalGet, total)
	})
	addFunction(module, "classify", unaryType, nil, func(body *Body) {
		body.OpBlock(OpBlock, BlockType{})
		body.OpBlock(OpBlock, BlockType{})
		body.OpBlock(OpBlock, BlockType{})
		body.OpIndex(OpLocalGet, 0)
		body.OpBranchTable(OpBrTable, []uint32{0, 1}, 2)
		body.Op(OpEnd)
		body.OpI32(OpI32Const, 100)
		body.Op(OpReturn)
		body.Op(OpEnd)
		body.OpI32(OpI32Const, 200)
		body.Op(OpReturn)
		body.Op(OpEnd)
		body.OpI32(OpI32Const, 300)
	})
	addFunction(module, "choose", unaryType, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, BlockType{Kind: BlockValue, Value: I32})
		body.OpI32(OpI32Const, 10)
		body.Op(OpElse)
		body.OpI32(OpI32Const, 20)
		body.Op(OpEnd)
		body.OpI32(OpI32Const, 1000)
		body.OpIndex(OpLocalGet, 0)
		body.OpTypes(OpSelectTyped, []ValueType{I32})
	})
	addFunction(module, "increment", producerType, nil, func(body *Body) {
		body.OpIndex(OpGlobalGet, globalCounter)
		body.OpI32(OpI32Const, 1)
		body.Op(OpI32Add)
		body.OpIndex(OpGlobalSet, globalCounter)
		body.OpIndex(OpGlobalGet, globalCounter)
	})
	addFunction(module, "load_byte", unaryType, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpMemory(OpI32Load8U, 0, 0)
	})
	addFunction(module, "store_word", FunctionType{Parameters: []ValueType{I32, I32}}, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpLocalGet, 1)
		body.OpMemory(OpI32Store, 2, 4)
	})
	const passiveData = 1
	addFunction(module, "bulk", procedureType, nil, func(body *Body) {
		body.OpI32(OpI32Const, 32)
		body.OpI32(OpI32Const, 0)
		body.OpI32(OpI32Const, 5)
		body.OpIndexPair(OpMemoryInit, passiveData, 0)
		body.OpIndex(OpDataDrop, passiveData)
		body.OpI32(OpI32Const, 64)
		body.OpI32(OpI32Const, 16)
		body.OpI32(OpI32Const, 5)
		body.OpIndexPair(OpMemoryCopy, 0, 0)
		body.OpI32(OpI32Const, 80)
		body.OpI32(OpI32Const, 0x2A)
		body.OpI32(OpI32Const, 3)
		body.OpIndex(OpMemoryFill, 0)
	})
	addFunction(module, "pages", producerType, nil, func(body *Body) {
		body.OpI32(OpI32Const, 1)
		body.OpIndex(OpMemoryGrow, 0)
		body.Op(OpDrop)
		body.OpIndex(OpMemorySize, 0)
	})
	const vector = 1
	addFunction(module, "vector_sum", unaryType, []ValueType{V128}, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.Op(OpI32x4Splat)
		body.OpBytes16(OpV128Const, [16]byte{1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0, 4, 0, 0, 0})
		body.Op(OpI32x4Add)
		body.OpIndex(OpLocalSet, vector)
		for lane := byte(0); lane < 4; lane++ {
			body.OpIndex(OpLocalGet, vector)
			body.OpLane(OpI32x4ExtractLane, lane)
		}
		body.Op(OpI32Add)
		body.Op(OpI32Add)
		body.Op(OpI32Add)
	})
	addFunction(module, "vector_memory", FunctionType{Results: []ValueType{F32}}, nil, func(body *Body) {
		// f32x4 (1.5, 1.5, 1.5, 1.5) * 2 written at 128, then lane 3 read back through memory.
		body.OpI32(OpI32Const, 128)
		body.OpF32(OpF32Const, math.Float32bits(1.5))
		body.Op(OpF32x4Splat)
		body.OpF32(OpF32Const, math.Float32bits(2))
		body.Op(OpF32x4Splat)
		body.Op(OpF32x4Mul)
		body.OpMemory(OpV128Store, 4, 0)
		body.OpI32(OpI32Const, 128)
		body.OpMemory(OpV128Load, 0, 0)
		body.OpLane(OpF32x4ExtractLane, 3)
	})
	addFunction(module, "twice_plus_one", unaryType, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpCall, importedTwice)
		body.OpI32(OpI32Const, 1)
		body.Op(OpI32Add)
	})
	addFunction(module, "wide", FunctionType{Parameters: []ValueType{I64}, Results: []ValueType{I64}}, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpI64(OpI64Const, 0x100000000)
		body.Op(OpI64Add)
	})
	addFunction(module, "saturate", FunctionType{Parameters: []ValueType{F64}, Results: []ValueType{I32}}, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.Op(OpI32TruncSatF64S)
	})
	addFunction(module, "grow_table", producerType, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpI32(OpI32Const, 2)
		body.OpIndex(OpTableGrow, 0)
		body.Op(OpDrop)
		body.OpIndex(OpTableSize, 0)
	})
	addFunction(module, "slot_is_empty", unaryType, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpTableGet, 0)
		body.Op(OpRefIsNull)
	})
	addFunction(module, "put_add_in_slot", FunctionType{Parameters: []ValueType{I32}}, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpRefFunc, add)
		body.OpIndex(OpTableSet, 0)
	})
	const passiveElement = 2
	addFunction(module, "put_subtract_in_slot_three", procedureType, nil, func(body *Body) {
		body.OpI32(OpI32Const, 3)
		body.OpI32(OpI32Const, 0)
		body.OpI32(OpI32Const, 1)
		body.OpIndexPair(OpTableInit, passiveElement, 0)
		body.OpIndex(OpElemDrop, passiveElement)
	})
	addFunction(module, "explode", procedureType, nil, func(body *Body) {
		body.Op(OpUnreachable)
	})
	boot := addFunction(module, "boot", procedureType, nil, func(body *Body) {
		body.OpI32(OpI32Const, 7)
		body.OpIndex(OpGlobalSet, globalBooted)
	})
	module.Start = boot
	module.HasStart = true

	var referenceToSubtract Body
	referenceToSubtract.OpIndex(OpRefFunc, subtract)
	module.Elements = []Element{
		{Mode: SegmentActive, Offset: constantI32(1), FunctionIndices: []uint32{add, subtract}},
		{Mode: SegmentDeclarative, Type: FunctionReference, FunctionIndices: []uint32{add}},
		{Mode: SegmentPassive, Type: FunctionReference, UsesExpressions: true, Expressions: [][]byte{referenceToSubtract.Bytes()}},
	}
	module.Data = []DataSegment{
		{Mode: SegmentActive, Offset: constantI32(16), Bytes: []byte("hello")},
		{Mode: SegmentPassive, Bytes: []byte("world")},
	}
	module.Exports = append(module.Exports,
		Export{Name: "memory", Kind: ExternalMemory, Index: 0},
		Export{Name: "table", Kind: ExternalTable, Index: 0},
		Export{Name: "ratio", Kind: ExternalGlobal, Index: globalRatio},
		Export{Name: "booted", Kind: ExternalGlobal, Index: globalBooted},
	)
	return module
}

func TestKitchenSinkRunsInEngine(test *testing.T) {
	script := `
const text = (offset, length) => Buffer.from(exports.memory.buffer, offset, length).toString('latin1');
assert.strictEqual(exports.add(40, 2), 42);
assert.strictEqual(exports.subtract(40, 2), 38);
assert.strictEqual(exports.booted.value, 7);
assert.strictEqual(exports.ratio.value, 2.5);
assert.strictEqual(exports.increment(), 42);
assert.strictEqual(exports.increment(), 43);
assert.strictEqual(exports.dispatch(1, 9, 4), 13);
assert.strictEqual(exports.dispatch(2, 9, 4), 5);
assert.throws(() => exports.dispatch(0, 9, 4), WebAssembly.RuntimeError);
assert.deepStrictEqual(exports.swap(5, 6n), [6n, 5]);
assert.strictEqual(exports.pair_sum(), 7);
assert.strictEqual(exports.sum_to(10), 55);
assert.deepStrictEqual([0, 1, 2, 9].map(exports.classify), [100, 200, 300, 300]);
assert.deepStrictEqual([1, 0].map(exports.choose), [10, 1000]);
assert.strictEqual(text(16, 5), 'hello');
assert.strictEqual(exports.load_byte(17), 'e'.charCodeAt(0));
exports.store_word(96, 0x04030201);
assert.deepStrictEqual([...new Uint8Array(exports.memory.buffer, 100, 4)], [1, 2, 3, 4]);
exports.bulk();
assert.strictEqual(text(32, 5), 'world');
assert.strictEqual(text(64, 5), 'hello');
assert.strictEqual(text(80, 4), '***\0');
assert.throws(() => exports.bulk(), WebAssembly.RuntimeError);
assert.strictEqual(exports.pages(), 2);
assert.strictEqual(exports.vector_sum(5), 30);
assert.strictEqual(exports.vector_memory(), 3);
assert.strictEqual(exports.twice_plus_one(20), 41);
assert.strictEqual(exports.wide(1n), 0x100000001n);
assert.deepStrictEqual([1e300, -1e300, NaN, -3.9].map(exports.saturate), [2147483647, -2147483648, 0, -3]);
assert.strictEqual(exports.slot_is_empty(0), 1);
assert.strictEqual(exports.slot_is_empty(1), 0);
exports.put_add_in_slot(0);
assert.strictEqual(exports.dispatch(0, 9, 4), 13);
assert.strictEqual(exports.slot_is_empty(3), 1);
exports.put_subtract_in_slot_three();
assert.strictEqual(exports.dispatch(3, 9, 4), 5);
assert.strictEqual(exports.grow_table(), 6);
assert.strictEqual(exports.table.length, 6);

assert.strictEqual(WebAssembly.Module.customSections(compiled, 'name').length, 1);
let stack = '';
try { exports.explode(); } catch (failure) { stack = failure.stack; }
assert.match(stack, /explode/);
console.log('ok');
`
	imports := `{ env: { twice: value => value * 2, base: new WebAssembly.Global({ value: 'i32' }, 41) } }`
	module := kitchenSinkModule()
	withNames := Encode(module, EncodeOptions{Names: true}, parallel.NewPool(4))
	if output := verify.Module(test, withNames, imports, script); output != "ok" {
		test.Fatalf("unexpected output %q", output)
	}
	withoutNames := Encode(module, EncodeOptions{}, nil)
	countScript := `console.log(WebAssembly.Module.customSections(compiled, 'name').length, exports.add(1, 2))`
	if output := verify.Module(test, withoutNames, imports, countScript); output != "0 3" {
		test.Fatalf("unexpected output %q", output)
	}
}

func TestLargeModuleRunsInEngine(test *testing.T) {
	module := largeModule(300)
	script := `
const names = Object.keys(exports);
assert.strictEqual(names.length, 300);
let failures = 0;
names.forEach((name, position) => {
  let expected = position;
  for (let repeat = 0; repeat < position % 300; repeat++) expected = (expected + repeat * position) | 0;
  if (exports[name](0, 0, 0) !== expected) failures++;
});
console.log(failures);
`
	// Exports must have distinct names for the engine, so rename them by position.
	for position := range module.Exports {
		module.Exports[position].Name = "function_" + string(rune('a'+position/26/26)) + string(rune('a'+position/26%26)) + string(rune('a'+position%26))
	}
	output := verify.Module(test, Encode(module, EncodeOptions{Names: true}, parallel.NewPool(8)), "", script)
	if output != "0" {
		test.Fatalf("%s functions returned a wrong result", output)
	}
}
