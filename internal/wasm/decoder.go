package wasm

import (
	"math"

	"github.com/multteog/cupbokki/internal/binary"
)

const (
	longestUnsigned32 = 5
	longestSigned32   = 5
	longestSigned33   = 5
	longestSigned64   = 10
)

func readUnsigned32(code []byte, offset int) (uint32, int, bool) {
	value, next, wellFormed := binary.ReadUnsigned(code, offset)
	fits := wellFormed && value <= math.MaxUint32 && next-offset <= longestUnsigned32
	if !fits {
		return 0, offset, false
	}
	return uint32(value), next, true
}

func readSigned32(code []byte, offset int) (int32, int, bool) {
	value, next, wellFormed := binary.ReadSigned(code, offset)
	fits := wellFormed && value >= math.MinInt32 && value <= math.MaxInt32 && next-offset <= longestSigned32
	if !fits {
		return 0, offset, false
	}
	return int32(value), next, true
}

func readSigned64(code []byte, offset int) (int64, int, bool) {
	value, next, wellFormed := binary.ReadSigned(code, offset)
	fits := wellFormed && next-offset <= longestSigned64
	if !fits {
		return 0, offset, false
	}
	// The tenth byte holds only bit 63; its other value bits must repeat that sign bit.
	usesEveryByte := next-offset == longestSigned64
	if usesEveryByte && code[next-1] != 0x00 && code[next-1] != 0x7F {
		return 0, offset, false
	}
	return value, next, true
}

func readByte(code []byte, offset int) (byte, int, bool) {
	if offset < 0 || offset >= len(code) {
		return 0, offset, false
	}
	return code[offset], offset + 1, true
}

func isReferenceType(code byte) bool {
	return ValueType(code) == FunctionReference || ValueType(code) == ExternalReference
}

func isValueType(code byte) bool {
	switch ValueType(code) {
	case I32, I64, F32, F64, V128, FunctionReference, ExternalReference:
		return true
	}
	return false
}

func readOpcode(code []byte, offset int) (Opcode, int, bool) {
	first, next, present := readByte(code, offset)
	if !present {
		return 0, offset, false
	}
	isPrefix := first == prefixMiscellaneous || first == prefixVector
	if !isPrefix {
		return Opcode(first), next, true
	}
	number, next, wellFormed := readUnsigned32(code, next)
	if !wellFormed || number > 0xFFFF {
		return 0, offset, false
	}
	return Opcode(first)<<16 | Opcode(number), next, true
}

func readBlockType(code []byte, offset int) (BlockType, int, bool) {
	first, next, present := readByte(code, offset)
	if !present {
		return BlockType{}, offset, false
	}
	if first == 0x40 {
		return BlockType{Kind: BlockEmpty}, next, true
	}
	if isValueType(first) {
		return BlockType{Kind: BlockValue, Value: ValueType(first)}, next, true
	}
	index, next, wellFormed := binary.ReadSigned(code, offset)
	fits := wellFormed && index >= 0 && index <= math.MaxUint32 && next-offset <= longestSigned33
	if !fits {
		return BlockType{}, offset, false
	}
	return BlockType{Kind: BlockTypeIndex, Index: uint32(index)}, next, true
}

func readFixed32(code []byte, offset int) (uint32, int, bool) {
	if offset < 0 || len(code)-offset < 4 {
		return 0, offset, false
	}
	value := uint32(code[offset]) | uint32(code[offset+1])<<8 | uint32(code[offset+2])<<16 | uint32(code[offset+3])<<24
	return value, offset + 4, true
}

func readFixed64(code []byte, offset int) (uint64, int, bool) {
	low, next, lowPresent := readFixed32(code, offset)
	high, next, highPresent := readFixed32(code, next)
	if !lowPresent || !highPresent {
		return 0, offset, false
	}
	return uint64(low) | uint64(high)<<32, next, true
}

// Decode reads the instruction that starts at offset in code.
// It returns the instruction, the offset after it, and whether the bytes were well formed.
// When the bytes are malformed the returned offset is the one that was passed in.
// Index holds a single index immediate (for br_table the default label); Index and SecondIndex
// hold two indices in binary order; ReferenceType holds the type of ref.null.
func Decode(code []byte, offset int) (Decoded, int, bool) {
	decoded, next, wellFormed := decodeInstruction(code, offset)
	if !wellFormed {
		return Decoded{}, offset, false
	}
	return decoded, next, true
}

