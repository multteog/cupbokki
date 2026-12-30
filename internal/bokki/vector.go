package bokki

import (
	"encoding/binary"

	"github.com/multteog/cupbokki/internal/wasm"
)

// A vector is one WebAssembly v128. Its lane type only chooses instructions.
//
// A vector is never a compile time constant: value.bits has 64 bits. The only vector the
// compiler computes itself is the literal of T.make and T.splat with constant arguments.

// laneFamily names the instructions lane types of one shape share.
type laneFamily uint8

const (
	familyNone laneFamily = iota
	familyInteger8
	familyInteger16
	familyInteger32
	familyInteger64
	familyReal32
	familyReal64
)

// laneInformation describes one lane type.
type laneInformation struct {
	family laneFamily
	count  uint8
	// element is the kind of one lane in memory, value the kind a lane has when it is read.
	element typeKind
	value   typeKind
	// mask is the lane type of the result of a comparison.
	mask typeKind
	// otherSign is the lane type of the same shape with the other sign, or kindInvalid.
	otherSign typeKind
}

// laneTable is read only. v128 has no lanes.
var laneTable = [kindF64x2 + 1]laneInformation{
	kindI8x16: {family: familyInteger8, count: 16, element: kindI8, value: kindI32, mask: kindI8x16, otherSign: kindU8x16},
	kindU8x16: {family: familyInteger8, count: 16, element: kindU8, value: kindU32, mask: kindI8x16, otherSign: kindI8x16},
	kindI16x8: {family: familyInteger16, count: 8, element: kindI16, value: kindI32, mask: kindI16x8, otherSign: kindU16x8},
	kindU16x8: {family: familyInteger16, count: 8, element: kindU16, value: kindU32, mask: kindI16x8, otherSign: kindI16x8},
	kindI32x4: {family: familyInteger32, count: 4, element: kindI32, value: kindI32, mask: kindI32x4, otherSign: kindU32x4},
	kindU32x4: {family: familyInteger32, count: 4, element: kindU32, value: kindU32, mask: kindI32x4, otherSign: kindI32x4},
	kindF32x4: {family: familyReal32, count: 4, element: kindF32, value: kindF32, mask: kindI32x4},
	kindI64x2: {family: familyInteger64, count: 2, element: kindI64, value: kindI64, mask: kindI64x2, otherSign: kindU64x2},
	kindU64x2: {family: familyInteger64, count: 2, element: kindU64, value: kindU64, mask: kindI64x2, otherSign: kindI64x2},
	kindF64x2: {family: familyReal64, count: 2, element: kindF64, value: kindF64, mask: kindI64x2},
}

// familyInstructions gives the instructions of one family. An instruction WebAssembly does not
// have is zero. For the reals the "signed" comparisons are the only ones.
type familyInstructions struct {
	splat           wasm.Opcode
	extractSigned   wasm.Opcode
	extractUnsigned wasm.Opcode
	replace         wasm.Opcode

	add      wasm.Opcode
	subtract wasm.Opcode
	multiply wasm.Opcode
	divide   wasm.Opcode
	negate   wasm.Opcode

	shiftLeft          wasm.Opcode
	shiftRightSigned   wasm.Opcode
	shiftRightUnsigned wasm.Opcode

	equal                wasm.Opcode
	notEqual             wasm.Opcode
	lessSigned           wasm.Opcode
	lessUnsigned         wasm.Opcode
	greaterSigned        wasm.Opcode
	greaterUnsigned      wasm.Opcode
	lessEqualSigned      wasm.Opcode
	lessEqualUnsigned    wasm.Opcode
	greaterEqualSigned   wasm.Opcode
	greaterEqualUnsigned wasm.Opcode

	loadSplat wasm.Opcode
	loadZero  wasm.Opcode
	loadLane  wasm.Opcode
	storeLane wasm.Opcode
	// loadExtendSigned and loadExtendUnsigned read lanes of half the width and widen them.
	loadExtendSigned   wasm.Opcode
	loadExtendUnsigned wasm.Opcode
	loadExtendName     string
}

