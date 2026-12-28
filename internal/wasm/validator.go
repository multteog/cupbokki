package wasm

import (
	"strconv"
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
)

const (
	largestMemoryPageCount = 65536
	// unknownType stands for an operand whose type is not known because the code is unreachable.
	unknownType ValueType = 0
)

// validationContext holds the index spaces of a module in the form function bodies need.
// It is filled sequentially and only read while bodies are checked in parallel.
type validationContext struct {
	module *Module
	file   string
	// functionTypes has one entry per function index; nil when the function names a missing type.
	functionTypes       []*FunctionType
	globals             []GlobalType
	importedGlobalCount int
	tables              []TableType
	memoryCount         int
	elementTypes        []ValueType
	// declared marks the function indices ref.func may name inside a function body.
	declared []bool
	// everyValueType[code] == code, so a one-element slice of it is the result list of a value block.
	everyValueType [256]ValueType
	findings       []diagnostic.Diagnostic
}

// Validate checks the module against the WebAssembly 2.0 validation rules.
// file is used as the File of every diagnostic. Function bodies are checked on the pool;
// the result does not depend on the number of workers.
// Module-level findings come first, then at most one finding per function in function order.
func Validate(module *Module, file string, pool *parallel.Pool) []diagnostic.Diagnostic {
	module, failure := module.ResolveReferences(pool)
	if failure != nil {
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: CodeReferenceEdit, Message: failure.Error(), File: file, Line: 1, Column: 1}}
	}
	context := &validationContext{module: module, file: file}
	for code := range context.everyValueType {
		context.everyValueType[code] = ValueType(code)
	}
	context.checkTypes()
	context.checkImports()
	context.checkFunctionTypes()
	context.checkTables()
	context.checkMemories()
	context.collectDeclaredFunctions()
	context.checkGlobals()
	context.checkExports()
	context.checkStart()
	context.checkElements()
	context.checkData()

	bodyFindings := validateFunctionBodies(context, pool)
	for position := range bodyFindings {
		if bodyFindings[position].Code != "" {
			context.findings = append(context.findings, bodyFindings[position])
		}
	}
	return context.findings
}

func (context *validationContext) newDiagnostic(code string, message string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: code, Message: message, File: context.file, Line: 1, Column: 1}
}

func (context *validationContext) report(code string, message string) {
	context.findings = append(context.findings, context.newDiagnostic(code, message))
}

func isNumericOrVectorType(valueType ValueType) bool {
	switch valueType {
	case I32, I64, F32, F64, V128:
		return true
	}
	return false
}

func sameTypes(first []ValueType, second []ValueType) bool {
	if len(first) != len(second) {
		return false
	}
	for position := range first {
		if first[position] != second[position] {
			return false
		}
	}
	return true
}

func (context *validationContext) checkValueTypes(typeIndex int, role string, types []ValueType) {
	for position, valueType := range types {
		if !isValueType(byte(valueType)) {
			context.report(CodeInvalidValueType, "type "+strconv.Itoa(typeIndex)+" "+role+" "+strconv.Itoa(position)+" has the invalid value type "+describeType(valueType))
		}
	}
}

func (context *validationContext) checkTypes() {
	for index := range context.module.Types {
		context.checkValueTypes(index, "parameter", context.module.Types[index].Parameters)
		context.checkValueTypes(index, "result", context.module.Types[index].Results)
	}
}

// reportItem reports a problem of one item. The description of the item is built only here,
// so checking a valid item costs no allocation.
func (context *validationContext) reportItem(code string, kind string, index int, identifier string, problem string) {
	context.report(code, describeItem(kind, index, identifier)+problem)
}

func (context *validationContext) reportImport(code string, position int, problem string) {
	imported := &context.module.Imports[position]
	context.report(code, "import "+strconv.Itoa(position)+" ("+imported.Module+"."+imported.Name+")"+problem)
}

// functionTypeAt returns the type with the given index, or nil when the module has no such type.
func (context *validationContext) functionTypeAt(typeIndex uint32) *FunctionType {
	if uint64(typeIndex) >= uint64(len(context.module.Types)) {
		return nil
	}
	return &context.module.Types[typeIndex]
}

func (context *validationContext) missingTypeProblem(typeIndex uint32) string {
	return " uses type " + unsignedText(typeIndex) + " but the module has " + strconv.Itoa(len(context.module.Types)) + " types"
}

