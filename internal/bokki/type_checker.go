package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// signature is the checked form of the parameters and the result of a function, together with
// the WebAssembly values they are flattened into: a slice is two values, a structure one for
// each field.
type signature struct {
	parameters     []parameterInformation
	result         Type
	parameterTypes []wasm.ValueType
	resultTypes    []wasm.ValueType
}

// typeUsage says where a type is written, which decides what it may be.
type typeUsage uint8

const (
	usageVariable typeUsage = iota
	usageField
	usageParameter
	usageResult
	usageConstant
	usageSize
	usageCast
)

// resolveType turns a type of the syntax tree into a Type and checks that it may stand where
// it is written. Every problem is reported once and gives the invalid type.
func (generator *generator) resolveType(index TypeIndex, usage typeUsage) Type {
	if index == 0 {
		return Type{}
	}
	compilation := generator.compilation
	node := &generator.tree.Types[index]
	resolved := generator.resolveShape(index)
	if !resolved.isValid() {
		return Type{}
	}
	name := compilation.typeName(resolved)
	if resolved.isVoid() {
		if usage == usageResult {
			return resolved
		}
		generator.report(CodeTypeMisuse, "void is the result of a function without a result and nothing else", "", node.Span)
		return Type{}
	}
	switch usage {
	case usageVariable:
		if resolved.isSmallInteger() {
			generator.report(CodeTypeMisuse, "a variable cannot have the type "+name+": small integers exist in memory only", "use "+compilation.typeName(resolved.valueTypeOf())+"; small integers are for fields, elements and what a pointer leads to", node.Span)
			return Type{}
		}
	case usageParameter, usageResult:
		role := "a parameter"
		if usage == usageResult {
			role = "a result"
		}
		switch {
		case resolved.isArray():
			generator.report(CodeTypeMisuse, role+" cannot be an array: arrays are not passed by value", "pass a pointer or a slice", node.Span)
			return Type{}
		case resolved.isSmallInteger():
			generator.report(CodeTypeMisuse, role+" cannot have the type "+name+": small integers exist in memory only", "use "+compilation.typeName(resolved.valueTypeOf()), node.Span)
			return Type{}
		case !compilation.isValueType(resolved):
			generator.report(CodeTypeMisuse, role+" cannot have the type "+name+": a structure with an array field is not a value", "pass a pointer to it", node.Span)
			return Type{}
		}
	case usageConstant:
		isText := resolved == plainType(kindU8).sliceOf()
		if !resolved.isNumber() && !isText {
			generator.report(CodeTypeMisuse, "a constant is an integer (i32 u32 i64 u64), a real or a u8[] string, not "+name, "", node.Span)
			return Type{}
		}
	}
	return resolved
}

// resolveShape resolves the name, the "*" and the brackets of a type without asking where it is used.
func (generator *generator) resolveShape(index TypeIndex) Type {
	node := &generator.tree.Types[index]
	switch node.Kind {
	case TypeNamed:
		return generator.resolveNamedType(node)
	case TypePointer:
		target := generator.resolveShape(node.Element)
		switch {
		case !target.isValid():
			return Type{}
		case target.isVoid():
			generator.report(CodeTypeMisuse, "there is no pointer to void", "use u8* for memory of no particular type", node.Span)
			return Type{}
		case target.pointers == maximumPointerDepth:
			generator.report(CodeTypeMisuse, "the pointer type is nested too deeply", "", node.Span)
			return Type{}
		}
		return target.pointerTo()
	case TypeSlice, TypeArray:
		element := generator.resolveShape(node.Element)
		if !element.isValid() {
			if node.Kind == TypeArray {
				generator.generateExpression(node.Count, Type{})
			}
			return Type{}
		}
		if element.isVoid() {
			generator.report(CodeTypeMisuse, "the elements of a slice or an array cannot be void", "", node.Span)
			return Type{}
		}
		if node.Kind == TypeSlice {
			return element.sliceOf()
		}
		count, isKnown := generator.arrayLength(node.Count)
		if !isKnown {
			return Type{}
		}
		elementSize, isSized := generator.checkedSize(element, node.Span)
		if !isSized {
			return Type{}
		}
		if count*uint64(elementSize) > maximumObjectSize {
			generator.report(CodeTooLarge, "the array is larger than the memory of a module can be", "", node.Span)
			return Type{}
		}
		element.shape = shapeArray
		element.count = uint32(count)
		return element
	}
	return Type{}
}

