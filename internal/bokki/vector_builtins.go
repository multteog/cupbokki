package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// vectorCall carries what every vector built-in needs to check its arguments.
type vectorCall struct {
	// vectorType is the name space: v128 or a lane type.
	vectorType Type
	member     string
	spelling   string
	name       Span
	arguments  []ExpressionIndex
	node       *ExpressionNode
}

func (call *vectorCall) role(position int) string {
	return "argument " + unsignedText(uint64(position+1)) + " of '" + call.spelling + "'"
}

// generateVectorBuiltin generates T.name(arguments) for a vector name space T.
func (generator *generator) generateVectorBuiltin(namespace typeKind, name Span, node *ExpressionNode) value {
	call := &vectorCall{
		vectorType: plainType(namespace),
		member:     generator.text(name),
		name:       name,
		arguments:  generator.tree.ExpressionList(node.Arguments),
		node:       node,
	}
	call.spelling = kindTable[namespace].name + "." + call.member
	switch call.member {
	case "load":
		return generator.generateVectorLoad(call, wasm.OpV128Load, call.pointerKind())
	case "store":
		return generator.generateVectorStore(call)
	case "reinterpret":
		return generator.generateVectorReinterpret(call)
	}
	if namespace == kindV128 {
		switch call.member {
		case "bitselect":
			return generator.generateBitSelect(call)
		case "andnot":
			return generator.generateAndNot(call)
		case "any_true":
			return generator.generateAnyTrue(call)
		}
		return generator.generateTableBuiltin(call)
	}
	lanes := lanesOf(namespace)
	instructions := instructionsOf(namespace)
	switch {
	case call.member == "splat":
		return generator.generateSplat(call)
	case call.member == "make":
		return generator.generateVectorMake(call)
	case call.member == "shuffle":
		return generator.generateShuffle(call)
	case call.member == "load_splat":
		return generator.generateVectorLoad(call, instructions.loadSplat, lanes.element)
	case call.member == "load_zero" && instructions.loadZero != 0:
		return generator.generateVectorLoad(call, instructions.loadZero, lanes.element)
	case call.member == instructions.loadExtendName:
		opcode := signedOpcode(kindTable[namespace].isSigned, instructions.loadExtendSigned, instructions.loadExtendUnsigned)
		return generator.generateVectorLoad(call, opcode, halfWidthElement(lanes.element))
	case call.member == "load_lane":
		return generator.generateLaneMemory(call, instructions.loadLane, call.vectorType)
	case call.member == "store_lane":
		return generator.generateLaneMemory(call, instructions.storeLane, plainType(kindVoid))
	case call.member == "reduce_add":
		return generator.generateReduction(call, reductionAdd)
	case call.member == "reduce_min":
		return generator.generateReduction(call, reductionMinimum)
	case call.member == "reduce_max":
		return generator.generateReduction(call, reductionMaximum)
	case call.member == "lane":
		return generator.generateVariableLane(call)
	case call.member == "select":
		return generator.generateVectorSelect(call)
	}
	return generator.generateTableBuiltin(call)
}

// halfWidthElement returns the integer of half the width and the same sign: the element kinds
// are declared in the order i8 u8 i16 u16 i32 u32 i64 u64.
func halfWidthElement(element typeKind) typeKind {
	return element - 2
}

// pointerKind is the kind a pointer argument leads to: the element of the lane type.
// kindInvalid, for v128, accepts any pointer.
func (call *vectorCall) pointerKind() typeKind {
	if call.vectorType.kind == kindV128 {
		return kindInvalid
	}
	return laneTable[call.vectorType.kind].element
}

func (generator *generator) checkVectorArgumentCount(call *vectorCall, wanted int) bool {
	return generator.checkArgumentCount(len(call.arguments), wanted, call.spelling, call.node)
}

// generateTypedArgument puts an argument of the wanted type on the stack.
func (generator *generator) generateTypedArgument(call *vectorCall, position int, wanted Type) bool {
	argument := call.arguments[position]
	found := generator.generateValue(argument, wanted)
	return generator.expectArgument(found.valueType, wanted, generator.tree.Expressions[argument].Span, call.spelling, position)
}

// generateElementPointer puts a pointer argument on the stack: a pointer to the element kind,
// or any pointer when the kind is kindInvalid.
func (generator *generator) generateElementPointer(call *vectorCall, position int, element typeKind) bool {
	if element == kindInvalid {
		return generator.generatePointerArgument(call.arguments[position], call.role(position))
	}
	ok := generator.generateTypedArgument(call, position, plainType(element).pointerTo())
	if ok && generator.compilation.options.Safe {
		generator.checkNonNull()
	}
	return ok
}

