package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// castStep is how cast converts between two types: an instruction, or nothing when the bits stay.
type castStep struct {
	opcode    wasm.Opcode
	hasOpcode bool
	fromKind  typeKind
	toKind    typeKind
}

// castOperation looks up the table. The second result is false for a
// combination that cast does not convert.
func castOperation(from Type, to Type) (castStep, bool) {
	if !from.isValid() || !to.isValid() {
		return castStep{}, false
	}
	fromKind, toKind := from.arithmeticKind(), to.arithmeticKind()
	if fromKind == kindInvalid || toKind == kindInvalid {
		return castStep{}, false
	}
	step := castStep{fromKind: fromKind, toKind: toKind}
	if from.isFunction() || to.isFunction() {
		// A function value is the number of a table element: it converts to and from u32 and
		// to another function type, and a call checks the type of the function it finds.
		isBitCopy := (from.isFunction() || from == plainType(kindU32)) && (to.isFunction() || to == plainType(kindU32))
		return step, isBitCopy
	}
	if from.isPointer() || to.isPointer() {
		isBitCopy := (from.isPointer() || from.kind == kindU32) && (to.isPointer() || to.kind == kindU32)
		return step, isBitCopy
	}
	fromIsReal, toIsReal := from.isReal(), to.isReal()
	fromIsWide, toIsWide := isWideKind(fromKind), isWideKind(toKind)
	fromIsSigned, toIsSigned := kindTable[fromKind].isSigned, kindTable[toKind].isSigned
	bySign := func(isSigned bool, signed wasm.Opcode, unsigned wasm.Opcode) wasm.Opcode {
		if isSigned {
			return signed
		}
		return unsigned
	}
	switch {
	case !fromIsReal && !toIsReal:
		if fromIsWide == toIsWide {
			return step, true
		}
		step.opcode = wasm.OpI32WrapI64
		if toIsWide {
			step.opcode = bySign(fromIsSigned, wasm.OpI64ExtendI32S, wasm.OpI64ExtendI32U)
		}
	case !fromIsReal:
		switch {
		case toKind == kindF32 && !fromIsWide:
			step.opcode = bySign(fromIsSigned, wasm.OpF32ConvertI32S, wasm.OpF32ConvertI32U)
		case toKind == kindF32:
			step.opcode = bySign(fromIsSigned, wasm.OpF32ConvertI64S, wasm.OpF32ConvertI64U)
		case !fromIsWide:
			step.opcode = bySign(fromIsSigned, wasm.OpF64ConvertI32S, wasm.OpF64ConvertI32U)
		default:
			step.opcode = bySign(fromIsSigned, wasm.OpF64ConvertI64S, wasm.OpF64ConvertI64U)
		}
	case !toIsReal:
		switch {
		case fromKind == kindF32 && !toIsWide:
			step.opcode = bySign(toIsSigned, wasm.OpI32TruncSatF32S, wasm.OpI32TruncSatF32U)
		case fromKind == kindF32:
			step.opcode = bySign(toIsSigned, wasm.OpI64TruncSatF32S, wasm.OpI64TruncSatF32U)
		case !toIsWide:
			step.opcode = bySign(toIsSigned, wasm.OpI32TruncSatF64S, wasm.OpI32TruncSatF64U)
		default:
			step.opcode = bySign(toIsSigned, wasm.OpI64TruncSatF64S, wasm.OpI64TruncSatF64U)
		}
	case fromKind == toKind:
		return step, true
	case toKind == kindF64:
		step.opcode = wasm.OpF64PromoteF32
	default:
		step.opcode = wasm.OpF32DemoteF64
	}
	step.hasOpcode = true
	return step, true
}

func (generator *generator) generateCast(node *ExpressionNode) value {
	compilation := generator.compilation
	target := generator.resolveType(node.Type, usageCast)
	isLiteral, usesReal := generator.isLiteralOnly(node.Left)
	expected := Type{}
	keepsLiteralKind := target.isPointer() || target.isFunction() || (target.isNumber() && !(usesReal && target.isInteger()))
	if (isLiteral && keepsLiteralKind) || target.isFunction() {
		expected = target
	}
	inner := generator.generateExpression(node.Left, expected)
	if !inner.valueType.isValid() || !target.isValid() {
		return value{}
	}
	if target.isVector() || inner.valueType.isVector() {
		return generator.generateVectorCast(inner, target, node)
	}
	if inner.valueType == target && compilation.isValueType(target) {
		return inner
	}
	step, isConvertible := castOperation(inner.valueType, target)
	if !isConvertible {
		help := ""
		switch {
		case target.isSmallInteger():
			help = "small integers exist in memory only; keep the low bits with & 0xFF or & 0xFFFF"
		case target.isPointer() && inner.valueType.isInteger():
			help = "only u32 converts to a pointer; write cast(" + compilation.typeName(target) + ", cast(u32, …))"
		case inner.valueType.isPointer() && target.isInteger():
			help = "a pointer converts to u32 only"
		case inner.valueType.isVoid():
			help = "the function called has no result"
		case inner.valueType.isFunction() || target.isFunction():
			help = "a function value converts to u32, from u32 and to another function type"
		}
		generator.report(CodeInvalidCast, "cast cannot convert "+compilation.typeName(inner.valueType)+" to "+compilation.typeName(target), help, node.Span)
		return value{}
	}
	if inner.isConstant {
		bits := wrapToKind(step.toKind, inner.bits)
		if step.hasOpcode {
			bits = foldCast(step.fromKind, step.toKind, inner.bits)
		}
		return value{valueType: target, isConstant: true, isFolded: inner.isFolded, bits: bits}
	}
	if step.hasOpcode {
		generator.body.Op(step.opcode)
	}
	return value{valueType: target}
}
