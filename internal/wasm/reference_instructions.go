package wasm

import (
	"fmt"

	"github.com/multteog/cupbokki/internal/binary"
)

// Patch only changed immediates. In particular, preserve padded opcodes,
// unchanged operands of paired instructions and unrelated instruction bytes.
func (edit *referenceEdit) expression(code []byte, locals indexLookup) []byte {
	var output binary.Writer
	copied := 0
	for offset := 0; offset < len(code) && edit.failure == nil; {
		instruction, next, valid := Decode(code, offset)
		if !valid {
			edit.failure = fmt.Errorf("malformed instruction at byte %d", offset)
			break
		}
		first, second := instruction.Index, instruction.SecondIndex
		signed := false
		switch instruction.Instruction.Immediate {
		case ImmediateBlock:
			if instruction.Block.Kind == BlockTypeIndex {
				signed = true
				first = edit.index(TypeNames, instruction.Block.Index)
			}
		case ImmediateFunction:
			first = edit.index(FunctionNames, first)
		case ImmediateLocal:
			if locals != nil {
				var found bool
				first, found = locals(first)
				if !found {
					edit.failure = fmt.Errorf("reference to deleted local %d at byte %d", instruction.Index, offset)
				}
			}
		case ImmediateGlobal:
			first = edit.index(GlobalNames, first)
		case ImmediateCallIndirect:
			first, second = edit.index(TypeNames, first), edit.index(TableNames, second)
		case ImmediateTable:
			first = edit.index(TableNames, first)
		case ImmediateTablePair:
			first, second = edit.index(TableNames, first), edit.index(TableNames, second)
		case ImmediateElementTable:
			first, second = edit.index(ElementNames, first), edit.index(TableNames, second)
		case ImmediateElement:
			first = edit.index(ElementNames, first)
		case ImmediateData:
			first = edit.index(DataNames, first)
		case ImmediateDataMemory:
			first = edit.index(DataNames, first)
			edit.memoryZero()
		case ImmediateMemory, ImmediateMemoryPair, ImmediateMemoryAccess, ImmediateMemoryAccessLane:
			edit.memoryZero()
		}
		if signed && first != instruction.Block.Index {
			output.Raw(code[copied : offset+1])
			output.Signed(int64(first))
			copied = next
		} else if !signed && (first != instruction.Index || second != instruction.SecondIndex) {
			_, start, _ := readOpcode(code, offset)
			_, middle, _ := readUnsigned32(code, start)
			if first != instruction.Index {
				output.Raw(code[copied:start])
				output.Unsigned(uint64(first))
				copied = middle
			}
			if second != instruction.SecondIndex {
				output.Raw(code[copied:middle])
				output.Unsigned(uint64(second))
				copied = next
			}
		}
		offset = next
	}
	if copied == 0 {
		return code
	}
	output.Raw(code[copied:])
	return output.Bytes
}

// Memory operations in WebAssembly 2.0 can only address memory zero.
func (edit *referenceEdit) memoryZero() {
	if edit.index(MemoryNames, 0) != 0 && edit.failure == nil {
		edit.failure = fmt.Errorf("memory 0 moved to an unsupported nonzero index")
	}
}
