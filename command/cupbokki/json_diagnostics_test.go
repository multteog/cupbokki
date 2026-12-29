package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/multteog/cupbokki"
)

// reportedProblem is one object of the JSON document, read back the way a consumer reads it.
type reportedProblem struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Length   int    `json:"length"`
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Help     string `json:"help"`
}

// readProblems checks that text is exactly one JSON document of the documented shape.
func readProblems(test *testing.T, text string) []reportedProblem {
	test.Helper()
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	var problems []reportedProblem
	if failure := decoder.Decode(&problems); failure != nil {
		test.Fatalf("standard error is not the JSON document: %v\n%s", failure, text)
	}
	if decoder.More() {
		test.Fatalf("standard error holds more than one JSON value:\n%s", text)
	}
	if problems == nil {
		test.Fatalf("the document must be an array, never null:\n%s", text)
	}
	if !strings.HasSuffix(text, "\n") {
		test.Errorf("the document should end with a line end: %q", text)
	}
	return problems
}

func TestAppendDiagnosticsAsJSON(test *testing.T) {
	if actual := string(appendDiagnosticsAsJSON(nil, nil)); actual != "[]\n" {
		test.Errorf("without diagnostics: %q", actual)
	}
	diagnostics := []cupbokki.Diagnostic{
		{Severity: cupbokki.Error, Code: "B0203", Message: "operands have different types: 'u32' and 'i32'", Help: "write cast(u32, offset)",
			File: "kernel.bokki", Line: 12, Column: 18, Length: 1, Offset: 240},
		{Severity: cupbokki.Warning, Code: "B0900", Message: "careful", File: `C:\work\a "b".bokki`, Line: 3, Column: 1, Length: 7},
		{Severity: cupbokki.Error, Code: codeUnreadableInput, Message: "cannot read 'x.bokki': file does not exist", File: "x.bokki"},
	}
	expected := `[
  {"file":"kernel.bokki","line":12,"column":18,"length":1,"severity":"error","code":"B0203","message":"operands have different types: 'u32' and 'i32'","help":"write cast(u32, offset)"},
  {"file":"C:\\work\\a \"b\".bokki","line":3,"column":1,"length":7,"severity":"warning","code":"B0900","message":"careful","help":""},
  {"file":"x.bokki","line":0,"column":0,"length":0,"severity":"error","code":"T0002","message":"cannot read 'x.bokki': file does not exist","help":""}
]
`
	actual := string(appendDiagnosticsAsJSON(nil, diagnostics))
	if actual != expected {
		test.Fatalf("\nactual\n%s\nexpected\n%s", actual, expected)
	}
	problems := readProblems(test, actual)
	if len(problems) != 3 || problems[1].File != `C:\work\a "b".bokki` || problems[0].Line != 12 || problems[2].Code != "T0002" {
		test.Errorf("the document reads back differently: %+v", problems)
	}
}

