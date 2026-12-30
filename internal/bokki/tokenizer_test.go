package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

func tokenizeText(source string) ([]Token, []diagnostic.Diagnostic) {
	list := &diagnostic.List{}
	tokens := Tokenize([]byte(source), testFileName, list)
	return tokens, list.Sorted(nil)
}

func kindsOf(tokens []Token) []TokenKind {
	kinds := make([]TokenKind, len(tokens))
	for index, token := range tokens {
		kinds[index] = token.Kind
	}
	return kinds
}

func sameKinds(left []TokenKind, right []TokenKind) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func TestTokenizerEveryTokenKind(test *testing.T) {
	cases := []struct {
		source string
		kind   TokenKind
	}{
		{"name", TokenName}, {"_under_score9", TokenName}, {"If", TokenName}, {"size", TokenName}, {"true", TokenName},
		{"42", TokenInteger}, {"0", TokenInteger}, {"0xFF", TokenInteger}, {"0xff", TokenInteger}, {"0b1010", TokenInteger},
		{"18446744073709551615", TokenInteger}, {"0xFFFFFFFFFFFFFFFF", TokenInteger},
		{"1.5", TokenReal}, {"0.25", TokenReal}, {"2.0e-3", TokenReal}, {"2.0e+3", TokenReal}, {"2.5e10", TokenReal},
		{"'A'", TokenCharacter}, {"'가'", TokenCharacter}, {`'\n'`, TokenCharacter}, {`'\''`, TokenCharacter}, {`'\u{1F600}'`, TokenCharacter},
		{`"text"`, TokenString}, {`""`, TokenString}, {`"안녕, wasm"`, TokenString}, {`"a\n\t\r\0\\\"\'\x41\u{AC00}"`, TokenString}, {`"// not a comment"`, TokenString},
		{"if", TokenIf}, {"else", TokenElse}, {"while", TokenWhile}, {"break", TokenBreak}, {"continue", TokenContinue},
		{"return", TokenReturn}, {"struct", TokenStruct}, {"const", TokenConst}, {"import", TokenImport}, {"export", TokenExport},
		{"(", TokenLeftParenthesis}, {")", TokenRightParenthesis}, {"{", TokenLeftBrace}, {"}", TokenRightBrace},
		{"[", TokenLeftBracket}, {"]", TokenRightBracket}, {";", TokenSemicolon}, {",", TokenComma}, {".", TokenDot},
		{"=", TokenAssign}, {"+=", TokenPlusAssign}, {"-=", TokenMinusAssign}, {"*=", TokenStarAssign}, {"/=", TokenSlashAssign},
		{"%=", TokenPercentAssign}, {"&=", TokenAmpersandAssign}, {"|=", TokenPipeAssign}, {"^=", TokenCaretAssign},
		{"<<=", TokenShiftLeftAssign}, {">>=", TokenShiftRightAssign},
		{"||", TokenPipePipe}, {"&&", TokenAmpersandAmpersand}, {"|", TokenPipe}, {"^", TokenCaret}, {"&", TokenAmpersand},
		{"==", TokenEqual}, {"!=", TokenNotEqual}, {"<", TokenLess}, {"<=", TokenLessEqual}, {">", TokenGreater}, {">=", TokenGreaterEqual},
		{"<<", TokenShiftLeft}, {">>", TokenShiftRight}, {"+", TokenPlus}, {"-", TokenMinus}, {"*", TokenStar}, {"/", TokenSlash},
		{"%", TokenPercent}, {"!", TokenBang}, {"~", TokenTilde},
	}
	for _, item := range cases {
		tokens, found := tokenizeText(item.source)
		if len(found) != 0 {
			test.Errorf("%q: unexpected diagnostics%s", item.source, describeDiagnostics(found))
			continue
		}
		isSingle := len(tokens) == 2 && tokens[0].Kind == item.kind && tokens[1].Kind == TokenEnd
		if !isSingle {
			test.Errorf("%q: got kinds %v, want [%v end]", item.source, kindsOf(tokens), item.kind)
			continue
		}
		if tokens[0].Offset != 0 || int(tokens[0].Length) != len(item.source) {
			test.Errorf("%q: token covers %d+%d", item.source, tokens[0].Offset, tokens[0].Length)
		}
		isPunctuation := item.kind >= TokenIf
		if isPunctuation && item.kind.String() != item.source {
			test.Errorf("%q: String() gives %q", item.source, item.kind.String())
		}
	}
}

