package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestFormatOfInput(test *testing.T) {
	cases := []struct {
		path     string
		from     inputFormat
		expected inputFormat
		known    bool
	}{
		{"kernel.bokki", formatFromExtension, formatBokki, true},
		{"module.wat", formatFromExtension, formatWat, true},
		{"folder/KERNEL.BOKKI", formatFromExtension, formatBokki, true},
		{"Module.Wat", formatFromExtension, formatWat, true},
		{"input.txt", formatFromExtension, formatFromExtension, false},
		{"bokki", formatFromExtension, formatFromExtension, false},
		{"kernel.bokki.old", formatFromExtension, formatFromExtension, false},
		{"input.txt", formatWat, formatWat, true},
		{"input.txt", formatBokki, formatBokki, true},
		{"module.wat", formatBokki, formatBokki, true},
		{"kernel.bokki", formatWat, formatWat, true},
	}
	for _, item := range cases {
		actual, known := formatOfInput(item.path, item.from)
		if actual != item.expected || known != item.known {
			test.Errorf("formatOfInput(%q, %d) = %d, %t; expected %d, %t", item.path, item.from, actual, known, item.expected, item.known)
		}
	}
}

func TestOutputFileName(test *testing.T) {
	cases := []struct {
		input     string
		extension string
		expected  string
	}{
		{"kernel.bokki", ".wasm", "kernel.wasm"},
		{"kernel.bokki", ".wat", "kernel.wat"},
		{"source/deep/kernel.bokki", ".wasm", "kernel.wasm"},
		{"input.txt", ".wasm", "input.wasm"},
		{"archive.tar.wat", ".wasm", "archive.tar.wasm"},
		{"plain", ".wasm", "plain.wasm"},
		{".bokki", ".wasm", ".bokki.wasm"},
	}
	for _, item := range cases {
		if actual := outputFileName(item.input, item.extension); actual != item.expected {
			test.Errorf("outputFileName(%q, %q) = %q, expected %q", item.input, item.extension, actual, item.expected)
		}
	}
}

func TestDecidePlacement(test *testing.T) {
	cases := []struct {
		name           string
		command        commandLine
		existingFolder bool
		expected       outputPlacement
	}{
		{"no output", commandLine{}, false, placeBesideInput},
		{"file", commandLine{output: "out.wasm", hasOutput: true}, false, placeAsFile},
		{"slash", commandLine{output: "build/", hasOutput: true}, false, placeInFolder},
		{"backslash", commandLine{output: "build\\", hasOutput: true}, false, placeInFolder},
		{"existing folder", commandLine{output: "build", hasOutput: true}, true, placeInFolder},
		{"missing folder without separator", commandLine{output: "build", hasOutput: true}, false, placeAsFile},
	}
	for _, item := range cases {
		if actual := decidePlacement(item.command, item.existingFolder); actual != item.expected {
			test.Errorf("%s: placement %d, expected %d", item.name, actual, item.expected)
		}
	}
}

type expectedOutputs struct {
	wasmPath string
	watPath  string
}

func TestPlanOutputsAccepts(test *testing.T) {
	cases := []struct {
		name           string
		command        commandLine
		existingFolder bool
		folder         string
		expected       []expectedOutputs
	}{
		{"beside input, binary by default", commandLine{inputs: []string{"kernel.bokki"}}, false, "",
			[]expectedOutputs{{"kernel.wasm", ""}}},
		{"beside input in a folder", commandLine{inputs: []string{"source/kernel.bokki"}}, false, "",
			[]expectedOutputs{{"source/kernel.wasm", ""}}},
		{"text only", commandLine{inputs: []string{"kernel.bokki"}, emitWat: true}, false, "",
			[]expectedOutputs{{"", "kernel.wat"}}},
		{"binary only", commandLine{inputs: []string{"kernel.bokki"}, emitWasm: true}, false, "",
			[]expectedOutputs{{"kernel.wasm", ""}}},
		{"both", commandLine{inputs: []string{"kernel.bokki"}, emitWasm: true, emitWat: true}, false, "",
			[]expectedOutputs{{"kernel.wasm", "kernel.wat"}}},
		{"wat to binary", commandLine{inputs: []string{"module.wat"}}, false, "",
			[]expectedOutputs{{"module.wasm", ""}}},
		{"from wat to a named file", commandLine{inputs: []string{"input.txt"}, from: formatWat, output: "out.wasm", hasOutput: true}, false, "",
			[]expectedOutputs{{"out.wasm", ""}}},
		{"named text file", commandLine{inputs: []string{"kernel.bokki"}, emitWat: true, output: "listing.txt", hasOutput: true}, false, "",
			[]expectedOutputs{{"", "listing.txt"}}},
		{"several inputs beside", commandLine{inputs: []string{"a/one.bokki", "b/two.wat"}}, false, "",
			[]expectedOutputs{{"a/one.wasm", ""}, {"b/two.wasm", ""}}},
		{"several inputs into a new folder", commandLine{inputs: []string{"source/one.bokki", "source/two.bokki"}, output: "build/", hasOutput: true}, false, "build/",
			[]expectedOutputs{{"build/one.wasm", ""}, {"build/two.wasm", ""}}},
		{"both formats into an existing folder", commandLine{inputs: []string{"one.bokki"}, emitWasm: true, emitWat: true, output: "build", hasOutput: true}, true, "build",
			[]expectedOutputs{{"build/one.wasm", "build/one.wat"}}},
		{"backslash folder", commandLine{inputs: []string{"one.bokki"}, output: "build\\", hasOutput: true}, false, "build\\",
			[]expectedOutputs{{filepath.Join("build\\", "one.wasm"), ""}}},
		{"wat to text into another folder", commandLine{inputs: []string{"module.wat"}, emitWat: true, output: "build/", hasOutput: true}, false, "build/",
			[]expectedOutputs{{"", "build/module.wat"}}},
		{"bokki options with mixed inputs", commandLine{inputs: []string{"a.wat", "b.bokki"}, bokkiOnlyOptions: []string{"--stack-size"}}, false, "",
			[]expectedOutputs{{"a.wasm", ""}, {"b.wasm", ""}}},
		{"bokki options with wat read as bokki", commandLine{inputs: []string{"a.wat"}, from: formatBokki, bokkiOnlyOptions: []string{"--library"}}, false, "",
			[]expectedOutputs{{"a.wasm", ""}}},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			plan, failure := planOutputs(item.command, item.existingFolder)
			if failure != nil {
				test.Fatalf("unexpected error: %v", failure)
			}
			if plan.folder != item.folder {
				test.Errorf("folder %q, expected %q", plan.folder, item.folder)
			}
			if len(plan.inputs) != len(item.expected) {
				test.Fatalf("%d planned inputs, expected %d", len(plan.inputs), len(item.expected))
			}
			for index, expected := range item.expected {
				planned := plan.inputs[index]
				if planned.path != item.command.inputs[index] {
					test.Errorf("input %d is %q, expected %q", index, planned.path, item.command.inputs[index])
				}
				if planned.wasmPath != filepath.FromSlash(expected.wasmPath) {
					test.Errorf("input %d writes the binary to %q, expected %q", index, planned.wasmPath, filepath.FromSlash(expected.wasmPath))
				}
				if planned.watPath != filepath.FromSlash(expected.watPath) {
					test.Errorf("input %d writes the text to %q, expected %q", index, planned.watPath, filepath.FromSlash(expected.watPath))
				}
			}
		})
	}
}

