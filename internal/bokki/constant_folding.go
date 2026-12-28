package bokki

import "math"

// Folding computes at compile time exactly what the WebAssembly instruction would compute.
// Constants are kept as bits: see value.

func wrapToKind(kind typeKind, bits uint64) uint64 {
	if isWideKind(kind) {
		return bits
	}
	return bits & 0xFFFFFFFF
}

func truthBits(truth bool) uint64 {
	if truth {
		return 1
	}
	return 0
}

// signedOf reads the bits of an integer of the kind as a signed number.
func signedOf(kind typeKind, bits uint64) int64 {
	if isWideKind(kind) {
		return int64(bits)
	}
	return int64(int32(uint32(bits)))
}

func foldNegation(kind typeKind, bits uint64) uint64 {
	switch kind {
	case kindF32:
		return bits ^ 0x80000000
	case kindF64:
		return bits ^ 0x8000000000000000
	}
	return wrapToKind(kind, -bits)
}

// foldBinary computes an operator on two constants of one kind. fault is not empty when the
// instruction would trap.
func foldBinary(operator TokenKind, kind typeKind, left uint64, right uint64) (bits uint64, fault string) {
	switch kind {
	case kindF32:
		return foldReal(operator, float64(math.Float32frombits(uint32(left))), float64(math.Float32frombits(uint32(right))), true), ""
	case kindF64:
		return foldReal(operator, math.Float64frombits(left), math.Float64frombits(right), false), ""
	}
	isSigned := kindTable[kind].isSigned
	width := uint64(32)
	if isWideKind(kind) {
		width = 64
	}
	signedLeft, signedRight := signedOf(kind, left), signedOf(kind, right)
	switch operator {
	case TokenPlus:
		bits = left + right
	case TokenMinus:
		bits = left - right
	case TokenStar:
		bits = left * right
	case TokenSlash, TokenPercent:
		if right == 0 {
			return 0, "the constant expression divides by zero"
		}
		isDivision := operator == TokenSlash
		switch {
		case !isSigned && isDivision:
			bits = left / right
		case !isSigned:
			bits = left % right
		case signedRight == -1 && isDivision:
			smallest := int64(-1) << (width - 1)
			if signedLeft == smallest {
				return 0, "the constant expression divides the smallest integer by -1, which does not fit"
			}
			bits = uint64(-signedLeft)
		case signedRight == -1:
			bits = 0
		case isDivision:
			bits = uint64(signedLeft / signedRight)
		default:
			bits = uint64(signedLeft % signedRight)
		}
	case TokenAmpersand:
		bits = left & right
	case TokenPipe:
		bits = left | right
	case TokenCaret:
		bits = left ^ right
	case TokenShiftLeft:
		bits = left << (right & (width - 1))
	case TokenShiftRight:
		if isSigned {
			bits = uint64(signedLeft >> (right & (width - 1)))
		} else {
			bits = left >> (right & (width - 1))
		}
	case TokenEqual:
		return truthBits(left == right), ""
	case TokenNotEqual:
		return truthBits(left != right), ""
	case TokenLess:
		return truthBits((isSigned && signedLeft < signedRight) || (!isSigned && left < right)), ""
	case TokenLessEqual:
		return truthBits((isSigned && signedLeft <= signedRight) || (!isSigned && left <= right)), ""
	case TokenGreater:
		return truthBits((isSigned && signedLeft > signedRight) || (!isSigned && left > right)), ""
	case TokenGreaterEqual:
		return truthBits((isSigned && signedLeft >= signedRight) || (!isSigned && left >= right)), ""
	}
	return wrapToKind(kind, bits), ""
}

func foldReal(operator TokenKind, left float64, right float64, isNarrow bool) uint64 {
	var result float64
	switch operator {
	case TokenPlus:
		result = left + right
	case TokenMinus:
		result = left - right
	case TokenStar:
		result = left * right
	case TokenSlash:
		result = left / right
	case TokenEqual:
		return truthBits(left == right)
	case TokenNotEqual:
		return truthBits(left != right)
	case TokenLess:
		return truthBits(left < right)
	case TokenLessEqual:
		return truthBits(left <= right)
	case TokenGreater:
		return truthBits(left > right)
	case TokenGreaterEqual:
		return truthBits(left >= right)
	}
	if isNarrow {
		// Two f32 operands are exact in f64, and rounding the f64 result once gives the f32 result
		// for + - * /.
		return uint64(math.Float32bits(float32(result)))
	}
	return math.Float64bits(result)
}

// realOf reads a constant of an integer or real kind as a real number.
func realOf(kind typeKind, bits uint64) float64 {
	switch kind {
	case kindF32:
		return float64(math.Float32frombits(uint32(bits)))
	case kindF64:
		return math.Float64frombits(bits)
	case kindI32, kindI64:
		return float64(signedOf(kind, bits))
	}
	return float64(bits)
}

// foldCast converts a constant between two scalar kinds as cast does at run time.
// A pointer is passed as kindU32.
func foldCast(from typeKind, to typeKind, bits uint64) uint64 {
	fromIsReal := from == kindF32 || from == kindF64
	toIsReal := to == kindF32 || to == kindF64
	switch {
	case !fromIsReal && !toIsReal:
		if isWideKind(from) || !kindTable[from].isSigned {
			return wrapToKind(to, bits)
		}
		return wrapToKind(to, uint64(signedOf(from, bits)))
	case !fromIsReal && to == kindF32:
		if kindTable[from].isSigned {
			return uint64(math.Float32bits(float32(signedOf(from, bits))))
		}
		return uint64(math.Float32bits(float32(bits)))
	case !fromIsReal:
		if kindTable[from].isSigned {
			return math.Float64bits(float64(signedOf(from, bits)))
		}
		return math.Float64bits(float64(bits))
	case to == kindF32:
		return uint64(math.Float32bits(float32(realOf(from, bits))))
	case to == kindF64:
		return math.Float64bits(realOf(from, bits))
	}
	return wrapToKind(to, truncateSaturating(realOf(from, bits), to))
}

// truncateSaturating is the trunc_sat instruction: towards zero, the nearest end of the range
// when the number lies outside it, and 0 for NaN.
func truncateSaturating(real float64, to typeKind) uint64 {
	if real != real {
		return 0
	}
	real = math.Trunc(real)
	switch to {
	case kindI32:
		switch {
		case real <= math.MinInt32:
			return uint64(uint32(0x80000000))
		case real >= math.MaxInt32:
			return math.MaxInt32
		}
		return uint64(uint32(int32(real)))
	case kindU32:
		switch {
		case real <= 0:
			return 0
		case real >= math.MaxUint32:
			return math.MaxUint32
		}
		return uint64(uint32(real))
	case kindI64:
		switch {
		case real <= math.MinInt64:
			return 1 << 63
		case real >= math.MaxInt64:
			return math.MaxInt64
		}
		return uint64(int64(real))
	}
	switch {
	case real <= 0:
		return 0
	case real >= math.MaxUint64:
		return math.MaxUint64
	}
	return uint64(real)
}
