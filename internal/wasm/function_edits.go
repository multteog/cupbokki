package wasm

import (
	"fmt"
	"slices"
)

// Store original-to-current positions at the last explicit edit. The snapshot
// lets later unambiguous slice edits compose with the explicit permutation.
type itemOrder[Value comparable] struct {
	snapshot  []Value
	positions []int
}

type functionEdits struct {
	locals        *itemOrder[ValueType]
	labels, hints *itemOrder[Opcode]
}

func (order *itemOrder[Value]) match(before, after []Value) []int {
	if order == nil {
		return matchPositions(before, after)
	}
	next := matchPositions(order.snapshot, after)
	if next == nil {
		return order.positions
	}
	result := slices.Clone(order.positions)
	for original, position := range result {
		if position >= 0 {
			result[original] = next[position]
		}
	}
	return result
}

func (edits *functionEdits) localPositions(before, after []ValueType) []int {
	if edits == nil {
		return matchPositions(before, after)
	}
	return edits.locals.match(before, after)
}

func (edits *functionEdits) labelPositions(before, after []Opcode) []int {
	if edits == nil {
		return matchPositions(before, after)
	}
	return edits.labels.match(before, after)
}

func (edits *functionEdits) hintPositions(before, after []Opcode) []int {
	if edits == nil {
		return matchPositions(before, after)
	}
	return edits.hints.match(before, after)
}

func moveItems[Value comparable](before, after []Value, positions []int, move func(int) int) *itemOrder[Value] {
	result := &itemOrder[Value]{snapshot: slices.Clone(after), positions: make([]int, len(before))}
	for original := range before {
		position := original
		if positions != nil {
			position = positions[original]
		}
		if position >= 0 {
			position = move(position)
		}
		result.positions[original] = position
	}
	return result
}

func (function *Function) editState() (functionMetadata, functionEdits, error) {
	if function.origin == nil {
		return functionMetadata{}, functionEdits{}, fmt.Errorf("track references before editing a new function")
	}
	var edits functionEdits
	if function.edits != nil {
		edits = *function.edits
	}
	return function.origin.source.functions[function.origin.index], edits, nil
}

// SwapLocals exchanges two slots in Locals (excluding parameters). References
// and names follow the slots even if the types and names are identical.
func (function *Function) SwapLocals(first, second int) error {
	if first < 0 || second < 0 || first >= len(function.Locals) || second >= len(function.Locals) {
		return fmt.Errorf("local position outside declaration list")
	}
	if first == second {
		return nil
	}
	before, edits, failure := function.editState()
	if failure != nil {
		return failure
	}
	positions := edits.localPositions(before.locals, function.Locals)
	locals := slices.Clone(function.Locals)
	locals[first], locals[second] = locals[second], locals[first]
	edits.locals = moveItems(before.locals, locals, positions, func(position int) int {
		if position == first {
			return second
		}
		if position == second {
			return first
		}
		return position
	})
	function.edits = &edits
	function.Locals = locals
	return nil
}

func shiftPositions(position, delta int) func(int) int {
	return func(index int) int {
		if index < position {
			return index
		}
		if index == position && delta < 0 {
			return -1
		}
		return index + delta
	}
}

// WrapBlock surrounds a balanced range of instructions [start,end) in Code.
// Offsets refer to the current bytes before reference resolution.
func (function *Function) WrapBlock(start, end int, opcode Opcode, block BlockType) error {
	if opcode != OpBlock && opcode != OpLoop && opcode != OpIf {
		return fmt.Errorf("expected block, loop or if")
	}
	if start < 0 || start > end || end > len(function.Code) {
		return fmt.Errorf("invalid instruction range")
	}
	var opening Body
	opening.OpBlock(opcode, block)
	return function.changeBlock(start, end, opening.Bytes())
}

// UnwrapBlock removes an opener and its matching end. An if with an else
// cannot be flattened without an explicit choice of which arm to retain.
func (function *Function) UnwrapBlock(start int) error {
	return function.changeBlock(start, start, nil)
}

func (function *Function) changeBlock(start, end int, opening []byte) error {
	before, edits, failure := function.editState()
	if failure != nil {
		return failure
	}
	previous, failure := readControl(function.Code)
	if failure != nil {
		return failure
	}
	first, found := slices.BinarySearch(previous.boundaries, start)
	if !found {
		return fmt.Errorf("start is not an instruction boundary")
	}
	last, found := slices.BinarySearch(previous.boundaries, end)
	if !found {
		return fmt.Errorf("end is not an instruction boundary")
	}
	label, hint := 0, 0
	for _, instruction := range previous.opcodes[:first] {
		if opensBlock(instruction) {
			label++
		}
		if isHintSite(instruction) {
			hint++
		}
	}
	var code []byte
	delta := 1
	var kind Opcode
	if opening != nil {
		depth := 0
		for _, instruction := range previous.opcodes[first:last] {
			switch {
			case opensBlock(instruction):
				depth++
			case instruction == OpElse && depth == 0:
				return fmt.Errorf("range crosses else")
			case instruction == OpEnd:
				depth--
			}
			if depth < 0 {
				return fmt.Errorf("range crosses end")
			}
		}
		if depth != 0 {
			return fmt.Errorf("unbalanced instruction range")
		}
		kind = Opcode(opening[0])
		code = append(code, function.Code[:start]...)
		code = append(code, opening...)
		code = append(code, function.Code[start:end]...)
		code = append(code, byte(OpEnd))
		code = append(code, function.Code[end:]...)
	} else {
		if first >= len(previous.opcodes) || !opensBlock(previous.opcodes[first]) {
			return fmt.Errorf("expected block opener")
		}
		kind = previous.opcodes[first]
		delta = -1
		depth := 1
		for last = first + 1; last < len(previous.opcodes); last++ {
			instruction := previous.opcodes[last]
			if opensBlock(instruction) {
				depth++
			}
			if instruction == OpElse && depth == 1 {
				return fmt.Errorf("cannot unwrap if with else")
			}
			if instruction == OpEnd {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if depth != 0 {
			return fmt.Errorf("missing block end")
		}
		code = append(code, function.Code[:start]...)
		code = append(code, function.Code[previous.boundaries[first+1]:previous.boundaries[last]]...)
		code = append(code, function.Code[previous.boundaries[last+1]:]...)
	}
	updated, failure := readControl(code)
	if failure != nil {
		return failure
	}
	original, failure := readControl(before.code)
	if failure != nil {
		return failure
	}
	edits.labels = moveItems(original.labels, updated.labels, edits.labelPositions(original.labels, previous.labels), shiftPositions(label, delta))
	if kind == OpIf {
		edits.hints = moveItems(original.hints, updated.hints, edits.hintPositions(original.hints, previous.hints), shiftPositions(hint, delta))
	}
	function.Code = code
	function.edits = &edits
	return nil
}
