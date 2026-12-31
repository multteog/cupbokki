package bokki

import (
	"sync"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/wasm"
)

// value is the result of an expression. A constant value is not written into the body yet:
// whoever needs it on the WebAssembly stack calls materialize. That is how constants fold and
// how a constant offset ends up in the offset of a load instead of an addition.
//
// bits holds an integer wrapped to its width (32 bit integers and pointers zero extended),
// the bit pattern of a real, or for a slice the address in the low and the length in the high half.
type value struct {
	valueType  Type
	isConstant bool
	// isBoolean is set when the value is known to be 0 or 1.
	isBoolean bool
	// isFolded is set for a constant value that the compiler worked out from something that is
	// no constant expression of the language: a call of a built-in function, an address, a
	// member of a slice, or a logical operator that never asks its other operand. Such a value
	// is as good as any constant for the code, but the rules for constant expressions do not
	// apply to it: a division by it traps when the program runs, and it is cut down to the
	// low bits when it is stored in a small integer.
	isFolded bool
	bits     uint64
}

// A value that is constant has written no code: whoever gives one back after it wrote code
// that has to run makes it a value on the stack first (materialize).
func constantValue(valueType Type, bits uint64) value {
	return value{valueType: valueType, isConstant: true, bits: bits}
}

// foldedValue is a constant that is no constant expression of the language.
func foldedValue(valueType Type, bits uint64) value {
	return value{valueType: valueType, isConstant: true, isFolded: true, bits: bits}
}

type localVariable struct {
	name         Span
	variableType Type
	// inFrame is set for a variable that lives in stack memory: an array, a structure with an
	// array field, or a variable whose address is taken.
	inFrame bool
	// referenced belongs to the declaration, not its name. Sibling blocks may
	// reuse a name, including the name of an unrelated file-level symbol.
	referenced bool
	// index is the first WebAssembly local of a variable that is not in the frame.
	index uint32
	// offset is the place of a frame variable, counted from the frame pointer.
	offset uint32
}

type loopLabels struct {
	// blockDepth is the number of open blocks outside the loop's "block", which break leaves.
	blockDepth int
	// continueLabel is the number of open blocks outside the "loop", which continue leads to.
	continueLabel int
	hasBreak      bool
	// hasNoExit is set for a loop that is generated without a block around it (optimizer.go).
	hasNoExit bool
}

const temporaryKinds = 5

// generator checks and generates one function, or evaluates the constant expressions of the
// declarations of one file (function is nil then and constantOnly is set).
//
// A generator reads the shared tables of the compilation, which do not change while functions
// are generated, and writes only its own fields. Every function can therefore be generated on
// its own goroutine, and generated again later, with the same result.
type generator struct {
	compilation                             *compilation
	file                                    *fileInformation
	tree                                    *Tree
	source                                  []byte
	decisions                               []LoopDecision
	interchangedLoops                       map[int]bool
	soaGrowth, productGrowth, patternGrowth int
	found                                   []diagnostic.Diagnostic

	function        *functionInformation
	body            wasm.Body
	wasmLocals      []wasm.ValueType
	localNames      []string
	locals          []localVariable
	localByName     map[string]int32
	spareInline     *inlinedBody
	freeTemporaries [temporaryKinds][]uint32
	blockDepth      int
	loopDepth       int
	loops           []loopLabels
	// inline is the body that is generated in place of a call, or nil; see inliner.go.
	inline        *inlinedBody
	freeLocalRuns map[string][]uint32
	// assignedParameters marks the parameters the body assigns to; nil when there is none.
	assignedParameters []bool
	// precedenceHelp is the help for an error of the binary operator that is being applied.
	precedenceHelp string

	parameterValueCount uint32
	// The frame is the stack memory of the function. The first run finds out which variables
	// need it and how large it is; when it is needed the function is generated a second time
	// with hasFrame set, so that the size is known from the first instruction on.
	frameSize      uint32
	frameLocal     uint32
	frameCursor    uint32
	addressTaken   map[uint32]bool
	hasFrame       bool
	needsFrame     bool
	foundNewFrames bool

	loopSoA, loopDistributed bool
	// constantOnly makes every construct that needs code an error.
	constantOnly bool
	// isSequential is set for the generators of the declaration pass, which may add strings
	// to the string table.
	isSequential  bool
	tailReturned  bool
	containsWhile bool
	// returnsEarly is set when a return that is not the last statement of the function is generated.
	returnsEarly bool
	// usesFunctionTypes is set when the body calls a value of a function type.
	usesFunctionTypes bool
}

