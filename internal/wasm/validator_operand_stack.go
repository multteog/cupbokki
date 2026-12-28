package wasm

import "strconv"

// operandsBefore lists the operands the current instruction could see when it started.
func (validator *functionValidator) operandsBefore() string {
	visible := validator.values[validator.frameHeightBefore:validator.heightBefore]
	description := "["
	truncated := len(visible) > shownOperandLimit
	if truncated {
		visible = visible[len(visible)-shownOperandLimit:]
	}
	if truncated || validator.frameUnreachable {
		description += "..."
		if len(visible) > 0 {
			description += " "
		}
	}
	for position, valueType := range visible {
		if position > 0 {
			description += " "
		}
		description += describeType(valueType)
	}
	return description + "]"
}

func (validator *functionValidator) failOperands(expected []ValueType) bool {
	return validator.fail(CodeOperandTypeMismatch, validator.instructionName+" expects "+describeTypes(expected)+" but the stack holds "+validator.operandsBefore())
}

func (validator *functionValidator) failOperandsText(expected string) bool {
	return validator.fail(CodeOperandTypeMismatch, validator.instructionName+" expects "+expected+" but the stack holds "+validator.operandsBefore())
}

func (validator *functionValidator) failIndex(kind string, index uint32, count int) bool {
	return validator.fail(CodeIndexOutOfRange, validator.instructionName+" names "+kind+" "+unsignedText(index)+" but only "+strconv.Itoa(count)+" exist")
}

// popAny removes the top operand. The type is unknownType when the code is unreachable and the
// frame has no operand left. It reports false when a reachable frame has no operand left.
func (validator *functionValidator) popAny() (ValueType, bool) {
	top := &validator.frames[len(validator.frames)-1]
	last := len(validator.values) - 1
	if last < top.height {
		return unknownType, top.unreachable
	}
	valueType := validator.values[last]
	validator.values = validator.values[:last]
	return valueType, true
}

func (validator *functionValidator) pop(expected ValueType) bool {
	actual, present := validator.popAny()
	return present && (actual == expected || actual == unknownType)
}

func (validator *functionValidator) popTypes(expected []ValueType) bool {
	for position := len(expected) - 1; position >= 0; position-- {
		if !validator.pop(expected[position]) {
			return false
		}
	}
	return true
}

func (validator *functionValidator) push(valueType ValueType) {
	validator.values = append(validator.values, valueType)
}

// holdsTypes reports whether the top of the stack matches expected, without changing the stack.
func (validator *functionValidator) holdsTypes(expected []ValueType) bool {
	top := &validator.frames[len(validator.frames)-1]
	stackPosition := len(validator.values) - 1
	for position := len(expected) - 1; position >= 0; position-- {
		if stackPosition < top.height {
			return top.unreachable
		}
		actual := validator.values[stackPosition]
		if actual != expected[position] && actual != unknownType {
			return false
		}
		stackPosition--
	}
	return true
}

func (validator *functionValidator) markUnreachable() {
	top := &validator.frames[len(validator.frames)-1]
	validator.values = validator.values[:top.height]
	top.unreachable = true
}

func (validator *functionValidator) pushFrame(opcode Opcode, parameters []ValueType, results []ValueType) {
	validator.frames = append(validator.frames, controlFrame{opcode: opcode, parameters: parameters, results: results, height: len(validator.values)})
	validator.values = append(validator.values, parameters...)
}

// closeFrame checks that the top frame ends with exactly its results. It leaves the stack at
// the height the frame started with and does not remove the frame.
func (validator *functionValidator) closeFrame() bool {
	top := &validator.frames[len(validator.frames)-1]
	if !validator.popTypes(top.results) {
		return validator.failOperands(top.results)
	}
	if len(validator.values) != top.height {
		validator.values = validator.values[:validator.heightBefore]
		return validator.fail(CodeValuesLeftOnStack, validator.instructionName+" expects exactly "+describeTypes(top.results)+" but the stack holds "+validator.operandsBefore())
	}
	return true
}

func (validator *functionValidator) labelTypes(label uint32) []ValueType {
	frame := &validator.frames[len(validator.frames)-1-int(label)]
	if frame.opcode == OpLoop {
		return frame.parameters
	}
	return frame.results
}

func (validator *functionValidator) labelExists(label uint32) bool {
	return uint64(label) < uint64(len(validator.frames))
}

func (validator *functionValidator) failLabel(label uint32) bool {
	return validator.fail(CodeInvalidLabel, validator.instructionName+" names label "+unsignedText(label)+" but only "+strconv.Itoa(len(validator.frames))+" enclosing labels exist")
}

func (validator *functionValidator) localType(index uint32) (ValueType, bool) {
	parameterCount := len(validator.parameters)
	if uint64(index) < uint64(parameterCount) {
		return validator.parameters[index], true
	}
	localPosition := uint64(index) - uint64(parameterCount)
	if localPosition < uint64(len(validator.function.Locals)) {
		return validator.function.Locals[localPosition], true
	}
	return unknownType, false
}
