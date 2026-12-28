package wat

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

func tokenKindsOf(test *testing.T, source string) ([]token, []string) {
	test.Helper()
	diagnostics := &diagnostic.List{}
	tokens := tokenize([]byte(source), "test.wat", diagnostics)
	if diagnostics.HasErrors() {
		test.Fatalf("unexpected lexical errors:\n%s", describeDiagnostics(diagnostics.Sorted(nil)))
	}
	names := map[tokenKind]string{tokenEnd: "end", tokenOpen: "(", tokenClose: ")", tokenKeyword: "keyword", tokenIdentifier: "identifier",
		tokenText: "text", tokenInteger: "integer", tokenFloat: "float"}
	kinds := make([]string, len(tokens))
	for position, current := range tokens {
		kinds[position] = names[current.kind]
	}
	return tokens, kinds
}

func TestTokenKinds(test *testing.T) {
	source := `(module $m "text" 12 -0x1F +1_000 1.5 0x1p3 inf -nan nan:0x7 offset=8 i32.add) ;; comment
(; block (; nested ;) comment ;) local.get`
	_, kinds := tokenKindsOf(test, source)
	expected := "( keyword identifier text integer integer integer float float float float float keyword keyword ) keyword end"
	if strings.Join(kinds, " ") != expected {
		test.Fatalf("kinds:\n  actual   %s\n  expected %s", strings.Join(kinds, " "), expected)
	}
}

func TestNumberPrefixesAndWhitespace(test *testing.T) {
	_, kinds := tokenKindsOf(test, "\tinf infinity\r\nnan nan:0x7 nano i32.add +inf -nan:0x2 $nan 0x12")
	if actual := strings.Join(kinds, " "); actual != "float keyword float float keyword keyword float float identifier integer end" {
		test.Fatal(actual)
	}
}

func TestTokenOffsetsAndPartners(test *testing.T) {
	source := "(a (b) \"x\")"
	tokens, _ := tokenKindsOf(test, source)
	expected := []token{
		{kind: tokenOpen, offset: 0, length: 1, partner: 6},
		{kind: tokenKeyword, offset: 1, length: 1, partner: -1},
		{kind: tokenOpen, offset: 3, length: 1, partner: 4},
		{kind: tokenKeyword, offset: 4, length: 1, partner: -1},
		{kind: tokenClose, offset: 5, length: 1, partner: 2},
		{kind: tokenText, offset: 7, length: 3, partner: -1},
		{kind: tokenClose, offset: 10, length: 1, partner: 0},
		{kind: tokenEnd, offset: 11, length: 0, partner: -1},
	}
	if len(tokens) != len(expected) {
		test.Fatalf("got %d tokens, expected %d", len(tokens), len(expected))
	}
	for position := range expected {
		if tokens[position] != expected[position] {
			test.Fatalf("token %d is %+v, expected %+v", position, tokens[position], expected[position])
		}
	}
}

func TestIdentifierCharacters(test *testing.T) {
	_, kinds := tokenKindsOf(test, "$a!#$%&'*+-./:<=>?@\\^_`|~9 $0")
	if strings.Join(kinds, " ") != "identifier identifier end" {
		test.Fatalf("kinds: %v", kinds)
	}
}

func TestTextEscapes(test *testing.T) {
	cases := []struct {
		quoted   string
		expected string
	}{
		{`""`, ""},
		{`"plain"`, "plain"},
		{`"\t\n\r\"\'\\"`, "\t\n\r\"'\\"},
		{`"\00\7f\Ff\aB"`, "\x00\x7f\xff\xab"},
		{`"\u{41}\u{e9}\u{20AC}\u{1F600}\u{10FFFF}\u{0}"`, "A\u00e9\u20ac\U0001F600\U0010FFFF\x00"},
		{`"한글 😀"`, "한글 😀"},
		{`"a;;b(;c;)"`, "a;;b(;c;)"},
	}
	for _, current := range cases {
		tokens, kinds := tokenKindsOf(test, current.quoted)
		if strings.Join(kinds, " ") != "text end" {
			test.Fatalf("%s gave kinds %v", current.quoted, kinds)
		}
		decoded := appendDecodedText(nil, []byte(current.quoted)[tokens[0].offset:tokens[0].offset+tokens[0].length])
		if string(decoded) != current.expected {
			test.Fatalf("%s decoded to %q, expected %q", current.quoted, decoded, current.expected)
		}
	}
}

