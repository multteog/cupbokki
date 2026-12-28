package wat

import (
	"math"
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

type tokenKind uint8

const (
	tokenEnd tokenKind = iota
	tokenOpen
	tokenClose
	tokenKeyword
	tokenIdentifier
	tokenText
	tokenInteger
	tokenFloat
)

// token holds no pointers, so a token slice is invisible to the garbage collector.
// partner is the position of the matching parenthesis for tokenOpen and tokenClose.
type token struct {
	kind    tokenKind
	offset  int32
	length  int32
	partner int32
}

// maximumNestingDepth bounds the recursion of every later stage.
const maximumNestingDepth = 5000

func isIdentifierCharacter(character byte) bool {
	switch {
	case character >= 'a' && character <= 'z', character >= 'A' && character <= 'Z', character >= '0' && character <= '9':
		return true
	}
	switch character {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '/', ':', '<', '=', '>', '?', '@', '\\', '^', '_', '`', '|', '~':
		return true
	}
	return false
}

func hexadecimalDigitValue(character byte) (uint32, bool) {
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

type tokenizer struct {
	source          []byte
	path            string
	diagnostics     *diagnostic.List
	locator         *diagnostic.Locator
	tokens          []token
	openParentheses []int32
	reportedTooDeep bool
}

func (tokenizer *tokenizer) report(code string, message string, offset int, length int) {
	tokenizer.reportWithHelp(code, message, "", offset, length)
}

func (tokenizer *tokenizer) reportWithHelp(code string, message string, help string, offset int, length int) {
	// The scanner is sequential. Keep synchronization state off its hot path.
	if tokenizer.locator == nil {
		tokenizer.locator = new(diagnostic.Locator)
	}
	tokenizer.locator.Report(tokenizer.diagnostics, code, message, help, tokenizer.path, tokenizer.source, offset, length)
}

func (tokenizer *tokenizer) add(kind tokenKind, offset int, length int) {
	if count := len(tokenizer.tokens); count > 0 && kind != tokenEnd && kind != tokenOpen && kind != tokenClose {
		previous := tokenizer.tokens[count-1]
		if int(previous.offset+previous.length) == offset && previous.kind != tokenOpen && previous.kind != tokenClose &&
			(previous.kind == tokenText || kind == tokenText) {
			tokenizer.report(CodeMalformedToken, "a string and an adjacent token need a separator", offset, length)
		}
	}
	tokenizer.tokens = append(tokenizer.tokens, token{kind: kind, offset: int32(offset), length: int32(length), partner: -1})
}

// tokenize splits source into tokens and pairs up the parentheses.
// The result always ends with a tokenEnd. When it reports no error, every parenthesis has a partner.
func tokenize(source []byte, path string, diagnostics *diagnostic.List) []token {
	return tokenizeUpTo(source, path, diagnostics, math.MaxInt32)
}

// tokenizeUpTo is tokenize with the largest accepted source length given, so tests can reach the limit.
func tokenizeUpTo(source []byte, path string, diagnostics *diagnostic.List, longestSource int) []token {
	tokenizer := &tokenizer{source: source, path: path, diagnostics: diagnostics}
	if len(source) > longestSource {
		tokenizer.report(CodeSourceTooLarge, "the source is too large to assemble", 0, 0)
		tokenizer.add(tokenEnd, 0, 0)
		return tokenizer.tokens
	}
	tokenizer.tokens = make([]token, 0, len(source)/4+2)
	offset := 0
	for offset < len(source) {
		if source[offset] == ' ' || source[offset] == '\n' || source[offset] == '\t' || source[offset] == '\r' {
			offset++
			continue
		}
		offset = tokenizer.next(offset)
	}
	if len(tokenizer.openParentheses) > 0 {
		innermost := tokenizer.openParentheses[len(tokenizer.openParentheses)-1]
		tokenizer.report(CodeUnclosedParenthesis, "this parenthesis is never closed", int(tokenizer.tokens[innermost].offset), 1)
	}
	tokenizer.add(tokenEnd, len(source), 0)
	return tokenizer.tokens
}

func (tokenizer *tokenizer) next(offset int) int {
	source := tokenizer.source
	character := source[offset]
	followedBy := func(expected byte) bool {
		return offset+1 < len(source) && source[offset+1] == expected
	}
	switch {
	case character == ';' && followedBy(';'):
		for offset < len(source) && source[offset] != '\n' && source[offset] != '\r' {
			offset++
		}
		return offset
	case character == '(' && followedBy(';'):
		return tokenizer.blockComment(offset)
	case character == '(':
		return tokenizer.open(offset)
	case character == ')':
		tokenizer.close(offset)
		return offset + 1
	case character == '"':
		end := tokenizer.text(offset)
		tokenizer.add(tokenText, offset, end-offset)
		return end
	case isIdentifierCharacter(character):
		return tokenizer.atom(offset)
	}
	_, width := utf8.DecodeRune(source[offset:])
	tokenizer.report(CodeUnexpectedCharacter, "unexpected character", offset, width)
	return offset + width
}

func (tokenizer *tokenizer) blockComment(start int) int {
	source := tokenizer.source
	depth := 0
	offset := start
	for offset+1 < len(source) {
		pair := [2]byte{source[offset], source[offset+1]}
		switch pair {
		case [2]byte{'(', ';'}:
			depth++
			offset += 2
		case [2]byte{';', ')'}:
			depth--
			offset += 2
			if depth == 0 {
				return offset
			}
		default:
			offset++
		}
	}
	tokenizer.report(CodeUnterminatedComment, "this block comment is never closed", start, 2)
	return len(source)
}

func (tokenizer *tokenizer) open(offset int) int {
	source := tokenizer.source
	tooDeep := len(tokenizer.openParentheses) >= maximumNestingDepth
	if tooDeep && !tokenizer.reportedTooDeep {
		tokenizer.reportedTooDeep = true
		tokenizer.report(CodeNestingTooDeep, "parentheses are nested too deeply", offset, 1)
	}
	tokenizer.openParentheses = append(tokenizer.openParentheses, int32(len(tokenizer.tokens)))
	tokenizer.add(tokenOpen, offset, 1)
	offset++
	isAnnotation := offset < len(source) && source[offset] == '@'
	if !isAnnotation {
		return offset
	}
	end := offset
	for end < len(source) && isIdentifierCharacter(source[end]) {
		end++
	}
	tokenizer.reportWithHelp(CodeAnnotationUnsupported, "annotations are not supported", "remove the annotation", offset-1, end-offset+1)
	return end
}

func (tokenizer *tokenizer) close(offset int) {
	if len(tokenizer.openParentheses) == 0 {
		tokenizer.report(CodeUnexpectedClosing, "this parenthesis closes nothing", offset, 1)
		return
	}
	last := len(tokenizer.openParentheses) - 1
	opening := tokenizer.openParentheses[last]
	tokenizer.openParentheses = tokenizer.openParentheses[:last]
	tokenizer.tokens[opening].partner = int32(len(tokenizer.tokens))
	tokenizer.add(tokenClose, offset, 1)
	tokenizer.tokens[len(tokenizer.tokens)-1].partner = opening
}

func (tokenizer *tokenizer) atom(start int) int {
	source := tokenizer.source
	end := start
	for end < len(source) && isIdentifierCharacter(source[end]) {
		end++
	}
	word := source[start:end]
	first := word[0]
	startsLikeNumber := (first >= '0' && first <= '9') || first == '+' || first == '-'
	// The only unsigned numbers starting with a letter are inf and nan[:0x...].
	number := numberInvalid
	if startsLikeNumber || string(word) == "inf" || (first == 'n' && len(word) >= 3 && string(word[:3]) == "nan") {
		number = classifyNumber(word)
	}
	switch {
	case first == '$' && len(word) > 1:
		tokenizer.add(tokenIdentifier, start, len(word))
	case first == '$':
		tokenizer.report(CodeMalformedToken, "an identifier needs at least one character after \"$\"", start, 1)
	case number == numberInteger:
		tokenizer.add(tokenInteger, start, len(word))
	case number == numberFloat:
		tokenizer.add(tokenFloat, start, len(word))
	case startsLikeNumber:
		tokenizer.report(CodeMalformedNumber, "malformed number \""+string(word)+"\"", start, len(word))
	case first >= 'a' && first <= 'z':
		tokenizer.add(tokenKeyword, start, len(word))
	default:
		tokenizer.report(CodeMalformedToken, "malformed token \""+string(word)+"\"", start, len(word))
	}
	return end
}

// text checks the string that starts at the quote at start and returns the offset after it.
func (tokenizer *tokenizer) text(start int) int {
	source := tokenizer.source
	offset := start + 1
	for offset < len(source) {
		character := source[offset]
		switch {
		case character == '"':
			return offset + 1
		case character == '\n':
			tokenizer.report(CodeUnterminatedString, "this string is not closed before the end of the line", start, offset-start)
			return offset
		case character < 0x20 || character == 0x7F:
			tokenizer.report(CodeControlCharacterInString, "a string cannot hold a raw control character", offset, 1)
			offset++
		case character == '\\':
			_, width, valid := decodeEscape(source[offset:])
			if !valid {
				tokenizer.report(CodeInvalidEscape, "invalid escape sequence in string", offset, width)
			}
			offset += width
		default:
			offset++
		}
	}
	tokenizer.report(CodeUnterminatedString, "this string is never closed", start, len(source)-start)
	return len(source)
}

// decodeEscape reads the escape sequence that starts with the backslash at the front of text.
// It returns what the escape stands for (one byte, or a code point for \u{...}),
// the width of the escape in the source, and whether it was valid.
func decodeEscape(text []byte) (escapedValue, int, bool) {
	if len(text) < 2 {
		return escapedValue{}, len(text), false
	}
	switch text[1] {
	case 't':
		return escapedValue{single: '\t', isByte: true}, 2, true
	case 'n':
		return escapedValue{single: '\n', isByte: true}, 2, true
	case 'r':
		return escapedValue{single: '\r', isByte: true}, 2, true
	case '"', '\'', '\\':
		return escapedValue{single: text[1], isByte: true}, 2, true
	case 'u':
		return decodeUnicodeEscape(text)
	}
	high, highValid := hexadecimalDigitValue(text[1])
	if !highValid {
		return escapedValue{}, 2, false
	}
	if len(text) < 3 {
		return escapedValue{}, 2, false
	}
	low, lowValid := hexadecimalDigitValue(text[2])
	if !lowValid {
		return escapedValue{}, 2, false
	}
	return escapedValue{single: byte(high<<4 | low), isByte: true}, 3, true
}

type escapedValue struct {
	single    byte
	codePoint rune
	isByte    bool
}

func decodeUnicodeEscape(text []byte) (escapedValue, int, bool) {
	hasBrace := len(text) > 2 && text[2] == '{'
	if !hasBrace {
		return escapedValue{}, 2, false
	}
	var codePoint uint32
	position := 3
	for position < len(text) {
		digit, isDigit := hexadecimalDigitValue(text[position])
		if !isDigit {
			break
		}
		if codePoint <= utf8.MaxRune {
			codePoint = codePoint<<4 | digit
		}
		position++
	}
	hasDigits := position > 3
	closed := position < len(text) && text[position] == '}'
	if !closed {
		return escapedValue{}, position, false
	}
	isScalarValue := codePoint < 0xD800 || (codePoint >= 0xE000 && codePoint <= utf8.MaxRune)
	if !hasDigits || !isScalarValue {
		return escapedValue{}, position + 1, false
	}
	return escapedValue{codePoint: rune(codePoint)}, position + 1, true
}

// appendDecodedText appends the bytes a string token stands for. quoted includes both quotes.
// The tokenizer has already reported every malformed escape, so those are skipped here.
func appendDecodedText(destination []byte, quoted []byte) []byte {
	if len(quoted) < 2 {
		return destination
	}
	content := quoted[1 : len(quoted)-1]
	for offset := 0; offset < len(content); {
		character := content[offset]
		if character != '\\' {
			destination = append(destination, character)
			offset++
			continue
		}
		value, width, valid := decodeEscape(content[offset:])
		offset += width
		switch {
		case !valid:
		case value.isByte:
			destination = append(destination, value.single)
		default:
			destination = utf8.AppendRune(destination, value.codePoint)
		}
	}
	return destination
}
