package main

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki"
)

func TestFormatDiagnostic(test *testing.T) {
	source := []byte("first line\r\n\twhile (index < offset) {\nlast = \"한글\" + wrong\n")
	cases := []struct {
		name      string
		item      cupbokki.Diagnostic
		hasSource bool
		expected  string
	}{
		{
			"design example",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0203", Message: "operands have different types: 'u32' and 'i32'",
				Help: "write cast(u32, offset)", File: "kernel.bokki", Line: 12, Column: 18, Length: 1},
			false,
			"kernel.bokki:12:18: error[B0203]: operands have different types: 'u32' and 'i32'\n" +
				"  help: write cast(u32, offset)\n",
		},
		{
			"quoted line with a tab and several carets",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0203", Message: "operands have different types",
				Help: "write cast(u32, offset)", File: "kernel.bokki", Line: 2, Column: 9, Length: 5},
			true,
			"kernel.bokki:2:9: error[B0203]: operands have different types\n" +
				"    2 | \twhile (index < offset) {\n" +
				"      | \t       ^^^^^\n" +
				"  help: write cast(u32, offset)\n",
		},
		{
			"first line loses its carriage return",
			cupbokki.Diagnostic{Severity: cupbokki.Warning, Code: "B0900", Message: "unused", File: "kernel.bokki", Line: 1, Column: 1, Length: 5},
			true,
			"kernel.bokki:1:1: warning[B0900]: unused\n" +
				"    1 | first line\n" +
				"      | ^^^^^\n",
		},
		{
			"columns count code points and length counts bytes",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0001", Message: "bad", File: "kernel.bokki", Line: 3, Column: 9, Length: 6},
			true,
			"kernel.bokki:3:9: error[B0001]: bad\n" +
				"    3 | last = \"한글\" + wrong\n" +
				"      |         ^^\n",
		},
		{
			"zero length still gets one caret",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0001", Message: "bad", File: "kernel.bokki", Line: 3, Column: 1},
			true,
			"kernel.bokki:3:1: error[B0001]: bad\n" +
				"    3 | last = \"한글\" + wrong\n" +
				"      | ^\n",
		},
		{
			"length past the end of the line is cut",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0001", Message: "bad", File: "kernel.bokki", Line: 1, Column: 7, Length: 400},
			true,
			"kernel.bokki:1:7: error[B0001]: bad\n" +
				"    1 | first line\n" +
				"      |       ^^^^\n",
		},
		{
			"column just past the end of the line",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0001", Message: "unexpected end of line", File: "kernel.bokki", Line: 1, Column: 11, Length: 1},
			true,
			"kernel.bokki:1:11: error[B0001]: unexpected end of line\n" +
				"    1 | first line\n" +
				"      |           ^\n",
		},
		{
			"line that the source does not have",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0001", Message: "bad", File: "kernel.bokki", Line: 99, Column: 1},
			true,
			"kernel.bokki:99:1: error[B0001]: bad\n",
		},
		{
			"line without a column",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "W0001", Message: "bad", File: "module.wat", Line: 4},
			true,
			"module.wat:4: error[W0001]: bad\n",
		},
		{
			"file without a position",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0100", Message: "cannot read the module"},
			false,
			"cupbokki: error[B0100]: cannot read the module\n",
		},
		{
			"file only",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0100", Message: "the file is not UTF-8", File: "kernel.bokki"},
			true,
			"kernel.bokki: error[B0100]: the file is not UTF-8\n",
		},
		{
			"no code",
			cupbokki.Diagnostic{Severity: cupbokki.Error, Message: "bad", File: "kernel.bokki", Line: 1, Column: 1},
			false,
			"kernel.bokki:1:1: error: bad\n",
		},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			actual := formatDiagnostic(item.item, source, item.hasSource)
			if actual != item.expected {
				test.Fatalf("\nactual\n%s\nexpected\n%s", actual, item.expected)
			}
		})
	}
}

func TestFormatDiagnosticMatchesTheDesign(test *testing.T) {
	lines := make([]string, 12)
	lines[11] = "    while (index < offset) {"
	source := []byte(strings.Join(lines, "\n"))
	item := cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "B0203", Message: "operands have different types: 'u32' and 'i32'",
		Help: "write cast(u32, offset)", File: "kernel.bokki", Line: 12, Column: 18, Length: 1}
	expected := "kernel.bokki:12:18: error[B0203]: operands have different types: 'u32' and 'i32'\n" +
		"   12 |     while (index < offset) {\n" +
		"      |                  ^\n" +
		"  help: write cast(u32, offset)\n"
	if actual := formatDiagnostic(item, source, true); actual != expected {
		test.Fatalf("\nactual\n%s\nexpected\n%s", actual, expected)
	}
}

