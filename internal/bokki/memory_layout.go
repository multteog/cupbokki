package bokki

// The memory of a module, from address 0 upwards:
//
//	guard         16 bytes that stay empty, so that null points at nothing
//	stack         grows downwards from stackTop; holds local arrays and variables whose
//	              address is taken. Every frame is a multiple of 32 bytes and stackTop is 16
//	              more than a multiple of 32, so the stack pointer is never below 16: a stack
//	              that is exactly full ends at the guard. A function with a frame checks that
//	              the frame fits before it takes it and traps with unreachable otherwise; see
//	              enterFrame.
//	static data   the string literals, each different content once, then the globals that live
//	              in memory: arrays, structures and globals whose address is taken. A global
//	              that no emitted function names is left out. A global array of 16 bytes or
//	              more starts at a multiple of 16 (globalAlignmentOf)
//	heap          from heapStart, which memory.heap() returns
//
// Options.StackSize counts the guard and the stack together, so the static data starts at
// StackSize rounded up to a multiple of 16.

const (
	defaultStackSize  = 65536
	guardSize         = 16
	maximumStackSize  = 1 << 30
	pageSize          = 65536
	maximumPageCount  = 65536
	stackAlignment    = 16
	heapAlignment     = 16
	entryReportOffset = 0
)

func (compilation *compilation) reportOption(code string, message string, help string) {
	entry := compilation.files[0]
	entry.declarations.report(code, message, help, Span{Offset: entryReportOffset})
}

// reportMemoryNeed reports that the memory asked for is too small. The place is the largest
// global when it alone takes more than the stack, and the start of the entry file otherwise:
// then no place in the source is the cause.
func (compilation *compilation) reportMemoryNeed(code string, message string, help string) {
	largest := -1
	largestSize := compilation.staticBase
	for index := range compilation.globals {
		global := compilation.globals[index]
		if !global.isLive || !global.inMemory {
			continue
		}
		if size := compilation.sizeOf(global.variableType); size > largestSize {
			largest, largestSize = index, size
		}
	}
	if largest < 0 {
		compilation.reportOption(code, message, help)
		return
	}
	global := compilation.globals[largest]
	file := compilation.files[global.file]
	file.declarations.report(code, message, "the global '"+global.name+"' takes "+unsignedText(uint64(largestSize))+" bytes; "+help, file.tree.Variables[global.variable].Name)
}

func (compilation *compilation) prepareStack() {
	stackSize := compilation.options.StackSize
	if stackSize == 0 {
		stackSize = defaultStackSize
	}
	if stackSize > maximumStackSize {
		compilation.reportOption(CodeMemoryOptions, "the stack size "+unsignedText(uint64(stackSize))+" is larger than the largest allowed, "+unsignedText(maximumStackSize), "")
		stackSize = defaultStackSize
	}
	if stackSize < guardSize {
		stackSize = guardSize
	}
	compilation.staticBase = alignUp(stackSize, stackAlignment)
	compilation.stackTop = compilation.staticBase
	if compilation.stackTop%frameAlignment != guardSize {
		compilation.stackTop -= guardSize
	}
	compilation.stackSize = compilation.stackTop - guardSize
}

// internString places the content of a string literal in static data, once for each different
// content, and remembers the place for the expression. It is called from sequential stages only,
// in source order, so the addresses never depend on the number of workers.
func (compilation *compilation) internString(file *fileInformation, index ExpressionIndex, node *ExpressionNode) stringSlot {
	content, _ := DecodeStringLiteral(node.Text(file.source), nil)
	offset, exists := compilation.stringOffsets[string(content)]
	if !exists {
		offset = uint32(len(compilation.stringData))
		compilation.stringData = append(compilation.stringData, content...)
		compilation.stringOffsets[string(content)] = offset
	}
	slot := stringSlot{address: compilation.staticBase + offset, length: uint32(len(content))}
	if file.strings == nil {
		file.strings = make(map[ExpressionIndex]stringSlot)
	}
	file.strings[index] = slot
	return slot
}

// collectStrings places the string literals of the functions that are emitted.
// The strings of the declarations were placed when their constant expressions were evaluated.
func (compilation *compilation) collectStrings() {
	for _, file := range compilation.files {
		tree := file.tree
		for index := range tree.Expressions {
			node := &tree.Expressions[index]
			if node.Kind != ExpressionString {
				continue
			}
			owner := file.functionAt(node.Offset)
			if owner >= 0 && compilation.functions[owner].isLive {
				compilation.internString(file, ExpressionIndex(index), node)
			}
		}
	}
}

