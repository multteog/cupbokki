package wat

import (
	"github.com/multteog/cupbokki/internal/binary"
	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

const wasmPageSize = 65536

// A function body is first given room for one byte of code per sourceBytesPerCodeByte bytes of
// its text, which is more than nearly every body needs, and for initialLabelCapacity open blocks.
const (
	sourceBytesPerCodeByte = 4
	initialLabelCapacity   = 8
)

// functionResult is what one worker produces for one function definition.
type functionResult struct {
	use        typeUse
	locals     []wasm.ValueType
	localNames []string
	code       []byte
	pending    []pendingType
	// deferred is set when the function names a type by a number no (type ...) field defines.
	deferred bool
}

// assembler runs the sequential last stage: it reads every field that is not a function body
// and puts the module together.
//
// Implicit function types must get their indices in the order their uses appear in the source,
// whatever the number of workers. A worker therefore never adds a type. Where a block type or
// a call_indirect inside a body needs a type that no (type ...) field defines, the worker
// leaves the index out and records the place as a pendingType. This stage then walks the fields
// in source order, gives each pending use its index (adding the type on first use) and splices
// the index bytes into the code.
//
// One case needs a second look: a function that names a type by a number no (type ...) field
// defines, such as (type 7) meaning an implicit type. A worker cannot know that type, so it
// gives the function up without an error and this stage reads it again after all other fields.
type assembler struct {
	text   *sourceText
	scope  *moduleScope
	module *wasm.Module
}

func assemble(source []byte, path string, pool *parallel.Pool) (*wasm.Module, []diagnostic.Diagnostic) {
	diagnostics := &diagnostic.List{}
	text := &sourceText{source: source, path: path, diagnostics: diagnostics}
	text.tokens = tokenize(source, path, diagnostics)
	if diagnostics.HasErrors() {
		return nil, diagnostics.Sorted([]string{path})
	}

	scanner := scanModule(text)
	results := make([]functionResult, len(scanner.functionFields))
	pool.Each(len(results), func(position int) {
		results[position] = encodeFunction(text, scanner.scope, scanner.fields[scanner.functionFields[position]])
	})

	assembler := &assembler{text: text, scope: scanner.scope, module: scanner.module}
	assembler.scope.acceptsImplicitTypesByNumber = true
	var deferredFields []*field
	for position := range scanner.fields {
		current := &scanner.fields[position]
		isDeferred := current.kind == fieldFunction && !current.imported && results[current.slot].deferred
		if isDeferred {
			deferredFields = append(deferredFields, current)
			continue
		}
		assembler.field(current, results)
	}
	// A function that names an implicit type by its number is read again here, now that the
	// implicit types of all other fields have their indices.
	for _, current := range deferredFields {
		results[current.slot] = encodeFunction(text, scanner.scope, *current)
		assembler.field(current, results)
	}
	assembler.module.Types = assembler.scope.types

	if diagnostics.HasErrors() {
		return nil, diagnostics.Sorted([]string{path})
	}
	return assembler.module, diagnostics.Sorted([]string{path})
}

// encodeFunction reads the type use, the locals and the body of one function definition.
func encodeFunction(text *sourceText, scope *moduleScope, current field) functionResult {
	var result functionResult
	var namePositions []int
	result.use = scope.typeUse(text, current.rest, &namePositions, true)
	if !result.use.valid {
		result.deferred = result.use.deferred
		return result
	}
	position := result.use.next
	for text.opens(position, "local") {
		limit := text.partnerOf(position)
		var valid bool
		result.locals, valid = text.declaredTypes(position+2, limit, result.locals, &namePositions)
		if !valid {
			return result
		}
		position = limit + 1
	}

	encoder := &bodyEncoder{text: text, scope: scope, labels: make([]labelFrame, 0, initialLabelCapacity)}
	encoder.body.Grow(text.lengthBetween(position, current.limit) / sourceBytesPerCodeByte)
	for index, namePosition := range namePositions {
		if namePosition == unnamed {
			continue
		}
		if result.localNames == nil {
			result.localNames = make([]string, len(namePositions))
			encoder.localIndexByName = map[string]uint32{}
		}
		name := string(text.bytesAt(namePosition)[1:])
		_, taken := encoder.localIndexByName[name]
		if taken {
			text.report(CodeDuplicateName, namePosition, "the local name $"+name+" is already used in this function")
			return result
		}
		encoder.localIndexByName[name] = uint32(index)
		result.localNames[index] = name
	}
	encoder.sequence(position, current.limit)
	result.code = encoder.body.Bytes()
	result.pending = encoder.pending
	result.deferred = encoder.deferred
	return result
}

// typeIndexOf returns the index of a type use, adding its signature as a new type when no
// equal type exists yet.
func (assembler *assembler) typeIndexOf(use typeUse) uint32 {
	if use.resolved {
		return use.index
	}
	scope := assembler.scope
	key := signatureKey(use.signature)
	index, found := scope.typeIndexBySignature[key]
	if !found {
		index = uint32(len(scope.types))
		scope.types = append(scope.types, use.signature)
		scope.typeIndexBySignature[key] = index
	}
	return index
}

// withPendingTypes returns code with the index of every pending type use spliced in.
func (assembler *assembler) withPendingTypes(code []byte, pending []pendingType) []byte {
	if len(pending) == 0 {
		return code
	}
	const longestIndex = 5
	complete := make([]byte, 0, len(code)+longestIndex*len(pending))
	copied := 0
	for _, use := range pending {
		complete = append(complete, code[copied:use.codeOffset]...)
		copied = use.codeOffset
		index := assembler.typeIndexOf(typeUse{signature: use.signature})
		if use.signedEncoding {
			complete = binary.AppendSigned(complete, int64(index))
		} else {
			complete = binary.AppendUnsigned(complete, uint64(index))
		}
	}
	return append(complete, code[copied:]...)
}

func (assembler *assembler) finish(encoder *bodyEncoder) []byte {
	return assembler.withPendingTypes(encoder.body.Bytes(), encoder.pending)
}

// expression encodes the constant expression written as instructions from position to limit.
func (assembler *assembler) expression(position int, limit int) []byte {
	encoder := &bodyEncoder{text: assembler.text, scope: assembler.scope}
	encoder.sequence(position, limit)
	return assembler.finish(encoder)
}

// foldedExpression encodes the constant expression written as one folded instruction.
func (assembler *assembler) foldedExpression(open int) []byte {
	encoder := &bodyEncoder{text: assembler.text, scope: assembler.scope}
	encoder.folded(open)
	return assembler.finish(encoder)
}

func (assembler *assembler) field(current *field, results []functionResult) {
	module := assembler.module
	switch {
	case current.kind == fieldFunction && current.imported:
		use := assembler.scope.typeUse(assembler.text, current.rest, nil, true)
		if use.valid && assembler.text.expectClose(use.next, current.limit) {
			module.Imports[current.slot].TypeIndex = assembler.typeIndexOf(use)
		}
	case current.kind == fieldFunction:
		result := &results[current.slot]
		function := &module.Functions[current.slot]
		if !result.use.valid {
			return
		}
		function.TypeIndex = assembler.typeIndexOf(result.use)
		function.Locals = result.locals
		function.LocalNames = result.localNames
		function.Code = assembler.withPendingTypes(result.code, result.pending)
	case current.kind == fieldTable && current.imported:
		tableType, next, valid := assembler.tableType(current.rest)
		if valid && assembler.text.expectClose(next, current.limit) {
			module.Imports[current.slot].Table = tableType
		}
	case current.kind == fieldTable:
		assembler.table(current)
	case current.kind == fieldMemory && current.imported:
		limits, next, valid := assembler.text.limits(current.rest)
		if valid && assembler.text.expectClose(next, current.limit) {
			module.Imports[current.slot].Memory = limits
		}
	case current.kind == fieldMemory:
		assembler.memory(current)
	case current.kind == fieldGlobal && current.imported:
		globalType, next, valid := assembler.globalType(current.rest)
		if valid && assembler.text.expectClose(next, current.limit) {
			module.Imports[current.slot].Global = globalType
		}
	case current.kind == fieldGlobal:
		globalType, next, valid := assembler.globalType(current.rest)
		if valid {
			module.Globals[current.slot].Type = globalType
			module.Globals[current.slot].Initializer = assembler.expression(next, current.limit)
		}
	case current.kind == fieldExport:
		assembler.export(current)
	case current.kind == fieldStart:
		index, valid := assembler.text.index(current.rest, assembler.scope.functionNames, "function")
		if valid && assembler.text.expectClose(current.rest+1, current.limit) {
			module.Start = index
			module.HasStart = true
		}
	case current.kind == fieldElement:
		assembler.element(current)
	case current.kind == fieldData:
		assembler.data(current)
	}
}

func (assembler *assembler) tableType(position int) (wasm.TableType, int, bool) {
	limits, next, valid := assembler.text.limits(position)
	if !valid {
		return wasm.TableType{}, next, false
	}
	elementType, valid := assembler.text.referenceType(next)
	return wasm.TableType{Element: elementType, Limits: limits}, next + 1, valid
}

func (assembler *assembler) globalType(position int) (wasm.GlobalType, int, bool) {
	text := assembler.text
	if !text.opens(position, "mut") {
		valueType, valid := text.valueType(position)
		return wasm.GlobalType{Type: valueType}, position + 1, valid
	}
	limit := text.partnerOf(position)
	valueType, valid := text.valueType(position + 2)
	valid = valid && text.expectClose(position+3, limit)
	return wasm.GlobalType{Type: valueType, Mutable: true}, limit + 1, valid
}

func constantI32(value uint32) []byte {
	var body wasm.Body
	body.OpI32(wasm.OpI32Const, int32(value))
	return body.Bytes()
}

func (assembler *assembler) table(current *field) {
	text := assembler.text
	table := &assembler.module.Tables[current.slot]
	if current.segmentSlot == noSlot {
		tableType, next, valid := assembler.tableType(current.rest)
		if valid && text.expectClose(next, current.limit) {
			table.Type = tableType
		}
		return
	}
	// (table reftype (elem ...)) defines a table exactly as large as its inline element segment.
	elementType, valid := text.referenceType(current.rest)
	if !valid {
		return
	}
	elementsOpen := current.rest + 1
	elementsLimit := text.partnerOf(elementsOpen)
	element := &assembler.module.Elements[current.segmentSlot]
	element.Mode = wasm.SegmentActive
	element.TableIndex = current.index
	element.Offset = constantI32(0)
	element.Type = elementType
	startsWithExpression := text.kindAt(elementsOpen+2) == tokenOpen
	if startsWithExpression {
		assembler.elementExpressions(elementsOpen+2, elementsLimit, element)
	} else {
		assembler.elementFunctions(elementsOpen+2, elementsLimit, element)
	}
	text.expectClose(elementsLimit+1, current.limit)
	count := uint32(len(element.FunctionIndices) + len(element.Expressions))
	table.Type = wasm.TableType{Element: elementType, Limits: wasm.Limits{Minimum: count, Maximum: count, HasMaximum: true}}
}

func (assembler *assembler) elementFunctions(position int, limit int, element *wasm.Element) {
	for ; position < limit; position++ {
		index, valid := assembler.text.index(position, assembler.scope.functionNames, "function")
		if !valid {
			return
		}
		element.FunctionIndices = append(element.FunctionIndices, index)
	}
}

// elementExpressions reads items written as (item instruction*) or as one folded instruction.
func (assembler *assembler) elementExpressions(position int, limit int, element *wasm.Element) {
	text := assembler.text
	element.UsesExpressions = true
	for position < limit {
		if text.kindAt(position) != tokenOpen {
			text.expected(position, "an element expression")
			return
		}
		itemLimit := text.partnerOf(position)
		if text.opens(position, "item") {
			element.Expressions = append(element.Expressions, assembler.expression(position+2, itemLimit))
		} else {
			element.Expressions = append(element.Expressions, assembler.foldedExpression(position))
		}
		position = itemLimit + 1
	}
}

// offset reads (offset instruction*) or one folded instruction and returns the position after it.
func (assembler *assembler) offset(position int) ([]byte, int, bool) {
	text := assembler.text
	if text.kindAt(position) != tokenOpen {
		text.expected(position, "an offset expression")
		return nil, position, false
	}
	limit := text.partnerOf(position)
	if text.opens(position, "offset") {
		return assembler.expression(position+2, limit), limit + 1, true
	}
	return assembler.foldedExpression(position), limit + 1, true
}

func (assembler *assembler) element(current *field) {
	text := assembler.text
	element := &assembler.module.Elements[current.slot]
	position := current.rest
	switch {
	case text.isKeyword(position, "declare"):
		element.Mode = wasm.SegmentDeclarative
		position++
	case text.kindAt(position) == tokenOpen:
		element.Mode = wasm.SegmentActive
		if text.opens(position, "table") {
			tableLimit := text.partnerOf(position)
			index, valid := text.index(position+2, assembler.scope.tableNames, "table")
			if !valid || !text.expectClose(position+3, tableLimit) {
				return
			}
			element.TableIndex = index
			position = tableLimit + 1
		}
		var valid bool
		element.Offset, position, valid = assembler.offset(position)
		if !valid {
			return
		}
	default:
		element.Mode = wasm.SegmentPassive
	}

	element.Type = wasm.FunctionReference
	switch {
	case text.isKeyword(position, "func"):
		assembler.elementFunctions(position+1, current.limit, element)
	case text.isKeyword(position, "funcref") || text.isKeyword(position, "externref"):
		element.Type, _ = text.referenceType(position)
		assembler.elementExpressions(position+1, current.limit, element)
	default:
		assembler.elementFunctions(position, current.limit, element)
	}
}

func (assembler *assembler) textBytes(position int, limit int) ([]byte, bool) {
	text := assembler.text
	var bytes []byte
	for ; position < limit; position++ {
		if text.kindAt(position) != tokenText {
			text.expected(position, "a string")
			return bytes, false
		}
		bytes = appendDecodedText(bytes, text.bytesAt(position))
	}
	return bytes, true
}

func (assembler *assembler) data(current *field) {
	text := assembler.text
	segment := &assembler.module.Data[current.slot]
	position := current.rest
	segment.Mode = wasm.SegmentPassive
	if text.kindAt(position) == tokenOpen {
		segment.Mode = wasm.SegmentActive
		if text.opens(position, "memory") {
			memoryLimit := text.partnerOf(position)
			index, valid := text.index(position+2, assembler.scope.memoryNames, "memory")
			if !valid || !text.expectClose(position+3, memoryLimit) {
				return
			}
			segment.MemoryIndex = index
			position = memoryLimit + 1
		}
		var valid bool
		segment.Offset, position, valid = assembler.offset(position)
		if !valid {
			return
		}
	}
	segment.Bytes, _ = assembler.textBytes(position, current.limit)
}

func (assembler *assembler) memory(current *field) {
	text := assembler.text
	memory := &assembler.module.Memories[current.slot]
	if current.segmentSlot == noSlot {
		limits, next, valid := text.limits(current.rest)
		if valid && text.expectClose(next, current.limit) {
			memory.Limits = limits
		}
		return
	}
	// (memory (data ...)) defines a memory exactly as large as its inline data, in whole pages.
	dataLimit := text.partnerOf(current.rest)
	segment := &assembler.module.Data[current.segmentSlot]
	segment.Mode = wasm.SegmentActive
	segment.MemoryIndex = current.index
	segment.Offset = constantI32(0)
	segment.Bytes, _ = assembler.textBytes(current.rest+2, dataLimit)
	text.expectClose(dataLimit+1, current.limit)
	pages := uint32((uint64(len(segment.Bytes)) + wasmPageSize - 1) / wasmPageSize)
	memory.Limits = wasm.Limits{Minimum: pages, Maximum: pages, HasMaximum: true}
}

func (assembler *assembler) export(current *field) {
	text := assembler.text
	name, valid := text.name(current.rest)
	if !valid {
		return
	}
	position := current.rest + 1
	isDescription := text.kindAt(position) == tokenOpen && text.kindAt(position+1) == tokenKeyword
	if !isDescription {
		text.expected(position, "an export description such as \"(func\"")
		return
	}
	kind, known := externalKindNamed(text.bytesAt(position + 1))
	if !known {
		text.expected(position+1, "func, table, memory or global")
		return
	}
	names, what := assembler.scope.namesOf(kind)
	descriptionLimit := text.partnerOf(position)
	index, valid := text.index(position+2, names, what)
	if valid && text.expectClose(position+3, descriptionLimit) && text.expectClose(descriptionLimit+1, current.limit) {
		assembler.module.Exports[current.slot] = wasm.Export{Name: name, Kind: kind, Index: index}
	}
}
