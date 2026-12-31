package bokki

import "github.com/multteog/cupbokki/internal/wasm"

type placeKind uint8

const (
	// placeLocal is a run of WebAssembly locals, one for each leaf of the type.
	placeLocal placeKind = iota
	// placeGlobal is a run of WebAssembly globals.
	placeGlobal
	placeMemory
)

type memoryBase uint8

const (
	// baseStack: the address is the top of the WebAssembly stack.
	baseStack memoryBase = iota
	// baseLocal: the address is in the WebAssembly local "index"; nothing is written until it is used.
	baseLocal
	// baseConstant: the address is the constant "offset".
	baseConstant
)

const noLocal = -1

// place is somewhere a value can be read from and written to.
type place struct {
	kind      placeKind
	placeType Type
	// index is the first local or global, or the local that holds the address of a memory place.
	index uint32
	base  memoryBase
	// offset is added to the address of a memory place; with baseConstant it is the whole address.
	offset uint32
	// local selects generator.locals for a place inside a local variable, else noLocal.
	local int32
	// ownsIndex is set when index is a temporary that releasePlace gives back.
	ownsIndex bool
	// isLane is set for a lane of a vector. In memory it is the place of one element; for a
	// vector in a local or a global, index is the vector and offset the lane number (vector.go).
	isLane bool
}

// operand is what an expression gives: a place, or a value.
type operand struct {
	isPlace bool
	place   place
	value   value
}

func valueOperand(result value) operand {
	return operand{value: result}
}

func placeOperand(target place) operand {
	return operand{isPlace: true, place: target}
}

func (operand operand) operandType() Type {
	if operand.isPlace {
		return operand.place.placeType
	}
	return operand.value.valueType
}

func (generator *generator) localPlace(position int32) place {
	variable := &generator.locals[position]
	variable.referenced = true
	if variable.inFrame {
		return place{kind: placeMemory, placeType: variable.variableType, base: baseLocal, index: generator.frameLocal, offset: variable.offset, local: noLocal}
	}
	return place{kind: placeLocal, placeType: variable.variableType, index: variable.index, local: position}
}

func (generator *generator) globalPlace(information *globalInformation) place {
	if information.inMemory {
		return place{kind: placeMemory, placeType: information.variableType, base: baseConstant, offset: information.address, local: noLocal}
	}
	return place{kind: placeGlobal, placeType: information.variableType, index: information.wasmIndex, local: noLocal}
}

// partOf returns the place of a field: partType lies byteOffset bytes into the place and
// starts at its leaf number firstLeaf.
func partOf(whole place, partType Type, byteOffset uint32, firstLeaf int) place {
	whole.placeType = partType
	if whole.kind == placeMemory {
		whole.offset += byteOffset
	} else {
		whole.index += uint32(firstLeaf)
	}
	return whole
}

func (generator *generator) releasePlace(target place) {
	if target.ownsIndex {
		generator.releaseTemporary(target.index, wasm.I32)
	}
}

// emitBase writes the address a memory place is based on, unless it is on the stack already.
func (generator *generator) emitBase(target place) {
	switch target.base {
	case baseLocal:
		generator.body.OpIndex(wasm.OpLocalGet, target.index)
	case baseConstant:
		generator.emitInteger(target.offset)
	}
}

func accessOffset(target place, part leaf) uint32 {
	if target.base == baseConstant {
		return part.offset
	}
	return target.offset + part.offset
}

func (generator *generator) loadLeaf(target place, part leaf) {
	storage := &storageTable[part.storage]
	generator.body.OpMemory(storage.load, storage.alignment, accessOffset(target, part))
}

func (generator *generator) storeLeaf(target place, part leaf) {
	storage := &storageTable[part.storage]
	generator.body.OpMemory(storage.store, storage.alignment, accessOffset(target, part))
}

// settleBase makes the address of a memory place usable more than once: an address on the
// stack is moved into a temporary local.
func (generator *generator) settleBase(target place) place {
	if target.kind != placeMemory || target.base != baseStack {
		return target
	}
	target.index = generator.takeTemporary(wasm.I32)
	target.base = baseLocal
	target.ownsIndex = true
	generator.body.OpIndex(wasm.OpLocalSet, target.index)
	return target
}

