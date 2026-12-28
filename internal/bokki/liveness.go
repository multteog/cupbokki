package bokki

import "sort"

// scanBodies reads the expressions of every file once, without descending into them: the
// parser stores them in flat arrays. It finds the calls of every function, which decide which
// functions are emitted, the globals every function names, which decide which globals are kept,
// and the globals whose address is taken, which have to live in memory.
func (compilation *compilation) scanBodies() {
	for _, file := range compilation.files {
		file.markHiddenNames()
		tree := file.tree
		loops := outermostLoops(tree)
		for index := range tree.Expressions {
			node := &tree.Expressions[index]
			if global, isGlobal := compilation.globalOf(file, ExpressionIndex(index)); isGlobal {
				if owner := file.functionAt(node.Offset); owner >= 0 {
					user := compilation.functions[owner]
					user.referencedGlobals = append(user.referencedGlobals, global)
				}
			}
			switch {
			case node.Kind == ExpressionCall:
				callee, isKnown := compilation.calleeOf(file, node)
				owner := file.functionAt(node.Offset)
				if isKnown && owner >= 0 {
					caller := compilation.functions[owner]
					caller.callees = append(caller.callees, callee)
					caller.calleeInLoop = append(caller.calleeInLoop, isInsideLoop(loops, node.Offset))
				}
			case node.Kind == ExpressionUnary && node.Operator == TokenAmpersand:
				compilation.markGlobalAddress(file, node.Left)
			}
		}
		if len(compilation.functionTypes) > 0 {
			compilation.scanFunctionValues(file)
		}
	}
}

// outermostLoops gives the text of every while of a file that lies in no other while, in the
// order of the file.
func outermostLoops(tree *Tree) []Span {
	var loops []Span
	for index := range tree.Statements {
		if node := &tree.Statements[index]; node.Kind == StatementWhile {
			loops = append(loops, node.Span)
		}
	}
	sort.Slice(loops, func(left int, right int) bool {
		return loops[left].Offset < loops[right].Offset
	})
	kept := 0
	for _, loop := range loops {
		isNested := kept > 0 && loop.Offset < loops[kept-1].End()
		if !isNested {
			loops[kept] = loop
			kept++
		}
	}
	return loops[:kept]
}

// isInsideLoop tells whether the offset lies in one of the loops outermostLoops gave.
func isInsideLoop(loops []Span, offset uint32) bool {
	position := sort.Search(len(loops), func(candidate int) bool {
		return loops[candidate].End() > offset
	})
	return position < len(loops) && loops[position].Offset <= offset
}

// scanFunctionValues finds the functions a file names as values: a name of a function, or a
// member of an import that is one, which is not the callee of a call. They are noted for the
// function whose body names them, or for the global whose initial value does. A program without
// a function type has no such value, so its files are not read for them.
func (compilation *compilation) scanFunctionValues(file *fileInformation) {
	tree := file.tree
	isCallee := make([]bool, len(tree.Expressions))
	for index := range tree.Expressions {
		if node := &tree.Expressions[index]; node.Kind == ExpressionCall {
			isCallee[node.Left] = true
		}
	}
	var fileGlobals []*globalInformation
	for _, information := range compilation.globals {
		if information.file == file.index {
			fileGlobals = append(fileGlobals, information)
		}
	}
	for index := range tree.Expressions {
		if isCallee[index] {
			continue
		}
		function, isFunction := compilation.functionNamedBy(file, ExpressionIndex(index))
		if !isFunction {
			continue
		}
		if function >= 0 {
			compilation.functions[function].isNamedAsValue = true
		}
		offset := tree.Expressions[index].Offset
		if owner := file.functionAt(offset); owner >= 0 {
			user := compilation.functions[owner]
			user.addressedFunctions = append(user.addressedFunctions, function)
			continue
		}
		position := sort.Search(len(fileGlobals), func(candidate int) bool {
			return tree.Variables[fileGlobals[candidate].variable].End() > offset
		})
		if position < len(fileGlobals) && tree.Variables[fileGlobals[position].variable].Offset <= offset {
			fileGlobals[position].addressedFunctions = append(fileGlobals[position].addressedFunctions, function)
		}
	}
}

