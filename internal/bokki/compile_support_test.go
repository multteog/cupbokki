package bokki

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
)

// errorsAmong leaves out the warnings: the small programs of the tests declare parameters and
// variables they never use, which is no concern of what they test.
func errorsAmong(found []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	var kept []diagnostic.Diagnostic
	for _, item := range found {
		if item.Severity == diagnostic.Error {
			kept = append(kept, item)
		}
	}
	return kept
}

// compileModule compiles a program that must be free of errors, checks the module with the
// validator of this project and returns the module.
func compileModule(test testing.TB, source string, options Options) *wasm.Module {
	test.Helper()
	module, found := Compile([]byte(source), options)
	if len(errorsAmong(found)) != 0 || module == nil {
		test.Fatalf("unexpected diagnostics:\n%s\nsource:\n%s", describeDiagnostics(found), source)
	}
	if findings := wasm.Validate(module, "test.wasm", nil); len(findings) != 0 {
		test.Fatalf("the validator rejects the module:\n%s\nsource:\n%s", describeDiagnostics(findings), source)
	}
	return module
}

func compileBytes(test testing.TB, source string, options Options) []byte {
	test.Helper()
	return wasm.Encode(compileModule(test, source, options), wasm.EncodeOptions{}, nil)
}

// runProgram compiles a program, runs it in Node.js and executes the JavaScript of script
// against its exports. The script uses assert to state what it expects.
//
// The program is compiled and run four times: without inlining and with the default inline
// limit, each with and without the size optimizations. Neither may change what a program does,
// so all four have to satisfy the same script. Modules that come out the same run once.
func runProgram(test *testing.T, source string, script string) {
	test.Helper()
	if output := runProgramWith(test, source, Options{MemoryPages: testMemoryPages}, "", script); output != "" {
		test.Log(output)
	}
}

// runProgramWith runs a program with the given options, and also without the size
// optimizations. When the options leave inlining off, the program is run with the default
// inline limit too. Every run has to print the same.
func runProgramWith(test *testing.T, source string, options Options, imports string, script string) string {
	test.Helper()
	first := compileBytes(test, source, options)
	output := verify.Module(test, first, imports, script)
	alreadyRun := [][]byte{first}
	inlineLimits := []uint32{options.InlineLimit}
	if options.InlineLimit == 0 {
		inlineLimits = append(inlineLimits, defaultInlineLimit)
	}
	for _, inlineLimit := range inlineLimits {
		for _, unoptimized := range []bool{options.Unoptimized, !options.Unoptimized} {
			variant := options
			variant.InlineLimit = inlineLimit
			variant.Unoptimized = unoptimized
			encoded := compileBytes(test, source, variant)
			isNew := true
			for _, earlier := range alreadyRun {
				isNew = isNew && !bytes.Equal(earlier, encoded)
			}
			if !isNew {
				continue
			}
			alreadyRun = append(alreadyRun, encoded)
			if found := verify.Module(test, encoded, imports, script); found != output {
				test.Fatalf("with the inline limit %d and Unoptimized %v the program prints\n%s\nand with the given options\n%s", inlineLimit, unoptimized, found, output)
			}
		}
	}
	return output
}

// defaultInlineLimit is the inline limit of the command line.
const defaultInlineLimit = 64

// listing prints the instructions of a function body, separated by "; ", so that tests can
// state exactly which code is generated.
func listing(test testing.TB, code []byte) string {
	test.Helper()
	var parts []string
	for offset := 0; offset < len(code); {
		decoded, next, isWellFormed := wasm.Decode(code, offset)
		if !isWellFormed {
			test.Fatalf("malformed instruction at offset %d of % X", offset, code)
		}
		text := decoded.Instruction.Name
		switch decoded.Instruction.Immediate {
		case wasm.ImmediateLabel, wasm.ImmediateFunction, wasm.ImmediateLocal, wasm.ImmediateGlobal:
			text += " " + unsignedText(uint64(decoded.Index))
		case wasm.ImmediateMemoryAccess, wasm.ImmediateMemoryAccessLane:
			if decoded.Offset != 0 {
				text += " offset=" + unsignedText(uint64(decoded.Offset))
			}
		case wasm.ImmediateI32:
			text += " " + strconv.FormatInt(int64(decoded.I32), 10)
		case wasm.ImmediateI64:
			text += " " + strconv.FormatInt(decoded.I64, 10)
		case wasm.ImmediateF32:
			text += " " + strconv.FormatFloat(float64(math.Float32frombits(decoded.F32Bits)), 'g', -1, 32)
		case wasm.ImmediateF64:
			text += " " + strconv.FormatFloat(math.Float64frombits(decoded.F64Bits), 'g', -1, 64)
		case wasm.ImmediateBlock:
			if decoded.Block.Kind == wasm.BlockValue {
				text += " " + decoded.Block.Value.Name()
			}
		}
		parts = append(parts, text)
		offset = next
	}
	return strings.Join(parts, "; ")
}

// functionListing compiles a program and prints the body of the function with the given name.
func functionListing(test testing.TB, source string, name string) string {
	test.Helper()
	module := compileModule(test, source, Options{})
	for index := range module.Functions {
		if module.Functions[index].Identifier == name {
			return listing(test, module.Functions[index].Code)
		}
	}
	test.Fatalf("the module has no function %q", name)
	return ""
}

// testMemoryPages gives the programs run by runProgram room above the stack for the test's own data.
const testMemoryPages = 4

// testPools gives the worker pools every determinism check runs with: none, one worker and eight.
func testPools() []*parallel.Pool {
	return []*parallel.Pool{nil, parallel.NewPool(1), parallel.NewPool(8)}
}