func newGenerator(compilation *compilation, file *fileInformation) *generator {
	return &generator{compilation: compilation, file: file, tree: file.tree, source: file.source}
}

func (generator *generator) report(code string, message string, help string, span Span) {
	if generator.compilation.lostNames != nil && generator.followsFromLostName(code, span) {
		return
	}
	line, column := generator.file.locator.Locate(generator.file.source, int(span.Offset))
	generator.found = append(generator.found, diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     code,
		Message:  message,
		Help:     help,
		File:     generator.file.file.Path,
		Line:     line,
		Column:   column,
		Length:   int(span.Length),
		Offset:   int(span.Offset),
	})
}

// longestLostNameSearch bounds the text of a diagnostic that is searched for a lost name.
const longestLostNameSearch = 256

// followsFromLostName tells whether an error says that something does not exist, about text
// that holds a name from a declaration a syntax error took out of the tree. That name may be
// the one the declaration would have defined, so the error is not reported: the syntax error
// is, and correcting it brings back whichever of the two is real.
func (generator *generator) followsFromLostName(code string, span Span) bool {
	switch code {
	case CodeUndefinedName, CodeUnknownType, CodeUnknownMember, CodeNotExported, CodeNotCallable, CodeUnknownField:
	default:
		return false
	}
	text := span.Text(generator.source)
	if len(text) > longestLostNameSearch {
		text = text[:longestLostNameSearch]
	}
	for start := 0; start < len(text); {
		if !isNameStart(text[start]) {
			start++
			continue
		}
		end := start + 1
		for end < len(text) && isNamePart(text[end]) {
			end++
		}
		if generator.compilation.lostNames[string(text[start:end])] {
			return true
		}
		start = end
	}
	return false
}

func (generator *generator) text(span Span) string {
	return string(span.Text(generator.source))
}

// ───────────────────────────── WebAssembly locals ─────────────────────────────

func (generator *generator) newLocal(wasmType wasm.ValueType, name string) uint32 {
	generator.wasmLocals = append(generator.wasmLocals, wasmType)
	generator.localNames = append(generator.localNames, name)
	return generator.parameterValueCount + uint32(len(generator.wasmLocals)-1)
}

func temporaryKind(wasmType wasm.ValueType) int {
	switch wasmType {
	case wasm.I64:
		return 1
	case wasm.F32:
		return 2
	case wasm.F64:
		return 3
	case wasm.V128:
		return 4
	}
	return 0
}

func (generator *generator) takeTemporary(wasmType wasm.ValueType) uint32 {
	free := &generator.freeTemporaries[temporaryKind(wasmType)]
	if count := len(*free); count > 0 {
		index := (*free)[count-1]
		*free = (*free)[:count-1]
		return index
	}
	return generator.newLocal(wasmType, "")
}

func (generator *generator) releaseTemporary(index uint32, wasmType wasm.ValueType) {
	free := &generator.freeTemporaries[temporaryKind(wasmType)]
	*free = append(*free, index)
}

// ───────────────────────────── constants on the stack ─────────────────────────────

func (generator *generator) emitConstant(kind typeKind, bits uint64) {
	switch kindTable[kind].wasmType {
	case wasm.I64:
		generator.body.OpI64(wasm.OpI64Const, int64(bits))
	case wasm.F32:
		generator.body.OpF32(wasm.OpF32Const, uint32(bits))
	case wasm.F64:
		generator.emitDouble(bits)
	case wasm.V128:
		generator.emitVectorConstant([16]byte{})
	default:
		generator.body.OpI32(wasm.OpI32Const, int32(uint32(bits)))
	}
}

func (generator *generator) emitInteger(number uint32) {
	generator.body.OpI32(wasm.OpI32Const, int32(number))
}

// materialize writes a constant value into the body, so that it is on the stack like any other value.
func (generator *generator) materialize(result *value) {
	if !result.isConstant {
		return
	}
	result.isConstant = false
	switch {
	case !result.valueType.isValid():
	case result.valueType.isSlice():
		generator.emitInteger(uint32(result.bits))
		generator.emitInteger(uint32(result.bits >> 32))
	case result.valueType.isPointer():
		generator.emitInteger(uint32(result.bits))
	default:
		generator.emitConstant(result.valueType.kind, result.bits)
	}
}