// familyTable is read only.
var familyTable = [...]familyInstructions{
	familyInteger8: {
		splat: wasm.OpI8x16Splat, extractSigned: wasm.OpI8x16ExtractLaneS, extractUnsigned: wasm.OpI8x16ExtractLaneU, replace: wasm.OpI8x16ReplaceLane,
		add: wasm.OpI8x16Add, subtract: wasm.OpI8x16Sub, negate: wasm.OpI8x16Neg,
		shiftLeft: wasm.OpI8x16Shl, shiftRightSigned: wasm.OpI8x16ShrS, shiftRightUnsigned: wasm.OpI8x16ShrU,
		equal: wasm.OpI8x16Eq, notEqual: wasm.OpI8x16Ne,
		lessSigned: wasm.OpI8x16LtS, lessUnsigned: wasm.OpI8x16LtU, greaterSigned: wasm.OpI8x16GtS, greaterUnsigned: wasm.OpI8x16GtU,
		lessEqualSigned: wasm.OpI8x16LeS, lessEqualUnsigned: wasm.OpI8x16LeU, greaterEqualSigned: wasm.OpI8x16GeS, greaterEqualUnsigned: wasm.OpI8x16GeU,
		loadSplat: wasm.OpV128Load8Splat, loadLane: wasm.OpV128Load8Lane, storeLane: wasm.OpV128Store8Lane,
	},
	familyInteger16: {
		splat: wasm.OpI16x8Splat, extractSigned: wasm.OpI16x8ExtractLaneS, extractUnsigned: wasm.OpI16x8ExtractLaneU, replace: wasm.OpI16x8ReplaceLane,
		add: wasm.OpI16x8Add, subtract: wasm.OpI16x8Sub, multiply: wasm.OpI16x8Mul, negate: wasm.OpI16x8Neg,
		shiftLeft: wasm.OpI16x8Shl, shiftRightSigned: wasm.OpI16x8ShrS, shiftRightUnsigned: wasm.OpI16x8ShrU,
		equal: wasm.OpI16x8Eq, notEqual: wasm.OpI16x8Ne,
		lessSigned: wasm.OpI16x8LtS, lessUnsigned: wasm.OpI16x8LtU, greaterSigned: wasm.OpI16x8GtS, greaterUnsigned: wasm.OpI16x8GtU,
		lessEqualSigned: wasm.OpI16x8LeS, lessEqualUnsigned: wasm.OpI16x8LeU, greaterEqualSigned: wasm.OpI16x8GeS, greaterEqualUnsigned: wasm.OpI16x8GeU,
		loadSplat: wasm.OpV128Load16Splat, loadLane: wasm.OpV128Load16Lane, storeLane: wasm.OpV128Store16Lane,
		loadExtendSigned: wasm.OpV128Load8x8S, loadExtendUnsigned: wasm.OpV128Load8x8U, loadExtendName: "load8x8",
	},
	familyInteger32: {
		splat: wasm.OpI32x4Splat, extractSigned: wasm.OpI32x4ExtractLane, extractUnsigned: wasm.OpI32x4ExtractLane, replace: wasm.OpI32x4ReplaceLane,
		add: wasm.OpI32x4Add, subtract: wasm.OpI32x4Sub, multiply: wasm.OpI32x4Mul, negate: wasm.OpI32x4Neg,
		shiftLeft: wasm.OpI32x4Shl, shiftRightSigned: wasm.OpI32x4ShrS, shiftRightUnsigned: wasm.OpI32x4ShrU,
		equal: wasm.OpI32x4Eq, notEqual: wasm.OpI32x4Ne,
		lessSigned: wasm.OpI32x4LtS, lessUnsigned: wasm.OpI32x4LtU, greaterSigned: wasm.OpI32x4GtS, greaterUnsigned: wasm.OpI32x4GtU,
		lessEqualSigned: wasm.OpI32x4LeS, lessEqualUnsigned: wasm.OpI32x4LeU, greaterEqualSigned: wasm.OpI32x4GeS, greaterEqualUnsigned: wasm.OpI32x4GeU,
		loadSplat: wasm.OpV128Load32Splat, loadZero: wasm.OpV128Load32Zero, loadLane: wasm.OpV128Load32Lane, storeLane: wasm.OpV128Store32Lane,
		loadExtendSigned: wasm.OpV128Load16x4S, loadExtendUnsigned: wasm.OpV128Load16x4U, loadExtendName: "load16x4",
	},
	familyInteger64: {
		splat: wasm.OpI64x2Splat, extractSigned: wasm.OpI64x2ExtractLane, extractUnsigned: wasm.OpI64x2ExtractLane, replace: wasm.OpI64x2ReplaceLane,
		add: wasm.OpI64x2Add, subtract: wasm.OpI64x2Sub, multiply: wasm.OpI64x2Mul, negate: wasm.OpI64x2Neg,
		shiftLeft: wasm.OpI64x2Shl, shiftRightSigned: wasm.OpI64x2ShrS, shiftRightUnsigned: wasm.OpI64x2ShrU,
		equal: wasm.OpI64x2Eq, notEqual: wasm.OpI64x2Ne,
		lessSigned: wasm.OpI64x2LtS, greaterSigned: wasm.OpI64x2GtS, lessEqualSigned: wasm.OpI64x2LeS, greaterEqualSigned: wasm.OpI64x2GeS,
		loadSplat: wasm.OpV128Load64Splat, loadZero: wasm.OpV128Load64Zero, loadLane: wasm.OpV128Load64Lane, storeLane: wasm.OpV128Store64Lane,
		loadExtendSigned: wasm.OpV128Load32x2S, loadExtendUnsigned: wasm.OpV128Load32x2U, loadExtendName: "load32x2",
	},
	familyReal32: {
		splat: wasm.OpF32x4Splat, extractSigned: wasm.OpF32x4ExtractLane, replace: wasm.OpF32x4ReplaceLane,
		add: wasm.OpF32x4Add, subtract: wasm.OpF32x4Sub, multiply: wasm.OpF32x4Mul, divide: wasm.OpF32x4Div, negate: wasm.OpF32x4Neg,
		equal: wasm.OpF32x4Eq, notEqual: wasm.OpF32x4Ne,
		lessSigned: wasm.OpF32x4Lt, greaterSigned: wasm.OpF32x4Gt, lessEqualSigned: wasm.OpF32x4Le, greaterEqualSigned: wasm.OpF32x4Ge,
		loadSplat: wasm.OpV128Load32Splat, loadZero: wasm.OpV128Load32Zero, loadLane: wasm.OpV128Load32Lane, storeLane: wasm.OpV128Store32Lane,
	},
	familyReal64: {
		splat: wasm.OpF64x2Splat, extractSigned: wasm.OpF64x2ExtractLane, replace: wasm.OpF64x2ReplaceLane,
		add: wasm.OpF64x2Add, subtract: wasm.OpF64x2Sub, multiply: wasm.OpF64x2Mul, divide: wasm.OpF64x2Div, negate: wasm.OpF64x2Neg,
		equal: wasm.OpF64x2Eq, notEqual: wasm.OpF64x2Ne,
		lessSigned: wasm.OpF64x2Lt, greaterSigned: wasm.OpF64x2Gt, lessEqualSigned: wasm.OpF64x2Le, greaterEqualSigned: wasm.OpF64x2Ge,
		loadSplat: wasm.OpV128Load64Splat, loadZero: wasm.OpV128Load64Zero, loadLane: wasm.OpV128Load64Lane, storeLane: wasm.OpV128Store64Lane,
	},
}

