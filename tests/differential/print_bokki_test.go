package differential

import (
	"math"
	"strconv"
	"strings"
)

// bokkiPrinter prints one module of a program as bokki script.
type bokkiPrinter struct {
	module int
	text   strings.Builder
}

// runtimeSource is the module every generated module imports as "runtime": the checksum all
// observed values are folded into and the helpers that hide the bits of a NaN, which
// WebAssembly leaves to the engine.
const runtimeSource = `export u64 checksum = 0;

export void mix(u64 value) {
    checksum = (checksum ^ value) * 1099511628211 + 0x9E3779B97F4A7C15;
}

export u32 bits32(f32 value) {
    if (value != value) {
        return 0x7FC00000;
    }
    return u32.reinterpret(value);
}

export u64 bits64(f64 value) {
    if (value != value) {
        return 0x7FF8000000000000;
    }
    return u64.reinterpret(value);
}

export f32 clean32(f32 value) {
    if (value != value) {
        return 1.0;
    }
    return value;
}

export f64 clean64(f64 value) {
    if (value != value) {
        return 1.0;
    }
    return value;
}
`

const hostImport = "import host \"env\" {\n    void log(i32 tag, i64 value);\n    i32 tick(i32 tag);\n}\n"

// printBokki returns the files of a program by file name. The entry file is main.bokki.
func printBokki(program *program) map[string]string {
	files := map[string]string{"runtime.bokki": runtimeSource}
	for module := 0; module < program.moduleCount; module++ {
		printer := &bokkiPrinter{module: module}
		printer.printModule(program)
		files[moduleName(module)+".bokki"] = printer.text.String()
	}
	return files
}

func (printer *bokkiPrinter) printModule(program *program) {
	text := &printer.text
	text.WriteString("import runtime \"runtime.bokki\";\n")
	for other := 1; other < program.moduleCount; other++ {
		if other != printer.module {
			text.WriteString("import " + moduleName(other) + " \"" + moduleName(other) + ".bokki\";\n")
		}
	}
	text.WriteString(hostImport)
	exportWord := ""
	if printer.module != 0 {
		exportWord = "export "
	}
	for _, item := range program.structures {
		if item.module != printer.module {
			continue
		}
		text.WriteString(exportWord + "struct " + item.name + " {\n")
		for _, member := range item.fields {
			text.WriteString("    " + printer.declaredType(member.fieldType, member.arrayLength) + " " + member.name + ";\n")
		}
		text.WriteString("}\n")
	}
	for _, constant := range program.constants {
		if constant.module != printer.module {
			continue
		}
		if constant.text != "" {
			text.WriteString(exportWord + "const u8[] " + constant.name + " = " + quoteText(constant.text) + ";\n")
			continue
		}
		text.WriteString(exportWord + "const " + printer.typeText(constant.variableType) + " " + constant.name + " = " + printer.expression(constant.initial, true) + ";\n")
	}
	for _, global := range program.globals {
		if global.module != printer.module {
			continue
		}
		text.WriteString(exportWord + printer.declaredType(global.variableType, global.arrayLength) + " " + global.name)
		if global.initial != nil {
			text.WriteString(" = " + printer.expression(global.initial, true))
		}
		if global.list != nil {
			text.WriteString(" = { ")
			for index, item := range global.list {
				if index != 0 {
					text.WriteString(", ")
				}
				text.WriteString(printer.expression(item, true))
			}
			text.WriteString(" }")
		}
		text.WriteString(";\n")
	}
	for _, item := range program.functions {
		if item.module != printer.module || item.isFixed {
			continue
		}
		printer.printFunction(item)
	}
	if printer.module != 0 {
		return
	}
	for _, global := range program.globals {
		if !global.inMemory {
			continue
		}
		reference := printer.qualified(global.module, global.name)
		if global.arrayLength == 0 {
			reference = "&" + reference
		}
		text.WriteString("export u32 address_" + global.name + "() {\n    return cast(u32, " + reference + ");\n}\n")
	}
	text.WriteString("export u64 checksumNow() {\n    return runtime.checksum;\n}\n")
}