// layoutMemory evaluates the initial values of the globals, gives every live global its
// WebAssembly global or its address, and builds the static data. The globals that are not live
// are checked last, so that the strings only they use can be taken out of the static data again.
func (compilation *compilation) layoutMemory() {
	type listedGlobal struct {
		information *globalInformation
		elements    []value
	}
	var listed []listedGlobal
	for _, information := range compilation.globals {
		if !information.isLive {
			continue
		}
		elements := compilation.evaluateInitializer(information)
		if elements != nil {
			listed = append(listed, listedGlobal{information: information, elements: elements})
		}
	}
	compilation.collectStrings()
	liveStringSize := len(compilation.stringData)
	for _, information := range compilation.globals {
		if !information.isLive {
			compilation.evaluateInitializer(information)
		}
	}
	// declaredCursor lays out every global, live or not, so that static data that is too large
	// is reported whether or not anything uses it. It is never below cursor.
	declaredCursor := uint64(compilation.staticBase) + uint64(len(compilation.stringData))
	compilation.stringData = compilation.stringData[:liveStringSize]

	cursor := uint64(compilation.staticBase) + uint64(len(compilation.stringData))
	for _, information := range compilation.globals {
		variableType := information.variableType
		if !variableType.isValid() {
			continue
		}
		information.inMemory = variableType.isArray() || variableType.isStructure() || information.isAddressTaken
		if !information.inMemory {
			if information.isLive {
				information.wasmIndex = compilation.wasmGlobalCount
				compilation.wasmGlobalCount += uint32(len(compilation.leavesOf(variableType)))
				if o := compilation.options; o.OptimizeLoops && !o.Unoptimized && !o.Shrink {
					compilation.ssaGlobalTypes = compilation.appendWasmTypes(compilation.ssaGlobalTypes, variableType)
				}
			}
			continue
		}
		alignment := uint64(compilation.globalAlignmentOf(variableType))
		declaredCursor = (declaredCursor+alignment-1)/alignment*alignment + uint64(compilation.sizeOf(variableType))
		if information.isLive {
			cursor = (cursor + alignment - 1) / alignment * alignment
			information.address = uint32(cursor)
			cursor += uint64(compilation.sizeOf(variableType))
		}
		if declaredCursor > maximumObjectSize {
			file := compilation.files[information.file]
			file.declarations.report(CodeTooLarge, "the static data is larger than the memory of a module can be", "", file.tree.Variables[information.variable].Name)
			cursor = uint64(compilation.staticBase)
			break
		}
	}
	compilation.stackPointerGlobal = compilation.wasmGlobalCount
	compilation.heapStart = uint32((cursor + heapAlignment - 1) / heapAlignment * heapAlignment)

	// Only the part that holds initial values is kept as bytes; the zeros after it cost nothing.
	initializedSize := uint32(len(compilation.stringData))
	extend := func(information *globalInformation, size uint32) {
		end := information.address - compilation.staticBase + size
		if information.inMemory && information.isLive && end > initializedSize {
			initializedSize = end
		}
	}
	for _, information := range compilation.globals {
		if information.initial.isConstant {
			extend(information, compilation.sizeOf(information.variableType))
		}
	}
	// An array with a list keeps the bytes of the elements the list names: the others are zero,
	// like the memory itself, however large the array is.
	for _, entry := range listed {
		if entry.information.variableType.isStructure() {
			extend(entry.information, compilation.sizeOf(entry.information.variableType))
			continue
		}
		elementSize := compilation.sizeOf(entry.information.variableType.element())
		extend(entry.information, uint32(len(entry.elements))*elementSize)
	}
	static := make([]byte, initializedSize)
	copy(static, compilation.stringData)
	for _, information := range compilation.globals {
		if !information.inMemory || !information.isLive || !information.initial.isConstant {
			continue
		}
		position := information.address - compilation.staticBase
		for _, part := range compilation.leavesOf(information.variableType) {
			bits := information.initial.bits
			if information.variableType.isSlice() && part.offset == sliceLengthOffset {
				bits >>= 32
			}
			writeLeaf(static[position+part.offset:], part.storage, bits)
		}
	}
	for _, entry := range listed {
		information := entry.information
		if !information.inMemory {
			continue
		}
		if information.variableType.isStructure() {
			fields := compilation.structure(information.variableType.structure).fields
			for i, item := range entry.elements {
				field := fields[i]
				storage := compilation.leavesOf(field.fieldType)[0].storage
				writeLeaf(static[information.address-compilation.staticBase+field.offset:], storage, item.bits)
			}
			continue
		}
		element := information.variableType.element()
		elementSize := compilation.sizeOf(element)
		storage := compilation.leavesOf(element)[0].storage
		position := information.address - compilation.staticBase
		for number, item := range entry.elements {
			writeLeaf(static[position+uint32(number)*elementSize:], storage, item.bits)
		}
	}
	compilation.staticData = static
}

// vectorAlignment is the size of a v128: the address at which a vector load or store is aligned.
const vectorAlignment = 16

// globalAlignmentOf gives the alignment of a global in static data. A global array of 16 bytes
// or more starts at a multiple of 16, whatever its elements are, so that a byte buffer can be
// read and written with aligned vector instructions; the static data itself starts at a
// multiple of 16. The gap in front of it is at most 15 bytes of zeros.
func (compilation *compilation) globalAlignmentOf(variableType Type) uint32 {
	alignment := compilation.alignmentOf(variableType)
	if variableType.isArray() && compilation.sizeOf(variableType) >= vectorAlignment && alignment < vectorAlignment {
		return vectorAlignment
	}
	return alignment
}

