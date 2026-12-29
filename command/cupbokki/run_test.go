package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/multteog/cupbokki"
)

type runOutcome struct {
	exitCode       int
	standardOutput string
	standardError  string
}

func runTool(arguments ...string) runOutcome {
	var standardOutput, standardError bytes.Buffer
	exitCode := run(arguments, &standardOutput, &standardError)
	return runOutcome{exitCode: exitCode, standardOutput: standardOutput.String(), standardError: standardError.String()}
}

func runToolWith(compilers toolchain, arguments ...string) runOutcome {
	var standardOutput, standardError bytes.Buffer
	exitCode := runWith(compilers, arguments, &standardOutput, &standardError)
	return runOutcome{exitCode: exitCode, standardOutput: standardOutput.String(), standardError: standardError.String()}
}

func writeFile(test *testing.T, path string, content string) {
	test.Helper()
	if failure := os.MkdirAll(filepath.Dir(path), 0o755); failure != nil {
		test.Fatal(failure)
	}
	if failure := os.WriteFile(path, []byte(content), 0o644); failure != nil {
		test.Fatal(failure)
	}
}

func fileExists(path string) bool {
	_, failure := os.Stat(path)
	return failure == nil
}

func readFile(test *testing.T, path string) string {
	test.Helper()
	content, failure := os.ReadFile(path)
	if failure != nil {
		test.Fatal(failure)
	}
	return string(content)
}

// recordedCall is what a fake compiler was asked to do.
type recordedCall struct {
	kind    string
	source  string
	options cupbokki.Options
}

type callRecorder struct {
	lock  sync.Mutex
	calls map[string]recordedCall
}

func (recorder *callRecorder) record(kind string, source []byte, options cupbokki.Options) {
	recorder.lock.Lock()
	recorder.calls[filepath.Base(options.Path)] = recordedCall{kind: kind, source: string(source), options: options}
	recorder.lock.Unlock()
}

// fakeToolchain succeeds with outputs made from the source text, except for sources that ask otherwise:
// "error" reports a source error, "warning" succeeds with a warning, "panic" panics,
// "silent failure" fails without a diagnostic and "no output" succeeds without bytes.
func fakeToolchain(recorder *callRecorder) toolchain {
	compile := func(kind string) func(source []byte, options cupbokki.Options) cupbokki.Result {
		return func(source []byte, options cupbokki.Options) cupbokki.Result {
			recorder.record(kind, source, options)
			text := strings.TrimSpace(string(source))
			switch text {
			case "error":
				return cupbokki.Result{Diagnostics: []cupbokki.Diagnostic{
					{Severity: cupbokki.Error, Code: "B0001", Message: "broken", Help: "fix it", File: options.Path, Line: 1, Column: 1, Length: 5}}}
			case "panic":
				panic("the fake compiler fell over")
			case "silent failure":
				return cupbokki.Result{}
			case "no output":
				return cupbokki.Result{Ok: true}
			}
			result := cupbokki.Result{Ok: true}
			if text == "warning" {
				result.Diagnostics = []cupbokki.Diagnostic{
					{Severity: cupbokki.Warning, Code: "B0900", Message: "careful", File: options.Path, Line: 1, Column: 1, Length: 7}}
			}
			if options.EmitWasm {
				result.Wasm = []byte(kind + " binary of " + text)
			}
			if options.EmitWat {
				result.Wat = []byte(kind + " text of " + text)
			}
			return result
		}
	}
	return toolchain{compileBokki: compile("bokki"), assembleWat: compile("wat")}
}

func newRecorder() *callRecorder {
	return &callRecorder{calls: map[string]recordedCall{}}
}

func TestRunHelp(test *testing.T) {
	outcome := runTool("--help")
	if outcome.exitCode != exitSuccess || outcome.standardOutput != helpText || outcome.standardError != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	withOthers := runTool("missing.bokki", "--unknown", "--help")
	if withOthers.exitCode != exitSuccess || withOthers.standardOutput != helpText || withOthers.standardError != "" {
		test.Fatalf("--help should win: %+v", withOthers)
	}
}

