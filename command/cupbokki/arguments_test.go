package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestParseArgumentsAccepts(test *testing.T) {
	cases := []struct {
		name      string
		arguments []string
		expected  commandLine
	}{
		{"single input", []string{"kernel.bokki"}, commandLine{inputs: []string{"kernel.bokki"}}},
		{"several inputs", []string{"a.bokki", "b.wat"}, commandLine{inputs: []string{"a.bokki", "b.wat"}}},
		{"from bokki", []string{"a.txt", "--from", "bokki"}, commandLine{inputs: []string{"a.txt"}, from: formatBokki}},
		{"from wat with equals", []string{"--from=wat", "a.txt"}, commandLine{inputs: []string{"a.txt"}, from: formatWat}},
		{"wasm", []string{"a.bokki", "--wasm"}, commandLine{inputs: []string{"a.bokki"}, emitWasm: true}},
		{"wat", []string{"a.bokki", "--wat"}, commandLine{inputs: []string{"a.bokki"}, emitWat: true}},
		{"wat and wasm", []string{"--wat", "a.bokki", "--wasm"}, commandLine{inputs: []string{"a.bokki"}, emitWasm: true, emitWat: true}},
		{"output", []string{"a.bokki", "--output", "build"}, commandLine{inputs: []string{"a.bokki"}, output: "build", hasOutput: true}},
		{"output with equals", []string{"a.bokki", "--output=build/"}, commandLine{inputs: []string{"a.bokki"}, output: "build/", hasOutput: true}},
		{"output value holding equals", []string{"a.bokki", "--output=a=b"}, commandLine{inputs: []string{"a.bokki"}, output: "a=b", hasOutput: true}},
		{"names", []string{"a.bokki", "--names"}, commandLine{inputs: []string{"a.bokki"}, names: true}},
		{"validate", []string{"a.bokki", "--validate"}, commandLine{inputs: []string{"a.bokki"}, validate: true}},
		{"feature", []string{"a.bokki", "--feature", "relaxed-simd"},
			commandLine{inputs: []string{"a.bokki"}, relaxedSimd: true, bokkiOnlyOptions: []string{"--feature"}}},
		{"feature repeated", []string{"a.bokki", "--feature", "relaxed-simd", "--feature=relaxed-simd"},
			commandLine{inputs: []string{"a.bokki"}, relaxedSimd: true, bokkiOnlyOptions: []string{"--feature"}}},
		{"library repeated keeps order", []string{"a.bokki", "--library", "one", "--library=two"},
			commandLine{inputs: []string{"a.bokki"}, libraries: []string{"one", "two"}, bokkiOnlyOptions: []string{"--library"}}},
		{"stack size", []string{"a.bokki", "--stack-size", "131072"},
			commandLine{inputs: []string{"a.bokki"}, stackSize: 131072, hasStackSize: true, bokkiOnlyOptions: []string{"--stack-size"}}},
		{"stack size largest", []string{"a.bokki", "--stack-size=1073741824"},
			commandLine{inputs: []string{"a.bokki"}, stackSize: 1073741824, hasStackSize: true, bokkiOnlyOptions: []string{"--stack-size"}}},
		{"memory pages", []string{"a.bokki", "--memory-pages", "16"},
			commandLine{inputs: []string{"a.bokki"}, memoryPages: 16, bokkiOnlyOptions: []string{"--memory-pages"}}},
		{"memory limit", []string{"a.bokki", "--memory-limit", "65536"},
			commandLine{inputs: []string{"a.bokki"}, memoryLimit: 65536, bokkiOnlyOptions: []string{"--memory-limit"}}},
		{"memory pages equal to limit", []string{"a.bokki", "--memory-pages", "4", "--memory-limit", "4"},
			commandLine{inputs: []string{"a.bokki"}, memoryPages: 4, memoryLimit: 4, bokkiOnlyOptions: []string{"--memory-pages", "--memory-limit"}}},
		{"memory pages without limit", []string{"a.bokki", "--memory-pages", "4", "--memory-limit", "0"},
			commandLine{inputs: []string{"a.bokki"}, memoryPages: 4, bokkiOnlyOptions: []string{"--memory-pages", "--memory-limit"}}},
		{"inline limit zero", []string{"a.bokki", "--inline-limit", "0"},
			commandLine{inputs: []string{"a.bokki"}, hasInlineLimit: true, bokkiOnlyOptions: []string{"--inline-limit"}}},
		{"inline limit", []string{"a.bokki", "--inline-limit=128"},
			commandLine{inputs: []string{"a.bokki"}, inlineLimit: 128, hasInlineLimit: true, bokkiOnlyOptions: []string{"--inline-limit"}}},
		{"optimize off", []string{"a.bokki", "--optimize", "0"},
			commandLine{inputs: []string{"a.bokki"}, unoptimized: true, bokkiOnlyOptions: []string{"--optimize"}}},
		{"loops", []string{"a.bokki", "--optimize=2"}, commandLine{inputs: []string{"a.bokki"}, optimizeLoops: true, bokkiOnlyOptions: []string{"--optimize"}}},
		{"optimize on", []string{"a.bokki", "--optimize=1"},
			commandLine{inputs: []string{"a.bokki"}, bokkiOnlyOptions: []string{"--optimize"}}},
		{"check", []string{"a.bokki", "--check"}, commandLine{inputs: []string{"a.bokki"}, check: true}},
		{"check with validate", []string{"--validate", "a.bokki", "--check"}, commandLine{inputs: []string{"a.bokki"}, validate: true, check: true}},
		{"diagnostics text", []string{"a.bokki", "--diagnostics", "text"}, commandLine{inputs: []string{"a.bokki"}}},
		{"diagnostics json", []string{"a.bokki", "--diagnostics", "json"}, commandLine{inputs: []string{"a.bokki"}, diagnostics: diagnosticsAsJSON}},
		{"diagnostics json with equals", []string{"--diagnostics=json", "a.bokki"}, commandLine{inputs: []string{"a.bokki"}, diagnostics: diagnosticsAsJSON}},
		{"jobs", []string{"a.bokki", "--jobs", "4"}, commandLine{inputs: []string{"a.bokki"}, jobs: 4}},
		{"jobs largest", []string{"a.bokki", "--jobs=1024"}, commandLine{inputs: []string{"a.bokki"}, jobs: 1024}},
		{"inputs after double dash", []string{"--wat", "--", "--odd.bokki", "-x.wat", "--"},
			commandLine{inputs: []string{"--odd.bokki", "-x.wat", "--"}, emitWat: true}},
		{"help", []string{"--help"}, commandLine{action: actionShowHelp}},
		{"help wins over everything", []string{"a.bokki", "--unknown", "--version", "--help"}, commandLine{action: actionShowHelp}},
		{"version", []string{"--version"}, commandLine{action: actionShowVersion}},
		{"version wins over errors", []string{"--jobs", "x", "--version"}, commandLine{action: actionShowVersion}},
		{"help after double dash is an input", []string{"--", "--help"}, commandLine{inputs: []string{"--help"}}},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			actual, failure := parseArguments(item.arguments)
			if failure != nil {
				test.Fatalf("unexpected error: %v", failure)
			}
			if fmt.Sprintf("%+v", actual) != fmt.Sprintf("%+v", item.expected) {
				test.Fatalf("\nactual   %+v\nexpected %+v", actual, item.expected)
			}
		})
	}
}

