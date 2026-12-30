package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Automatic inlining.
//
// Stage ④, decideInlining, is sequential. A function is inlined at every call of it when
//
//   - it does not call itself, directly or through other functions,
//   - it contains no while,
//   - it needs no stack frame,
//   - its body, as stage ③ generated it without any inlining, costs at most Options.InlineLimit
//     bytes (finishBody counts an instruction carrying sixteen bytes of data as a short one),
//   - it meets the duplication budget or is estimated to save space (chooseSmallerOutput),
//   - its body with everything inlined into it is estimated at no more than
//     inlineGrowthFactor times the limit,
//   - and the calls inlined into it are nested at most inlineDepthLimit deep.
//
// Outside shrink mode, a function that fails only the size test is still inlined at calls that
// stand inside a while, where the call costs time in every pass (inlinePlan.isInlinedInLoops).
// It stays in the module for its other calls.
//
// A function marked "inline" is inlined at every call whatever its size, and may contain a
// while: a body in place of a call keeps its own loops. It has to be free of recursion and of a
// stack frame, which generateFunction reports (checkInlineMarker), and its estimate is bounded
// by markedInlineBudget instead.
//
// Every input of the decision is a fact of the source or a size from stage ③, so the decision
// does not depend on the order in which functions were generated or on the number of workers.
// A call inside an inlined body is inlined by the same rule, so chains of small helpers collapse;
// the last two conditions stop such a chain before it multiplies the code or nests without end.
//
// The stage then finds the functions that are still called or exported, numbers them anew and
// names the functions whose code changes: those that call an inlined function or a function
// whose number moved. Stage ⑤ generates exactly those again, in parallel.
//
// In stage ⑤ a call of an inlined function becomes its body (expandCall): the arguments are
// evaluated in order, each exactly once, into locals of the caller that stand for the
// parameters; the body is generated in place with the file and the names of the callee; a
// return at the very end leaves its value on the stack, and only a body that returns earlier is
// wrapped in a block that those returns branch out of.

// inlineGrowthFactor bounds the estimated size of a body with everything inlined into it,
// as a multiple of the inline limit.
const inlineGrowthFactor = 16

// inlineDepthLimit bounds how deep inlined bodies are nested inside one inlined body.
const inlineDepthLimit = 32

// markedInlineBudget bounds the estimated size, in bytes, of the body of a function marked
// "inline" with everything inlined into it. A marked function beyond it stays a call.
const markedInlineBudget = 16384

// wideImmediateCost is what an instruction with sixteen bytes of data, v128.const and
// i8x16.shuffle, counts for the inline limit: it is one instruction, and as fast as any other.
const wideImmediateCost = 2

// checkInlineMarker reports a function marked "inline" whose body can never stand in place of
// a call.
func (generator *generator) checkInlineMarker(file *fileInformation) {
	information := generator.function
	name := file.tree.Functions[information.declaration].Name
	switch {
	case len(generator.found) != 0:
	case information.isRecursive:
		generator.report(CodeInlineImpossible, "the function '"+information.name+"' is marked inline, but it calls itself, directly or through other functions", "remove 'inline', or write the repetition with while", name)
	case generator.hasFrame:
		generator.report(CodeInlineImpossible, "the function '"+information.name+"' is marked inline, but it needs stack memory: it declares an array or a structure with an array, or takes the address of a variable", "remove 'inline', or let the caller pass a pointer to the memory", name)
	}
}

// inlinePlan is what stage ④ decides about one function.
type inlinePlan struct {
	isInlined bool
	// isInlinedInLoops is set for a function that is inlined only at the calls that run inside
	// a while: the calls written in one, and every call of a body that was put in one.
	isInlinedInLoops bool
	// returnsEarly is set when the body executes a return that is not its last statement,
	// so that the inlined body needs a block to branch out of.
	returnsEarly bool
	// assignedParameters marks the parameters the body assigns to; nil when there is none.
	// A parameter that is never assigned can stand for a variable of the caller directly.
	assignedParameters []bool
}