func TestRunVersion(test *testing.T) {
	outcome := runTool("--version")
	expected := "cupbokki " + cupbokki.Version() + "\n"
	if outcome.exitCode != exitSuccess || outcome.standardOutput != expected || outcome.standardError != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
}

// Every value the command line accepts for a numeric option is accepted by the compiler: the
// largest ones compile, so that an option out of range is always a usage error.
func TestLargestOptionValuesCompile(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "framed.bokki")
	writeFile(test, input, "u32 twice(u32 a) { return a + a; }\nexport u32 framed(u32 a) { u32[2] pair; pair[0] = twice(a); return pair[0]; }\n")
	for _, arguments := range [][]string{
		{"--stack-size", "1073741824"},
		{"--memory-pages", "65536"},
		{"--memory-limit", "65536"},
		{"--memory-pages", "65536", "--memory-limit", "65536", "--stack-size", "1073741824"},
		{"--inline-limit", "4294967295"},
	} {
		outcome := runTool(append([]string{input, "--validate"}, arguments...)...)
		if outcome.exitCode != exitSuccess || outcome.standardError != "" || outcome.standardOutput != "" {
			test.Errorf("%v: %+v", arguments, outcome)
		}
	}
	if cupbokki.LargestStackSize != 1073741824 {
		test.Errorf("the help text and the tests state 1073741824, the compiler accepts %d", uint64(cupbokki.LargestStackSize))
	}
}

func TestRunUsageErrors(test *testing.T) {
	folder := test.TempDir()
	first := filepath.Join(folder, "first.bokki")
	second := filepath.Join(folder, "second.bokki")
	module := filepath.Join(folder, "module.wat")
	writeFile(test, first, "ok")
	writeFile(test, second, "ok")
	writeFile(test, module, "ok")
	cases := []struct {
		name      string
		arguments []string
		message   string
	}{
		{"no arguments", []string{}, "cupbokki: no input file is given\n"},
		{"unknown option", []string{first, "--outptu", "x"}, "cupbokki: unknown option '--outptu'; did you mean '--output'?\n"},
		{"bad number", []string{first, "--jobs", "0"}, "cupbokki: invalid value '0' for '--jobs': must be between 1 and 1024\n"},
		{"stack size above the limit of the compiler", []string{first, "--stack-size", "1073741825"},
			"cupbokki: invalid value '1073741825' for '--stack-size': must be between 1 and 1073741824\n"},
		{"unknown format", []string{filepath.Join(folder, "input.txt")}, "cannot tell the format of"},
		{"file output with several inputs", []string{first, second, "--output", filepath.Join(folder, "out.wasm")}, "names one file but there are several inputs"},
		{"file output with both formats", []string{first, "--wat", "--wasm", "--output", filepath.Join(folder, "out.wasm")}, "names one file but both"},
		{"output over the input", []string{module, "--wat"}, "would overwrite the input"},
		{"bokki option with wat only", []string{module, "--stack-size", "4096"}, "option '--stack-size' applies to bokki script only"},
		{"same input twice", []string{first, first}, "is given more than once"},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			recorder := newRecorder()
			outcome := runToolWith(fakeToolchain(recorder), item.arguments...)
			if outcome.exitCode != exitUsageError {
				test.Fatalf("exit code %d, expected %d; standard error: %s", outcome.exitCode, exitUsageError, outcome.standardError)
			}
			if !strings.Contains(outcome.standardError, item.message) {
				test.Errorf("standard error %q does not hold %q", outcome.standardError, item.message)
			}
			if !strings.HasSuffix(outcome.standardError, "Run 'cupbokki --help' for usage.\n") {
				test.Errorf("standard error %q does not end with the hint", outcome.standardError)
			}
			if outcome.standardOutput != "" {
				test.Errorf("standard output should be empty: %q", outcome.standardOutput)
			}
			if len(recorder.calls) != 0 {
				test.Errorf("nothing should be compiled after a usage error")
			}
		})
	}
	if fileExists(filepath.Join(folder, "first.wasm")) || fileExists(filepath.Join(folder, "out.wasm")) {
		test.Errorf("a usage error must not write anything")
	}
}