// moveToFront moves the bytes written since middle in front of the bytes written since start.
// The instructions are position independent, so this swaps two neighbouring pieces of code:
// it lets an operand that was generated later be evaluated earlier.
func (generator *generator) moveToFront(start int, middle int) {
	code := generator.body.Bytes()
	if start == middle || middle == len(code) {
		return
	}
	reverseBytes(code[start:middle])
	reverseBytes(code[middle:])
	reverseBytes(code[start:])
}

// truncate takes back everything written after the first length bytes.
func (generator *generator) truncate(length int) {
	generator.body.Truncate(length)
}

func reverseBytes(piece []byte) {
	for left, right := 0, len(piece)-1; left < right; left, right = left+1, right-1 {
		piece[left], piece[right] = piece[right], piece[left]
	}
}

func (generator *generator) dropValues(valueType Type) {
	for range generator.compilation.leavesOf(valueType) {
		generator.body.Op(wasm.OpDrop)
	}
}

// ───────────────────────────── one function ─────────────────────────────

// generatedFunction is what generating one function leaves behind. The inline decision of the
// next stage reads bodySize, containsWhile and functionInformation.isRecursive.
type generatedFunction struct {
	code       []byte
	locals     []wasm.ValueType
	localNames []string
	loops      []LoopDecision
	found      []diagnostic.Diagnostic
	bodySize   int
	// inlineCost is bodySize with every instruction that carries sixteen bytes of data counted
	// as a short one; the inline limit is compared with it.
	inlineCost       int
	containsWhile    bool
	returnsEarly     bool
	usesStackPointer bool
	// usesFunctionTypes is set when the code holds a call_indirect, whose type number
	// retypeIndirectCalls still has to set.
	usesFunctionTypes bool
	// assignedParameters marks the parameters the body assigns to; nil when there is none.
	assignedParameters []bool
}

// Only function generation has a bounded lifetime. File declarations retain
// their own generator. Never recycle slices exposed through generatedFunction.
var functionScratch = sync.Pool{New: func() any { return new(generator) }}

func (g *generator) resetFunction() {
	// Retain the numeric local table and bounded, cleared scratch storage. Large
	// functions should not set the memory floor for every compiler worker.
	if cap(g.locals) > 128 {
		*g = generator{}
		return
	}
	clear(g.localByName)
	*g = generator{locals: g.locals[:0], localByName: g.localByName, spareInline: g.spareInline}
}

// generateFunction checks one function and generates its body. It depends only on the tables
// of the compilation, so it may run for different functions at the same time and may be called
// again for the same function.
func (compilation *compilation) generateFunction(index int) generatedFunction {
	information := compilation.functions[index]
	file := compilation.files[information.file]
	generator := functionScratch.Get().(*generator)
	defer func() {
		generator.resetFunction()
		functionScratch.Put(generator)
	}()
	generator.run(compilation, file, information)
	if generator.needsFrame {
		size, taken := generator.plannedFrameSize(), generator.addressTaken
		generator.resetFunction()
		generator.hasFrame, generator.frameSize, generator.addressTaken = true, size, taken
		generator.run(compilation, file, information)
		frameChanged := generator.foundNewFrames || alignUp(generator.frameCursor, frameAlignment) != generator.frameSize
		if frameChanged && len(generator.found) == 0 {
			declaration := &file.tree.Functions[information.declaration]
			generator.report(CodeInternalFrame, "internal error: the stack frame of '"+information.name+"' changed between two runs", "", declaration.Name)
		}
	}
	result := information.result
	// A suppressed cascade from an earlier syntax error can leave a partial
	// body. Walk only complete declaration lists in source order.
	complete := len(generator.locals) == len(information.parameters)+int(file.tree.Functions[information.declaration].localCount)
	if complete && generator.hasFrame && compilation.inlinePlans == nil && len(generator.found) == 0 && (result.isPointer() || result.isSlice()) {
		generator.checkFrameAliases()
	}
	code := generator.body.Bytes()
	if generator.containsWhile && len(generator.found) == 0 && (compilation.options.ReportLoop != nil || (compilation.options.OptimizeLoops && !compilation.options.Unoptimized)) {
		code = generator.orderForLocality(code)
		code = generator.optimizeLoops(code)
	}
	optimize := !compilation.options.Unoptimized
	if optimize && compilation.options.Safe && len(generator.found) == 0 {
		code = generator.simplifyCheckedAccesses(code)
	}
	if optimize && compilation.options.OptimizeLoops && !compilation.options.Shrink && len(generator.found) == 0 {
		code = generator.optimizeSSA(code)
	}
	mode := foldShifts
	if compilation.options.Shrink {
		mode = deferShifts
	}
	code, inlineCost := finishBody(code, optimize, mode)
	if information.isInline && compilation.inlinePlans == nil {
		generator.checkInlineMarker(file)
	}
	isWarned := complete && compilation.inlinePlans == nil && len(generator.found) == 0 && !file.file.IsStandard
	if isWarned {
		generator.reportWarnings()
	}
	return generatedFunction{
		loops:              generator.decisions,
		code:               code,
		locals:             generator.wasmLocals,
		localNames:         generator.localNames,
		found:              generator.found,
		bodySize:           len(code),
		inlineCost:         inlineCost,
		containsWhile:      generator.containsWhile,
		returnsEarly:       generator.returnsEarly,
		usesStackPointer:   generator.hasFrame,
		usesFunctionTypes:  generator.usesFunctionTypes,
		assignedParameters: generator.assignedParameters,
	}
}

