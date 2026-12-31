package bokki

import "math"

// generateOperand preserves a place so its caller may read it, assign
// it or take its address. Constants have not been put on the stack yet.
func (generator *generator) generateOperand(index ExpressionIndex, expected Type) operand {
	var result operand
	result.value = generator.evaluate(index, expected, &result)
	return result
}

// generateExpression only needs a value. Read a place immediately.
func (generator *generator) generateExpression(index ExpressionIndex, expected Type) value {
	return generator.evaluate(index, expected, nil)
}

// Only names, dereferences, subscripts and members can produce places.
// Pass ordinary computed values directly up the expression tree without
// constructing a full operand for every operator and literal.
func (generator *generator) evaluate(index ExpressionIndex, expected Type, dst *operand) value {
	node := &generator.tree.Expressions[index]
	span := node.Span
	for node.Kind == ExpressionParenthesized {
		index = node.Left
		node = &generator.tree.Expressions[index]
	}
	var result operand
	switch node.Kind {
	case ExpressionInteger, ExpressionCharacter:
		return generator.integerLiteral(node, expected, false)
	case ExpressionReal:
		return generator.realLiteral(node, expected, false)
	case ExpressionString:
		return generator.stringLiteral(index, node)
	case ExpressionName:
		result = generator.nameOperand(node, expected)
	case ExpressionUnary:
		switch node.Operator {
		case TokenStar:
			result = generator.dereference(node)
		case TokenAmpersand:
			return generator.addressOf(node)
		default:
			return generator.generateUnary(node, expected)
		}
	case ExpressionBinary:
		v, _ := generator.generateBinary(node, expected, useValue)
		return v
	case ExpressionCall:
		return generator.generateCall(node)
	case ExpressionIndexed:
		result = generator.indexOperand(node)
	case ExpressionMember:
		result = generator.memberOperand(node, expected)
	case ExpressionSize:
		return generator.sizeValue(node)
	case ExpressionCast:
		return generator.generateCast(node)
	}
	if !result.isPlace {
		return result.value
	}
	if dst == nil {
		return generator.loadPlace(result.place, span)
	}
	dst.isPlace, dst.place = true, result.place
	return value{}
}

// generateValue gives the value of an expression and puts it on the stack.
func (generator *generator) generateValue(index ExpressionIndex, expected Type) value {
	result := generator.generateExpression(index, expected)
	generator.materialize(&result)
	return result
}

// expectType reports a value whose type is not the wanted one. Nothing is reported for a
// value that is the result of an earlier error.
func (generator *generator) expectType(found Type, wanted Type, span Span, role string) bool {
	if !found.isValid() || !wanted.isValid() {
		return false
	}
	if found == wanted {
		return true
	}
	compilation := generator.compilation
	help := ""
	if _, convertible := castOperation(found, wanted); convertible && !found.isVoid() {
		help = "there is no implicit conversion; write cast(" + compilation.typeName(wanted) + ", …)"
	}
	if found.isVoid() {
		generator.report(CodeVoidValue, role+" has no value: the function called has no result", "", span)
		return false
	}
	if found.isSlice() && wanted == found.element().pointerTo() {
		help = "a slice is an address and a length; the pointer to its first element is ….address"
	}
	generator.report(CodeTypeMismatch, role+" has type "+compilation.typeName(found)+", expected "+compilation.typeName(wanted), help, span)
	return false
}

// ───────────────────────────── literals ─────────────────────────────

func (generator *generator) integerLiteral(node *ExpressionNode, expected Type, isNegative bool) value {
	var magnitude uint64
	isWellFormed := false
	if node.Kind == ExpressionCharacter {
		var codePoint rune
		codePoint, isWellFormed = DecodeCharacterLiteral(node.Text(generator.source))
		magnitude = uint64(codePoint)
	} else {
		magnitude, isWellFormed = DecodeIntegerLiteral(node.Text(generator.source))
	}
	if !isWellFormed {
		generator.report(CodeLiteralRange, "the literal does not fit in 64 bits", "", node.Span)
		return value{}
	}
	target := expected
	switch {
	case expected.isSmallInteger():
		return generator.smallLiteral(node, expected, magnitude, isNegative)
	case expected.isPointer() || expected.isFunction():
		target = plainType(kindU32)
	case !expected.isNumber():
		target = plainType(kindI32)
	}
	if target.isReal() {
		real := float64(magnitude)
		if isNegative {
			real = -real
		}
		if target.kind == kindF32 {
			narrow := float32(magnitude)
			if isNegative {
				narrow = -narrow
			}
			return constantValue(target, uint64(math.Float32bits(narrow)))
		}
		return constantValue(target, math.Float64bits(real))
	}
	width := uint(32)
	if isWideKind(target.kind) {
		width = 64
	}
	name := generator.compilation.typeName(target)
	if !target.isSigned() && isNegative && magnitude != 0 {
		generator.report(CodeLiteralRange, "a negative literal does not fit the unsigned type "+name, "", node.Span)
		return value{}
	}
	largest := uint64(1)<<(width-1) - 1
	if !target.isSigned() {
		largest = largest*2 + 1
	} else if isNegative {
		largest++
	}
	if magnitude > largest {
		help := ""
		if !expected.isNumber() {
			help = "a literal without an expected type is an i32; give it a type with cast or a typed constant"
		}
		generator.report(CodeLiteralRange, "the literal "+generator.text(node.Span)+" does not fit the type "+name, help, node.Span)
		return value{}
	}
	bits := magnitude
	if isNegative {
		bits = -magnitude
	}
	if width == 32 {
		bits &= 0xFFFFFFFF
	}
	return constantValue(target, bits)
}