func TestParseArgumentsRejects(test *testing.T) {
	cases := []struct {
		name      string
		arguments []string
		message   string
	}{
		{"no arguments", []string{}, "no input file is given"},
		{"options only", []string{"--wat"}, "no input file is given"},
		{"empty input", []string{""}, "an input path is empty"},
		{"unknown option", []string{"a.bokki", "--frobnicate"}, "unknown option '--frobnicate'"},
		{"unknown option with suggestion", []string{"a.bokki", "--outptu", "x"}, "unknown option '--outptu'; did you mean '--output'?"},
		{"unknown option with equals", []string{"a.bokki", "--job=4"}, "unknown option '--job'; did you mean '--jobs'?"},
		{"stack size typo", []string{"a.bokki", "--stacksize", "1"}, "unknown option '--stacksize'; did you mean '--stack-size'?"},
		{"short option", []string{"a.bokki", "-o", "x"}, "unknown option '-o': options are whole words that start with '--'"},
		{"single dash word", []string{"a.bokki", "-wat"},
			"unknown option '-wat': options are whole words that start with '--'; did you mean '--wat'?"},
		{"lone dash", []string{"-"}, "unknown option '-': options are whole words that start with '--'"},
		{"duplicate from", []string{"a.bokki", "--from", "wat", "--from", "wat"}, "option '--from' is given more than once"},
		{"duplicate wasm", []string{"a.bokki", "--wasm", "--wasm"}, "option '--wasm' is given more than once"},
		{"duplicate wat", []string{"a.bokki", "--wat", "--wat"}, "option '--wat' is given more than once"},
		{"duplicate output", []string{"a.bokki", "--output", "x", "--output=y"}, "option '--output' is given more than once"},
		{"duplicate names", []string{"a.bokki", "--names", "--names"}, "option '--names' is given more than once"},
		{"duplicate validate", []string{"a.bokki", "--validate", "--validate"}, "option '--validate' is given more than once"},
		{"duplicate stack size", []string{"a.bokki", "--stack-size", "1", "--stack-size", "2"}, "option '--stack-size' is given more than once"},
		{"duplicate memory pages", []string{"a.bokki", "--memory-pages", "1", "--memory-pages", "2"}, "option '--memory-pages' is given more than once"},
		{"duplicate memory limit", []string{"a.bokki", "--memory-limit", "1", "--memory-limit", "2"}, "option '--memory-limit' is given more than once"},
		{"duplicate inline limit", []string{"a.bokki", "--inline-limit", "1", "--inline-limit", "2"}, "option '--inline-limit' is given more than once"},
		{"duplicate jobs", []string{"a.bokki", "--jobs", "1", "--jobs", "2"}, "option '--jobs' is given more than once"},
		{"duplicate optimize", []string{"a.bokki", "--optimize", "1", "--optimize", "0"}, "option '--optimize' is given more than once"},
		{"duplicate check", []string{"a.bokki", "--check", "--check"}, "option '--check' is given more than once"},
		{"duplicate diagnostics", []string{"a.bokki", "--diagnostics", "json", "--diagnostics", "text"}, "option '--diagnostics' is given more than once"},
		{"bad optimize", []string{"a.bokki", "--optimize", "3"}, "invalid value '3' for '--optimize': expected '0', '1' or '2'"},
		{"optimize word", []string{"a.bokki", "--optimize", "size"}, "invalid value 'size' for '--optimize': expected '0', '1' or '2'"},
		{"missing value optimize", []string{"a.bokki", "--optimize"}, "option '--optimize' needs a value"},
		{"bad diagnostics", []string{"a.bokki", "--diagnostics", "xml"}, "invalid value 'xml' for '--diagnostics': expected 'text' or 'json'"},
		{"missing value diagnostics", []string{"a.bokki", "--diagnostics"}, "option '--diagnostics' needs a value"},
		{"check with value", []string{"a.bokki", "--check=yes"}, "option '--check' does not take a value"},
		{"check with output", []string{"a.bokki", "--output", "x", "--check"}, "option '--output' cannot be used with '--check', which writes no file"},
		{"check with wasm", []string{"a.bokki", "--check", "--wasm"}, "option '--wasm' cannot be used with '--check', which writes no file"},
		{"check with wat", []string{"a.bokki", "--check", "--wat"}, "option '--wat' cannot be used with '--check', which writes no file"},
		{"check with names", []string{"a.bokki", "--names", "--check"}, "option '--names' cannot be used with '--check', which writes no file"},
		{"missing value at end", []string{"a.bokki", "--output"}, "option '--output' needs a value"},
		{"missing value before option", []string{"a.bokki", "--output", "--wat"}, "option '--output' needs a value"},
		{"empty value with equals", []string{"a.bokki", "--output="}, "option '--output' needs a value"},
		{"empty value as argument", []string{"a.bokki", "--library", ""}, "option '--library' needs a value"},
		{"missing value from", []string{"a.bokki", "--from"}, "option '--from' needs a value"},
		{"missing value feature", []string{"a.bokki", "--feature"}, "option '--feature' needs a value"},
		{"missing value jobs", []string{"a.bokki", "--jobs"}, "option '--jobs' needs a value"},
		{"switch with value", []string{"a.bokki", "--wat=yes"}, "option '--wat' does not take a value"},
		{"help with value", []string{"a.bokki", "--help=yes"}, "option '--help' does not take a value"},
		{"bad from", []string{"a.bokki", "--from", "wasm"}, "invalid value 'wasm' for '--from': expected 'bokki' or 'wat'"},
		{"bad feature", []string{"a.bokki", "--feature", "threads"}, "unknown feature 'threads' for '--feature': the only feature is 'relaxed-simd'"},
		{"jobs not a number", []string{"a.bokki", "--jobs", "many"}, "invalid value 'many' for '--jobs': expected a whole number"},
		{"jobs negative", []string{"a.bokki", "--jobs", "-1"}, "invalid value '-1' for '--jobs': expected a whole number"},
		{"jobs signed", []string{"a.bokki", "--jobs", "+2"}, "invalid value '+2' for '--jobs': expected a whole number"},
		{"jobs hexadecimal", []string{"a.bokki", "--jobs", "0x4"}, "invalid value '0x4' for '--jobs': expected a whole number"},
		{"jobs fraction", []string{"a.bokki", "--jobs", "1.5"}, "invalid value '1.5' for '--jobs': expected a whole number"},
		{"jobs zero", []string{"a.bokki", "--jobs", "0"}, "invalid value '0' for '--jobs': must be between 1 and 1024"},
		{"jobs too large", []string{"a.bokki", "--jobs", "1025"}, "invalid value '1025' for '--jobs': must be between 1 and 1024"},
		{"stack size zero", []string{"a.bokki", "--stack-size", "0"}, "invalid value '0' for '--stack-size': must be between 1 and 1073741824"},
		{"stack size too large", []string{"a.bokki", "--stack-size", "1073741825"},
			"invalid value '1073741825' for '--stack-size': must be between 1 and 1073741824"},
		{"stack size above 32 bits", []string{"a.bokki", "--stack-size", "4294967296"},
			"invalid value '4294967296' for '--stack-size': must be between 1 and 1073741824"},
		{"stack size overflowing", []string{"a.bokki", "--stack-size", "99999999999999999999999"},
			"invalid value '99999999999999999999999' for '--stack-size': must be between 1 and 1073741824"},
		{"stack size not a number", []string{"a.bokki", "--stack-size", "64k"}, "invalid value '64k' for '--stack-size': expected a whole number"},
		{"memory pages too large", []string{"a.bokki", "--memory-pages", "65537"},
			"invalid value '65537' for '--memory-pages': must be between 0 and 65536"},
		{"memory limit too large", []string{"a.bokki", "--memory-limit", "65537"},
			"invalid value '65537' for '--memory-limit': must be between 0 and 65536"},
		{"memory limit not a number", []string{"a.bokki", "--memory-limit", "big"}, "invalid value 'big' for '--memory-limit': expected a whole number"},
		{"memory limit below pages", []string{"a.bokki", "--memory-pages", "8", "--memory-limit", "4"},
			"'--memory-limit 4' is smaller than '--memory-pages 8'"},
		{"inline limit too large", []string{"a.bokki", "--inline-limit", "4294967296"},
			"invalid value '4294967296' for '--inline-limit': must be between 0 and 4294967295"},
		{"inline limit not a number", []string{"a.bokki", "--inline-limit", "none"}, "invalid value 'none' for '--inline-limit': expected a whole number"},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			_, failure := parseArguments(item.arguments)
			if failure == nil {
				test.Fatalf("expected the error %q", item.message)
			}
			var usage usageError
			if !errors.As(failure, &usage) {
				test.Fatalf("expected a usage error, got %T", failure)
			}
			if failure.Error() != item.message {
				test.Fatalf("\nactual   %s\nexpected %s", failure.Error(), item.message)
			}
		})
	}
}

