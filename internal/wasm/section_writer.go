package wasm

import (
	"github.com/multteog/cupbokki/internal/binary"
	"github.com/multteog/cupbokki/internal/parallel"
)

const (
	sectionCustom    byte = 0
	sectionType      byte = 1
	sectionImport    byte = 2
	sectionFunction  byte = 3
	sectionTable     byte = 4
	sectionMemory    byte = 5
	sectionGlobal    byte = 6
	sectionExport    byte = 7
	sectionStart     byte = 8
	sectionElement   byte = 9
	sectionCode      byte = 10
	sectionData      byte = 11
	sectionDataCount byte = 12
)

const (
	functionTypeMarker  byte = 0x60
	endOfExpression     byte = 0x0B
	elementKindFunction byte = 0x00
)

// Bits of the flag that starts an element segment in the binary format.
const (
	elementFlagPassiveOrDeclarative uint64 = 1
	elementFlagExplicitTable        uint64 = 2
	elementFlagDeclarative          uint64 = 2
	elementFlagExpressions          uint64 = 4
)

const (
	dataFlagActive         uint64 = 0
	dataFlagPassive        uint64 = 1
	dataFlagExplicitMemory uint64 = 2
)

// namesDataSegment tells whether any function body contains memory.init or data.drop.
// A body that cannot be decoded counts as one that does.
func namesDataSegment(functions []Function) bool {
	for index := range functions {
		code := functions[index].Code
		for offset := 0; offset < len(code); {
			decoded, next, isWellFormed := Decode(code, offset)
			if !isWellFormed || decoded.Opcode == OpMemoryInit || decoded.Opcode == OpDataDrop {
				return true
			}
			offset = next
		}
	}
	return false
}

// Encode turns the module into the bytes of a .wasm file.
// Function bodies are encoded on the pool; the result does not depend on the number of workers.
// Existing custom sections are preserved regardless of the Names option.
// For decoded modules, name and branch hint references follow surviving items.
// Encoding does not mutate the input. A dangling reference after an edit
// returns nil. Use EncodeChecked for the error.
func Encode(module *Module, options EncodeOptions, pool *parallel.Pool) []byte {
	content, _ := EncodeChecked(module, options, pool)
	return content
}

// EncodeChecked resolves references and reports edit errors before encoding.
// Call Validate separately to check the module's types and semantics.
func EncodeChecked(module *Module, options EncodeOptions, pool *parallel.Pool) ([]byte, error) {
	module, failure := module.ResolveReferences(pool)
	if failure != nil {
		return nil, failure
	}
	content := encodeStandardSections(module, pool)
	if len(module.CustomSections) != 0 || len(module.alternateSections) != 0 {
		content = module.restoreLayout(content)
	}
	if options.Names && !module.hasNameSection() {
		output := binary.Writer{Bytes: content}
		writeNameSection(&output, &binary.Writer{}, module)
		content = output.Bytes
	}
	return content, nil
}

func encodeStandardSections(module *Module, pool *parallel.Pool) []byte {
	bodies := encodeFunctionBodies(module.Functions, pool)

	output := &binary.Writer{Bytes: make([]byte, 0, estimatedModuleLength(module, bodies))}
	output.Raw([]byte{0x00, 0x61, 0x73, 0x6D, 0x01, 0x00, 0x00, 0x00})
	scratch := &binary.Writer{}

	writeVectorSection(output, scratch, sectionType, len(module.Types), func(position int) {
		writeFunctionType(scratch, &module.Types[position])
	})
	writeVectorSection(output, scratch, sectionImport, len(module.Imports), func(position int) {
		writeImport(scratch, &module.Imports[position])
	})
	writeVectorSection(output, scratch, sectionFunction, len(module.Functions), func(position int) {
		scratch.Unsigned(uint64(module.Functions[position].TypeIndex))
	})
	writeVectorSection(output, scratch, sectionTable, len(module.Tables), func(position int) {
		writeTableType(scratch, module.Tables[position].Type)
	})
	writeVectorSection(output, scratch, sectionMemory, len(module.Memories), func(position int) {
		writeLimits(scratch, module.Memories[position].Limits)
	})
	writeVectorSection(output, scratch, sectionGlobal, len(module.Globals), func(position int) {
		global := &module.Globals[position]
		writeGlobalType(scratch, global.Type)
		writeExpression(scratch, global.Initializer)
	})
	writeVectorSection(output, scratch, sectionExport, len(module.Exports), func(position int) {
		export := &module.Exports[position]
		scratch.Name(export.Name)
		scratch.Byte(byte(export.Kind))
		scratch.Unsigned(uint64(export.Index))
	})
	if module.HasStart {
		scratch.Reset()
		scratch.Unsigned(uint64(module.Start))
		writeSection(output, sectionStart, scratch.Bytes)
	}
	writeVectorSection(output, scratch, sectionElement, len(module.Elements), func(position int) {
		writeElement(scratch, &module.Elements[position])
	})
	if module.explicitDataCount || (len(module.Data) > 0 && namesDataSegment(module.Functions)) {
		scratch.Reset()
		scratch.Unsigned(uint64(len(module.Data)))
		writeSection(output, sectionDataCount, scratch.Bytes)
	}
	writeCodeSection(output, bodies)
	writeVectorSection(output, scratch, sectionData, len(module.Data), func(position int) {
		writeDataSegment(scratch, &module.Data[position])
	})
	return output.Bytes
}

