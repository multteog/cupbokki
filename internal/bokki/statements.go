package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// generateBlock generates the statements of a block. The result tells whether control can
// never reach the end of the block. isFunctionBody marks the outermost block of the function,
// whose last statement may leave its result on the stack instead of executing return.
func (generator *generator) generateBlock(index StatementIndex, isFunctionBody bool) bool {
	node := &generator.tree.Statements[index]
	if node.Kind != StatementBlock {
		return false
	}
	firstLocal := len(generator.locals)
	children := generator.tree.StatementList(node.Children)
	ends := false
	for position, child := range children {
		isTail := isFunctionBody && position == len(children)-1
		start := generator.body.Length()
		if generator.generateStatement(child, isTail) {
			ends = true
		} else if generator.loopDepth != 0 && position+1 < len(children) &&
			generator.tree.Statements[children[position+1]].Kind == StatementContinue &&
			generator.tree.Statements[child].Kind == StatementAssignment {
			generator.selectNext(start)
		}
	}
	generator.endScope(firstLocal)
	return ends
}

func (generator *generator) generateStatement(index StatementIndex, isTail bool) bool {
	if generator.compilation.options.Debug != nil {
		generator.markSource(generator.tree.Statements[index].Offset, 0)
	}
	node := &generator.tree.Statements[index]
	switch node.Kind {
	case StatementVariable:
		generator.declareLocal(node)
	case StatementAssignment:
		generator.generateAssignment(node)
	case StatementCall:
		call := &generator.tree.Expressions[node.Value]
		result := generator.generateCall(call)
		// A constant result has written no code, so there is nothing on the stack to drop.
		if !result.isConstant {
			generator.dropValues(result.valueType)
		}
		callee := &generator.tree.Expressions[call.Left]
		return callee.Kind == ExpressionName && generator.text(callee.Name) == "unreachable"
	case StatementIf:
		return generator.generateIf(node)
	case StatementWhile:
		return generator.generateWhile(node)
	case StatementSwitch:
		return generator.generateSwitch(node)
	case StatementBlock:
		return generator.generateBlock(index, false)
	case StatementBreak, StatementContinue:
		return generator.generateJump(node)
	case StatementReturn:
		generator.generateReturn(node, isTail)
		return true
	}
	return false
}

func (generator *generator) generateIf(node *StatementNode) bool {
	if generator.generateConditionalJump(node) {
		return false
	}
	openIfs := 0
	isNested := node.Else == 0 && generator.attempt(func() bool {
		count, isGenerated := generator.openNestedIfs(node.Value)
		openIfs = count
		return isGenerated
	})
	if isNested {
		generator.generateBlock(node.Body, false)
		for ; openIfs > 0; openIfs-- {
			generator.body.Op(wasm.OpEnd)
			generator.blockDepth--
		}
		return false
	}
	start := generator.body.Length()
	isConstant, truth := generator.generateCondition(node.Value, false)
	if isConstant {
		generator.emitInteger(uint32(truthBits(truth)))
	}
	branch, alt := generator.body.Length(), 0
	generator.body.OpBlock(wasm.OpIf, wasm.BlockType{})
	generator.blockDepth++
	ends := generator.generateBlock(node.Body, false)
	if node.Else != 0 {
		alt = generator.body.Length()
		generator.body.Op(wasm.OpElse)
		alternativeEnds := generator.generateStatement(node.Else, false)
		ends = ends && alternativeEnds
	} else {
		ends = false
	}
	generator.body.Op(wasm.OpEnd)
	generator.blockDepth--
	if alt != 0 {
		generator.selectAssignment(start, branch, alt)
	}
	return ends
}

