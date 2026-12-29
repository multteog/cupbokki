package bokki

import (
	"math"

	"github.com/multteog/cupbokki/internal/wasm"
)

func (generator *generator) memberOperand(node *ExpressionNode, expected Type) operand {
	left := &generator.tree.Expressions[node.Left]
	if left.Kind == ExpressionName {
		name := left.Name.Text(generator.source)
		if _, isLocal := generator.lookupLocal(name); !isLocal {
			symbol, isDeclared := generator.file.scope[string(name)]
			if isDeclared && symbol.kind == symbolImport {
				return generator.importedMember(symbol, node, expected)
			}
		}
	}
	base := generator.generateOperand(node.Left, Type{})
	return generator.fieldOperand(base, node)
}

func (generator *generator) importedMember(symbol symbol, node *ExpressionNode, expected Type) operand {
	imported := &generator.file.imports[symbol.index]
	member := generator.text(node.Name)
	if imported.isHost {
		hostIndex, isPrototype := imported.hostFunctions[member]
		if !isPrototype {
			generator.report(CodeUnknownMember, "the host import '"+imported.name+"' has no function '"+member+"'", "", node.Name)
			return operand{}
		}
		information := generator.compilation.hostFunctions[hostIndex]
		return valueOperand(generator.functionValue(&information.signature, information.tableIndex, imported.name+"."+member, expected, node.Span))
	}
	found, isVisible := generator.moduleMember(imported, node.Name)
	if !isVisible {
		return operand{}
	}
	switch found.kind {
	case symbolConstant:
		return valueOperand(generator.constantOf(found.index, node.Span))
	case symbolGlobal:
		return generator.globalOperand(generator.compilation.globals[found.index], node.Span)
	case symbolFunction:
		information := generator.compilation.functions[found.index]
		return valueOperand(generator.functionValue(&information.signature, information.tableIndex, imported.name+"."+member, expected, node.Span))
	default:
		generator.report(CodeNotAValue, "'"+member+"' is a type, not a value", "", node.Span)
	}
	return operand{}
}

// moduleMember finds what a module exports under a name.
func (generator *generator) moduleMember(imported *importInformation, name Span) (symbol, bool) {
	member := generator.text(name)
	if imported.target == NoImportTarget {
		return symbol{}, false
	}
	target := generator.compilation.files[imported.target]
	found, isDeclared := target.scope[member]
	if !isDeclared || found.kind == symbolImport {
		generator.report(CodeUnknownMember, "the module '"+imported.name+"' has no member '"+member+"'", "", name)
		return symbol{}, false
	}
	if !found.isExported {
		generator.report(CodeNotExported, "'"+member+"' is not exported by the module '"+imported.name+"'", "write export in front of its declaration", name)
		return symbol{}, false
	}
	return found, true
}

func (generator *generator) fieldOperand(base operand, node *ExpressionNode) operand {
	compilation := generator.compilation
	baseType := base.operandType()
	member := generator.text(node.Name)
	switch {
	case !baseType.isValid():
		return operand{}
	case baseType.isSlice():
		partType := plainType(kindU32)
		leafNumber := 1
		switch member {
		case "address":
			partType = baseType.element().pointerTo()
			leafNumber = 0
		case "length":
		default:
			generator.report(CodeUnknownField, "a slice has the members address and length, not '"+member+"'", "", node.Name)
			return operand{}
		}
		if base.isPlace {
			return placeOperand(partOf(base.place, partType, sliceLeaves[leafNumber].offset, leafNumber))
		}
		if base.value.isConstant {
			return valueOperand(foldedValue(partType, uint64(uint32(base.value.bits>>(32*uint(leafNumber))))))
		}
		generator.keepLeaves(sliceLeaves[:], leafNumber, 1)
		return valueOperand(value{valueType: partType})
	case baseType.isStructure():
		information := compilation.structure(baseType.structure)
		field := information.field(member)
		if field == nil {
			generator.report(CodeUnknownField, "the structure '"+information.name+"' has no field '"+member+"'", "", node.Name)
			return operand{}
		}
		if !field.fieldType.isValid() {
			return operand{}
		}
		if base.isPlace {
			return placeOperand(partOf(base.place, field.fieldType, field.offset, field.firstLeaf))
		}
		generator.keepLeaves(information.leaves, field.firstLeaf, field.leafCount)
		return valueOperand(value{valueType: field.fieldType.valueTypeOf()})
	case baseType.isPointer() && baseType.pointers == 1 && baseType.kind == kindStructure:
		information := compilation.structure(baseType.structure)
		field := information.field(member)
		if field == nil {
			generator.report(CodeUnknownField, "the structure '"+information.name+"' has no field '"+member+"'", "", node.Name)
			return operand{}
		}
		if !field.fieldType.isValid() {
			return operand{}
		}
		target := generator.pointerBase(base, node.Span)
		return placeOperand(partOf(target, field.fieldType, field.offset, field.firstLeaf))
	}
	help := ""
	if baseType.isArray() || baseType.isPointer() {
		help = "only a structure, a pointer to a structure and a slice have members"
	}
	generator.report(CodeUnknownField, "a value of type "+compilation.typeName(baseType)+" has no member '"+member+"'", help, node.Name)
	return operand{}
}

