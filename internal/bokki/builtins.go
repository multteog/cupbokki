package bokki

import "github.com/multteog/cupbokki/internal/wasm"

const mostBuiltinParameters = 3

// builtin is one row of the table of the built-in functions written type.name(…) (rule 5):
// the instruction it stands for and the kinds of its arguments and of its result.
// Two rows may share a name space and a name when the instruction accepts different argument
// types; the first row whose parameters match the arguments is taken.
//
// The vector built-ins have a table of their own: see vector_builtin_table.go.
type builtin struct {
	namespace      typeKind
	name           string
	opcode         wasm.Opcode
	parameterCount int
	parameters     [mostBuiltinParameters]typeKind
	result         typeKind
}

// builtinTable is read only.
var builtinTable = [...]builtin{
	{kindI32, "clz", wasm.OpI32Clz, 1, [3]typeKind{kindI32}, kindI32},
	{kindI32, "ctz", wasm.OpI32Ctz, 1, [3]typeKind{kindI32}, kindI32},
	{kindI32, "popcnt", wasm.OpI32Popcnt, 1, [3]typeKind{kindI32}, kindI32},
	{kindI32, "rotl", wasm.OpI32Rotl, 2, [3]typeKind{kindI32, kindI32}, kindI32},
	{kindI32, "rotr", wasm.OpI32Rotr, 2, [3]typeKind{kindI32, kindI32}, kindI32},
	{kindU32, "clz", wasm.OpI32Clz, 1, [3]typeKind{kindU32}, kindU32},
	{kindU32, "ctz", wasm.OpI32Ctz, 1, [3]typeKind{kindU32}, kindU32},
	{kindU32, "popcnt", wasm.OpI32Popcnt, 1, [3]typeKind{kindU32}, kindU32},
	{kindU32, "rotl", wasm.OpI32Rotl, 2, [3]typeKind{kindU32, kindU32}, kindU32},
	{kindU32, "rotr", wasm.OpI32Rotr, 2, [3]typeKind{kindU32, kindU32}, kindU32},
	{kindI64, "clz", wasm.OpI64Clz, 1, [3]typeKind{kindI64}, kindI64},
	{kindI64, "ctz", wasm.OpI64Ctz, 1, [3]typeKind{kindI64}, kindI64},
	{kindI64, "popcnt", wasm.OpI64Popcnt, 1, [3]typeKind{kindI64}, kindI64},
	{kindI64, "rotl", wasm.OpI64Rotl, 2, [3]typeKind{kindI64, kindI64}, kindI64},
	{kindI64, "rotr", wasm.OpI64Rotr, 2, [3]typeKind{kindI64, kindI64}, kindI64},
	{kindU64, "clz", wasm.OpI64Clz, 1, [3]typeKind{kindU64}, kindU64},
	{kindU64, "ctz", wasm.OpI64Ctz, 1, [3]typeKind{kindU64}, kindU64},
	{kindU64, "popcnt", wasm.OpI64Popcnt, 1, [3]typeKind{kindU64}, kindU64},
	{kindU64, "rotl", wasm.OpI64Rotl, 2, [3]typeKind{kindU64, kindU64}, kindU64},
	{kindU64, "rotr", wasm.OpI64Rotr, 2, [3]typeKind{kindU64, kindU64}, kindU64},

	{kindF32, "abs", wasm.OpF32Abs, 1, [3]typeKind{kindF32}, kindF32},
	{kindF32, "neg", wasm.OpF32Neg, 1, [3]typeKind{kindF32}, kindF32},
	{kindF32, "sqrt", wasm.OpF32Sqrt, 1, [3]typeKind{kindF32}, kindF32},
	{kindF32, "ceil", wasm.OpF32Ceil, 1, [3]typeKind{kindF32}, kindF32},
	{kindF32, "floor", wasm.OpF32Floor, 1, [3]typeKind{kindF32}, kindF32},
	{kindF32, "trunc", wasm.OpF32Trunc, 1, [3]typeKind{kindF32}, kindF32},
	{kindF32, "nearest", wasm.OpF32Nearest, 1, [3]typeKind{kindF32}, kindF32},
	{kindF32, "min", wasm.OpF32Min, 2, [3]typeKind{kindF32, kindF32}, kindF32},
	{kindF32, "max", wasm.OpF32Max, 2, [3]typeKind{kindF32, kindF32}, kindF32},
	{kindF32, "copysign", wasm.OpF32Copysign, 2, [3]typeKind{kindF32, kindF32}, kindF32},
	{kindF64, "abs", wasm.OpF64Abs, 1, [3]typeKind{kindF64}, kindF64},
	{kindF64, "neg", wasm.OpF64Neg, 1, [3]typeKind{kindF64}, kindF64},
	{kindF64, "sqrt", wasm.OpF64Sqrt, 1, [3]typeKind{kindF64}, kindF64},
	{kindF64, "ceil", wasm.OpF64Ceil, 1, [3]typeKind{kindF64}, kindF64},
	{kindF64, "floor", wasm.OpF64Floor, 1, [3]typeKind{kindF64}, kindF64},
	{kindF64, "trunc", wasm.OpF64Trunc, 1, [3]typeKind{kindF64}, kindF64},
	{kindF64, "nearest", wasm.OpF64Nearest, 1, [3]typeKind{kindF64}, kindF64},
	{kindF64, "min", wasm.OpF64Min, 2, [3]typeKind{kindF64, kindF64}, kindF64},
	{kindF64, "max", wasm.OpF64Max, 2, [3]typeKind{kindF64, kindF64}, kindF64},
	{kindF64, "copysign", wasm.OpF64Copysign, 2, [3]typeKind{kindF64, kindF64}, kindF64},

	{kindF32, "reinterpret", wasm.OpF32ReinterpretI32, 1, [3]typeKind{kindU32}, kindF32},
	{kindF32, "reinterpret", wasm.OpF32ReinterpretI32, 1, [3]typeKind{kindI32}, kindF32},
	{kindU32, "reinterpret", wasm.OpI32ReinterpretF32, 1, [3]typeKind{kindF32}, kindU32},
	{kindI32, "reinterpret", wasm.OpI32ReinterpretF32, 1, [3]typeKind{kindF32}, kindI32},
	{kindF64, "reinterpret", wasm.OpF64ReinterpretI64, 1, [3]typeKind{kindU64}, kindF64},
	{kindF64, "reinterpret", wasm.OpF64ReinterpretI64, 1, [3]typeKind{kindI64}, kindF64},
	{kindU64, "reinterpret", wasm.OpI64ReinterpretF64, 1, [3]typeKind{kindF64}, kindU64},
	{kindI64, "reinterpret", wasm.OpI64ReinterpretF64, 1, [3]typeKind{kindF64}, kindI64},

	{kindMemory, "size", wasm.OpMemorySize, 0, [3]typeKind{}, kindU32},
	{kindMemory, "grow", wasm.OpMemoryGrow, 1, [3]typeKind{kindU32}, kindI32},
}

