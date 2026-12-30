package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// generateCall generates a call of a function, of a host function or of a built-in function.
func (generator *generator) generateCall(node *ExpressionNode) value {
	arguments := generator.tree.ExpressionList(node.Arguments)
	callee := &generator.tree.Expressions[node.Left]
	if generator.constantOnly {
		generator.report(CodeNotConstant, "a constant expression cannot call a function", "only literals, constants, size and cast are allowed", node.Span)
		return value{}
	}
	switch callee.Kind {
	case ExpressionName:
		return generator.generateNamedCall(callee, arguments, node)
	case ExpressionMember:
		return generator.generateMemberCall(callee, arguments, node)
	}
	return generator.generateValueCall(node.Left, arguments, node)
}

// generateValueCall generates the call of a callee that names no function: it has to be a
// value of a function type.
func (generator *generator) generateValueCall(calleeIndex ExpressionIndex, arguments []ExpressionIndex, node *ExpressionNode) value {
	if callee, start, isFunctionValue := generator.calleeOperand(calleeIndex); isFunctionValue {
		return generator.callValue(callee, start, arguments, node)
	}
	generator.report(CodeNotCallable, "only a function and a value of a function type can be called", "", generator.tree.Expressions[calleeIndex].Span)
	return generator.abandonArguments(arguments)
}

func (generator *generator) generateNamedCall(callee *ExpressionNode, arguments []ExpressionIndex, node *ExpressionNode) value {
	compilation := generator.compilation
	name := callee.Name.Text(generator.source)
	if variable, isLocal := generator.lookupLocal(name); isLocal {
		if variable.variableType.isFunction() {
			return generator.generateValueCall(node.Left, arguments, node)
		}
		if variable.variableType.isValid() {
			generator.report(CodeNotCallable, "the variable '"+string(name)+"' cannot be called: its type is "+compilation.typeName(variable.variableType)+", not a function type", "", callee.Span)
		}
		return generator.abandonArguments(arguments)
	}
	switch string(name) {
	case "slice":
		return generator.generateSlice(arguments, node)
	case "unreachable":
		if !generator.checkArgumentCount(len(arguments), 0, "unreachable", node) {
			return generator.abandonArguments(arguments)
		}
		generator.body.Op(wasm.OpUnreachable)
		return value{valueType: plainType(kindVoid)}
	case "sizeof":
		generator.report(CodeAbsentConstruct, "'sizeof' does not exist", "write size(type)", callee.Span)
		return value{}
	}
	symbol, isDeclared := generator.file.scope[string(name)]
	switch {
	case isDeclared && symbol.kind == symbolFunction:
		return generator.callDeclaredFunction(symbol.index, compilation.functions[symbol.index].name, arguments, node)
	case isDeclared && symbol.kind == symbolStructure:
		generator.report(CodeNotCallable, "the structure '"+string(name)+"' cannot be called", "make a value with "+string(name)+".make(…)", callee.Span)
	case isDeclared && symbol.kind == symbolGlobal && compilation.globals[symbol.index].variableType.isFunction():
		return generator.generateValueCall(node.Left, arguments, node)
	case isDeclared:
		generator.report(CodeNotCallable, "'"+string(name)+"' is not a function", "", callee.Span)
	case kindByName(name) != kindInvalid:
		generator.report(CodeAbsentConstruct, "a conversion is not written as a call of the type", "write cast("+string(name)+", value)", callee.Span)
	case isReservedName(name):
		generator.report(CodeNotCallable, "'"+string(name)+"' cannot be called like this", reservedNameHelp(string(name)), callee.Span)
	default:
		generator.report(CodeUndefinedName, "the function '"+string(name)+"' is not defined", "", callee.Span)
	}
	return generator.abandonArguments(arguments)
}