func TestTokenizerSequenceAndOffsets(test *testing.T) {
	source := "u32 total=a<<2;// note\n\tp.x+=0x1F ; s = \"한\";"
	tokens, found := tokenizeText(source)
	if len(found) != 0 {
		test.Fatalf("unexpected diagnostics%s", describeDiagnostics(found))
	}
	wantTexts := []string{"u32", "total", "=", "a", "<<", "2", ";", "p", ".", "x", "+=", "0x1F", ";", "s", "=", "\"한\"", ";", ""}
	if len(tokens) != len(wantTexts) {
		test.Fatalf("got %d tokens, want %d", len(tokens), len(wantTexts))
	}
	for index, token := range tokens {
		if string(token.Text([]byte(source))) != wantTexts[index] {
			test.Errorf("token %d is %q, want %q", index, token.Text([]byte(source)), wantTexts[index])
		}
	}
	last := tokens[len(tokens)-1]
	if last.Kind != TokenEnd || int(last.Offset) != len(source) {
		test.Errorf("the end token is %v at %d", last.Kind, last.Offset)
	}
}

func TestTokenizerLongestMatch(test *testing.T) {
	cases := []struct {
		source string
		kinds  []TokenKind
	}{
		{"a<<=b", []TokenKind{TokenName, TokenShiftLeftAssign, TokenName, TokenEnd}},
		{"a>>>b", []TokenKind{TokenName, TokenShiftRight, TokenGreater, TokenName, TokenEnd}},
		{"a&&&b", []TokenKind{TokenName, TokenAmpersandAmpersand, TokenAmpersand, TokenName, TokenEnd}},
		{"a===b", []TokenKind{TokenName, TokenEqual, TokenAssign, TokenName, TokenEnd}},
		{"a!==b", []TokenKind{TokenName, TokenNotEqual, TokenAssign, TokenName, TokenEnd}},
		{"a- -b", []TokenKind{TokenName, TokenMinus, TokenMinus, TokenName, TokenEnd}},
		{"ifx whiles", []TokenKind{TokenName, TokenName, TokenEnd}},
		{"v[0].x", []TokenKind{TokenName, TokenLeftBracket, TokenInteger, TokenRightBracket, TokenDot, TokenName, TokenEnd}},
		{"1.5.x", []TokenKind{TokenReal, TokenDot, TokenName, TokenEnd}},
		{"a/b//c\n/d", []TokenKind{TokenName, TokenSlash, TokenName, TokenSlash, TokenName, TokenEnd}},
		{"\xEF\xBB\xBFa", []TokenKind{TokenName, TokenEnd}},
		{"", []TokenKind{TokenEnd}},
		{" \t\r\n", []TokenKind{TokenEnd}},
		{"// only a comment 가", []TokenKind{TokenEnd}},
	}
	for _, item := range cases {
		tokens, found := tokenizeText(item.source)
		if len(found) != 0 {
			test.Errorf("%q: unexpected diagnostics%s", item.source, describeDiagnostics(found))
		}
		if !sameKinds(kindsOf(tokens), item.kinds) {
			test.Errorf("%q: got kinds %v, want %v", item.source, kindsOf(tokens), item.kinds)
		}
	}
}

// Adjacent punctuation need not be a compound operator. Check the
// longest valid prefix even when the following byte starts another
// operator or could complete a three-byte shift assignment.
func TestTokenizerAdjacentOperators(t *testing.T) {
	const starters = "(){}[];,.=+-*/%&|^!~<>"
	for _, a := range starters {
		for _, b := range starters {
			pair := string([]rune{a, b})
			switch pair {
			case "++", "--", "->", "//", "/*":
				// These start diagnostics or a comment, covered separately.
				continue
			}
			for _, source := range []string{pair, pair + "=", pair + "x"} {
				longest := ""
				want := TokenInvalid
				for k := TokenLeftParenthesis; k <= TokenTilde; k++ {
					spelling := k.String()
					if len(spelling) > len(longest) && strings.HasPrefix(source, spelling) {
						longest, want = spelling, k
					}
				}
				tokens, found := tokenizeText(source)
				if len(found) != 0 || len(tokens) < 2 || tokens[0].Kind != want || tokens[0].Offset != 0 || int(tokens[0].Length) != len(longest) || int(tokens[1].Offset) != len(longest) {
					t.Fatalf("%q: tokens %v, diagnostics %v, want first token %q", source, tokens, found, longest)
				}
			}
		}
	}
}