// frameAlignment is twice the guard: see the memory layout for why no frame can begin at address 0.
const frameAlignment = 2 * guardSize

// plannedFrameSize adds up the frame variables in the order the second run will place them:
// parameters first, then the declarations in source order.
func (generator *generator) plannedFrameSize() uint32 {
	cursor := uint32(0)
	for index := range generator.locals {
		variable := &generator.locals[index]
		if variable.inFrame || generator.addressTaken[variable.name.Offset] {
			cursor = generator.reserve(cursor, variable.variableType)
		}
	}
	return alignUp(cursor, frameAlignment)
}

// reserve returns the cursor after a variable of the type has been placed at it.
func (generator *generator) reserve(cursor uint32, variableType Type) uint32 {
	compilation := generator.compilation
	return alignUp(cursor, compilation.alignmentOf(variableType)) + compilation.sizeOf(variableType)
}

func (generator *generator) run(compilation *compilation, file *fileInformation, information *functionInformation) {
	generator.compilation, generator.function = compilation, information
	generator.file, generator.tree, generator.source = file, file.tree, file.source
	declaration := &generator.tree.Functions[information.declaration]
	localCount := int(declaration.localCount)
	// All declarations stay in locals for frame planning, but only names
	// in active scopes need map entries.
	if generator.localByName == nil {
		generator.localByName = make(map[string]int32, len(information.parameters)+min(localCount, 32))
	}
	if count := len(information.parameters) + localCount; cap(generator.locals) < count {
		generator.locals = make([]localVariable, 0, count)
	}
	generator.wasmLocals = make([]wasm.ValueType, 0, localCount)
	generator.parameterValueCount = uint32(len(information.parameterTypes))
	generator.localNames = make([]string, 0, len(information.parameterTypes)+max(2, localCount))
	// Estimate the instruction buffer from the body alone. Limit the
	// reservation because a large source span may be mostly comments.
	generator.body.Grow(min(4096, int(generator.tree.Statements[declaration.Body].Length/4)))

	next := uint32(0)
	for _, parameter := range information.parameters {
		name := parameter.text
		generator.appendLeafNames(name, parameter.parameterType)
		if name != "" {
			if _, exists := generator.localByName[name]; !exists {
				generator.localByName[name] = int32(len(generator.locals))
			}
		}
		generator.locals = append(generator.locals, localVariable{name: parameter.name, variableType: parameter.parameterType, index: next})
		next += uint32(len(compilation.leavesOf(parameter.parameterType)))
	}
	if generator.hasFrame {
		if compilation.options.Debug != nil {
			generator.markSource(declaration.Name.Offset, 0)
		}
		generator.enterFrame()
	}
	ends := generator.generateBlock(declaration.Body, true)
	returnsValue := !information.result.isVoid() && information.result.isValid()
	switch {
	case !ends && returnsValue:
		closing := Span{Offset: declaration.End() - 1, Length: 1}
		generator.report(CodeMissingReturn, "the function '"+information.name+"' can reach its end without a return", "every path of a function with a result ends with return; a path that ends in while (true) without break or in unreachable(); needs none", closing)
	case !ends:
		generator.leaveFrame()
	case !generator.tailReturned && !information.result.isVoid():
		generator.body.Op(wasm.OpUnreachable)
	}
}

