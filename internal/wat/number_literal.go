package wat

import (
	"bytes"
	"math"
	"strconv"
)

type numberClass uint8

const (
	numberInvalid numberClass = iota
	numberInteger
	numberFloat
)

const (
	float32ExponentMask  uint32 = 0x7F800000
	float32MantissaMask  uint32 = 0x007FFFFF
	float32QuietBit      uint32 = 0x00400000
	float32SignBit       uint32 = 0x80000000
	float64ExponentMask  uint64 = 0x7FF0000000000000
	float64MantissaMask  uint64 = 0x000FFFFFFFFFFFFF
	float64QuietBit      uint64 = 0x0008000000000000
	float64SignBit       uint64 = 0x8000000000000000
	notANumberPayloadTag        = "nan:0x"
)

func isDigit(character byte, hexadecimal bool) bool {
	if character >= '0' && character <= '9' {
		return true
	}
	if !hexadecimal {
		return false
	}
	_, valid := hexadecimalDigitValue(character)
	return valid
}

// digitRunLength returns the length of the longest prefix that is digits with single
// underscores between them.
func digitRunLength(text []byte, hexadecimal bool) int {
	length := 0
	for length < len(text) {
		if isDigit(text[length], hexadecimal) {
			length++
			continue
		}
		underscoreBetweenDigits := text[length] == '_' && length > 0 && text[length-1] != '_' &&
			length+1 < len(text) && isDigit(text[length+1], hexadecimal)
		if !underscoreBetweenDigits {
			break
		}
		length++
	}
	return length
}

func withoutSign(text []byte) ([]byte, bool) {
	if len(text) > 0 && (text[0] == '+' || text[0] == '-') {
		return text[1:], text[0] == '-'
	}
	return text, false
}

func hasHexadecimalPrefix(text []byte) bool {
	return len(text) >= 2 && text[0] == '0' && text[1] == 'x'
}

// classifyNumber says whether the whole of text is an integer literal, a float literal or neither.
func classifyNumber(text []byte) numberClass {
	rest, _ := withoutSign(text)
	if len(rest) == 0 {
		return numberInvalid
	}
	if string(rest) == "inf" || string(rest) == "nan" {
		return numberFloat
	}
	if bytes.HasPrefix(rest, []byte(notANumberPayloadTag)) {
		payload := rest[len(notANumberPayloadTag):]
		wholeIsDigits := len(payload) > 0 && digitRunLength(payload, true) == len(payload)
		if wholeIsDigits {
			return numberFloat
		}
		return numberInvalid
	}
	hexadecimal := hasHexadecimalPrefix(rest)
	if hexadecimal {
		rest = rest[2:]
	}
	consumed := digitRunLength(rest, hexadecimal)
	if consumed == 0 {
		return numberInvalid
	}
	rest = rest[consumed:]
	if len(rest) == 0 {
		return numberInteger
	}
	if rest[0] == '.' {
		rest = rest[1:]
		rest = rest[digitRunLength(rest, hexadecimal):]
	}
	if len(rest) == 0 {
		return numberFloat
	}
	isExponentMarker := rest[0] == 'e' || rest[0] == 'E'
	if hexadecimal {
		isExponentMarker = rest[0] == 'p' || rest[0] == 'P'
	}
	if !isExponentMarker {
		return numberInvalid
	}
	exponent, _ := withoutSign(rest[1:])
	wholeIsDigits := len(exponent) > 0 && digitRunLength(exponent, false) == len(exponent)
	if !wholeIsDigits {
		return numberInvalid
	}
	return numberFloat
}

type integerLiteral struct {
	magnitude uint64
	negative  bool
	hasSign   bool
	// fits is false when the magnitude does not fit in 64 bits.
	fits bool
}

// parseInteger reads text, which classifyNumber accepted as numberInteger.
func parseInteger(text []byte) integerLiteral {
	digits, negative := withoutSign(text)
	literal := integerLiteral{negative: negative, hasSign: len(digits) != len(text), fits: true}
	base := uint64(10)
	if hasHexadecimalPrefix(digits) {
		base = 16
		digits = digits[2:]
	}
	for _, character := range digits {
		digit, isDigit := hexadecimalDigitValue(character)
		if !isDigit {
			continue
		}
		overflows := literal.magnitude > (math.MaxUint64-uint64(digit))/base
		if overflows {
			literal.fits = false
			return literal
		}
		literal.magnitude = literal.magnitude*base + uint64(digit)
	}
	return literal
}

