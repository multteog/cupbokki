package bokki

import (
	"math"
	"testing"
)

func TestDecodeStringLiteral(test *testing.T) {
	cases := []struct {
		literal string
		want    string
	}{
		{`""`, ""},
		{`"text"`, "text"},
		{`"안녕, wasm"`, "안녕, wasm"},
		{`"a\nb"`, "a\nb"},
		{`"\t\r\0"`, "\t\r\x00"},
		{`"\\ \" \'"`, `\ " '`},
		{`"it's"`, "it's"},
		{`"\x41\x00\xFF\x7f"`, "A\x00\xFF\x7F"},
		{`"\u{41}"`, "A"},
		{`"\u{AC00}"`, "가"},
		{`"\u{ac00}\u{1F600}\u{10FFFF}\u{0}"`, "가😀\U0010FFFF\x00"},
		{`"\u{00E9}"`, "é"},
		{`"\\n"`, `\n`},
		{`"tab	inside"`, "tab\tinside"},
		{`"// no comment"`, "// no comment"},
	}
	for _, item := range cases {
		got, isWellFormed := DecodeStringLiteral([]byte(item.literal), nil)
		if !isWellFormed || string(got) != item.want {
			test.Errorf("%s: got %q (%v), want %q", item.literal, got, isWellFormed, item.want)
		}
		_, found := tokenizeText(item.literal)
		if len(found) != 0 {
			test.Errorf("%s: the tokenizer rejects it%s", item.literal, describeDiagnostics(found))
		}
	}
}

func TestDecodeStringLiteralAppends(test *testing.T) {
	got, isWellFormed := DecodeStringLiteral([]byte(`"bc"`), []byte("a"))
	if !isWellFormed || string(got) != "abc" {
		test.Fatalf("got %q", got)
	}
}

func TestDecodeStringLiteralRejectsMalformed(test *testing.T) {
	cases := []string{``, `"`, `"open`, `open"`, `"a\q"`, `"\x4"`, `"\xZZ"`, `"\u0041"`, `"\u{}"`, `"\u{110000}"`, `"\u{D800}"`, `"\u{DFFF}"`, `"\u{1234567}"`, `"a"b"`, "\"a\nb\"", `"\"`, "\"\xFF\"", `'a'`}
	for _, literal := range cases {
		if _, isWellFormed := DecodeStringLiteral([]byte(literal), nil); isWellFormed {
			test.Errorf("%q: accepted", literal)
		}
	}
}

func TestDecodeCharacterLiteral(test *testing.T) {
	cases := []struct {
		literal string
		want    rune
	}{
		{`'A'`, 'A'}, {`' '`, ' '}, {`'가'`, 0xAC00}, {`'😀'`, 0x1F600}, {`'"'`, '"'},
		{`'\n'`, 10}, {`'\t'`, 9}, {`'\r'`, 13}, {`'\0'`, 0}, {`'\\'`, '\\'}, {`'\"'`, '"'}, {`'\''`, '\''},
		{`'\x41'`, 0x41}, {`'\xFF'`, 0xFF}, {`'\u{AC00}'`, 0xAC00}, {`'\u{10FFFF}'`, 0x10FFFF},
	}
	for _, item := range cases {
		got, isWellFormed := DecodeCharacterLiteral([]byte(item.literal))
		if !isWellFormed || got != item.want {
			test.Errorf("%s: got %d (%v), want %d", item.literal, got, isWellFormed, item.want)
		}
		_, found := tokenizeText(item.literal)
		if len(found) != 0 {
			test.Errorf("%s: the tokenizer rejects it%s", item.literal, describeDiagnostics(found))
		}
	}
}

func TestDecodeCharacterLiteralRejectsMalformed(test *testing.T) {
	cases := []string{``, `'`, `''`, `'ab'`, `'\q'`, `'\x4'`, `'\u{}'`, `'\u{D800}'`, `'\n `, `'\nx'`, "'\xFF'", `'''`, `"a"`, "'\n'"}
	for _, literal := range cases {
		if _, isWellFormed := DecodeCharacterLiteral([]byte(literal)); isWellFormed {
			test.Errorf("%q: accepted", literal)
		}
	}
}

func TestDecodeIntegerLiteral(test *testing.T) {
	cases := []struct {
		literal string
		want    uint64
		fits    bool
	}{
		{"0", 0, true}, {"42", 42, true}, {"0xFF", 255, true}, {"0xff", 255, true}, {"0b1010", 10, true},
		{"4294967296", 4294967296, true},
		{"18446744073709551615", math.MaxUint64, true}, {"18446744073709551616", 0, false},
		{"0xFFFFFFFFFFFFFFFF", math.MaxUint64, true}, {"0x10000000000000000", 0, false},
		{"0b" + "1111111111111111111111111111111111111111111111111111111111111111", math.MaxUint64, true},
		{"", 0, false}, {"0x", 0, false}, {"0b2", 0, false}, {"12a", 0, false}, {"1.5", 0, false}, {"-1", 0, false},
	}
	for _, item := range cases {
		got, fits := DecodeIntegerLiteral([]byte(item.literal))
		if fits != item.fits || got != item.want {
			test.Errorf("%s: got %d (%v), want %d (%v)", item.literal, got, fits, item.want, item.fits)
		}
	}
}

func TestDecodeRealLiteral(test *testing.T) {
	cases := []struct {
		literal string
		bits    int
		want    float64
		fits    bool
	}{
		{"1.5", 64, 1.5, true}, {"0.25", 64, 0.25, true}, {"2.0e-3", 64, 0.002, true}, {"2.0e+3", 64, 2000, true},
		{"42", 64, 42, true}, {"0xFF", 64, 255, true}, {"0b101", 32, 5, true},
		{"0.1", 32, float64(float32(0.1)), true},
		{"1.0e39", 32, 0, false}, {"1.0e39", 64, 1.0e39, true}, {"1.0e400", 64, 0, false},
		{"inf", 64, 0, false}, {"", 64, 0, false}, {"0x", 64, 0, false},
	}
	for _, item := range cases {
		got, fits := DecodeRealLiteral([]byte(item.literal), item.bits)
		if fits != item.fits || (fits && got != item.want) {
			test.Errorf("%s as f%d: got %v (%v), want %v (%v)", item.literal, item.bits, got, fits, item.want, item.fits)
		}
	}
}
