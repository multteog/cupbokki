package bokki

// A local variable lives in the stack frame of its function, and the frame is given back when
// the function returns. A pointer or a slice into it that the function returns leads to memory
// the next call writes over, so returning one is an error wherever the returned expression
// shows it by itself:
//
//	return &local;   return &local.field;   return &localArray[index];
//	return localArray;   return slice(localArray, count);
//
// also inside parentheses and cast. Nothing follows a pointer: "return &pointer[index];" and
// "return &pointer.field;" lead to memory the function does not own, and are allowed.

// localStorage tells whether an expression names a local variable or a parameter of the
// function, or a field or an element that lies inside one, and gives the type of that piece
// and the name of the variable.
func (generator *generator) localStorage(index ExpressionIndex) (Type, Span, bool) {
	node := &generator.tree.Expressions[index]
	switch node.Kind {
	case ExpressionParenthesized:
		return generator.localStorage(node.Left)
	case ExpressionName:
		variable, isLocal := generator.lookupLocal(node.Name.Text(generator.source))
		if isLocal && variable.variableType.isValid() {
			return variable.variableType, node.Name, true
		}
	case ExpressionMember:
		whole, name, isLocal := generator.localStorage(node.Left)
		if isLocal && whole.isStructure() {
			field := generator.compilation.structure(whole.structure).field(generator.text(node.Name))
			if field != nil && field.fieldType.isValid() {
				return field.fieldType, name, true
			}
		}
	case ExpressionIndexed:
		whole, name, isLocal := generator.localStorage(node.Left)
		if isLocal && whole.isArray() {
			return whole.element(), name, true
		}
	}
	return Type{}, Span{}, false
}

// addressedLocal names the local variable into whose memory the value of an expression leads.
func (generator *generator) addressedLocal(index ExpressionIndex) (Span, bool) {
	node := &generator.tree.Expressions[index]
	switch node.Kind {
	case ExpressionParenthesized, ExpressionCast:
		return generator.addressedLocal(node.Left)
	case ExpressionUnary:
		if node.Operator == TokenAmpersand {
			_, name, isLocal := generator.localStorage(node.Left)
			return name, isLocal
		}
	case ExpressionCall:
		callee := &generator.tree.Expressions[node.Left]
		arguments := generator.tree.ExpressionList(node.Arguments)
		if callee.Kind == ExpressionName && generator.text(callee.Name) == "slice" && len(arguments) == 2 {
			return generator.addressedLocal(arguments[0])
		}
	case ExpressionName, ExpressionMember, ExpressionIndexed:
		piece, name, isLocal := generator.localStorage(index)
		return name, isLocal && piece.isArray()
	}
	return Span{}, false
}

// checkReturnedAddress reports a return of a pointer or a slice that leads into a local
// variable of the function.
func (generator *generator) checkReturnedAddress(valueIndex ExpressionIndex) {
	result := generator.function.result
	if !result.isPointer() && !result.isSlice() {
		return
	}
	name, isLocal := generator.addressedLocal(valueIndex)
	if !isLocal {
		return
	}
	role := "local variable"
	position := generator.localByName[generator.text(name)]
	if int(position) < len(generator.function.parameters) {
		role = "parameter"
	}
	generator.report(CodeLocalAddressReturned, "the function '"+generator.function.name+"' returns the address of its "+role+" '"+generator.text(name)+"', whose memory is given back when the function returns", "let the caller pass a pointer to the memory, or keep the data in a global or in memory of the heap", generator.tree.Expressions[valueIndex].Span)
}
