package wat

import (
	"github.com/multteog/cupbokki/internal/wasm"
)

type fieldKind uint8

const (
	fieldFunction fieldKind = iota
	fieldTable
	fieldMemory
	fieldGlobal
	fieldExport
	fieldStart
	fieldElement
	fieldData
)

const noSlot = -1

// field is one module field whose index and name are fixed but whose content is not read yet.
// rest is the first unread token and limit the closing parenthesis that ends the content.
// slot is the position the result takes in its slice of the module (Imports for an import).
// segmentSlot is the element or data segment an inline (elem ...) or (data ...) fills.
type field struct {
	kind        fieldKind
	imported    bool
	rest        int
	limit       int
	slot        int
	segmentSlot int
	index       uint32
}

// moduleScope holds what every function body needs to look up. The scan fills it; after that
// it is only read while bodies are encoded in parallel. The sequential last stage then adds the
// implicit types to types and typeIndexBySignature.
type moduleScope struct {
	types             []wasm.FunctionType
	explicitTypeCount int
	// acceptsImplicitTypesByNumber is false while workers run and true in the sequential stage.
	acceptsImplicitTypesByNumber bool
	typeIndexBySignature         map[string]uint32
	typeNames                    map[string]uint32
	functionNames                map[string]uint32
	tableNames                   map[string]uint32
	memoryNames                  map[string]uint32
	globalNames                  map[string]uint32
	elementNames                 map[string]uint32
	dataNames                    map[string]uint32
}

func newModuleScope() *moduleScope {
	return &moduleScope{
		typeIndexBySignature: map[string]uint32{},
		typeNames:            map[string]uint32{},
		functionNames:        map[string]uint32{},
		tableNames:           map[string]uint32{},
		memoryNames:          map[string]uint32{},
		globalNames:          map[string]uint32{},
		elementNames:         map[string]uint32{},
		dataNames:            map[string]uint32{},
	}
}

func signatureKey(signature wasm.FunctionType) string {
	key := make([]byte, 0, len(signature.Parameters)+len(signature.Results)+1)
	for _, parameter := range signature.Parameters {
		key = append(key, byte(parameter))
	}
	key = append(key, 0)
	for _, result := range signature.Results {
		key = append(key, byte(result))
	}
	return string(key)
}

// moduleScanner walks the top-level fields once, in order, and fixes every index and name.
type moduleScanner struct {
	text           *sourceText
	scope          *moduleScope
	module         *wasm.Module
	fields         []field
	functionFields []int
	indexCounts    [4]uint32
	sawDefinition  bool
	sawStart       bool
}

func scanModule(text *sourceText) *moduleScanner {
	scanner := &moduleScanner{text: text, scope: newModuleScope(), module: &wasm.Module{}}
	position := 0
	limit := len(text.tokens) - 1
	if text.opens(0, "module") {
		limit = text.partnerOf(0)
		position = 2
		if text.kindAt(position) == tokenIdentifier {
			scanner.module.Identifier = string(text.bytesAt(position)[1:])
			position++
		}
		if text.kindAt(limit+1) != tokenEnd {
			text.report(CodeUnexpectedToken, limit+1, "unexpected "+text.describe(limit+1)+" after the module")
		}
	}
	for position < limit {
		if text.kindAt(position) != tokenOpen {
			text.expected(position, "a module field")
			position++
			continue
		}
		scanner.field(position)
		position = text.partnerOf(position) + 1
	}
	scope := scanner.scope
	scope.explicitTypeCount = len(scope.types)
	for index := range scope.types {
		key := signatureKey(scope.types[index])
		_, taken := scope.typeIndexBySignature[key]
		if !taken {
			scope.typeIndexBySignature[key] = uint32(index)
		}
	}
	return scanner
}

