package diagnostic

import (
	"sync"
	"unicode/utf8"
)

// Locator serves concurrent diagnostics for one immutable source. The first
// distant lookup indexes rune boundaries near each 256-byte boundary, so even
// thousands of errors on a single line need only a short scan per error.
type Locator struct {
	once   sync.Once
	points []position
}

type position struct {
	offset, line, column int
}

const interval = 256

func (locator *Locator) Locate(source []byte, offset int) (int, int) {
	offset = max(0, min(offset, len(source)))
	if offset < interval {
		return Locate(source, offset)
	}
	locator.once.Do(func() {
		locator.points = make([]position, len(source)/interval+1)
		line, column := 1, 1
		for start := 0; start < len(source); {
			character, width := utf8.DecodeRune(source[start:])
			end := start + width
			if end/interval != start/interval {
				// Keep the boundary before the rune, even for offsets in its middle.
				locator.points[end/interval] = position{start, line, column}
			}
			if character == '\n' {
				line++
				column = 1
			} else {
				column++
			}
			start = end
		}
	})
	base := locator.points[offset/interval]
	line, column := Locate(source[base.offset:offset], offset-base.offset)
	if line == 1 {
		column += base.column - 1
	}
	return base.line + line - 1, column
}

func (locator *Locator) Report(list *List, code, message, help, file string, source []byte, offset, length int) {
	line, column := locator.Locate(source, offset)
	list.Add(Diagnostic{Severity: Error, Code: code, Message: message, Help: help, File: file, Line: line, Column: column, Length: length, Offset: offset})
}