func lanesOf(kind typeKind) *laneInformation {
	return &laneTable[kind]
}

func instructionsOf(kind typeKind) *familyInstructions {
	return &familyTable[laneTable[kind].family]
}

// hasLanes reports whether the type is one of the ten lane types: a vector other than v128.
func (valueType Type) hasLanes() bool {
	return valueType.isVector() && valueType.kind != kindV128
}

func (valueType Type) hasIntegerLanes() bool {
	if !valueType.hasLanes() {
		return false
	}
	family := laneTable[valueType.kind].family
	return family != familyReal32 && family != familyReal64
}

func (valueType Type) hasRealLanes() bool {
	return valueType.hasLanes() && !valueType.hasIntegerLanes()
}

func signedOpcode(isSigned bool, signed wasm.Opcode, unsigned wasm.Opcode) wasm.Opcode {
	if isSigned {
		return signed
	}
	return unsigned
}

func (generator *generator) emitVectorConstant(bytes [16]byte) {
	// A repeated bit pattern needs only a scalar constant and a splat.
	// Use integer lanes even for floating-point data to preserve NaN payloads
	// and signed zeros. Keep global initializers on the constant-only path.
	// Only the outermost loop in a size build can use a short splat.
	// Materializing a wide scalar and broadcasting it can cost more than
	// a vector literal on every iteration of a SIMD kernel.
	if options := generator.compilation.options; !options.Unoptimized && (options.Shrink || (generator.loopDepth == 0 && options.OptimizeLoops)) {
		low := binary.LittleEndian.Uint64(bytes[:])
		if low == binary.LittleEndian.Uint64(bytes[8:]) {
			lane32 := uint32(low) == uint32(low>>32)
			value := int64(low)
			if lane32 {
				value = int64(int32(low))
			}
			if generator.loopDepth == 0 || (generator.loopDepth == 1 && value >= -64 && value <= 63) {
				if lane32 {
					generator.emitInteger(uint32(low))
					generator.body.Op(wasm.OpI32x4Splat)
				} else {
					generator.body.OpI64(wasm.OpI64Const, value)
					generator.body.Op(wasm.OpI64x2Splat)
				}
				return
			}
		}
	}
	generator.body.OpBytes16(wasm.OpV128Const, bytes)
}

