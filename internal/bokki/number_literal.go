package bokki

import "strconv"

// DecodeIntegerLiteral returns the value of an integer literal: decimal, 0x hexadecimal or 0b binary.
// The result is false when the text is not a well formed literal or does not fit in 64 bits.
// A literal carries no sign; the type checker decides whether the value fits the expected type.
func DecodeIntegerLiteral(literal []byte) (uint64, bool) {
	base := uint64(10)
	digits := literal
	hasPrefix := len(literal) >= 2 && literal[0] == '0'
	if hasPrefix && literal[1] == 'x' {
		base = 16
		digits = literal[2:]
	} else if hasPrefix && literal[1] == 'b' {
		base = 2
		digits = literal[2:]
	}
	if len(digits) == 0 {
		return 0, false
	}
	var value uint64
	for _, character := range digits {
		digit, isDigit := hexadecimalValue(character)
		if !isDigit || uint64(digit) >= base {
			return 0, false
		}
		limit := (^uint64(0) - uint64(digit)) / base
		if value > limit {
			return 0, false
		}
		value = value*base + uint64(digit)
	}
	return value, true
}

// DecodeRealLiteral returns the value of a real literal rounded once to the given width, 32 or 64 bits.
// An integer literal used where a real is expected can be decoded here too.
// The result is false when the text is malformed or the value is too large for the width.
func DecodeRealLiteral(literal []byte, bits int) (float64, bool) {
	startsWithDigit := len(literal) > 0 && literal[0] >= '0' && literal[0] <= '9'
	if !startsWithDigit {
		return 0, false
	}
	text := string(literal)
	hasPrefix := len(literal) >= 2 && literal[0] == '0' && (literal[1] == 'x' || literal[1] == 'b')
	if hasPrefix {
		integer, isInteger := DecodeIntegerLiteral(literal)
		if !isInteger {
			return 0, false
		}
		text = strconv.FormatUint(integer, 10)
	}
	value, failure := strconv.ParseFloat(text, bits)
	return value, failure == nil
}
