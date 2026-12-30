package bokki

import "github.com/multteog/cupbokki/internal/wasm"

func isShift(operator TokenKind) bool {
	return operator == TokenShiftLeft || operator == TokenShiftRight
}

// vectorPartnerType is the type a literal takes beside a vector: the count of a shift is a u32.
func vectorPartnerType(operator TokenKind, vector Type) Type {
	if isShift(operator) {
		return plainType(kindU32)
	}
	return vector
}

// vectorBinaryOpcode chooses the instruction of an operator from the lane type of its operands
// (rule 4). Zero means WebAssembly has no instruction for the combination.
func vectorBinaryOpcode(operator TokenKind, vector Type) wasm.Opcode {
	if !vector.hasLanes() {
		return 0
	}
	instructions := instructionsOf(vector.kind)
	isSigned := kindTable[vector.kind].isSigned
	switch operator {
	case TokenPlus:
		return instructions.add
	case TokenMinus:
		return instructions.subtract
	case TokenStar:
		return instructions.multiply
	case TokenSlash:
		return instructions.divide
	case TokenShiftLeft:
		return instructions.shiftLeft
	case TokenShiftRight:
		return signedOpcode(isSigned, instructions.shiftRightSigned, instructions.shiftRightUnsigned)
	case TokenEqual:
		return instructions.equal
	case TokenNotEqual:
		return instructions.notEqual
	case TokenLess:
		return signedOpcode(isSigned, instructions.lessSigned, instructions.lessUnsigned)
	case TokenLessEqual:
		return signedOpcode(isSigned, instructions.lessEqualSigned, instructions.lessEqualUnsigned)
	case TokenGreater:
		return signedOpcode(isSigned, instructions.greaterSigned, instructions.greaterUnsigned)
	case TokenGreaterEqual:
		return signedOpcode(isSigned, instructions.greaterEqualSigned, instructions.greaterEqualUnsigned)
	}
	if !vector.hasIntegerLanes() {
		return 0
	}
	switch operator {
	case TokenAmpersand:
		return wasm.OpV128And
	case TokenPipe:
		return wasm.OpV128Or
	case TokenCaret:
		return wasm.OpV128Xor
	}
	return 0
}

func missingVectorOperatorHelp(operator TokenKind, vector Type) string {
	switch {
	case !vector.hasLanes():
		return "a v128 has no lane type; give it one with cast, such as cast(u8x16, …)"
	case operator == TokenPercent:
		return "vectors have no '%'"
	case operator == TokenStar:
		return "WebAssembly does not multiply 8 bit lanes; widen them with i16x8.extend_low and extend_high"
	case operator == TokenSlash:
		return "only the real lane types f32x4 and f64x2 divide"
	case isComparison(operator):
		return "WebAssembly orders 64 bit lanes as signed numbers only"
	case vector.hasRealLanes():
		return "the bit operators are for integer lanes; read the bits with " + kindTable[laneTable[vector.kind].mask].name + ".reinterpret(…)"
	}
	return "WebAssembly has no instruction for it"
}

// applyVectorBinary generates a binary operator of which at least one operand is a vector.
func (generator *generator) reportVectorMismatch(operator TokenKind, left, right Type, help string, span Span) {
	c := generator.compilation
	message := "the operands of '" + operator.String() + "' have different types: " + c.typeName(left) + " and " + c.typeName(right)
	generator.report(CodeOperandTypesDiffer, message, help, span)
}

// The left operand is on the stack; the right one is above it, or a scalar constant.
func (generator *generator) applyVectorBinary(operator TokenKind, left value, right value, span Span) value {
	compilation := generator.compilation
	leftType, rightType := left.valueType, right.valueType

	if !leftType.isVector() {
		help := ""
		if rightType.hasLanes() && leftType == plainType(laneTable[rightType.kind].value) {
			help = "a scalar and a vector do not combine; write " + compilation.typeName(rightType) + ".splat(…)"
		}
		generator.reportVectorMismatch(operator, leftType, rightType, help, span)
		return value{}
	}
	opcode := vectorBinaryOpcode(operator, leftType)
	if opcode == 0 {
		generator.report(CodeOperatorType, "the operator '"+operator.String()+"' is not defined for the type "+compilation.typeName(leftType), missingVectorOperatorHelp(operator, leftType), span)
		return value{}
	}
	if isShift(operator) {
		if rightType != plainType(kindU32) {
			generator.reportVectorMismatch(operator, leftType, rightType, "every lane is shifted by the same count, which is a u32", span)
			return value{}
		}
		generator.materialize(&right)
		generator.body.Op(opcode)
		return value{valueType: leftType}
	}
	if leftType != rightType {
		help := ""
		switch {
		case !rightType.isVector():
			help = "a scalar and a vector do not combine; write " + compilation.typeName(leftType) + ".splat(…)"
		case vectorCastOpcode(rightType, leftType).isConvertible:
			help = "there is no implicit conversion; write cast(" + compilation.typeName(leftType) + ", …)"
		default:
			help = compilation.typeName(leftType) + ".reinterpret(…) reads the bits of any vector as " + compilation.typeName(leftType)
		}
		generator.reportVectorMismatch(operator, leftType, rightType, help, span)
		return value{}
	}
	generator.body.Op(opcode)
	if isComparison(operator) {
		return value{valueType: plainType(laneTable[leftType.kind].mask)}
	}
	return value{valueType: leftType}
}

// generateVectorUnary generates "~" and "-" for a vector that is on the stack.
func (generator *generator) generateVectorUnary(node *ExpressionNode, inner value) value {
	compilation := generator.compilation
	innerType := inner.valueType
	switch node.Operator {
	case TokenBang:
		generator.reportCondition(innerType, node.Left, "the operand of '!'")
		return value{}
	case TokenTilde:
		if !innerType.hasIntegerLanes() {
			generator.report(CodeOperatorType, "the operator '~' is not defined for the type "+compilation.typeName(innerType), missingVectorOperatorHelp(TokenTilde, innerType), node.Span)
			return value{}
		}
		generator.body.Op(wasm.OpV128Not)
		return value{valueType: innerType}
	}
	isNegatable := innerType.hasLanes() && kindTable[innerType.kind].isSigned
	if !isNegatable {
		help := "a v128 has no lane type; give it one with cast"
		if innerType.hasLanes() {
			help = "an unsigned lane type has no negative; subtract from " + compilation.typeName(innerType) + ".splat(0) to wrap around"
		}
		generator.report(CodeOperatorType, "the operator '-' is not defined for the type "+compilation.typeName(innerType), help, node.Span)
		return value{}
	}
	generator.body.Op(instructionsOf(innerType.kind).negate)
	return value{valueType: innerType}
}
