package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCheckWritesNothing(test *testing.T) {
	folder := test.TempDir()
	good := filepath.Join(folder, "good.bokki")
	module := filepath.Join(folder, "module.wat")
	writeFile(test, good, "alpha")
	writeFile(test, module, "beta")
	recorder := newRecorder()
	outcome := runToolWith(fakeToolchain(recorder), good, module, "--check")
	if outcome.exitCode != exitSuccess || outcome.standardError != "" || outcome.standardOutput != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	for _, name := range []string{"good.bokki", "module.wat"} {
		options := recorder.calls[name].options
		if options.EmitWasm || options.EmitWat || !options.Validate {
			test.Errorf("%s: --check should validate and ask for no output: %+v", name, options)
		}
	}
	entries, failure := os.ReadDir(folder)
	if failure != nil {
		test.Fatal(failure)
	}
	if len(entries) != 2 {
		test.Errorf("--check wrote into the folder: %v", entries)
	}
}

func TestRunCheckKeepsTheExitCodes(test *testing.T) {
	folder := test.TempDir()
	good := filepath.Join(folder, "good.bokki")
	broken := filepath.Join(folder, "broken.bokki")
	warned := filepath.Join(folder, "warned.bokki")
	missing := filepath.Join(folder, "missing.bokki")
	writeFile(test, good, "alpha")
	writeFile(test, broken, "error")
	writeFile(test, warned, "warning")
	cases := []struct {
		name      string
		arguments []string
		exitCode  int
		holds     string
	}{
		{"success", []string{good, "--check"}, exitSuccess, ""},
		{"warning", []string{warned, "--check"}, exitSuccess, "warning[B0900]: careful"},
		{"source error", []string{good, broken, "--check"}, exitSourceError, "error[B0001]: broken"},
		{"missing input", []string{broken, missing, "--check"}, exitInputOutputError, "cupbokki: cannot read '" + missing + "'"},
		{"the same input twice", []string{good, good, "--check"}, exitSuccess, ""},
		{"usage error", []string{good, "--check", "--output", folder}, exitUsageError, "option '--output' cannot be used with '--check'"},
		{"bokki option with wat only", []string{filepath.Join(folder, "module.wat"), "--check", "--optimize", "0"}, exitUsageError,
			"option '--optimize' applies to bokki script only"},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			outcome := runToolWith(fakeToolchain(newRecorder()), item.arguments...)
			if outcome.exitCode != item.exitCode {
				test.Fatalf("exit code %d, expected %d; standard error: %s", outcome.exitCode, item.exitCode, outcome.standardError)
			}
			if !strings.Contains(outcome.standardError, item.holds) || (item.holds == "" && outcome.standardError != "") {
				test.Errorf("standard error %q does not hold %q", outcome.standardError, item.holds)
			}
		})
	}
	entries, failure := os.ReadDir(folder)
	if failure != nil {
		test.Fatal(failure)
	}
	if len(entries) != 3 {
		test.Errorf("--check wrote into the folder: %v", entries)
	}
}

func TestRunCheckWithTheRealCompilers(test *testing.T) {
	folder := test.TempDir()
	script := filepath.Join(folder, "kernel.bokki")
	module := filepath.Join(folder, "module.wat")
	invalid := filepath.Join(folder, "invalid.wat")
	writeFile(test, script, "export i32 add(i32 left, i32 right) {\n    return left + right;\n}\n")
	writeFile(test, module, "(module (func (export \"one\") (result i32) i32.const 1))\n")
	writeFile(test, invalid, "(module (func (result i32) i64.const 1))\n")
	outcome := runTool(script, module, "--check")
	if outcome.exitCode != exitSuccess || outcome.standardError != "" {
		test.Fatalf("unexpected outcome: %+v", outcome)
	}
	outcome = runTool(invalid, "--check")
	if outcome.exitCode != exitSourceError || !strings.Contains(outcome.standardError, ": error[V02") {
		test.Errorf("--check should validate: %+v", outcome)
	}
	if fileExists(filepath.Join(folder, "kernel.wasm")) || fileExists(filepath.Join(folder, "module.wasm")) || fileExists(filepath.Join(folder, "invalid.wasm")) {
		test.Errorf("--check must not write anything")
	}
}

func TestRunPassesTheOptimizationLevel(test *testing.T) {
	folder := test.TempDir()
	input := filepath.Join(folder, "kernel.bokki")
	writeFile(test, input, "alpha")
	cases := []struct {
		arguments     []string
		unoptimized   bool
		optimizeLoops bool
	}{
		{[]string{input}, false, false},
		{[]string{input, "--optimize", "1"}, false, false},
		{[]string{input, "--optimize", "2"}, false, true},
		{[]string{input, "--optimize=0"}, true, false},
	}
	for _, item := range cases {
		recorder := newRecorder()
		outcome := runToolWith(fakeToolchain(recorder), item.arguments...)
		if outcome.exitCode != exitSuccess || outcome.standardError != "" {
			test.Fatalf("%v: unexpected outcome: %+v", item.arguments, outcome)
		}
		if actual := recorder.calls["kernel.bokki"].options.OptimizeLoops; actual != item.optimizeLoops {
			test.Errorf("%v: OptimizeLoops is %v", item.arguments, actual)
		}
		if actual := recorder.calls["kernel.bokki"].options.Unoptimized; actual != item.unoptimized {
			test.Errorf("%v: Unoptimized is %v", item.arguments, actual)
		}
	}
}
