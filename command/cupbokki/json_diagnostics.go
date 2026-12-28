package main

import (
	"strconv"
	"unicode/utf8"

	"github.com/multteog/cupbokki"
)

// appendDiagnosticsAsJSON appends one JSON document: an array with one object per diagnostic,
// in the order given, and a final line end. Every object has the same eight members in the same
// order. A member that does not apply is 0 or "": a problem that is not in a source file has
// line 0, and one that is about no file at all has an empty file.
//
//	[
//	  {"file":"kernel.bokki","line":12,"column":18,"length":1,"severity":"error","code":"B0203","message":"operands have different types","help":""}
//	]
//
// Without diagnostics the document is [].
func appendDiagnosticsAsJSON(destination []byte, diagnostics []cupbokki.Diagnostic) []byte {
	if len(diagnostics) == 0 {
		return append(destination, "[]\n"...)
	}
	destination = append(destination, "[\n"...)
	for index, item := range diagnostics {
		if index > 0 {
			destination = append(destination, ",\n"...)
		}
		destination = append(destination, `  {"file":`...)
		destination = appendJSONString(destination, item.File)
		destination = append(destination, `,"line":`...)
		destination = strconv.AppendInt(destination, int64(item.Line), 10)
		destination = append(destination, `,"column":`...)
		destination = strconv.AppendInt(destination, int64(item.Column), 10)
		destination = append(destination, `,"length":`...)
		destination = strconv.AppendInt(destination, int64(item.Length), 10)
		destination = append(destination, `,"severity":`...)
		destination = appendJSONString(destination, item.Severity.String())
		destination = append(destination, `,"code":`...)
		destination = appendJSONString(destination, item.Code)
		destination = append(destination, `,"message":`...)
		destination = appendJSONString(destination, item.Message)
		destination = append(destination, `,"help":`...)
		destination = appendJSONString(destination, item.Help)
		destination = append(destination, '}')
	}
	return append(destination, "\n]\n"...)
}

// appendJSONString appends text as a JSON string. The result is plain ASCII apart from the
// well-formed UTF-8 of text itself: control characters are escaped, and a byte that is not
// UTF-8 becomes the replacement character U+FFFD.
func appendJSONString(destination []byte, text string) []byte {
	const hexadecimalDigits = "0123456789abcdef"
	destination = append(destination, '"')
	for offset := 0; offset < len(text); {
		character, width := utf8.DecodeRuneInString(text[offset:])
		isInvalidByte := character == utf8.RuneError && width == 1
		switch {
		case isInvalidByte:
			destination = append(destination, `\ufffd`...)
		case character == '"':
			destination = append(destination, `\"`...)
		case character == '\\':
			destination = append(destination, `\\`...)
		case character == '\n':
			destination = append(destination, `\n`...)
		case character == '\r':
			destination = append(destination, `\r`...)
		case character == '\t':
			destination = append(destination, `\t`...)
		case character < 0x20 || character == 0x7F || character == '\u2028' || character == '\u2029':
			destination = append(destination, `\u`...)
			for shift := 12; shift >= 0; shift -= 4 {
				destination = append(destination, hexadecimalDigits[(character>>uint(shift))&0x0F])
			}
		default:
			destination = append(destination, text[offset:offset+width]...)
		}
		offset += width
	}
	return append(destination, '"')
}
