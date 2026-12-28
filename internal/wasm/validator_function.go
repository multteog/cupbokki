package wasm

import (
	"strconv"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
)

const (
	shownOperandLimit    = 8
	shuffleLaneLimit     = 32
	initialValueCapacity = 64
	initialFrameCapacity = 16
)

// controlFrame is one entry of the control stack: the function itself, a block, a loop,
// an if or the else part of an if.
type controlFrame struct {
	opcode      Opcode
	parameters  []ValueType
	results     []ValueType
	height      int
	unreachable bool
}

// functionValidator checks one function body at a time. Its stacks are reused between bodies,
// so the hot loop does not allocate.
type functionValidator struct {
	context         *validationContext
	function        *Function
	parameters      []ValueType
	values          []ValueType
	frames          []controlFrame
	instructionName string
	offset          int
	// heightBefore and frameHeightBefore describe the operand stack when the current
	// instruction started, so a mismatch can show the operands the instruction found.
	heightBefore      int
	frameHeightBefore int
	frameUnreachable  bool
	failureCode       string
	failureMessage    string
}

func validateFunctionBodies(context *validationContext, pool *parallel.Pool) []diagnostic.Diagnostic {
	functions := context.module.Functions
	findings := make([]diagnostic.Diagnostic, len(functions))
	importedFunctionCount := len(context.functionTypes) - len(functions)
	idleValidators := make(chan *functionValidator, pool.Jobs())
	pool.Each(len(functions), func(position int) {
		var validator *functionValidator
		select {
		case validator = <-idleValidators:
		default:
			validator = &functionValidator{
				context: context,
				values:  make([]ValueType, 0, initialValueCapacity),
				frames:  make([]controlFrame, 0, initialFrameCapacity),
			}
		}
		function := &functions[position]
		functionIndex := importedFunctionCount + position
		valid := validator.check(function, context.functionTypes[functionIndex])
		if !valid {
			location := describeItem("function", functionIndex, function.Identifier) + " at offset " + strconv.Itoa(validator.offset) + ": "
			findings[position] = context.newDiagnostic(validator.failureCode, location+validator.failureMessage)
		}
		select {
		case idleValidators <- validator:
		default:
		}
	})
	return findings
}

func (validator *functionValidator) fail(code string, message string) bool {
	validator.failureCode = code
	validator.failureMessage = message
	return false
}

// check validates one body. A function whose type is missing was already reported at module level.
func (validator *functionValidator) check(function *Function, functionType *FunctionType) bool {
	if functionType == nil {
		return true
	}
	validator.function = function
	validator.parameters = functionType.Parameters
	validator.values = validator.values[:0]
	validator.frames = append(validator.frames[:0], controlFrame{opcode: OpBlock, results: functionType.Results})
	validator.offset = 0
	validator.instructionName = ""
	for position, local := range function.Locals {
		if !isValueType(byte(local)) {
			return validator.fail(CodeInvalidLocalType, "local "+strconv.Itoa(len(validator.parameters)+position)+" has the invalid value type "+describeType(local))
		}
	}
	return validator.checkCode(function.Code)
}

func (validator *functionValidator) checkCode(code []byte) bool {
	offset := 0
	for offset < len(code) {
		top := &validator.frames[len(validator.frames)-1]
		validator.offset = offset
		validator.heightBefore = len(validator.values)
		validator.frameHeightBefore = top.height
		validator.frameUnreachable = top.unreachable

		var next int
		var valid bool
		switch Opcode(code[offset]) {
		case OpBrTable:
			validator.instructionName = "br_table"
			next, valid = validator.checkBranchTable(code, offset+1)
		case OpSelectTyped:
			validator.instructionName = "select"
			next, valid = validator.checkTypedSelect(code, offset+1)
		default:
			plain := instructionLookup.oneByte[code[offset]]
			isPlainOperator := plain != nil && plain.HasSignature && plain.Immediate == ImmediateNone
			if isPlainOperator {
				// Most instructions are one byte with a fixed signature; they need no decoding.
				validator.instructionName = plain.Name
				next = offset + 1
				valid = validator.popTypes(plain.Parameters) || validator.failOperands(plain.Parameters)
				validator.values = append(validator.values, plain.Results...)
				break
			}
			decoded, after, wellFormed := decodeInstruction(code, offset)
			if !wellFormed {
				return validator.failMalformed(code, offset)
			}
			next = after
			validator.instructionName = decoded.Instruction.Name
			if decoded.Instruction.HasSignature {
				valid = validator.checkFixedSignature(&decoded)
			} else {
				valid = validator.checkContextual(&decoded)
			}
		}
		if !valid {
			return false
		}
		offset = next
	}
	validator.offset = len(code)
	validator.heightBefore = len(validator.values)
	top := &validator.frames[len(validator.frames)-1]
	validator.frameHeightBefore = top.height
	validator.frameUnreachable = top.unreachable
	validator.instructionName = "the end of the function"
	if len(validator.frames) != 1 {
		return validator.fail(CodeUnbalancedControl, strconv.Itoa(len(validator.frames)-1)+" block, loop or if is still open at the end of the function")
	}
	return validator.closeFrame()
}