// parseUnsigned reads an unsigned integer no larger than maximum. It returns false when text
// is not a plain unsigned integer or is too large.
func parseUnsigned(text []byte, maximum uint64) (uint64, bool) {
	if classifyNumber(text) != numberInteger {
		return 0, false
	}
	literal := parseInteger(text)
	valid := literal.fits && !literal.hasSign && literal.magnitude <= maximum
	return literal.magnitude, valid
}

// parseSignedOrUnsigned reads an integer constant of the given width. As the text format allows,
// the value may lie anywhere from the smallest signed to the largest unsigned value.
// The result holds the low bits of the two's complement value.
func parseSignedOrUnsigned(text []byte, bitWidth uint) (uint64, bool) {
	literal := parseInteger(text)
	if !literal.fits {
		return 0, false
	}
	largestUnsigned := uint64(math.MaxUint64)
	if bitWidth < 64 {
		largestUnsigned = uint64(1)<<bitWidth - 1
	}
	signBitValue := uint64(1) << (bitWidth - 1)
	if literal.negative {
		if literal.magnitude > signBitValue {
			return 0, false
		}
		return (-literal.magnitude) & largestUnsigned, true
	}
	return literal.magnitude, literal.magnitude <= largestUnsigned
}

// parseFloatBits reads a float literal (or an integer literal used as a float) and returns the
// bits of the nearest value of the given size, rounding to even. It returns false when the
// value is too large for the type or a NaN payload is out of range.
func parseFloatBits(text []byte, bitSize int) (uint64, bool) {
	rest, negative := withoutSign(text)
	exponentMask, mantissaMask, quietBit, signBit := float64ExponentMask, float64MantissaMask, float64QuietBit, float64SignBit
	if bitSize == 32 {
		exponentMask, mantissaMask, quietBit, signBit = uint64(float32ExponentMask), uint64(float32MantissaMask), uint64(float32QuietBit), uint64(float32SignBit)
	}
	sign := uint64(0)
	if negative {
		sign = signBit
	}
	switch {
	case string(rest) == "inf":
		return sign | exponentMask, true
	case string(rest) == "nan":
		return sign | exponentMask | quietBit, true
	case bytes.HasPrefix(rest, []byte(notANumberPayloadTag)):
		payload := parseInteger(rest[len(notANumberPayloadTag)-2:])
		inRange := payload.fits && payload.magnitude >= 1 && payload.magnitude <= mantissaMask
		return sign | exponentMask | payload.magnitude, inRange
	}
	cleaned := make([]byte, 0, len(text)+2)
	for _, character := range text {
		if character != '_' {
			cleaned = append(cleaned, character)
		}
	}
	needsExponent := hasHexadecimalPrefix(rest) && !bytes.ContainsAny(rest, "pP")
	if needsExponent {
		cleaned = append(cleaned, 'p', '0')
	}
	// strconv rounds correctly in a single step for both sizes; a range error with an infinite
	// result is overflow, and underflow gives a zero or subnormal without an error.
	value, _ := strconv.ParseFloat(string(cleaned), bitSize)
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, false
	}
	if bitSize == 32 {
		return uint64(math.Float32bits(float32(value))), true
	}
	return math.Float64bits(value), true
}

func appendFloat32(destination []byte, bits uint32) []byte {
	if bits&float32SignBit != 0 {
		destination = append(destination, '-')
	}
	mantissa := bits & float32MantissaMask
	isFinite := bits&float32ExponentMask != float32ExponentMask
	switch {
	case isFinite:
		return strconv.AppendFloat(destination, float64(math.Float32frombits(bits&^float32SignBit)), 'g', -1, 32)
	case mantissa == 0:
		return append(destination, "inf"...)
	case mantissa == float32QuietBit:
		return append(destination, "nan"...)
	}
	destination = append(destination, notANumberPayloadTag...)
	return strconv.AppendUint(destination, uint64(mantissa), 16)
}

func appendFloat64(destination []byte, bits uint64) []byte {
	if bits&float64SignBit != 0 {
		destination = append(destination, '-')
	}
	mantissa := bits & float64MantissaMask
	isFinite := bits&float64ExponentMask != float64ExponentMask
	switch {
	case isFinite:
		return strconv.AppendFloat(destination, math.Float64frombits(bits&^float64SignBit), 'g', -1, 64)
	case mantissa == 0:
		return append(destination, "inf"...)
	case mantissa == float64QuietBit:
		return append(destination, "nan"...)
	}
	destination = append(destination, notANumberPayloadTag...)
	return strconv.AppendUint(destination, mantissa, 16)
}
