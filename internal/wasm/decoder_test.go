package wasm

import (
	"math"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func TestDecodeRoundTripsEveryInstruction(test *testing.T) {
	table := Instructions()
	for position := range table {
		instruction := &table[position]
		var body Body
		writeWithDefaultImmediates(&body, instruction)
		decoded, next, wellFormed := Decode(body.Bytes(), 0)
		if !wellFormed || next != body.Length() {
			test.Fatalf("%s: well formed %v, next %d of %d", instruction.Name, wellFormed, next, body.Length())
		}
		if decoded.Opcode != instruction.Opcode || decoded.Instruction != instruction {
			test.Fatalf("%s: decoded as 0x%X", instruction.Name, decoded.Opcode)
		}
		var again Body
		writeDecoded(&again, decoded)
		expectBytes(test, instruction.Name, again.Bytes(), body.Bytes())

		for length := 0; length < body.Length(); length++ {
			_, next, wellFormed := Decode(body.Bytes()[:length], 0)
			if wellFormed || next != 0 {
				test.Fatalf("%s: truncated to %d bytes but accepted", instruction.Name, length)
			}
		}
	}
}

func TestDecodeImmediates(test *testing.T) {
	var body Body
	body.OpBlock(OpBlock, BlockType{Kind: BlockValue, Value: F64})
	body.OpBlock(OpLoop, BlockType{Kind: BlockTypeIndex, Index: 300})
	body.OpBlock(OpIf, BlockType{Kind: BlockEmpty})
	body.OpIndex(OpBr, 70000)
	body.OpBranchTable(OpBrTable, []uint32{1, 200, 3}, 4)
	body.OpIndex(OpCall, 129)
	body.OpIndexPair(OpCallIndirect, 5, 1)
	body.OpIndex(OpLocalGet, math.MaxUint32)
	body.OpIndex(OpGlobalSet, 2)
	body.OpIndex(OpTableGet, 3)
	body.OpIndexPair(OpTableCopy, 1, 2)
	body.OpIndexPair(OpTableInit, 9, 1)
	body.OpIndex(OpElemDrop, 9)
	body.OpIndex(OpMemoryGrow, 0)
	body.OpIndexPair(OpMemoryCopy, 0, 0)
	body.OpIndexPair(OpMemoryInit, 7, 0)
	body.OpIndex(OpDataDrop, 7)
	body.OpMemory(OpI64Load32U, 2, 0xFFFFFFF0)
	body.OpMemoryLane(OpV128Store16Lane, 1, 1000, 7)
	body.OpLane(OpF32x4ReplaceLane, 3)
	body.OpI32(OpI32Const, math.MinInt32)
	body.OpI32(OpI32Const, -1)
	body.OpI64(OpI64Const, math.MinInt64)
	body.OpI64(OpI64Const, math.MaxInt64)
	body.OpF32(OpF32Const, 0x7FC00001)
	body.OpF64(OpF64Const, 0xFFF8000000000123)
	body.OpBytes16(OpV128Const, [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16})
	body.OpBytes16(OpI8x16Shuffle, [16]byte{31, 30, 29, 28, 27, 26, 25, 24, 7, 6, 5, 4, 3, 2, 1, 0})
	body.OpTypes(OpSelectTyped, []ValueType{ExternalReference})
	body.OpReferenceType(OpRefNull, ExternalReference)
	body.Op(OpI32x4RelaxedDotI8x16I7x16AddS)
	body.Op(OpEnd)

	expected := []Decoded{
		{Opcode: OpBlock, Block: BlockType{Kind: BlockValue, Value: F64}},
		{Opcode: OpLoop, Block: BlockType{Kind: BlockTypeIndex, Index: 300}},
		{Opcode: OpIf},
		{Opcode: OpBr, Index: 70000},
		{Opcode: OpBrTable, Labels: []uint32{1, 200, 3}, Index: 4},
		{Opcode: OpCall, Index: 129},
		{Opcode: OpCallIndirect, Index: 5, SecondIndex: 1},
		{Opcode: OpLocalGet, Index: math.MaxUint32},
		{Opcode: OpGlobalSet, Index: 2},
		{Opcode: OpTableGet, Index: 3},
		{Opcode: OpTableCopy, Index: 1, SecondIndex: 2},
		{Opcode: OpTableInit, Index: 9, SecondIndex: 1},
		{Opcode: OpElemDrop, Index: 9},
		{Opcode: OpMemoryGrow},
		{Opcode: OpMemoryCopy},
		{Opcode: OpMemoryInit, Index: 7},
		{Opcode: OpDataDrop, Index: 7},
		{Opcode: OpI64Load32U, Alignment: 2, Offset: 0xFFFFFFF0},
		{Opcode: OpV128Store16Lane, Alignment: 1, Offset: 1000, Lane: 7},
		{Opcode: OpF32x4ReplaceLane, Lane: 3},
		{Opcode: OpI32Const, I32: math.MinInt32},
		{Opcode: OpI32Const, I32: -1},
		{Opcode: OpI64Const, I64: math.MinInt64},
		{Opcode: OpI64Const, I64: math.MaxInt64},
		{Opcode: OpF32Const, F32Bits: 0x7FC00001},
		{Opcode: OpF64Const, F64Bits: 0xFFF8000000000123},
		{Opcode: OpV128Const, Bytes16: [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}},
		{Opcode: OpI8x16Shuffle, Bytes16: [16]byte{31, 30, 29, 28, 27, 26, 25, 24, 7, 6, 5, 4, 3, 2, 1, 0}},
		{Opcode: OpSelectTyped, Types: []ValueType{ExternalReference}},
		{Opcode: OpRefNull, ReferenceType: ExternalReference},
		{Opcode: OpI32x4RelaxedDotI8x16I7x16AddS},
		{Opcode: OpEnd},
	}
	code := body.Bytes()
	offset := 0
	for _, want := range expected {
		want.Instruction, _ = Describe(want.Opcode)
		decoded, next, wellFormed := Decode(code, offset)
		if !wellFormed {
			test.Fatalf("%s at offset %d is not well formed", want.Instruction.Name, offset)
		}
		if !sameDecoded(decoded, want) {
			test.Fatalf("%s:\n  decoded  %+v\n  expected %+v", want.Instruction.Name, decoded, want)
		}
		offset = next
	}
	if offset != len(code) {
		test.Fatalf("stopped at %d of %d", offset, len(code))
	}
}

func TestDecodeRejectsMalformedBytes(test *testing.T) {
	malformed := map[string][]byte{
		"empty":                        {},
		"unknown opcode":               {0x06},
		"unknown 0xFC number":          {0xFC, 0x12},
		"unused 0xFD number":           {0xFD, 0x9A, 0x01},
		"huge prefixed number":         {0xFD, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F},
		"index longer than five bytes": {0x20, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00},
		"index above 32 bits":          {0x20, 0xFF, 0xFF, 0xFF, 0xFF, 0x7F},
		"i32.const out of range":       {0x41, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F},
		"i64.const too long":           {0x42, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00},
		"negative block type":          {0x02, 0x41},
		"ref.null of a number type":    {0xD0, 0x7F},
		"select with unknown type":     {0x1C, 0x01, 0x00},
		"select with huge count":       {0x1C, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F, 0x7F},
		"br_table with huge count":     {0x0E, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F, 0x00, 0x00},
		"br_table without default":     {0x0E, 0x02, 0x00, 0x00},
		"br_table truncated default":   {0x0E, 0x01, 0x02, 0x80},
		"select invalid second type":   {0x1C, 0x02, 0x7F, 0x00},
		"call_indirect missing table":  {0x11, 0x03},
		"short f32":                    {0x43, 0x00, 0x00, 0x00},
		"short v128":                   {0xFD, 0x0C, 0x00, 0x00},
	}
	for description, code := range malformed {
		for _, prefix := range [][]byte{nil, {0x41, 0x00}} {
			decoded, next, wellFormed := Decode(append(prefix, code...), len(prefix))
			if wellFormed || next != len(prefix) || !reflect.DeepEqual(decoded, Decoded{}) {
				test.Errorf("%s at %d: got %+v, next %d, ok %t", description, len(prefix), decoded, next, wellFormed)
			}
		}
	}
	for _, offset := range []int{-1, 1, 2, 100} {
		_, _, wellFormed := Decode([]byte{0x01}, offset)
		if wellFormed {
			test.Errorf("offset %d outside the code was accepted", offset)
		}
	}
}

func TestDecodeNeverPanicsOnRandomBytes(test *testing.T) {
	generator := rand.New(rand.NewSource(20261227))
	code := make([]byte, 64)
	for round := 0; round < 200000; round++ {
		for position := range code {
			code[position] = byte(generator.Intn(256))
		}
		// Prefixes and vectors are the interesting cases, so make them frequent.
		switch round % 4 {
		case 1:
			code[0] = 0xFD
		case 2:
			code[0] = 0xFC
		case 3:
			code[0] = []byte{0x0E, 0x1C, 0x02, 0xD0}[generator.Intn(4)]
		}
		length := generator.Intn(len(code) + 1)
		offset := 0
		for offset < length {
			_, next, wellFormed := Decode(code[:length], offset)
			if !wellFormed {
				break
			}
			if next <= offset || next > length {
				test.Fatalf("offset went from %d to %d in % X", offset, next, code[:length])
			}
			offset = next
		}
	}
}

func sameDecoded(first Decoded, second Decoded) bool {
	sameSlices := slices.Equal(first.Labels, second.Labels) && slices.Equal(first.Types, second.Types)
	sameIdentity := first.Opcode == second.Opcode && first.Instruction == second.Instruction
	sameIndices := first.Index == second.Index && first.SecondIndex == second.SecondIndex && first.Block == second.Block
	sameAccess := first.Alignment == second.Alignment && first.Offset == second.Offset && first.Lane == second.Lane
	sameNumbers := first.I32 == second.I32 && first.I64 == second.I64 && first.F32Bits == second.F32Bits && first.F64Bits == second.F64Bits
	sameRest := first.Bytes16 == second.Bytes16 && first.ReferenceType == second.ReferenceType
	return sameSlices && sameIdentity && sameIndices && sameAccess && sameNumbers && sameRest
}