// generateBuiltin generates type.name(arguments).
func (generator *generator) generateBuiltin(namespace typeKind, name Span, node *ExpressionNode) value {
	compilation := generator.compilation
	arguments := generator.tree.ExpressionList(node.Arguments)
	member := generator.text(name)
	spelling := kindTable[namespace].name + "." + member
	if namespace >= kindV128 && namespace <= kindF64x2 {
		return generator.generateVectorBuiltin(namespace, name, node)
	}
	if namespace == kindMemory {
		switch member {
		case "copy":
			return generator.generateMemoryCopy(arguments, node)
		case "fill":
			return generator.generateMemoryFill(arguments, node)
		case "heap":
			if !generator.checkArgumentCount(len(arguments), 0, spelling, node) {
				return generator.abandonArguments(arguments)
			}
			return foldedValue(plainType(kindU8).pointerTo(), uint64(compilation.heapStart))
		}
	}
	switch {
	case member == "select" && namespace >= kindI32 && namespace <= kindF64:
		return generator.generateSelect(namespace, arguments, node)
	case member == "min" && isIntegerKind(namespace):
		return generator.generateIntegerExtreme(namespace, true, arguments, node)
	case member == "max" && isIntegerKind(namespace):
		return generator.generateIntegerExtreme(namespace, false, arguments, node)
	case member == "abs" && (namespace == kindI32 || namespace == kindI64):
		return generator.generateIntegerAbsolute(namespace, arguments, node)
	}
	first := -1
	for position := range builtinTable {
		row := &builtinTable[position]
		if row.namespace == namespace && row.name == member {
			first = position
			break
		}
	}
	if first < 0 {
		help := unknownBuiltinHelp(namespace, member)
		generator.report(CodeUnknownBuiltin, "there is no built-in function '"+spelling+"'", help, name)
		return generator.abandonArguments(arguments)
	}
	row := &builtinTable[first]
	if !generator.checkArgumentCount(len(arguments), row.parameterCount, spelling, node) {
		return generator.abandonArguments(arguments)
	}
	// The literals among the arguments take the types of the first row that accepts them:
	// f32.reinterpret(-1) is the row of i32, f32.reinterpret(4294967295) the row of u32.
	var found [mostBuiltinParameters]Type
	isValid := true
	start := generator.body.Length()
	foundBefore := len(generator.found)
	blockDepth := generator.blockDepth
	expected := first
	isLastAttempt := false
	for {
		isValid = true
		for position, argument := range arguments {
			result := generator.generateValue(argument, plainType(builtinTable[expected].parameters[position]))
			found[position] = result.valueType
			isValid = isValid && result.valueType.isValid()
		}
		if isLastAttempt || len(generator.found) == foundBefore || !generator.areLiteralsOnly(arguments) {
			break
		}
		next := expected + 1
		for next < len(builtinTable) && (builtinTable[next].namespace != namespace || builtinTable[next].name != member) {
			next++
		}
		if next == len(builtinTable) {
			// No row accepts the arguments: the errors of the first row are the ones reported.
			isLastAttempt = true
			if expected == first {
				break
			}
			next = first
		}
		generator.truncate(start)
		generator.found = generator.found[:foundBefore]
		generator.blockDepth = blockDepth
		expected = next
	}
	if !isValid {
		return value{}
	}
	for candidate := first; candidate < len(builtinTable); candidate++ {
		row = &builtinTable[candidate]
		if row.namespace != namespace || row.name != member {
			continue
		}
		matches := true
		for position := 0; position < row.parameterCount; position++ {
			matches = matches && found[position] == plainType(row.parameters[position])
		}
		if !matches {
			continue
		}
		if row.opcode == wasm.OpMemorySize || row.opcode == wasm.OpMemoryGrow {
			generator.body.OpIndex(row.opcode, 0)
		} else {
			generator.body.Op(row.opcode)
		}
		return value{valueType: plainType(row.result)}
	}
	row = &builtinTable[first]
	for position := 0; position < row.parameterCount; position++ {
		wanted := plainType(row.parameters[position])
		if found[position] != wanted {
			span := generator.tree.Expressions[arguments[position]].Span
			generator.expectType(found[position], wanted, span, "argument "+unsignedText(uint64(position+1))+" of '"+spelling+"'")
			break
		}
	}
	return value{}
}

