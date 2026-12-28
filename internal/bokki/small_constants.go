package bokki

// A small integer (i8 u8 i16 u16) exists in memory only, and a value that is stored in one
// keeps its low bits. A constant that is stored has to be a number the place can hold: it lies
// in the signed or in the unsigned range of the width, so that -1 and 255 are both bytes and
// 300 is none. The rule is the same for an assignment, for a field of make and for the list of
// a global array.

func smallWidth(kind typeKind) uint {
	if kind == kindI8 || kind == kindU8 {
		return 8
	}
	return 16
}

// smallBits gives what a small integer holds after the low bits of a 32 bit value were stored
// in it, as the value that is read back.
func smallBits(kind typeKind, bits uint64) uint64 {
	switch kind {
	case kindI8:
		return uint64(uint32(int32(int8(bits))))
	case kindI16:
		return uint64(uint32(int32(int16(bits))))
	case kindU8:
		return bits & 0xFF
	}
	return bits & 0xFFFF
}

// fitsSmall reports whether a 32 bit constant is a number that a small integer of the kind can
// hold, read as signed or as unsigned. The 32 bits are read as signed, so that ~0 of an u32
// is the -1 it is as bits.
func fitsSmall(kind typeKind, bits uint64) bool {
	number := int64(int32(uint32(bits)))
	width := smallWidth(kind)
	return number >= -(int64(1)<<(width-1)) && number < int64(1)<<width
}

func signedText(number int64) string {
	if number < 0 {
		return "-" + unsignedText(uint64(-number))
	}
	return unsignedText(uint64(number))
}

// storedExpectation gives the type the context asks of a value that is stored in a place of
// the given type. A literal that goes into a small integer is checked against that type, so
// that -1 may be stored in a u8; everything else has the type a value of the place has.
func (generator *generator) storedExpectation(index ExpressionIndex, placeType Type) Type {
	if !placeType.isSmallInteger() {
		return placeType.valueTypeOf()
	}
	_, node := generator.withoutParentheses(index)
	if node.Kind == ExpressionUnary && node.Operator == TokenMinus {
		_, node = generator.withoutParentheses(node.Left)
	}
	if node.Kind == ExpressionInteger || node.Kind == ExpressionCharacter {
		return placeType
	}
	return placeType.valueTypeOf()
}

// storeSmallConstant checks a constant that is stored in a small integer and gives it the
// bits the place will hold. The result is false when it was reported.
func (generator *generator) storeSmallConstant(kind typeKind, constant *value, span Span) bool {
	if !fitsSmall(kind, constant.bits) {
		number := int64(uint32(constant.bits))
		if constant.valueType.isSigned() {
			number = int64(int32(uint32(constant.bits)))
		}
		width := smallWidth(kind)
		name := kindTable[kind].name
		generator.report(CodeLiteralRange, "the value "+signedText(number)+" does not fit the type "+name, "a constant stored in "+name+" lies between "+signedText(-(int64(1)<<(width-1)))+" and "+signedText(int64(1)<<width-1)+"; keep the low bits with & "+unsignedText(uint64(1)<<width-1), span)
		return false
	}
	constant.bits = smallBits(kind, constant.bits)
	return true
}