// generateAnyVector puts an argument that may be any vector on the stack and returns its type,
// which is invalid when it is no vector.
func (generator *generator) generateAnyVector(call *vectorCall, position int) Type {
	argument := call.arguments[position]
	found := generator.generateValue(argument, Type{})
	if !found.valueType.isValid() || found.valueType.isVector() {
		return found.valueType
	}
	span := generator.tree.Expressions[argument].Span
	if found.valueType.isVoid() {
		generator.report(CodeVoidValue, call.role(position)+" has no value: the function called has no result", "", span)
		return Type{}
	}
	generator.report(CodeTypeMismatch, call.role(position)+" has type "+generator.compilation.typeName(found.valueType)+", expected a vector", "", span)
	return Type{}
}

// ───────────────────────────── memory ─────────────────────────────

// generateVectorLoad generates the built-ins that read a vector through a pointer:
// load, load_splat, load_zero and the widening loads. They promise no alignment.
func (generator *generator) generateVectorLoad(call *vectorCall, opcode wasm.Opcode, element typeKind) value {
	if !generator.checkVectorArgumentCount(call, 1) {
		return generator.abandonArguments(call.arguments)
	}
	start := generator.body.Length()
	if !generator.generateElementPointer(call, 0, element) {
		return value{}
	}
	generator.body.OpMemory(opcode, 0, generator.foldAddressOffset(start, generator.body.Length()))
	return value{valueType: call.vectorType}
}

func (generator *generator) generateVectorStore(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 2) {
		return generator.abandonArguments(call.arguments)
	}
	start := generator.body.Length()
	isValid := generator.generateElementPointer(call, 0, call.pointerKind())
	addressEnd := generator.body.Length()
	isValid = generator.generateTypedArgument(call, 1, call.vectorType) && isValid
	if !isValid {
		return value{}
	}
	generator.body.OpMemory(wasm.OpV128Store, 0, generator.foldAddressOffset(start, addressEnd))
	return value{valueType: plainType(kindVoid)}
}

// generateLaneMemory generates T.load_lane(pointer, vector, lane), which gives the vector with
// one lane read from memory, and T.store_lane(pointer, vector, lane), which writes one lane.
func (generator *generator) generateLaneMemory(call *vectorCall, opcode wasm.Opcode, result Type) value {
	if !generator.checkVectorArgumentCount(call, 3) {
		return generator.abandonArguments(call.arguments)
	}
	lanes := lanesOf(call.vectorType.kind)
	start := generator.body.Length()
	isValid := generator.generateElementPointer(call, 0, lanes.element)
	addressEnd := generator.body.Length()
	isValid = generator.generateTypedArgument(call, 1, call.vectorType) && isValid
	lane, isKnown := generator.laneNumber(call.arguments[2], uint32(lanes.count), call.role(2))
	if !isValid || !isKnown {
		return value{}
	}
	generator.body.OpMemoryLane(opcode, 0, generator.foldAddressOffset(start, addressEnd), lane)
	return value{valueType: result}
}

// ───────────────────────────── making vectors ─────────────────────────────

func (generator *generator) generateSplat(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 1) {
		return generator.abandonArguments(call.arguments)
	}
	kind := call.vectorType.kind
	lanes := lanesOf(kind)
	laneType := plainType(lanes.value)
	argument := call.arguments[0]
	found := generator.generateExpression(argument, laneType)
	if !generator.expectArgument(found.valueType, laneType, generator.tree.Expressions[argument].Span, call.spelling, 0) {
		return value{}
	}
	if found.isConstant {
		var bytes [16]byte
		for lane := 0; lane < int(lanes.count); lane++ {
			writeLane(&bytes, kind, lane, found.bits)
		}
		generator.emitVectorConstant(bytes)
		return value{valueType: call.vectorType}
	}
	generator.body.Op(instructionsOf(kind).splat)
	return value{valueType: call.vectorType}
}