// writeLane puts the low bytes of a constant lane into the bytes of a vector constant.
func writeLane(bytes *[16]byte, kind typeKind, lane int, bits uint64) {
	size := int(kindTable[laneTable[kind].element].size)
	for position := 0; position < size; position++ {
		bytes[lane*size+position] = byte(bits >> (8 * position))
	}
}

// ───────────────────────────── lanes ─────────────────────────────

// laneNumber evaluates a lane number, which is written into the instruction: a constant
// integer below limit.
func (generator *generator) laneNumber(index ExpressionIndex, limit uint32, role string) (uint8, bool) {
	number := generator.constantExpression(index, Type{}, role)
	if !number.valueType.isValid() {
		return 0, false
	}
	span := generator.tree.Expressions[index].Span
	isCount := number.valueType == plainType(kindI32) || number.valueType == plainType(kindU32)
	if !isCount {
		generator.report(CodeIndexType, role+" has type i32 or u32, not "+generator.compilation.typeName(number.valueType), "", span)
		return 0, false
	}
	if uint32(number.bits) >= limit {
		generator.report(CodeLaneNumber, role+" is "+generator.text(span)+", but it has to be below "+unsignedText(uint64(limit)), "", span)
		return 0, false
	}
	return uint8(number.bits), true
}

// laneOperand gives v[lane]. A vector in memory has its lanes at their own addresses, so the
// lane is the place of one element. A vector in a local or a global gives a place that
// extract_lane reads and replace_lane writes. A vector that is no place gives the lane as a value.
func (generator *generator) laneOperand(base operand, node *ExpressionNode) operand {
	vectorType := base.operandType()
	if !vectorType.hasLanes() {
		generator.report(CodeNotIndexable, "a v128 has no lanes", "give it a lane type with cast, such as cast(u8x16, …)", node.Span)
		generator.generateExpression(node.Right, Type{})
		return operand{}
	}
	lanes := lanesOf(vectorType.kind)
	foundBefore := len(generator.found)
	lane, isKnown := generator.laneNumber(node.Right, uint32(lanes.count), "the lane number")
	if !isKnown {
		isComputed := len(generator.found) == foundBefore+1 && generator.found[foundBefore].Code == CodeNotConstant
		if isComputed {
			generator.found[foundBefore].Help = "the lane number in brackets is a constant; a lane whose number is computed is read with " + kindTable[vectorType.kind].name + ".lane(vector, index)"
		}
		return operand{}
	}
	if !base.isPlace {
		generator.extractLane(vectorType.kind, lane)
		return valueOperand(value{valueType: plainType(lanes.value)})
	}
	target := base.place
	target.placeType = plainType(lanes.element)
	target.isLane = true
	if target.kind == placeMemory {
		target.offset += uint32(lane) * kindTable[lanes.element].size
	} else {
		target.offset = uint32(lane)
	}
	return placeOperand(target)
}

func (generator *generator) extractLane(kind typeKind, lane uint8) {
	instructions := instructionsOf(kind)
	generator.body.OpLane(signedOpcode(kindTable[kind].isSigned, instructions.extractSigned, instructions.extractUnsigned), lane)
}

// laneVectorKind returns the lane type a lane place belongs to: the element kind decides it.
func laneVectorKind(element typeKind) typeKind {
	for kind := kindI8x16; kind <= kindF64x2; kind++ {
		if laneTable[kind].element == element {
			return kind
		}
	}
	return kindInvalid
}

// isRegisterLane reports whether a place is a lane of a vector held in a local or a global.
func (target place) isRegisterLane() bool {
	return target.isLane && target.kind != placeMemory
}