func (generator *generator) indexOperand(node *ExpressionNode) operand {
	compilation := generator.compilation
	base := generator.generateOperand(node.Left, Type{})
	baseType := base.operandType()
	if compilation.options.Safe && (baseType.isArray() || baseType.isSlice() || baseType.isPointer()) {
		return generator.checkedIndex(base, node)
	}
	var target place
	switch {
	case !baseType.isValid():
		generator.generateExpression(node.Right, Type{})
		return operand{}
	case baseType.isArray():
		target = base.place
		target.placeType = baseType.element()
	case baseType.isSlice():
		elementPointer := baseType.element().pointerTo()
		switch {
		case base.isPlace:
			pointer := placeOperand(partOf(base.place, elementPointer, sliceAddressOffset, 0))
			target = generator.pointerBase(pointer, node.Span)
		case base.value.isConstant:
			target = place{kind: placeMemory, placeType: baseType.element(), base: baseConstant, offset: uint32(base.value.bits), local: noLocal}
		default:
			generator.body.Op(wasm.OpDrop)
			target = place{kind: placeMemory, placeType: baseType.element(), local: noLocal}
		}
	case baseType.isPointer():
		target = generator.pointerBase(base, node.Span)
	case baseType.isVector():
		return generator.laneOperand(base, node)
	default:
		generator.report(CodeNotIndexable, "a value of type "+compilation.typeName(baseType)+" cannot be indexed", "only pointers, slices and arrays have elements", node.Span)
		generator.generateExpression(node.Right, Type{})
		return operand{}
	}
	indexStart := generator.body.Length()
	position := generator.generateExpression(node.Right, Type{})
	isCount := position.valueType == plainType(kindI32) || position.valueType == plainType(kindU32)
	if !isCount {
		if position.valueType.isValid() {
			right := generator.tree.Expressions[node.Right].Span
			generator.report(CodeIndexType, "an index has type i32 or u32, not "+compilation.typeName(position.valueType), "write cast(u32, …)", right)
		}
		return operand{}
	}
	elementSize := compilation.sizeOf(target.placeType)
	if position.isConstant {
		isNegative := position.valueType.kind == kindI32 && int32(uint32(position.bits)) < 0
		reach := uint64(target.offset) + uint64(uint32(position.bits))*uint64(elementSize)
		if !isNegative && reach <= math.MaxUint32 {
			target.offset = uint32(reach)
			return placeOperand(target)
		}
		generator.materialize(&position)
	}
	isSmallIndex := position.isBoolean || generator.endsWithSmallMask(indexStart, target.offset, elementSize)
	generator.scaleIndex(elementSize)
	switch target.base {
	case baseConstant:
		// The address of the array is added like the address in a pointer, so that an index
		// below zero wraps around to the memory before the array. As the offset of the access
		// it would not: the engine adds an offset without wrapping, and the access would trap.
		// Only an index that is known to be small may leave the address there.
		if !isSmallIndex {
			generator.emitInteger(target.offset)
			generator.body.Op(wasm.OpI32Add)
			target.offset = 0
		}
	case baseStack:
		generator.body.Op(wasm.OpI32Add)
	case baseLocal:
		generator.body.OpIndex(wasm.OpLocalGet, target.index)
		generator.body.Op(wasm.OpI32Add)
	}
	target.base = baseStack
	return placeOperand(target)
}