// generateWhile generates the loop as the design shows it:
//
//	block  loop  (leave when the condition is false)  body  br loop  end  end
//
// or, when no break leaves it, in the shorter form of generateLoopWithoutExit.
func (generator *generator) generateWhile(node *StatementNode) bool {
	generator.containsWhile = true
	if node.Value != 0 && generator.generateLoopWithoutExit(node) {
		return false
	}
	generator.body.OpBlock(wasm.OpBlock, wasm.BlockType{})
	generator.body.OpBlock(wasm.OpLoop, wasm.BlockType{})
	generator.loops = append(generator.loops, loopLabels{blockDepth: generator.blockDepth, continueLabel: generator.blockDepth + 1})
	generator.blockDepth += 2
	generator.loopDepth++
	exitLabel := generator.blockDepth - 2
	_, condition := generator.withoutParentheses(node.Value)
	isConstant, leaves := node.Value == 0, false
	leavesByBranches := isLogicalNode(condition) && generator.attempt(func() bool {
		return generator.branchOut(node.Value, false, exitLabel)
	})
	if node.Value != 0 && !leavesByBranches {
		isConstant, leaves = generator.generateCondition(node.Value, true)
	}
	switch {
	case leavesByBranches:
	case !isConstant:
		generator.body.OpIndex(wasm.OpBrIf, 1)
	case leaves:
		generator.body.OpIndex(wasm.OpBr, 1)
	}
	generator.generateLoopBody(node)
	generator.body.OpIndex(wasm.OpBr, 0)
	generator.body.Op(wasm.OpEnd)
	generator.body.Op(wasm.OpEnd)
	generator.loopDepth--
	generator.blockDepth -= 2
	labels := generator.loops[len(generator.loops)-1]
	generator.loops = generator.loops[:len(generator.loops)-1]
	runsForever := isConstant && !leaves && !labels.hasBreak
	return runsForever
}

func (generator *generator) generateJump(node *StatementNode) bool {
	isBreak := node.Kind == StatementBreak
	if len(generator.loops) == 0 || (!isBreak && generator.loops[len(generator.loops)-1].continueLabel < 0) {
		message := "'continue' is used outside a loop"
		if isBreak {
			message = "'break' is used outside a loop or switch"
		}
		generator.report(CodeJumpOutsideLoop, message, "", node.Span)
		return false
	}
	labels := &generator.loops[len(generator.loops)-1]
	switch {
	case isBreak && labels.hasNoExit:
		generator.report(CodeInternalInline, "internal error: a loop that was generated without an exit contains a break", "", node.Span)
	case isBreak:
		labels.hasBreak = true
		generator.body.OpIndex(wasm.OpBr, uint32(generator.blockDepth-labels.blockDepth-1))
	default:
		generator.body.OpIndex(wasm.OpBr, uint32(generator.blockDepth-labels.continueLabel-1))
	}
	return true
}

func (generator *generator) generateReturn(node *StatementNode, isTail bool) {
	if generator.inline != nil {
		generator.returnFromInlinedBody(node, isTail)
		return
	}
	result := generator.function.result
	switch {
	case result.isVoid() && node.Value != 0:
		generator.report(CodeReturnValue, "the function '"+generator.function.name+"' has no result, but return gives a value", "write return; or give the function a result type", generator.tree.Expressions[node.Value].Span)
		generator.generateExpression(node.Value, Type{})
		return
	case !result.isVoid() && node.Value == 0:
		if result.isValid() {
			generator.report(CodeReturnValue, "return needs a value of type "+generator.compilation.typeName(result), "", node.Span)
		}
		return
	case node.Value != 0:
		generator.checkReturnedAddress(node.Value)
		found := generator.generateValue(node.Value, result)
		generator.expectType(found.valueType, result, generator.tree.Expressions[node.Value].Span, "the returned value")
	}
	generator.leaveFrame()
	if isTail {
		generator.tailReturned = true
		return
	}
	generator.returnsEarly = true
	generator.body.Op(wasm.OpReturn)
}

// ───────────────────────────── declarations and assignments ─────────────────────────────