func (context *validationContext) checkImports() {
	module := context.module
	context.functionTypes = make([]*FunctionType, 0, module.ImportCount(ExternalFunction)+len(module.Functions))
	for position := range module.Imports {
		imported := &module.Imports[position]
		if !utf8.ValidString(imported.Module) || !utf8.ValidString(imported.Name) {
			context.report(CodeNameNotUnicode, "import "+strconv.Itoa(position)+" has a name that is not valid UTF-8; an engine refuses the module")
		}
		switch imported.Kind {
		case ExternalFunction:
			functionType := context.functionTypeAt(imported.TypeIndex)
			if functionType == nil {
				context.reportImport(CodeTypeIndexOutOfRange, position, context.missingTypeProblem(imported.TypeIndex))
			}
			context.functionTypes = append(context.functionTypes, functionType)
		case ExternalTable:
			if problem := tableTypeProblem(imported.Table); problem != "" {
				context.reportImport(CodeInvalidTableType, position, problem)
			}
			context.tables = append(context.tables, imported.Table)
		case ExternalMemory:
			if problem := memoryLimitsProblem(imported.Memory); problem != "" {
				context.reportImport(CodeInvalidMemoryLimits, position, problem)
			}
			context.memoryCount++
		case ExternalGlobal:
			if !isValueType(byte(imported.Global.Type)) {
				context.reportImport(CodeInvalidValueType, position, " has the invalid value type "+describeType(imported.Global.Type))
			}
			context.globals = append(context.globals, imported.Global)
		default:
			context.reportImport(CodeInvalidImport, position, " has the unknown kind "+strconv.Itoa(int(imported.Kind)))
		}
	}
	context.importedGlobalCount = len(context.globals)
}

func (context *validationContext) checkFunctionTypes() {
	module := context.module
	importedFunctionCount := len(context.functionTypes)
	for position := range module.Functions {
		function := &module.Functions[position]
		functionType := context.functionTypeAt(function.TypeIndex)
		if functionType == nil {
			context.reportItem(CodeTypeIndexOutOfRange, "function", importedFunctionCount+position, function.Identifier, context.missingTypeProblem(function.TypeIndex))
		}
		context.functionTypes = append(context.functionTypes, functionType)
	}
	for position := range module.Globals {
		context.globals = append(context.globals, module.Globals[position].Type)
	}
}

// tableTypeProblem returns an empty text for a valid table type.
func tableTypeProblem(tableType TableType) string {
	if !isReferenceType(byte(tableType.Element)) {
		return " has the element type " + describeType(tableType.Element) + ", which is not a reference type"
	}
	limits := tableType.Limits
	if limits.HasMaximum && limits.Minimum > limits.Maximum {
		return " has the minimum size " + unsignedText(limits.Minimum) + " above its maximum " + unsignedText(limits.Maximum)
	}
	return ""
}

// memoryLimitsProblem returns an empty text for valid memory limits.
func memoryLimitsProblem(limits Limits) string {
	if limits.Minimum > largestMemoryPageCount {
		return " has the minimum size " + unsignedText(limits.Minimum) + " pages, above the limit of 65536"
	}
	if !limits.HasMaximum {
		return ""
	}
	if limits.Maximum > largestMemoryPageCount {
		return " has the maximum size " + unsignedText(limits.Maximum) + " pages, above the limit of 65536"
	}
	if limits.Minimum > limits.Maximum {
		return " has the minimum size " + unsignedText(limits.Minimum) + " above its maximum " + unsignedText(limits.Maximum)
	}
	return ""
}

func (context *validationContext) checkTables() {
	module := context.module
	importedTableCount := len(context.tables)
	for position := range module.Tables {
		table := &module.Tables[position]
		if problem := tableTypeProblem(table.Type); problem != "" {
			context.reportItem(CodeInvalidTableType, "table", importedTableCount+position, table.Identifier, problem)
		}
		context.tables = append(context.tables, table.Type)
	}
}

func (context *validationContext) checkMemories() {
	module := context.module
	importedMemoryCount := context.memoryCount
	for position := range module.Memories {
		memory := &module.Memories[position]
		if problem := memoryLimitsProblem(memory.Limits); problem != "" {
			context.reportItem(CodeInvalidMemoryLimits, "memory", importedMemoryCount+position, memory.Identifier, problem)
		}
		context.memoryCount++
	}
	if context.memoryCount > 1 {
		context.report(CodeMultipleMemories, "the module has "+strconv.Itoa(context.memoryCount)+" memories but at most one is allowed")
	}
}

func (context *validationContext) declareFunction(functionIndex uint32) {
	if uint64(functionIndex) < uint64(len(context.declared)) {
		context.declared[functionIndex] = true
	}
}

func (context *validationContext) declareReferencesIn(expression []byte) {
	for offset := 0; offset < len(expression); {
		decoded, next, wellFormed := Decode(expression, offset)
		if !wellFormed {
			return
		}
		if decoded.Opcode == OpRefFunc {
			context.declareFunction(decoded.Index)
		}
		offset = next
	}
}

