package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// generateLogical generates && and ||, which evaluate their right operand only when needed.
// needsBoolean asks for exactly 0 or 1; a condition does not need that.
func (generator *generator) generateLogical(node *ExpressionNode, needsBoolean bool) value {
	result, _ := generator.generateLogicalForm(node, needsBoolean)
	return result
}

// generateLogicalForm also tells whether the operator was generated without a branch, which
// happens when evaluating the right operand in any case cannot be observed (optimizer.go).
func (generator *generator) generateLogicalForm(node *ExpressionNode, needsBoolean bool) (value, bool) {
	isAnd := node.Operator == TokenAmpersandAmpersand
	logicalType := plainType(kindI32)
	// The left operand is only asked whether it is zero, so it never has to be exactly 0 or 1.
	left := generator.generateTruth(node.Left, false)
	leftIsValid := generator.expectLogical(left, node.Left)
	normalize := func(right *value) {
		generator.materialize(right)
		if needsBoolean && !right.isBoolean {
			generator.emitZeroTest(kindI32, true)
			right.isBoolean = true
		}
	}
	if left.isConstant {
		start := generator.body.Length()
		right := generator.generateTruth(node.Right, needsBoolean)
		rightIsValid := generator.expectLogical(right, node.Right)
		if !leftIsValid || !rightIsValid {
			return value{}, false
		}
		leftDecides := (left.bits != 0) != isAnd
		if right.isConstant {
			truth := right.bits != 0
			if leftDecides {
				truth = left.bits != 0
			}
			// A constant has written no code, so there is nothing to take out.
			result := booleanConstant(truth)
			result.isFolded = left.isFolded || right.isFolded
			return result, false
		}
		if leftDecides {
			// The right operand must not run, so its code is taken out again.
			generator.truncate(start)
			result := booleanConstant(!isAnd)
			result.isFolded = true
			return result, false
		}
		normalize(&right)
		return right, false
	}
	branchStart := generator.body.Length()
	generator.body.OpBlock(wasm.OpIf, wasm.BlockType{Kind: wasm.BlockValue, Value: wasm.I32})
	generator.blockDepth++
	if !isAnd {
		generator.emitInteger(1)
		generator.body.Op(wasm.OpElse)
	}
	rightStart := generator.body.Length()
	right := generator.generateTruth(node.Right, needsBoolean)
	rightIsValid := generator.expectLogical(right, node.Right)
	generator.materialize(&right)
	needsNoBranch := leftIsValid && rightIsValid && !generator.compilation.options.Unoptimized && generator.isCheapPureCode(rightStart)
	if needsNoBranch {
		operand := append([]byte(nil), generator.body.Bytes()[rightStart:]...)
		generator.blockDepth--
		generator.truncate(branchStart)
		return generator.combineLogical(isAnd, needsBoolean, left.isBoolean, right.isBoolean, operand), true
	}
	normalize(&right)
	if isAnd {
		generator.body.Op(wasm.OpElse)
		generator.emitInteger(0)
	}
	generator.body.Op(wasm.OpEnd)
	generator.blockDepth--
	if !leftIsValid || !rightIsValid {
		return value{}, false
	}
	return value{valueType: logicalType, isBoolean: right.isBoolean}, false
}

// generateTruth gives the value of an expression that is used as a truth. An && or || in it is
// asked for exactly 0 or 1 only when needsBoolean says so; generateExpression always asks.
func (generator *generator) generateTruth(index ExpressionIndex, needsBoolean bool) value {
	inner, node := generator.withoutParentheses(index)
	if isLogicalNode(node) && !generator.compilation.options.Unoptimized {
		return generator.generateLogical(node, needsBoolean)
	}
	if !needsBoolean && node.Kind == ExpressionBinary && isComparison(node.Operator) && !generator.compilation.options.Unoptimized {
		result, _ := generator.generateBinary(node, plainType(kindI32), useTruth)
		return result
	}
	return generator.generateExpression(inner, plainType(kindI32))
}

func booleanConstant(truth bool) value {
	result := value{valueType: plainType(kindI32), isConstant: true, isBoolean: true}
	if truth {
		result.bits = 1
	}
	return result
}

