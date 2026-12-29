package bokki

import (
	"math/bits"

	"github.com/multteog/cupbokki/internal/wasm"
)

func isComparison(operator TokenKind) bool {
	return operator >= TokenEqual && operator <= TokenGreaterEqual
}

func isLogical(operator TokenKind) bool {
	return operator == TokenAmpersandAmpersand || operator == TokenPipePipe
}

func oppositeComparison(operator TokenKind) TokenKind {
	switch operator {
	case TokenEqual:
		return TokenNotEqual
	case TokenNotEqual:
		return TokenEqual
	case TokenLess:
		return TokenGreaterEqual
	case TokenGreaterEqual:
		return TokenLess
	case TokenGreater:
		return TokenLessEqual
	}
	return TokenGreater
}

// The i64 instructions follow the i32 instructions in the same order, and f64 follows f32.
const (
	wideComparisonDistance = wasm.OpI64Eq - wasm.OpI32Eq
	wideArithmeticDistance = wasm.OpI64Add - wasm.OpI32Add
	wideRealCompare        = wasm.OpF64Eq - wasm.OpF32Eq
	wideRealArithmetic     = wasm.OpF64Add - wasm.OpF32Add
)

// binaryOpcode chooses the instruction of an operator from the kind of its operands:
// the type carries the sign (rule 4).
func binaryOpcode(operator TokenKind, kind typeKind) wasm.Opcode {
	if kind == kindF32 || kind == kindF64 {
		var opcode wasm.Opcode
		switch operator {
		case TokenPlus:
			opcode = wasm.OpF32Add
		case TokenMinus:
			opcode = wasm.OpF32Sub
		case TokenStar:
			opcode = wasm.OpF32Mul
		case TokenSlash:
			opcode = wasm.OpF32Div
		case TokenEqual:
			opcode = wasm.OpF32Eq
		case TokenNotEqual:
			opcode = wasm.OpF32Ne
		case TokenLess:
			opcode = wasm.OpF32Lt
		case TokenLessEqual:
			opcode = wasm.OpF32Le
		case TokenGreater:
			opcode = wasm.OpF32Gt
		case TokenGreaterEqual:
			opcode = wasm.OpF32Ge
		}
		if kind == kindF64 {
			if isComparison(operator) {
				return opcode + wideRealCompare
			}
			return opcode + wideRealArithmetic
		}
		return opcode
	}
	isSigned := kindTable[kind].isSigned
	bySign := func(signed wasm.Opcode, unsigned wasm.Opcode) wasm.Opcode {
		if isSigned {
			return signed
		}
		return unsigned
	}
	var opcode wasm.Opcode
	switch operator {
	case TokenPlus:
		opcode = wasm.OpI32Add
	case TokenMinus:
		opcode = wasm.OpI32Sub
	case TokenStar:
		opcode = wasm.OpI32Mul
	case TokenSlash:
		opcode = bySign(wasm.OpI32DivS, wasm.OpI32DivU)
	case TokenPercent:
		opcode = bySign(wasm.OpI32RemS, wasm.OpI32RemU)
	case TokenAmpersand:
		opcode = wasm.OpI32And
	case TokenPipe:
		opcode = wasm.OpI32Or
	case TokenCaret:
		opcode = wasm.OpI32Xor
	case TokenShiftLeft:
		opcode = wasm.OpI32Shl
	case TokenShiftRight:
		opcode = bySign(wasm.OpI32ShrS, wasm.OpI32ShrU)
	case TokenEqual:
		opcode = wasm.OpI32Eq
	case TokenNotEqual:
		opcode = wasm.OpI32Ne
	case TokenLess:
		opcode = bySign(wasm.OpI32LtS, wasm.OpI32LtU)
	case TokenLessEqual:
		opcode = bySign(wasm.OpI32LeS, wasm.OpI32LeU)
	case TokenGreater:
		opcode = bySign(wasm.OpI32GtS, wasm.OpI32GtU)
	case TokenGreaterEqual:
		opcode = bySign(wasm.OpI32GeS, wasm.OpI32GeU)
	}
	if isWideKind(kind) {
		if isComparison(operator) {
			return opcode + wideComparisonDistance
		}
		return opcode + wideArithmeticDistance
	}
	return opcode
}