// generateVectorMake generates T.make(lanes…). The constant lanes become one v128.const and
// every other lane is put in with replace_lane; when no lane is constant, the first one is
// splat instead. The arguments are evaluated from left to right.
func (generator *generator) generateVectorMake(call *vectorCall) value {
	kind := call.vectorType.kind
	lanes := lanesOf(kind)
	if !generator.checkVectorArgumentCount(call, int(lanes.count)) {
		return generator.abandonArguments(call.arguments)
	}
	laneType := plainType(lanes.value)
	instructions := instructionsOf(kind)
	var constants [16]byte
	start := generator.body.Length()
	const noFirstLane = -1
	firstLaneEnd := noFirstLane
	hasConstant := false
	isValid := true
	for position, argument := range call.arguments {
		found := generator.generateExpression(argument, laneType)
		role := "lane " + unsignedText(uint64(position)) + " of '" + call.spelling + "'"
		if !generator.expectType(found.valueType, laneType, generator.tree.Expressions[argument].Span, role) {
			isValid = false
			continue
		}
		switch {
		case found.isConstant:
			hasConstant = true
			writeLane(&constants, kind, position, found.bits)
		case position == 0:
			firstLaneEnd = generator.body.Length()
		default:
			generator.body.OpLane(instructions.replace, uint8(position))
		}
	}
	if !isValid {
		return value{}
	}
	result := value{valueType: call.vectorType}
	if firstLaneEnd != noFirstLane && !hasConstant {
		end := generator.body.Length()
		generator.body.Op(instructions.splat)
		generator.moveToFront(firstLaneEnd, end)
		return result
	}
	if firstLaneEnd != noFirstLane {
		end := generator.body.Length()
		generator.body.OpLane(instructions.replace, 0)
		generator.moveToFront(firstLaneEnd, end)
	}
	end := generator.body.Length()
	generator.emitVectorConstant(constants)
	generator.moveToFront(start, end)
	return result
}

// generateShuffle generates T.shuffle(a, b, lanes…): lane by lane, the result takes the lane
// with the given number, counting the lanes of a and then the lanes of b. It is i8x16.shuffle
// with the bytes of each chosen lane.
func (generator *generator) generateShuffle(call *vectorCall) value {
	kind := call.vectorType.kind
	lanes := lanesOf(kind)
	laneCount := int(lanes.count)
	if !generator.checkVectorArgumentCount(call, 2+laneCount) {
		return generator.abandonArguments(call.arguments)
	}
	isValid := generator.generateTypedArgument(call, 0, call.vectorType)
	isValid = generator.generateTypedArgument(call, 1, call.vectorType) && isValid
	laneSize := int(kindTable[lanes.element].size)
	var bytes [16]byte
	for position := 0; position < laneCount; position++ {
		chosen, isKnown := generator.laneNumber(call.arguments[2+position], uint32(2*laneCount), call.role(2+position))
		isValid = isValid && isKnown
		for part := 0; part < laneSize; part++ {
			bytes[position*laneSize+part] = byte(int(chosen)*laneSize + part)
		}
	}
	if !isValid {
		return value{}
	}
	generator.body.OpBytes16(wasm.OpI8x16Shuffle, bytes)
	return value{valueType: call.vectorType}
}

// generateVectorReinterpret generates T.reinterpret(vector): the bits of any vector, read as T.
func (generator *generator) generateVectorReinterpret(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 1) {
		return generator.abandonArguments(call.arguments)
	}
	if !generator.generateAnyVector(call, 0).isValid() {
		return value{}
	}
	return value{valueType: call.vectorType}
}

// ───────────────────────────── instructions without lanes ─────────────────────────────

// generateBitSelect generates v128.bitselect(a, b, mask): the bits of a where the mask has a
// one and the bits of b elsewhere. a and b have one vector type, which is the type of the result.
func (generator *generator) generateBitSelect(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 3) {
		return generator.abandonArguments(call.arguments)
	}
	chosenType := generator.generateAnyVector(call, 0)
	second := generator.body.Length()
	isValid := chosenType.isValid()
	if isValid {
		isValid = generator.generateTypedArgument(call, 1, chosenType)
	} else {
		generator.generateExpression(call.arguments[1], Type{})
	}
	mask := generator.body.Length()
	isValid = generator.generateAnyVector(call, 2).isValid() && isValid
	if !isValid {
		return value{}
	}
	// Selecting bits against zero is a bitwise AND. Preserve both
	// remaining expressions and their order, even for a noncanonical mask.
	code := generator.body.Bytes()
	zero := mask-second == 18 && code[second] == 0xfd && code[second+1] == 0x0c && [16]byte(code[second+2:mask]) == [16]byte{}
	splat := mask-second == 4 && [4]byte(code[second:mask]) == [4]byte{byte(wasm.OpI32Const), 0, 0xfd, 0x11}
	if generator.compilation.options.OptimizeLoops && !generator.compilation.options.Unoptimized && (zero || splat) {
		copy(code[second:], code[mask:])
		generator.body.Truncate(len(code) - (mask - second))
		generator.body.Op(wasm.OpV128And)
	} else {
		generator.body.Op(wasm.OpV128Bitselect)
	}
	return value{valueType: chosenType}
}

// generateAndNot generates v128.andnot(a, b): the bits of a that are not set in b.
func (generator *generator) generateAndNot(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 2) {
		return generator.abandonArguments(call.arguments)
	}
	leftType := generator.generateAnyVector(call, 0)
	if !leftType.isValid() {
		generator.generateExpression(call.arguments[1], Type{})
		return value{}
	}
	if !generator.generateTypedArgument(call, 1, leftType) {
		return value{}
	}
	generator.body.Op(wasm.OpV128Andnot)
	return value{valueType: leftType}
}