func TestLexicalErrors(test *testing.T) {
	cases := []struct {
		source string
		code   string
		offset int
		length int
	}{
		{"(module [)", CodeUnexpectedCharacter, 8, 1},
		{"(module é)", CodeUnexpectedCharacter, 8, 2},
		{"(module ; )", CodeUnexpectedCharacter, 8, 1},
		{"\"abc", CodeUnterminatedString, 0, 4},
		{"\"abc\n(data)", CodeUnterminatedString, 0, 4},
		{`(data "a\qb")`, CodeInvalidEscape, 8, 2},
		{`(data "\u{D800}")`, CodeInvalidEscape, 7, 8},
		{`(data "\u{110000}")`, CodeInvalidEscape, 7, 10},
		{`(data "\u{}")`, CodeInvalidEscape, 7, 4},
		{`(data "\u{12")`, CodeInvalidEscape, 7, 5},
		{`(data "\u12")`, CodeInvalidEscape, 7, 2},
		{`(data "\4")`, CodeInvalidEscape, 7, 2},
		{"(module) (; never closed", CodeUnterminatedComment, 9, 2},
		{"(module Foo)", CodeMalformedToken, 8, 3},
		{"(module $)", CodeMalformedToken, 8, 1},
		{"(@custom)", CodeAnnotationUnsupported, 0, 8},
		{"(data \"a\tb\")", CodeControlCharacterInString, 8, 1},
		{"(func i32.const 1x)", CodeMalformedNumber, 16, 2},
		{"(func i32.const 0x)", CodeMalformedNumber, 16, 2},
		{"(func i32.const 1__0)", CodeMalformedNumber, 16, 4},
		{"(func i32.const 1_)", CodeMalformedNumber, 16, 2},
		{"(func i32.const 0x_1)", CodeMalformedNumber, 16, 4},
		{"(func f32.const 1.5e)", CodeMalformedNumber, 16, 4},
		{"(func f32.const +)", CodeMalformedNumber, 16, 1},
		{"(func f32.const -nan:0x)", CodeMalformedNumber, 16, 7},
		{"(func", CodeUnclosedParenthesis, 0, 1},
		{"(module (func)", CodeUnclosedParenthesis, 0, 1},
		{"(module))", CodeUnexpectedClosing, 8, 1},
	}
	for _, current := range cases {
		diagnostics := expectFailure(test, current.source, current.code)
		if diagnostics[0].Offset != current.offset || diagnostics[0].Length != current.length {
			test.Fatalf("%q: reported at offset %d length %d, expected %d and %d", current.source, diagnostics[0].Offset, diagnostics[0].Length, current.offset, current.length)
		}
	}
}

func TestSeveralLexicalErrorsAreReportedTogether(test *testing.T) {
	expectFailure(test, "(module [ Foo \"a\\q\" 1x)", CodeUnexpectedCharacter, CodeMalformedToken, CodeInvalidEscape, CodeMalformedNumber)
}

func TestSourceLengthLimit(test *testing.T) {
	diagnostics := &diagnostic.List{}
	tokens := tokenizeUpTo([]byte("(module)"), "test.wat", diagnostics, 4)
	items := diagnostics.Sorted(nil)
	if len(items) != 1 || items[0].Code != CodeSourceTooLarge || len(tokens) != 1 || tokens[0].kind != tokenEnd {
		test.Fatalf("unexpected result: %s, %d tokens", describeDiagnostics(items), len(tokens))
	}
}

func TestNestingLimit(test *testing.T) {
	deep := strings.Repeat("(", maximumNestingDepth+3) + strings.Repeat(")", maximumNestingDepth+3)
	expectFailure(test, deep, CodeNestingTooDeep)
	allowed := "(func " + strings.Repeat("(block ", maximumNestingDepth-2) + strings.Repeat(")", maximumNestingDepth-2) + ")"
	mustAssemble(test, allowed)
}

func TestLineCommentEndings(test *testing.T) {
	for _, ending := range []string{"\r", "\r\n", "\n"} {
		mustAssemble(test, "(func ;; comment"+ending+"nop)")
	}
}

func TestStringSeparators(test *testing.T) {
	for _, source := range []string{`(data"a")`, `(data $name"a")`, `(data "a""b")`, `(func "a"0)`} {
		expectFailure(test, source, CodeMalformedToken)
	}
	tokenKindsOf(test, `(data (i32.const 0)"a"(; separator ;)"b")`)
}