func (generator *generator) appendLeafNames(name string, valueType Type) {
	switch {
	case valueType.isSlice():
		generator.localNames = append(generator.localNames, name+".address", name+".length")
	case valueType.isStructure():
		information := generator.compilation.structure(valueType.structure)
		for index := range information.fields {
			field := &information.fields[index]
			generator.appendLeafNames(name+"."+field.name, field.fieldType)
		}
	default:
		for range generator.compilation.leavesOf(valueType) {
			generator.localNames = append(generator.localNames, name)
		}
	}
}

// enterFrame lowers the stack pointer by the size of the frame and copies the parameters whose
// address is taken into it.
//
// A frame that does not fit traps before the stack pointer changes. The stack pointer is 16 more
// than a multiple of 32 and a frame is a multiple of 32, so a frame that does not fit ends at
// least 16 below zero: the subtraction wraps around, and the new stack pointer is above the old
// one exactly then. That holds for every frame size and every stack size.
func (generator *generator) enterFrame() {
	stackPointer := generator.compilation.stackPointerGlobal
	generator.frameLocal = generator.newLocal(wasm.I32, "frame")
	generator.body.OpIndex(wasm.OpGlobalGet, stackPointer)
	generator.emitInteger(generator.frameSize)
	generator.body.Op(wasm.OpI32Sub)
	generator.body.OpIndex(wasm.OpLocalTee, generator.frameLocal)
	generator.body.OpIndex(wasm.OpGlobalGet, stackPointer)
	generator.body.Op(wasm.OpI32GtU)
	if generator.compilation.options.Debug != nil {
		generator.markSource(0, 5)
	}
	generator.body.OpBlock(wasm.OpIf, wasm.BlockType{})
	generator.body.Op(wasm.OpUnreachable)
	generator.body.Op(wasm.OpEnd)
	generator.body.OpIndex(wasm.OpLocalGet, generator.frameLocal)
	generator.body.OpIndex(wasm.OpGlobalSet, stackPointer)
	for index := range generator.locals {
		parameter := &generator.locals[index]
		if !generator.addressTaken[parameter.name.Offset] {
			continue
		}
		parameter.inFrame = true
		parameter.offset = generator.allocateFrame(parameter.variableType)
		target := place{kind: placeMemory, placeType: parameter.variableType, base: baseLocal, index: generator.frameLocal, offset: parameter.offset, local: noLocal}
		for position, part := range generator.compilation.leavesOf(parameter.variableType) {
			generator.body.OpIndex(wasm.OpLocalGet, generator.frameLocal)
			generator.body.OpIndex(wasm.OpLocalGet, parameter.index+uint32(position))
			generator.storeLeaf(target, part)
		}
	}
}

// leaveFrame gives the frame back. It leaves the values of a return on the stack untouched.
func (generator *generator) leaveFrame() {
	if !generator.hasFrame {
		return
	}
	generator.body.OpIndex(wasm.OpLocalGet, generator.frameLocal)
	generator.emitInteger(generator.frameSize)
	generator.body.Op(wasm.OpI32Add)
	generator.body.OpIndex(wasm.OpGlobalSet, generator.compilation.stackPointerGlobal)
}

func (generator *generator) allocateFrame(variableType Type) uint32 {
	compilation := generator.compilation
	offset := alignUp(generator.frameCursor, compilation.alignmentOf(variableType))
	generator.frameCursor = offset + compilation.sizeOf(variableType)
	if !generator.hasFrame {
		generator.needsFrame = true
	}
	return offset
}

// ───────────────────────────── local variables ─────────────────────────────

func (generator *generator) lookupLocal(name []byte) (*localVariable, bool) {
	if generator.localByName == nil {
		return nil, false
	}
	index, exists := generator.localByName[string(name)]
	if !exists {
		return nil, false
	}
	return &generator.locals[index], true
}

// markAddressTaken remembers that a variable has to live in the frame. The run that finds it
// out is thrown away; see generateFunction.
func (generator *generator) markAddressTaken(variable *localVariable) {
	if generator.addressTaken == nil {
		generator.addressTaken = make(map[uint32]bool)
	}
	generator.addressTaken[variable.name.Offset] = true
	generator.needsFrame = true
	if generator.hasFrame {
		generator.foundNewFrames = true
	}
}
