package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

// treeDump prints a tree as nested lists so that tests can compare structure as text.
type treeDump struct {
	tree   *Tree
	source []byte
}

func (dump treeDump) typeText(index TypeIndex) string {
	if index == 0 {
		return "<none>"
	}
	node := dump.tree.Types[index]
	switch node.Kind {
	case TypeNamed:
		if node.Module.IsEmpty() {
			return string(node.Name.Text(dump.source))
		}
		return string(node.Module.Text(dump.source)) + "." + string(node.Name.Text(dump.source))
	case TypePointer:
		return "(pointer " + dump.typeText(node.Element) + ")"
	case TypeSlice:
		return "(slice " + dump.typeText(node.Element) + ")"
	case TypeArray:
		return "(array " + dump.typeText(node.Element) + " " + dump.expression(node.Count) + ")"
	}
	return "<invalid type>"
}

func (dump treeDump) expression(index ExpressionIndex) string {
	if index == 0 {
		return "<none>"
	}
	node := dump.tree.Expressions[index]
	switch node.Kind {
	case ExpressionInteger, ExpressionReal, ExpressionCharacter, ExpressionString, ExpressionName:
		return string(node.Text(dump.source))
	case ExpressionParenthesized:
		return "(group " + dump.expression(node.Left) + ")"
	case ExpressionUnary:
		return "(" + node.Operator.String() + " " + dump.expression(node.Left) + ")"
	case ExpressionBinary:
		return "(" + node.Operator.String() + " " + dump.expression(node.Left) + " " + dump.expression(node.Right) + ")"
	case ExpressionCall:
		text := "(call " + dump.expression(node.Left)
		for _, argument := range dump.tree.ExpressionList(node.Arguments) {
			text += " " + dump.expression(argument)
		}
		return text + ")"
	case ExpressionIndexed:
		return "(index " + dump.expression(node.Left) + " " + dump.expression(node.Right) + ")"
	case ExpressionMember:
		return "(member " + dump.expression(node.Left) + " " + string(node.Name.Text(dump.source)) + ")"
	case ExpressionSize:
		return "(size " + dump.typeText(node.Type) + ")"
	case ExpressionCast:
		return "(cast " + dump.typeText(node.Type) + " " + dump.expression(node.Left) + ")"
	}
	return "<invalid expression>"
}

func (dump treeDump) variable(index uint32) string {
	variable := dump.tree.Variables[index]
	text := dump.typeText(variable.Type) + " " + string(variable.Name.Text(dump.source))
	if variable.HasList {
		text += " (list"
		for _, element := range dump.tree.ExpressionList(variable.List) {
			text += " " + dump.expression(element)
		}
		text += ")"
	} else if variable.Value != 0 {
		text += " " + dump.expression(variable.Value)
	}
	return text
}

func (dump treeDump) statement(index StatementIndex) string {
	if index == 0 {
		return "<none>"
	}
	node := dump.tree.Statements[index]
	switch node.Kind {
	case StatementVariable:
		return "(local " + dump.variable(node.Variable) + ")"
	case StatementAssignment:
		return "(" + node.Operator.String() + " " + dump.expression(node.Target) + " " + dump.expression(node.Value) + ")"
	case StatementCall:
		return dump.expression(node.Value)
	case StatementIf:
		text := "(if " + dump.expression(node.Value) + " " + dump.statement(node.Body)
		if node.Else != 0 {
			text += " else " + dump.statement(node.Else)
		}
		return text + ")"
	case StatementWhile:
		return "(while " + dump.expression(node.Value) + " " + dump.statement(node.Body) + ")"
	case StatementBlock:
		text := "{"
		for _, child := range dump.tree.StatementList(node.Children) {
			text += " " + dump.statement(child)
		}
		return text + " }"
	case StatementBreak:
		return "(break)"
	case StatementContinue:
		return "(continue)"
	case StatementReturn:
		if node.Value == 0 {
			return "(return)"
		}
		return "(return " + dump.expression(node.Value) + ")"
	}
	return "<invalid statement>"
}

