package bokki

import "unicode/utf8"

type escapeFault uint8

const (
	escapeValid escapeFault = iota
	escapeUnknown
	escapeByteDigits
	escapeUnicodeForm
	escapeUnicodeRange
)

const largestCodePoint = 0x10FFFF

func hexadecimalValue(character byte) (uint32, bool) {
	switch {
	case character >= '0' && character <= '9':
		return uint32(character - '0'), true
	case character >= 'a' && character <= 'f':
		return uint32(character-'a') + 10, true
	case character >= 'A' && character <= 'F':
		return uint32(character-'A') + 10, true
	}
	return 0, false
}

// decodeEscape reads the escape sequence whose backslash is at text[position].
// It returns the value, whether the value is one raw byte (\xHH) instead of a code point,
// the position after the sequence, and what is wrong with it.
// On a fault the returned position is past the part that could be read, and never past a quote or a line end.
func decodeEscape(text []byte, position int) (rune, bool, int, escapeFault) {
	next := position + 1
	if next >= len(text) {
		return 0, false, next, escapeUnknown
	}
	switch text[next] {
	case 'n':
		return '\n', false, next + 1, escapeValid
	case 't':
		return '\t', false, next + 1, escapeValid
	case 'r':
		return '\r', false, next + 1, escapeValid
	case '0':
		return 0, false, next + 1, escapeValid
	case 'a':
		return '\a', false, next + 1, escapeValid
	case 'b':
		return '\b', false, next + 1, escapeValid
	case 'f':
		return '\f', false, next + 1, escapeValid
	case 'v':
		return '\v', false, next + 1, escapeValid
	case '\\':
		return '\\', false, next + 1, escapeValid
	case '"':
		return '"', false, next + 1, escapeValid
	case '\'':
		return '\'', false, next + 1, escapeValid
	case 'x':
		next++
		var value uint32
		for digit := 0; digit < 2; digit++ {
			if next >= len(text) {
				return 0, true, next, escapeByteDigits
			}
			nibble, isDigit := hexadecimalValue(text[next])
			if !isDigit {
				return 0, true, next, escapeByteDigits
			}
			value = value<<4 | nibble
			next++
		}
		return rune(value), true, next, escapeValid
	case 'u':
		next++
		if next >= len(text) || text[next] != '{' {
			return 0, false, next, escapeUnicodeForm
		}
		next++
		var value uint32
		digits := 0
		for next < len(text) {
			nibble, isDigit := hexadecimalValue(text[next])
			if !isDigit {
				break
			}
			if digits < 8 {
				value = value<<4 | nibble
			}
			digits++
			next++
		}
		if digits == 0 || next >= len(text) || text[next] != '}' {
			return 0, false, next, escapeUnicodeForm
		}
		next++
		isSurrogate := value >= 0xD800 && value <= 0xDFFF
		if digits > 6 || value > largestCodePoint || isSurrogate {
			return 0, false, next, escapeUnicodeRange
		}
		return rune(value), false, next, escapeValid
	case '\n', '\r':
		return 0, false, next, escapeUnknown
	}
	_, size := utf8.DecodeRune(text[next:])
	return 0, false, next + size, escapeUnknown
}

// DecodeStringLiteral appends the bytes a string literal stands for to destination.
// literal is the whole token, with both quotes. Text outside escapes is copied as it is, so the
// result is UTF-8 except where a \xHH escape puts a raw byte. No zero byte is added at the end.
// The result is false when the literal is malformed; the tokenizer has reported that already.
func DecodeStringLiteral(literal []byte, destination []byte) ([]byte, bool) {
	isQuoted := len(literal) >= 2 && literal[0] == '"' && literal[len(literal)-1] == '"'
	if !isQuoted {
		return destination, false
	}
	body := literal[1 : len(literal)-1]
	position := 0
	for position < len(body) {
		character := body[position]
		if character == '"' || character == '\n' {
			return destination, false
		}
		if character != '\\' {
			destination = append(destination, character)
			position++
			continue
		}
		value, isRawByte, next, fault := decodeEscape(body, position)
		if fault != escapeValid {
			return destination, false
		}
		if isRawByte {
			destination = append(destination, byte(value))
		} else {
			destination = utf8.AppendRune(destination, value)
		}
		position = next
	}
	return destination, utf8.Valid(body)
}

// DecodeCharacterLiteral returns the value of a character literal: the code point between the
// quotes, or the value of the escape. '\xHH' gives HH. literal is the whole token, with both quotes.
// The result is false when the literal is malformed; the tokenizer has reported that already.
func DecodeCharacterLiteral(literal []byte) (rune, bool) {
	isQuoted := len(literal) >= 3 && literal[0] == '\'' && literal[len(literal)-1] == '\''
	if !isQuoted {
		return 0, false
	}
	body := literal[1 : len(literal)-1]
	if body[0] == '\\' {
		value, _, next, fault := decodeEscape(body, 0)
		isWhole := fault == escapeValid && next == len(body)
		return value, isWhole
	}
	value, size := utf8.DecodeRune(body)
	isInvalid := value == utf8.RuneError && size <= 1
	if isInvalid || size != len(body) || value == '\'' || value == '\n' {
		return 0, false
	}
	return value, true
}