func TestFormatDiagnosticSkipsVeryLongLines(test *testing.T) {
	source := []byte(strings.Repeat("x", longestQuotedLine+1))
	item := cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "W0001", Message: "bad", File: "module.wat", Line: 1, Column: 3, Length: 1}
	expected := "module.wat:1:3: error[W0001]: bad\n"
	if actual := formatDiagnostic(item, source, true); actual != expected {
		test.Fatalf("\nactual\n%s\nexpected\n%s", actual, expected)
	}
}

func TestFormatDiagnosticWithWideLineNumber(test *testing.T) {
	lines := make([]string, 123456)
	lines[123455] = "bad"
	source := []byte(strings.Join(lines, "\n"))
	item := cupbokki.Diagnostic{Severity: cupbokki.Error, Code: "W0001", Message: "bad", File: "module.wat", Line: 123456, Column: 1, Length: 3}
	expected := "module.wat:123456:1: error[W0001]: bad\n" +
		"123456 | bad\n" +
		"       | ^^^\n"
	if actual := formatDiagnostic(item, source, true); actual != expected {
		test.Fatalf("\nactual\n%s\nexpected\n%s", actual, expected)
	}
}

func TestSourceLine(test *testing.T) {
	source := []byte("one\ntwo\r\n\nfour")
	cases := []struct {
		number   int
		expected string
		found    bool
	}{
		{1, "one", true},
		{2, "two", true},
		{3, "", true},
		{4, "four", true},
		{5, "", false},
	}
	for _, item := range cases {
		actual, found := sourceLine(source, item.number)
		if actual != item.expected || found != item.found {
			test.Errorf("sourceLine(%d) = %q, %t; expected %q, %t", item.number, actual, found, item.expected, item.found)
		}
	}
}

func TestWriteDiagnosticsReadsEachFileOnce(test *testing.T) {
	readCount := map[string]int{}
	readSource := func(path string) ([]byte, bool) {
		readCount[path]++
		if path == "missing.bokki" {
			return nil, false
		}
		return []byte("alpha\nbeta\n"), true
	}
	diagnostics := []cupbokki.Diagnostic{
		{Severity: cupbokki.Error, Code: "B0001", Message: "one", File: "main.bokki", Line: 1, Column: 1, Length: 5},
		{Severity: cupbokki.Warning, Code: "B0002", Message: "two", File: "main.bokki", Line: 2, Column: 2, Length: 1},
		{Severity: cupbokki.Error, Code: "B0003", Message: "three", File: "missing.bokki", Line: 7, Column: 3},
		{Severity: cupbokki.Error, Code: "B0004", Message: "four", File: "missing.bokki", Line: 8, Column: 3},
	}
	var output strings.Builder
	writeDiagnostics(&output, diagnostics, readSource)
	expected := "main.bokki:1:1: error[B0001]: one\n" +
		"    1 | alpha\n" +
		"      | ^^^^^\n" +
		"main.bokki:2:2: warning[B0002]: two\n" +
		"    2 | beta\n" +
		"      |  ^\n" +
		"missing.bokki:7:3: error[B0003]: three\n" +
		"missing.bokki:8:3: error[B0004]: four\n"
	if output.String() != expected {
		test.Fatalf("\nactual\n%s\nexpected\n%s", output.String(), expected)
	}
	if readCount["main.bokki"] != 1 || readCount["missing.bokki"] != 1 {
		test.Errorf("each file should be read once: %v", readCount)
	}
}

func TestHasErrorDiagnostic(test *testing.T) {
	warning := cupbokki.Diagnostic{Severity: cupbokki.Warning}
	failure := cupbokki.Diagnostic{Severity: cupbokki.Error}
	if hasErrorDiagnostic(nil) || hasErrorDiagnostic([]cupbokki.Diagnostic{warning}) {
		test.Errorf("warnings alone are not errors")
	}
	if !hasErrorDiagnostic([]cupbokki.Diagnostic{warning, failure}) {
		test.Errorf("an error was not found")
	}
}