// collectDeclaredFunctions marks every function named by an export, an element segment or a
// global initializer. Only those may be the operand of ref.func inside a function body.
func (context *validationContext) collectDeclaredFunctions() {
	module := context.module
	context.declared = make([]bool, len(context.functionTypes))
	for position := range module.Exports {
		if module.Exports[position].Kind == ExternalFunction {
			context.declareFunction(module.Exports[position].Index)
		}
	}
	for position := range module.Globals {
		context.declareReferencesIn(module.Globals[position].Initializer)
	}
	for position := range module.Elements {
		element := &module.Elements[position]
		if !element.UsesExpressions {
			for _, functionIndex := range element.FunctionIndices {
				context.declareFunction(functionIndex)
			}
			continue
		}
		for _, expression := range element.Expressions {
			context.declareReferencesIn(expression)
		}
	}
}

// constantExpressionProblem checks a constant expression that must produce one value of the
// expected type. It returns an empty text when the expression is valid.
func (context *validationContext) constantExpressionProblem(expression []byte, expected ValueType) string {
	if len(expression) == 0 {
		return "is empty but must produce " + describeType(expected)
	}
	decoded, next, wellFormed := Decode(expression, 0)
	if !wellFormed {
		return "has malformed instruction bytes"
	}
	name := decoded.Instruction.Name
	var produced ValueType
	switch decoded.Opcode {
	case OpI32Const:
		produced = I32
	case OpI64Const:
		produced = I64
	case OpF32Const:
		produced = F32
	case OpF64Const:
		produced = F64
	case OpV128Const:
		produced = V128
	case OpRefNull:
		produced = decoded.ReferenceType
	case OpRefFunc:
		if uint64(decoded.Index) >= uint64(len(context.functionTypes)) {
			return "names function " + unsignedText(decoded.Index) + " but the module has " + strconv.Itoa(len(context.functionTypes)) + " functions"
		}
		produced = FunctionReference
	case OpGlobalGet:
		if uint64(decoded.Index) >= uint64(len(context.globals)) {
			return "names global " + unsignedText(decoded.Index) + " but the module has " + strconv.Itoa(len(context.globals)) + " globals"
		}
		if int(decoded.Index) >= context.importedGlobalCount {
			return "reads global " + unsignedText(decoded.Index) + ", but only imported globals may be read in a constant expression"
		}
		if context.globals[decoded.Index].Mutable {
			return "reads the mutable global " + unsignedText(decoded.Index) + ", but a constant expression may read only immutable globals"
		}
		produced = context.globals[decoded.Index].Type
	default:
		return "uses " + name + ", which is not a constant instruction"
	}
	if next != len(expression) {
		return "has more than one instruction but must produce exactly one value"
	}
	if produced != expected {
		return "produces " + describeType(produced) + " but " + describeType(expected) + " is expected"
	}
	return ""
}

func (context *validationContext) checkGlobals() {
	module := context.module
	for position := range module.Globals {
		global := &module.Globals[position]
		owner := itemOwner{kind: "global", index: context.importedGlobalCount + position, identifier: global.Identifier}
		if !isValueType(byte(global.Type.Type)) {
			context.report(CodeInvalidValueType, owner.text()+" has the invalid value type "+describeType(global.Type.Type))
			continue
		}
		problem := context.constantExpressionProblem(global.Initializer, global.Type.Type)
		if problem != "" {
			context.report(CodeInvalidGlobalInitializer, owner.text()+": the initializer "+problem)
		}
	}
}

func (context *validationContext) checkExports() {
	module := context.module
	seenNames := make(map[string]struct{}, len(module.Exports))
	for position := range module.Exports {
		export := &module.Exports[position]
		itemCount := 0
		kindName := ""
		switch export.Kind {
		case ExternalFunction:
			itemCount, kindName = len(context.functionTypes), "function"
		case ExternalTable:
			itemCount, kindName = len(context.tables), "table"
		case ExternalMemory:
			itemCount, kindName = context.memoryCount, "memory"
		case ExternalGlobal:
			itemCount, kindName = len(context.globals), "global"
		}
		switch {
		case kindName == "":
			context.report(CodeInvalidExport, describeExport(position, export)+" has the unknown kind "+strconv.Itoa(int(export.Kind)))
		case uint64(export.Index) >= uint64(itemCount):
			context.report(CodeInvalidExport, describeExport(position, export)+" names "+kindName+" "+unsignedText(export.Index)+" but the module has "+strconv.Itoa(itemCount)+" of that kind")
		}
		if !utf8.ValidString(export.Name) {
			context.report(CodeNameNotUnicode, "export "+strconv.Itoa(position)+" has a name that is not valid UTF-8; an engine refuses the module")
		}
		if _, taken := seenNames[export.Name]; taken {
			context.report(CodeDuplicateExportName, describeExport(position, export)+" repeats a name that an earlier export already uses")
		}
		seenNames[export.Name] = struct{}{}
	}
}