func (validator *functionValidator) failMalformed(code []byte, offset int) bool {
	validator.instructionName = ""
	return validator.fail(CodeMalformedInstruction, "malformed or unknown instruction starting with the byte "+hexadecimalByte(code[offset]))
}

func (validator *functionValidator) checkFixedSignature(decoded *Decoded) bool {
	instruction := decoded.Instruction
	if instruction.Immediate != ImmediateNone && !validator.checkImmediates(decoded) {
		return false
	}
	if !validator.popTypes(instruction.Parameters) {
		return validator.failOperands(instruction.Parameters)
	}
	validator.values = append(validator.values, instruction.Results...)
	return true
}

func (validator *functionValidator) requireMemory(index uint32) bool {
	if uint64(index) < uint64(validator.context.memoryCount) {
		return true
	}
	if validator.context.memoryCount == 0 {
		return validator.fail(CodeMissingMemory, validator.instructionName+" needs a memory but the module has none")
	}
	return validator.failIndex("memory", index, validator.context.memoryCount)
}

func (validator *functionValidator) requireData(index uint32) bool {
	dataCount := len(validator.context.module.Data)
	if uint64(index) < uint64(dataCount) {
		return true
	}
	return validator.failIndex("data segment", index, dataCount)
}

func (validator *functionValidator) requireLane(decoded *Decoded) bool {
	laneCount := decoded.Instruction.LaneCount
	if decoded.Lane < laneCount {
		return true
	}
	return validator.fail(CodeInvalidLane, validator.instructionName+" names lane "+strconv.Itoa(int(decoded.Lane))+" but only "+strconv.Itoa(int(laneCount))+" lanes exist")
}

func (validator *functionValidator) requireAlignment(decoded *Decoded) bool {
	natural := decoded.Instruction.NaturalAlignment
	if decoded.Alignment <= natural {
		return true
	}
	return validator.fail(CodeInvalidAlignment, validator.instructionName+" has the alignment exponent "+unsignedText(decoded.Alignment)+" but at most "+unsignedText(natural)+" is allowed")
}

// checkImmediates checks the immediates of an instruction that has a fixed signature.
func (validator *functionValidator) checkImmediates(decoded *Decoded) bool {
	switch decoded.Instruction.Immediate {
	case ImmediateMemoryAccess:
		return validator.requireMemory(0) && validator.requireAlignment(decoded)
	case ImmediateMemoryAccessLane:
		return validator.requireMemory(0) && validator.requireAlignment(decoded) && validator.requireLane(decoded)
	case ImmediateLane:
		return validator.requireLane(decoded)
	case ImmediateShuffle:
		for _, lane := range decoded.Bytes16 {
			if lane >= shuffleLaneLimit {
				return validator.fail(CodeInvalidLane, validator.instructionName+" names lane "+strconv.Itoa(int(lane))+" but only 32 lanes exist")
			}
		}
	case ImmediateMemory:
		return validator.requireMemory(decoded.Index)
	case ImmediateMemoryPair:
		return validator.requireMemory(decoded.Index) && validator.requireMemory(decoded.SecondIndex)
	case ImmediateDataMemory:
		return validator.requireMemory(decoded.SecondIndex) && validator.requireData(decoded.Index)
	case ImmediateData:
		return validator.requireData(decoded.Index)
	}
	return true
}