func estimatedModuleLength(module *Module, bodies [][]byte) int {
	length := 1024
	for _, body := range bodies {
		length += len(body)
	}
	for position := range module.Data {
		length += len(module.Data[position].Bytes) + 16
	}
	length += 16 * (len(module.Types) + len(module.Functions) + len(module.Globals))
	length += 64 * (len(module.Imports) + len(module.Exports) + len(module.Elements))
	return length
}

func writeSection(output *binary.Writer, identifier byte, content []byte) {
	output.Byte(identifier)
	output.Sized(content)
}

// writeVectorSection writes a section that is a vector of items, or nothing when there are no items.
// writeItem appends item number position to scratch.
func writeVectorSection(output *binary.Writer, scratch *binary.Writer, identifier byte, itemCount int, writeItem func(position int)) {
	if itemCount == 0 {
		return
	}
	scratch.Reset()
	scratch.Unsigned(uint64(itemCount))
	for position := 0; position < itemCount; position++ {
		writeItem(position)
	}
	writeSection(output, identifier, scratch.Bytes)
}

func writeValueTypes(writer *binary.Writer, types []ValueType) {
	writer.Unsigned(uint64(len(types)))
	for _, valueType := range types {
		writer.Byte(byte(valueType))
	}
}

func writeFunctionType(writer *binary.Writer, functionType *FunctionType) {
	writer.Byte(functionTypeMarker)
	writeValueTypes(writer, functionType.Parameters)
	writeValueTypes(writer, functionType.Results)
}

func writeLimits(writer *binary.Writer, limits Limits) {
	if limits.HasMaximum {
		writer.Byte(0x01)
		writer.Unsigned(uint64(limits.Minimum))
		writer.Unsigned(uint64(limits.Maximum))
		return
	}
	writer.Byte(0x00)
	writer.Unsigned(uint64(limits.Minimum))
}

func writeTableType(writer *binary.Writer, tableType TableType) {
	writer.Byte(byte(tableType.Element))
	writeLimits(writer, tableType.Limits)
}

func writeGlobalType(writer *binary.Writer, globalType GlobalType) {
	writer.Byte(byte(globalType.Type))
	if globalType.Mutable {
		writer.Byte(0x01)
		return
	}
	writer.Byte(0x00)
}

func writeExpression(writer *binary.Writer, instructions []byte) {
	writer.Raw(instructions)
	writer.Byte(endOfExpression)
}

func writeImport(writer *binary.Writer, imported *Import) {
	writer.Name(imported.Module)
	writer.Name(imported.Name)
	writer.Byte(byte(imported.Kind))
	switch imported.Kind {
	case ExternalFunction:
		writer.Unsigned(uint64(imported.TypeIndex))
	case ExternalTable:
		writeTableType(writer, imported.Table)
	case ExternalMemory:
		writeLimits(writer, imported.Memory)
	case ExternalGlobal:
		writeGlobalType(writer, imported.Global)
	}
}