// addressOfPlace gives the address of a memory place as a value of the given pointer type.
func (generator *generator) addressOfPlace(target place, pointerType Type) value {
	if target.base == baseConstant {
		return foldedValue(pointerType, uint64(target.offset))
	}
	generator.emitBase(target)
	if target.offset != 0 {
		generator.emitInteger(target.offset)
		generator.body.Op(wasm.OpI32Add)
	}
	return value{valueType: pointerType}
}

// loadPlace reads a place. An array gives the address of its first element.
func (generator *generator) loadPlace(target place, span Span) value {
	compilation := generator.compilation
	placeType := target.placeType
	// An ordinary scalar or vector local occupies exactly one slot.
	// Lane reads and aggregates still require their full layout.
	if target.kind == placeLocal && !target.isLane && placeType.isPlainKind() &&
		placeType.kind >= kindI32 && placeType.kind <= kindF64x2 {
		generator.body.OpIndex(wasm.OpLocalGet, target.index)
		return value{valueType: placeType}
	}
	if !placeType.isValid() {
		return value{}
	}
	if placeType.isArray() {
		return generator.addressOfPlace(target, placeType.element().pointerTo())
	}
	if target.isRegisterLane() {
		return generator.loadRegisterLane(target)
	}
	if !compilation.isValueType(placeType.valueTypeOf()) {
		generator.report(CodeTypeMisuse, "a value of type "+compilation.typeName(placeType)+" cannot be used here: a structure with an array field is not a value", "use a pointer to it", span)
		return value{}
	}
	leaves := compilation.leavesOf(placeType)
	result := value{valueType: placeType.valueTypeOf()}
	switch target.kind {
	case placeLocal:
		for position := range leaves {
			generator.body.OpIndex(wasm.OpLocalGet, target.index+uint32(position))
		}
	case placeGlobal:
		for position := range leaves {
			generator.body.OpIndex(wasm.OpGlobalGet, target.index+uint32(position))
		}
	case placeMemory:
		if len(leaves) == 1 {
			generator.emitBase(target)
			generator.loadLeaf(target, leaves[0])
			break
		}
		wasOnStack := target.base == baseStack
		if wasOnStack {
			target.index = generator.takeTemporary(wasm.I32)
			target.base = baseLocal
			target.ownsIndex = true
		}
		for position, part := range leaves {
			if position == 0 && wasOnStack {
				generator.body.OpIndex(wasm.OpLocalTee, target.index)
			} else {
				generator.emitBase(target)
			}
			generator.loadLeaf(target, part)
		}
		if wasOnStack && len(leaves) == 0 {
			generator.body.OpIndex(wasm.OpLocalSet, target.index)
		}
		generator.releasePlace(target)
	}
	return result
}

// normalizeSmall cuts a 32 bit value on the stack down to a small integer kept in a local,
// so that a field of a structure in locals holds what the same field in memory would give back.
func (generator *generator) normalizeSmall(storage typeKind) {
	switch storage {
	case kindI8:
		generator.body.Op(wasm.OpI32Extend8S)
	case kindI16:
		generator.body.Op(wasm.OpI32Extend16S)
	case kindU8:
		generator.emitInteger(0xFF)
		generator.body.Op(wasm.OpI32And)
	case kindU16:
		generator.emitInteger(0xFFFF)
		generator.body.Op(wasm.OpI32And)
	}
}

// storeScalar writes the one value on the stack into a place of one leaf. For a memory place
// the address has to be below the value already (see emitBase).
func (generator *generator) storeScalar(target place) {
	part := generator.compilation.leavesOf(target.placeType)[0]
	switch target.kind {
	case placeLocal:
		generator.normalizeSmall(part.storage)
		generator.body.OpIndex(wasm.OpLocalSet, target.index)
	case placeGlobal:
		generator.body.OpIndex(wasm.OpGlobalSet, target.index)
	case placeMemory:
		generator.storeLeaf(target, part)
	}
}

