package wasm

import (
	"bytes"
	"fmt"
	"math"
)

// LocalLimitError distinguishes resource exhaustion from a malformed binary.
type LocalLimitError struct{ Offset int }

func (failure LocalLimitError) Error() string {
	return fmt.Sprintf("binary offset %d: expanded locals exceed decoder resource limit", failure.Offset)
}

func (decoder *moduleDecoder) function(reader *moduleReader, function *Function) {
	// Count before expanding: a few bytes can describe billions of locals.
	start := reader.position
	var total uint64
	var previous ValueType
	reader.vector(func() {
		count := reader.unsigned()
		total += uint64(count)
		value := reader.valueType()
		if count == 0 || value == previous {
			reader.alternate = true
		}
		previous = value
		if total > math.MaxUint32 {
			reader.reject("too many locals")
		}
	})
	if reader.failure != nil {
		return
	}
	if total > uint64(decoder.remainingLocals) {
		reader.failure = LocalLimitError{Offset: reader.base + start}
		return
	}
	decoder.remainingLocals -= uint32(total)
	reader.position = start
	function.Locals = make([]ValueType, 0, total)
	reader.vector(func() {
		count := reader.unsigned()
		value := reader.valueType()
		for range count {
			function.Locals = append(function.Locals, value)
		}
	})
	function.Code = reader.expression(decoder.hasDataCount)
}

func (reader *moduleReader) expression(hasDataCount bool) []byte {
	start := reader.position
	var controls []Opcode
	for reader.failure == nil {
		offset := reader.position
		instruction, next, valid := Decode(reader.content, offset)
		if !valid {
			reader.reject("malformed instruction or missing end")
			break
		}
		switch instruction.Opcode {
		case OpBlock, OpLoop, OpIf:
			controls = append(controls, instruction.Opcode)
		case OpElse:
			if len(controls) == 0 || controls[len(controls)-1] != OpIf {
				reader.reject("unexpected else")
				return nil
			}
			controls[len(controls)-1] = OpElse
		case OpEnd:
			if len(controls) == 0 {
				reader.position = next
				return bytes.Clone(reader.content[start:offset])
			}
			controls = controls[:len(controls)-1]
		case OpMemoryInit, OpDataDrop:
			if !hasDataCount {
				reader.reject("data count section required")
			}
		}
		switch instruction.Instruction.Immediate {
		case ImmediateMemoryAccess, ImmediateMemoryAccessLane:
			if instruction.Alignment >= 32 {
				reader.reject("malformed memory alignment flags")
			}
		case ImmediateMemory, ImmediateMemoryPair, ImmediateDataMemory:
			// Reserved memory indices are literal zero bytes, not arbitrary LEB encodings.
			_, position, _ := readOpcode(reader.content, offset)
			if instruction.Instruction.Immediate == ImmediateDataMemory {
				_, position, _ = readUnsigned32(reader.content, position)
			}
			size := 1
			if instruction.Instruction.Immediate == ImmediateMemoryPair {
				size = 2
			}
			if next-position != size || reader.content[position] != 0 || reader.content[next-1] != 0 {
				reader.reject("expected zero memory index byte")
			}
		}
		reader.position = next
	}
	return nil
}
