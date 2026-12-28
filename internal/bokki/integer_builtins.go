package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// The built-in functions that are more than one instruction:
//
//	i32.min(a, b)  i32.max(a, b)   and the same for u32, i64 and u64
//	T.select(whenTrue, whenFalse, condition)   for T = i32 u32 i64 u64 f32 f64
//	i32.abs(a)  i64.abs(a)
//
// The first two stand for the select instruction and abs for a shift, an exclusive or and a
// subtraction, so nothing branches. Every argument is evaluated, in
// the order written; select has the operand order of the instruction, as v128.bitselect has.

func isIntegerKind(kind typeKind) bool {
	return kind >= kindI32 && kind <= kindU64
}

// generateIntegerExtreme generates T.min(a, b) and T.max(a, b) for an integer type T:
// "a b (a < b) select" with each operand evaluated once.
func (generator *generator) generateIntegerExtreme(namespace typeKind, isMinimum bool, arguments []ExpressionIndex, node *ExpressionNode) value {
	spelling := kindTable[namespace].name + ".max"
	comparison := TokenGreater
	if isMinimum {
		spelling = kindTable[namespace].name + ".min"
		comparison = TokenLess
	}
	if !generator.checkArgumentCount(len(arguments), 2, spelling, node) {
		return generator.abandonArguments(arguments)
	}
	wanted := plainType(namespace)
	wasmType := kindTable[namespace].wasmType
	left := generator.generateExpression(arguments[0], wanted)
	isValid := generator.expectType(left.valueType, wanted, generator.tree.Expressions[arguments[0]].Span, "argument 1 of '"+spelling+"'")
	right := generator.generateExpression(arguments[1], wanted)
	isValid = generator.expectType(right.valueType, wanted, generator.tree.Expressions[arguments[1]].Span, "argument 2 of '"+spelling+"'") && isValid
	if !isValid {
		return value{}
	}
	if left.isConstant && right.isConstant {
		isLeft, _ := foldBinary(comparison, namespace, left.bits, right.bits)
		chosen := right
		if isLeft != 0 {
			chosen = left
		}
		chosen.isFolded = true
		return chosen
	}
	// The smaller and the larger of two values do not depend on their order, so a constant
	// operand takes the second place, where it needs no local.
	if left.isConstant {
		left, right = right, left
	}
	first := generator.takeTemporary(wasmType)
	if right.isConstant {
		generator.body.OpIndex(wasm.OpLocalTee, first)
		generator.emitConstant(namespace, right.bits)
		generator.body.OpIndex(wasm.OpLocalGet, first)
		generator.emitConstant(namespace, right.bits)
	} else {
		second := generator.takeTemporary(wasmType)
		generator.body.OpIndex(wasm.OpLocalSet, second)
		generator.body.OpIndex(wasm.OpLocalTee, first)
		generator.body.OpIndex(wasm.OpLocalGet, second)
		generator.body.OpIndex(wasm.OpLocalGet, first)
		generator.body.OpIndex(wasm.OpLocalGet, second)
		generator.releaseTemporary(second, wasmType)
	}
	generator.releaseTemporary(first, wasmType)
	generator.body.Op(binaryOpcode(comparison, namespace))
	generator.body.Op(wasm.OpSelect)
	return value{valueType: wanted}
}

// generateSelect generates T.select(whenTrue, whenFalse, condition): whenTrue when the condition
// is not zero, whenFalse otherwise.
func (generator *generator) generateSelect(namespace typeKind, arguments []ExpressionIndex, node *ExpressionNode) value {
	spelling := kindTable[namespace].name + ".select"
	if !generator.checkArgumentCount(len(arguments), 3, spelling, node) {
		return generator.abandonArguments(arguments)
	}
	wanted := plainType(namespace)
	whenTrue := generator.generateExpression(arguments[0], wanted)
	isValid := generator.expectType(whenTrue.valueType, wanted, generator.tree.Expressions[arguments[0]].Span, "argument 1 of '"+spelling+"'")
	start := generator.body.Length()
	whenFalse := generator.generateExpression(arguments[1], wanted)
	isValid = generator.expectType(whenFalse.valueType, wanted, generator.tree.Expressions[arguments[1]].Span, "argument 2 of '"+spelling+"'") && isValid
	middle := generator.body.Length()
	condition := generator.generateTruth(arguments[2], false)
	if condition.valueType.isValid() && condition.valueType != plainType(kindI32) {
		generator.reportCondition(condition.valueType, arguments[2], "argument 3 of '"+spelling+"'")
		isValid = false
	}
	if !isValid || !condition.valueType.isValid() {
		return value{}
	}
	if condition.isConstant {
		chosen, other := whenTrue, whenFalse
		if condition.bits == 0 {
			chosen, other = whenFalse, whenTrue
		}
		switch {
		case other.isConstant:
			// Only the chosen operand left code, or none did.
			chosen.isFolded = true
			return chosen
		case chosen.isConstant:
			// The other operand is on the stack alone; it is evaluated and not used. Its code
			// has to run, so the result is a value on the stack and no constant any more.
			generator.body.Op(wasm.OpDrop)
			generator.materialize(&chosen)
			return chosen
		case condition.bits != 0:
			generator.body.Op(wasm.OpDrop)
			return chosen
		}
	}
	end := generator.body.Length()
	// Both values have to lie below the condition, in order: a constant is written where its
	// operand stands.
	if whenFalse.isConstant {
		generator.materialize(&whenFalse)
		generator.moveToFront(middle, end)
	}
	if whenTrue.isConstant {
		tail := generator.body.Length()
		generator.materialize(&whenTrue)
		generator.moveToFront(start, tail)
	}
	generator.materialize(&condition)
	generator.body.Op(wasm.OpSelect)
	return value{valueType: wanted}
}

// generateIntegerAbsolute generates T.abs(a) for T = i32 and i64 without a branch: with the
// sign of a spread over a whole word, "(a ^ sign) - sign". The smallest value has no positive
// counterpart in two's complement, so its absolute value wraps around to itself.
func (generator *generator) generateIntegerAbsolute(namespace typeKind, arguments []ExpressionIndex, node *ExpressionNode) value {
	spelling := kindTable[namespace].name + ".abs"
	if !generator.checkArgumentCount(len(arguments), 1, spelling, node) {
		return generator.abandonArguments(arguments)
	}
	wanted := plainType(namespace)
	wasmType := kindTable[namespace].wasmType
	operand := generator.generateExpression(arguments[0], wanted)
	if !generator.expectType(operand.valueType, wanted, generator.tree.Expressions[arguments[0]].Span, "argument 1 of '"+spelling+"'") {
		return value{}
	}
	if operand.isConstant {
		bits := operand.bits
		if signedOf(namespace, bits) < 0 {
			bits = foldNegation(namespace, bits)
		}
		return foldedValue(wanted, bits)
	}
	signShift := uint64(31)
	if isWideKind(namespace) {
		signShift = 63
	}
	temporary := generator.takeTemporary(wasmType)
	generator.body.OpIndex(wasm.OpLocalTee, temporary)
	generator.body.OpIndex(wasm.OpLocalGet, temporary)
	generator.emitConstant(namespace, signShift)
	generator.body.Op(binaryOpcode(TokenShiftRight, namespace))
	generator.body.OpIndex(wasm.OpLocalTee, temporary)
	generator.body.Op(binaryOpcode(TokenCaret, namespace))
	generator.body.OpIndex(wasm.OpLocalGet, temporary)
	generator.body.Op(binaryOpcode(TokenMinus, namespace))
	generator.releaseTemporary(temporary, wasmType)
	return value{valueType: wanted}
}
