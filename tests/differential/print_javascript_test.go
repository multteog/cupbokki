package differential

import (
	"math"
	"strconv"
	"strings"
)

// javascriptPrinter prints a whole program as the body of a JavaScript function that takes
// the model runtime R and returns the entry point, the checksum and the global objects.
type javascriptPrinter struct {
	text strings.Builder
}

const javascriptPrelude = `'use strict';
let checksum = 0n;
function mix(value) { checksum = BigInt.asUintN(64, (checksum ^ value) * 1099511628211n + 0x9E3779B97F4A7C15n); }
const bits32 = R.bits32, bits64 = R.bits64, clean32 = R.clean32, clean64 = R.clean64;
`

func printJavascript(program *program) string {
	printer := &javascriptPrinter{}
	text := &printer.text
	text.WriteString(javascriptPrelude)
	for _, item := range program.structures {
		text.WriteString("const T_" + item.name + " = R.structure(" + decimal(uint64(item.dataType.size)) + ", [")
		for _, member := range item.fields {
			if member.arrayLength != 0 {
				continue
			}
			text.WriteString("['" + member.name + "', " + typeDescriptor(member.fieldType) + ", " + decimal(uint64(member.offset)) + "], ")
		}
		text.WriteString("]);\n")
	}
	for _, constant := range program.constants {
		if constant.text != "" {
			text.WriteString("const " + constant.name + " = R.slice(R.bytes([")
			for index := 0; index < len(constant.text); index++ {
				text.WriteString(decimal(uint64(constant.text[index])) + ",")
			}
			text.WriteString("]), " + decimal(uint64(len(constant.text))) + ");\n")
			continue
		}
		text.WriteString("const " + constant.name + " = " + printer.expression(constant.initial) + ";\n")
	}
	for _, global := range program.globals {
		printer.printDeclaration(global, global.initial, 0)
		for index, item := range global.list {
			offset := uint64(index) * uint64(global.variableType.size)
			text.WriteString("R.store(R.offset(" + global.name + ", " + decimal(offset) + "), " + typeDescriptor(global.variableType) + ", " + printer.expression(item) + ");\n")
		}
	}
	for _, item := range program.functions {
		if item.isFixed {
			continue
		}
		printer.printFunction(item)
	}
	text.WriteString("const calls = [\n")
	for _, call := range program.calls {
		arguments := printer.arguments(call.arguments)
		var kinds []string
		if call.function.result != nil {
			kinds = appendKinds(kinds, call.function.result)
		}
		text.WriteString("['" + call.function.name + "', () => [" + arguments + "], () => " + call.function.name + "(" + arguments + "), [" + strings.Join(kinds, ",") + "]],\n")
	}
	text.WriteString("];\n")
	text.WriteString("return { run: run, calls: calls, checksum: () => checksum, objects: [\n")
	for _, global := range program.globals {
		if !global.inMemory {
			continue
		}
		var cells []string
		count := global.arrayLength
		if count == 0 {
			count = 1
		}
		for index := uint32(0); index < count; index++ {
			// Of a large array the first and the last elements are compared.
			if index >= 512 && index+512 < count {
				continue
			}
			cells = appendCells(cells, global.variableType, index*global.variableType.size)
		}
		text.WriteString("['" + global.name + "', " + global.name + ", [" + strings.Join(cells, ",") + "]],\n")
	}
	text.WriteString("] };\n")
	return text.String()
}

// appendCells lists the scalars of a type as pairs of offset and kind: the size in bytes of
// an integer, 14 for an f32 and 18 for an f64. Padding has no cell and is never compared.
func appendCells(cells []string, dataType *dataType, offset uint32) []string {
	switch dataType.kind {
	case kindStructure:
		for _, member := range dataType.structure.fields {
			count := member.arrayLength
			if count == 0 {
				count = 1
			}
			for index := uint32(0); index < count; index++ {
				cells = appendCells(cells, member.fieldType, offset+member.offset+index*member.fieldType.size)
			}
		}
		return cells
	case kindF32:
		return append(cells, decimal(uint64(offset)), "14")
	case kindF64:
		return append(cells, decimal(uint64(offset)), "18")
	case kindVector:
		for lane := 0; lane < dataType.laneCount; lane++ {
			cells = appendCells(cells, dataType.lane, offset+uint32(lane)*dataType.lane.size)
		}
		return cells
	}
	return append(cells, decimal(uint64(offset)), decimal(uint64(dataType.size)))
}

