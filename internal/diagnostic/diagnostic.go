// Package diagnostic defines the error and warning values every stage reports.
package diagnostic

import (
	"sort"
	"sync"
	"unicode/utf8"
)

type Severity int

const (
	Error Severity = iota
	Warning
)

func (severity Severity) String() string {
	if severity == Warning {
		return "warning"
	}
	return "error"
}

// Diagnostic is one error or warning tied to a place in a source file.
// Line and Column start at 1. Column counts code points. Length counts bytes.
type Diagnostic struct {
	Severity Severity
	Code     string
	Message  string
	Help     string
	File     string
	Line     int
	Column   int
	Length   int
	Offset   int
}

// List collects diagnostics from any number of goroutines.
type List struct {
	lock  sync.Mutex
	items []Diagnostic
}

func (list *List) Add(item Diagnostic) {
	list.lock.Lock()
	list.items = append(list.items, item)
	list.lock.Unlock()
}

// Report adds an error located by a byte offset into source.
func (list *List) Report(code string, message string, file string, source []byte, offset int, length int) {
	list.ReportWithHelp(code, message, "", file, source, offset, length)
}

// ReportWithHelp is Report with a line that says how to fix the error; help may be empty.
func (list *List) ReportWithHelp(code string, message string, help string, file string, source []byte, offset int, length int) {
	line, column := Locate(source, offset)
	list.Add(Diagnostic{Severity: Error, Code: code, Message: message, Help: help, File: file, Line: line, Column: column, Length: length, Offset: offset})
}

func (list *List) HasErrors() bool {
	list.lock.Lock()
	defer list.lock.Unlock()
	for index := range list.items {
		if list.items[index].Severity == Error {
			return true
		}
	}
	return false
}

// Sorted returns the diagnostics ordered by file order, then position.
// fileOrder lists files in the order they were first loaded; unknown files sort last by name.
func (list *List) Sorted(fileOrder []string) []Diagnostic {
	list.lock.Lock()
	result := make([]Diagnostic, len(list.items))
	copy(result, list.items)
	list.lock.Unlock()
	rank := make(map[string]int, len(fileOrder))
	for index, file := range fileOrder {
		if _, exists := rank[file]; !exists {
			rank[file] = index
		}
	}
	position := func(file string) int {
		if value, exists := rank[file]; exists {
			return value
		}
		return len(fileOrder)
	}
	sort.SliceStable(result, func(left, right int) bool {
		first, second := result[left], result[right]
		firstRank, secondRank := position(first.File), position(second.File)
		if firstRank != secondRank {
			return firstRank < secondRank
		}
		if first.File != second.File {
			return first.File < second.File
		}
		if first.Offset != second.Offset {
			return first.Offset < second.Offset
		}
		if first.Code != second.Code {
			return first.Code < second.Code
		}
		return first.Message < second.Message
	})
	return result
}

// Locate converts a byte offset into a line and a column, both starting at 1.
func Locate(source []byte, offset int) (int, int) {
	if offset > len(source) {
		offset = len(source)
	}
	if offset < 0 {
		offset = 0
	}
	line := 1
	lineStart := 0
	for index := 0; index < offset; index++ {
		if source[index] == '\n' {
			line++
			lineStart = index + 1
		}
	}
	column := utf8.RuneCount(source[lineStart:offset]) + 1
	return line, column
}