// decideInlining is stage ④. It fills compilation.inlinePlans, takes the functions that are no
// longer called out of the module, numbers the remaining ones and reports which functions
// stage ⑤ has to generate again. The result is nil when nothing changes.
func (compilation *compilation) decideInlining(generated []generatedFunction, heat []profileHeat) []bool {
	limit := uint64(compilation.options.InlineLimit)
	if limit == 0 || compilation.options.ProfileGenerate {
		return nil
	}
	count := len(compilation.functions)
	isMarked := make([]bool, count)
	isCandidate := make([]bool, count)
	for index, information := range compilation.functions {
		body := &generated[index]
		canStandForCall := information.isLive && !information.isRecursive && !body.usesStackPointer
		isMarked[index] = canStandForCall && information.isInline
		isCandidate[index] = isMarked[index] || (canStandForCall && !body.containsWhile && uint64(body.inlineCost) <= limit)
	}
	// isConsidered keeps the candidates the rule of the smaller module takes out: they are
	// still inlined inside loops.
	isConsidered := append([]bool(nil), isCandidate...)
	if !compilation.options.Unoptimized {
		compilation.chooseSmallerOutput(generated, isCandidate, isMarked, heat)
		for i, h := range heat {
			if h == coldFunction && !isCandidate[i] {
				isConsidered[i] = false
			}
		}
		// In size mode a rejected candidate stays a call even inside loops.
		if compilation.options.Shrink {
			copy(isConsidered, isCandidate)
		}
	}

	// The estimate of a function is its own size and the estimates of the inlined functions it
	// calls, once for every call; a function that is inlined only inside loops counts at every
	// call. The functions considered never lie on a cycle, so their callees come first.
	plans := make([]inlinePlan, count)
	expandedSize := make([]uint64, count)
	nestingDepth := make([]int, count)
	isDecided := make([]bool, count)
	type visit struct {
		function int32
		next     int
	}
	var path []visit
	anyInlined := false
	for root := range compilation.functions {
		if !isConsidered[root] || isDecided[root] {
			continue
		}
		path = append(path[:0], visit{function: int32(root)})
		for len(path) > 0 {
			current := &path[len(path)-1]
			function := current.function
			callees := compilation.functions[function].callees
			descended := false
			for current.next < len(callees) {
				callee := callees[current.next]
				current.next++
				if callee >= 0 && isConsidered[callee] && !isDecided[callee] {
					path = append(path, visit{function: callee})
					descended = true
					break
				}
			}
			if descended {
				continue
			}
			path = path[:len(path)-1]
			if isDecided[function] {
				continue
			}
			budget := limit * inlineGrowthFactor
			if isMarked[function] {
				budget = markedInlineBudget
			}
			size := uint64(generated[function].bodySize)
			depth := 0
			for _, callee := range callees {
				if callee < 0 || !plans[callee].isExpandedSomewhere() {
					continue
				}
				if size <= budget {
					size += expandedSize[callee]
				}
				if depth <= nestingDepth[callee] {
					depth = nestingDepth[callee] + 1
				}
			}
			expandedSize[function] = size
			nestingDepth[function] = depth
			isDecided[function] = true
			if size <= budget && depth <= inlineDepthLimit {
				plans[function] = inlinePlan{
					isInlined:          isCandidate[function],
					isInlinedInLoops:   !isCandidate[function],
					returnsEarly:       generated[function].returnsEarly,
					assignedParameters: generated[function].assignedParameters,
				}
				anyInlined = true
			}
		}
	}
	if !anyInlined {
		return nil
	}
	compilation.inlinePlans = plans

	previousIndex := make([]uint32, count)
	isEmitted := compilation.emittedFunctions(plans)
	for index, information := range compilation.functions {
		previousIndex[index] = information.wasmIndex
		information.isLive = isEmitted[index]
	}
	compilation.numberLiveFunctions()

	var remap []uint32
	regenerated := make([]bool, count)
	anyRegenerated := false
	for index, information := range compilation.functions {
		if !information.isLive {
			continue
		}
		moved, expand := false, false
		for pos, callee := range information.callees {
			if callee < 0 {
				continue
			}
			if plans[callee].isExpandedAt(information.calleeInLoop[pos]) {
				expand = true
				break
			}
			if compilation.functions[callee].wasmIndex != previousIndex[callee] {
				moved = true
			}
		}
		if moved && !expand {
			// No call expands here. Patch short direct-call operands instead
			// of repeating generation and optimization on an unchanged body.
			if remap == nil {
				remap = make([]uint32, 128)
				for i := range remap {
					remap[i] = uint32(i)
				}
				for i, f := range compilation.functions {
					if f.isLive && previousIndex[i] < 128 {
						remap[previousIndex[i]] = f.wasmIndex
					}
				}
			}
			expand = !patchCalls(generated[index].code, remap)
		}
		if expand {
			regenerated[index] = true
			anyRegenerated = true
		}
	}
	if !anyRegenerated {
		return nil
	}
	return regenerated
}

