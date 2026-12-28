package wat

import (
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

// instructionSample returns a text line that uses the instruction with telling immediates,
// and writes the bytes that line must produce.
func instructionSample(instruction *wasm.Instruction, expected *wasm.Body) string {
	name := instruction.Name
	opcode := instruction.Opcode
	switch instruction.Immediate {
	case wasm.ImmediateNone:
		expected.Op(opcode)
		return name
	case wasm.ImmediateLabel:
		expected.OpIndex(opcode, 3)
		return name + " 3"
	case wasm.ImmediateBranchTable:
		expected.OpBranchTable(opcode, []uint32{1, 200}, 3)
		return name + " 1 200 3"
	case wasm.ImmediateFunction, wasm.ImmediateLocal, wasm.ImmediateGlobal, wasm.ImmediateTable, wasm.ImmediateElement, wasm.ImmediateData:
		expected.OpIndex(opcode, 300)
		return name + " 300"
	case wasm.ImmediateMemory:
		expected.OpIndex(opcode, 0)
		return name
	case wasm.ImmediateMemoryPair:
		expected.OpIndexPair(opcode, 0, 0)
		return name
	case wasm.ImmediateTablePair:
		expected.OpIndexPair(opcode, 1, 2)
		return name + " 1 2"
	case wasm.ImmediateElementTable:
		expected.OpIndexPair(opcode, 4, 3)
		return name + " 3 4"
	case wasm.ImmediateDataMemory:
		expected.OpIndexPair(opcode, 5, 0)
		return name + " 5"
	case wasm.ImmediateCallIndirect:
		expected.OpIndexPair(opcode, 0, 1)
		return name + " 1 (type 0)"
	case wasm.ImmediateMemoryAccess:
		expected.OpMemory(opcode, 0, 16)
		return name + " offset=16 align=1"
	case wasm.ImmediateMemoryAccessLane:
		expected.OpMemoryLane(opcode, 0, 16, 1)
		return name + " offset=16 align=1 1"
	case wasm.ImmediateLane:
		expected.OpLane(opcode, 1)
		return name + " 1"
	case wasm.ImmediateI32:
		expected.OpI32(opcode, -7)
		return name + " -7"
	case wasm.ImmediateI64:
		expected.OpI64(opcode, -1<<40)
		return name + " -0x100_0000_0000"
	case wasm.ImmediateF32:
		expected.OpF32(opcode, 0x3FC00000)
		return name + " 1.5"
	case wasm.ImmediateF64:
		expected.OpF64(opcode, 0xBFF8000000000000)
		return name + " -0x1.8p0"
	case wasm.ImmediateBytes16:
		expected.OpBytes16(opcode, [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 255})
		return name + " i8x16 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 -1"
	case wasm.ImmediateShuffle:
		expected.OpBytes16(opcode, [16]byte{31, 30, 29, 28, 27, 26, 25, 24, 7, 6, 5, 4, 3, 2, 1, 0})
		return name + " 31 30 29 28 27 26 25 24 7 6 5 4 3 2 1 0"
	case wasm.ImmediateSelectTypes:
		expected.OpTypes(opcode, []wasm.ValueType{wasm.I32, wasm.ExternalReference})
		return name + " (result i32) (result externref)"
	case wasm.ImmediateReferenceType:
		expected.OpReferenceType(opcode, wasm.ExternalReference)
		return name + " extern"
	}
	return ""
}

func TestEveryInstructionAssembles(test *testing.T) {
	table := wasm.Instructions()
	for position := range table {
		instruction := &table[position]
		var expected wasm.Body
		var flat, folded string
		switch instruction.Opcode {
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf:
			expected.OpBlock(instruction.Opcode, wasm.BlockType{Kind: wasm.BlockValue, Value: wasm.F64})
			expected.Op(wasm.OpEnd)
			flat = instruction.Name + " (result f64) end"
			folded = "(" + instruction.Name + " (result f64))"
			if instruction.Opcode == wasm.OpIf {
				folded = "(if (result f64) (then))"
			}
		case wasm.OpElse:
			expected.OpBlock(wasm.OpIf, wasm.BlockType{Kind: wasm.BlockEmpty})
			expected.Op(wasm.OpElse)
			expected.Op(wasm.OpEnd)
			flat = "if else end"
			folded = "(if (then) (else))"
		case wasm.OpEnd:
			expected.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: wasm.BlockEmpty})
			expected.Op(wasm.OpEnd)
			flat = "block end"
			folded = "(block)"
		default:
			flat = instructionSample(instruction, &expected)
			folded = "(" + flat + ")"
		}
		if flat == "" {
			test.Fatalf("no sample for %s", instruction.Name)
		}
		expectBytes(test, flat, functionCode(test, flat), expected.Bytes())
		expectBytes(test, folded, functionCode(test, folded), expected.Bytes())

		// The printer must spell the same instruction in a way that assembles to the same bytes.
		module := mustAssemble(test, "(module (type (func)) (func "+flat+"))")
		expectRoundTrip(test, module, nil)
	}
}