func (generator *generator) declareLocal(node *StatementNode) {
	compilation := generator.compilation
	variable := &generator.tree.Variables[node.Variable]
	name := generator.text(variable.Name)
	variableType := generator.resolveType(variable.Type, usageVariable)
	isNameFree := generator.checkLocalName(variable.Name)
	if variable.HasList && !variableType.isStructure() {
		generator.report(CodeListInitializer, "a list initializes a structure or a global array", "set the elements one by one", variable.Span)
		for _, element := range generator.tree.ExpressionList(variable.List) {
			generator.generateExpression(element, Type{})
		}
		return
	}
	if !variableType.isValid() {
		if variable.Value != 0 {
			generator.generateExpression(variable.Value, Type{})
		}
		if isNameFree {
			generator.addLocal(name, localVariable{name: variable.Name})
		}
		return
	}
	declared := localVariable{name: variable.Name, variableType: variableType}
	isUninitialized := variable.Value != 0 && generator.isUninitializedMarker(variable.Value)
	if isUninitialized && !variableType.isArray() && !variableType.isStructure() {
		generator.report(CodeTypeMisuse, "'"+uninitializedWord+"' leaves a local array or structure without its zeros, but '"+name+"' has the type "+compilation.typeName(variableType), "remove the initializer: a variable of this type always starts as zero", generator.tree.Expressions[variable.Value].Span)
	}
	needsMemory := variableType.isArray() || !compilation.isValueType(variableType) || generator.addressTaken[variable.Name.Offset]
	var target place
	if needsMemory {
		declared.inFrame = true
		declared.offset = generator.allocateFrame(variableType)
		if generator.frameCursor > compilation.stackSize {
			generator.report(CodeFrameTooLarge, "the local variables of '"+generator.function.name+"' need more memory than the whole stack has", "make the stack larger or put the data in a global", variable.Span)
		}
		target = place{kind: placeMemory, placeType: variableType, base: baseLocal, index: generator.frameLocal, offset: declared.offset, local: noLocal}
	} else {
		if generator.inline != nil {
			declared.index = generator.inlinedVariableLocals(variableType)
		} else {
			leaves := compilation.leavesOf(variableType)
			declared.index = generator.parameterValueCount + uint32(len(generator.wasmLocals))
			for _, part := range leaves {
				generator.wasmLocals = append(generator.wasmLocals, kindTable[part.storage].wasmType)
			}
			generator.appendLeafNames(name, variableType)
		}
		target = place{kind: placeLocal, placeType: variableType, index: declared.index, local: noLocal}
	}
	// A WebAssembly local starts as zero once. Inside a loop the declaration runs again,
	// and the locals of an inlined body are used again by the next one.
	isStillZero := !needsMemory && generator.loopDepth == 0 && generator.inline == nil
	switch {
	case variable.HasList:
		args := generator.tree.ExpressionList(variable.List)
		made := generator.generateMake(variableType.structure, args, &ExpressionNode{Span: variable.Span})
		if made.valueType.isValid() {
			generator.storeValues(target)
		}
	case isUninitialized && (needsMemory || variableType.isStructure()):
		// The variable keeps what its memory or its locals held before.
	case variable.Value != 0 && !isUninitialized:
		start := generator.body.Length()
		generator.storeInto(target, variable.Value)
		isRedundant := isStillZero && !compilation.options.Unoptimized && generator.storesOnlyZero(start, declared.index, len(compilation.leavesOf(variableType)))
		if isRedundant {
			generator.truncate(start)
		}
	case needsMemory:
		generator.clearMemory(target)
	case !isStillZero:
		for position, part := range compilation.leavesOf(variableType) {
			generator.emitConstant(part.storage, 0)
			generator.body.OpIndex(wasm.OpLocalSet, declared.index+uint32(position))
		}
	}
	if isNameFree {
		generator.addLocal(name, declared)
	}
}

// uninitializedWord, as the whole initial value of a local array or structure, leaves the
// variable as its memory is: nothing is filled with zeros. It is no keyword: where a variable,
// a parameter or a declaration of the file has this name, the word stands for that.
const uninitializedWord = "uninitialized"

func (generator *generator) isUninitializedMarker(index ExpressionIndex) bool {
	node := &generator.tree.Expressions[index]
	if node.Kind != ExpressionName || generator.text(node.Name) != uninitializedWord {
		return false
	}
	_, isLocal := generator.lookupLocal(node.Name.Text(generator.source))
	_, isDeclared := generator.file.scope[uninitializedWord]
	return !isLocal && !isDeclared
}

func (generator *generator) addLocal(name string, declared localVariable) {
	generator.localByName[name] = int32(len(generator.locals))
	generator.locals = append(generator.locals, declared)
}