func TestRunMissingInput(test *testing.T) {
	folder := test.TempDir()
	missing := filepath.Join(folder, "missing.bokki")
	outcome := runTool(missing)
	if outcome.exitCode != exitInputOutputError {
		test.Fatalf("exit code %d, expected %d", outcome.exitCode, exitInputOutputError)
	}
	if !strings.HasPrefix(outcome.standardError, "cupbokki: cannot read '"+missing+"': ") {
		test.Errorf("unexpected standard error: %q", outcome.standardError)
	}
	if strings.Count(outcome.standardError, missing) != 1 {
		test.Errorf("the path should be named once: %q", outcome.standardError)
	}
	if fileExists(filepath.Join(folder, "missing.wasm")) {
		test.Errorf("no output should be written")
	}
}

func TestRunFolderAsInput(test *testing.T) {
	folder := filepath.Join(test.TempDir(), "folder.bokki")
	if failure := os.Mkdir(folder, 0o755); failure != nil {
		test.Fatal(failure)
	}
	outcome := runTool(folder)
	if outcome.exitCode != exitInputOutputError || !strings.Contains(outcome.standardError, "cannot read") {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestRunSourceErrorWithTheRealCompilers(test *testing.T) {
	folder := test.TempDir()
	cases := []struct {
		name    string
		content string
	}{
		{"broken.bokki", "function ( { ] @@@ this is not bokki script\n"},
		{"broken.wat", "(module (func $f (this_is_not_an_instruction)\n"},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			input := filepath.Join(folder, item.name)
			writeFile(test, input, item.content)
			outcome := runTool(input, "--wat", "--wasm", "--output", filepath.Join(folder, "build")+"/")
			if outcome.exitCode != exitSourceError {
				test.Fatalf("exit code %d, expected %d; standard error: %s", outcome.exitCode, exitSourceError, outcome.standardError)
			}
			if !strings.HasPrefix(outcome.standardError, input+":") || !strings.Contains(outcome.standardError, ": error[") {
				test.Errorf("unexpected standard error: %q", outcome.standardError)
			}
			if outcome.standardOutput != "" {
				test.Errorf("standard output should be empty: %q", outcome.standardOutput)
			}
			if fileExists(filepath.Join(folder, "build")) {
				test.Errorf("an input with an error must not make the output folder")
			}
		})
	}
}

func TestRunWithTheRealAssembler(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "empty.wat")
	writeFile(test, input, "(module)\n")
	outcome := runTool(input)
	if outcome.exitCode != exitSuccess || outcome.standardError != "" || outcome.standardOutput != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	binary := readFile(test, filepath.Join(folder, "empty.wasm"))
	if !strings.HasPrefix(binary, "\x00asm") {
		test.Errorf("the output is not a WebAssembly binary: %q", binary)
	}
}

func TestRunWritesBesideTheInput(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	writeFile(test, input, "alpha")
	recorder := newRecorder()
	outcome := runToolWith(fakeToolchain(recorder), input)
	if outcome.exitCode != exitSuccess || outcome.standardOutput != "" || outcome.standardError != "" {
		test.Fatalf("success should be silent: %+v", outcome)
	}
	if actual := readFile(test, filepath.Join(folder, "kernel.wasm")); actual != "bokki binary of alpha" {
		test.Errorf("unexpected binary: %q", actual)
	}
	if fileExists(filepath.Join(folder, "kernel.wat")) {
		test.Errorf("the text was not asked for")
	}
	call := recorder.calls["kernel.bokki"]
	defaults := cupbokki.DefaultOptions()
	if call.options.Path != input || !call.options.EmitWasm || call.options.EmitWat || call.options.Names || call.options.Validate {
		test.Errorf("unexpected options: %+v", call.options)
	}
	if call.options.StackSize != defaults.StackSize || call.options.InlineLimit != defaults.InlineLimit ||
		call.options.MemoryPages != 0 || call.options.MemoryLimit != 0 || call.options.RelaxedSimd || len(call.options.Libraries) != 0 {
		test.Errorf("the defaults were not kept: %+v", call.options)
	}
	if call.options.Jobs < 1 {
		test.Errorf("Jobs should be the processor count, got %d", call.options.Jobs)
	}
	if call.options.ReadFile == nil {
		test.Fatalf("ReadFile is missing")
	}
	if content, found := call.options.ReadFile(input); !found || string(content) != "alpha" {
		test.Errorf("ReadFile does not read from disk")
	}
	if _, found := call.options.ReadFile(filepath.Join(folder, "missing.bokki")); found {
		test.Errorf("ReadFile found a missing file")
	}
}