func (scanner *moduleScanner) field(open int) {
	text := scanner.text
	limit := text.partnerOf(open)
	head := open + 1
	if text.kindAt(head) != tokenKeyword {
		text.expected(head, "a module field")
		return
	}
	switch string(text.bytesAt(head)) {
	case "type":
		scanner.typeField(open, limit)
	case "import":
		scanner.importField(open, limit)
	case "func":
		scanner.definition(open, limit, wasm.ExternalFunction)
	case "table":
		scanner.definition(open, limit, wasm.ExternalTable)
	case "memory":
		scanner.definition(open, limit, wasm.ExternalMemory)
	case "global":
		scanner.definition(open, limit, wasm.ExternalGlobal)
	case "export":
		scanner.fields = append(scanner.fields, field{kind: fieldExport, rest: open + 2, limit: limit, slot: len(scanner.module.Exports), segmentSlot: noSlot})
		scanner.module.Exports = append(scanner.module.Exports, wasm.Export{})
	case "start":
		if scanner.sawStart {
			text.report(CodeMultipleStart, head, "a module can have only one start function")
			return
		}
		scanner.sawStart = true
		scanner.fields = append(scanner.fields, field{kind: fieldStart, rest: open + 2, limit: limit, segmentSlot: noSlot})
	case "elem":
		slot := len(scanner.module.Elements)
		identifier, rest := scanner.declare(open+2, scanner.scope.elementNames, uint32(slot), "element segment")
		scanner.module.Elements = append(scanner.module.Elements, wasm.Element{Identifier: identifier})
		scanner.fields = append(scanner.fields, field{kind: fieldElement, rest: rest, limit: limit, slot: slot, segmentSlot: noSlot})
	case "data":
		slot := len(scanner.module.Data)
		identifier, rest := scanner.declare(open+2, scanner.scope.dataNames, uint32(slot), "data segment")
		scanner.module.Data = append(scanner.module.Data, wasm.DataSegment{Identifier: identifier})
		scanner.fields = append(scanner.fields, field{kind: fieldData, rest: rest, limit: limit, slot: slot, segmentSlot: noSlot})
	default:
		text.reportWithHelp(CodeUnknownField, head, "unknown module field "+text.describe(head),
			"a module field is one of type, import, func, table, memory, global, export, start, elem or data")
	}
}

// declare reads an optional $name at position and binds it to index.
// It returns the name without "$" and the position after it.
func (scanner *moduleScanner) declare(position int, names map[string]uint32, index uint32, what string) (string, int) {
	text := scanner.text
	if text.kindAt(position) != tokenIdentifier {
		return "", position
	}
	identifier := string(text.bytesAt(position)[1:])
	_, taken := names[identifier]
	if taken {
		text.report(CodeDuplicateName, position, "the "+what+" name $"+identifier+" is already used")
	} else {
		names[identifier] = index
	}
	return identifier, position + 1
}

func (scanner *moduleScanner) typeField(open int, limit int) {
	text := scanner.text
	scope := scanner.scope
	_, position := scanner.declare(open+2, scope.typeNames, uint32(len(scope.types)), "type")
	var signature wasm.FunctionType
	if text.opens(position, "func") {
		functionLimit := text.partnerOf(position)
		clauses := readSignature(text, position+2, nil, true)
		signature = clauses.signature
		if clauses.valid && text.expectClose(clauses.next, functionLimit) {
			text.expectClose(functionLimit+1, limit)
		}
	} else {
		text.expected(position, "\"(func\"")
	}
	// The type is added even when it is wrong, so later indices stay what the author meant.
	scope.types = append(scope.types, signature)
}

func externalKindNamed(word []byte) (wasm.ExternalKind, bool) {
	switch string(word) {
	case "func":
		return wasm.ExternalFunction, true
	case "table":
		return wasm.ExternalTable, true
	case "memory":
		return wasm.ExternalMemory, true
	case "global":
		return wasm.ExternalGlobal, true
	}
	return 0, false
}

// namesOf returns the names of one index space and the word messages call its items.
func (scope *moduleScope) namesOf(kind wasm.ExternalKind) (map[string]uint32, string) {
	switch kind {
	case wasm.ExternalTable:
		return scope.tableNames, "table"
	case wasm.ExternalMemory:
		return scope.memoryNames, "memory"
	case wasm.ExternalGlobal:
		return scope.globalNames, "global"
	}
	return scope.functionNames, "function"
}

func fieldKindOf(kind wasm.ExternalKind) fieldKind {
	switch kind {
	case wasm.ExternalTable:
		return fieldTable
	case wasm.ExternalMemory:
		return fieldMemory
	case wasm.ExternalGlobal:
		return fieldGlobal
	}
	return fieldFunction
}

// importNames reads the two strings of an import and returns the position after them.
func (scanner *moduleScanner) importNames(position int) (string, string, int) {
	text := scanner.text
	moduleName, moduleNameValid := text.name(position)
	if !moduleNameValid {
		return "", "", position
	}
	itemName, itemNameValid := text.name(position + 1)
	if !itemNameValid {
		return moduleName, "", position + 1
	}
	return moduleName, itemName, position + 2
}

