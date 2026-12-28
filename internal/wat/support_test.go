package wat

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

func describeDiagnostics(diagnostics []diagnostic.Diagnostic) string {
	var description strings.Builder
	for _, item := range diagnostics {
		description.WriteString(item.Code + " " + item.File + ":" + decimal(item.Line) + ":" + decimal(item.Column) + " " + item.Message)
		if item.Help != "" {
			description.WriteString(" (help: " + item.Help + ")")
		}
		description.WriteString("\n")
	}
	return description.String()
}

func decimal(value int) string {
	return string(appendUnsigned(nil, uint64(value)))
}

func mustAssembleWith(test testing.TB, source string, pool *parallel.Pool) *wasm.Module {
	test.Helper()
	module, diagnostics := Assemble([]byte(source), "test.wat", pool)
	if module == nil || len(diagnostics) > 0 {
		test.Fatalf("the source did not assemble:\n%s\nsource:\n%s", describeDiagnostics(diagnostics), source)
	}
	return module
}

func mustAssemble(test testing.TB, source string) *wasm.Module {
	test.Helper()
	return mustAssembleWith(test, source, nil)
}

func encode(module *wasm.Module) []byte {
	return wasm.Encode(module, wasm.EncodeOptions{}, nil)
}

// functionCode assembles a module whose only function has the given body and returns its code.
func functionCode(test testing.TB, body string) []byte {
	test.Helper()
	module := mustAssemble(test, "(module (type (func)) (func "+body+"))")
	return module.Functions[0].Code
}

func expectBytes(test testing.TB, description string, actual []byte, expected []byte) {
	test.Helper()
	if !bytes.Equal(actual, expected) {
		test.Fatalf("%s:\n  actual   % X\n  expected % X", description, actual, expected)
	}
}

func expectBody(test testing.TB, body string, build func(expected *wasm.Body)) {
	test.Helper()
	var expected wasm.Body
	build(&expected)
	expectBytes(test, body, functionCode(test, body), expected.Bytes())
}

// expectFailure assembles source and checks that it fails with exactly the given codes, in order.
func expectFailure(test testing.TB, source string, codes ...string) []diagnostic.Diagnostic {
	test.Helper()
	module, diagnostics := Assemble([]byte(source), "test.wat", nil)
	if module != nil {
		test.Fatalf("the source assembled, but %v was expected:\n%s", codes, source)
	}
	actual := make([]string, len(diagnostics))
	for position, item := range diagnostics {
		actual[position] = item.Code
	}
	if strings.Join(actual, " ") != strings.Join(codes, " ") {
		test.Fatalf("expected codes %v, got:\n%ssource:\n%s", codes, describeDiagnostics(diagnostics), source)
	}
	for _, item := range diagnostics {
		checkDiagnosticShape(test, item, source)
	}
	return diagnostics
}

// checkDiagnosticShape checks the rules every diagnostic follows.
func checkDiagnosticShape(test testing.TB, item diagnostic.Diagnostic, source string) {
	test.Helper()
	first := item.Message[0]
	startsLowerCase := first < 'A' || first > 'Z'
	if !startsLowerCase || strings.HasSuffix(item.Message, ".") {
		test.Fatalf("the message %q must start in lower case and have no final period", item.Message)
	}
	line, column := diagnostic.Locate([]byte(source), item.Offset)
	positionIsConsistent := item.File == "test.wat" && item.Severity == diagnostic.Error && item.Line == line && item.Column == column &&
		item.Offset >= 0 && item.Offset+item.Length <= len(source)
	if !positionIsConsistent {
		test.Fatalf("inconsistent position in %+v", item)
	}
}

// expectRoundTrip checks the printer invariant: printing and assembling again gives the same binary.
func expectRoundTrip(test testing.TB, module *wasm.Module, pool *parallel.Pool) {
	test.Helper()
	printed := Print(module, pool)
	again, diagnostics := Assemble(printed, "printed.wat", pool)
	if again == nil {
		test.Fatalf("the printed text did not assemble:\n%s\ntext:\n%s", describeDiagnostics(diagnostics), printed)
	}
	if !bytes.Equal(encode(module), encode(again)) {
		test.Fatalf("the printed text assembled into a different binary:\n%s\n  before % X\n  after  % X", printed, encode(module), encode(again))
	}
}