func TestAppendJSONString(test *testing.T) {
	cases := []struct {
		text     string
		expected string
	}{
		{"", `""`},
		{"plain text", `"plain text"`},
		{`quote " and backslash \`, `"quote \" and backslash \\"`},
		{"line\nfeed\r\ttab", `"line\nfeed\r\ttab"`},
		{"\x00\x01\x1f\x7f", `"\u0000\u0001\u001f\u007f"`},
		{"한글 é 😀", `"한글 é 😀"`},
		{"broken \xff\xfe byte", `"broken \ufffd\ufffd byte"`},
		{"cut \xed\x95", `"cut \ufffd\ufffd"`},
		{"real replacement \ufffd", "\"real replacement \ufffd\""},
		{"separators \u2028\u2029", `"separators \u2028\u2029"`},
		{"</script>", `"</script>"`},
	}
	for _, item := range cases {
		actual := string(appendJSONString(nil, item.text))
		if actual != item.expected {
			test.Errorf("appendJSONString(%q) = %s, expected %s", item.text, actual, item.expected)
		}
		if !json.Valid([]byte(actual)) {
			test.Errorf("appendJSONString(%q) is not JSON: %s", item.text, actual)
		}
	}
}

func TestAppendJSONStringReadsBackForEveryByte(test *testing.T) {
	for value := 0; value < 256; value++ {
		text := "a" + string([]byte{byte(value)}) + "z"
		var decoded string
		if failure := json.Unmarshal(appendJSONString(nil, text), &decoded); failure != nil {
			test.Fatalf("byte 0x%02X: %v", value, failure)
		}
		expected := text
		if value >= 0x80 {
			expected = "a\ufffdz"
		}
		if decoded != expected {
			test.Errorf("byte 0x%02X reads back as %q", value, decoded)
		}
	}
}

func TestRunDiagnosticsAsJSON(test *testing.T) {
	folder := test.TempDir()
	good := filepath.Join(folder, "good.bokki")
	broken := filepath.Join(folder, "broken.bokki")
	warned := filepath.Join(folder, "warned.wat")
	missing := filepath.Join(folder, "missing.bokki")
	writeFile(test, good, "alpha")
	writeFile(test, broken, "error")
	writeFile(test, warned, "warning")

	outcome := runToolWith(fakeToolchain(newRecorder()), good, "--diagnostics", "json")
	if outcome.exitCode != exitSuccess || outcome.standardError != "[]\n" || outcome.standardOutput != "" {
		test.Fatalf("a run without problems: %+v", outcome)
	}

	outcome = runToolWith(fakeToolchain(newRecorder()), "--diagnostics=json", filepath.Join(folder, "none*.bokki"), broken, good, missing, warned, "--jobs", "4")
	if outcome.exitCode != exitInputOutputError || outcome.standardOutput != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	problems := readProblems(test, outcome.standardError)
	expected := []reportedProblem{
		{File: filepath.Join(folder, "none*.bokki"), Severity: "error", Code: "T0002", Message: "no file matches '" + filepath.Join(folder, "none*.bokki") + "'"},
		{File: broken, Line: 1, Column: 1, Length: 5, Severity: "error", Code: "B0001", Message: "broken", Help: "fix it"},
		{File: missing, Severity: "error", Code: "T0002"},
		{File: warned, Line: 1, Column: 1, Length: 7, Severity: "warning", Code: "B0900", Message: "careful"},
	}
	if len(problems) != len(expected) {
		test.Fatalf("expected %d problems, got %+v", len(expected), problems)
	}
	for index, item := range expected {
		actual := problems[index]
		if item.Message == "" {
			if !strings.HasPrefix(actual.Message, "cannot read '"+missing+"': ") {
				test.Errorf("problem %d: unexpected message %q", index, actual.Message)
			}
			actual.Message = ""
		}
		if actual != item {
			test.Errorf("problem %d:\nactual   %+v\nexpected %+v", index, actual, item)
		}
	}
	if !fileExists(filepath.Join(folder, "good.wasm")) || !fileExists(filepath.Join(folder, "warned.wasm")) {
		test.Errorf("the inputs without an error should still be written")
	}
}

func TestRunUsageErrorsAsJSON(test *testing.T) {
	cases := []struct {
		name      string
		arguments []string
		message   string
	}{
		{"unknown option after the format", []string{"a.bokki", "--diagnostics", "json", "--outptu", "x"}, "unknown option '--outptu'; did you mean '--output'?"},
		{"unknown option before the format", []string{"--frobnicate", "a.bokki", "--diagnostics=json"}, "unknown option '--frobnicate'"},
		{"no input", []string{"--diagnostics", "json"}, "no input file is given"},
		{"format given twice", []string{"a.bokki", "--diagnostics", "json", "--diagnostics", "json"}, "option '--diagnostics' is given more than once"},
		{"found while planning", []string{"input.txt", "--diagnostics", "json"},
			"cannot tell the format of 'input.txt': use the extension '.bokki' or '.wat', or give '--from'"},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			outcome := runToolWith(fakeToolchain(newRecorder()), item.arguments...)
			if outcome.exitCode != exitUsageError || outcome.standardOutput != "" {
				test.Fatalf("unexpected outcome: %+v", outcome)
			}
			problems := readProblems(test, outcome.standardError)
			expected := reportedProblem{Severity: "error", Code: "T0001", Message: item.message, Help: "run 'cupbokki --help' for usage"}
			if len(problems) != 1 || problems[0] != expected {
				test.Errorf("\nactual   %+v\nexpected %+v", problems, expected)
			}
		})
	}
	outcome := runTool("a.bokki", "--diagnostics", "xml")
	if outcome.exitCode != exitUsageError || !strings.HasPrefix(outcome.standardError, "cupbokki: invalid value 'xml' for '--diagnostics'") {
		test.Errorf("an unknown format is reported as text: %+v", outcome)
	}
}

func TestRunInternalAndWriteErrorsAsJSON(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	writeFile(test, input, "panic")
	outcome := runToolWith(fakeToolchain(newRecorder()), input, "--diagnostics", "json")
	problems := readProblems(test, outcome.standardError)
	expected := reportedProblem{File: input, Severity: "error", Code: cupbokki.InternalErrorCode,
		Message: "internal error while compiling '" + input + "': the fake compiler fell over"}
	if outcome.exitCode != exitInternalError || len(problems) != 1 || problems[0] != expected {
		test.Errorf("a panic in a compiler: exit code %d, %+v", outcome.exitCode, problems)
	}

	writeFile(test, input, "alpha")
	output := filepath.Join(folder, "no such folder", "out.wasm")
	outcome = runToolWith(fakeToolchain(newRecorder()), input, "--output", output, "--diagnostics", "json")
	problems = readProblems(test, outcome.standardError)
	isWriteError := len(problems) == 1 && problems[0].Code == "T0003" && problems[0].File == output && problems[0].Line == 0 &&
		strings.HasPrefix(problems[0].Message, "cannot write '"+output+"': ")
	if outcome.exitCode != exitInputOutputError || !isWriteError {
		test.Errorf("a write failure: exit code %d, %+v", outcome.exitCode, problems)
	}

	// A loop report writes to stdout after compilation, with JSON diagnostics enabled.
	writeFile(test, input, "export i32 down(i32 n) { while (n > 0) { n -= 1; } return n; }")
	var standardError strings.Builder
	exitCode := run([]string{input, "--opt-report", "--diagnostics", "json"}, panicWriter{}, &standardError)
	problems = readProblems(test, standardError.String())
	isInternalError := len(problems) == 1 && problems[0].Code == cupbokki.InternalErrorCode && problems[0].Message == "internal error: stdout failed"
	if exitCode != exitInternalError || !isInternalError {
		test.Errorf("a panic outside the compilers: exit code %d, %+v", exitCode, problems)
	}
}

func TestRunHelpAndVersionIgnoreTheDiagnosticFormat(test *testing.T) {
	for _, arguments := range [][]string{{"--help", "--diagnostics", "json"}, {"--diagnostics=json", "--version"}} {
		outcome := runTool(arguments...)
		if outcome.exitCode != exitSuccess || outcome.standardError != "" || outcome.standardOutput == "" {
			test.Errorf("%v: %+v", arguments, outcome)
		}
	}
}

func TestRunDiagnosticsAsJSONWithTheRealCompilers(test *testing.T) {
	folder := test.TempDir()
	script := filepath.Join(folder, "broken.bokki")
	module := filepath.Join(folder, "broken.wat")
	writeFile(test, script, "function ( { ] @@@ this is not bokki script\n")
	writeFile(test, module, "(module (func $f (this_is_not_an_instruction)\n")
	outcome := runTool(script, module, "--check", "--diagnostics", "json")
	if outcome.exitCode != exitSourceError {
		test.Fatalf("exit code %d; standard error: %s", outcome.exitCode, outcome.standardError)
	}
	problems := readProblems(test, outcome.standardError)
	sawModule := false
	for _, problem := range problems {
		isComplete := problem.Line >= 1 && problem.Column >= 1 && problem.Severity == "error" && len(problem.Code) == 5 && problem.Message != ""
		if !isComplete {
			test.Errorf("incomplete problem: %+v", problem)
		}
		if problem.File == module {
			sawModule = true
		} else if problem.File != script || sawModule {
			test.Errorf("the problems are not in input order: %+v", problems)
		}
	}
	if len(problems) < 2 || !sawModule {
		test.Errorf("both inputs should report: %+v", problems)
	}
}
