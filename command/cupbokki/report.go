package main

import (
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/multteog/cupbokki"
)

const (
	lineNumberWidth      = 5
	longestQuotedLine    = 200
	sourceLineSeparator  = " | "
	markerLineSeparator  = " |"
	helpLineIndentation  = "  help: "
	toolMessagePrefix    = "cupbokki: "
	usageHintAfterErrors = "Run 'cupbokki --help' for usage."
)

// formatDiagnostic renders one diagnostic the way editors and build tools recognize:
//
//	kernel.bokki:12:18: error[B0203]: operands have different types: 'u32' and 'i32'
//	   12 |     while (index < offset) {
//	      |                  ^
//	  help: write cast(u32, offset)
//
// The two source lines appear only when the source is known and holds that line.
func formatDiagnostic(item cupbokki.Diagnostic, source []byte, hasSource bool) string {
	var text strings.Builder
	hasLine := item.Line > 0
	hasColumn := hasLine && item.Column > 0
	if item.File == "" {
		text.WriteString(toolMessagePrefix)
	} else {
		text.WriteString(item.File)
		if hasLine {
			text.WriteString(":")
			text.WriteString(strconv.Itoa(item.Line))
		}
		if hasColumn {
			text.WriteString(":")
			text.WriteString(strconv.Itoa(item.Column))
		}
		text.WriteString(": ")
	}
	text.WriteString(item.Severity.String())
	if item.Code != "" {
		text.WriteString("[")
		text.WriteString(item.Code)
		text.WriteString("]")
	}
	text.WriteString(": ")
	text.WriteString(item.Message)
	text.WriteString("\n")

	if hasSource && hasColumn {
		line, found := sourceLine(source, item.Line)
		isQuotable := found && utf8.RuneCountInString(line) <= longestQuotedLine
		if isQuotable {
			number := strconv.Itoa(item.Line)
			if len(number) < lineNumberWidth {
				text.WriteString(strings.Repeat(" ", lineNumberWidth-len(number)))
			}
			text.WriteString(number)
			text.WriteString(sourceLineSeparator)
			text.WriteString(line)
			text.WriteString("\n")
			gutterWidth := lineNumberWidth
			if len(number) > gutterWidth {
				gutterWidth = len(number)
			}
			text.WriteString(strings.Repeat(" ", gutterWidth))
			text.WriteString(markerLineSeparator)
			text.WriteString(" ")
			text.WriteString(markerLine(line, item.Column, item.Length))
			text.WriteString("\n")
		}
	}
	if item.Help != "" {
		text.WriteString(helpLineIndentation)
		text.WriteString(item.Help)
		text.WriteString("\n")
	}
	return text.String()
}

// sourceLine returns line number (from 1) of source without its line ending.
func sourceLine(source []byte, number int) (string, bool) {
	start := 0
	for current := 1; current < number; current++ {
		lineEnd := indexOfNewline(source, start)
		if lineEnd < 0 {
			return "", false
		}
		start = lineEnd + 1
	}
	end := indexOfNewline(source, start)
	if end < 0 {
		end = len(source)
	}
	return strings.TrimSuffix(string(source[start:end]), "\r"), true
}

func indexOfNewline(source []byte, start int) int {
	for index := start; index < len(source); index++ {
		if source[index] == '\n' {
			return index
		}
	}
	return -1
}

// markerLine puts carets under the code points that start at column and cover length bytes.
// Tabs before the column are kept so the carets stay aligned however wide a tab is shown.
func markerLine(line string, column int, length int) string {
	characters := []rune(line)
	start := column - 1
	if start > len(characters) {
		start = len(characters)
	}
	var marker strings.Builder
	for _, character := range characters[:start] {
		if character == '\t' {
			marker.WriteRune('\t')
		} else {
			marker.WriteRune(' ')
		}
	}
	caretCount := 0
	remainingBytes := length
	for index := start; index < len(characters) && remainingBytes > 0; index++ {
		remainingBytes -= utf8.RuneLen(characters[index])
		caretCount++
	}
	if caretCount < 1 {
		caretCount = 1
	}
	marker.WriteString(strings.Repeat("^", caretCount))
	return marker.String()
}

// writeDiagnostics prints diagnostics in the order given. readSource supplies the text of a file for the
// quoted line; each file is asked for once.
func writeDiagnostics(errorOutput io.Writer, diagnostics []cupbokki.Diagnostic, readSource func(path string) ([]byte, bool)) {
	type knownSource struct {
		content []byte
		found   bool
	}
	sources := map[string]knownSource{}
	for _, item := range diagnostics {
		known, asked := sources[item.File]
		if !asked {
			if item.File != "" {
				known.content, known.found = readSource(item.File)
			}
			sources[item.File] = known
		}
		io.WriteString(errorOutput, formatDiagnostic(item, known.content, known.found))
	}
}

func hasErrorDiagnostic(diagnostics []cupbokki.Diagnostic) bool {
	for _, item := range diagnostics {
		if item.Severity == cupbokki.Error {
			return true
		}
	}
	return false
}

// writeToolError prints a problem that has no place in a source file, such as a file that cannot be read.
func writeToolError(errorOutput io.Writer, message string) {
	io.WriteString(errorOutput, toolMessagePrefix+message+"\n")
}

func writeUsageError(errorOutput io.Writer, message string) {
	writeToolError(errorOutput, message)
	io.WriteString(errorOutput, usageHintAfterErrors+"\n")
}