func (plan *inlinePlan) isExpandedSomewhere() bool {
	return plan.isInlined || plan.isInlinedInLoops
}

// isExpandedAt tells whether a call of the function is replaced by its body, given whether the
// call runs inside a while.
func (plan *inlinePlan) isExpandedAt(runsInLoop bool) bool {
	return plan.isInlined || (plan.isInlinedInLoops && runsInLoop)
}

// emittedFunctions finds what is still emitted: the exports of the entry file, the functions
// in the table and what they call, where a call of an inlined function stands for the calls in
// its body. A body that was put inside a while has all its calls inside that while.
func (compilation *compilation) emittedFunctions(plans []inlinePlan) []bool {
	count := len(compilation.functions)
	isEmitted := make([]bool, count)
	// isExpanded[0] marks the bodies that were followed as they are written, isExpanded[1] the
	// bodies that were followed as a body inside a while.
	var isExpanded [2][]bool
	isExpanded[0] = make([]bool, count)
	isExpanded[1] = make([]bool, count)
	type reachedBody struct {
		function   int32
		runsInLoop bool
	}
	var pending []reachedBody
	emit := func(function int32) {
		if !isEmitted[function] {
			isEmitted[function] = true
			if !isExpanded[0][function] {
				isExpanded[0][function] = true
				pending = append(pending, reachedBody{function: function})
			}
		}
	}
	entry := compilation.files[0]
	for index := range entry.tree.Functions {
		function := entry.firstFunction + index
		if compilation.functions[function].isExported {
			emit(int32(function))
		}
	}
	// A function in the table is called through it, so it stays, wherever it is inlined too.
	for function, information := range compilation.functions {
		if information.tableIndex != 0 {
			emit(int32(function))
		}
	}
	for len(pending) > 0 {
		reached := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		caller := compilation.functions[reached.function]
		for position, callee := range caller.callees {
			if callee < 0 {
				continue
			}
			runsInLoop := reached.runsInLoop || caller.calleeInLoop[position]
			if !plans[callee].isExpandedAt(runsInLoop) {
				emit(callee)
				continue
			}
			context := 0
			if runsInLoop {
				context = 1
			}
			if !isExpanded[context][callee] {
				isExpanded[context][callee] = true
				pending = append(pending, reachedBody{function: callee, runsInLoop: runsInLoop})
			}
		}
	}
	return isEmitted
}

// The sizes the decision counts with, in bytes: a call instruction with a small function
// number, the local.set that binds one parameter value, and what a function costs besides its
// instructions (its entries in the function and the code section).
// A small body may be duplicated for speed up to a per-callee growth budget.
// A call can cost more time than such a body takes, and the
// accessors and the arithmetic of small value structures have to become straight-line code
// without relying on the engine to inline them.
const largestAlwaysInlinedBody = 40
const inlineDuplicationBudget = 128

const (
	callInstructionSize  = 2
	parameterBindingSize = 2
	functionOverheadSize = 4
)