func TestRunPassesEveryOption(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	writeFile(test, input, "alpha")
	recorder := newRecorder()
	outcome := runToolWith(fakeToolchain(recorder), "--wat", "--wasm", "--names", "--validate", "--feature", "relaxed-simd",
		"--library", "one", "--library=two", "--stack-size", "4096", "--memory-pages=2", "--memory-limit", "8",
		"--inline-limit", "0", "--jobs", "3", "--", input)
	if outcome.exitCode != exitSuccess || outcome.standardError != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	options := recorder.calls["kernel.bokki"].options
	if !options.EmitWasm || !options.EmitWat || !options.Names || !options.Validate || !options.RelaxedSimd {
		test.Errorf("a switch was lost: %+v", options)
	}
	if strings.Join(options.Libraries, ",") != "one,two" {
		test.Errorf("libraries: %v", options.Libraries)
	}
	if options.StackSize != 4096 || options.MemoryPages != 2 || options.MemoryLimit != 8 || options.InlineLimit != 0 || options.Jobs != 3 {
		test.Errorf("a number was lost: %+v", options)
	}
	if readFile(test, filepath.Join(folder, "kernel.wasm")) != "bokki binary of alpha" || readFile(test, filepath.Join(folder, "kernel.wat")) != "bokki text of alpha" {
		test.Errorf("both outputs should be written")
	}
}