func (scanner *moduleScanner) importField(open int, limit int) {
	text := scanner.text
	moduleName, itemName, position := scanner.importNames(open + 2)
	if position != open+4 {
		return
	}
	isDescription := text.kindAt(position) == tokenOpen && text.kindAt(position+1) == tokenKeyword
	if !isDescription {
		text.expected(position, "an import description such as \"(func\"")
		return
	}
	kind, known := externalKindNamed(text.bytesAt(position + 1))
	if !known {
		text.expected(position+1, "func, table, memory or global")
		return
	}
	descriptionLimit := text.partnerOf(position)
	text.expectClose(descriptionLimit+1, limit)
	names, what := scanner.scope.namesOf(kind)
	identifier, rest := scanner.declare(position+2, names, scanner.indexCounts[kind], what)
	scanner.addImport(open+1, kind, wasm.Import{Module: moduleName, Name: itemName, Kind: kind, Identifier: identifier}, rest, descriptionLimit)
}

func (scanner *moduleScanner) addImport(reportPosition int, kind wasm.ExternalKind, imported wasm.Import, rest int, limit int) {
	if scanner.sawDefinition {
		scanner.text.reportWithHelp(CodeImportAfterDefinition, reportPosition, "an import cannot come after a function, table, memory or global definition",
			"move every import above the first definition")
	}
	scanner.indexCounts[kind]++
	scanner.fields = append(scanner.fields, field{kind: fieldKindOf(kind), imported: true, rest: rest, limit: limit, slot: len(scanner.module.Imports), segmentSlot: noSlot})
	scanner.module.Imports = append(scanner.module.Imports, imported)
}

// definition scans a func, table, memory or global field, including the inline export and
// import abbreviations.
func (scanner *moduleScanner) definition(open int, limit int, kind wasm.ExternalKind) {
	text := scanner.text
	module := scanner.module
	names, what := scanner.scope.namesOf(kind)
	index := scanner.indexCounts[kind]
	identifier, position := scanner.declare(open+2, names, index, what)

	for text.opens(position, "export") {
		exportLimit := text.partnerOf(position)
		name, valid := text.name(position + 2)
		if valid && text.expectClose(position+3, exportLimit) {
			module.Exports = append(module.Exports, wasm.Export{Name: name, Kind: kind, Index: index})
		}
		position = exportLimit + 1
	}

	if text.opens(position, "import") {
		importLimit := text.partnerOf(position)
		moduleName, itemName, afterNames := scanner.importNames(position + 2)
		if afterNames == position+4 {
			text.expectClose(afterNames, importLimit)
		}
		scanner.addImport(position+1, kind, wasm.Import{Module: moduleName, Name: itemName, Kind: kind, Identifier: identifier}, importLimit+1, limit)
		return
	}

	scanner.sawDefinition = true
	scanner.indexCounts[kind]++
	current := field{kind: fieldKindOf(kind), rest: position, limit: limit, segmentSlot: noSlot, index: index}
	switch kind {
	case wasm.ExternalFunction:
		current.slot = len(module.Functions)
		module.Functions = append(module.Functions, wasm.Function{Identifier: identifier})
		scanner.functionFields = append(scanner.functionFields, len(scanner.fields))
	case wasm.ExternalTable:
		current.slot = len(module.Tables)
		module.Tables = append(module.Tables, wasm.Table{Identifier: identifier})
		hasInlineElements := text.kindAt(position) == tokenKeyword && text.opens(position+1, "elem")
		if hasInlineElements {
			current.segmentSlot = len(module.Elements)
			module.Elements = append(module.Elements, wasm.Element{})
		}
	case wasm.ExternalMemory:
		current.slot = len(module.Memories)
		module.Memories = append(module.Memories, wasm.Memory{Identifier: identifier})
		if text.opens(position, "data") {
			current.segmentSlot = len(module.Data)
			module.Data = append(module.Data, wasm.DataSegment{})
		}
	case wasm.ExternalGlobal:
		current.slot = len(module.Globals)
		module.Globals = append(module.Globals, wasm.Global{Identifier: identifier})
	}
	scanner.fields = append(scanner.fields, current)
}