// appendKinds lists the scalars a value is made of when it crosses the module boundary.
func appendKinds(kinds []string, dataType *dataType) []string {
	if dataType.kind == kindStructure {
		for _, member := range dataType.structure.fields {
			kinds = appendKinds(kinds, member.fieldType)
		}
		return kinds
	}
	return append(kinds, "'"+dataType.name+"'")
}

func typeDescriptor(dataType *dataType) string {
	switch dataType.kind {
	case kindStructure:
		return "T_" + dataType.name
	case kindVector:
		return "'v128'"
	}
	return "'" + dataType.name + "'"
}

func variableSize(item *variable) uint32 {
	if item.arrayLength != 0 {
		return item.arrayLength * item.variableType.size
	}
	return item.variableType.size
}

// printDeclaration declares a global or a local variable with its first value.
func (printer *javascriptPrinter) printDeclaration(item *variable, initial *node, depth int) {
	text := &printer.text
	indent := strings.Repeat("  ", depth)
	if item.inMemory {
		text.WriteString(indent + "const " + item.name + " = R.allocate(" + decimal(uint64(variableSize(item))) + ");\n")
		if initial != nil {
			text.WriteString(indent + "R.store(" + item.name + ", " + typeDescriptor(item.variableType) + ", " + printer.expression(initial) + ");\n")
		}
		return
	}
	text.WriteString(indent + "let " + item.name + " = ")
	switch {
	case initial != nil:
		text.WriteString(printer.expression(initial))
	case item.variableType.kind == kindPointer:
		text.WriteString("null")
	case item.variableType.kind == kindSlice:
		text.WriteString("R.slice(null, 0)")
	default:
		text.WriteString("R.zero(" + typeDescriptor(item.variableType) + ")")
	}
	text.WriteString(";\n")
}

func (printer *javascriptPrinter) printFunction(item *function) {
	text := &printer.text
	text.WriteString("function " + item.name + "(")
	for index, parameter := range item.parameters {
		if index != 0 {
			text.WriteString(", ")
		}
		text.WriteString(parameter.name)
		if parameter.inMemory {
			text.WriteString("_value")
		}
	}
	text.WriteString(") {\n  R.step();\n")
	for _, parameter := range item.parameters {
		if parameter.inMemory {
			text.WriteString("  const " + parameter.name + " = R.allocate(" + decimal(uint64(parameter.variableType.size)) + ");\n")
			text.WriteString("  R.store(" + parameter.name + ", " + typeDescriptor(parameter.variableType) + ", " + parameter.name + "_value);\n")
		}
	}
	printer.printBlock(item.body, 1)
	text.WriteString("}\n")
}

func (printer *javascriptPrinter) printBlock(statements []*statement, depth int) {
	for _, item := range statements {
		printer.printStatement(item, depth)
	}
}

func (printer *javascriptPrinter) printStatement(item *statement, depth int) {
	text := &printer.text
	indent := strings.Repeat("  ", depth)
	switch item.kind {
	case statementDeclare:
		printer.printDeclaration(item.variable, item.value, depth)
	case statementAssign:
		text.WriteString(indent + printer.assignment(item) + "\n")
	case statementCall:
		text.WriteString(indent + printer.expression(item.value) + ";\n")
	case statementIf:
		text.WriteString(indent + "if (" + printer.expression(item.condition) + " !== 0) {\n")
		printer.printBlock(item.body, depth+1)
		if item.hasElse {
			text.WriteString(indent + "} else {\n")
			printer.printBlock(item.otherwise, depth+1)
		}
		text.WriteString(indent + "}\n")
	case statementWhile:
		text.WriteString(indent + "while (" + printer.expression(item.condition) + " !== 0) {\n" + indent + "  R.step();\n")
		printer.printBlock(item.body, depth+1)
		text.WriteString(indent + "}\n")
	case statementBreak:
		text.WriteString(indent + "break;\n")
	case statementContinue:
		text.WriteString(indent + "continue;\n")
	case statementReturn:
		if item.value == nil {
			text.WriteString(indent + "return;\n")
		} else {
			text.WriteString(indent + "return " + printer.expression(item.value) + ";\n")
		}
	case statementBlock:
		text.WriteString(indent + "{\n")
		printer.printBlock(item.body, depth+1)
		text.WriteString(indent + "}\n")
	case statementUnreachable:
		text.WriteString(indent + "throw new R.Trap('unreachable');\n")
	case statementCopy:
		text.WriteString(indent + "R.copy(" + printer.expression(item.operands[0]) + ", " + printer.expression(item.operands[1]) + ", " + printer.expression(item.operands[2]) + ");\n")
	case statementFill:
		text.WriteString(indent + "R.fill(" + printer.expression(item.operands[0]) + ", " + printer.expression(item.operands[1]) + ", " + printer.expression(item.operands[2]) + ");\n")
	}
}