// areLiteralsOnly tells whether every argument is built from literals alone: only then does
// the row of a built-in function decide the types of the arguments.
func (generator *generator) areLiteralsOnly(arguments []ExpressionIndex) bool {
	for _, argument := range arguments {
		if isLiteral, _ := generator.isLiteralOnly(argument); !isLiteral {
			return false
		}
	}
	return true
}

// unknownBuiltinHelp says where a function that is no built-in function is found instead.
func unknownBuiltinHelp(namespace typeKind, member string) string {
	name := kindTable[namespace].name
	isReal := namespace == kindF32 || namespace == kindF64
	switch member {
	case "make":
		return "make exists for structures and vectors"
	case "sin", "cos", "tan", "asin", "acos", "atan", "atan2", "exp", "exp2", "expm1", "log", "log2", "log10", "log1p", "pow", "powi",
		"fmod", "remainder", "cbrt", "sinh", "cosh", "tanh", "asinh", "acosh", "atanh", "hypot":
		if namespace == kindF64 {
			return "the built-in functions are single instructions; " + member + " is in the standard module: import math64 \"math64.bokki\"; and write math64." + member + "(…)"
		}
		return "the built-in functions are single instructions; " + member + " is in the standard module: import math \"math.bokki\"; and write math." + member + "(…)"
	case "abs":
		if isIntegerKind(namespace) {
			return "an unsigned integer is never negative; abs exists for i32 and i64"
		}
	case "round":
		if isReal {
			return "write " + name + ".nearest(x), which rounds halves to even, or " + name + ".floor(x + 0.5)"
		}
	case "clamp":
		if isReal || isIntegerKind(namespace) {
			return "write " + name + ".max(low, " + name + ".min(x, high))"
		}
	case "fabs":
		return "write " + name + ".abs(x)"
	}
	switch {
	case isIntegerKind(namespace):
		if kindTable[namespace].isSigned {
			return "the built-in functions of " + name + " are clz ctz popcnt rotl rotr abs min max select and reinterpret"
		}
		return "the built-in functions of " + name + " are clz ctz popcnt rotl rotr min max select and reinterpret"
	case isReal:
		return "the built-in functions of " + name + " are abs neg sqrt ceil floor trunc nearest min max copysign select and reinterpret"
	}
	return ""
}

