package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// vectorCast is how cast converts between two vector types: an instruction, or nothing when
// the bits stay.
type vectorCast struct {
	isConvertible bool
	opcode        wasm.Opcode
}

// vectorCastOpcode looks up the cast row: i32x4 and u32x4 convert to
// and from f32x4 lane by lane; v128 and a lane type, and two lane types that differ in sign
// only, keep their bits; nothing else converts.
func vectorCastOpcode(from Type, to Type) vectorCast {
	if !from.isVector() || !to.isVector() {
		return vectorCast{}
	}
	keepsBits := from == to || from.kind == kindV128 || to.kind == kindV128 || laneTable[from.kind].otherSign == to.kind
	if keepsBits {
		return vectorCast{isConvertible: true}
	}
	switch {
	case to.kind == kindF32x4 && from.kind == kindI32x4:
		return vectorCast{isConvertible: true, opcode: wasm.OpF32x4ConvertI32x4S}
	case to.kind == kindF32x4 && from.kind == kindU32x4:
		return vectorCast{isConvertible: true, opcode: wasm.OpF32x4ConvertI32x4U}
	case from.kind == kindF32x4 && to.kind == kindI32x4:
		return vectorCast{isConvertible: true, opcode: wasm.OpI32x4TruncSatF32x4S}
	case from.kind == kindF32x4 && to.kind == kindU32x4:
		return vectorCast{isConvertible: true, opcode: wasm.OpI32x4TruncSatF32x4U}
	}
	return vectorCast{}
}

func vectorCastHelp(from Type, to Type, toName string) string {
	isInteger32 := func(vector Type) bool {
		return vector.isVector() && (vector.kind == kindI32x4 || vector.kind == kindU32x4)
	}
	switch {
	case to.hasLanes() && from == plainType(laneTable[to.kind].value):
		return "make a vector with " + toName + ".splat(…) or " + toName + ".make(…)"
	case from.hasLanes() && to == plainType(laneTable[from.kind].value):
		return "read one lane with …[0]"
	case !from.isVector() || !to.isVector():
		return ""
	case from.kind == kindF64x2 && isInteger32(to):
		return "write " + toName + ".trunc_sat_zero(…): the two results fill the low lanes"
	case isInteger32(from) && to.kind == kindF64x2:
		return "write f64x2.convert_low(…): the two low lanes are converted"
	case from.kind == kindF32x4 && to.kind == kindF64x2:
		return "write f64x2.promote_low(…): the two low lanes are converted"
	case from.kind == kindF64x2 && to.kind == kindF32x4:
		return "write f32x4.demote_zero(…): the two results fill the low lanes"
	}
	return toName + ".reinterpret(…) reads the bits of any vector as " + toName
}

// generateVectorCast generates cast(target, inner) when either type is a vector. The value is
// on the stack unless it is a scalar constant.
func (generator *generator) generateVectorCast(inner value, target Type, node *ExpressionNode) value {
	compilation := generator.compilation
	step := vectorCastOpcode(inner.valueType, target)
	if !step.isConvertible {
		toName := compilation.typeName(target)
		generator.report(CodeInvalidCast, "cast cannot convert "+compilation.typeName(inner.valueType)+" to "+toName, vectorCastHelp(inner.valueType, target, toName), node.Span)
		return value{}
	}
	if step.opcode != 0 {
		generator.body.Op(step.opcode)
	}
	return value{valueType: target}
}