// isLiteralOnly reports whether an expression is built from literals alone, so that it has no
// type of its own and follows its context. usesReal is set when a real literal takes part.
func (generator *generator) isLiteralOnly(index ExpressionIndex) (isLiteral bool, usesReal bool) {
	node := &generator.tree.Expressions[index]
	return node.literalOnly, node.usesReal
}

func (parser *parser) literalProperties(node *ExpressionNode) (isLiteral bool, usesReal bool) {
	children := parser.tree.Expressions
	switch node.Kind {
	case ExpressionInteger, ExpressionCharacter:
		return true, false
	case ExpressionReal:
		return true, true
	case ExpressionName:
		return string(node.Name.Text(parser.source)) == "null", false
	case ExpressionParenthesized:
		return children[node.Left].literalOnly, children[node.Left].usesReal
	case ExpressionUnary:
		if node.Operator == TokenMinus || node.Operator == TokenTilde {
			return children[node.Left].literalOnly, children[node.Left].usesReal
		}
	case ExpressionBinary:
		if isComparison(node.Operator) || isLogical(node.Operator) {
			return false, false
		}
		if !children[node.Left].literalOnly {
			return false, false
		}
		return children[node.Right].literalOnly, children[node.Left].usesReal || children[node.Right].usesReal
	}
	return false, false
}

// partnerType is the type a literal takes from the other operand of a binary operator.
func partnerType(operator TokenKind, other Type, otherIsLeft bool) Type {
	if other.isVector() && otherIsLeft {
		return vectorPartnerType(operator, other)
	}
	isPointerStep := other.isPointer() && (operator == TokenPlus || operator == TokenMinus)
	if isPointerStep {
		if otherIsLeft {
			return plainType(kindI32)
		}
		return Type{}
	}
	return other
}

// comparisonUse says what a comparison is generated for.
type comparisonUse uint8

const (
	// useValue: the result is exactly 0 or 1.
	useValue comparisonUse = iota
	// useTruth: the result only has to be zero or not zero, as the condition of an if.
	useTruth
	// useOpposite: like useTruth, but the opposite truth is wanted, as for leaving a loop.
	useOpposite
)

// generateBinary generates a binary operation. With useOpposite, a comparison whose opposite
// exists is generated as that opposite, and the second result is true.
func (generator *generator) generateBinary(node *ExpressionNode, expected Type, use comparisonUse) (value, bool) {
	operator := node.Operator
	if isLogical(operator) {
		return generator.generateLogical(node, true), false
	}
	leftLiteral, leftReal := generator.isLiteralOnly(node.Left)
	rightLiteral, rightReal := generator.isLiteralOnly(node.Right)
	hint := expected
	if isComparison(operator) {
		hint = Type{}
	}
	bothLiteral := leftLiteral && rightLiteral
	if bothLiteral && (leftReal || rightReal) && !hint.isNumber() {
		hint = plainType(kindF64)
	}
	var left, right value
	if leftLiteral && !rightLiteral {
		start := generator.body.Length()
		right = generator.generateExpression(node.Right, Type{})
		middle := generator.body.Length()
		if generator.reportRealPartner(node.Left, partnerType(operator, right.valueType, false)) {
			return value{}, false
		}
		left = generator.generateExpression(node.Left, partnerType(operator, right.valueType, false))
		if !right.isConstant {
			generator.materialize(&left)
			generator.moveToFront(start, middle)
		}
	} else {
		left = generator.generateExpression(node.Left, hint)
		start := generator.body.Length()
		rightExpected := partnerType(operator, left.valueType, true)
		if !left.valueType.isValid() {
			rightExpected = hint
		}
		if generator.reportRealPartner(node.Right, rightExpected) {
			return value{}, false
		}
		right = generator.generateExpression(node.Right, rightExpected)
		if left.isConstant && !right.isConstant {
			middle := generator.body.Length()
			generator.materialize(&left)
			generator.moveToFront(start, middle)
		}
	}
	generator.precedenceHelp = generator.comparisonOperandHelp(node)
	result, inverted := generator.applyBinary(operator, left, right, node.Span, use)
	generator.precedenceHelp = ""
	return result, inverted
}