// smallLiteral gives the value of an integer literal that is stored in a small integer: the
// number has to lie in the signed or in the unsigned range of the type, and the value is what
// the place gives back.
func (generator *generator) smallLiteral(node *ExpressionNode, expected Type, magnitude uint64, isNegative bool) value {
	width := smallWidth(expected.kind)
	largest := uint64(1)<<width - 1
	if isNegative {
		largest = uint64(1) << (width - 1)
	}
	name := kindTable[expected.kind].name
	if magnitude > largest {
		sign := ""
		if isNegative {
			sign = "-"
		}
		span := node.Span
		if isNegative && span.Offset > 0 && generator.source[span.Offset-1] == '-' {
			span = Span{Offset: span.Offset - 1, Length: span.Length + 1}
		}
		generator.report(CodeLiteralRange, "the literal "+sign+generator.text(node.Span)+" does not fit the type "+name, "a constant stored in "+name+" lies between -"+unsignedText(uint64(1)<<(width-1))+" and "+unsignedText(uint64(1)<<width-1), span)
		return value{}
	}
	bits := magnitude
	if isNegative {
		bits = -magnitude
	}
	return constantValue(expected.valueTypeOf(), smallBits(expected.kind, bits&0xFFFFFFFF))
}

func (generator *generator) realLiteral(node *ExpressionNode, expected Type, isNegative bool) value {
	if expected.isInteger() {
		name := generator.compilation.typeName(expected)
		generator.report(CodeLiteralKind, "a real literal cannot be the integer type "+name, "write cast("+name+", "+generator.text(node.Span)+")", node.Span)
		return value{}
	}
	if expected.kind == kindF32 && expected.isReal() {
		real, fits := DecodeRealLiteral(node.Text(generator.source), 32)
		if !fits {
			generator.report(CodeLiteralRange, "the literal "+generator.text(node.Span)+" does not fit the type f32", "", node.Span)
			return value{}
		}
		narrow := float32(real)
		if isNegative {
			narrow = -narrow
		}
		return constantValue(expected, uint64(math.Float32bits(narrow)))
	}
	real, fits := DecodeRealLiteral(node.Text(generator.source), 64)
	if !fits {
		generator.report(CodeLiteralRange, "the literal "+generator.text(node.Span)+" does not fit the type f64", "", node.Span)
		return value{}
	}
	if isNegative {
		real = -real
	}
	return constantValue(plainType(kindF64), math.Float64bits(real))
}

func (generator *generator) stringLiteral(index ExpressionIndex, node *ExpressionNode) value {
	stringType := plainType(kindU8).sliceOf()
	slot, isPlaced := generator.file.strings[index]
	if !isPlaced && generator.isSequential {
		slot = generator.compilation.internString(generator.file, index, node)
	}
	return constantValue(stringType, uint64(slot.address)|uint64(slot.length)<<32)
}