func (context *validationContext) checkStart() {
	module := context.module
	if !module.HasStart {
		return
	}
	if uint64(module.Start) >= uint64(len(context.functionTypes)) {
		context.report(CodeInvalidStartFunction, "the start function is "+unsignedText(module.Start)+" but the module has "+strconv.Itoa(len(context.functionTypes))+" functions")
		return
	}
	functionType := context.functionTypes[module.Start]
	if functionType == nil {
		return
	}
	takesOrReturnsValues := len(functionType.Parameters) != 0 || len(functionType.Results) != 0
	if takesOrReturnsValues {
		context.report(CodeInvalidStartFunction, "the start function "+unsignedText(module.Start)+" has the type "+describeTypes(functionType.Parameters)+" -> "+describeTypes(functionType.Results)+" but must take and return nothing")
	}
}

// elementType returns the reference type of the items of an element segment.
// A segment that lists function indices always holds funcref; Type 0 means funcref as well.
func elementType(element *Element) ValueType {
	if element.Type == 0 {
		return FunctionReference
	}
	return element.Type
}

func (context *validationContext) checkElements() {
	module := context.module
	context.elementTypes = make([]ValueType, len(module.Elements))
	for position := range module.Elements {
		element := &module.Elements[position]
		owner := itemOwner{kind: "element segment", index: position, identifier: element.Identifier}
		itemType := elementType(element)
		context.elementTypes[position] = itemType
		if !isReferenceType(byte(itemType)) {
			context.report(CodeInvalidElementSegment, owner.text()+" has the type "+describeType(itemType)+", which is not a reference type")
			continue
		}
		listsFunctionsAsOtherType := !element.UsesExpressions && itemType != FunctionReference
		if listsFunctionsAsOtherType {
			context.report(CodeInvalidElementSegment, owner.text()+" lists function indices but has the type "+describeType(itemType))
		}
		switch element.Mode {
		case SegmentActive:
			context.checkActiveElement(owner, element, itemType)
		case SegmentPassive, SegmentDeclarative:
		default:
			context.report(CodeInvalidElementSegment, owner.text()+" has the unknown mode "+strconv.Itoa(int(element.Mode)))
		}
		context.checkElementItems(owner, element, itemType)
	}
}

func (context *validationContext) checkActiveElement(owner itemOwner, element *Element, itemType ValueType) {
	if uint64(element.TableIndex) >= uint64(len(context.tables)) {
		context.report(CodeInvalidElementSegment, owner.text()+" names table "+unsignedText(element.TableIndex)+" but the module has "+strconv.Itoa(len(context.tables))+" tables")
	} else if tableElement := context.tables[element.TableIndex].Element; tableElement != itemType {
		context.report(CodeInvalidElementSegment, owner.text()+" holds "+describeType(itemType)+" but table "+unsignedText(element.TableIndex)+" holds "+describeType(tableElement))
	}
	problem := context.constantExpressionProblem(element.Offset, I32)
	if problem != "" {
		context.report(CodeInvalidElementSegment, owner.text()+": the offset "+problem)
	}
}

func (context *validationContext) checkElementItems(owner itemOwner, element *Element, itemType ValueType) {
	if element.UsesExpressions {
		for item, expression := range element.Expressions {
			problem := context.constantExpressionProblem(expression, itemType)
			if problem != "" {
				context.report(CodeInvalidElementSegment, owner.text()+": item "+strconv.Itoa(item)+" "+problem)
			}
		}
		return
	}
	for item, functionIndex := range element.FunctionIndices {
		if uint64(functionIndex) >= uint64(len(context.functionTypes)) {
			context.report(CodeInvalidElementSegment, owner.text()+": item "+strconv.Itoa(item)+" names function "+unsignedText(functionIndex)+" but the module has "+strconv.Itoa(len(context.functionTypes))+" functions")
		}
	}
}

func (context *validationContext) checkData() {
	module := context.module
	for position := range module.Data {
		segment := &module.Data[position]
		owner := itemOwner{kind: "data segment", index: position, identifier: segment.Identifier}
		switch segment.Mode {
		case SegmentActive:
			if uint64(segment.MemoryIndex) >= uint64(context.memoryCount) {
				context.report(CodeInvalidDataSegment, owner.text()+" names memory "+unsignedText(segment.MemoryIndex)+" but the module has "+strconv.Itoa(context.memoryCount)+" memories")
			}
			problem := context.constantExpressionProblem(segment.Offset, I32)
			if problem != "" {
				context.report(CodeInvalidDataSegment, owner.text()+": the offset "+problem)
			}
		case SegmentPassive:
		default:
			context.report(CodeInvalidDataSegment, owner.text()+" has the mode "+strconv.Itoa(int(segment.Mode))+" but a data segment is either active or passive")
		}
	}
}