func (printer *bokkiPrinter) printFunction(item *function) {
	text := &printer.text
	if item.isExported || printer.module != 0 {
		text.WriteString("export ")
	}
	if item.result == nil {
		text.WriteString("void")
	} else {
		text.WriteString(printer.typeText(item.result))
	}
	text.WriteString(" " + item.name + "(")
	for index, parameter := range item.parameters {
		if index != 0 {
			text.WriteString(", ")
		}
		text.WriteString(printer.typeText(parameter.variableType) + " " + parameter.name)
	}
	text.WriteString(") {\n")
	printer.printBlock(item.body, 1)
	text.WriteString("}\n")
}

func (printer *bokkiPrinter) printBlock(statements []*statement, depth int) {
	for _, item := range statements {
		printer.printStatement(item, depth)
	}
}

func (printer *bokkiPrinter) printStatement(item *statement, depth int) {
	text := &printer.text
	indent := strings.Repeat("    ", depth)
	text.WriteString(indent)
	switch item.kind {
	case statementDeclare:
		text.WriteString(printer.declaredType(item.variable.variableType, item.variable.arrayLength) + " " + item.variable.name)
		if item.value != nil {
			text.WriteString(" = " + printer.expression(item.value, true))
		}
		text.WriteString(";\n")
	case statementAssign:
		text.WriteString(printer.expression(item.target, false) + " " + item.operator + " " + printer.expression(item.value, true) + ";\n")
	case statementCall:
		text.WriteString(printer.expression(item.value, false) + ";\n")
	case statementIf:
		text.WriteString("if (" + printer.expression(item.condition, false) + ") {\n")
		printer.printBlock(item.body, depth+1)
		text.WriteString(indent + "}")
		isChain := item.hasElse && len(item.otherwise) == 1 && item.otherwise[0].kind == statementIf
		switch {
		case isChain:
			// "else if" continues on the same line; the nested statement prints its own indent.
			text.WriteString(" else ")
			nested := &bokkiPrinter{module: printer.module}
			nested.printStatement(item.otherwise[0], depth)
			text.WriteString(strings.TrimPrefix(nested.text.String(), indent))
		case item.hasElse:
			text.WriteString(" else {\n")
			printer.printBlock(item.otherwise, depth+1)
			text.WriteString(indent + "}\n")
		default:
			text.WriteString("\n")
		}
	case statementWhile:
		text.WriteString("while (" + printer.expression(item.condition, false) + ") {\n")
		printer.printBlock(item.body, depth+1)
		text.WriteString(indent + "}\n")
	case statementBreak:
		text.WriteString("break;\n")
	case statementContinue:
		text.WriteString("continue;\n")
	case statementReturn:
		if item.value == nil {
			text.WriteString("return;\n")
		} else {
			text.WriteString("return " + printer.expression(item.value, true) + ";\n")
		}
	case statementBlock:
		text.WriteString("{\n")
		printer.printBlock(item.body, depth+1)
		text.WriteString(indent + "}\n")
	case statementUnreachable:
		text.WriteString("unreachable();\n")
	case statementCopy:
		text.WriteString("memory.copy(" + printer.expression(item.operands[0], false) + ", " + printer.expression(item.operands[1], false) + ", " + printer.expression(item.operands[2], true) + ");\n")
	case statementFill:
		text.WriteString("memory.fill(" + printer.expression(item.operands[0], false) + ", " + printer.expression(item.operands[1], true) + ", " + printer.expression(item.operands[2], true) + ");\n")
	}
}

func (printer *bokkiPrinter) qualified(module int, name string) string {
	if module == printer.module {
		return name
	}
	return moduleName(module) + "." + name
}

func (printer *bokkiPrinter) typeText(dataType *dataType) string {
	switch dataType.kind {
	case kindPointer:
		return printer.typeText(dataType.element) + "*"
	case kindSlice:
		return printer.typeText(dataType.element) + "[]"
	case kindStructure:
		return printer.qualified(dataType.structure.module, dataType.name)
	}
	return dataType.name
}

func (printer *bokkiPrinter) declaredType(dataType *dataType, arrayLength uint32) string {
	if arrayLength == 0 {
		return printer.typeText(dataType)
	}
	return printer.typeText(dataType) + "[" + decimal(uint64(arrayLength)) + "]"
}

// isLiteralOnly reports whether the compiler types the expression as a whole from its
// context: a literal, or arithmetic and bit operators on such expressions.
func isLiteralOnly(item *node) bool {
	switch item.operation {
	case operationLiteral:
		return true
	case operationUnary:
		return item.text != "!" && isLiteralOnly(item.operands[0])
	case operationBinary:
		return isLiteralOnly(item.operands[0]) && isLiteralOnly(item.operands[1])
	}
	return false
}