func (generator *generator) resolveNamedType(node *TypeNode) Type {
	name := node.Name.Text(generator.source)
	scope := generator.file.scope
	if !node.Module.IsEmpty() {
		moduleName := generator.text(node.Module)
		imported, isDeclared := scope[moduleName]
		if !isDeclared || imported.kind != symbolImport || generator.file.imports[imported.index].isHost {
			generator.report(CodeUnknownType, "'"+moduleName+"' is not an imported module", `import it with: import `+moduleName+` "file.bokki";`, node.Module)
			return Type{}
		}
		found, isVisible := generator.moduleMember(&generator.file.imports[imported.index], node.Name)
		if !isVisible {
			return Type{}
		}
		switch found.kind {
		case symbolEnum:
			return plainType(kindI32)
		case symbolStructure:
			return Type{kind: kindStructure, structure: found.index}
		case symbolFunctionType:
			return Type{kind: kindFunction, structure: found.index}
		}
		generator.report(CodeUnknownType, "'"+moduleName+"."+string(name)+"' is not a type", "", node.Span)
		return Type{}
	}
	kind := kindByName(name)
	if kind != kindInvalid {
		return plainType(kind)
	}
	found, isDeclared := scope[string(name)]
	if isDeclared && found.kind == symbolEnum {
		return plainType(kindI32)
	}
	if isDeclared && found.kind == symbolStructure {
		return Type{kind: kindStructure, structure: found.index}
	}
	if isDeclared && found.kind == symbolFunctionType {
		return Type{kind: kindFunction, structure: found.index}
	}
	if isDeclared {
		generator.report(CodeUnknownType, "'"+string(name)+"' is not a type", "", node.Span)
		return Type{}
	}
	if help := absentConstructHelp(name); help != "" {
		generator.report(CodeAbsentConstruct, "'"+string(name)+"' does not exist in bokki script", help, node.Span)
		return Type{}
	}
	help := foreignTypeHelp(string(name))
	if help == "" {
		help = foreignWordHelp(name)
	}
	generator.report(CodeUnknownType, "the type '"+string(name)+"' is not defined", help, node.Span)
	return Type{}
}

// foreignTypeHelp names the type of bokki script for a type name of C.
func foreignTypeHelp(name string) string {
	const smallNote = " in memory; a variable, a parameter or a result of that kind is "
	switch name {
	case "int", "int32_t", "ptrdiff_t", "intptr_t", "ssize_t":
		return "write i32"
	case "uint", "uint32_t", "size_t", "uintptr_t":
		return "write u32"
	case "long":
		return "write i64, or i32 where long has 32 bits"
	case "int64_t":
		return "write i64"
	case "uint64_t":
		return "write u64"
	case "short", "int16_t":
		return "write i16" + smallNote + "i32"
	case "uint16_t":
		return "write u16" + smallNote + "u32"
	case "char", "uint8_t":
		return "write u8" + smallNote + "u32"
	case "int8_t":
		return "write i8" + smallNote + "i32"
	case "bool", "_Bool":
		return "write i32: there is no boolean type, a truth is an i32 and true and false are 1 and 0"
	case "float":
		return "write f32"
	case "double":
		return "write f64"
	case "struct":
		return "a structure type is written with its name alone"
	}
	return ""
}

// arrayLength evaluates the length of an array type: a constant integer greater than zero.
func (generator *generator) arrayLength(index ExpressionIndex) (uint64, bool) {
	result := generator.constantExpression(index, Type{}, "the length of an array")
	span := generator.tree.Expressions[index].Span
	if !result.valueType.isValid() {
		return 0, false
	}
	if !result.valueType.isInteger() {
		generator.report(CodeArrayLength, "the length of an array is an integer, not "+generator.compilation.typeName(result.valueType), "", span)
		return 0, false
	}
	isNegative := result.valueType.isSigned() && signedOf(result.valueType.kind, result.bits) < 0
	if isNegative || result.bits == 0 {
		generator.report(CodeArrayLength, "the length of an array is at least 1", "", span)
		return 0, false
	}
	if result.bits > maximumObjectSize {
		generator.report(CodeTooLarge, "the array is larger than the memory of a module can be", "", span)
		return 0, false
	}
	return result.bits, true
}
