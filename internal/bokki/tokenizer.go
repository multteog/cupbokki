package bokki

import (
	"math"
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

type TokenKind uint8

const (
	// TokenEnd closes every token list. Its offset is the length of the source.
	TokenEnd TokenKind = iota
	// TokenInvalid stands for text the tokenizer has already reported. The parser skips it silently.
	TokenInvalid
	TokenName
	TokenInteger
	TokenReal
	TokenCharacter
	TokenString

	TokenIf
	TokenElse
	TokenWhile
	TokenBreak
	TokenContinue
	TokenReturn
	TokenStruct
	TokenConst
	TokenImport
	TokenExport

	TokenLeftParenthesis
	TokenRightParenthesis
	TokenLeftBrace
	TokenRightBrace
	TokenLeftBracket
	TokenRightBracket
	TokenSemicolon
	TokenComma
	TokenDot

	TokenAssign
	TokenPlusAssign
	TokenMinusAssign
	TokenStarAssign
	TokenSlashAssign
	TokenPercentAssign
	TokenAmpersandAssign
	TokenPipeAssign
	TokenCaretAssign
	TokenShiftLeftAssign
	TokenShiftRightAssign

	TokenPipePipe
	TokenAmpersandAmpersand
	TokenPipe
	TokenCaret
	TokenAmpersand
	TokenEqual
	TokenNotEqual
	TokenLess
	TokenLessEqual
	TokenGreater
	TokenGreaterEqual
	TokenShiftLeft
	TokenShiftRight
	TokenPlus
	TokenMinus
	TokenStar
	TokenSlash
	TokenPercent
	TokenBang
	TokenTilde
	TokenColon
)

// Token is one lexical unit. It holds no pointer: its text is source[Offset : Offset+Length].
type Token struct {
	Kind   TokenKind
	Offset uint32
	Length uint32
}

// Text returns the bytes of the token inside source.
func (token Token) Text(source []byte) []byte {
	return source[token.Offset : token.Offset+token.Length]
}

// IsKeyword reports whether the kind is one of the ten keywords.
func (kind TokenKind) IsKeyword() bool {
	return kind >= TokenIf && kind <= TokenExport
}

// IsAssignment reports whether the kind is "=" or one of the compound assignment operators.
func (kind TokenKind) IsAssignment() bool {
	return kind >= TokenAssign && kind <= TokenShiftRightAssign
}

// String returns the spelling of a keyword or an operator, and a description of the other kinds.
func (kind TokenKind) String() string {
	switch kind {
	case TokenEnd:
		return "end of file"
	case TokenInvalid:
		return "invalid text"
	case TokenName:
		return "name"
	case TokenInteger:
		return "integer literal"
	case TokenReal:
		return "real literal"
	case TokenCharacter:
		return "character literal"
	case TokenString:
		return "string literal"
	case TokenIf:
		return "if"
	case TokenElse:
		return "else"
	case TokenWhile:
		return "while"
	case TokenBreak:
		return "break"
	case TokenContinue:
		return "continue"
	case TokenReturn:
		return "return"
	case TokenStruct:
		return "struct"
	case TokenConst:
		return "const"
	case TokenImport:
		return "import"
	case TokenExport:
		return "export"
	case TokenLeftParenthesis:
		return "("
	case TokenRightParenthesis:
		return ")"
	case TokenLeftBrace:
		return "{"
	case TokenRightBrace:
		return "}"
	case TokenLeftBracket:
		return "["
	case TokenRightBracket:
		return "]"
	case TokenSemicolon:
		return ";"
	case TokenComma:
		return ","
	case TokenDot:
		return "."
	case TokenAssign:
		return "="
	case TokenPlusAssign:
		return "+="
	case TokenMinusAssign:
		return "-="
	case TokenStarAssign:
		return "*="
	case TokenSlashAssign:
		return "/="
	case TokenPercentAssign:
		return "%="
	case TokenAmpersandAssign:
		return "&="
	case TokenPipeAssign:
		return "|="
	case TokenCaretAssign:
		return "^="
	case TokenShiftLeftAssign:
		return "<<="
	case TokenShiftRightAssign:
		return ">>="
	case TokenPipePipe:
		return "||"
	case TokenAmpersandAmpersand:
		return "&&"
	case TokenPipe:
		return "|"
	case TokenCaret:
		return "^"
	case TokenAmpersand:
		return "&"
	case TokenEqual:
		return "=="
	case TokenNotEqual:
		return "!="
	case TokenLess:
		return "<"
	case TokenLessEqual:
		return "<="
	case TokenGreater:
		return ">"
	case TokenGreaterEqual:
		return ">="
	case TokenShiftLeft:
		return "<<"
	case TokenShiftRight:
		return ">>"
	case TokenPlus:
		return "+"
	case TokenMinus:
		return "-"
	case TokenStar:
		return "*"
	case TokenSlash:
		return "/"
	case TokenPercent:
		return "%"
	case TokenBang:
		return "!"
	case TokenColon:
		return ":"
	case TokenTilde:
		return "~"
	}
	return "unknown token"
}

func keywordKind(name []byte) TokenKind {
	switch string(name) {
	case "if":
		return TokenIf
	case "else":
		return TokenElse
	case "while":
		return TokenWhile
	case "break":
		return TokenBreak
	case "continue":
		return TokenContinue
	case "return":
		return TokenReturn
	case "struct":
		return TokenStruct
	case "const":
		return TokenConst
	case "import":
		return TokenImport
	case "export":
		return TokenExport
	}
	return TokenName
}

func isNameStart(character byte) bool {
	return character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character == '_'
}

func isDecimalDigit(character byte) bool {
	return character >= '0' && character <= '9'
}

func isNamePart(character byte) bool {
	return isNameStart(character) || isDecimalDigit(character)
}

type tokenizer struct {
	source   []byte
	reporter reporter
	tokens   []Token
	// conditionalEnd is the offset just past the last "?" or ":" that was reported, or 0.
	conditionalEnd int
}

// Tokenize splits source into tokens. Every lexical error is reported and tokenizing goes on.
// The result always ends with one TokenEnd.
func Tokenize(source []byte, file string, diagnostics *diagnostic.List) []Token {
	return tokenizeInto(source, file, diagnostics, nil)
}
func tokenizeInto(source []byte, file string, diagnostics *diagnostic.List, buf []Token) []Token {
	if uint64(len(source)) >= math.MaxUint32 {
		reportError(diagnostics, file, nil, CodeSourceTooLarge, "the source file is larger than 4 gigabytes", "", 0, 0)
		return []Token{{Kind: TokenEnd}}
	}
	state := tokenizer{source: source, reporter: reporter{diagnostics: diagnostics, file: file, source: source}}
	if buf == nil {
		buf = make([]Token, 0, len(source)/4+8)
	}
	state.tokens = buf
	state.run()
	return state.tokens
}

func (state *tokenizer) add(kind TokenKind, start int, end int) {
	state.tokens = append(state.tokens, Token{Kind: kind, Offset: uint32(start), Length: uint32(end - start)})
}

func (state *tokenizer) fault(code string, message string, help string, start int, end int) {
	state.reporter.report(code, message, help, start, end-start)
}

func (state *tokenizer) byteAt(position int) byte {
	if position < len(state.source) {
		return state.source[position]
	}
	return 0
}

// Classify ASCII starters once. The single-byte token and both common
// continuation forms are derived from the operator spellings above.
// whitespace is an internal class and is never emitted.
const whitespace = TokenColon + 1

var firstToken, withEqual, repeated = func() (first, equal, twice [256]TokenKind) {
	for i := range first {
		c := byte(i)
		switch {
		case isNameStart(c):
			first[i] = TokenName
		case isDecimalDigit(c):
			first[i] = TokenInteger
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			first[i] = whitespace
		default:
			first[i] = TokenInvalid
		}
	}
	first['"'], first['\''] = TokenString, TokenCharacter
	// TokenEnd marks an absent two-byte spelling. Shift assignments
	// are handled after recognizing the repeated < or >.
	for k := TokenLeftParenthesis; k <= TokenTilde; k++ {
		spelling := k.String()
		switch {
		case len(spelling) == 1:
			first[spelling[0]] = k
		case len(spelling) == 2 && spelling[1] == '=':
			equal[spelling[0]] = k
		case len(spelling) == 2 && spelling[1] == spelling[0]:
			twice[spelling[0]] = k
		}
	}
	return
}()

func (state *tokenizer) run() {
	source := state.source
	position := 0
	hasByteOrderMark := len(source) >= 3 && source[0] == 0xEF && source[1] == 0xBB && source[2] == 0xBF
	if hasByteOrderMark {
		position = 3
	}
	for position < len(source) {
		c := source[position]
		kind := firstToken[c]
		switch kind {
		case whitespace:
			position++
			for position < len(source) && source[position] == ' ' {
				position++
			}
		case TokenName:
			start := position
			position++
			for position < len(source) {
				k := firstToken[source[position]]
				if k != TokenName && k != TokenInteger {
					break
				}
				position++
			}
			state.add(keywordKind(source[start:position]), start, position)
		case TokenInteger:
			position = state.number(position)
		case TokenString:
			position = state.stringLiteral(position)
		case TokenCharacter:
			position = state.characterLiteral(position)
		case TokenInvalid:
			position = state.invalidPunctuation(position)
		default:
			if kind >= TokenAssign && position+1 < len(source) {
				next := source[position+1]
				if next == '=' || next == c || (c == '/' && next == '*') || (c == '-' && next == '>') {
					position = state.operator(position, kind, c, next)
					continue
				}
			}
			state.add(kind, position, position+1)
			position++
		}
	}
	state.add(TokenEnd, len(source), len(source))
}

func (state *tokenizer) lineComment(position int) int {
	source := state.source
	for position < len(source) && source[position] != '\n' {
		if source[position] < utf8.RuneSelf {
			position++
			continue
		}
		position = state.encoded(position)
	}
	return position
}

// encoded steps over one code point that is not ASCII and reports it when it is not valid UTF-8.
func (state *tokenizer) encoded(position int) int {
	value, size := utf8.DecodeRune(state.source[position:])
	isInvalid := value == utf8.RuneError && size <= 1
	if !isInvalid {
		return position + size
	}
	end := state.invalidRun(position)
	state.fault(CodeInvalidEncoding, "the source is not valid UTF-8 here", "", position, end)
	return end
}

// invalidRun returns the end of the bytes from position on that do not decode as UTF-8.
func (state *tokenizer) invalidRun(position int) int {
	source := state.source
	for position < len(source) && source[position] >= utf8.RuneSelf {
		value, size := utf8.DecodeRune(source[position:])
		isInvalid := value == utf8.RuneError && size <= 1
		if !isInvalid {
			break
		}
		position++
	}
	return position
}

func (state *tokenizer) blockComment(start int) int {
	source := state.source
	position := start + 2
	for position < len(source) {
		isClosing := source[position] == '*' && state.byteAt(position+1) == '/'
		if isClosing {
			position += 2
			break
		}
		position++
	}
	state.fault(CodeBlockComment, "block comments do not exist", "start each comment line with //", start, start+2)
	return position
}

// Only operators with a possible second byte reach this path.
func (state *tokenizer) operator(start int, kind TokenKind, c, next byte) int {
	end := start + 2
	switch {
	case next == '=' && withEqual[c] != TokenEnd:
		kind = withEqual[c]
	case c == '/' && next == '/':
		return state.lineComment(end)
	case c == '/' && next == '*':
		return state.blockComment(start)
	case c == '+' && next == '+':
		state.fault(CodeIncrementOperator, "the operator '++' does not exist", "write += 1", start, end)
		kind = TokenInvalid
	case c == '-' && next == '-':
		state.fault(CodeIncrementOperator, "the operator '--' does not exist", "write -= 1", start, end)
		kind = TokenInvalid
	case c == '-' && next == '>':
		state.fault(CodeArrowOperator, "the operator '->' does not exist", "write '.', which also works through a pointer", start, end)
		kind = TokenDot
	case next == c && repeated[c] != TokenEnd:
		kind = repeated[c]
		if (c == '<' || c == '>') && state.byteAt(end) == '=' {
			if c == '<' {
				kind = TokenShiftLeftAssign
			} else {
				kind = TokenShiftRightAssign
			}
			end++
		}
	default:
		end--
	}
	state.add(kind, start, end)
	return end
}

func (state *tokenizer) invalidPunctuation(start int) int {
	switch state.source[start] {
	case '?', ':':
		if !state.followsConditional(start) {
			message, help := "the operator '?:' does not exist", "use if and else, or a built-in function such as f32.max or i32.select(whenTrue, whenFalse, condition)"
			if state.source[start] == ':' {
				message, help = state.colonConstruct(message, help, start)
				if message == "" {
					state.add(TokenColon, start, start+1)
					return start + 1
				}
			}
			state.fault(CodeConditionalOperator, message, help, start, start+1)
			state.conditionalEnd = start + 1
		}
	case '#':
		end := state.lineComment(start + 1)
		state.fault(CodePreprocessorLine, "there is no preprocessor", "use const for values and import for other files", start, end)
		return end
	default:
		return state.unexpected(start)
	}
	state.add(TokenInvalid, start, start+1)
	return start + 1
}

// colonConstruct gives the message for a ":" that follows no "?": it ends a label of goto or a
// case of switch when the statement in front of it is one name, or starts with case or default.
func (state *tokenizer) colonConstruct(message string, help string, colon int) (string, string) {
	first := len(state.tokens)
	for first > 0 {
		kind := state.tokens[first-1].Kind
		if kind == TokenSemicolon || kind == TokenLeftBrace || kind == TokenRightBrace || kind == TokenInvalid || kind == TokenColon {
			break
		}
		first--
	}
	if first == len(state.tokens) || state.tokens[first].Kind != TokenName {
		return message, help
	}
	word := string(state.tokens[first].Text(state.source))
	switch {
	case word == "case" || word == "default":
		return "", ""
	case len(state.tokens)-first == 1:
		return "the label '" + word + ":' does not exist", "'goto' and labels do not exist; use while, break and continue"
	case state.declaresBitField(first, colon):
		return "bit-fields do not exist", "declare one u32 field for all the bits and read a part with a shift and a mask, as in (flags >> 3) & 7"
	}
	return message, help
}

// declaresBitField tells whether the ":" at colon follows "type name" and is followed by a
// number, as the width of a bit-field of C is written.
func (state *tokenizer) declaresBitField(first int, colon int) bool {
	last := len(state.tokens) - 1
	if last <= first || state.tokens[last].Kind != TokenName {
		return false
	}
	for index := first; index < last; index++ {
		kind := state.tokens[index].Kind
		if kind != TokenName && kind != TokenStar && kind != TokenDot {
			return false
		}
	}
	position := colon + 1
	for state.byteAt(position) == ' ' || state.byteAt(position) == '\t' {
		position++
	}
	return isDecimalDigit(state.byteAt(position))
}

// followsConditional reports whether the ":" at position belongs to a "?" that was reported earlier on the line.
func (state *tokenizer) followsConditional(position int) bool {
	if state.source[position] != ':' || state.conditionalEnd == 0 {
		return false
	}
	for index := state.conditionalEnd; index < position; index++ {
		if state.source[index] == '\n' {
			return false
		}
	}
	return true
}

// unexpected reports a run of characters that cannot start any token as one error.
func (state *tokenizer) unexpected(start int) int {
	source := state.source
	position := start
	hasLetter := false
	for position < len(source) {
		character := source[position]
		if character < utf8.RuneSelf {
			isFirst := position == start
			if !isFirst {
				break
			}
			position++
			break
		}
		value, size := utf8.DecodeRune(source[position:])
		isInvalid := value == utf8.RuneError && size <= 1
		if isInvalid {
			if position == start {
				end := state.invalidRun(position)
				state.fault(CodeInvalidEncoding, "the source is not valid UTF-8 here", "", position, end)
				state.add(TokenInvalid, position, end)
				return end
			}
			break
		}
		hasLetter = true
		position += size
	}
	if hasLetter {
		state.fault(CodeUnexpectedCharacter, "unexpected text '"+string(source[start:position])+"'", "outside strings and comments only ASCII is used; a name has letters, digits and '_'", start, position)
	} else {
		state.fault(CodeUnexpectedCharacter, "unexpected character "+describeByte(source[start]), "", start, position)
	}
	state.add(TokenInvalid, start, position)
	return position
}

func describeByte(character byte) string {
	isPrintable := character > ' ' && character < 0x7F
	if isPrintable {
		return "'" + string(rune(character)) + "'"
	}
	const digits = "0123456789ABCDEF"
	return "0x" + string([]byte{digits[character>>4], digits[character&15]})
}

type numberFault struct {
	code    string
	message string
	help    string
}

// number reads an integer or real literal. A malformed literal is reported once and still becomes
// a number token, so that the parser does not report the same place again.
func (state *tokenizer) number(start int) int {
	source := state.source
	position := start
	kind := TokenInteger
	var found numberFault
	note := func(code string, message string, help string) {
		if found.code == "" {
			found = numberFault{code: code, message: message, help: help}
		}
	}
	marker := state.byteAt(start + 1)
	isHexadecimal := source[start] == '0' && (marker == 'x' || marker == 'X')
	isBinary := source[start] == '0' && (marker == 'b' || marker == 'B')
	switch {
	case isHexadecimal:
		if marker == 'X' {
			note(CodeNumberUpperCaseMarker, "the hexadecimal prefix is written in lower case", "write 0x")
		}
		position = start + 2
		digitsStart := position
		for position < len(source) {
			if _, isDigit := hexadecimalValue(source[position]); !isDigit {
				break
			}
			position++
		}
		if position == digitsStart {
			note(CodeNumberDigitsMissing, "hexadecimal digits are missing after '0x'", "")
		}
	case isBinary:
		if marker == 'B' {
			note(CodeNumberUpperCaseMarker, "the binary prefix is written in lower case", "write 0b")
		}
		position = start + 2
		digitsStart := position
		for position < len(source) && (source[position] == '0' || source[position] == '1') {
			position++
		}
		if position == digitsStart {
			note(CodeNumberDigitsMissing, "binary digits are missing after '0b'", "")
		} else if position < len(source) && isDecimalDigit(source[position]) {
			note(CodeNumberDigitsMissing, "a binary literal has only the digits 0 and 1", "")
		}
	default:
		for position < len(source) && isDecimalDigit(source[position]) {
			position++
		}
		hasLeadingZero := position-start > 1 && source[start] == '0'
		if hasLeadingZero {
			note(CodeNumberLeadingZero, "a decimal literal does not start with 0; octal literals do not exist", "remove the leading zeros, or write the value with 0x")
		}
		hasPoint := state.byteAt(position) == '.'
		if hasPoint && isDecimalDigit(state.byteAt(position+1)) {
			kind = TokenReal
			position++
			for position < len(source) && isDecimalDigit(source[position]) {
				position++
			}
			exponent := state.byteAt(position)
			if exponent == 'e' || exponent == 'E' {
				if exponent == 'E' {
					note(CodeNumberUpperCaseMarker, "the exponent marker is written in lower case", "write e")
				}
				position++
				sign := state.byteAt(position)
				if sign == '+' || sign == '-' {
					position++
				}
				digitsStart := position
				for position < len(source) && isDecimalDigit(source[position]) {
					position++
				}
				if position == digitsStart {
					note(CodeRealExponentDigits, "digits are missing in the exponent", "")
				}
			}
		} else if hasPoint {
			kind = TokenReal
			position++
			note(CodeRealPointDigits, "a real literal needs a digit on both sides of the point", "write "+string(source[start:position])+"0")
		}
	}
	suffixStart := position
	for position < len(source) && isNamePart(source[position]) {
		position++
	}
	if position > suffixStart {
		suffix := source[suffixStart:position]
		hasSeparator := false
		for _, character := range suffix {
			if character == '_' {
				hasSeparator = true
			}
		}
		isExponent := kind == TokenInteger && !isHexadecimal && !isBinary && (suffix[0] == 'e' || suffix[0] == 'E')
		switch {
		case hasSeparator:
			note(CodeNumberSuffix, "digit separators do not exist", "write the digits without '_'")
		case isExponent:
			note(CodeNumberSuffix, "a real literal needs a point before the exponent", "write "+string(source[start:suffixStart])+".0"+string(suffix))
		default:
			note(CodeNumberSuffix, "number literals have no suffix; '"+string(suffix)+"' cannot follow a number", "remove the suffix: the type comes from the context; use cast to convert")
		}
	}
	if found.code == "" && kind == TokenInteger {
		if _, fits := DecodeIntegerLiteral(source[start:position]); !fits {
			note(CodeIntegerTooLarge, "the integer literal does not fit in 64 bits", "")
		}
	}
	if found.code != "" {
		state.fault(found.code, found.message, found.help, start, position)
	}
	state.add(kind, start, position)
	return position
}

// stringLiteral reads a string literal. Faults inside a closed literal are reported and the token
// stays a string; a literal that is not closed on its line becomes TokenInvalid.
func (state *tokenizer) stringLiteral(start int) int {
	source := state.source
	position := start + 1
	for position < len(source) {
		character := source[position]
		switch {
		case character == '"':
			state.add(TokenString, start, position+1)
			return position + 1
		case character == '\n' || character == '\r':
			return state.unterminated(CodeUnterminatedString, "the string literal is not closed on its line", "close it with '\"'; a string cannot span lines, write \\n for a line break", start, position)
		case character == '\\':
			position = state.escape(position)
		case character < utf8.RuneSelf:
			position++
		default:
			position = state.encoded(position)
		}
	}
	return state.unterminated(CodeUnterminatedString, "the string literal is not closed on its line", "close it with '\"'", start, position)
}

func (state *tokenizer) unterminated(code string, message string, help string, start int, end int) int {
	state.fault(code, message, help, start, end)
	state.add(TokenInvalid, start, end)
	return end
}

// escape checks the escape sequence at position and returns the position after it.
func (state *tokenizer) escape(position int) int {
	_, _, next, fault := decodeEscape(state.source, position)
	switch fault {
	case escapeUnknown:
		state.fault(CodeUnknownEscape, "unknown escape sequence", `the escapes are \n \t \r \0 \a \b \f \v \\ \" \' \xHH \u{H...}`, position, next)
	case escapeByteDigits:
		state.fault(CodeByteEscapeDigits, `the escape \x needs exactly two hexadecimal digits`, "", position, next)
	case escapeUnicodeForm:
		state.fault(CodeUnicodeEscapeForm, `the escape \u needs hexadecimal digits inside braces`, `write for example \u{AC00}`, position, next)
	case escapeUnicodeRange:
		state.fault(CodeUnicodeEscapeRange, "the escape does not name a Unicode code point", "a code point is at most 10FFFF and is not a surrogate", position, next)
	}
	return next
}

func (state *tokenizer) characterLiteral(start int) int {
	source := state.source
	position := start + 1
	count := 0
	for {
		if position >= len(source) || source[position] == '\n' || source[position] == '\r' {
			return state.unterminated(CodeUnterminatedCharacter, "the character literal is not closed on its line", "close it with \"'\"", start, position)
		}
		character := source[position]
		if character == '\'' {
			position++
			break
		}
		switch {
		case character == '\\':
			position = state.escape(position)
		case character < utf8.RuneSelf:
			position++
		default:
			position = state.encoded(position)
		}
		count++
	}
	if count == 0 {
		state.fault(CodeEmptyCharacter, "the character literal is empty", "", start, position)
	} else if count > 1 {
		state.fault(CodeCharacterTooLong, "a character literal holds exactly one code point", "use a string literal for text", start, position)
	}
	state.add(TokenCharacter, start, position)
	return position
}