// chooseSmallerOutput takes the candidates out whose inlining would make the module larger.
//
// Inlining a function puts its body, and the binding of its parameters, in place of every call
// of it, and takes the function itself out of the module unless it is exported by the entry
// file or referenced by the table. Process callers first so each accepted
// expansion adds the calls of its copies to the estimates of its callees.
// In speed mode, allow single-use private functions and bounded duplication.
func (compilation *compilation) chooseSmallerOutput(generated []generatedFunction, isCandidate []bool, isMarked []bool, heat []profileHeat) {
	count := len(compilation.functions)
	callersFirst := compilation.candidatesCallersFirst(isCandidate)
	// Only a bounded count matters to the cost comparison. Saturate
	// before long chains of repeated calls can overflow the estimate.
	const maxCopies = 1<<30 - 1
	callCount := make([]int, count)
	addCalls := func(caller int, weight int) {
		for _, callee := range compilation.functions[caller].callees {
			if callee >= 0 {
				callCount[callee] = min(maxCopies, callCount[callee]+weight)
			}
		}
	}
	for index, information := range compilation.functions {
		if information.isLive {
			addCalls(index, 1)
		}
	}
	extraBudget := inlineDuplicationBudget
	for _, function := range callersFirst {
		information := compilation.functions[function]
		calls := callCount[function]
		bodySize := generated[function].bodySize
		growthByCall := bodySize + parameterBindingSize*len(information.parameterTypes) - callInstructionSize
		staysEmitted := (information.isExported && information.file == 0) || information.tableIndex != 0
		removed := bodySize + functionOverheadSize
		if staysEmitted {
			removed = 0
		} else if calls == 1 && len(information.resultTypes) > 1 {
			// A single use of an aggregate helper does not duplicate the
			// body. Its multi-value signature often disappears too. Credit
			// one type byte per parameter and result in the size estimate.
			removed += len(information.parameterTypes) + len(information.resultTypes)
		}
		// Use the encoded size (including wide SIMD immediates) for the
		// duplication decision. Compare by division to avoid a product overflow.
		isSmaller := growthByCall <= 0 || calls <= removed/growthByCall
		small := generated[function].inlineCost <= largestAlwaysInlinedBody &&
			(growthByCall <= 0 || calls <= (removed+inlineDuplicationBudget)/growthByCall)
		forSpeed := !compilation.options.Shrink && (small || (calls == 1 && !staysEmitted))
		// Profile feedback only changes profitability, never eligibility.
		// A module-wide credit bounds extra duplication across hot helpers.
		if heat != nil && !compilation.options.Shrink && !isMarked[function] && !isSmaller {
			switch heat[function] {
			case coldFunction:
				forSpeed = false
			case hotFunction:
				if !forSpeed && calls > 0 && growthByCall > 0 && calls <= (removed+extraBudget)/growthByCall {
					extraBudget -= calls*growthByCall - removed
					forSpeed = true
				}
			}
		}
		isAlwaysInlined := forSpeed || isMarked[function]
		if !isSmaller && !isAlwaysInlined {
			isCandidate[function] = false
			continue
		}
		// The calls in the body are now emitted once for every call of the function, and no
		// longer in the function itself unless it stays.
		added := calls
		if !staysEmitted {
			added--
		}
		addCalls(int(function), added)
	}
}

// candidatesCallersFirst orders the candidates so that every candidate comes before the
// candidates it calls. Candidates never lie on a cycle.
func (compilation *compilation) candidatesCallersFirst(isCandidate []bool) []int32 {
	count := len(compilation.functions)
	isVisited := make([]bool, count)
	type visit struct {
		function int32
		next     int
	}
	var path []visit
	var calleesFirst []int32
	for root := range compilation.functions {
		if !isCandidate[root] || isVisited[root] {
			continue
		}
		isVisited[root] = true
		path = append(path[:0], visit{function: int32(root)})
		for len(path) > 0 {
			current := &path[len(path)-1]
			callees := compilation.functions[current.function].callees
			descended := false
			for current.next < len(callees) {
				callee := callees[current.next]
				current.next++
				if callee >= 0 && isCandidate[callee] && !isVisited[callee] {
					isVisited[callee] = true
					path = append(path, visit{function: callee})
					descended = true
					break
				}
			}
			if !descended {
				calleesFirst = append(calleesFirst, current.function)
				path = path[:len(path)-1]
			}
		}
	}
	for left, right := 0, len(calleesFirst)-1; left < right; left, right = left+1, right-1 {
		calleesFirst[left], calleesFirst[right] = calleesFirst[right], calleesFirst[left]
	}
	return calleesFirst
}

