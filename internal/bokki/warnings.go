package bokki

import "github.com/multteog/cupbokki/internal/diagnostic"

// Warnings name code that compiles and is probably not what was meant. They never change the
// module and never fail a compilation. Emit them once after a function was generated without
// errors. The standard modules get none.
const (
	// CodeComparisonOperand: a comparison without parentheses as an operand of & | ^.
	CodeComparisonOperand = "B0602"
	// CodeUnusedVariable: a local variable that the function never names again and whose
	// initial value calls nothing.
	CodeUnusedVariable = "B0603"
	// CodeUnusedParameter: a parameter that the body never names, of a function that is neither
	// exported nor used as a value of a function type.
	CodeUnusedParameter = "B0604"
)

func (generator *generator) warn(code string, message string, help string, span Span) {
	generator.report(code, message, help, span)
	generator.found[len(generator.found)-1].Severity = diagnostic.Warning
}

// warningScan reads one function body.
type warningScan struct {
	generator *generator
	nextLocal int
	callCount int
}

// reportWarnings adds the warnings of the function that was generated.
func (generator *generator) reportWarnings() {
	declaration := &generator.tree.Functions[generator.function.declaration]
	// Locals remain in declaration order after their scopes close. Resolved
	// uses were marked by localPlace, including an assignment to a local.
	params := len(generator.function.parameters)
	scan := warningScan{generator: generator, nextLocal: params}
	scan.statement(declaration.Body)
	hasFreeSignature := !generator.function.isExported && !generator.function.isNamedAsValue
	bodyStart := int(generator.tree.Statements[declaration.Body].Offset)
	for _, item := range generator.file.declarations.found {
		// An error in the parameters was reported with the declarations of the file.
		if item.Offset >= int(declaration.Offset) && item.Offset < bodyStart {
			hasFreeSignature = false
		}
	}
	for i, parameter := range generator.function.parameters {
		text := parameter.text
		if hasFreeSignature && !generator.locals[i].referenced {
			generator.warn(CodeUnusedParameter, "the parameter '"+text+"' of the function '"+generator.function.name+"' is never used", "remove the parameter and the argument of every call", parameter.name)
		}
	}
	for _, local := range generator.locals[params:] {
		if !local.referenced {
			name := local.name
			text := generator.text(name)
			generator.warn(CodeUnusedVariable, "the variable '"+text+"' is never used", "remove the declaration, or use the variable", name)
		}
	}
}

func (scan *warningScan) statement(index StatementIndex) {
	if index == 0 {
		return
	}
	tree := scan.generator.tree
	node := &tree.Statements[index]
	switch node.Kind {
	case StatementVariable:
		variable := &tree.Variables[node.Variable]
		callsBefore := scan.callCount
		scan.expression(variable.Value)
		for _, element := range tree.ExpressionList(variable.List) {
			scan.expression(element)
		}
		// An initializer may be a call written solely for its side effects.
		if scan.callCount != callsBefore {
			scan.generator.locals[scan.nextLocal].referenced = true
		}
		scan.nextLocal++
	case StatementAssignment:
		scan.expression(node.Target)
		scan.expression(node.Value)
	case StatementCall, StatementReturn:
		scan.expression(node.Value)
	case StatementIf, StatementWhile:
		scan.expression(node.Value)
		scan.statement(node.Body)
		scan.statement(node.Else)
	case StatementSwitch, StatementBlock:
		scan.expression(node.Value)
		for _, child := range tree.StatementList(node.Children) {
			scan.statement(child)
		}
	}
}

func (scan *warningScan) expression(index ExpressionIndex) {
	if index == 0 {
		return
	}
	tree := scan.generator.tree
	node := &tree.Expressions[index]
	switch node.Kind {
	case ExpressionBinary:
		scan.generator.checkComparisonOperand(node)
	case ExpressionCall:
		scan.callCount++
		for _, argument := range tree.ExpressionList(node.Arguments) {
			scan.expression(argument)
		}
	case ExpressionSize, ExpressionCast:
		scan.typeNames(node.Type)
	}
	scan.expression(node.Left)
	scan.expression(node.Right)
}

// typeNames counts the names in the length of an array type, which is an expression.
func (scan *warningScan) typeNames(index TypeIndex) {
	tree := scan.generator.tree
	for index != 0 {
		node := &tree.Types[index]
		scan.expression(node.Count)
		index = node.Element
	}
}

func isBitOperator(operator TokenKind) bool {
	return operator == TokenAmpersand || operator == TokenPipe || operator == TokenCaret
}

// isTruth tells whether an expression is written as a truth: a comparison, a logical
// operation, a "!", or a bit operation of two of them, with or without parentheses.
func (generator *generator) isTruth(index ExpressionIndex) bool {
	_, node := generator.withoutParentheses(index)
	switch node.Kind {
	case ExpressionUnary:
		return node.Operator == TokenBang
	case ExpressionBinary:
		if isBitOperator(node.Operator) {
			return generator.isTruth(node.Left) && generator.isTruth(node.Right)
		}
		return isComparison(node.Operator) || isLogical(node.Operator)
	case ExpressionName:
		name := generator.text(node.Name)
		return name == "true" || name == "false"
	}
	return false
}

// longestQuotedOperation is the number of bytes up to which a warning repeats an expression.
const longestQuotedOperation = 60

// checkComparisonOperand warns about "x & 1 == 0": as in C a comparison binds tighter than
// & | ^, so this is "x & (1 == 0)". Nothing is said when the comparison stands in parentheses,
// or when the other operand is a truth too, as in "a == b & c == d".
func (generator *generator) checkComparisonOperand(node *ExpressionNode) {
	if !isBitOperator(node.Operator) {
		return
	}
	tree := generator.tree
	left, right := &tree.Expressions[node.Left], &tree.Expressions[node.Right]
	isBareComparison := func(operand *ExpressionNode) bool {
		return operand.Kind == ExpressionBinary && isComparison(operand.Operator)
	}
	bit := node.Operator.String()
	var comparison, written, meant string
	switch {
	case isBareComparison(right) && !generator.isTruth(node.Left):
		comparison = right.Operator.String()
		written = generator.text(left.Span) + " " + bit + " (" + generator.text(right.Span) + ")"
		meant = "(" + generator.text(left.Span) + " " + bit + " " + generator.text(tree.Expressions[right.Left].Span) + ") " + comparison + " " + generator.text(tree.Expressions[right.Right].Span)
	case isBareComparison(left) && !generator.isTruth(node.Right):
		comparison = left.Operator.String()
		written = "(" + generator.text(left.Span) + ") " + bit + " " + generator.text(right.Span)
		meant = generator.text(tree.Expressions[left.Left].Span) + " " + comparison + " (" + generator.text(tree.Expressions[left.Right].Span) + " " + bit + " " + generator.text(right.Span) + ")"
	default:
		return
	}
	message := "'" + comparison + "' binds tighter than '" + bit + "': the comparison is computed first"
	help := "put the '" + bit + "' operation in parentheses, as in (a " + bit + " b) " + comparison + " c; to keep the meaning it has now, put the comparison in parentheses"
	isQuotable := len(generator.text(node.Span)) <= longestQuotedOperation
	for _, character := range node.Span.Text(generator.source) {
		isQuotable = isQuotable && character != '\n' && character != '\r'
	}
	if isQuotable {
		message = "'" + comparison + "' binds tighter than '" + bit + "': this is " + written
		help = "write " + meant + "; to keep the meaning it has now, write " + written
	}
	generator.warn(CodeComparisonOperand, message, help, node.Span)
}