func TestRunChoosesTheCompilerByFormat(test *testing.T) {
	folder := test.TempDir()
	script := filepath.Join(folder, "script.bokki")
	module := filepath.Join(folder, "module.wat")
	other := filepath.Join(folder, "input.txt")
	writeFile(test, script, "one")
	writeFile(test, module, "two")
	writeFile(test, other, "three")
	recorder := newRecorder()
	outcome := runToolWith(fakeToolchain(recorder), script, module)
	if outcome.exitCode != exitSuccess {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	if recorder.calls["script.bokki"].kind != "bokki" || recorder.calls["module.wat"].kind != "wat" {
		test.Errorf("the extension did not choose the compiler: %+v", recorder.calls)
	}
	output := filepath.Join(folder, "out.wasm")
	outcome = runToolWith(fakeToolchain(recorder), other, "--from", "wat", "--output", output)
	if outcome.exitCode != exitSuccess {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	if recorder.calls["input.txt"].kind != "wat" || readFile(test, output) != "wat binary of three" {
		test.Errorf("--from wat was not followed")
	}
	outcome = runToolWith(fakeToolchain(recorder), module, "--from=bokki", "--stack-size", "4096")
	if outcome.exitCode != exitSuccess || recorder.calls["module.wat"].kind != "bokki" {
		test.Errorf("--from bokki was not followed: %+v", outcome)
	}
}

func TestRunOutputFolder(test *testing.T) {
	folder := test.TempDir()
	first := filepath.Join(folder, "source", "first.bokki")
	second := filepath.Join(folder, "source", "second.wat")
	writeFile(test, first, "one")
	writeFile(test, second, "two")
	recorder := newRecorder()

	missingFolder := filepath.Join(folder, "build", "deep")
	outcome := runToolWith(fakeToolchain(recorder), first, second, "--wasm", "--wat", "--output", missingFolder+"/")
	if outcome.exitCode != exitSuccess || outcome.standardError != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	expected := map[string]string{
		"first.wasm":  "bokki binary of one",
		"first.wat":   "bokki text of one",
		"second.wasm": "wat binary of two",
		"second.wat":  "wat text of two",
	}
	for name, content := range expected {
		if actual := readFile(test, filepath.Join(missingFolder, name)); actual != content {
			test.Errorf("%s holds %q, expected %q", name, actual, content)
		}
	}

	existingFolder := filepath.Join(folder, "existing")
	if failure := os.Mkdir(existingFolder, 0o755); failure != nil {
		test.Fatal(failure)
	}
	outcome = runToolWith(fakeToolchain(recorder), first, second, "--output", existingFolder)
	if outcome.exitCode != exitSuccess {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	if !fileExists(filepath.Join(existingFolder, "first.wasm")) || !fileExists(filepath.Join(existingFolder, "second.wasm")) {
		test.Errorf("an existing folder should receive the outputs")
	}
	if fileExists(filepath.Join(folder, "source", "first.wasm")) {
		test.Errorf("nothing should be written beside the input")
	}
}

func TestRunOverwritesExistingOutput(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	output := filepath.Join(folder, "kernel.wasm")
	writeFile(test, input, "new")
	writeFile(test, output, "old content that is longer than the new one")
	outcome := runToolWith(fakeToolchain(newRecorder()), input)
	if outcome.exitCode != exitSuccess || readFile(test, output) != "bokki binary of new" {
		test.Fatalf("the output was not overwritten: %+v", outcome)
	}
}

func TestRunSourceErrorKeepsExistingOutput(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	output := filepath.Join(folder, "kernel.wasm")
	writeFile(test, input, "error\n")
	writeFile(test, output, "old")
	outcome := runToolWith(fakeToolchain(newRecorder()), input, "--wat", "--wasm")
	expected := input + ":1:1: error[B0001]: broken\n" +
		"    1 | error\n" +
		"      | ^^^^^\n" +
		"  help: fix it\n"
	if outcome.exitCode != exitSourceError || outcome.standardError != expected || outcome.standardOutput != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	if readFile(test, output) != "old" || fileExists(filepath.Join(folder, "kernel.wat")) {
		test.Errorf("an input with an error must not touch its outputs")
	}
}

func TestRunWarningStillSucceeds(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	writeFile(test, input, "warning")
	outcome := runToolWith(fakeToolchain(newRecorder()), input)
	expected := input + ":1:1: warning[B0900]: careful\n" +
		"    1 | warning\n" +
		"      | ^^^^^^^\n"
	if outcome.exitCode != exitSuccess || outcome.standardError != expected {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	if !fileExists(filepath.Join(folder, "kernel.wasm")) {
		test.Errorf("a warning must not stop the output")
	}
}

func TestRunInternalErrors(test *testing.T) {
	cases := []struct {
		content string
		message string
	}{
		{"panic", "internal error while compiling '%s': the fake compiler fell over\n"},
		{"silent failure", "internal error: '%s' failed without an error message\n"},
		{"no output", "internal error: '%s' succeeded without the output that was asked for\n"},
	}
	for _, item := range cases {
		test.Run(item.content, func(test *testing.T) {
			folder := test.TempDir()
			input := filepath.Join(folder, "kernel.bokki")
			writeFile(test, input, item.content)
			outcome := runToolWith(fakeToolchain(newRecorder()), input)
			expected := "cupbokki: " + strings.Replace(item.message, "%s", input, 1)
			if outcome.exitCode != exitInternalError || outcome.standardError != expected {
				test.Fatalf("unexpected outcome: %+v", outcome)
			}
			if fileExists(filepath.Join(folder, "kernel.wasm")) {
				test.Errorf("no output should be written")
			}
		})
	}
}

// Exercise recover directly. A nil writer instead relies on the OS turning a
// memory fault into a recoverable panic, which can fail on Windows.
type panicWriter struct{}

func (panicWriter) Write([]byte) (int, error) {
	panic("stdout failed")
}

func TestRunRecoversFromAPanicOutsideTheCompilers(test *testing.T) {
	var standardOutput bytes.Buffer
	exitCode := runWith(toolchain{}, []string{"--help"}, &standardOutput, nil)
	if exitCode != exitSuccess {
		test.Fatalf("exit code %d", exitCode)
	}
	var standardError bytes.Buffer
	exitCode = runWith(toolchain{}, []string{"--version"}, panicWriter{}, &standardError)
	if exitCode != exitInternalError || standardError.String() != "cupbokki: internal error: stdout failed\n" {
		test.Fatalf("exit code %d, standard error %q", exitCode, standardError.String())
	}
}

func TestRunWriteFailure(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	writeFile(test, input, "alpha")
	output := filepath.Join(folder, "no such folder", "out.wasm")
	outcome := runToolWith(fakeToolchain(newRecorder()), input, "--output", output)
	if outcome.exitCode != exitInputOutputError || !strings.HasPrefix(outcome.standardError, "cupbokki: cannot write '"+output+"': ") {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}

	blocker := filepath.Join(folder, "blocker")
	writeFile(test, blocker, "a file where a folder is wanted")
	outcome = runToolWith(fakeToolchain(newRecorder()), input, "--output", blocker+"/")
	if outcome.exitCode != exitInputOutputError || !strings.Contains(outcome.standardError, "cupbokki: cannot ") {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestRunSeveralInputsEndWithTheLargestCode(test *testing.T) {
	cases := []struct {
		name     string
		contents []string
		missing  bool
		expected int
	}{
		{"all succeed", []string{"one", "two", "three"}, false, exitSuccess},
		{"source error", []string{"one", "error", "three"}, false, exitSourceError},
		{"missing file beats source error", []string{"error", "two"}, true, exitInputOutputError},
		{"internal error beats everything", []string{"error", "panic", "three"}, true, exitInternalError},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			folder := test.TempDir()
			arguments := []string{}
			for index, content := range item.contents {
				input := filepath.Join(folder, "input"+strconv.Itoa(index)+".bokki")
				writeFile(test, input, content)
				arguments = append(arguments, input)
			}
			if item.missing {
				arguments = append(arguments, filepath.Join(folder, "missing.bokki"))
			}
			outcome := runToolWith(fakeToolchain(newRecorder()), arguments...)
			if outcome.exitCode != item.expected {
				test.Fatalf("exit code %d, expected %d; standard error: %s", outcome.exitCode, item.expected, outcome.standardError)
			}
			for index, content := range item.contents {
				output := filepath.Join(folder, "input"+strconv.Itoa(index)+".wasm")
				shouldExist := content != "error" && content != "panic"
				if fileExists(output) != shouldExist {
					test.Errorf("input %d (%s): output exists = %t, expected %t", index, content, fileExists(output), shouldExist)
				}
			}
		})
	}
}

func TestRunReportsInInputOrderForEveryJobCount(test *testing.T) {
	folder := test.TempDir()
	arguments := []string{}
	expected := ""
	inputCount := 24
	for index := 0; index < inputCount; index++ {
		input := filepath.Join(folder, "input"+strconv.Itoa(index)+".bokki")
		content := "error"
		if index%3 == 0 {
			content = "warning"
		}
		writeFile(test, input, content)
		arguments = append(arguments, input)
		if content == "error" {
			expected += input + ":1:1: error[B0001]: broken\n    1 | error\n      | ^^^^^\n  help: fix it\n"
		} else {
			expected += input + ":1:1: warning[B0900]: careful\n    1 | warning\n      | ^^^^^^^\n"
		}
	}
	for _, jobs := range []int{1, 2, 5, 64} {
		recorder := newRecorder()
		withJobs := append([]string{"--jobs", strconv.Itoa(jobs)}, arguments...)
		outcome := runToolWith(fakeToolchain(recorder), withJobs...)
		if outcome.exitCode != exitSourceError {
			test.Fatalf("jobs %d: exit code %d", jobs, outcome.exitCode)
		}
		if outcome.standardError != expected {
			test.Fatalf("jobs %d: diagnostics are not in input order:\n%s", jobs, outcome.standardError)
		}
		if len(recorder.calls) != inputCount {
			test.Fatalf("jobs %d: %d inputs were compiled, expected %d", jobs, len(recorder.calls), inputCount)
		}
		expectedJobsPerInput := jobs / inputCount
		if jobs <= inputCount {
			expectedJobsPerInput = 1
		}
		for name, call := range recorder.calls {
			if call.options.Jobs != expectedJobsPerInput {
				test.Fatalf("jobs %d: %s was given %d workers, expected %d", jobs, name, call.options.Jobs, expectedJobsPerInput)
			}
		}
	}
}

func TestRunExpandsWildcards(test *testing.T) {
	folder := test.TempDir()
	writeFile(test, filepath.Join(folder, "source", "beta.bokki"), "two")
	writeFile(test, filepath.Join(folder, "source", "alpha.bokki"), "one")
	writeFile(test, filepath.Join(folder, "source", "notes.txt"), "three")
	if failure := os.Mkdir(filepath.Join(folder, "source", "folder.bokki"), 0o755); failure != nil {
		test.Fatal(failure)
	}
	build := filepath.Join(folder, "build")
	recorder := newRecorder()
	outcome := runToolWith(fakeToolchain(recorder), filepath.Join(folder, "source", "*.bokki"), "--output", build+"/", "--jobs", "4")
	if outcome.exitCode != exitSuccess || outcome.standardError != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	if len(recorder.calls) != 2 || readFile(test, filepath.Join(build, "alpha.wasm")) != "bokki binary of one" ||
		readFile(test, filepath.Join(build, "beta.wasm")) != "bokki binary of two" {
		test.Errorf("the pattern should stand for the two files: %+v", recorder.calls)
	}

	pattern := filepath.Join(folder, "source", "*.wat")
	outcome = runToolWith(fakeToolchain(recorder), pattern)
	if outcome.exitCode != exitInputOutputError || outcome.standardError != "cupbokki: no file matches '"+pattern+"'\n" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestRunWarningsOption(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	output := filepath.Join(folder, "kernel.wasm")
	writeFile(test, input, "export i32 low(i32 x) {\n    return x & 1 == 0;\n}\n")
	shown := runTool(input, "--warnings", "on")
	if shown.exitCode != exitSuccess || !strings.Contains(shown.standardError, ":2:12: warning[B0602]: '==' binds tighter than '&': this is x & (1 == 0)") {
		test.Fatalf("--warnings on: unexpected outcome: %+v", shown)
	}
	withWarning := readFile(test, output)
	asJSON := runTool(input, "--diagnostics", "json")
	if asJSON.exitCode != exitSuccess || !strings.Contains(asJSON.standardError, `"severity":"warning","code":"B0602"`) {
		test.Fatalf("--diagnostics json: unexpected outcome: %+v", asJSON)
	}
	hidden := runTool(input, "--warnings", "off")
	if hidden.exitCode != exitSuccess || hidden.standardError != "" {
		test.Fatalf("--warnings off: unexpected outcome: %+v", hidden)
	}
	if readFile(test, output) != withWarning {
		test.Errorf("--warnings off changed the module")
	}
	if failure := os.Remove(output); failure != nil {
		test.Fatal(failure)
	}
	refused := runTool(input, "--warnings", "error")
	if refused.exitCode != exitSourceError || !strings.Contains(refused.standardError, ": error[B0602]: ") || strings.Contains(refused.standardError, "warning[") {
		test.Fatalf("--warnings error: unexpected outcome: %+v", refused)
	}
	if fileExists(output) {
		test.Errorf("--warnings error wrote a module for an input with a warning")
	}
	invalid := runTool(input, "--warnings", "loud")
	if invalid.exitCode != exitUsageError || !strings.Contains(invalid.standardError, "invalid value 'loud' for '--warnings': expected 'on', 'off' or 'error'") {
		test.Fatalf("--warnings loud: unexpected outcome: %+v", invalid)
	}
}