func decodeInstruction(code []byte, offset int) (Decoded, int, bool) {
	var decoded Decoded
	opcode, next, wellFormed := readOpcode(code, offset)
	if !wellFormed {
		return decoded, offset, false
	}
	instruction, known := Describe(opcode)
	if !known {
		return decoded, offset, false
	}
	decoded.Opcode = opcode
	decoded.Instruction = instruction

	switch instruction.Immediate {
	case ImmediateNone:
	case ImmediateBlock:
		decoded.Block, next, wellFormed = readBlockType(code, next)
	case ImmediateLabel, ImmediateFunction, ImmediateLocal, ImmediateGlobal, ImmediateTable,
		ImmediateElement, ImmediateMemory, ImmediateData:
		decoded.Index, next, wellFormed = readUnsigned32(code, next)
	case ImmediateCallIndirect, ImmediateTablePair, ImmediateElementTable, ImmediateMemoryPair, ImmediateDataMemory:
		decoded.Index, next, wellFormed = readUnsigned32(code, next)
		if wellFormed {
			decoded.SecondIndex, next, wellFormed = readUnsigned32(code, next)
		}
	case ImmediateBranchTable:
		return decodeBranchTable(code, next, decoded)
	case ImmediateMemoryAccess, ImmediateMemoryAccessLane:
		decoded.Alignment, next, wellFormed = readUnsigned32(code, next)
		if wellFormed {
			decoded.Offset, next, wellFormed = readUnsigned32(code, next)
		}
		needsLane := instruction.Immediate == ImmediateMemoryAccessLane
		if wellFormed && needsLane {
			decoded.Lane, next, wellFormed = readByte(code, next)
		}
	case ImmediateLane:
		decoded.Lane, next, wellFormed = readByte(code, next)
	case ImmediateI32:
		decoded.I32, next, wellFormed = readSigned32(code, next)
	case ImmediateI64:
		decoded.I64, next, wellFormed = readSigned64(code, next)
	case ImmediateF32:
		decoded.F32Bits, next, wellFormed = readFixed32(code, next)
	case ImmediateF64:
		decoded.F64Bits, next, wellFormed = readFixed64(code, next)
	case ImmediateBytes16, ImmediateShuffle:
		wellFormed = len(code)-next >= 16
		if wellFormed {
			copy(decoded.Bytes16[:], code[next:next+16])
			next += 16
		}
	case ImmediateSelectTypes:
		return decodeSelectTypes(code, next, decoded)
	case ImmediateReferenceType:
		var referenceType byte
		referenceType, next, wellFormed = readByte(code, next)
		wellFormed = wellFormed && isReferenceType(referenceType)
		decoded.ReferenceType = ValueType(referenceType)
	default:
		wellFormed = false
	}
	return decoded, next, wellFormed
}

func decodeBranchTable(code []byte, offset int, decoded Decoded) (Decoded, int, bool) {
	count, next, wellFormed := readUnsigned32(code, offset)
	// Every label takes at least one byte, so a larger count cannot be honest.
	plausible := wellFormed && uint64(count) < uint64(len(code)-next)
	if !plausible {
		return decoded, offset, false
	}
	decoded.Labels = make([]uint32, count)
	for position := range decoded.Labels {
		decoded.Labels[position], next, wellFormed = readUnsigned32(code, next)
		if !wellFormed {
			return decoded, offset, false
		}
	}
	decoded.Index, next, wellFormed = readUnsigned32(code, next)
	return decoded, next, wellFormed
}

func decodeSelectTypes(code []byte, offset int, decoded Decoded) (Decoded, int, bool) {
	count, next, wellFormed := readUnsigned32(code, offset)
	plausible := wellFormed && uint64(count) <= uint64(len(code)-next)
	if !plausible {
		return decoded, offset, false
	}
	decoded.Types = make([]ValueType, count)
	for position := range decoded.Types {
		if !isValueType(code[next]) {
			return decoded, offset, false
		}
		decoded.Types[position] = ValueType(code[next])
		next++
	}
	return decoded, next, true
}