// storeValues writes the leaves on the stack into a place of several leaves.
// A memory place must have a settled base.
func (generator *generator) storeValues(target place) {
	leaves := generator.compilation.leavesOf(target.placeType)
	switch target.kind {
	case placeLocal:
		for position := len(leaves) - 1; position >= 0; position-- {
			generator.body.OpIndex(wasm.OpLocalSet, target.index+uint32(position))
		}
	case placeGlobal:
		for position := len(leaves) - 1; position >= 0; position-- {
			generator.body.OpIndex(wasm.OpGlobalSet, target.index+uint32(position))
		}
	case placeMemory:
		temporaries := make([]uint32, len(leaves))
		for position := len(leaves) - 1; position >= 0; position-- {
			temporaries[position] = generator.takeTemporary(kindTable[leaves[position].storage].wasmType)
			generator.body.OpIndex(wasm.OpLocalSet, temporaries[position])
		}
		for position, part := range leaves {
			generator.emitBase(target)
			generator.body.OpIndex(wasm.OpLocalGet, temporaries[position])
			generator.storeLeaf(target, part)
			generator.releaseTemporary(temporaries[position], kindTable[part.storage].wasmType)
		}
	}
}

// copyMemory copies a value from one settled memory place to another.
// Few leaves are copied one by one; anything else, and every structure that is not a value, with memory.copy.
func (generator *generator) copyMemory(target place, source place) {
	compilation := generator.compilation
	const mostLeavesCopiedSingly = 4
	leaves := compilation.leavesOf(target.placeType)
	isValue := compilation.isValueType(target.placeType)
	if isValue && len(leaves) <= mostLeavesCopiedSingly {
		for _, part := range leaves {
			generator.emitBase(target)
			generator.emitBase(source)
			generator.loadLeaf(source, part)
			generator.storeLeaf(target, part)
		}
		return
	}
	generator.materializeAddress(target)
	generator.materializeAddress(source)
	generator.emitInteger(compilation.sizeOf(target.placeType))
	generator.body.OpIndexPair(wasm.OpMemoryCopy, 0, 0)
}

func (generator *generator) materializeAddress(target place) {
	address := generator.addressOfPlace(target, plainType(kindU8).pointerTo())
	generator.materialize(&address)
}

// keepLeaves leaves count of the leaves on the stack, starting at leaf number first, and drops the others.
func (generator *generator) keepLeaves(leaves []leaf, first int, count int) {
	for position := len(leaves) - 1; position >= first+count; position-- {
		generator.body.Op(wasm.OpDrop)
	}
	if first == 0 {
		return
	}
	temporaries := make([]uint32, count)
	for position := count - 1; position >= 0; position-- {
		temporaries[position] = generator.takeTemporary(kindTable[leaves[first+position].storage].wasmType)
		generator.body.OpIndex(wasm.OpLocalSet, temporaries[position])
	}
	for position := 0; position < first; position++ {
		generator.body.Op(wasm.OpDrop)
	}
	for position := 0; position < count; position++ {
		generator.body.OpIndex(wasm.OpLocalGet, temporaries[position])
		generator.releaseTemporary(temporaries[position], kindTable[leaves[first+position].storage].wasmType)
	}
}

// pointerBase turns a pointer operand into the base of the memory place it leads to.
// A pointer in a local is used where it is; nothing is written for it.
func (generator *generator) pointerBase(pointer operand, span Span) place {
	target := place{kind: placeMemory, placeType: pointer.operandType().pointee(), local: noLocal}
	if generator.compilation.options.Safe {
		generator.checkedPointer(pointer, span)
		return target
	}
	if pointer.isPlace {
		if pointer.place.kind == placeLocal {
			target.base = baseLocal
			target.index = pointer.place.index
			return target
		}
		generator.loadPlace(pointer.place, span)
		return target
	}
	if pointer.value.isConstant {
		target.base = baseConstant
		target.offset = uint32(pointer.value.bits)
		return target
	}
	return target
}
