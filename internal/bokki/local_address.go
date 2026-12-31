package bokki

import "maps"

// A local variable lives in the stack frame of its function, and the frame is given back when
// the function returns. A pointer or a slice into it that the function returns leads to memory
// the next call writes over, so returning one is an error wherever the returned expression
// shows it by itself:
//
//	return &local;   return &local.field;   return &localArray[index];
//	return localArray;   return slice(localArray, count);
//
// also inside parentheses and cast. After type checking, checkFrameAliases additionally
// follows pointer arithmetic and unambiguous local copies.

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
	position := generator.localByName[generator.text(name)]
	generator.reportFrameAddress(position, valueIndex)
}

func (generator *generator) reportFrameAddress(position int32, valueIndex ExpressionIndex) {
	name := generator.locals[position].name
	role := "local variable"
	if int(position) < len(generator.function.parameters) {
		role = "parameter"
	}
	generator.report(CodeLocalAddressReturned, "the function '"+generator.function.name+"' returns the address of its "+role+" '"+generator.text(name)+"', whose memory is given back when the function returns", "let the caller pass a pointer to the memory, or keep the data in a global or in memory of the heap", generator.tree.Expressions[valueIndex].Span)
}

// The generator may emit statements speculatively. Follow aliases once in the
// source tree after the final frame layout is known, before any inlining.
// The name table still contains the parameters. Replay lexical declarations
// using their original local numbers, which survive after a block closes.
type frameScan struct {
	*generator
	next            int32
	remainingCopies int
	// A known value points into the frame of the declaration on the right.
	// An absent entry means unknown, including a caller-owned address.
	origins map[int32]int32
}

func (g *generator) checkFrameAliases() {
	scan := frameScan{generator: g, next: int32(len(g.function.parameters)), remainingCopies: 65536}
	scan.statement(g.tree.Functions[g.function.declaration].Body)
}

// A large set of known aliases followed by many branches must not cause
// quadratic work. After the copy budget, start branches with unknown inputs.
func (s *frameScan) fork(input map[int32]int32) map[int32]int32 {
	if len(input) == 0 || len(input) > s.remainingCopies {
		return nil
	}
	s.remainingCopies -= len(input)
	return maps.Clone(input)
}

func (s *frameScan) local(index ExpressionIndex) (int32, bool) {
	_, n := s.withoutParentheses(index)
	if n.Kind != ExpressionName {
		return 0, false
	}
	id, ok := s.localByName[string(n.Name.Text(s.source))]
	return id, ok
}

// origin is only queried for expressions expected to carry an address.
// Loading a pointer through memory, including through a field or element,
// does not mean the loaded pointer has the lifetime of its container.
func (s *frameScan) origin(index ExpressionIndex) (int32, bool) {
	if index == 0 {
		return 0, false
	}
	index, n := s.withoutParentheses(index)
	switch n.Kind {
	case ExpressionCast:
		if s.tree.Types[n.Type].Kind == TypePointer {
			return s.origin(n.Left)
		}
	case ExpressionBinary:
		if n.Operator == TokenPlus || n.Operator == TokenMinus {
			return s.origin(n.Left)
		}
	case ExpressionCall:
		callee := &s.tree.Expressions[n.Left]
		args := s.tree.ExpressionList(n.Arguments)
		if callee.Kind == ExpressionName && s.text(callee.Name) == "slice" && len(args) == 2 {
			return s.origin(args[0])
		}
	case ExpressionUnary:
		if n.Operator == TokenAmpersand {
			if _, name, ok := s.localStorage(n.Left); ok {
				id, found := s.localByName[s.text(name)]
				return id, found
			}
			_, target := s.withoutParentheses(n.Left)
			if target.Kind == ExpressionIndexed || target.Kind == ExpressionMember ||
				(target.Kind == ExpressionUnary && target.Operator == TokenStar) {
				return s.origin(target.Left)
			}
		}
	case ExpressionName:
		if id, ok := s.local(index); ok {
			if s.locals[id].variableType.isArray() {
				return id, true
			}
			source, known := s.origins[id]
			return source, known
		}
	case ExpressionMember:
		if t, name, ok := s.localStorage(index); ok && t.isArray() {
			id, found := s.localByName[s.text(name)]
			return id, found
		}
		if s.text(n.Name) == "address" {
			if id, ok := s.local(n.Left); ok && s.locals[id].variableType.isSlice() {
				return s.origin(n.Left)
			}
		}
	}
	return 0, false
}

func (s *frameScan) assign(id int32, value ExpressionIndex) {
	v := &s.locals[id]
	// An address-taken pointer can change through an indirect write or call.
	if v.inFrame || !(v.variableType.isPointer() || v.variableType.isSlice()) {
		return
	}
	if from, ok := s.origin(value); ok {
		if s.origins == nil {
			s.origins = make(map[int32]int32)
		}
		s.origins[id] = from
	} else {
		delete(s.origins, id)
	}
}

// statement returns whether control can leave this statement normally.
func (s *frameScan) statement(index StatementIndex) bool {
	if index == 0 {
		return true
	}
	n := &s.tree.Statements[index]
	switch n.Kind {
	case StatementVariable:
		v := &s.tree.Variables[n.Variable]
		s.assign(s.next, v.Value)
		s.localByName[s.text(v.Name)] = s.next
		s.next++
	case StatementAssignment:
		// A pointer increment keeps its origin. A direct assignment replaces it.
		if n.Operator == TokenAssign {
			if id, ok := s.local(n.Target); ok {
				s.assign(id, n.Value)
			} else if _, t := s.withoutParentheses(n.Target); t.Kind == ExpressionMember && s.text(t.Name) == "address" {
				if id, ok := s.local(t.Left); ok && s.locals[id].variableType.isSlice() {
					s.assign(id, n.Value)
				}
			}
		}
	case StatementReturn:
		if from, ok := s.origin(n.Value); ok {
			s.reportFrameAddress(from, n.Value)
		}
		return false
	case StatementBreak, StatementContinue:
		return false
	case StatementBlock:
		first, falls := s.next, true
		for _, child := range s.tree.StatementList(n.Children) {
			falls = s.statement(child) && falls
		}
		for i := first; i < s.next; i++ {
			delete(s.localByName, string(s.locals[i].name.Text(s.source)))
			delete(s.origins, i)
		}
		return falls
	case StatementIf:
		before := s.origins
		s.origins = s.fork(before)
		thenFalls := s.statement(n.Body)
		then := s.origins
		s.origins = before
		elseFalls := s.statement(n.Else)
		if !elseFalls {
			s.origins = then
		} else if thenFalls {
			// Retain a fact only when both reachable paths agree.
			for id, from := range then {
				if other, ok := s.origins[id]; !ok || other != from {
					delete(then, id)
				}
			}
			s.origins = then
		}
		return thenFalls || elseFalls
	case StatementWhile:
		// A back edge or break could bring a different assignment. Still
		// check aliases established within each iteration.
		s.origins = nil
		s.statement(n.Body)
		s.statement(n.Else)
		s.origins = nil
	case StatementSwitch:
		before := s.origins
		for _, arm := range s.tree.StatementList(n.Children) {
			s.origins = s.fork(before)
			s.statement(s.tree.Statements[arm].Body)
		}
		s.origins = nil
	}
	return true
}