func (generator *generator) generateAnyTrue(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 1) {
		return generator.abandonArguments(call.arguments)
	}
	if !generator.generateAnyVector(call, 0).isValid() {
		return value{}
	}
	generator.body.Op(wasm.OpV128AnyTrue)
	return value{valueType: plainType(kindI32), isBoolean: true}
}

// ───────────────────────────── the table ─────────────────────────────

func (generator *generator) generateTableBuiltin(call *vectorCall) value {
	namespace := call.vectorType.kind
	const notFound = -1
	first := notFound
	for position := range vectorBuiltinTable {
		row := &vectorBuiltinTable[position]
		if row.namespace == namespace && row.name == call.member {
			first = position
			break
		}
	}
	if first == notFound {
		generator.report(CodeUnknownBuiltin, "there is no built-in function '"+call.spelling+"'", unknownVectorBuiltinHelp(namespace, call.member), call.name)
		return generator.abandonArguments(call.arguments)
	}
	instruction, _ := wasm.Describe(vectorBuiltinTable[first].opcode)
	if instruction.Relaxed && !generator.compilation.options.RelaxedSimd {
		generator.report(CodeRelaxedSimdDisabled, "'"+call.spelling+"' is a relaxed SIMD instruction, and relaxed SIMD is not turned on", "turn it on with --feature relaxed-simd; its results may differ between engines", call.name)
		return generator.abandonArguments(call.arguments)
	}
	wanted, parameterCount, _ := vectorBuiltinTable[first].signature()
	if !generator.checkVectorArgumentCount(call, parameterCount) {
		return generator.abandonArguments(call.arguments)
	}
	var found [mostBuiltinParameters]Type
	isValid := true
	for position, argument := range call.arguments {
		result := generator.generateValue(argument, plainType(wanted[position]))
		found[position] = result.valueType
		isValid = isValid && result.valueType.isValid()
	}
	if !isValid {
		return value{}
	}
	for candidate := first; candidate < len(vectorBuiltinTable); candidate++ {
		row := &vectorBuiltinTable[candidate]
		if row.namespace != namespace || row.name != call.member {
			continue
		}
		parameters, _, result := row.signature()
		matches := true
		for position := 0; position < parameterCount; position++ {
			matches = matches && found[position] == plainType(parameters[position])
		}
		if !matches {
			continue
		}
		generator.body.Op(row.opcode)
		return value{valueType: plainType(result), isBoolean: row.form == formTruth}
	}
	for position := 0; position < parameterCount; position++ {
		if found[position] != plainType(wanted[position]) {
			span := generator.tree.Expressions[call.arguments[position]].Span
			generator.expectType(found[position], plainType(wanted[position]), span, call.role(position))
			break
		}
	}
	return value{}
}

// unknownVectorBuiltinHelp tells where an instruction that has no built-in name is found.
func unknownVectorBuiltinHelp(namespace typeKind, member string) string {
	name := kindTable[namespace].name
	switch member {
	case "add", "sub", "mul", "div", "and", "or", "xor", "not", "shl", "shr", "eq", "ne", "lt", "gt", "le", "ge":
		return "the instruction is an operator: write it as + - * / & | ^ ~ << >> or a comparison"
	case "extract_lane", "replace_lane":
		return "a lane is read and written with an index: v[2]; a lane whose number is computed is read with " + name + ".lane(v, index)"
	case "const":
		return "write " + name + ".make(…)"
	case "convert", "trunc_sat":
		return "the conversion is written cast(" + name + ", …)"
	case "bitselect", "andnot", "any_true":
		return "the instruction does not depend on the lanes: write v128." + member + "(…)"
	case "make", "splat", "shuffle", "load_splat", "load_lane", "store_lane", "lane", "reduce_add", "reduce_min", "reduce_max":
		return "a v128 has no lanes; use a lane type such as u8x16"
	case "select":
		return "a v128 has no lanes; write v128.bitselect(whenTrue, whenFalse, mask), or use a lane type such as f32x4"
	case "load_zero":
		return "load_zero exists for the lane types of 32 and 64 bit lanes"
	}
	others := ""
	for position := range vectorBuiltinTable {
		row := &vectorBuiltinTable[position]
		isRepeated := position > 0 && vectorBuiltinTable[position-1].namespace == row.namespace && vectorBuiltinTable[position-1].name == row.name
		if row.name == member && !isRepeated {
			others += " " + kindTable[row.namespace].name
		}
	}
	if others != "" {
		return "'" + member + "' exists for" + others
	}
	return ""
}