// Walk instruction boundaries, including wide SIMD immediates. Larger
// call indices can change LEB width and loop offsets. In that case the
// caller discards the entire body and regenerates it from source.
func patchCalls(code []byte, remap []uint32) bool {
	for at := 0; at < len(code); {
		op, next, ok := scanLocal(code, at)
		if !ok {
			return false
		}
		if op.Opcode == wasm.OpCall {
			if next != at+2 || op.Index >= uint32(len(remap)) || remap[op.Index] >= 128 {
				return false
			}
			code[at+1] = byte(remap[op.Index])
		}
		at = next
	}
	return true
}

// regenerateFunctions is stage ⑤: the functions stage ④ named are generated again, now with
// the calls of inlined functions replaced by their bodies.
func (compilation *compilation) regenerateFunctions(generated []generatedFunction, regenerated []bool) {
	compilation.options.Pool.Each(len(compilation.functions), func(index int) {
		if regenerated[index] {
			generated[index] = compilation.generateFunction(index)
		}
	})
}

// ───────────────────────────── locals of inlined bodies ─────────────────────────────

// localRun is a run of neighbouring WebAssembly locals, one for each leaf of a value.
type localRun struct {
	first uint32
	types []wasm.ValueType
}

// takeLocalRun gives a run of locals of the given types that nothing else uses. The locals of
// an inlined body are given back when the body ends, so a function that inlines many calls
// needs the locals of the largest of them, not of all of them. A reused local holds an old
// value: whoever takes a run writes it before reading it.
func (generator *generator) takeLocalRun(types []wasm.ValueType) localRun {
	run := localRun{types: types}
	switch len(types) {
	case 0:
		return run
	case 1:
		run.first = generator.takeTemporary(types[0])
		return run
	}
	key := string(valueTypeBytes(types))
	if free := generator.freeLocalRuns[key]; len(free) > 0 {
		run.first = free[len(free)-1]
		generator.freeLocalRuns[key] = free[:len(free)-1]
		return run
	}
	for position, wasmType := range types {
		index := generator.newLocal(wasmType, "")
		if position == 0 {
			run.first = index
		}
	}
	return run
}

func (generator *generator) releaseLocalRun(run localRun) {
	switch len(run.types) {
	case 0:
		return
	case 1:
		generator.releaseTemporary(run.first, run.types[0])
		return
	}
	if generator.freeLocalRuns == nil {
		generator.freeLocalRuns = make(map[string][]uint32)
	}
	key := string(valueTypeBytes(run.types))
	generator.freeLocalRuns[key] = append(generator.freeLocalRuns[key], run.first)
}

// inlinedVariableLocals gives a local variable of an inlined body its locals.
func (generator *generator) inlinedVariableLocals(variableType Type) uint32 {
	run := generator.takeLocalRun(generator.compilation.appendWasmTypes(nil, variableType))
	generator.inline.runs = append(generator.inline.runs, run)
	return run.first
}

// ───────────────────────────── a call that becomes the body ─────────────────────────────

// inlinedBody is the state of the body that is being generated in place of a call.
type inlinedBody struct {
	// The name index belongs to this expansion, independent of its caller.
	names map[string]int32
	next  *inlinedBody
	// hasBlock is set when the body is wrapped in a block, which every return that is not the
	// last statement branches out of. blockDepth is the number of open blocks outside it.
	blockDepth int
	hasBlock   bool
	// usesResultLocals is set for a block with more than one result value: the returns store
	// the values in results and the block itself has no result, so that no block needs a
	// function type.
	usesResultLocals bool
	results          localRun
	// runs are the locals of the parameters and of the variables, given back at the end.
	runs []localRun
}

// Keep scratch for one call and one nested argument. Drop references to
// source names, parameter types and result types before reuse.
func (g *generator) releaseInlineBody(body *inlinedBody, names int) {
	const limit = 64
	if names > limit || cap(body.runs) > limit || (g.spareInline != nil && g.spareInline.next != nil) {
		return
	}
	clear(body.names)
	clear(body.runs)
	*body = inlinedBody{names: body.names, runs: body.runs[:0], next: g.spareInline}
	g.spareInline = body
}