func (generator *generator) sizeValue(node *ExpressionNode) value {
	if named := &generator.tree.Types[node.Type]; node.Type != 0 && named.Kind == TypeNamed && named.Module.IsEmpty() {
		name := named.Name.Text(generator.source)
		variable, isLocal := generator.lookupLocal(name)
		found, isDeclared := generator.file.scope[string(name)]
		isValue := isLocal || (isDeclared && (found.kind == symbolGlobal || found.kind == symbolConstant))
		if isValue {
			help := "write size(type)"
			switch {
			case isLocal && variable.variableType.isValid():
				help = "write size(" + generator.compilation.typeName(variable.variableType) + ")"
			case !isLocal && found.kind == symbolGlobal && generator.compilation.globals[found.index].variableType.isValid():
				help = "write size(" + generator.compilation.typeName(generator.compilation.globals[found.index].variableType) + ")"
			}
			generator.report(CodeUnknownType, "size takes a type, but '"+string(name)+"' is a value", help, named.Span)
			return value{}
		}
	}
	measured := generator.resolveType(node.Type, usageSize)
	if !measured.isValid() {
		return value{}
	}
	size, isKnown := generator.checkedSize(measured, node.Span)
	if !isKnown {
		return value{}
	}
	return constantValue(plainType(kindU32), uint64(size))
}

// ───────────────────────────── names ─────────────────────────────

func (generator *generator) nameOperand(node *ExpressionNode, expected Type) operand {
	name := node.Name.Text(generator.source)
	compilation := generator.compilation
	if position, isLocal := generator.localByName[string(name)]; isLocal {
		if !generator.locals[position].variableType.isValid() {
			// Its declaration was reported already.
			return operand{}
		}
		return placeOperand(generator.localPlace(position))
	}
	switch string(name) {
	case "true":
		return valueOperand(value{valueType: plainType(kindI32), isConstant: true, isBoolean: true, bits: 1})
	case "false":
		return valueOperand(value{valueType: plainType(kindI32), isConstant: true, isBoolean: true, bits: 0})
	case "null":
		if !expected.isPointer() && !expected.isFunction() {
			generator.report(CodeNullWithoutPointer, "the pointer type of null cannot be told here", "use null where a pointer type or a function type is expected, or write cast(T*, null)", node.Span)
			return operand{}
		}
		return valueOperand(constantValue(expected, 0))
	}
	symbol, isDeclared := generator.file.scope[string(name)]
	if !isDeclared {
		switch {
		case isReservedName(name):
			generator.report(CodeNotAValue, "'"+string(name)+"' is not a value", reservedNameHelp(string(name)), node.Span)
		case generator.wasDeclaredEarlier(name):
			generator.report(CodeOutOfScope, "'"+string(name)+"' is not visible here: the block that declares it has ended", "declare the variable in an enclosing block", node.Span)
		default:
			generator.report(CodeUndefinedName, "'"+string(name)+"' is not defined", "", node.Span)
		}
		return operand{}
	}
	switch symbol.kind {
	case symbolConstant:
		return valueOperand(generator.constantOf(symbol.index, node.Span))
	case symbolGlobal:
		return generator.globalOperand(compilation.globals[symbol.index], node.Span)
	case symbolFunction:
		information := compilation.functions[symbol.index]
		return valueOperand(generator.functionValue(&information.signature, information.tableIndex, information.name, expected, node.Span))
	case symbolFunctionType:
		generator.report(CodeNotAValue, "the function type '"+string(name)+"' is a type, not a value", "", node.Span)
	case symbolEnum:
		generator.report(CodeNotAValue, "an enum name is not a value", "write "+string(name)+".member", node.Span)
	case symbolStructure:
		generator.report(CodeNotAValue, "the structure '"+string(name)+"' is a type, not a value", "make a value with "+string(name)+".make(…)", node.Span)
	case symbolImport:
		generator.report(CodeNotAValue, "the import '"+string(name)+"' is not a value", "write "+string(name)+".member", node.Span)
	}
	return operand{}
}

func reservedNameHelp(name string) string {
	switch name {
	case "size":
		return "write size(type)"
	case "cast":
		return "write cast(type, value)"
	case "slice":
		return "write slice(pointer, length)"
	case "unreachable":
		return "write unreachable();"
	case "memory":
		return "write memory.size(), memory.grow(…), memory.copy(…), memory.fill(…) or memory.heap()"
	}
	return "a type name appears in declarations, size(…) and cast(…)"
}

func (generator *generator) constantOf(index int32, span Span) value {
	information := generator.compilation.constants[index]
	if information.state == stateResolving {
		generator.report(CodeRecursiveConstant, "the constant '"+information.name+"' depends on itself", "", span)
		return value{}
	}
	if information.state == stateUnresolved {
		generator.compilation.resolveConstant(index)
	}
	return information.value
}

func (generator *generator) globalOperand(information *globalInformation, span Span) operand {
	if generator.constantOnly {
		generator.report(CodeNotConstant, "a constant expression cannot read the variable '"+information.name+"'", "only literals, constants, size and cast are allowed", span)
		return operand{}
	}
	return placeOperand(generator.globalPlace(information))
}