// comparisonOperandHelp gives the help for an error of "&", "|" or "^" one operand of which is
// a comparison without parentheses: as in C the comparison binds tighter, so "x & 1 == 0" is
// "x & (1 == 0)".
func (generator *generator) comparisonOperandHelp(node *ExpressionNode) string {
	operator := node.Operator
	if operator != TokenAmpersand && operator != TokenPipe && operator != TokenCaret {
		return ""
	}
	for _, operand := range [2]ExpressionIndex{node.Left, node.Right} {
		inner := &generator.tree.Expressions[operand]
		if inner.Kind == ExpressionBinary && isComparison(inner.Operator) {
			return "'" + inner.Operator.String() + "' binds tighter than '" + operator.String() + "': put the '" + operator.String() + "' operation in parentheses, as in (a " + operator.String() + " b) " + inner.Operator.String() + " c"
		}
	}
	return ""
}

// reportRealPartner reports a real literal whose partner in a binary operation is an integer.
// It tells whether it did.
func (generator *generator) reportRealPartner(literal ExpressionIndex, partner Type) bool {
	isLiteral, usesReal := generator.isLiteralOnly(literal)
	if !isLiteral || !usesReal || !partner.isInteger() {
		return false
	}
	name := generator.compilation.typeName(partner)
	span := generator.tree.Expressions[literal].Span
	generator.report(CodeLiteralKind, "a real literal cannot be the integer type "+name, "the other operand is an "+name+": to compute with reals convert it with cast(f64, …), and convert the result back with cast("+name+", …)", span)
	return true
}

// applyBinary checks the operand types of a binary operator and generates its instruction.
// Either both operands are constants, or the left one is on the stack and the right one is on
// the stack above it or a constant that has not been written yet.
// operatorAccepts tells whether a binary operator is defined for operands of a type.
func operatorAccepts(operator TokenKind, operandType Type) (bool, string) {
	switch {
	case operandType.isFunction():
		return operator == TokenEqual || operator == TokenNotEqual, "function values are compared with == and != only"
	case isComparison(operator):
		return operandType.isNumber() || operandType.isPointer(), "only integers, reals, pointers and function values can be compared"
	case operator == TokenPlus || operator == TokenMinus || operator == TokenStar || operator == TokenSlash:
		return operandType.isNumber(), ""
	case operator == TokenPercent && operandType.isReal():
		return false, "'%' exists for integers only"
	}
	return operandType.isInteger(), ""
}