func (validator *functionValidator) checkCall(functionIndex uint32) bool {
	functionTypes := validator.context.functionTypes
	if uint64(functionIndex) >= uint64(len(functionTypes)) {
		return validator.failIndex("function", functionIndex, len(functionTypes))
	}
	return validator.applyFunctionType(functionTypes[functionIndex], "")
}

func (validator *functionValidator) applyFunctionType(functionType *FunctionType, extraOperand string) bool {
	if functionType == nil {
		return validator.fail(CodeFunctionTypeUnknownToCallers, validator.instructionName+" calls a function whose type index is out of range")
	}
	if !validator.popTypes(functionType.Parameters) {
		if extraOperand != "" {
			return validator.failOperandsText(extraOperand + " on top of " + describeTypes(functionType.Parameters))
		}
		return validator.failOperands(functionType.Parameters)
	}
	validator.values = append(validator.values, functionType.Results...)
	return true
}

func (validator *functionValidator) checkCallIndirect(typeIndex uint32, tableIndex uint32) bool {
	tableType, known := validator.tableType(tableIndex)
	if !known {
		return false
	}
	if tableType.Element != FunctionReference {
		return validator.fail(CodeTableTypeMismatch, "call_indirect needs a funcref table but table "+unsignedText(tableIndex)+" holds "+describeType(tableType.Element))
	}
	types := validator.context.module.Types
	if uint64(typeIndex) >= uint64(len(types)) {
		return validator.failIndex("type", typeIndex, len(types))
	}
	if !validator.pop(I32) {
		return validator.failOperandsText("an i32 table position on top of " + describeTypes(types[typeIndex].Parameters))
	}
	return validator.applyFunctionType(&types[typeIndex], "an i32 table position")
}

func (validator *functionValidator) tableType(tableIndex uint32) (TableType, bool) {
	tables := validator.context.tables
	if uint64(tableIndex) >= uint64(len(tables)) {
		return TableType{}, validator.failIndex("table", tableIndex, len(tables))
	}
	return tables[tableIndex], true
}

func (validator *functionValidator) elementSegmentType(elementIndex uint32) (ValueType, bool) {
	elementTypes := validator.context.elementTypes
	if uint64(elementIndex) >= uint64(len(elementTypes)) {
		return unknownType, validator.failIndex("element segment", elementIndex, len(elementTypes))
	}
	return elementTypes[elementIndex], true
}

func (validator *functionValidator) checkLocal(opcode Opcode, index uint32) bool {
	localType, known := validator.localType(index)
	if !known {
		return validator.failIndex("local", index, len(validator.parameters)+len(validator.function.Locals))
	}
	if opcode == OpLocalGet {
		validator.push(localType)
		return true
	}
	if !validator.pop(localType) {
		return validator.failOperandsText("[" + describeType(localType) + "]")
	}
	if opcode == OpLocalTee {
		validator.push(localType)
	}
	return true
}

func (validator *functionValidator) checkGlobal(opcode Opcode, index uint32) bool {
	globals := validator.context.globals
	if uint64(index) >= uint64(len(globals)) {
		return validator.failIndex("global", index, len(globals))
	}
	global := globals[index]
	if opcode == OpGlobalGet {
		validator.push(global.Type)
		return true
	}
	if !global.Mutable {
		return validator.fail(CodeImmutableGlobal, "global.set writes global "+unsignedText(index)+", which is immutable")
	}
	if !validator.pop(global.Type) {
		return validator.failOperandsText("[" + describeType(global.Type) + "]")
	}
	return true
}

func (validator *functionValidator) popThreeI32() bool {
	if validator.pop(I32) && validator.pop(I32) && validator.pop(I32) {
		return true
	}
	return validator.failOperandsText("[i32 i32 i32]")
}

