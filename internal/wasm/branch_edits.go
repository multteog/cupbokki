package wasm

import (
	"fmt"

	"github.com/multteog/cupbokki/internal/binary"
)

type controlLayout struct {
	boundaries             []int
	opcodes, labels, hints []Opcode
	jumps                  []string
}

func opensBlock(opcode Opcode) bool { return opcode == OpBlock || opcode == OpLoop || opcode == OpIf }
func isHintSite(opcode Opcode) bool { return opcode == OpIf || opcode == OpBrIf }
func isJump(opcode Opcode) bool     { return opcode == OpBr || opcode == OpBrIf || opcode == OpBrTable }

func readControl(code []byte) (controlLayout, error) {
	var layout controlLayout
	var stack []Opcode
	for offset := 0; offset < len(code); {
		instruction, next, valid := Decode(code, offset)
		if !valid {
			return layout, fmt.Errorf("malformed instruction at byte %d", offset)
		}
		opcode := instruction.Opcode
		layout.boundaries = append(layout.boundaries, offset)
		layout.opcodes = append(layout.opcodes, opcode)
		switch {
		case opensBlock(opcode):
			stack = append(stack, opcode)
			layout.labels = append(layout.labels, opcode)
		case opcode == OpEnd:
			if len(stack) == 0 {
				return layout, fmt.Errorf("unexpected end at byte %d", offset)
			}
			stack = stack[:len(stack)-1]
		case opcode == OpElse:
			if len(stack) == 0 || stack[len(stack)-1] != OpIf {
				return layout, fmt.Errorf("unexpected else at byte %d", offset)
			}
			stack[len(stack)-1] = OpElse
		case isJump(opcode):
			layout.jumps = append(layout.jumps, string(code[offset:next]))
		}
		if isHintSite(opcode) {
			layout.hints = append(layout.hints, opcode)
		}
		offset = next
	}
	if len(stack) != 0 {
		return layout, fmt.Errorf("missing end after block edit")
	}
	layout.boundaries = append(layout.boundaries, len(code))
	return layout, nil
}

// The implicit function label occupies stack slot zero. Explicit labels are
// numbered by opening order, independently of their current nesting level.
func (layout controlLayout) walkJumps(visit func(int, int, []int, []int) error) error {
	stack := []int{0}
	active := make([]int, len(layout.labels)+1)
	label, jump := 0, 0
	for position, opcode := range layout.opcodes {
		switch {
		case opensBlock(opcode):
			label++
			active[label] = len(stack)
			stack = append(stack, label)
		case opcode == OpEnd:
			active[stack[len(stack)-1]] = 0
			stack = stack[:len(stack)-1]
		case isJump(opcode):
			if failure := visit(jump, layout.boundaries[position], stack, active); failure != nil {
				return failure
			}
			jump++
		}
	}
	return nil
}

// Each old jump operand names a label, not a depth to reuse in the new tree.
// Include the final fallback operand of br_table, but never its vector length.
func (function *Function) rewriteBranches(original []byte) ([]byte, error) {
	before, failure := readControl(original)
	if failure != nil {
		return nil, failure
	}
	after, failure := readControl(function.Code)
	if failure != nil {
		return nil, failure
	}
	if len(before.jumps) == 0 || len(after.jumps) == 0 {
		return function.Code, nil
	}
	labels := positionsLookup(function.edits.labelPositions(before.labels, after.labels), 0)
	jumps := positionsLookup(matchPositions(before.jumps, after.jumps), 0)
	targets := make([][]int, len(after.jumps))
	failure = before.walkJumps(func(jump, offset int, stack, active []int) error {
		current, found := jumps(uint32(jump))
		if !found {
			return nil
		}
		instruction, _, _ := Decode(original, offset)
		for _, depth := range append(instruction.Labels, instruction.Index) {
			if uint64(depth) >= uint64(len(stack)) {
				return fmt.Errorf("invalid original branch depth at byte %d", offset)
			}
			target := stack[len(stack)-1-int(depth)]
			if target != 0 {
				moved, exists := labels(uint32(target - 1))
				if !exists {
					return fmt.Errorf("branch at byte %d targets deleted label %d", offset, target-1)
				}
				target = int(moved) + 1
			}
			targets[current] = append(targets[current], target)
		}
		return nil
	})
	if failure != nil {
		return nil, failure
	}
	var output binary.Writer
	copied := 0
	failure = after.walkJumps(func(jump, offset int, stack, active []int) error {
		position := offset + 1
		if function.Code[offset] == byte(OpBrTable) {
			_, position, _ = readUnsigned32(function.Code, position)
		}
		for _, target := range targets[jump] {
			if target != 0 && active[target] == 0 {
				return fmt.Errorf("branch at byte %d targets a label outside its scope", offset)
			}
			depth := len(stack) - 1 - active[target]
			old, next, _ := readUnsigned32(function.Code, position)
			if uint32(depth) != old {
				output.Raw(function.Code[copied:position])
				output.Unsigned(uint64(depth))
				copied = next
			}
			position = next
		}
		return nil
	})
	if failure != nil {
		return nil, failure
	}
	if copied == 0 {
		return function.Code, nil
	}
	output.Raw(function.Code[copied:])
	return output.Bytes, nil
}
