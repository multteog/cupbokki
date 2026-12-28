package wasm

import "strconv"

// blockSignature returns the parameters and results of a block type.
func (validator *functionValidator) blockSignature(block BlockType) ([]ValueType, []ValueType, bool) {
	switch block.Kind {
	case BlockEmpty:
		return nil, nil, true
	case BlockValue:
		code := int(block.Value)
		return nil, validator.context.everyValueType[code : code+1 : code+1], true
	}
	types := validator.context.module.Types
	if uint64(block.Index) >= uint64(len(types)) {
		return nil, nil, validator.fail(CodeInvalidBlockType, validator.instructionName+" uses type "+unsignedText(block.Index)+" but the module has "+strconv.Itoa(len(types))+" types")
	}
	blockType := &types[block.Index]
	return blockType.Parameters, blockType.Results, true
}

func (validator *functionValidator) checkBlockStart(decoded *Decoded) bool {
	parameters, results, known := validator.blockSignature(decoded.Block)
	if !known {
		return false
	}
	isIf := decoded.Opcode == OpIf
	if isIf && !validator.pop(I32) {
		return validator.failOperandsText("an i32 condition on top of " + describeTypes(parameters))
	}
	if !validator.popTypes(parameters) {
		return validator.failOperands(parameters)
	}
	validator.pushFrame(decoded.Opcode, parameters, results)
	return true
}

func (validator *functionValidator) checkElse() bool {
	top := &validator.frames[len(validator.frames)-1]
	if top.opcode != OpIf {
		return validator.fail(CodeUnbalancedControl, "else without a matching if")
	}
	if !validator.closeFrame() {
		return false
	}
	top.opcode = OpElse
	top.unreachable = false
	validator.values = append(validator.values, top.parameters...)
	return true
}

func (validator *functionValidator) checkEnd() bool {
	if len(validator.frames) == 1 {
		return validator.fail(CodeUnbalancedControl, "end without a matching block, loop or if")
	}
	if !validator.closeFrame() {
		return false
	}
	top := &validator.frames[len(validator.frames)-1]
	ifWithoutElse := top.opcode == OpIf
	if ifWithoutElse && !sameTypes(top.parameters, top.results) {
		return validator.fail(CodeOperandTypeMismatch, "if without else must leave its parameters "+describeTypes(top.parameters)+" as its results "+describeTypes(top.results))
	}
	results := top.results
	validator.frames = validator.frames[:len(validator.frames)-1]
	validator.values = append(validator.values, results...)
	return true
}

func (validator *functionValidator) checkBranch(label uint32) bool {
	if !validator.labelExists(label) {
		return validator.failLabel(label)
	}
	expected := validator.labelTypes(label)
	if !validator.popTypes(expected) {
		return validator.failOperands(expected)
	}
	validator.markUnreachable()
	return true
}

func (validator *functionValidator) checkBranchIf(label uint32) bool {
	if !validator.labelExists(label) {
		return validator.failLabel(label)
	}
	expected := validator.labelTypes(label)
	if !validator.pop(I32) {
		return validator.failOperandsText("an i32 condition on top of " + describeTypes(expected))
	}
	if !validator.popTypes(expected) {
		return validator.failOperands(expected)
	}
	validator.values = append(validator.values, expected...)
	return true
}

// checkBranchTable reads br_table itself so that the labels need no allocation.
// offset is the position after the opcode; the offset after the instruction is returned.
func (validator *functionValidator) checkBranchTable(code []byte, offset int) (int, bool) {
	labelCount, labelsStart, wellFormed := readUnsigned32(code, offset)
	if !wellFormed {
		return offset, validator.failMalformed(code, offset-1)
	}
	next := labelsStart
	for position := uint32(0); position < labelCount; position++ {
		_, next, wellFormed = readUnsigned32(code, next)
		if !wellFormed {
			return offset, validator.failMalformed(code, offset-1)
		}
	}
	fallback, next, wellFormed := readUnsigned32(code, next)
	if !wellFormed {
		return offset, validator.failMalformed(code, offset-1)
	}

	if !validator.pop(I32) {
		return next, validator.failOperandsText("an i32 selector")
	}
	if !validator.labelExists(fallback) {
		return next, validator.failLabel(fallback)
	}
	fallbackTypes := validator.labelTypes(fallback)
	labelOffset := labelsStart
	for position := uint32(0); position < labelCount; position++ {
		var label uint32
		label, labelOffset, _ = readUnsigned32(code, labelOffset)
		if !validator.labelExists(label) {
			return next, validator.failLabel(label)
		}
		expected := validator.labelTypes(label)
		if len(expected) != len(fallbackTypes) {
			return next, validator.fail(CodeInvalidLabel, "br_table label "+unsignedText(label)+" takes "+strconv.Itoa(len(expected))+" values but the default label takes "+strconv.Itoa(len(fallbackTypes)))
		}
		if !validator.holdsTypes(expected) {
			return next, validator.failOperandsText("an i32 selector on top of " + describeTypes(expected))
		}
	}
	if !validator.holdsTypes(fallbackTypes) {
		return next, validator.failOperandsText("an i32 selector on top of " + describeTypes(fallbackTypes))
	}
	validator.markUnreachable()
	return next, true
}

// checkTypedSelect reads the typed select itself so that the type list needs no allocation.
func (validator *functionValidator) checkTypedSelect(code []byte, offset int) (int, bool) {
	typeCount, next, wellFormed := readUnsigned32(code, offset)
	enoughBytes := wellFormed && uint64(typeCount) <= uint64(len(code)-next)
	if !enoughBytes {
		return offset, validator.failMalformed(code, offset-1)
	}
	typesStart := next
	for position := uint32(0); position < typeCount; position++ {
		if !isValueType(code[next]) {
			return offset, validator.failMalformed(code, offset-1)
		}
		next++
	}
	if typeCount != 1 {
		return next, validator.fail(CodeInvalidSelect, "select names "+unsignedText(typeCount)+" types but must name exactly one")
	}
	selected := ValueType(code[typesStart])
	operandsMatch := validator.pop(I32) && validator.pop(selected) && validator.pop(selected)
	if !operandsMatch {
		return next, validator.failOperandsText("[" + describeType(selected) + " " + describeType(selected) + " i32]")
	}
	validator.push(selected)
	return next, true
}

func (validator *functionValidator) checkSelect() bool {
	if !validator.pop(I32) {
		return validator.failOperandsText("two operands of one type and an i32 condition")
	}
	second, secondPresent := validator.popAny()
	first, firstPresent := validator.popAny()
	if !secondPresent || !firstPresent {
		return validator.failOperandsText("two operands of one type and an i32 condition")
	}
	firstAllowed := first == unknownType || isNumericOrVectorType(first)
	secondAllowed := second == unknownType || isNumericOrVectorType(second)
	if !firstAllowed || !secondAllowed {
		return validator.fail(CodeInvalidSelect, "select without a type accepts only number and vector operands but the stack holds "+validator.operandsBefore())
	}
	bothKnown := first != unknownType && second != unknownType
	if bothKnown && first != second {
		return validator.failOperandsText("two operands of one type and an i32 condition")
	}
	if first == unknownType {
		first = second
	}
	validator.push(first)
	return true
}