func (generator *generator) checkArgumentCount(found int, wanted int, callee string, node *ExpressionNode) bool {
	if found == wanted {
		return true
	}
	generator.report(CodeArgumentCount, "'"+callee+"' takes "+countText(wanted, "argument")+", but "+unsignedText(uint64(found))+" were given", "", node.Span)
	return false
}

func countText(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return unsignedText(uint64(count)) + " " + noun + "s"
}

// abandonArguments checks the arguments of a call that cannot be generated, for their own errors.
func (generator *generator) abandonArguments(arguments []ExpressionIndex) value {
	for _, argument := range arguments {
		generator.generateExpression(argument, Type{})
	}
	return value{}
}

func (generator *generator) generatePointerArgument(argument ExpressionIndex, role string) bool {
	result := generator.generateValue(argument, Type{})
	if !result.valueType.isValid() {
		return false
	}
	if result.valueType.isPointer() {
		if generator.compilation.options.Safe {
			generator.checkNonNull()
		}
		return true
	}
	span := generator.tree.Expressions[argument].Span
	generator.report(CodeTypeMismatch, role+" has type "+generator.compilation.typeName(result.valueType)+", expected a pointer", "", span)
	return false
}

func (generator *generator) generateCountArgument(argument ExpressionIndex, role string) bool {
	wanted := plainType(kindU32)
	result := generator.generateValue(argument, wanted)
	return generator.expectType(result.valueType, wanted, generator.tree.Expressions[argument].Span, role)
}

func (generator *generator) generateMemoryCopy(arguments []ExpressionIndex, node *ExpressionNode) value {
	if !generator.checkArgumentCount(len(arguments), 3, "memory.copy", node) {
		return generator.abandonArguments(arguments)
	}
	isValid := generator.generatePointerArgument(arguments[0], "argument 1 of 'memory.copy'")
	isValid = generator.generatePointerArgument(arguments[1], "argument 2 of 'memory.copy'") && isValid
	isValid = generator.generateCountArgument(arguments[2], "argument 3 of 'memory.copy'") && isValid
	if !isValid {
		return value{}
	}
	generator.body.OpIndexPair(wasm.OpMemoryCopy, 0, 0)
	return value{valueType: plainType(kindVoid)}
}

func (generator *generator) generateMemoryFill(arguments []ExpressionIndex, node *ExpressionNode) value {
	if !generator.checkArgumentCount(len(arguments), 3, "memory.fill", node) {
		return generator.abandonArguments(arguments)
	}
	isValid := generator.generatePointerArgument(arguments[0], "argument 1 of 'memory.fill'")
	isValid = generator.generateCountArgument(arguments[1], "argument 2 of 'memory.fill'") && isValid
	isValid = generator.generateCountArgument(arguments[2], "argument 3 of 'memory.fill'") && isValid
	if !isValid {
		return value{}
	}
	generator.body.OpIndex(wasm.OpMemoryFill, 0)
	return value{valueType: plainType(kindVoid)}
}
