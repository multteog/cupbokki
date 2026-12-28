package main

import (
	"io"

	"github.com/multteog/cupbokki"
)

// Codes of the problems that have no place in a source file. They are printed in the JSON form
// only; a defect in the compiler has the code cupbokki.InternalErrorCode in both forms.
const (
	codeUsageError       = "T0001"
	codeUnreadableInput  = "T0002"
	codeUnwritableOutput = "T0003"
)

const usageHelp = "run 'cupbokki --help' for usage"

// errorReporter is where everything the run says on standard error goes. As text each problem is
// printed the moment it is reported. As JSON all of them are kept and printed by finish as one
// document, so standard error holds exactly one JSON value whatever happened.
type errorReporter struct {
	format    diagnosticFormat
	output    io.Writer
	collected []cupbokki.Diagnostic
}

// toolError reports a problem that has no place in a source file. file names the file the
// problem is about, or is empty.
func (reporter *errorReporter) toolError(code string, file string, message string) {
	if reporter.format == diagnosticsAsJSON {
		reporter.collected = append(reporter.collected, cupbokki.Diagnostic{Severity: cupbokki.Error, Code: code, Message: message, File: file})
		return
	}
	writeToolError(reporter.output, message)
}

func (reporter *errorReporter) usageError(message string) {
	if reporter.format == diagnosticsAsJSON {
		reporter.collected = append(reporter.collected, cupbokki.Diagnostic{Severity: cupbokki.Error, Code: codeUsageError, Message: message, Help: usageHelp})
		return
	}
	writeUsageError(reporter.output, message)
}

// sourceDiagnostics reports what one input produced, in the order given.
func (reporter *errorReporter) sourceDiagnostics(diagnostics []cupbokki.Diagnostic, readSource func(path string) ([]byte, bool)) {
	if reporter.format == diagnosticsAsJSON {
		reporter.collected = append(reporter.collected, diagnostics...)
		return
	}
	writeDiagnostics(reporter.output, diagnostics, readSource)
}

// finish ends the report. It must be called once, after the last problem was reported.
func (reporter *errorReporter) finish() {
	if reporter.format == diagnosticsAsJSON {
		reporter.output.Write(appendDiagnosticsAsJSON(nil, reporter.collected))
	}
}