// hasDefaultType reports whether a literal-only expression has its own type when nothing
// gives it one: i32, or f64 when every literal in it is written with a point.
func hasDefaultType(item *node) bool {
	return item.nodeType.kind == kindI32 || (item.nodeType.kind == kindF64 && !hasWholeSpelling(item))
}

// hasWholeSpelling reports whether a real literal in the expression is written as an integer.
func hasWholeSpelling(item *node) bool {
	if item.operation == operationLiteral {
		return item.nodeType.isReal() && item.integer == 1
	}
	for _, operand := range item.operands {
		if hasWholeSpelling(operand) {
			return true
		}
	}
	return false
}

// expression prints an expression. hasExpectedType says that the place the expression stands
// in gives a literal the type of the expression; elsewhere a literal-only expression of
// another type than the default is wrapped into a cast, which gives it its type.
func (printer *bokkiPrinter) expression(item *node, hasExpectedType bool) string {
	if isLiteralOnly(item) {
		plain := printer.plain(item)
		if hasExpectedType || hasDefaultType(item) {
			return plain
		}
		return "cast(" + printer.typeText(item.nodeType) + ", " + plain + ")"
	}
	return printer.plain(item)
}

func (printer *bokkiPrinter) plain(item *node) string {
	switch item.operation {
	case operationLiteral:
		return literalText(item)
	case operationVariable:
		if !item.variable.isGlobal {
			return item.variable.name
		}
		return printer.qualified(item.variable.module, item.variable.name)
	case operationUnary:
		return item.text + "(" + printer.expression(item.operands[0], isLiteralOnly(item)) + ")"
	case operationBinary:
		left, right := item.operands[0], item.operands[1]
		if isLiteralOnly(item) {
			return "(" + printer.wrapped(left, true) + " " + item.text + " " + printer.wrapped(right, true) + ")"
		}
		return "(" + printer.wrapped(left, !isLiteralOnly(right)) + " " + item.text + " " + printer.wrapped(right, !isLiteralOnly(left)) + ")"
	case operationCompare:
		left, right := item.operands[0], item.operands[1]
		if isLiteralOnly(left) && isLiteralOnly(right) {
			return "(cast(" + printer.typeText(left.nodeType) + ", " + printer.plain(left) + ") " + item.text + " " + printer.wrapped(right, true) + ")"
		}
		return "(" + printer.wrapped(left, !isLiteralOnly(right)) + " " + item.text + " " + printer.wrapped(right, !isLiteralOnly(left)) + ")"
	case operationLogical:
		return "(" + printer.wrapped(item.operands[0], false) + " " + item.text + " " + printer.wrapped(item.operands[1], false) + ")"
	case operationCast:
		operand := item.operands[0]
		if isLiteralOnly(operand) {
			// A cast gives a literal inside it the type of the cast; the inner cast says
			// which type the literal has before the conversion.
			return "cast(" + printer.typeText(item.nodeType) + ", cast(" + printer.typeText(operand.nodeType) + ", " + printer.plain(operand) + "))"
		}
		return "cast(" + printer.typeText(item.nodeType) + ", " + printer.plain(operand) + ")"
	case operationBuiltin:
		// A built-in function with several signatures does not give a literal its type.
		parts := make([]string, len(item.operands))
		for index, operand := range item.operands {
			parts[index] = printer.plain(operand)
			if isLiteralOnly(operand) {
				parts[index] = "cast(" + printer.typeText(operand.nodeType) + ", " + parts[index] + ")"
			}
		}
		return printer.typeText(item.typeArgument) + "." + item.text + "(" + strings.Join(parts, ", ") + ")"
	case operationVectorBuiltin:
		parts := make([]string, len(item.operands))
		for index, operand := range item.operands {
			parts[index] = printer.plain(operand)
			if isLiteralOnly(operand) {
				parts[index] = "cast(" + printer.typeText(operand.nodeType) + ", " + parts[index] + ")"
			}
		}
		for _, lane := range item.lanes {
			parts = append(parts, decimal(uint64(lane)))
		}
		return item.typeArgument.name + "." + item.text + "(" + strings.Join(parts, ", ") + ")"
	case operationCall:
		return printer.qualified(item.function.module, item.function.name) + "(" + printer.arguments(item.operands, true) + ")"
	case operationField:
		return printer.wrapped(item.operands[0], false) + "." + item.field.name
	case operationIndex:
		return printer.wrapped(item.operands[0], false) + "[" + printer.expression(item.operands[1], false) + "]"
	case operationLane:
		return printer.wrapped(item.operands[0], false) + "[" + decimal(item.integer) + "]"
	case operationDereference:
		return "*(" + printer.expression(item.operands[0], false) + ")"
	case operationAddressOf:
		return "&" + printer.wrapped(item.operands[0], false)
	case operationPointerAdd:
		return "(" + printer.wrapped(item.operands[0], false) + " " + item.text + " " + printer.wrapped(item.operands[1], false) + ")"
	case operationMake:
		return printer.typeText(item.nodeType) + ".make(" + printer.arguments(item.operands, true) + ")"
	case operationSliceMake:
		return "slice(" + printer.expression(item.operands[0], false) + ", " + printer.expression(item.operands[1], true) + ")"
	case operationSliceAddress:
		return printer.wrapped(item.operands[0], false) + ".address"
	case operationSliceLength:
		return printer.wrapped(item.operands[0], false) + ".length"
	case operationSize:
		return "size(" + printer.typeText(item.typeArgument) + ")"
	case operationNull:
		return "null"
	case operationHost:
		return "host." + item.text + "(" + printer.arguments(item.operands, true) + ")"
	}
	panic("differential: an expression without a printer")
}

