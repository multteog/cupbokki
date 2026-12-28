package wat

import (
	"strconv"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

const (
	fieldIndentation  = "  "
	bodyIndentation   = "    "
	blockIndentation  = "  "
	hexadecimalDigits = "0123456789abcdef"
)

// printer holds the names the text may use. It is only read while functions are printed in parallel.
type printer struct {
	module                *wasm.Module
	importedFunctionCount int
	functionNames         []string
	tableNames            []string
	memoryNames           []string
	globalNames           []string
	elementNames          []string
	dataNames             []string
}

func isPrintableIdentifier(identifier string) bool {
	for position := 0; position < len(identifier); position++ {
		if !isIdentifierCharacter(identifier[position]) {
			return false
		}
	}
	return identifier != ""
}

// uniqueNames keeps the identifiers the text format can spell and makes repeated ones distinct.
// An entry is "" when the item has to be referred to by its number.
func uniqueNames(identifiers []string) []string {
	names := make([]string, len(identifiers))
	used := make(map[string]bool, len(identifiers))
	for position, identifier := range identifiers {
		if !isPrintableIdentifier(identifier) {
			continue
		}
		candidate := identifier
		for attempt := 1; used[candidate]; attempt++ {
			candidate = identifier + "_" + strconv.Itoa(attempt)
		}
		used[candidate] = true
		names[position] = candidate
	}
	return names
}

func newPrinter(module *wasm.Module) *printer {
	identifiers := [4][]string{}
	for position := range module.Imports {
		imported := &module.Imports[position]
		if imported.Kind <= wasm.ExternalGlobal {
			identifiers[imported.Kind] = append(identifiers[imported.Kind], imported.Identifier)
		}
	}
	for position := range module.Functions {
		identifiers[wasm.ExternalFunction] = append(identifiers[wasm.ExternalFunction], module.Functions[position].Identifier)
	}
	for position := range module.Tables {
		identifiers[wasm.ExternalTable] = append(identifiers[wasm.ExternalTable], module.Tables[position].Identifier)
	}
	for position := range module.Memories {
		identifiers[wasm.ExternalMemory] = append(identifiers[wasm.ExternalMemory], module.Memories[position].Identifier)
	}
	for position := range module.Globals {
		identifiers[wasm.ExternalGlobal] = append(identifiers[wasm.ExternalGlobal], module.Globals[position].Identifier)
	}
	elementIdentifiers := make([]string, len(module.Elements))
	for position := range module.Elements {
		elementIdentifiers[position] = module.Elements[position].Identifier
	}
	dataIdentifiers := make([]string, len(module.Data))
	for position := range module.Data {
		dataIdentifiers[position] = module.Data[position].Identifier
	}
	return &printer{
		module:                module,
		importedFunctionCount: module.ImportCount(wasm.ExternalFunction),
		functionNames:         uniqueNames(identifiers[wasm.ExternalFunction]),
		tableNames:            uniqueNames(identifiers[wasm.ExternalTable]),
		memoryNames:           uniqueNames(identifiers[wasm.ExternalMemory]),
		globalNames:           uniqueNames(identifiers[wasm.ExternalGlobal]),
		elementNames:          uniqueNames(elementIdentifiers),
		dataNames:             uniqueNames(dataIdentifiers),
	}
}

func appendUnsigned(destination []byte, value uint64) []byte {
	return strconv.AppendUint(destination, value, 10)
}

// appendReference writes " $name" when the item has a usable name and " index" otherwise.
func appendReference(destination []byte, names []string, index uint32) []byte {
	destination = append(destination, ' ')
	hasName := int64(index) < int64(len(names)) && names[index] != ""
	if hasName {
		destination = append(destination, '$')
		return append(destination, names[index]...)
	}
	return appendUnsigned(destination, uint64(index))
}

// appendDeclaredName writes " $name" when there is one, then the index as a comment.
func appendDeclaredName(destination []byte, names []string, index int) []byte {
	hasName := index < len(names) && names[index] != ""
	if hasName {
		destination = append(destination, ' ', '$')
		destination = append(destination, names[index]...)
	}
	destination = append(destination, " (;"...)
	destination = appendUnsigned(destination, uint64(index))
	return append(destination, ";)"...)
}

func appendQuoted(destination []byte, content []byte) []byte {
	destination = append(destination, '"')
	for _, character := range content {
		isPlain := character >= 0x20 && character < 0x7F && character != '"' && character != '\\'
		if isPlain {
			destination = append(destination, character)
			continue
		}
		destination = append(destination, '\\', hexadecimalDigits[character>>4], hexadecimalDigits[character&0x0F])
	}
	return append(destination, '"')
}

func appendValueTypes(destination []byte, types []wasm.ValueType) []byte {
	for _, valueType := range types {
		destination = append(destination, ' ')
		destination = append(destination, valueType.Name()...)
	}
	return destination
}

// appendNamedTypes writes " (param $a i32) (param i64 f32)": one clause per named entry and one
// clause per run of unnamed entries. names may be shorter than types.
func appendNamedTypes(destination []byte, clause string, types []wasm.ValueType, names []string, separator string) []byte {
	nameOf := func(position int) string {
		if position < len(names) {
			return names[position]
		}
		return ""
	}
	for position := 0; position < len(types); {
		destination = append(destination, separator...)
		destination = append(destination, '(')
		destination = append(destination, clause...)
		if nameOf(position) != "" {
			destination = append(destination, ' ', '$')
			destination = append(destination, nameOf(position)...)
			destination = appendValueTypes(destination, types[position:position+1])
			position++
		} else {
			runEnd := position + 1
			for runEnd < len(types) && nameOf(runEnd) == "" {
				runEnd++
			}
			destination = appendValueTypes(destination, types[position:runEnd])
			position = runEnd
		}
		destination = append(destination, ')')
	}
	return destination
}

func appendLimits(destination []byte, limits wasm.Limits) []byte {
	destination = append(destination, ' ')
	destination = appendUnsigned(destination, uint64(limits.Minimum))
	if limits.HasMaximum {
		destination = append(destination, ' ')
		destination = appendUnsigned(destination, uint64(limits.Maximum))
	}
	return destination
}

func appendTableType(destination []byte, tableType wasm.TableType) []byte {
	destination = appendLimits(destination, tableType.Limits)
	destination = append(destination, ' ')
	return append(destination, tableType.Element.Name()...)
}

func appendGlobalType(destination []byte, globalType wasm.GlobalType) []byte {
	if !globalType.Mutable {
		return appendValueTypes(destination, []wasm.ValueType{globalType.Type})
	}
	destination = append(destination, " (mut"...)
	destination = appendValueTypes(destination, []wasm.ValueType{globalType.Type})
	return append(destination, ')')
}

func appendTypeUse(destination []byte, typeIndex uint32) []byte {
	destination = append(destination, " (type "...)
	destination = appendUnsigned(destination, uint64(typeIndex))
	return append(destination, ')')
}

func externalKindName(kind wasm.ExternalKind) string {
	switch kind {
	case wasm.ExternalTable:
		return "table"
	case wasm.ExternalMemory:
		return "memory"
	case wasm.ExternalGlobal:
		return "global"
	}
	return "func"
}

func (printer *printer) namesOf(kind wasm.ExternalKind) []string {
	switch kind {
	case wasm.ExternalTable:
		return printer.tableNames
	case wasm.ExternalMemory:
		return printer.memoryNames
	case wasm.ExternalGlobal:
		return printer.globalNames
	}
	return printer.functionNames
}

func printModule(module *wasm.Module, pool *parallel.Pool) []byte {
	if module == nil {
		return nil
	}
	printer := newPrinter(module)
	functions := make([][]byte, len(module.Functions))
	pool.Each(len(functions), func(position int) {
		functions[position] = printer.function(position)
	})

	length := 256
	for _, function := range functions {
		length += len(function)
	}
	for position := range module.Data {
		length += 4*len(module.Data[position].Bytes) + 64
	}
	output := make([]byte, 0, length)
	output = append(output, "(module"...)
	if isPrintableIdentifier(module.Identifier) {
		output = append(output, ' ', '$')
		output = append(output, module.Identifier...)
	}
	output = append(output, '\n')
	output = printer.appendTypes(output)
	output = printer.appendImports(output)
	for _, function := range functions {
		output = append(output, function...)
	}
	output = printer.appendDefinitions(output)
	output = printer.appendExports(output)
	for position := range module.Elements {
		output = printer.appendElement(output, position)
	}
	for position := range module.Data {
		output = printer.appendData(output, position)
	}
	return append(output, ")\n"...)
}

func (printer *printer) appendTypes(output []byte) []byte {
	for position := range printer.module.Types {
		functionType := &printer.module.Types[position]
		output = append(output, fieldIndentation+"(type"...)
		output = appendDeclaredName(output, nil, position)
		output = append(output, " (func"...)
		output = appendNamedTypes(output, "param", functionType.Parameters, nil, " ")
		output = appendNamedTypes(output, "result", functionType.Results, nil, " ")
		output = append(output, "))\n"...)
	}
	return output
}

func (printer *printer) appendImports(output []byte) []byte {
	var indices [4]int
	for position := range printer.module.Imports {
		imported := &printer.module.Imports[position]
		output = append(output, fieldIndentation+"(import "...)
		output = appendQuoted(output, []byte(imported.Module))
		output = append(output, ' ')
		output = appendQuoted(output, []byte(imported.Name))
		output = append(output, " ("...)
		output = append(output, externalKindName(imported.Kind)...)
		if imported.Kind <= wasm.ExternalGlobal {
			output = appendDeclaredName(output, printer.namesOf(imported.Kind), indices[imported.Kind])
			indices[imported.Kind]++
		}
		switch imported.Kind {
		case wasm.ExternalTable:
			output = appendTableType(output, imported.Table)
		case wasm.ExternalMemory:
			output = appendLimits(output, imported.Memory)
		case wasm.ExternalGlobal:
			output = appendGlobalType(output, imported.Global)
		default:
			output = appendTypeUse(output, imported.TypeIndex)
		}
		output = append(output, "))\n"...)
	}
	return output
}

func (printer *printer) appendDefinitions(output []byte) []byte {
	module := printer.module
	importedTables := module.ImportCount(wasm.ExternalTable)
	for position := range module.Tables {
		output = append(output, fieldIndentation+"(table"...)
		output = appendDeclaredName(output, printer.tableNames, importedTables+position)
		output = appendTableType(output, module.Tables[position].Type)
		output = append(output, ")\n"...)
	}
	importedMemories := module.ImportCount(wasm.ExternalMemory)
	for position := range module.Memories {
		output = append(output, fieldIndentation+"(memory"...)
		output = appendDeclaredName(output, printer.memoryNames, importedMemories+position)
		output = appendLimits(output, module.Memories[position].Limits)
		output = append(output, ")\n"...)
	}
	importedGlobals := module.ImportCount(wasm.ExternalGlobal)
	for position := range module.Globals {
		output = append(output, fieldIndentation+"(global"...)
		output = appendDeclaredName(output, printer.globalNames, importedGlobals+position)
		output = appendGlobalType(output, module.Globals[position].Type)
		output = printer.appendExpression(output, module.Globals[position].Initializer, "")
		output = append(output, ")\n"...)
	}
	return output
}

func (printer *printer) appendExports(output []byte) []byte {
	module := printer.module
	for position := range module.Exports {
		export := &module.Exports[position]
		output = append(output, fieldIndentation+"(export "...)
		output = appendQuoted(output, []byte(export.Name))
		output = append(output, " ("...)
		output = append(output, externalKindName(export.Kind)...)
		output = appendReference(output, printer.namesOf(export.Kind), export.Index)
		output = append(output, "))\n"...)
	}
	if module.HasStart {
		output = append(output, fieldIndentation+"(start"...)
		output = appendReference(output, printer.functionNames, module.Start)
		output = append(output, ")\n"...)
	}
	return output
}

func (printer *printer) appendElement(output []byte, position int) []byte {
	element := &printer.module.Elements[position]
	output = append(output, fieldIndentation+"(elem"...)
	output = appendDeclaredName(output, printer.elementNames, position)
	switch element.Mode {
	case wasm.SegmentDeclarative:
		output = append(output, " declare"...)
	case wasm.SegmentActive:
		if element.TableIndex != 0 {
			output = append(output, " (table"...)
			output = appendReference(output, printer.tableNames, element.TableIndex)
			output = append(output, ')')
		}
		output = printer.appendExpression(output, element.Offset, "offset")
	}
	if !element.UsesExpressions {
		output = append(output, " func"...)
		for _, functionIndex := range element.FunctionIndices {
			output = appendReference(output, printer.functionNames, functionIndex)
		}
		return append(output, ")\n"...)
	}
	elementType := element.Type
	if elementType == 0 {
		elementType = wasm.FunctionReference
	}
	output = appendValueTypes(output, []wasm.ValueType{elementType})
	for _, expression := range element.Expressions {
		output = printer.appendExpression(output, expression, "item")
	}
	return append(output, ")\n"...)
}

func (printer *printer) appendData(output []byte, position int) []byte {
	segment := &printer.module.Data[position]
	output = append(output, fieldIndentation+"(data"...)
	output = appendDeclaredName(output, printer.dataNames, position)
	if segment.Mode == wasm.SegmentActive {
		if segment.MemoryIndex != 0 {
			output = append(output, " (memory"...)
			output = appendReference(output, printer.memoryNames, segment.MemoryIndex)
			output = append(output, ')')
		}
		output = printer.appendExpression(output, segment.Offset, "offset")
	}
	output = append(output, ' ')
	output = appendQuoted(output, segment.Bytes)
	return append(output, ")\n"...)
}