func TestMemoryArgumentDefaults(test *testing.T) {
	table := wasm.Instructions()
	for position := range table {
		instruction := &table[position]
		if instruction.Immediate != wasm.ImmediateMemoryAccess {
			continue
		}
		expectBody(test, instruction.Name, func(expected *wasm.Body) {
			expected.OpMemory(instruction.Opcode, instruction.NaturalAlignment, 0)
		})
		expectBody(test, instruction.Name+" offset=0xFFFF_FFFF", func(expected *wasm.Body) {
			expected.OpMemory(instruction.Opcode, instruction.NaturalAlignment, 0xFFFFFFFF)
		})
		expectBody(test, instruction.Name+" align=0x8", func(expected *wasm.Body) {
			expected.OpMemory(instruction.Opcode, 3, 0)
		})
	}
}

func TestVectorConstantShapes(test *testing.T) {
	cases := []struct {
		immediates string
		expected   [16]byte
	}{
		{"i8x16 0 1 2 3 4 5 6 7 8 9 10 11 12 13 0x7F -128", [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 0x7F, 0x80}},
		{"i8x16 255 -1 0 0 0 0 0 0 0 0 0 0 0 0 0 0", [16]byte{0xFF, 0xFF}},
		{"i16x8 0x0102 65535 -32768 0 0 0 0 1", [16]byte{0x02, 0x01, 0xFF, 0xFF, 0x00, 0x80, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0}},
		{"i32x4 0x01020304 -1 4294967295 -2147483648", [16]byte{4, 3, 2, 1, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0, 0, 0, 0x80}},
		{"i64x2 0x0102030405060708 -1", [16]byte{8, 7, 6, 5, 4, 3, 2, 1, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}},
		{"f32x4 1 -0 inf nan:0x1", [16]byte{0, 0, 0x80, 0x3F, 0, 0, 0, 0x80, 0, 0, 0x80, 0x7F, 1, 0, 0x80, 0x7F}},
		{"f64x2 -nan 0x1p-1074", [16]byte{0, 0, 0, 0, 0, 0, 0xF8, 0xFF, 1, 0, 0, 0, 0, 0, 0, 0}},
	}
	for _, current := range cases {
		expectBody(test, "v128.const "+current.immediates, func(expected *wasm.Body) {
			expected.OpBytes16(wasm.OpV128Const, current.expected)
		})
	}
	expectFailure(test, "(func v128.const i8x16 0 1 2)", CodeUnexpectedToken)
	expectFailure(test, "(func v128.const i16x8 0 0 0 0 0 0 0 65536)", CodeConstantOutOfRange)
	expectFailure(test, "(func v128.const i8x16 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 -129)", CodeConstantOutOfRange)
	expectFailure(test, "(func v128.const i32x4 0 0 0 1.5)", CodeUnexpectedToken)
	expectFailure(test, "(func v128.const f32x4 0 0 0 1e39)", CodeConstantOutOfRange)
	expectFailure(test, "(func v128.const i128x1 0)", CodeUnexpectedToken)
	expectFailure(test, "(func (v128.const i32x4 0 0 0 0 0))", CodeUnexpectedToken)
}

func TestOptionalIndexImmediates(test *testing.T) {
	prefix := `(module (table $t0 1 funcref) (table $t1 1 funcref) (memory $m 1) (elem $e func) (data $d "") (func `
	check := func(body string, build func(expected *wasm.Body)) {
		test.Helper()
		var expected wasm.Body
		build(&expected)
		module := mustAssemble(test, prefix+body+"))")
		expectBytes(test, body, module.Functions[0].Code, expected.Bytes())
		expectRoundTrip(test, module, nil)
	}
	check("table.get", func(expected *wasm.Body) { expected.OpIndex(wasm.OpTableGet, 0) })
	check("table.set $t1", func(expected *wasm.Body) { expected.OpIndex(wasm.OpTableSet, 1) })
	check("table.size 1", func(expected *wasm.Body) { expected.OpIndex(wasm.OpTableSize, 1) })
	check("table.grow", func(expected *wasm.Body) { expected.OpIndex(wasm.OpTableGrow, 0) })
	check("table.fill $t1", func(expected *wasm.Body) { expected.OpIndex(wasm.OpTableFill, 1) })
	check("table.copy", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpTableCopy, 0, 0) })
	check("table.copy $t1 $t0", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpTableCopy, 1, 0) })
	check("table.init $e", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpTableInit, 0, 0) })
	check("table.init $t1 $e", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpTableInit, 0, 1) })
	check("memory.init $d", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpMemoryInit, 0, 0) })
	check("memory.init $m $d", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpMemoryInit, 0, 0) })
	check("memory.size $m", func(expected *wasm.Body) { expected.OpIndex(wasm.OpMemorySize, 0) })
	check("memory.copy $m $m", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpMemoryCopy, 0, 0) })
	check("call_indirect", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpCallIndirect, 0, 0) })
	check("call_indirect $t1", func(expected *wasm.Body) { expected.OpIndexPair(wasm.OpCallIndirect, 0, 1) })
	check("select", func(expected *wasm.Body) { expected.Op(wasm.OpSelect) })
	check("select (result)", func(expected *wasm.Body) { expected.OpTypes(wasm.OpSelectTyped, nil) })
	check("select (result i32 i64)", func(expected *wasm.Body) { expected.OpTypes(wasm.OpSelectTyped, []wasm.ValueType{wasm.I32, wasm.I64}) })
	check("ref.null func", func(expected *wasm.Body) { expected.OpReferenceType(wasm.OpRefNull, wasm.FunctionReference) })
	check("br_table 5", func(expected *wasm.Body) { expected.OpBranchTable(wasm.OpBrTable, nil, 5) })
}