// wrapped prints an operand. A negative literal is put into parentheses so that its sign
// never meets an operator.
func (printer *bokkiPrinter) wrapped(item *node, hasExpectedType bool) string {
	text := printer.expression(item, hasExpectedType)
	if strings.HasPrefix(text, "-") || strings.HasPrefix(text, "&") || strings.HasPrefix(text, "*") || strings.HasPrefix(text, "~") || strings.HasPrefix(text, "!") {
		return "(" + text + ")"
	}
	return text
}

func (printer *bokkiPrinter) arguments(operands []*node, hasExpectedType bool) string {
	parts := make([]string, len(operands))
	for index, operand := range operands {
		parts[index] = printer.expression(operand, hasExpectedType)
	}
	return strings.Join(parts, ", ")
}

func literalText(item *node) string {
	dataType := item.nodeType
	if item.text != "" {
		return item.text
	}
	switch dataType.kind {
	case kindF32:
		return realText(item.real, 32, item.integer == 1)
	case kindF64:
		return realText(item.real, 64, item.integer == 1)
	}
	if dataType.isSigned() {
		value := int64(item.integer)
		if dataType.kind == kindI32 {
			value = int64(int32(uint32(item.integer)))
		}
		return strconv.FormatInt(value, 10)
	}
	value := item.integer
	if dataType.kind == kindU32 {
		value &= 0xFFFFFFFF
	}
	if value%3 == 1 && value > 9 {
		return "0x" + strings.ToUpper(strconv.FormatUint(value, 16))
	}
	return strconv.FormatUint(value, 10)
}

// realText writes a real literal. bokki wants a point in every real literal; isWhole asks for
// the integer spelling of a whole number, which bokki also accepts where a real is expected.
func realText(value float64, bits int, isWhole bool) string {
	if isWhole && value == math.Trunc(value) && math.Abs(value) < 1e9 && !(value == 0 && math.Signbit(value)) {
		return strconv.FormatInt(int64(value), 10)
	}
	magnitude := math.Abs(value)
	if magnitude == 0 || (magnitude >= 1e-5 && magnitude < 1e15) {
		text := strconv.FormatFloat(value, 'f', -1, bits)
		if !strings.Contains(text, ".") {
			text += ".0"
		}
		return text
	}
	text := strconv.FormatFloat(value, 'e', -1, bits)
	mantissa, exponent, _ := strings.Cut(text, "e")
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	return mantissa + "e" + exponent
}

func quoteText(text string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for index := 0; index < len(text); index++ {
		character := text[index]
		switch {
		case character == '"' || character == '\\':
			quoted.WriteByte('\\')
			quoted.WriteByte(character)
		case character == '\n':
			quoted.WriteString("\\n")
		case character < 0x20 || character >= 0x7F:
			quoted.WriteString("\\x" + strings.ToUpper(strconv.FormatUint(uint64(character)>>4, 16)) + strings.ToUpper(strconv.FormatUint(uint64(character)&15, 16)))
		default:
			quoted.WriteByte(character)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}