func (generator *generator) emitLaneVector(target place) {
	if target.kind == placeGlobal {
		generator.body.OpIndex(wasm.OpGlobalGet, target.index)
		return
	}
	generator.body.OpIndex(wasm.OpLocalGet, target.index)
}

// loadRegisterLane reads a lane of a vector in a local or a global.
func (generator *generator) loadRegisterLane(target place) value {
	generator.emitLaneVector(target)
	generator.extractLane(laneVectorKind(target.placeType.kind), uint8(target.offset))
	return value{valueType: target.placeType.valueTypeOf()}
}

// assignRegisterLane generates "v[lane] = value" and "v[lane] op= value" for a vector in a
// local or a global. The new lane is computed first, as the value of any assignment is, and
// only then is the vector read again: the value may be a call that changes a global vector.
func (generator *generator) assignRegisterLane(target place, node *StatementNode) {
	vectorKind := laneVectorKind(target.placeType.kind)
	lane := uint8(target.offset)
	laneType := target.placeType.valueTypeOf()
	if node.Operator == TokenAssign {
		found := generator.generateValue(node.Value, laneType)
		span := generator.tree.Expressions[node.Value].Span
		if !generator.expectType(found.valueType, laneType, span, "the assigned value") {
			return
		}
	} else {
		operator := binaryOperatorOf(node.Operator)
		generator.loadRegisterLane(target)
		right := generator.generateExpression(node.Value, partnerType(operator, laneType, true))
		result, _ := generator.applyBinary(operator, value{valueType: laneType}, right, node.Span, useValue)
		if !result.valueType.isValid() {
			return
		}
	}
	wasmType := kindTable[laneType.kind].wasmType
	temporary := generator.takeTemporary(wasmType)
	generator.body.OpIndex(wasm.OpLocalSet, temporary)
	generator.emitLaneVector(target)
	generator.body.OpIndex(wasm.OpLocalGet, temporary)
	generator.releaseTemporary(temporary, wasmType)
	generator.body.OpLane(instructionsOf(vectorKind).replace, lane)
	if target.kind == placeGlobal {
		generator.body.OpIndex(wasm.OpGlobalSet, target.index)
		return
	}
	generator.body.OpIndex(wasm.OpLocalSet, target.index)
}

// ───────────────────────────── the boundary of the module ─────────────────────────────

// checkVectorBoundary reports vectors in the signatures the host sees: the functions the entry
// file exports and every host function. JavaScript has no value for a v128.
func (compilation *compilation) checkVectorBoundary() {
	for _, information := range compilation.functions {
		if !information.isExported || information.file != 0 {
			continue
		}
		file := compilation.files[information.file]
		declaration := &file.tree.Functions[information.declaration]
		file.declarations.checkBoundarySignature(&information.signature, declaration.Result, declaration.Parameters, "the exported function '"+information.name+"'")
	}
	for _, information := range compilation.hostFunctions {
		file := compilation.files[information.file]
		prototype := &file.tree.Prototypes[information.prototype]
		file.declarations.checkBoundarySignature(&information.signature, prototype.Result, prototype.Parameters, "the host function '"+information.name+"'")
	}
}

func (compilation *compilation) holdsVector(valueType Type) bool {
	for _, part := range compilation.leavesOf(valueType) {
		if part.storage == kindV128 {
			return true
		}
	}
	return false
}

func (generator *generator) checkBoundarySignature(checked *signature, result TypeIndex, parameters Range, owner string) {
	compilation := generator.compilation
	const help = "a vector cannot cross the boundary of the module; pass a pointer to it or its lanes"
	describe := func(valueType Type) string {
		if valueType.isVector() {
			return "the vector type " + compilation.typeName(valueType)
		}
		return "the type " + compilation.typeName(valueType) + ", which holds a vector"
	}
	if checked.result.isValid() && compilation.holdsVector(checked.result) {
		generator.report(CodeVectorBoundary, "the result of "+owner+" has "+describe(checked.result), help, generator.tree.Types[result].Span)
	}
	declared := generator.tree.ParameterList(parameters)
	for position, parameter := range checked.parameters {
		if !parameter.parameterType.isValid() || !compilation.holdsVector(parameter.parameterType) {
			continue
		}
		name := parameter.text
		generator.report(CodeVectorBoundary, "the parameter '"+name+"' of "+owner+" has "+describe(parameter.parameterType), help, generator.tree.Types[declared[position].Type].Span)
	}
}