// callerState is what expandCall replaces in the generator while the body of the callee is
// generated, and puts back afterwards.
type callerState struct {
	file         *fileInformation
	tree         *Tree
	source       []byte
	function     *functionInformation
	localByName  map[string]int32
	localCount   int
	loops        []loopLabels
	tailReturned bool
	addressTaken map[uint32]bool
	inline       *inlinedBody
}

// callDeclaredFunction generates the call of a function of the program: its body when stage ④
// chose it for inlining, a call instruction otherwise.
func (generator *generator) callDeclaredFunction(index int32, name string, arguments []ExpressionIndex, node *ExpressionNode) value {
	compilation := generator.compilation
	information := compilation.functions[index]
	isExpanded := compilation.inlinePlans != nil && compilation.inlinePlans[index].isExpandedAt(generator.loopDepth > 0) && len(arguments) == len(information.parameters)
	if !isExpanded {
		if compilation.inlinePlans != nil && !information.isLive {
			generator.report(CodeInternalInline, "internal error: the function '"+information.name+"' is called, but the inline stage took it out of the module", "", node.Span)
		}
		return generator.callFunction(&information.signature, information.wasmIndex, name, arguments, node)
	}
	return generator.expandCall(index, name, arguments)
}

func (generator *generator) expandCall(index int32, name string, arguments []ExpressionIndex) value {
	compilation := generator.compilation
	information := compilation.functions[index]
	signature := &information.signature
	plan := &compilation.inlinePlans[index]
	// Borrow before evaluating arguments: they can themselves expand
	// calls while this body already holds runs for earlier arguments.
	body := generator.spareInline
	if body != nil {
		generator.spareInline = body.next
		body.next = nil
	} else {
		body = &inlinedBody{names: make(map[string]int32, len(signature.parameters)+4)}
	}
	body.hasBlock = plan.returnsEarly

	// The arguments belong to the caller: they are evaluated before anything of the callee, in
	// order, and each goes straight into the locals of its parameter.
	parameterLocals := make([]uint32, len(arguments))
	// Reuse the signature's flattened types, advancing even for a
	// forwarded argument which doesn't need a new local run.
	remaining := signature.parameterTypes
	for position, argument := range arguments {
		wanted := signature.parameters[position].parameterType
		width := len(compilation.leavesOf(wanted))
		types := remaining[:width:width]
		remaining = remaining[width:]
		isAssigned := plan.assignedParameters != nil && plan.assignedParameters[position]
		if variable, isForwarded := generator.forwardedVariable(argument, wanted); isForwarded && !isAssigned {
			parameterLocals[position] = variable.index
			continue
		}
		result := generator.generateValue(argument, wanted)
		span := generator.tree.Expressions[argument].Span
		generator.expectArgument(result.valueType, wanted, span, name, position)
		run := generator.takeLocalRun(types)
		body.runs = append(body.runs, run)
		parameterLocals[position] = run.first
		for leaf := len(run.types) - 1; leaf >= 0; leaf-- {
			generator.body.OpIndex(wasm.OpLocalSet, run.first+uint32(leaf))
		}
	}

	file := compilation.files[information.file]
	caller := callerState{
		file:         generator.file,
		tree:         generator.tree,
		source:       generator.source,
		function:     generator.function,
		localByName:  generator.localByName,
		localCount:   len(generator.locals),
		loops:        generator.loops,
		tailReturned: generator.tailReturned,
		addressTaken: generator.addressTaken,
		inline:       generator.inline,
	}
	generator.file = file
	generator.tree = file.tree
	generator.source = file.source
	generator.function = information
	generator.localByName = body.names
	generator.loops = nil
	generator.tailReturned = false
	generator.addressTaken = nil
	generator.inline = body

	for position, parameter := range signature.parameters {
		parameterName := parameter.text
		if _, exists := generator.localByName[parameterName]; !exists && parameterName != "" {
			generator.localByName[parameterName] = int32(len(generator.locals))
		}
		generator.locals = append(generator.locals, localVariable{name: parameter.name, variableType: parameter.parameterType, index: parameterLocals[position]})
	}

	if body.hasBlock {
		blockType := wasm.BlockType{}
		switch len(signature.resultTypes) {
		case 0:
		case 1:
			blockType = wasm.BlockType{Kind: wasm.BlockValue, Value: signature.resultTypes[0]}
		default:
			body.usesResultLocals = true
			body.results = generator.takeLocalRun(signature.resultTypes)
		}
		body.blockDepth = generator.blockDepth
		generator.body.OpBlock(wasm.OpBlock, blockType)
		generator.blockDepth++
	}
	declaration := &file.tree.Functions[information.declaration]
	ends := generator.generateBlock(declaration.Body, true)
	// As at the end of a function: when every path has left already, nothing can be on the
	// stack here, and the instructions that follow expect the result.
	if ends && !generator.tailReturned && !signature.result.isVoid() && !body.usesResultLocals {
		generator.body.Op(wasm.OpUnreachable)
	}
	if body.hasBlock {
		generator.body.Op(wasm.OpEnd)
		generator.blockDepth--
	}
	if body.usesResultLocals {
		for position := range body.results.types {
			generator.body.OpIndex(wasm.OpLocalGet, body.results.first+uint32(position))
		}
		generator.releaseLocalRun(body.results)
	}
	for _, run := range body.runs {
		generator.releaseLocalRun(run)
	}

	generator.file = caller.file
	generator.tree = caller.tree
	generator.source = caller.source
	generator.function = caller.function
	generator.releaseInlineBody(body, len(signature.parameters)+int(declaration.localCount))
	generator.localByName = caller.localByName
	generator.locals = generator.locals[:caller.localCount]
	generator.loops = caller.loops
	generator.tailReturned = caller.tailReturned
	generator.addressTaken = caller.addressTaken
	generator.inline = caller.inline
	return value{valueType: signature.result}
}