// isMemoryPlace reports whether a place is in the linear memory, as opposed to a variable or
// a field of a structure that the model keeps as a JavaScript value.
func isMemoryPlace(item *node) bool {
	switch item.operation {
	case operationVariable:
		return item.variable.inMemory
	case operationField:
		base := item.operands[0]
		if base.nodeType.kind == kindPointer {
			return true
		}
		return isPlace(base) && isMemoryPlace(base)
	case operationIndex, operationDereference:
		return true
	case operationLane:
		return false
	}
	return false
}

func isPlace(item *node) bool {
	switch item.operation {
	case operationVariable, operationIndex, operationDereference:
		return true
	case operationField:
		base := item.operands[0]
		return base.nodeType.kind == kindPointer || isPlace(base)
	}
	return false
}

// address prints the pointer to a place in memory.
func (printer *javascriptPrinter) address(item *node) string {
	switch item.operation {
	case operationVariable:
		return item.variable.name
	case operationField:
		base := item.operands[0]
		var baseAddress string
		if base.nodeType.kind == kindPointer {
			baseAddress = printer.expression(base)
		} else {
			baseAddress = printer.address(base)
		}
		return "R.offset(" + baseAddress + ", " + decimal(uint64(item.field.offset)) + ")"
	case operationIndex:
		base := item.operands[0]
		baseAddress := printer.expression(base)
		if base.nodeType.kind == kindSlice {
			baseAddress += ".pointer"
		}
		return "R.offset(" + baseAddress + ", " + printer.expression(item.operands[1]) + " * " + decimal(uint64(storedTypeOf(item).size)) + ")"
	case operationDereference:
		return printer.expression(item.operands[0])
	}
	panic("differential: a place without an address")
}

func storedTypeOf(item *node) *dataType {
	if item.storedType != nil {
		return item.storedType
	}
	return item.nodeType
}

// registerPlace prints a place the model keeps as a JavaScript value.
func (printer *javascriptPrinter) registerPlace(item *node) string {
	switch item.operation {
	case operationVariable:
		return item.variable.name
	case operationField:
		return printer.registerPlace(item.operands[0]) + "." + item.field.name
	}
	panic("differential: a place that is neither in memory nor a value")
}

func binaryName(operator string) string {
	switch operator {
	case "+":
		return "add"
	case "-":
		return "sub"
	case "*":
		return "mul"
	case "/":
		return "div"
	case "%":
		return "rem"
	case "&":
		return "and"
	case "|":
		return "or"
	case "^":
		return "xor"
	case "<<":
		return "shl"
	}
	return "shr"
}

func compareName(operator string) string {
	switch operator {
	case "==":
		return "eq"
	case "!=":
		return "ne"
	case "<":
		return "lt"
	case "<=":
		return "le"
	case ">":
		return "gt"
	}
	return "ge"
}

