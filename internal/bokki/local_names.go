package bokki

// A parameter or a local variable may have the name of a function, a global, a constant or an
// import of its file, and hides it while it is visible. The scan of the bodies (liveness.go)
// reads the expressions without their scopes, so it has to know which names stand for such a
// variable: markHiddenNames finds them with the rules of the generator. A parameter is visible
// in the whole body; a variable from the end of its declaration to the end of its block.
//
// Only a function that declares such a variable is walked. A function that does not, which is
// nearly every function, costs nothing.

// localNameScan walks the body of one function.
type localNameScan struct {
	file *fileInformation
	tree *Tree
	// visible lists the names of the file that a parameter or a variable hides at this point.
	visible []Span
}

// Reject impossible matches before hashing every local name. All names
// sharing a bit still go through the ordinary exact scope lookup.
func nameBit(name []byte) uint64 {
	if len(name) == 0 {
		return 1
	}
	return 1 << ((uint(name[0])*17 + uint(len(name))) & 63)
}

func (file *fileInformation) declaresType(name []byte) bool {
	if (file.nameBits[symbolStructure]|file.nameBits[symbolFunctionType]|file.nameBits[symbolEnum])&nameBit(name) == 0 {
		return false
	}
	return file.scope[string(name)].kind.isTypeName()
}

// markHiddenNames fills file.isLocalName for the functions that hide a name of the file.
func (file *fileInformation) markHiddenNames() {
	tree := file.tree
	var hides []bool
	note := func(name Span) {
		text := name.Text(file.source)
		if file.nameBits[0]&nameBit(text) == 0 {
			return
		}
		if _, exists := file.scope[string(text)]; !exists {
			return
		}
		owner := file.functionAt(name.Offset)
		if owner < 0 {
			return
		}
		if hides == nil {
			hides = make([]bool, len(tree.Functions))
		}
		hides[owner-file.firstFunction] = true
	}
	for index := range tree.Parameters {
		note(tree.Parameters[index].Name)
	}
	for index := range tree.Variables {
		if !tree.Variables[index].IsGlobal {
			note(tree.Variables[index].Name)
		}
	}
	if hides == nil {
		return
	}
	file.isLocalName = make([]bool, len(tree.Expressions))
	scan := localNameScan{file: file, tree: tree}
	for index := range tree.Functions {
		if !hides[index] {
			continue
		}
		function := &tree.Functions[index]
		scan.visible = scan.visible[:0]
		for _, parameter := range tree.ParameterList(function.Parameters) {
			scan.declare(parameter.Name)
		}
		scan.block(function.Body)
	}
}

// namesLocal tells whether the expression is a name that stands for a parameter or a variable
// although the file declares the name too.
func (file *fileInformation) namesLocal(index ExpressionIndex) bool {
	return file.isLocalName != nil && file.isLocalName[index]
}

func (scan *localNameScan) declare(name Span) {
	if _, exists := scan.file.scope[string(name.Text(scan.file.source))]; exists {
		scan.visible = append(scan.visible, name)
	}
}

func (scan *localNameScan) isHidden(name Span) bool {
	source := scan.file.source
	text := name.Text(source)
	for _, hidden := range scan.visible {
		if string(hidden.Text(source)) == string(text) {
			return true
		}
	}
	return false
}

func (scan *localNameScan) block(index StatementIndex) {
	node := &scan.tree.Statements[index]
	if node.Kind != StatementBlock {
		return
	}
	mark := len(scan.visible)
	for _, child := range scan.tree.StatementList(node.Children) {
		scan.statement(child)
	}
	scan.visible = scan.visible[:mark]
}

func (scan *localNameScan) statement(index StatementIndex) {
	node := &scan.tree.Statements[index]
	switch node.Kind {
	case StatementVariable:
		variable := &scan.tree.Variables[node.Variable]
		scan.expression(variable.Value)
		if variable.HasList {
			for _, element := range scan.tree.ExpressionList(variable.List) {
				scan.expression(element)
			}
		}
		scan.declare(variable.Name)
	case StatementAssignment:
		scan.expression(node.Target)
		scan.expression(node.Value)
	case StatementCall, StatementReturn:
		scan.expression(node.Value)
	case StatementIf:
		scan.expression(node.Value)
		scan.block(node.Body)
		if node.Else != 0 {
			scan.statement(node.Else)
		}
	case StatementWhile:
		scan.expression(node.Value)
		scan.block(node.Body)
		if node.Else != 0 {
			scan.statement(node.Else)
		}
	case StatementSwitch:
		scan.expression(node.Value)
		for _, arm := range scan.tree.StatementList(node.Children) {
			scan.statement(arm)
		}
	case StatementBlock:
		scan.block(index)
	}
}

func (scan *localNameScan) expression(index ExpressionIndex) {
	if index == 0 {
		return
	}
	node := &scan.tree.Expressions[index]
	switch node.Kind {
	case ExpressionName:
		if scan.isHidden(node.Name) {
			scan.file.isLocalName[index] = true
		}
	case ExpressionParenthesized, ExpressionUnary, ExpressionMember, ExpressionCast:
		scan.expression(node.Left)
	case ExpressionBinary, ExpressionIndexed:
		scan.expression(node.Left)
		scan.expression(node.Right)
	case ExpressionCall:
		scan.expression(node.Left)
		for _, argument := range scan.tree.ExpressionList(node.Arguments) {
			scan.expression(argument)
		}
	}
}
