package wat

import (
	"math"
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/wasm"
)

// sourceText is the tokenized source. After tokenizing it is only read, so every stage and
// every worker may share it.
type sourceText struct {
	source      []byte
	path        string
	tokens      []token
	diagnostics *diagnostic.List
	locator     diagnostic.Locator
}

func (text *sourceText) kindAt(position int) tokenKind {
	return text.tokens[position].kind
}

func (text *sourceText) bytesAt(position int) []byte {
	current := text.tokens[position]
	return text.source[current.offset : current.offset+current.length]
}

// lengthBetween returns how many bytes of source lie between the starts of two tokens.
func (text *sourceText) lengthBetween(first int, second int) int {
	return int(text.tokens[second].offset - text.tokens[first].offset)
}

func (text *sourceText) partnerOf(position int) int {
	return int(text.tokens[position].partner)
}

func (text *sourceText) isKeyword(position int, word string) bool {
	return text.tokens[position].kind == tokenKeyword && string(text.bytesAt(position)) == word
}

// opens reports whether position holds "(" directly followed by the keyword word.
func (text *sourceText) opens(position int, word string) bool {
	return text.tokens[position].kind == tokenOpen && text.isKeyword(position+1, word)
}

func (text *sourceText) isIndex(position int) bool {
	kind := text.tokens[position].kind
	return kind == tokenInteger || kind == tokenIdentifier
}

func (text *sourceText) describe(position int) string {
	switch text.tokens[position].kind {
	case tokenEnd:
		return "the end of the source"
	case tokenText:
		return "a string"
	}
	return "\"" + string(text.bytesAt(position)) + "\""
}

func (text *sourceText) report(code string, position int, message string) {
	text.reportWithHelp(code, position, message, "")
}

func (text *sourceText) reportWithHelp(code string, position int, message string, help string) {
	current := text.tokens[position]
	text.locator.Report(text.diagnostics, code, message, help, text.path, text.source, int(current.offset), int(current.length))
}

// expected reports that something else than the token at position was needed.
func (text *sourceText) expected(position int, wanted string) {
	text.report(CodeUnexpectedToken, position, "expected "+wanted+", found "+text.describe(position))
}

// expectClose checks that position is the closing parenthesis at limit.
func (text *sourceText) expectClose(position int, limit int) bool {
	if position == limit {
		return true
	}
	text.report(CodeUnexpectedToken, position, "unexpected "+text.describe(position))
	return false
}

// index reads a numeric index or resolves a $name through names.
func (text *sourceText) index(position int, names map[string]uint32, what string) (uint32, bool) {
	switch text.kindAt(position) {
	case tokenInteger:
		value, valid := parseUnsigned(text.bytesAt(position), math.MaxUint32)
		if !valid {
			text.report(CodeConstantOutOfRange, position, "the "+what+" index "+string(text.bytesAt(position))+" is not an unsigned 32-bit number")
		}
		return uint32(value), valid
	case tokenIdentifier:
		value, found := names[string(text.bytesAt(position)[1:])]
		if !found {
			text.report(CodeUnknownName, position, "unknown "+what+" "+string(text.bytesAt(position)))
		}
		return value, found
	}
	text.expected(position, "a "+what+" index or name")
	return 0, false
}

func (text *sourceText) unsigned32(position int, what string) (uint32, bool) {
	if text.kindAt(position) != tokenInteger {
		text.expected(position, what)
		return 0, false
	}
	value, valid := parseUnsigned(text.bytesAt(position), math.MaxUint32)
	if !valid {
		text.report(CodeConstantOutOfRange, position, what+" "+string(text.bytesAt(position))+" is not an unsigned 32-bit number")
	}
	return uint32(value), valid
}

func valueTypeNamed(word []byte) (wasm.ValueType, bool) {
	switch string(word) {
	case "i32":
		return wasm.I32, true
	case "i64":
		return wasm.I64, true
	case "f32":
		return wasm.F32, true
	case "f64":
		return wasm.F64, true
	case "v128":
		return wasm.V128, true
	case "funcref":
		return wasm.FunctionReference, true
	case "externref":
		return wasm.ExternalReference, true
	}
	return 0, false
}

func (text *sourceText) valueType(position int) (wasm.ValueType, bool) {
	if text.kindAt(position) == tokenKeyword {
		valueType, known := valueTypeNamed(text.bytesAt(position))
		if known {
			return valueType, true
		}
	}
	text.expected(position, "a value type")
	return 0, false
}

func (text *sourceText) referenceType(position int) (wasm.ValueType, bool) {
	isReference := text.isKeyword(position, "funcref") || text.isKeyword(position, "externref")
	if !isReference {
		text.expected(position, "funcref or externref")
		return 0, false
	}
	return text.valueType(position)
}

// valueTypes reads value types up to the closing parenthesis at limit.
func (text *sourceText) valueTypes(position int, limit int, destination []wasm.ValueType) ([]wasm.ValueType, bool) {
	for ; position < limit; position++ {
		valueType, valid := text.valueType(position)
		if !valid {
			return destination, false
		}
		destination = append(destination, valueType)
	}
	return destination, true
}

// limits reads "minimum" or "minimum maximum" and returns the position after them.
func (text *sourceText) limits(position int) (wasm.Limits, int, bool) {
	var limits wasm.Limits
	var valid bool
	limits.Minimum, valid = text.unsigned32(position, "a size")
	if !valid {
		return limits, position, false
	}
	position++
	if text.kindAt(position) != tokenInteger {
		return limits, position, true
	}
	limits.Maximum, valid = text.unsigned32(position, "a size")
	limits.HasMaximum = true
	return limits, position + 1, valid
}

// name reads a string token that must be valid UTF-8.
func (text *sourceText) name(position int) (string, bool) {
	if text.kindAt(position) != tokenText {
		text.expected(position, "a string")
		return "", false
	}
	decoded := appendDecodedText(nil, text.bytesAt(position))
	if !utf8.Valid(decoded) {
		text.report(CodeInvalidName, position, "a name must be valid UTF-8")
		return "", false
	}
	return string(decoded), true
}