func (validator *functionValidator) checkTableInstruction(decoded *Decoded) bool {
	opcode := decoded.Opcode
	if opcode == OpElemDrop {
		_, known := validator.elementSegmentType(decoded.Index)
		return known
	}
	if opcode == OpTableInit {
		segmentType, segmentKnown := validator.elementSegmentType(decoded.Index)
		if !segmentKnown {
			return false
		}
		destination, tableKnown := validator.tableType(decoded.SecondIndex)
		if !tableKnown {
			return false
		}
		if destination.Element != segmentType {
			return validator.fail(CodeTableTypeMismatch, "table.init copies "+describeType(segmentType)+" into a table of "+describeType(destination.Element))
		}
		return validator.popThreeI32()
	}
	table, known := validator.tableType(decoded.Index)
	if !known {
		return false
	}
	element := table.Element
	switch opcode {
	case OpTableGet:
		if !validator.pop(I32) {
			return validator.failOperandsText("[i32]")
		}
		validator.push(element)
	case OpTableSet:
		if !validator.pop(element) || !validator.pop(I32) {
			return validator.failOperandsText("[i32 " + describeType(element) + "]")
		}
	case OpTableGrow:
		if !validator.pop(I32) || !validator.pop(element) {
			return validator.failOperandsText("[" + describeType(element) + " i32]")
		}
		validator.push(I32)
	case OpTableSize:
		validator.push(I32)
	case OpTableFill:
		if !validator.pop(I32) || !validator.pop(element) || !validator.pop(I32) {
			return validator.failOperandsText("[i32 " + describeType(element) + " i32]")
		}
	case OpTableCopy:
		source, sourceKnown := validator.tableType(decoded.SecondIndex)
		if !sourceKnown {
			return false
		}
		if source.Element != element {
			return validator.fail(CodeTableTypeMismatch, "table.copy copies "+describeType(source.Element)+" into a table of "+describeType(element))
		}
		return validator.popThreeI32()
	}
	return true
}

func (validator *functionValidator) checkReferenceFunction(functionIndex uint32) bool {
	declared := validator.context.declared
	if uint64(functionIndex) >= uint64(len(declared)) {
		return validator.failIndex("function", functionIndex, len(declared))
	}
	if !declared[functionIndex] {
		return validator.fail(CodeUndeclaredFunctionReference, "ref.func names function "+unsignedText(functionIndex)+", which no export, element segment or global initializer declares")
	}
	validator.push(FunctionReference)
	return true
}

func (validator *functionValidator) checkReferenceIsNull() bool {
	operand, present := validator.popAny()
	isReference := operand == unknownType || isReferenceType(byte(operand))
	if !present || !isReference {
		return validator.failOperandsText("a reference")
	}
	validator.push(I32)
	return true
}

// checkContextual checks the instructions whose types depend on the context.
func (validator *functionValidator) checkContextual(decoded *Decoded) bool {
	switch decoded.Opcode {
	case OpUnreachable:
		validator.markUnreachable()
	case OpNop:
	case OpBlock, OpLoop, OpIf:
		return validator.checkBlockStart(decoded)
	case OpElse:
		return validator.checkElse()
	case OpEnd:
		return validator.checkEnd()
	case OpBr:
		return validator.checkBranch(decoded.Index)
	case OpBrIf:
		return validator.checkBranchIf(decoded.Index)
	case OpReturn:
		results := validator.frames[0].results
		if !validator.popTypes(results) {
			return validator.failOperands(results)
		}
		validator.markUnreachable()
	case OpCall:
		return validator.checkCall(decoded.Index)
	case OpCallIndirect:
		return validator.checkCallIndirect(decoded.Index, decoded.SecondIndex)
	case OpDrop:
		if _, present := validator.popAny(); !present {
			return validator.failOperandsText("one operand")
		}
	case OpSelect:
		return validator.checkSelect()
	case OpLocalGet, OpLocalSet, OpLocalTee:
		return validator.checkLocal(decoded.Opcode, decoded.Index)
	case OpGlobalGet, OpGlobalSet:
		return validator.checkGlobal(decoded.Opcode, decoded.Index)
	case OpTableGet, OpTableSet, OpTableGrow, OpTableSize, OpTableFill, OpTableInit, OpTableCopy, OpElemDrop:
		return validator.checkTableInstruction(decoded)
	case OpRefNull:
		validator.push(decoded.ReferenceType)
	case OpRefIsNull:
		return validator.checkReferenceIsNull()
	case OpRefFunc:
		return validator.checkReferenceFunction(decoded.Index)
	default:
		return validator.fail(CodeMalformedInstruction, validator.instructionName+" cannot be checked because it has no known signature")
	}
	return true
}