func (printer *javascriptPrinter) assignment(item *statement) string {
	target := item.target
	stored := storedTypeOf(target)
	if target.operation == operationLane {
		return printer.laneAssignment(item)
	}
	if stored.kind == kindStructure && !stored.structure.isValue {
		return "R.copy(" + printer.address(target) + ", " + printer.address(item.value) + ", " + decimal(uint64(stored.size)) + ");"
	}
	value := printer.expression(item.value)
	operator := strings.TrimSuffix(item.operator, "=")
	if isMemoryPlace(target) {
		descriptor := typeDescriptor(stored)
		if operator == "" {
			return "{ const place = " + printer.address(target) + "; const value = " + value + "; R.store(place, " + descriptor + ", value); }"
		}
		return "{ const place = " + printer.address(target) + "; R.store(place, " + descriptor + ", " + printer.combine(target.nodeType, operator, "R.load(place, "+descriptor+")", value) + "); }"
	}
	// The value is computed before the place is named: a call in the value may replace the
	// whole structure the place is a field of, and the field of the new one is written.
	place := printer.registerPlace(target)
	text := "{ "
	if operator != "" {
		text += "const current = " + place + "; "
		value = printer.combine(target.nodeType, operator, "current", "value")
		text += "const value = " + printer.expression(item.value) + "; "
	} else {
		text += "const value = " + value + "; "
		value = "value"
	}
	if stored != target.nodeType {
		value = "R.wrap(" + typeDescriptor(stored) + ", " + value + ")"
	}
	return text + place + " = " + value + "; }"
}

func (printer *javascriptPrinter) combine(dataType *dataType, operator string, left string, right string) string {
	if dataType.kind == kindVector {
		return vectorOperatorCall(dataType, operator, left, right)
	}
	if dataType.kind == kindPointer {
		sign := ""
		if operator == "-" {
			sign = "-"
		}
		return "R.offset(" + left + ", " + sign + "(" + right + ") * " + decimal(uint64(dataType.element.size)) + ")"
	}
	return "R." + binaryName(operator) + "_" + dataType.name + "(" + left + ", " + right + ")"
}

