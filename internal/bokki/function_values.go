package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Function values.
//
// A function type is declared with a name: "function i32 Comparator(i32 left, i32 right);".
// A value of it stands for a function with exactly these parameter types and this result type.
// The name of a function is such a value wherever a function type is expected; null is the value
// that stands for no function. A value is called like a function: comparator(a, b).
//
// In the module a value is the number of an element of the one table, which holds the functions
// whose address a live function or a live global takes, from element 1 on. Element 0 stays empty,
// so calling null traps. A call is call_indirect with the WebAssembly type of the function type,
// which the engine compares with the type of the function found: calling a value that a cast
// gave a wrong type traps too.

// functionTableName is the name the table is exported under.
const functionTableName = "table"

// sameSignature tells whether a function has exactly the parameter types and the result type
// of a function type.
func sameSignature(function *signature, wanted *signature) bool {
	if function.result != wanted.result || len(function.parameters) != len(wanted.parameters) {
		return false
	}
	for position := range wanted.parameters {
		if function.parameters[position].parameterType != wanted.parameters[position].parameterType {
			return false
		}
	}
	return true
}

// signatureText writes a signature the way a function type declares it, without the names.
func (compilation *compilation) signatureText(shape *signature) string {
	text := compilation.typeName(shape.result) + "("
	for position, parameter := range shape.parameters {
		if position > 0 {
			text += ", "
		}
		text += compilation.typeName(parameter.parameterType)
	}
	return text + ")"
}

// functionValue gives the value that stands for a function where the type expected is a
// function type. tableIndex is 0 for a function that no live code names as a value, which is
// only ever seen by code that is not emitted.
func (generator *generator) functionValue(shape *signature, tableIndex uint32, name string, expected Type, span Span) value {
	compilation := generator.compilation
	if !expected.isFunction() {
		generator.report(CodeNotAValue, "the function '"+name+"' is not a value here: no function type is expected", "call it with "+name+"(…), or use it where a function type is expected: declare one with function …; and write for example cast(Type, "+name+")", span)
		return value{}
	}
	wanted := compilation.functionTypes[expected.structure]
	for position := range shape.parameters {
		if !shape.parameters[position].parameterType.isValid() {
			return value{}
		}
	}
	if !sameSignature(shape, &wanted.signature) {
		if shape.result.isValid() {
			generator.report(CodeFunctionSignature, "the function '"+name+"' is "+compilation.signatureText(shape)+", but the function type '"+wanted.name+"' is "+compilation.signatureText(&wanted.signature), "a function value needs exactly the parameter types and the result type of its function type", span)
		}
		return value{}
	}
	if !compilation.isTableNumbered {
		generator.report(CodeNotConstant, "the value of the function '"+name+"' is not known in a constant or in the length of an array", "", span)
		return value{}
	}
	isEmitted := generator.function != nil && generator.function.isLive && generator.inline == nil
	if isEmitted && tableIndex == 0 {
		generator.report(CodeInternalInline, "internal error: the function '"+name+"' is used as a value but has no place in the table", "", span)
		return value{}
	}
	return foldedValue(expected, uint64(tableIndex))
}

// ───────────────────────────── calls through a value ─────────────────────────────

// calleeOperand evaluates the callee of a call that names no function and tells where its code
// starts. The last result is false, and nothing is written or reported, when the callee is not
// a value of a function type.
func (generator *generator) calleeOperand(index ExpressionIndex) (operand, int, bool) {
	length := generator.body.Length()
	foundCount := len(generator.found)
	callee := generator.generateOperand(index, Type{})
	if len(generator.found) == foundCount && callee.operandType().isFunction() {
		return callee, length, true
	}
	if callee.isPlace {
		generator.releasePlace(callee.place)
	}
	generator.truncate(length)
	generator.found = generator.found[:foundCount]
	return operand{}, length, false
}