// functionNamedBy names the function an expression stands for when it is the name of a
// function or the member of an import that is one, coded like a callee.
func (compilation *compilation) functionNamedBy(file *fileInformation, index ExpressionIndex) (int32, bool) {
	tree := file.tree
	node := &tree.Expressions[index]
	switch node.Kind {
	case ExpressionName:
		if file.namesLocal(index) {
			return 0, false
		}
		found, isDeclared := file.scope[string(node.Name.Text(file.source))]
		if isDeclared && found.kind == symbolFunction {
			return found.index, true
		}
	case ExpressionMember:
		owner := &tree.Expressions[node.Left]
		if owner.Kind != ExpressionName || file.namesLocal(node.Left) {
			return 0, false
		}
		imported, isDeclared := file.scope[string(owner.Name.Text(file.source))]
		if !isDeclared || imported.kind != symbolImport {
			return 0, false
		}
		information := &file.imports[imported.index]
		member := string(node.Name.Text(file.source))
		if information.isHost {
			hostIndex, isPrototype := information.hostFunctions[member]
			return -1 - hostIndex, isPrototype
		}
		if information.target == NoImportTarget {
			return 0, false
		}
		found, isMember := compilation.files[information.target].scope[member]
		if isMember && found.kind == symbolFunction {
			return found.index, true
		}
	}
	return 0, false
}

// functionAt returns the index in compilation.functions of the function whose text contains
// the offset, or -1.
func (file *fileInformation) functionAt(offset uint32) int {
	functions := file.tree.Functions
	position := sort.Search(len(functions), func(candidate int) bool {
		return functions[candidate].End() > offset
	})
	if position < len(functions) && functions[position].Offset <= offset {
		return file.firstFunction + position
	}
	return -1
}

// calleeOf names the function a call expression calls, when it calls one by name.
func (compilation *compilation) calleeOf(file *fileInformation, call *ExpressionNode) (int32, bool) {
	return compilation.functionNamedBy(file, call.Left)
}

// globalOf names the global an expression stands for, when it is the name of a global or the
// member of an import that is one. A name that stands for a parameter or a variable is none.
func (compilation *compilation) globalOf(file *fileInformation, index ExpressionIndex) (int32, bool) {
	node := &file.tree.Expressions[index]
	switch node.Kind {
	case ExpressionName:
		if file.namesLocal(index) {
			return 0, false
		}
		found, isDeclared := file.scope[string(node.Name.Text(file.source))]
		if isDeclared && found.kind == symbolGlobal {
			return found.index, true
		}
	case ExpressionMember:
		owner := &file.tree.Expressions[node.Left]
		if owner.Kind != ExpressionName || file.namesLocal(node.Left) {
			return 0, false
		}
		imported, isDeclared := file.scope[string(owner.Name.Text(file.source))]
		if !isDeclared || imported.kind != symbolImport {
			return 0, false
		}
		information := &file.imports[imported.index]
		if information.isHost || information.target == NoImportTarget {
			return 0, false
		}
		found, isMember := compilation.files[information.target].scope[string(node.Name.Text(file.source))]
		if isMember && found.kind == symbolGlobal {
			return found.index, true
		}
	}
	return 0, false
}

// markGlobalAddress marks the global at the root of the operand of "&".
func (compilation *compilation) markGlobalAddress(file *fileInformation, operand ExpressionIndex) {
	tree := file.tree
	var member Span
	node := &tree.Expressions[operand]
	for node.Kind == ExpressionParenthesized || node.Kind == ExpressionMember {
		if node.Kind == ExpressionMember {
			member = node.Name
		}
		operand = node.Left
		node = &tree.Expressions[operand]
	}
	if node.Kind != ExpressionName || file.namesLocal(operand) {
		return
	}
	found, isDeclared := file.scope[string(node.Name.Text(file.source))]
	if !isDeclared {
		return
	}
	if found.kind == symbolImport && !member.IsEmpty() {
		information := &file.imports[found.index]
		if information.isHost || information.target == NoImportTarget {
			return
		}
		found, isDeclared = compilation.files[information.target].scope[string(member.Text(file.source))]
	}
	if isDeclared && found.kind == symbolGlobal {
		compilation.globals[found.index].isAddressTaken = true
	}
}