func TestPlanOutputsRejects(test *testing.T) {
	cases := []struct {
		name           string
		command        commandLine
		existingFolder bool
		message        string
	}{
		{"unknown extension", commandLine{inputs: []string{"input.txt"}}, false,
			"cannot tell the format of 'input.txt': use the extension '.bokki' or '.wat', or give '--from'"},
		{"file output with several inputs", commandLine{inputs: []string{"a.bokki", "b.bokki"}, output: "out.wasm", hasOutput: true}, false,
			"'--output out.wasm' names one file but there are several inputs; end the path with '/' to name a folder"},
		{"file output with both formats", commandLine{inputs: []string{"a.bokki"}, emitWasm: true, emitWat: true, output: "out.wasm", hasOutput: true}, false,
			"'--output out.wasm' names one file but both '--wasm' and '--wat' are given; end the path with '/' to name a folder"},
		{"text output over its input", commandLine{inputs: []string{"module.wat"}, emitWat: true}, false,
			"the output 'module.wat' would overwrite the input 'module.wat'"},
		{"named output over its input", commandLine{inputs: []string{"kernel.bokki"}, output: "./kernel.bokki", hasOutput: true}, false,
			"the output './kernel.bokki' would overwrite the input 'kernel.bokki'"},
		{"output over another input", commandLine{inputs: []string{"a.bokki", "a.wat"}, emitWat: true}, false,
			"the output 'a.wat' would overwrite the input 'a.wat'"},
		{"two inputs with one name beside", commandLine{inputs: []string{"a.bokki", "a.wat"}}, false,
			"the inputs 'a.bokki' and 'a.wat' would both write 'a.wasm'"},
		{"two inputs with one name into a folder", commandLine{inputs: []string{"one/a.bokki", "two/a.bokki"}, output: "build/", hasOutput: true}, false,
			"the inputs 'one/a.bokki' and 'two/a.bokki' would both write '" + filepath.FromSlash("build/a.wasm") + "'"},
		{"same input twice", commandLine{inputs: []string{"a.bokki", "a.bokki"}}, false,
			"the input 'a.bokki' is given more than once"},
		{"bokki option with wat only", commandLine{inputs: []string{"a.wat", "b.wat"}, bokkiOnlyOptions: []string{"--stack-size", "--library"}}, false,
			"option '--stack-size' applies to bokki script only, and every input is WAT"},
		{"bokki option with from wat", commandLine{inputs: []string{"a.bokki"}, from: formatWat, bokkiOnlyOptions: []string{"--feature"}}, false,
			"option '--feature' applies to bokki script only, and every input is WAT"},
	}
	for _, item := range cases {
		test.Run(item.name, func(test *testing.T) {
			_, failure := planOutputs(item.command, item.existingFolder)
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

func TestPathIdentityJoinsSpellings(test *testing.T) {
	first := pathIdentity("folder/../kernel.wasm")
	second := pathIdentity("./kernel.wasm")
	if first != second {
		test.Errorf("%q and %q should be the same file", first, second)
	}
	if pathIdentity("kernel.wasm") == pathIdentity("other.wasm") {
		test.Errorf("different files have the same identity")
	}
}