func (generator *generator) expectLogical(found value, index ExpressionIndex) bool {
	if !found.valueType.isValid() {
		return false
	}
	if found.valueType == plainType(kindI32) {
		return true
	}
	generator.reportCondition(found.valueType, index, "an operand of && and ||")
	return false
}

const notOperandRole = "the operand of '!'"

func (generator *generator) reportCondition(found Type, index ExpressionIndex, role string) {
	span := generator.tree.Expressions[index].Span
	written := generator.comparableText(index)
	comparison, negation := " != ", ""
	if role == notOperandRole || generator.followsNot(span) {
		comparison, negation = " == ", " instead of !"+written
	}
	help := ""
	switch {
	case found.isVector():
		help = "a vector is no truth value; reduce it with v128.any_true(…) or all_true(…)"
	case found.isPointer() || found.isFunction():
		help = "compare with null: write " + written + comparison + "null" + negation
	case found.isSlice():
		help = "a slice is no truth value; test its length: write " + written + ".length" + comparison + "0" + negation
	case found.isNumber():
		help = "compare with 0: write " + written + comparison + "0" + negation
	}
	generator.report(CodeConditionType, role+" has type i32, not "+generator.compilation.typeName(found), help, span)
}

// longestQuotedOperand is the number of bytes up to which a help line repeats an operand.
const longestQuotedOperand = 40

// comparableText gives an expression as it is written, in a form that can stand on the left of
// a comparison: an expression with an operator of its own is put in parentheses. A long one,
// or one that spans lines, is shown as "…".
func (generator *generator) comparableText(index ExpressionIndex) string {
	node := &generator.tree.Expressions[index]
	text := generator.text(node.Span)
	isShort := len(text) > 0 && len(text) <= longestQuotedOperand
	for position := 0; position < len(text) && isShort; position++ {
		isShort = text[position] != '\n' && text[position] != '\r'
	}
	if !isShort {
		return "…"
	}
	if node.Kind == ExpressionBinary || node.Kind == ExpressionUnary {
		return "(" + text + ")"
	}
	return text
}

// followsNot tells whether an expression is the operand of a "!", looking through the
// parentheses around it.
func (generator *generator) followsNot(span Span) bool {
	position := int(span.Offset) - 1
	for position >= 0 && (generator.source[position] == ' ' || generator.source[position] == '(') {
		position--
	}
	return position >= 0 && generator.source[position] == '!'
}

// generateCondition generates the condition of an if or a while. With invert the opposite
// truth is produced, which is what leaves a loop. A constant condition writes nothing:
// isConstant is set and truth tells its value.
func (generator *generator) generateCondition(index ExpressionIndex, invert bool) (isConstant bool, truth bool) {
	_, isConstant, truth = generator.generateConditionValue(index, invert)
	return isConstant, truth
}

// generateConditionValue is generateCondition that also gives the value a condition that is
// no constant leaves on the stack, which tells whether it is known to be 0 or 1.
func (generator *generator) generateConditionValue(index ExpressionIndex, invert bool) (result value, isConstant bool, truth bool) {
	node := &generator.tree.Expressions[index]
	for node.Kind == ExpressionParenthesized {
		index = node.Left
		node = &generator.tree.Expressions[index]
	}
	if node.Kind == ExpressionUnary && node.Operator == TokenBang {
		return generator.generateConditionValue(node.Left, !invert)
	}
	inverted := false
	switch {
	case node.Kind == ExpressionBinary && isLogical(node.Operator):
		result = generator.generateLogical(node, false)
	case node.Kind == ExpressionBinary:
		use := useTruth
		if invert {
			use = useOpposite
		}
		result, inverted = generator.generateBinary(node, plainType(kindI32), use)
	default:
		result = generator.generateExpression(index, plainType(kindI32))
	}
	if !result.valueType.isValid() {
		return value{}, true, false
	}
	if result.valueType != plainType(kindI32) {
		generator.reportCondition(result.valueType, index, "a condition")
		generator.materialize(&result)
		generator.dropValues(result.valueType)
		return value{}, true, false
	}
	if result.isConstant {
		return result, true, (result.bits != 0) != (invert && !inverted)
	}
	if invert && !inverted {
		generator.body.Op(wasm.OpI32Eqz)
		result.isBoolean = true
	}
	return result, false, false
}