// endsWithSmallMask tells whether the code written since start gives an index with a known
// largest value, and the element that index reaches still has an address of 32 bits: the code
// ends with a mask that is not negative, with an unsigned remainder or shift by a constant,
// or with the load of a small unsigned integer.
func (generator *generator) endsWithSmallMask(start int, base uint32, elementSize uint32) bool {
	if generator.compilation.options.Unoptimized {
		return false
	}
	code := generator.body.Bytes()
	var last, previous wasm.Decoded
	count := 0
	for offset := start; offset < len(code); count++ {
		decoded, next, isWellFormed := wasm.Decode(code, offset)
		if !isWellFormed {
			return false
		}
		previous, last = last, decoded
		offset = next
	}
	hasConstant := count >= 2 && previous.Opcode == wasm.OpI32Const
	largest := uint64(math.MaxUint32)
	switch {
	case count >= 1 && last.Opcode == wasm.OpI32Load8U:
		largest = math.MaxUint8
	case count >= 1 && last.Opcode == wasm.OpI32Load16U:
		largest = math.MaxUint16
	case hasConstant && last.Opcode == wasm.OpI32And && previous.I32 >= 0:
		largest = uint64(previous.I32)
	case hasConstant && last.Opcode == wasm.OpI32RemU && previous.I32 > 0:
		largest = uint64(previous.I32) - 1
	case hasConstant && last.Opcode == wasm.OpI32ShrU && previous.I32&31 != 0:
		largest = uint64(math.MaxUint32) >> (uint32(previous.I32) & 31)
	}
	return uint64(base)+largest*uint64(elementSize)+uint64(elementSize) <= math.MaxUint32
}

// scaleIndex multiplies the count on the stack by the size of an element.
func (generator *generator) scaleIndex(elementSize uint32) {
	if elementSize == 1 {
		return
	}
	isPowerOfTwo := elementSize != 0 && elementSize&(elementSize-1) == 0
	if isPowerOfTwo {
		shift := uint32(0)
		for uint32(1)<<shift != elementSize {
			shift++
		}
		generator.emitInteger(shift)
		generator.body.Op(wasm.OpI32Shl)
		return
	}
	generator.emitInteger(elementSize)
	generator.body.Op(wasm.OpI32Mul)
}

func (generator *generator) dereference(node *ExpressionNode) operand {
	pointer := generator.generateOperand(node.Left, Type{})
	pointerType := pointer.operandType()
	if !pointerType.isValid() {
		return operand{}
	}
	if pointerType.isArray() {
		target := pointer.place
		target.placeType = pointerType.element()
		return placeOperand(target)
	}
	if !pointerType.isPointer() {
		generator.report(CodeNotPointer, "'*' reads through a pointer, but the operand has type "+generator.compilation.typeName(pointerType), "", node.Span)
		return operand{}
	}
	return placeOperand(generator.pointerBase(pointer, node.Span))
}

func (generator *generator) addressOf(node *ExpressionNode) value {
	target := generator.generateOperand(node.Left, Type{})
	targetType := target.operandType()
	if !targetType.isValid() {
		return value{}
	}
	if !target.isPlace {
		generator.report(CodeNotAddressable, "'&' takes the address of a variable, a field or an element", "", node.Span)
		return value{}
	}
	switch {
	case target.place.isLane:
		generator.report(CodeNotAddressable, "a lane of a vector has no address", "take the address of the vector, or read the lane into a variable", node.Span)
		return value{}
	case targetType.isArray():
		generator.report(CodeNotAddressable, "the name of an array already is the address of its first element", "remove '&'", node.Span)
		return value{}
	case targetType.isSlice():
		generator.report(CodeNotAddressable, "there is no pointer to a slice", "take the address of an element, or pass the slice itself", node.Span)
		return value{}
	case targetType.pointers == maximumPointerDepth:
		generator.report(CodeTypeMisuse, "the pointer type is nested too deeply", "", node.Span)
		return value{}
	}
	pointerType := targetType.pointerTo()
	switch target.place.kind {
	case placeMemory:
		return generator.addressOfPlace(target.place, pointerType)
	case placeLocal:
		generator.markAddressTaken(&generator.locals[target.place.local])
		generator.emitInteger(0)
		return value{valueType: pointerType}
	}
	generator.report(CodeInternalFrame, "internal error: the address of a global that is not in memory was taken", "", node.Span)
	return value{}
}