// endScope ends the block whose first local variable is generator.locals[firstLocal]: the names
// it declared stand for nothing any more, or again for a declaration of the file. The variables
// stay in generator.locals, which plannedFrameSize reads.
func (generator *generator) endScope(firstLocal int) {
	for position := firstLocal; position < len(generator.locals); position++ {
		name := generator.locals[position].name.Text(generator.source)
		if found, exists := generator.localByName[string(name)]; exists && int(found) == position {
			delete(generator.localByName, string(name))
		}
	}
}

// checkLocalName reports a local variable whose name is taken already: by a variable or a
// parameter that is visible where it is declared, or by a type. A variable may have the name of
// a function, a global, a constant or an import of the file, which it hides until its block ends.
func (generator *generator) checkLocalName(name Span) bool {
	text := name.Text(generator.source)
	if isReservedName(text) {
		generator.report(CodeReservedName, "'"+string(text)+"' is a reserved name and cannot be the name of a variable", "", name)
		return false
	}
	if _, exists := generator.localByName[string(text)]; exists {
		generator.report(CodeDuplicateName, "'"+string(text)+"' is declared twice in the function '"+generator.function.name+"'", "the earlier variable or parameter is still visible here; only blocks that lie next to each other can use the same name", name)
		return false
	}
	if generator.file.declaresType(text) {
		generator.report(CodeShadowedName, "the variable '"+string(text)+"' has the name of a type of the file", "the name of a type cannot be hidden; choose another name", name)
	}
	return true
}

// wasDeclaredEarlier tells whether a name that stands for nothing here was a local variable of
// the function in a block that has ended.
func (generator *generator) wasDeclaredEarlier(name []byte) bool {
	if generator.inline != nil {
		return false
	}
	for position := range generator.locals {
		if string(generator.locals[position].name.Text(generator.source)) == string(name) {
			return true
		}
	}
	return false
}

// clearMemory sets a memory place to zero.
func (generator *generator) clearMemory(target place) {
	size := generator.compilation.sizeOf(target.placeType)
	switch size {
	case 0:
	case 4:
		generator.emitBase(target)
		generator.emitInteger(0)
		generator.body.OpMemory(wasm.OpI32Store, 0, target.offset)
	case 8:
		generator.emitBase(target)
		generator.body.OpI64(wasm.OpI64Const, 0)
		generator.body.OpMemory(wasm.OpI64Store, 0, target.offset)
	default:
		generator.materializeAddress(target)
		generator.emitInteger(0)
		generator.emitInteger(size)
		generator.body.OpIndex(wasm.OpMemoryFill, 0)
	}
}

func (generator *generator) generateAssignment(node *StatementNode) {
	target := generator.generateOperand(node.Target, Type{})
	if !target.isPlace {
		if target.value.valueType.isValid() {
			span := generator.tree.Expressions[node.Target].Span
			generator.report(CodeNotAssignable, "the left side of an assignment is a variable, *pointer, an element or a field", "", span)
		}
		generator.generateExpression(node.Value, Type{})
		return
	}
	generator.noteParameterAssignment(target.place)
	if target.place.isRegisterLane() {
		generator.assignRegisterLane(target.place, node)
		return
	}
	if node.Operator == TokenAssign {
		generator.storeInto(target.place, node.Value)
		return
	}
	generator.generateCompound(target.place, node)
}

