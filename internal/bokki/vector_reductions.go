package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// The vector built-ins that are a few instructions and that every program with vectors wrote
// by hand:
//
//	T.reduce_add(v)  T.reduce_min(v)  T.reduce_max(v)   all lanes combined into one lane value
//	T.lane(v, index)                                     the lane whose number is computed
//	T.select(whenTrue, whenFalse, mask)                  v128.bitselect with a comparison mask
//
// None of them branches or reads memory.

type reduction uint8

const (
	reductionAdd reduction = iota
	reductionMinimum
	reductionMaximum
)

// reductionInstructions gives what a reduction of one lane type is made of: the instruction
// that combines two vectors lane by lane, or zero where WebAssembly has none, and the scalar
// instruction that combines the two lanes of a vector of 64 bit lanes.
func reductionInstructions(kind typeKind, operation reduction) (vector wasm.Opcode, scalar wasm.Opcode) {
	isSigned := kindTable[kind].isSigned
	family := laneTable[kind].family
	switch operation {
	case reductionAdd:
		switch family {
		case familyInteger32:
			return wasm.OpI32x4Add, 0
		case familyReal32:
			return wasm.OpF32x4Add, 0
		case familyInteger64:
			return 0, wasm.OpI64Add
		case familyReal64:
			return 0, wasm.OpF64Add
		}
	case reductionMinimum:
		switch family {
		case familyInteger8:
			return signedOpcode(isSigned, wasm.OpI8x16MinS, wasm.OpI8x16MinU), 0
		case familyInteger16:
			return signedOpcode(isSigned, wasm.OpI16x8MinS, wasm.OpI16x8MinU), 0
		case familyInteger32:
			return signedOpcode(isSigned, wasm.OpI32x4MinS, wasm.OpI32x4MinU), 0
		case familyReal32:
			return wasm.OpF32x4Min, 0
		case familyInteger64:
			return 0, signedOpcode(isSigned, wasm.OpI64LtS, wasm.OpI64LtU)
		case familyReal64:
			return 0, wasm.OpF64Min
		}
	case reductionMaximum:
		switch family {
		case familyInteger8:
			return signedOpcode(isSigned, wasm.OpI8x16MaxS, wasm.OpI8x16MaxU), 0
		case familyInteger16:
			return signedOpcode(isSigned, wasm.OpI16x8MaxS, wasm.OpI16x8MaxU), 0
		case familyInteger32:
			return signedOpcode(isSigned, wasm.OpI32x4MaxS, wasm.OpI32x4MaxU), 0
		case familyReal32:
			return wasm.OpF32x4Max, 0
		case familyInteger64:
			return 0, signedOpcode(isSigned, wasm.OpI64GtS, wasm.OpI64GtU)
		case familyReal64:
			return 0, wasm.OpF64Max
		}
	}
	return 0, 0
}

// generateReduction generates T.reduce_add(v), T.reduce_min(v) and T.reduce_max(v): one value
// of the type a lane has when it is read.
//
// The lanes are combined in pairs of neighbours, then the pairs in pairs, and so on:
// ((v[0] + v[1]) + (v[2] + v[3])) for four lanes. That order matters for the sum of reals only.
// The sum of lanes of 8 and 16 bits is the sum of the lane values as they are read, which
// always fits; the sum of lanes of 32 and 64 bits wraps around.
func (generator *generator) generateReduction(call *vectorCall, operation reduction) value {
	if !generator.checkVectorArgumentCount(call, 1) {
		return generator.abandonArguments(call.arguments)
	}
	if !generator.generateTypedArgument(call, 0, call.vectorType) {
		return value{}
	}
	kind := call.vectorType.kind
	lanes := lanesOf(kind)
	result := value{valueType: plainType(lanes.value)}
	isSigned := kindTable[kind].isSigned
	if operation == reductionAdd && lanes.family == familyInteger8 {
		generator.body.Op(signedOpcode(isSigned, wasm.OpI16x8ExtaddPairwiseI8x16S, wasm.OpI16x8ExtaddPairwiseI8x16U))
		kind = signedKind(isSigned, kindI16x8, kindU16x8)
	}
	if operation == reductionAdd && laneTable[kind].family == familyInteger16 {
		generator.body.Op(signedOpcode(isSigned, wasm.OpI32x4ExtaddPairwiseI16x8S, wasm.OpI32x4ExtaddPairwiseI16x8U))
		kind = signedKind(isSigned, kindI32x4, kindU32x4)
	}
	vector, scalar := reductionInstructions(kind, operation)
	temporary := generator.takeTemporary(wasm.V128)
	defer generator.releaseTemporary(temporary, wasm.V128)
	if vector != 0 {
		generator.foldLanes(kind, vector, temporary)
		generator.extractLane(kind, 0)
		return result
	}
	generator.body.OpIndex(wasm.OpLocalTee, temporary)
	generator.extractLane(kind, 0)
	generator.body.OpIndex(wasm.OpLocalGet, temporary)
	generator.extractLane(kind, 1)
	if laneTable[kind].family == familyInteger64 && operation != reductionAdd {
		// 64 bit integers have no instruction for the smaller of two: compare and select.
		generator.body.OpIndex(wasm.OpLocalGet, temporary)
		generator.extractLane(kind, 0)
		generator.body.OpIndex(wasm.OpLocalGet, temporary)
		generator.extractLane(kind, 1)
		generator.body.Op(scalar)
		generator.body.Op(wasm.OpSelect)
		return result
	}
	generator.body.Op(scalar)
	return result
}