// markLive marks what the exports of the entry file can reach. Nothing else is emitted.
// A global is live when a reachable function names it. A function is reachable when a reachable
// function calls it or names it as a value, or when the initial value of a live global names it;
// a function that is named as a value gets a place in the table. The inline stage only moves
// the bodies of reachable functions into other reachable functions, so it never changes which
// globals are live or which functions are in the table.
func (compilation *compilation) markLive() {
	var pending []int32
	isInTable := make([]bool, len(compilation.functions))
	isHostInTable := make([]bool, len(compilation.hostFunctions))
	takeAddresses := func(addressed []int32) {
		for _, function := range addressed {
			if function < 0 {
				isHostInTable[-1-function] = true
				compilation.hostFunctions[-1-function].isLive = true
				continue
			}
			isInTable[function] = true
			if information := compilation.functions[function]; !information.isLive {
				information.isLive = true
				pending = append(pending, function)
			}
		}
	}
	entry := compilation.files[0]
	for index := range entry.tree.Functions {
		information := compilation.functions[entry.firstFunction+index]
		if information.isExported {
			information.isLive = true
			pending = append(pending, int32(entry.firstFunction+index))
		}
	}
	for len(pending) > 0 {
		caller := compilation.functions[pending[len(pending)-1]]
		pending = pending[:len(pending)-1]
		for _, callee := range caller.callees {
			if callee < 0 {
				compilation.hostFunctions[-1-callee].isLive = true
				continue
			}
			information := compilation.functions[callee]
			if !information.isLive {
				information.isLive = true
				pending = append(pending, callee)
			}
		}
		takeAddresses(caller.addressedFunctions)
		for _, global := range caller.referencedGlobals {
			if information := compilation.globals[global]; !information.isLive {
				information.isLive = true
				takeAddresses(information.addressedFunctions)
			}
		}
	}
	for index, information := range compilation.hostFunctions {
		if isHostInTable[index] {
			compilation.tableFunctions = append(compilation.tableFunctions, int32(-1-index))
			information.tableIndex = uint32(len(compilation.tableFunctions))
		}
	}
	for index, information := range compilation.functions {
		if isInTable[index] {
			compilation.tableFunctions = append(compilation.tableFunctions, int32(index))
			information.tableIndex = uint32(len(compilation.tableFunctions))
		}
	}
	compilation.isTableNumbered = true
	compilation.numberLiveFunctions()
	compilation.markRecursive()
}

// numberLiveFunctions gives the host functions and then the functions that are emitted their
// WebAssembly numbers, in the order of their declarations. The inline stage calls it again
// after it has taken functions out.
func (compilation *compilation) numberLiveFunctions() {
	nextIndex := uint32(0)
	for _, information := range compilation.hostFunctions {
		if information.isLive {
			information.wasmIndex = nextIndex
			nextIndex++
		}
	}
	for _, information := range compilation.functions {
		if information.isLive {
			information.wasmIndex = nextIndex
			nextIndex++
		}
	}
}

// markRecursive sets isRecursive for every function that lies on a cycle of calls.
// It is Tarjan's algorithm for strongly connected components, without recursion.
func (compilation *compilation) markRecursive() {
	const unvisited = -1
	count := len(compilation.functions)
	order := make([]int32, count)
	lowest := make([]int32, count)
	onStack := make([]bool, count)
	for index := range order {
		order[index] = unvisited
	}
	type visit struct {
		function int32
		next     int
	}
	var component []int32
	var path []visit
	counter := int32(0)
	for root := range compilation.functions {
		if order[root] != unvisited {
			continue
		}
		path = append(path[:0], visit{function: int32(root)})
		for len(path) > 0 {
			current := &path[len(path)-1]
			function := current.function
			if current.next == 0 {
				order[function] = counter
				lowest[function] = counter
				counter++
				component = append(component, function)
				onStack[function] = true
			}
			callees := compilation.functions[function].callees
			descended := false
			for current.next < len(callees) {
				callee := callees[current.next]
				current.next++
				if callee < 0 {
					continue
				}
				if callee == function {
					compilation.functions[function].isRecursive = true
				}
				if order[callee] == unvisited {
					path = append(path, visit{function: callee})
					descended = true
					break
				}
				if onStack[callee] && order[callee] < lowest[function] {
					lowest[function] = order[callee]
				}
			}
			if descended {
				continue
			}
			path = path[:len(path)-1]
			if len(path) > 0 {
				parent := path[len(path)-1].function
				if lowest[function] < lowest[parent] {
					lowest[parent] = lowest[function]
				}
			}
			if lowest[function] != order[function] {
				continue
			}
			size := 0
			for {
				member := component[len(component)-1-size]
				size++
				if member == function {
					break
				}
			}
			for position := len(component) - size; position < len(component); position++ {
				member := component[position]
				onStack[member] = false
				if size > 1 {
					compilation.functions[member].isRecursive = true
				}
			}
			component = component[:len(component)-size]
		}
	}
}