// writeElement picks one of the eight binary forms. The flag is a bit set:
// bit 0 passive or declarative, bit 1 explicit table index (active) or declarative, bit 2 expressions.
func writeElement(writer *binary.Writer, element *Element) {
	isActive := element.Mode == SegmentActive
	isFunctionReference := element.Type == FunctionReference || element.Type == 0
	// The short active forms imply table 0 and, with expressions, the type funcref.
	impliedTypeIsRight := isFunctionReference || !element.UsesExpressions
	needsExplicitTable := isActive && (element.TableIndex != 0 || !impliedTypeIsRight)

	var flag uint64
	if !isActive {
		flag |= elementFlagPassiveOrDeclarative
	}
	if element.Mode == SegmentDeclarative {
		flag |= elementFlagDeclarative
	}
	if needsExplicitTable {
		flag |= elementFlagExplicitTable
	}
	if element.UsesExpressions {
		flag |= elementFlagExpressions
	}
	writer.Unsigned(flag)

	if needsExplicitTable {
		writer.Unsigned(uint64(element.TableIndex))
	}
	if isActive {
		writeExpression(writer, element.Offset)
	}
	hasKindOrType := !isActive || needsExplicitTable
	if hasKindOrType {
		writer.Byte(elementKindOrType(element, isFunctionReference))
	}

	if element.UsesExpressions {
		writer.Unsigned(uint64(len(element.Expressions)))
		for _, expression := range element.Expressions {
			writeExpression(writer, expression)
		}
		return
	}
	writer.Unsigned(uint64(len(element.FunctionIndices)))
	for _, functionIndex := range element.FunctionIndices {
		writer.Unsigned(uint64(functionIndex))
	}
}

func elementKindOrType(element *Element, isFunctionReference bool) byte {
	if !element.UsesExpressions {
		return elementKindFunction
	}
	if isFunctionReference {
		return byte(FunctionReference)
	}
	return byte(element.Type)
}

func writeDataSegment(writer *binary.Writer, segment *DataSegment) {
	isActive := segment.Mode == SegmentActive
	switch {
	case !isActive:
		writer.Unsigned(dataFlagPassive)
	case segment.MemoryIndex != 0:
		writer.Unsigned(dataFlagExplicitMemory)
		writer.Unsigned(uint64(segment.MemoryIndex))
	default:
		writer.Unsigned(dataFlagActive)
	}
	if isActive {
		writeExpression(writer, segment.Offset)
	}
	writer.Sized(segment.Bytes)
}

// encodeFunctionBodies returns, for every function, its complete code section entry:
// byte size, local declarations, instructions and the final end.
func encodeFunctionBodies(functions []Function, pool *parallel.Pool) [][]byte {
	bodies := make([][]byte, len(functions))
	pool.Each(len(functions), func(position int) {
		bodies[position] = encodeFunctionBody(&functions[position])
	})
	return bodies
}

func encodeFunctionBody(function *Function) []byte {
	locals := function.Locals
	runCount := 0
	runsLength := 0
	for start := 0; start < len(locals); {
		end := localRunEnd(locals, start)
		runCount++
		runsLength += binary.UnsignedLength(uint64(end-start)) + 1
		start = end
	}
	contentLength := binary.UnsignedLength(uint64(runCount)) + runsLength + len(function.Code) + 1

	writer := binary.Writer{Bytes: make([]byte, 0, binary.UnsignedLength(uint64(contentLength))+contentLength)}
	writer.Unsigned(uint64(contentLength))
	writer.Unsigned(uint64(runCount))
	for start := 0; start < len(locals); {
		end := localRunEnd(locals, start)
		writer.Unsigned(uint64(end - start))
		writer.Byte(byte(locals[start]))
		start = end
	}
	writeExpression(&writer, function.Code)
	return writer.Bytes
}

// localRunEnd returns the position after the run of equal types that begins at start.
func localRunEnd(locals []ValueType, start int) int {
	end := start + 1
	for end < len(locals) && locals[end] == locals[start] {
		end++
	}
	return end
}

func writeCodeSection(output *binary.Writer, bodies [][]byte) {
	if len(bodies) == 0 {
		return
	}
	contentLength := binary.UnsignedLength(uint64(len(bodies)))
	for _, body := range bodies {
		contentLength += len(body)
	}
	output.Byte(sectionCode)
	output.Unsigned(uint64(contentLength))
	output.Unsigned(uint64(len(bodies)))
	for _, body := range bodies {
		output.Raw(body)
	}
}