func signedKind(isSigned bool, signed typeKind, unsigned typeKind) typeKind {
	if isSigned {
		return signed
	}
	return unsigned
}

// foldLanes combines all lanes of the vector on the stack into its lane 0 with an instruction
// that works lane by lane: first every lane with its neighbour, then every pair with the pair
// next to it, and so on. The other lanes hold the same value afterwards.
func (generator *generator) foldLanes(kind typeKind, combine wasm.Opcode, temporary uint32) {
	lanes := lanesOf(kind)
	laneCount := int(lanes.count)
	laneSize := int(kindTable[lanes.element].size)
	for distance := 1; distance < laneCount; distance *= 2 {
		var partner [16]byte
		for lane := 0; lane < laneCount; lane++ {
			for part := 0; part < laneSize; part++ {
				partner[lane*laneSize+part] = byte((lane^distance)*laneSize + part)
			}
		}
		generator.body.OpIndex(wasm.OpLocalTee, temporary)
		generator.body.OpIndex(wasm.OpLocalGet, temporary)
		generator.body.OpIndex(wasm.OpLocalGet, temporary)
		generator.body.OpBytes16(wasm.OpI8x16Shuffle, partner)
		generator.body.Op(combine)
	}
}

// generateVariableLane generates T.lane(v, index): the lane with the number index, which need
// not be a constant. Only the low bits of the index count, so the number wraps around at the
// number of lanes and nothing traps.
//
// The lane is moved to lane 0 with a swizzle whose selector is computed from the index:
// every byte of the selector is index * size plus the number of the byte in its lane.
func (generator *generator) generateVariableLane(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 2) {
		return generator.abandonArguments(call.arguments)
	}
	kind := call.vectorType.kind
	lanes := lanesOf(kind)
	isValid := generator.generateTypedArgument(call, 0, call.vectorType)
	index := generator.generateExpression(call.arguments[1], plainType(kindU32))
	span := generator.tree.Expressions[call.arguments[1]].Span
	isCount := index.valueType == plainType(kindI32) || index.valueType == plainType(kindU32)
	if index.valueType.isValid() && !isCount {
		generator.report(CodeIndexType, call.role(1)+" has type i32 or u32, not "+generator.compilation.typeName(index.valueType), "", span)
	}
	if !isValid || !isCount {
		return value{}
	}
	result := value{valueType: plainType(lanes.value)}
	lastLane := uint32(lanes.count) - 1
	if index.isConstant {
		generator.extractLane(kind, uint8(uint32(index.bits)&lastLane))
		return result
	}
	laneSize := kindTable[lanes.element].size
	generator.emitInteger(lastLane)
	generator.body.Op(wasm.OpI32And)
	if laneSize > 1 {
		shift := uint32(0)
		for uint32(1)<<shift < laneSize {
			shift++
		}
		generator.emitInteger(shift)
		generator.body.Op(wasm.OpI32Shl)
	}
	generator.body.Op(wasm.OpI8x16Splat)
	if laneSize > 1 {
		var byteInLane [16]byte
		for position := range byteInLane {
			byteInLane[position] = byte(uint32(position) % laneSize)
		}
		generator.emitVectorConstant(byteInLane)
		generator.body.Op(wasm.OpI8x16Add)
	}
	generator.body.Op(wasm.OpI8x16Swizzle)
	generator.extractLane(kind, 0)
	return result
}

// generateVectorSelect generates T.select(whenTrue, whenFalse, mask) for a lane type T: the
// bits of whenTrue where the mask has a one and the bits of whenFalse elsewhere. The mask has
// the type a comparison of two T gives, whose lanes are all ones or all zeros, so that whole
// lanes are chosen. The operands stand in the order of the scalar T.select, and all three are
// evaluated.
func (generator *generator) generateVectorSelect(call *vectorCall) value {
	if !generator.checkVectorArgumentCount(call, 3) {
		return generator.abandonArguments(call.arguments)
	}
	maskType := plainType(lanesOf(call.vectorType.kind).mask)
	isValid := generator.generateTypedArgument(call, 0, call.vectorType)
	isValid = generator.generateTypedArgument(call, 1, call.vectorType) && isValid
	isValid = generator.generateTypedArgument(call, 2, maskType) && isValid
	if !isValid {
		return value{}
	}
	generator.body.Op(wasm.OpV128Bitselect)
	return value{valueType: call.vectorType}
}