func TestEveryOptionIsInTheHelpText(test *testing.T) {
	for _, definition := range optionDefinitions() {
		if !strings.Contains(helpText, "\n  "+definition.name+" ") {
			test.Errorf("the help text does not describe %s", definition.name)
		}
	}
}

func TestHelpTextFitsEightyColumns(test *testing.T) {
	for number, line := range strings.Split(helpText, "\n") {
		if len(line) > 80 {
			test.Errorf("line %d is %d columns wide: %s", number+1, len(line), line)
		}
		if strings.TrimRight(line, " \t") != line {
			test.Errorf("line %d ends with white space", number+1)
		}
	}
}

func TestRequestedDiagnosticFormat(test *testing.T) {
	cases := []struct {
		name      string
		arguments []string
		expected  diagnosticFormat
	}{
		{"nothing", []string{"a.bokki"}, diagnosticsAsText},
		{"text", []string{"a.bokki", "--diagnostics", "text"}, diagnosticsAsText},
		{"json", []string{"a.bokki", "--diagnostics", "json"}, diagnosticsAsJSON},
		{"json with equals", []string{"--diagnostics=json", "a.bokki"}, diagnosticsAsJSON},
		{"json among mistakes", []string{"--frobnicate", "--jobs", "x", "--diagnostics", "json"}, diagnosticsAsJSON},
		{"unknown value", []string{"--diagnostics", "xml"}, diagnosticsAsText},
		{"value missing", []string{"a.bokki", "--diagnostics"}, diagnosticsAsText},
		{"the first one counts", []string{"--diagnostics=text", "--diagnostics=json"}, diagnosticsAsText},
		{"after double dash it is an input", []string{"--", "--diagnostics=json"}, diagnosticsAsText},
	}
	for _, item := range cases {
		if actual := requestedDiagnosticFormat(item.arguments); actual != item.expected {
			test.Errorf("%s: got %d, expected %d", item.name, actual, item.expected)
		}
	}
}