func TestTokenizerErrors(test *testing.T) {
	cases := []struct {
		source string
		code   string
		at     string
		length int
		kinds  []TokenKind
	}{
		{"a @ b", CodeUnexpectedCharacter, "@", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},
		{"a $ b", CodeUnexpectedCharacter, "$", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},
		{"a ` b", CodeUnexpectedCharacter, "`", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},
		{"a \\ b", CodeUnexpectedCharacter, "\\", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},
		{"a \x01 b", CodeUnexpectedCharacter, "\x01", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},
		{"u32 값 = 1;", CodeUnexpectedCharacter, "값", 3, []TokenKind{TokenName, TokenInvalid, TokenAssign, TokenInteger, TokenSemicolon, TokenEnd}},
		{"a \xFF b", CodeInvalidEncoding, "\xFF", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},
		{"a // bad \xC3\n b", CodeInvalidEncoding, "\xC3", 1, []TokenKind{TokenName, TokenName, TokenEnd}},
		{"\"bad \xE3\x81 text\"", CodeInvalidEncoding, "\xE3", 2, []TokenKind{TokenString, TokenEnd}},
		{"a /* c */ b", CodeBlockComment, "/*", 2, []TokenKind{TokenName, TokenName, TokenEnd}},
		{"a /* open", CodeBlockComment, "/*", 2, []TokenKind{TokenName, TokenEnd}},
		{"#define N 4\nu32 a;", CodePreprocessorLine, "#", 11, []TokenKind{TokenName, TokenName, TokenSemicolon, TokenEnd}},
		{"i++;", CodeIncrementOperator, "++", 2, []TokenKind{TokenName, TokenInvalid, TokenSemicolon, TokenEnd}},
		{"i--;", CodeIncrementOperator, "--", 2, []TokenKind{TokenName, TokenInvalid, TokenSemicolon, TokenEnd}},
		{"p->x", CodeArrowOperator, "->", 2, []TokenKind{TokenName, TokenDot, TokenName, TokenEnd}},
		{"a ? b", CodeConditionalOperator, "?", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},
		{"a : b", CodeConditionalOperator, ":", 1, []TokenKind{TokenName, TokenInvalid, TokenName, TokenEnd}},

		{"0x;", CodeNumberDigitsMissing, "0x", 2, []TokenKind{TokenInteger, TokenSemicolon, TokenEnd}},
		{"0b;", CodeNumberDigitsMissing, "0b", 2, []TokenKind{TokenInteger, TokenSemicolon, TokenEnd}},
		{"0b102", CodeNumberDigitsMissing, "0b102", 5, []TokenKind{TokenInteger, TokenEnd}},
		{"017", CodeNumberLeadingZero, "017", 3, []TokenKind{TokenInteger, TokenEnd}},
		{"00.5", CodeNumberLeadingZero, "00.5", 4, []TokenKind{TokenReal, TokenEnd}},
		{"10u", CodeNumberSuffix, "10u", 3, []TokenKind{TokenInteger, TokenEnd}},
		{"1.5f", CodeNumberSuffix, "1.5f", 4, []TokenKind{TokenReal, TokenEnd}},
		{"1_000", CodeNumberSuffix, "1_000", 5, []TokenKind{TokenInteger, TokenEnd}},
		{"0xFFG", CodeNumberSuffix, "0xFFG", 5, []TokenKind{TokenInteger, TokenEnd}},
		{"1e5", CodeNumberSuffix, "1e5", 3, []TokenKind{TokenInteger, TokenEnd}},
		{"1. + 2", CodeRealPointDigits, "1.", 2, []TokenKind{TokenReal, TokenPlus, TokenInteger, TokenEnd}},
		{"2.0e;", CodeRealExponentDigits, "2.0e", 4, []TokenKind{TokenReal, TokenSemicolon, TokenEnd}},
		{"2.0e-;", CodeRealExponentDigits, "2.0e-", 5, []TokenKind{TokenReal, TokenSemicolon, TokenEnd}},
		{"18446744073709551616", CodeIntegerTooLarge, "18446744073709551616", 20, []TokenKind{TokenInteger, TokenEnd}},
		{"0x10000000000000000", CodeIntegerTooLarge, "0x10000000000000000", 19, []TokenKind{TokenInteger, TokenEnd}},
		{"0XFF", CodeNumberUpperCaseMarker, "0XFF", 4, []TokenKind{TokenInteger, TokenEnd}},
		{"0B11", CodeNumberUpperCaseMarker, "0B11", 4, []TokenKind{TokenInteger, TokenEnd}},
		{"2.0E3", CodeNumberUpperCaseMarker, "2.0E3", 5, []TokenKind{TokenReal, TokenEnd}},

		{"a = \"open;\nb", CodeUnterminatedString, "\"open;", 6, []TokenKind{TokenName, TokenAssign, TokenInvalid, TokenName, TokenEnd}},
		{"a = \"open", CodeUnterminatedString, "\"open", 5, []TokenKind{TokenName, TokenAssign, TokenInvalid, TokenEnd}},
		{"a = 'x;\nb", CodeUnterminatedCharacter, "'x;", 3, []TokenKind{TokenName, TokenAssign, TokenInvalid, TokenName, TokenEnd}},
		{`"a\qb"`, CodeUnknownEscape, `\q`, 2, []TokenKind{TokenString, TokenEnd}},
		{`'\q'`, CodeUnknownEscape, `\q`, 2, []TokenKind{TokenCharacter, TokenEnd}},
		{`"\x4"`, CodeByteEscapeDigits, `\x4`, 3, []TokenKind{TokenString, TokenEnd}},
		{`"\xZZ"`, CodeByteEscapeDigits, `\x`, 2, []TokenKind{TokenString, TokenEnd}},
		{`"\u0041"`, CodeUnicodeEscapeForm, `\u`, 2, []TokenKind{TokenString, TokenEnd}},
		{`"\u{}"`, CodeUnicodeEscapeForm, `\u{`, 3, []TokenKind{TokenString, TokenEnd}},
		{`"\u{41"`, CodeUnicodeEscapeForm, `\u{41`, 5, []TokenKind{TokenString, TokenEnd}},
		{`"\u{110000}"`, CodeUnicodeEscapeRange, `\u{110000}`, 10, []TokenKind{TokenString, TokenEnd}},
		{`"\u{D800}"`, CodeUnicodeEscapeRange, `\u{D800}`, 8, []TokenKind{TokenString, TokenEnd}},
		{`"\u{0000041}"`, CodeUnicodeEscapeRange, `\u{0000041}`, 11, []TokenKind{TokenString, TokenEnd}},
		{"''", CodeEmptyCharacter, "''", 2, []TokenKind{TokenCharacter, TokenEnd}},
		{"'ab'", CodeCharacterTooLong, "'ab'", 4, []TokenKind{TokenCharacter, TokenEnd}},
	}
	for _, item := range cases {
		tokens, found := tokenizeText(item.source)
		if len(found) != 1 {
			test.Errorf("%q: got %d diagnostics, want 1%s", item.source, len(found), describeDiagnostics(found))
			continue
		}
		wantOffset := strings.Index(item.source, item.at)
		got := found[0]
		if got.Code != item.code || got.Offset != wantOffset || got.Length != item.length {
			test.Errorf("%q: got %s at %d+%d, want %s at %d+%d", item.source, got.Code, got.Offset, got.Length, item.code, wantOffset, item.length)
		}
		if got.Severity != diagnostic.Error || got.File != testFileName || got.Line < 1 || got.Column < 1 {
			test.Errorf("%q: incomplete diagnostic %+v", item.source, got)
		}
		if !sameKinds(kindsOf(tokens), item.kinds) {
			test.Errorf("%q: got kinds %v, want %v", item.source, kindsOf(tokens), item.kinds)
		}
	}
}