func writeLeaf(destination []byte, storage typeKind, bits uint64) {
	for position := uint32(0); position < kindTable[storage].size && position < 8; position++ {
		destination[position] = byte(bits >> (8 * position))
	}
}

// evaluateInitializer checks the initial value of a global. A single value is stored in
// information.initial; the elements of a list are returned.
func (compilation *compilation) evaluateInitializer(information *globalInformation) []value {
	file := compilation.files[information.file]
	generator := file.declarations
	variable := &file.tree.Variables[information.variable]
	variableType := information.variableType
	if !variableType.isValid() {
		return nil
	}
	if !variable.HasList {
		if variable.Value == 0 {
			return nil
		}
		if variableType.isArray() {
			generator.report(CodeListInitializer, "an array is initialized with a list", "write { first, second, … }", file.tree.Expressions[variable.Value].Span)
			return nil
		}
		information.initial = generator.constantExpression(variable.Value, variableType, "the initial value of '"+information.name+"'")
		return nil
	}
	items := file.tree.ExpressionList(variable.List)
	if variableType.isStructure() {
		fields := compilation.structure(variableType.structure).fields
		if len(fields) != len(items) {
			generator.report(CodeListInitializer, "a structure initializer needs one value per field", "list fields in declaration order", variable.Name)
			return nil
		}
		values := make([]value, len(items))
		for i, item := range items {
			field := fields[i].fieldType
			if !(field.isSmallInteger() || field.isNumber() || field.isFunction() || field.isPointer()) {
				generator.report(CodeListInitializer, "a global structure initializer needs scalar fields", "set this field at run time", file.tree.Expressions[item].Span)
				return nil
			}
			v := generator.constantExpressionFor(item, field.valueTypeOf(), generator.storedExpectation(item, field), "the initial value of '"+fields[i].name+"'")
			if field.isSmallInteger() && v.isConstant {
				generator.storeSmallConstant(field.kind, &v, file.tree.Expressions[item].Span)
			}
			values[i] = v
		}
		return values
	}
	element := variableType.element()
	isScalarArray := variableType.isArray() && (element.isNumber() || element.isSmallInteger() || element.isPointer() || element.isFunction())
	if !isScalarArray {
		help := "the other globals start with one constant expression, or with zero"
		if variableType.isArray() {
			help = "an array of structures starts as zero"
		}
		generator.report(CodeListInitializer, "a list initializes an array of numbers, pointers or function values, not "+compilation.typeName(variableType), help, variable.Name)
		return nil
	}
	if uint64(len(items)) > uint64(variableType.count) {
		extra := file.tree.Expressions[items[variableType.count]].Span
		generator.report(CodeListInitializer, "the list has "+countText(len(items), "element")+", but the array has "+unsignedText(uint64(variableType.count)), "", extra)
		return nil
	}
	wanted := element.valueTypeOf()
	elements := make([]value, len(items))
	for position, item := range items {
		elements[position] = generator.constantExpressionFor(item, wanted, generator.storedExpectation(item, element), "an element of the list")
		if element.isSmallInteger() && elements[position].isConstant {
			generator.storeSmallConstant(element.kind, &elements[position], file.tree.Expressions[item].Span)
		}
	}
	return elements
}

// minimumMemoryBytes is a lower bound even before the host grows memory.
// Keep the multiplication wide: 65536 pages occupy 2^32 bytes.
func (c *compilation) minimumMemoryBytes() uint64 {
	return max(uint64(c.heapStart), max(1, uint64(c.options.MemoryPages))*pageSize)
}

// memoryLimits returns the first and the largest size of the memory in pages.
func (compilation *compilation) memoryLimits() (initial uint32, maximum uint32, hasMaximum bool) {
	needed := (uint64(compilation.heapStart) + pageSize - 1) / pageSize
	if needed == 0 {
		needed = 1
	}
	initial = uint32(needed)
	options := compilation.options
	if options.MemoryPages != 0 {
		switch {
		case options.MemoryPages > maximumPageCount:
			compilation.reportOption(CodeMemoryOptions, "the memory cannot have more than 65536 pages", "")
		case uint64(options.MemoryPages) < needed:
			compilation.reportMemoryNeed(CodeMemoryOptions, "the stack and the static data need "+countText(int(needed), "page")+" of memory, but only "+unsignedText(uint64(options.MemoryPages))+" were asked for", "raise the memory pages or lower the stack size")
		default:
			initial = options.MemoryPages
		}
	}
	if options.MemoryLimit != 0 {
		switch {
		case options.MemoryLimit > maximumPageCount:
			compilation.reportOption(CodeMemoryOptions, "the memory limit cannot be more than 65536 pages", "")
		case options.MemoryLimit < initial:
			compilation.reportOption(CodeMemoryOptions, "the memory limit of "+countText(int(options.MemoryLimit), "page")+" is below the first size of the memory, "+unsignedText(uint64(initial)), "")
		default:
			maximum = options.MemoryLimit
			hasMaximum = true
		}
	}
	return initial, maximum, hasMaximum
}