func (generator *generator) applyBinary(operator TokenKind, left value, right value, span Span, use comparisonUse) (value, bool) {
	compilation := generator.compilation
	leftType, rightType := left.valueType, right.valueType
	if !leftType.isValid() || !rightType.isValid() {
		return value{}, false
	}
	spelling := operator.String()
	if leftType.isVector() || rightType.isVector() {
		return generator.applyVectorBinary(operator, left, right, span), false
	}
	isPointerStep := leftType.isPointer() && (operator == TokenPlus || operator == TokenMinus)
	if isPointerStep {
		return generator.stepPointer(operator, left, right, span), false
	}
	isDefined, operatorHelp := operatorAccepts(operator, leftType)
	if !isDefined && generator.precedenceHelp != "" {
		operatorHelp = generator.precedenceHelp
	}
	if !isDefined {
		generator.report(CodeOperatorType, "the operator '"+spelling+"' is not defined for the type "+compilation.typeName(leftType), operatorHelp, span)
		return value{}, false
	}
	if leftType != rightType {
		help := ""
		if _, convertible := castOperation(rightType, leftType); convertible {
			help = "there is no implicit conversion; write cast(" + compilation.typeName(leftType) + ", …) or cast(" + compilation.typeName(rightType) + ", …)"
		}
		if rightType.isPointer() && leftType.isInteger() && operator == TokenPlus {
			help = "a pointer moves with the pointer on the left: write pointer + count"
		}
		if generator.precedenceHelp != "" {
			help = generator.precedenceHelp
		}
		generator.report(CodeOperandTypesDiffer, "the operands of '"+spelling+"' have different types: "+compilation.typeName(leftType)+" and "+compilation.typeName(rightType), help, span)
		return value{}, false
	}
	kind := leftType.arithmeticKind()
	inverted := false
	if use == useOpposite && isComparison(operator) {
		isExact := operator == TokenEqual || operator == TokenNotEqual
		// The opposite of an ordering of reals is not its negation: both are false for NaN.
		if isExact || !leftType.isReal() {
			operator = oppositeComparison(operator)
			inverted = true
		}
	}
	resultType := leftType
	if isComparison(operator) {
		resultType = plainType(kindI32)
	}
	if left.isConstant && right.isConstant {
		bits, fault := foldBinary(operator, kind, left.bits, right.bits)
		isFolded := left.isFolded || right.isFolded
		switch {
		case fault == "":
			return value{valueType: resultType, isConstant: true, isFolded: isFolded, isBoolean: isComparison(operator), bits: bits}, inverted
		case !isFolded:
			generator.report(CodeConstantArithmetic, fault, "", span)
			return value{}, false
		}
		// Only a constant expression is refused for what it computes: this one runs, and traps.
		generator.materialize(&left)
	}
	// An unsigned value has no representable values below zero or between
	// zero and one. Reuse zero tests after any branch inversion.
	if right.isConstant && (kind == kindU32 || kind == kindU64) && !compilation.options.Unoptimized {
		switch {
		case operator == TokenLessEqual && right.bits == 0, operator == TokenLess && right.bits == 1:
			operator, right.bits = TokenEqual, 0
		case operator == TokenGreater && right.bits == 0, operator == TokenGreaterEqual && right.bits == 1:
			operator, right.bits = TokenNotEqual, 0
		}
	}
	isZeroTest := right.isConstant && right.bits == 0 && !leftType.isReal() && (operator == TokenEqual || operator == TokenNotEqual)
	if isZeroTest {
		nonzero := operator == TokenNotEqual
		// A branch consumes any nonzero i32 directly. A value must be 0 or 1.
		if nonzero && !isWideKind(kind) && (use != useValue || left.isBoolean && !compilation.options.Unoptimized) {
			return value{valueType: resultType, isBoolean: left.isBoolean}, inverted
		}
		generator.emitZeroTest(kind, nonzero)
		return value{valueType: resultType, isBoolean: true}, inverted
	}
	if right.isConstant && leftType.isInteger() && !compilation.options.Unoptimized {
		if generator.simplifyInteger(operator, kind, right.bits) {
			return value{valueType: resultType}, inverted
		}
	}
	generator.materialize(&right)
	generator.body.Op(binaryOpcode(operator, kind))
	return value{valueType: resultType, isBoolean: isComparison(operator)}, inverted
}

// eqz always produces an i32. Inverting that result saves a byte over
// comparing with an explicit zero and preserves the high bits of i64 inputs.
func (g *generator) emitZeroTest(kind typeKind, nonzero bool) {
	if nonzero && g.compilation.options.Unoptimized {
		g.emitConstant(kind, 0)
		g.body.Op(binaryOpcode(TokenNotEqual, kind))
		return
	}
	if isWideKind(kind) {
		g.body.Op(wasm.OpI64Eqz)
	} else {
		g.body.Op(wasm.OpI32Eqz)
	}
	if nonzero {
		g.body.Op(wasm.OpI32Eqz)
	}
}

// The left operand has already run. Keep its effects and traps even for
// identities, and never treat signed division as a rounding shift.
func (g *generator) simplifyInteger(op TokenKind, kind typeKind, c uint64) bool {
	switch op {
	case TokenPlus, TokenMinus, TokenPipe, TokenCaret, TokenShiftLeft, TokenShiftRight:
		return c == 0
	case TokenAmpersand:
		return c == wrapToKind(kind, ^uint64(0))
	case TokenStar, TokenSlash, TokenPercent:
		if c == 0 || c&(c-1) != 0 {
			return false
		}
		if c == 1 && op != TokenPercent {
			return true
		}
		if op != TokenStar && kindTable[kind].isSigned {
			return false
		}
		if op == TokenPercent {
			g.emitConstant(kind, c-1)
			g.body.Op(binaryOpcode(TokenAmpersand, kind))
		} else {
			shift := TokenShiftLeft
			if op == TokenSlash {
				shift = TokenShiftRight
			}
			g.emitConstant(kind, uint64(bits.TrailingZeros64(c)))
			g.body.Op(binaryOpcode(shift, kind))
		}
		return true
	}
	return false
}