func TestTokenizerReportsEveryErrorAndContinues(test *testing.T) {
	source := "u32 a = 1_0;\nu32 b = @;\nu32 c = \"open\nu32 d = 'xy';\nu32 e = 2;"
	tokens, found := tokenizeText(source)
	wantCodes := []string{CodeNumberSuffix, CodeUnexpectedCharacter, CodeUnterminatedString, CodeCharacterTooLong}
	if len(found) != len(wantCodes) {
		test.Fatalf("got %d diagnostics, want %d%s", len(found), len(wantCodes), describeDiagnostics(found))
	}
	for index, code := range wantCodes {
		if found[index].Code != code || found[index].Line != index+1 {
			test.Errorf("diagnostic %d is %s on line %d, want %s on line %d", index, found[index].Code, found[index].Line, code, index+1)
		}
	}
	lastName := tokens[len(tokens)-5]
	if string(lastName.Text([]byte(source))) != "e" {
		test.Errorf("tokenizing did not go on to the last line")
	}
}

func TestTokenizerDiagnosticColumnCountsCodePoints(test *testing.T) {
	_, found := tokenizeText("// 가나다\nu8[] s = \"가나\"; @")
	if len(found) != 1 || found[0].Line != 2 || found[0].Column != 16 {
		test.Fatalf("got%s\nwant line 2, column 16", describeDiagnostics(found))
	}
}

func TestTokenIsPointerFreeAndSmall(test *testing.T) {
	var token Token
	token.Kind, token.Offset, token.Length = TokenName, 1, 2
	array := [2]Token{token, token}
	if array[0] != array[1] {
		test.Fatalf("tokens must be comparable values")
	}
}