// storeInto generates "place = value". A memory place based on the stack has its address there already.
func (generator *generator) storeInto(target place, valueIndex ExpressionIndex) {
	compilation := generator.compilation
	placeType := target.placeType
	valueSpan := generator.tree.Expressions[valueIndex].Span
	if !placeType.isValid() {
		generator.generateExpression(valueIndex, Type{})
		return
	}
	if placeType.isArray() {
		generator.report(CodeNotAssignable, "an array cannot be assigned as a whole", "copy the elements with memory.copy or one by one", valueSpan)
		generator.generateExpression(valueIndex, Type{})
		return
	}
	wanted := placeType.valueTypeOf()
	isValue := compilation.isValueType(wanted)
	if isValue && len(compilation.leavesOf(placeType)) == 1 {
		if target.kind == placeMemory {
			generator.emitBase(target)
		}
		found := generator.generateExpression(valueIndex, generator.storedExpectation(valueIndex, placeType))
		isSmallConstant := placeType.isSmallInteger() && found.isConstant && !found.isFolded && found.valueType == wanted
		if isSmallConstant {
			generator.storeSmallConstant(placeType.kind, &found, valueSpan)
		}
		generator.materialize(&found)
		generator.expectType(found.valueType, wanted, valueSpan, "the assigned value")
		if isSmallConstant && target.kind == placeLocal {
			generator.body.OpIndex(wasm.OpLocalSet, target.index)
			return
		}
		generator.storeScalar(target)
		return
	}
	target = generator.settleBase(target)
	source := generator.generateOperand(valueIndex, placeType)
	if !generator.expectType(source.operandType(), placeType, valueSpan, "the assigned value") {
		generator.releasePlace(target)
		return
	}
	switch {
	case target.kind == placeMemory && source.isPlace && source.place.kind == placeMemory:
		from := generator.settleBase(source.place)
		generator.copyMemory(target, from)
		generator.releasePlace(from)
	case target.kind == placeMemory && source.isPlace:
		// The source lies in locals or globals already, so nothing has to pass through temporaries.
		read := wasm.OpLocalGet
		if source.place.kind == placeGlobal {
			read = wasm.OpGlobalGet
		}
		for position, part := range compilation.leavesOf(placeType) {
			generator.emitBase(target)
			generator.body.OpIndex(read, source.place.index+uint32(position))
			generator.storeLeaf(target, part)
		}
	case source.isPlace:
		generator.loadPlace(source.place, valueSpan)
		generator.storeValues(target)
	default:
		generator.materialize(&source.value)
		generator.storeValues(target)
	}
	generator.releasePlace(target)
}

func binaryOperatorOf(assignment TokenKind) TokenKind {
	switch assignment {
	case TokenPlusAssign:
		return TokenPlus
	case TokenMinusAssign:
		return TokenMinus
	case TokenStarAssign:
		return TokenStar
	case TokenSlashAssign:
		return TokenSlash
	case TokenPercentAssign:
		return TokenPercent
	case TokenAmpersandAssign:
		return TokenAmpersand
	case TokenPipeAssign:
		return TokenPipe
	case TokenCaretAssign:
		return TokenCaret
	case TokenShiftLeftAssign:
		return TokenShiftLeft
	}
	return TokenShiftRight
}

// generateCompound generates "place op= value": the place is found once, read, and written.
func (generator *generator) generateCompound(target place, node *StatementNode) {
	compilation := generator.compilation
	operator := binaryOperatorOf(node.Operator)
	placeType := target.placeType
	current := placeType.valueTypeOf()
	if !placeType.isValid() {
		generator.generateExpression(node.Value, Type{})
		return
	}
	isScalar := current.isNumber() || current.isPointer() || current.isVector()
	if !isScalar {
		generator.report(CodeOperatorType, "the operator '"+node.Operator.String()+"' is not defined for the type "+compilation.typeName(placeType), "", node.Span)
		generator.generateExpression(node.Value, Type{})
		return
	}
	part := compilation.leavesOf(placeType)[0]
	if target.kind == placeMemory {
		if target.base == baseStack {
			target.index = generator.takeTemporary(wasm.I32)
			target.ownsIndex = true
			generator.body.OpIndex(wasm.OpLocalTee, target.index)
			generator.body.OpIndex(wasm.OpLocalGet, target.index)
			generator.loadLeaf(target, part)
		} else {
			generator.emitBase(target)
			generator.emitBase(target)
			generator.loadLeaf(target, part)
		}
	} else {
		generator.loadPlace(target, node.Span)
	}
	right := generator.generateExpression(node.Value, partnerType(operator, current, true))
	result, _ := generator.applyBinary(operator, value{valueType: current}, right, node.Span, useValue)
	if !result.valueType.isValid() {
		generator.releasePlace(target)
		return
	}
	generator.storeScalar(target)
	generator.releasePlace(target)
}