func (printer *javascriptPrinter) expression(item *node) string {
	switch item.operation {
	case operationLiteral:
		return javascriptLiteral(item)
	case operationVariable:
		if item.isArray || item.variable.text != "" {
			return item.variable.name
		}
		if item.variable.inMemory {
			return "R.load(" + item.variable.name + ", " + typeDescriptor(item.nodeType) + ")"
		}
		if item.nodeType.kind == kindStructure {
			return "R.clone(" + item.variable.name + ")"
		}
		return item.variable.name
	case operationUnary:
		operand := printer.expression(item.operands[0])
		switch item.text {
		case "!":
			return "(" + operand + " === 0 ? 1 : 0)"
		case "-":
			if item.nodeType.kind == kindVector {
				return "R.v_neg('" + item.nodeType.name + "', " + operand + ")"
			}
			return "R.neg_" + item.nodeType.name + "(" + operand + ")"
		}
		if item.nodeType.kind == kindVector {
			return "R.v_not(" + operand + ")"
		}
		return "R.not_" + item.nodeType.name + "(" + operand + ")"
	case operationBinary:
		return printer.combine(item.operands[0].nodeType, item.text, printer.expression(item.operands[0]), printer.expression(item.operands[1]))
	case operationCompare:
		left := printer.expression(item.operands[0])
		right := printer.expression(item.operands[1])
		operandType := item.operands[0].nodeType
		if operandType.kind == kindVector {
			return "R.v_compare('" + operandType.name + "', '" + compareName(item.text) + "', " + left + ", " + right + ")"
		}
		if operandType.kind == kindPointer {
			switch item.text {
			case "==":
				return "R.pointerEqual(" + left + ", " + right + ")"
			case "!=":
				return "(1 - R.pointerEqual(" + left + ", " + right + "))"
			}
			return "(R.pointerOrder(" + left + ", " + right + ") " + item.text + " 0 ? 1 : 0)"
		}
		return "R." + compareName(item.text) + "(" + left + ", " + right + ")"
	case operationLogical:
		return "((" + printer.expression(item.operands[0]) + " !== 0 " + item.text + " " + printer.expression(item.operands[1]) + " !== 0) ? 1 : 0)"
	case operationCast:
		source := item.operands[0].nodeType
		operand := printer.expression(item.operands[0])
		if source.kind == kindPointer || item.nodeType.kind == kindPointer {
			return operand
		}
		if source.kind == kindVector || item.nodeType.kind == kindVector {
			return "R.v_cast('" + source.name + "', '" + item.nodeType.name + "', " + operand + ")"
		}
		return "R.cast_" + source.name + "_" + item.nodeType.name + "(" + operand + ")"
	case operationBuiltin:
		if item.text == "reinterpret" {
			return "R.reinterpret_" + item.nodeType.name + "_" + item.operands[0].nodeType.name + "(" + printer.arguments(item.operands) + ")"
		}
		return "R." + item.text + "_" + item.typeArgument.name + "(" + printer.arguments(item.operands) + ")"
	case operationVectorBuiltin:
		text := "R.v_" + item.text + "('" + item.typeArgument.name + "', " + printer.arguments(item.operands)
		if item.text == "convert_low" {
			text += ", '" + item.operands[0].nodeType.name + "'"
		}
		if len(item.lanes) != 0 {
			text += ", ["
			for _, lane := range item.lanes {
				text += decimal(uint64(lane)) + ","
			}
			text += "]"
		}
		return text + ")"
	case operationCall:
		return item.function.name + "(" + printer.arguments(item.operands) + ")"
	case operationField:
		if item.isArray {
			return printer.address(item)
		}
		if isMemoryPlace(item) {
			return "R.load(" + printer.address(item) + ", " + typeDescriptor(storedTypeOf(item)) + ")"
		}
		text := printer.expression(item.operands[0]) + "." + item.field.name
		if isPlace(item) {
			text = printer.registerPlace(item)
		}
		if item.nodeType.kind == kindStructure {
			return "R.clone(" + text + ")"
		}
		return text
	case operationIndex, operationDereference:
		return "R.load(" + printer.address(item) + ", " + typeDescriptor(storedTypeOf(item)) + ")"
	case operationLane:
		return "R.v_lane('" + item.operands[0].nodeType.name + "', " + printer.expression(item.operands[0]) + ", " + decimal(item.integer) + ")"
	case operationAddressOf:
		return printer.address(item.operands[0])
	case operationPointerAdd:
		return printer.combine(item.nodeType, item.text, printer.expression(item.operands[0]), printer.expression(item.operands[1]))
	case operationMake:
		var text strings.Builder
		text.WriteString("{ ")
		for index, member := range item.nodeType.structure.fields {
			value := printer.expression(item.operands[index])
			if !member.fieldType.isScalar() || member.fieldType.kind <= kindF64 {
				text.WriteString(member.name + ": " + value + ", ")
			} else {
				text.WriteString(member.name + ": R.wrap('" + member.fieldType.name + "', " + value + "), ")
			}
		}
		text.WriteString("}")
		return text.String()
	case operationSliceMake:
		return "R.slice(" + printer.arguments(item.operands) + ")"
	case operationSliceAddress:
		return printer.expression(item.operands[0]) + ".pointer"
	case operationSliceLength:
		return printer.expression(item.operands[0]) + ".length"
	case operationSize:
		return decimal(uint64(item.typeArgument.size))
	case operationNull:
		return "null"
	case operationHost:
		return "R." + item.text + "(" + printer.arguments(item.operands) + ")"
	}
	panic("differential: an expression without a JavaScript printer")
}

func (printer *javascriptPrinter) arguments(operands []*node) string {
	parts := make([]string, len(operands))
	for index, operand := range operands {
		parts[index] = printer.expression(operand)
	}
	return strings.Join(parts, ", ")
}

func javascriptLiteral(item *node) string {
	dataType := item.nodeType
	var text string
	switch dataType.kind {
	case kindF32, kindF64:
		if item.real == 0 && math.Signbit(item.real) {
			return "(-0)"
		}
		text = strconv.FormatFloat(item.real, 'g', -1, 64)
	case kindI32:
		text = strconv.FormatInt(int64(int32(uint32(item.integer))), 10)
	case kindU32:
		text = strconv.FormatUint(item.integer&0xFFFFFFFF, 10)
	case kindI64:
		text = strconv.FormatInt(int64(item.integer), 10) + "n"
	default:
		text = strconv.FormatUint(item.integer, 10) + "n"
	}
	if strings.HasPrefix(text, "-") {
		return "(" + text + ")"
	}
	return text
}
