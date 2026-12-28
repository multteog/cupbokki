package wasm

import (
	"bytes"
	"testing"
)

func expectBytes(test *testing.T, description string, actual []byte, expected []byte) {
	test.Helper()
	if !bytes.Equal(actual, expected) {
		test.Fatalf("%s:\n  actual   % X\n  expected % X", description, actual, expected)
	}
}

// writeWithDefaultImmediates writes the instruction with zero immediates and its natural alignment.
func writeWithDefaultImmediates(body *Body, instruction *Instruction) {
	opcode := instruction.Opcode
	switch instruction.Immediate {
	case ImmediateNone:
		body.Op(opcode)
	case ImmediateBlock:
		body.OpBlock(opcode, BlockType{Kind: BlockEmpty})
	case ImmediateLabel, ImmediateFunction, ImmediateLocal, ImmediateGlobal, ImmediateTable,
		ImmediateElement, ImmediateMemory, ImmediateData:
		body.OpIndex(opcode, 0)
	case ImmediateCallIndirect, ImmediateTablePair, ImmediateElementTable, ImmediateMemoryPair, ImmediateDataMemory:
		body.OpIndexPair(opcode, 0, 0)
	case ImmediateBranchTable:
		body.OpBranchTable(opcode, nil, 0)
	case ImmediateMemoryAccess:
		body.OpMemory(opcode, instruction.NaturalAlignment, 0)
	case ImmediateMemoryAccessLane:
		body.OpMemoryLane(opcode, instruction.NaturalAlignment, 0, 0)
	case ImmediateLane:
		body.OpLane(opcode, 0)
	case ImmediateI32:
		body.OpI32(opcode, 0)
	case ImmediateI64:
		body.OpI64(opcode, 0)
	case ImmediateF32:
		body.OpF32(opcode, 0)
	case ImmediateF64:
		body.OpF64(opcode, 0)
	case ImmediateBytes16, ImmediateShuffle:
		body.OpBytes16(opcode, [16]byte{})
	case ImmediateSelectTypes:
		body.OpTypes(opcode, []ValueType{I32})
	case ImmediateReferenceType:
		body.OpReferenceType(opcode, FunctionReference)
	}
}

// writeDecoded writes a decoded instruction back, so a round trip can be compared byte for byte.
func writeDecoded(body *Body, decoded Decoded) {
	opcode := decoded.Opcode
	switch decoded.Instruction.Immediate {
	case ImmediateNone:
		body.Op(opcode)
	case ImmediateBlock:
		body.OpBlock(opcode, decoded.Block)
	case ImmediateLabel, ImmediateFunction, ImmediateLocal, ImmediateGlobal, ImmediateTable,
		ImmediateElement, ImmediateMemory, ImmediateData:
		body.OpIndex(opcode, decoded.Index)
	case ImmediateCallIndirect, ImmediateTablePair, ImmediateElementTable, ImmediateMemoryPair, ImmediateDataMemory:
		body.OpIndexPair(opcode, decoded.Index, decoded.SecondIndex)
	case ImmediateBranchTable:
		body.OpBranchTable(opcode, decoded.Labels, decoded.Index)
	case ImmediateMemoryAccess:
		body.OpMemory(opcode, decoded.Alignment, decoded.Offset)
	case ImmediateMemoryAccessLane:
		body.OpMemoryLane(opcode, decoded.Alignment, decoded.Offset, decoded.Lane)
	case ImmediateLane:
		body.OpLane(opcode, decoded.Lane)
	case ImmediateI32:
		body.OpI32(opcode, decoded.I32)
	case ImmediateI64:
		body.OpI64(opcode, decoded.I64)
	case ImmediateF32:
		body.OpF32(opcode, decoded.F32Bits)
	case ImmediateF64:
		body.OpF64(opcode, decoded.F64Bits)
	case ImmediateBytes16, ImmediateShuffle:
		body.OpBytes16(opcode, decoded.Bytes16)
	case ImmediateSelectTypes:
		body.OpTypes(opcode, decoded.Types)
	case ImmediateReferenceType:
		body.OpReferenceType(opcode, decoded.ReferenceType)
	}
}

// addFunction appends a function, names it and exports it. It returns the function index.
func addFunction(module *Module, name string, functionType FunctionType, locals []ValueType, build func(body *Body)) uint32 {
	var body Body
	build(&body)
	functionIndex := uint32(module.ImportCount(ExternalFunction) + len(module.Functions))
	module.Functions = append(module.Functions, Function{
		TypeIndex:  module.TypeIndex(functionType),
		Locals:     locals,
		Code:       body.Bytes(),
		Identifier: name,
	})
	module.Exports = append(module.Exports, Export{Name: name, Kind: ExternalFunction, Index: functionIndex})
	return functionIndex
}

func constantI32(value int32) []byte {
	var body Body
	body.OpI32(OpI32Const, value)
	return body.Bytes()
}