// callValue generates the call of a value of a function type: the callee, whose code starts at
// calleeStart, then the arguments in order, then call_indirect. The callee is evaluated first.
// Where neither it nor the arguments can change anything, its value is read after the
// arguments, where the instruction wants it; otherwise it waits in a local.
func (generator *generator) callValue(callee operand, calleeStart int, arguments []ExpressionIndex, node *ExpressionNode) value {
	compilation := generator.compilation
	functionType := callee.operandType()
	information := compilation.functionTypes[functionType.structure]
	shape := &information.signature
	name := information.name
	if !generator.checkArgumentCount(len(arguments), len(shape.parameters), "a function of type "+name, node) {
		if callee.isPlace {
			generator.releasePlace(callee.place)
		}
		return generator.abandonArguments(arguments)
	}
	argumentStart := generator.body.Length()
	for position, argument := range arguments {
		wanted := shape.parameters[position].parameterType
		result := generator.generateValue(argument, wanted)
		span := generator.tree.Expressions[argument].Span
		generator.expectType(result.valueType, wanted, span, "argument "+unsignedText(uint64(position+1))+" of a function of type "+name)
	}
	isConstant := !callee.isPlace && callee.value.isConstant
	isLocal := callee.isPlace && callee.place.kind == placeLocal
	read := func() {
		if callee.isPlace {
			generator.loadPlace(callee.place, node.Span)
		}
	}
	switch {
	case isConstant:
		generator.materialize(&callee.value)
	case len(arguments) == 0 || isLocal:
		read()
	case !compilation.options.Unoptimized && generator.changesNothing(calleeStart):
		generator.moveToFront(calleeStart, argumentStart)
		read()
	default:
		middle := generator.body.Length()
		read()
		// The value waits in front of the arguments, so it needs a local that their code,
		// which is written already, does not use: a new one.
		temporary := generator.newLocal(wasm.I32, "")
		generator.body.OpIndex(wasm.OpLocalSet, temporary)
		generator.moveToFront(argumentStart, middle)
		generator.body.OpIndex(wasm.OpLocalGet, temporary)
		generator.releaseTemporary(temporary, wasm.I32)
	}
	generator.usesFunctionTypes = true
	generator.body.OpIndexPair(wasm.OpCallIndirect, uint32(functionType.structure), 0)
	return value{valueType: shape.result}
}

// changesNothing tells whether the code written since start leaves the memory and the globals
// as they are: it calls nothing and stores nothing. A place that is read after such code holds
// what it held before it.
func (generator *generator) changesNothing(start int) bool {
	code := generator.body.Bytes()
	for offset := start; offset < len(code); {
		decoded, next, isWellFormed := wasm.Decode(code, offset)
		if !isWellFormed {
			return false
		}
		opcode := decoded.Opcode
		isStore := opcode >= wasm.OpI32Store && opcode <= wasm.OpI64Store32
		isLoad := opcode >= wasm.OpI32Load && opcode <= wasm.OpI64Load32U
		switch {
		case isStore || opcode == wasm.OpCall || opcode == wasm.OpCallIndirect || opcode == wasm.OpGlobalSet:
			return false
		case isLoad || isPureInstruction(opcode) || opcode == wasm.OpLocalSet || opcode == wasm.OpLocalTee || opcode == wasm.OpDrop:
		default:
			return false
		}
		offset = next
	}
	return true
}

// ───────────────────────────── the module ─────────────────────────────

// retypeIndirectCalls gives every call_indirect of a body the number its function type has in
// the type section. The generator writes the number of the function type instead, because the
// type section is only put together when all functions exist.
func (compilation *compilation) retypeIndirectCalls(code []byte, typeIndexOf func(shape *signature) uint32) []byte {
	var rewritten wasm.Body
	rewritten.Grow(len(code))
	copied := 0
	for offset := 0; offset < len(code); {
		decoded, next, isWellFormed := wasm.Decode(code, offset)
		if !isWellFormed {
			return code
		}
		if decoded.Opcode == wasm.OpCallIndirect {
			rewritten.Raw(code[copied:offset])
			typeIndex := typeIndexOf(&compilation.functionTypes[decoded.Index].signature)
			rewritten.OpIndexPair(wasm.OpCallIndirect, typeIndex, decoded.SecondIndex)
			copied = next
		}
		offset = next
	}
	rewritten.Raw(code[copied:])
	return rewritten.Bytes()
}

// addFunctionTable gives the module its table: one element for every function whose address
// is taken, after the empty element 0. The host reaches the functions through the export.
// A module that calls values but takes no address has the empty element alone.
func (compilation *compilation) addFunctionTable(module *wasm.Module, callsValues bool) {
	count := uint32(len(compilation.tableFunctions))
	if count == 0 && !callsValues {
		return
	}
	limits := wasm.Limits{Minimum: count + 1, Maximum: count + 1, HasMaximum: true}
	module.Tables = []wasm.Table{{Type: wasm.TableType{Element: wasm.FunctionReference, Limits: limits}, Identifier: functionTableName}}
	if count == 0 {
		return
	}
	indices := make([]uint32, count)
	for position, function := range compilation.tableFunctions {
		if function < 0 {
			indices[position] = compilation.hostFunctions[-1-function].wasmIndex
		} else {
			indices[position] = compilation.functions[function].wasmIndex
		}
	}
	var offset wasm.Body
	offset.OpI32(wasm.OpI32Const, 1)
	module.Elements = []wasm.Element{{Mode: wasm.SegmentActive, Offset: offset.Bytes(), Type: wasm.FunctionReference, FunctionIndices: indices}}
}