func (dump treeDump) typedNames(list []TypedName) string {
	parts := make([]string, len(list))
	for index, item := range list {
		parts[index] = dump.typeText(item.Type) + " " + string(item.Name.Text(dump.source))
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

func (dump treeDump) module() string {
	var lines []string
	tree := dump.tree
	for _, declaration := range tree.Declarations {
		text := ""
		exported := false
		switch declaration.Kind {
		case DeclarationImport:
			item := tree.Imports[declaration.Index]
			text = "(import " + string(item.Name.Text(dump.source)) + " " + string(item.Path.Text(dump.source))
			if item.IsHost {
				text += " host"
			}
			for _, prototype := range tree.PrototypeList(item.Prototypes) {
				text += " (prototype " + dump.typeText(prototype.Result) + " " + string(prototype.Name.Text(dump.source)) + " " + dump.typedNames(tree.ParameterList(prototype.Parameters)) + ")"
			}
			text += ")"
		case DeclarationConstant:
			item := tree.Constants[declaration.Index]
			exported = item.Exported
			text = "(const " + dump.typeText(item.Type) + " " + string(item.Name.Text(dump.source)) + " " + dump.expression(item.Value) + ")"
		case DeclarationStructure:
			item := tree.Structures[declaration.Index]
			exported = item.Exported
			text = "(struct " + string(item.Name.Text(dump.source)) + " " + dump.typedNames(tree.FieldList(item.Fields)) + ")"
		case DeclarationFunction:
			item := tree.Functions[declaration.Index]
			exported = item.Exported
			text = "(function " + dump.typeText(item.Result) + " " + string(item.Name.Text(dump.source)) + " " + dump.typedNames(tree.ParameterList(item.Parameters)) + " " + dump.statement(item.Body) + ")"
		case DeclarationVariable:
			item := tree.Variables[declaration.Index]
			exported = item.Exported
			text = "(global " + dump.variable(declaration.Index) + ")"
			if !item.IsGlobal {
				text += " <not marked global>"
			}
		}
		if exported {
			text = "export " + text
		}
		lines = append(lines, text)
	}
	return strings.Join(lines, "\n")
}

const testFileName = "test.bokki"

func parseText(source string) (*Tree, []diagnostic.Diagnostic) {
	list := &diagnostic.List{}
	bytes := []byte(source)
	tokens := Tokenize(bytes, testFileName, list)
	tree := Parse(bytes, tokens, testFileName, list)
	return tree, list.Sorted(nil)
}

func describeDiagnostics(found []diagnostic.Diagnostic) string {
	text := ""
	for _, item := range found {
		text += "\n  " + item.File + ":" + decimal(item.Line) + ":" + decimal(item.Column) + ": " + item.Code + ": " + item.Message
		if item.Help != "" {
			text += " [help: " + item.Help + "]"
		}
	}
	return text
}

func decimal(value int) string {
	if value == 0 {
		return "0"
	}
	digits := ""
	negative := value < 0
	if negative {
		value = -value
	}
	for value > 0 {
		digits = string(rune('0'+value%10)) + digits
		value /= 10
	}
	if negative {
		return "-" + digits
	}
	return digits
}

// parseClean parses source and fails the test when anything is reported.
func parseClean(test *testing.T, source string) treeDump {
	test.Helper()
	tree, found := parseText(source)
	if len(found) != 0 {
		test.Fatalf("unexpected diagnostics for:\n%s%s", source, describeDiagnostics(found))
	}
	return treeDump{tree: tree, source: []byte(source)}
}

// expressionDump parses "T f() { return <expression>; }" and prints the expression.
func expressionDump(test *testing.T, expression string) string {
	test.Helper()
	dump := parseClean(test, "i32 f() { return "+expression+"; }")
	function := dump.tree.Functions[0]
	children := dump.tree.StatementList(dump.tree.Statements[function.Body].Children)
	return dump.expression(dump.tree.Statements[children[0]].Value)
}

// statementDump parses the statements as a function body and prints them.
func statementDump(test *testing.T, statements string) string {
	test.Helper()
	dump := parseClean(test, "void f() { "+statements+" }")
	return dump.statement(dump.tree.Functions[0].Body)
}