// forwardedVariable tells whether an argument is nothing but a variable of the caller that is
// held in locals and has the type of the parameter. No expression can change such a variable:
// assignments are statements, and a variable whose address is taken lives in the frame. So a
// parameter that the callee never assigns to can use the locals of the variable as its own.
func (generator *generator) forwardedVariable(argument ExpressionIndex, wanted Type) (*localVariable, bool) {
	node := &generator.tree.Expressions[argument]
	for node.Kind == ExpressionParenthesized {
		node = &generator.tree.Expressions[node.Left]
	}
	if node.Kind != ExpressionName || !wanted.isValid() {
		return nil, false
	}
	variable, isLocal := generator.lookupLocal(node.Name.Text(generator.source))
	if !isLocal || variable.inFrame || variable.variableType != wanted {
		return nil, false
	}
	return variable, true
}

// noteParameterAssignment remembers, while a function is generated as itself, that it assigns
// to one of its parameters, or to a field or a lane of one.
func (generator *generator) noteParameterAssignment(target place) {
	isParameter := generator.inline == nil && target.kind == placeLocal && target.local != noLocal && int(target.local) < len(generator.function.parameters)
	if !isParameter {
		return
	}
	if generator.assignedParameters == nil {
		generator.assignedParameters = make([]bool, len(generator.function.parameters))
	}
	generator.assignedParameters[target.local] = true
}

// returnFromInlinedBody generates a return of a body that stands in place of a call: the value
// stays on the stack when the return is the last statement, and otherwise leaves the block
// around the body with it.
func (generator *generator) returnFromInlinedBody(node *StatementNode, isTail bool) {
	body := generator.inline
	result := generator.function.result
	if node.Value != 0 {
		found := generator.generateValue(node.Value, result)
		generator.expectType(found.valueType, result, generator.tree.Expressions[node.Value].Span, "the returned value")
	}
	if body.usesResultLocals {
		for position := len(body.results.types) - 1; position >= 0; position-- {
			generator.body.OpIndex(wasm.OpLocalSet, body.results.first+uint32(position))
		}
	}
	if isTail {
		generator.tailReturned = true
		return
	}
	if !body.hasBlock {
		generator.report(CodeInternalInline, "internal error: the inlined function '"+generator.function.name+"' returns early without a block", "", node.Span)
		return
	}
	generator.body.OpIndex(wasm.OpBr, uint32(generator.blockDepth-body.blockDepth-1))
}