func (generator *generator) generateMemberCall(callee *ExpressionNode, arguments []ExpressionIndex, node *ExpressionNode) value {
	compilation := generator.compilation
	owner := &generator.tree.Expressions[callee.Left]
	member := generator.text(callee.Name)
	if owner.Kind == ExpressionMember && member == "make" {
		outer := &generator.tree.Expressions[owner.Left]
		if outer.Kind == ExpressionName {
			symbol, isDeclared := generator.file.scope[generator.text(outer.Name)]
			_, isLocal := generator.lookupLocal(outer.Name.Text(generator.source))
			if isDeclared && !isLocal && symbol.kind == symbolImport && !generator.file.imports[symbol.index].isHost {
				found, isVisible := generator.moduleMember(&generator.file.imports[symbol.index], owner.Name)
				if !isVisible {
					return generator.abandonArguments(arguments)
				}
				if found.kind == symbolStructure {
					return generator.generateMake(found.index, arguments, node)
				}
			}
		}
	}
	if owner.Kind == ExpressionMember && member != "make" {
		outer := &generator.tree.Expressions[owner.Left]
		if outer.Kind == ExpressionName {
			symbol, isDeclared := generator.file.scope[generator.text(outer.Name)]
			_, isLocal := generator.lookupLocal(outer.Name.Text(generator.source))
			if isDeclared && !isLocal && symbol.kind == symbolImport && !generator.file.imports[symbol.index].isHost {
				imported := &generator.file.imports[symbol.index]
				isStructure := false
				if imported.target != NoImportTarget {
					found, isKnown := compilation.files[imported.target].scope[generator.text(owner.Name)]
					isStructure = isKnown && found.kind == symbolStructure
				}
				if isStructure {
					generator.report(CodeUnknownBuiltin, "a structure has the built-in function make only, not '"+member+"'", "", callee.Name)
					return generator.abandonArguments(arguments)
				}
			}
		}
	}
	if owner.Kind == ExpressionName {
		name := owner.Name.Text(generator.source)
		_, isLocal := generator.lookupLocal(name)
		symbol, isDeclared := generator.file.scope[string(name)]
		kind := kindByName(name)
		switch {
		case isLocal:
		case string(name) == "memory":
			return generator.generateBuiltin(kindMemory, callee.Name, node)
		case kind != kindInvalid && kind != kindVoid:
			return generator.generateBuiltin(kind, callee.Name, node)
		case isDeclared && symbol.kind == symbolStructure:
			if member != "make" {
				generator.report(CodeUnknownBuiltin, "a structure has the built-in function make only, not '"+member+"'", "", callee.Name)
				return generator.abandonArguments(arguments)
			}
			return generator.generateMake(symbol.index, arguments, node)
		case isDeclared && symbol.kind == symbolImport:
			imported := &generator.file.imports[symbol.index]
			if imported.isHost {
				hostIndex, isPrototype := imported.hostFunctions[member]
				if !isPrototype {
					generator.report(CodeUnknownMember, "the host import '"+imported.name+"' has no function '"+member+"'", "", callee.Name)
					return generator.abandonArguments(arguments)
				}
				information := compilation.hostFunctions[hostIndex]
				return generator.callFunction(&information.signature, information.wasmIndex, imported.name+"."+member, arguments, node)
			}
			found, isVisible := generator.moduleMember(imported, callee.Name)
			if !isVisible {
				return generator.abandonArguments(arguments)
			}
			if found.kind == symbolGlobal && compilation.globals[found.index].variableType.isFunction() {
				return generator.generateValueCall(node.Left, arguments, node)
			}
			if found.kind != symbolFunction {
				generator.report(CodeNotCallable, "'"+imported.name+"."+member+"' is not a function", "", callee.Span)
				return generator.abandonArguments(arguments)
			}
			return generator.callDeclaredFunction(found.index, imported.name+"."+member, arguments, node)
		}
	}
	if called, start, isFunctionValue := generator.calleeOperand(node.Left); isFunctionValue {
		return generator.callValue(called, start, arguments, node)
	}
	generator.report(CodeNotCallable, "only a function and a value of a function type can be called", "methods do not exist; a field can be called when its type is a function type", callee.Span)
	return generator.abandonArguments(arguments)
}

func (generator *generator) callFunction(signature *signature, wasmIndex uint32, name string, arguments []ExpressionIndex, node *ExpressionNode) value {
	if !generator.checkArgumentCount(len(arguments), len(signature.parameters), name, node) {
		return generator.abandonArguments(arguments)
	}
	for position, argument := range arguments {
		wanted := signature.parameters[position].parameterType
		result := generator.generateValue(argument, wanted)
		span := generator.tree.Expressions[argument].Span
		generator.expectArgument(result.valueType, wanted, span, name, position)
	}
	generator.body.OpIndex(wasm.OpCall, wasmIndex)
	return value{valueType: signature.result}
}

// generateMake generates Structure.make(fields…): the fields in order are the value.
func (generator *generator) generateMake(structureIndex int32, arguments []ExpressionIndex, node *ExpressionNode) value {
	compilation := generator.compilation
	information := compilation.structure(structureIndex)
	if !information.isValue {
		generator.report(CodeTypeMisuse, "the structure '"+information.name+"' has an array field, so it is not a value and has no make", "declare a variable of the type and set its fields", node.Span)
		return generator.abandonArguments(arguments)
	}
	if !generator.checkArgumentCount(len(arguments), len(information.fields), information.name+".make", node) {
		return generator.abandonArguments(arguments)
	}
	isValid := true
	for position, argument := range arguments {
		field := &information.fields[position]
		wanted := field.fieldType.valueTypeOf()
		span := generator.tree.Expressions[argument].Span
		result := generator.generateExpression(argument, generator.storedExpectation(argument, field.fieldType))
		isSmallConstant := field.fieldType.isSmallInteger() && result.isConstant && !result.isFolded && result.valueType == wanted
		if isSmallConstant {
			isValid = generator.storeSmallConstant(field.fieldType.kind, &result, span) && isValid
		}
		generator.materialize(&result)
		isValid = generator.expectType(result.valueType, wanted, span, "the field '"+field.name+"' of '"+information.name+".make'") && isValid
		if field.fieldType.isSmallInteger() && !isSmallConstant {
			generator.normalizeSmall(field.fieldType.kind)
		}
	}
	if !isValid {
		return value{}
	}
	return value{valueType: Type{kind: kindStructure, structure: structureIndex}}
}

// generateSlice generates slice(pointer, length).
func (generator *generator) generateSlice(arguments []ExpressionIndex, node *ExpressionNode) value {
	if !generator.checkArgumentCount(len(arguments), 2, "slice", node) {
		return generator.abandonArguments(arguments)
	}
	pointer := generator.generateValue(arguments[0], Type{})
	isValid := pointer.valueType.isValid()
	if isValid && !pointer.valueType.isPointer() {
		span := generator.tree.Expressions[arguments[0]].Span
		generator.report(CodeTypeMismatch, "argument 1 of 'slice' has type "+generator.compilation.typeName(pointer.valueType)+", expected a pointer", "", span)
		isValid = false
	}
	isValid = generator.generateCountArgument(arguments[1], "argument 2 of 'slice'") && isValid
	if !isValid {
		return value{}
	}
	return value{valueType: pointer.valueType.pointee().sliceOf()}
}

// Format the argument number and the callee name only on a mismatch.
func (generator *generator) expectArgument(found, wanted Type, span Span, name string, position int) bool {
	if found == wanted {
		return found.isValid()
	}
	return generator.expectType(found, wanted, span, "argument "+unsignedText(uint64(position+1))+" of '"+name+"'")
}