// stepPointer generates pointer + count and pointer - count: the count is multiplied by the
// size of what the pointer leads to.
func (generator *generator) stepPointer(operator TokenKind, pointer value, count value, span Span) value {
	compilation := generator.compilation
	isCount := count.valueType == plainType(kindI32) || count.valueType == plainType(kindU32)
	if !isCount {
		help := "a pointer moves by an i32 or u32 count of elements"
		if count.valueType.isPointer() {
			help = "pointers cannot be subtracted from each other; convert both with cast(u32, …)"
		}
		generator.report(CodeOperandTypesDiffer, "the operands of '"+operator.String()+"' have different types: "+compilation.typeName(pointer.valueType)+" and "+compilation.typeName(count.valueType), help, span)
		return value{}
	}
	elementSize := compilation.sizeOf(pointer.valueType.pointee())
	opcode := wasm.OpI32Add
	if operator == TokenMinus {
		opcode = wasm.OpI32Sub
	}
	if count.isConstant {
		distance := uint32(count.bits) * elementSize
		if pointer.isConstant {
			address := uint32(pointer.bits) + distance
			if operator == TokenMinus {
				address = uint32(pointer.bits) - distance
			}
			return value{valueType: pointer.valueType, isConstant: true, isFolded: pointer.isFolded || count.isFolded, bits: uint64(address)}
		}
		if distance != 0 {
			generator.emitInteger(distance)
			generator.body.Op(opcode)
		}
		return value{valueType: pointer.valueType}
	}
	generator.scaleIndex(elementSize)
	generator.body.Op(opcode)
	return value{valueType: pointer.valueType}
}

func (generator *generator) generateUnary(node *ExpressionNode, expected Type) value {
	compilation := generator.compilation
	operandNode := &generator.tree.Expressions[node.Left]
	if node.Operator == TokenMinus {
		switch operandNode.Kind {
		case ExpressionInteger, ExpressionCharacter:
			return generator.integerLiteral(operandNode, expected, true)
		case ExpressionReal:
			return generator.realLiteral(operandNode, expected, true)
		}
	}
	if node.Operator == TokenBang {
		expected = plainType(kindI32)
	}
	start := generator.body.Length()
	var inner value
	if node.Operator == TokenBang {
		inner = generator.generateTruth(node.Left, false)
	} else {
		inner = generator.generateExpression(node.Left, expected)
	}
	innerType := inner.valueType
	if !innerType.isValid() {
		return value{}
	}
	if innerType.isVector() {
		return generator.generateVectorUnary(node, inner)
	}
	kind := innerType.kind
	switch node.Operator {
	case TokenBang:
		if innerType != plainType(kindI32) {
			generator.reportCondition(innerType, node.Left, notOperandRole)
			return value{}
		}
		if inner.isConstant {
			result := booleanConstant(inner.bits == 0)
			result.isFolded = inner.isFolded
			return result
		}
		generator.body.Op(wasm.OpI32Eqz)
		return value{valueType: innerType, isBoolean: true}
	case TokenTilde:
		if !innerType.isInteger() {
			generator.report(CodeOperatorType, "the operator '~' is not defined for the type "+compilation.typeName(innerType), "", node.Span)
			return value{}
		}
		if inner.isConstant {
			return value{valueType: innerType, isConstant: true, isFolded: inner.isFolded, bits: wrapToKind(kind, ^inner.bits)}
		}
		generator.emitConstant(kind, ^uint64(0))
		generator.body.Op(binaryOpcode(TokenCaret, kind))
		return value{valueType: innerType}
	}
	isNegatable := innerType.isReal() || (innerType.isInteger() && innerType.isSigned())
	if !isNegatable {
		help := ""
		if innerType.isInteger() {
			help = "an unsigned integer has no negative; write 0 - … to wrap around"
		}
		generator.report(CodeOperatorType, "the operator '-' is not defined for the type "+compilation.typeName(innerType), help, node.Span)
		return value{}
	}
	if inner.isConstant {
		return value{valueType: innerType, isConstant: true, isFolded: inner.isFolded, bits: foldNegation(kind, inner.bits)}
	}
	switch kind {
	case kindF32:
		generator.body.Op(wasm.OpF32Neg)
	case kindF64:
		generator.body.Op(wasm.OpF64Neg)
	default:
		middle := generator.body.Length()
		generator.emitConstant(kind, 0)
		generator.moveToFront(start, middle)
		generator.body.Op(binaryOpcode(TokenMinus, kind))
	}
	return value{valueType: innerType}
}
