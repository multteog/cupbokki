package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

// The tests in this file guard against defects that the random program tests, the fuzz
// targets and the limit tests once found and that are fixed. Each one states the correct
// behaviour.

// compileChecked compiles a program and returns the result; an internal error fails the test.
func compileChecked(test *testing.T, source string) cupbokki.Result {
	test.Helper()
	options := cupbokki.DefaultOptions()
	options.Validate = true
	result := cupbokki.CompileBokki([]byte(source), options)
	for _, item := range result.Diagnostics {
		if item.Code == cupbokki.InternalErrorCode {
			test.Fatalf("internal error: %s\n%s", item.Message, item.Help)
		}
	}
	return result
}

func diagnosticCodes(result cupbokki.Result) string {
	var codes []string
	for _, item := range result.Diagnostics {
		codes = append(codes, item.Code)
	}
	return strings.Join(codes, " ")
}

// A built-in function that gives a constant is a call like any other; as a statement its
// value is dropped. Found by FuzzCompile (internal/bokki).
func TestRegressionMemoryHeapAsStatement(test *testing.T) {
	result := compileChecked(test, `export u32 run() { memory.heap(); return 7; }`)
	if !result.Ok {
		// Refusing the statement with a diagnostic of the language would be correct as well.
		if !strings.HasPrefix(diagnosticCodes(result), "B") {
			test.Fatalf("unexpected diagnostics %s", diagnosticCodes(result))
		}
		return
	}
	if output := verify.Module(test, result.Wasm, "", `console.log(exports.run());`); output != "7" {
		test.Fatalf("run gives %s, want 7", output)
	}
}

// Only a constant expression may be refused for dividing by zero (design, chapter 6: a
// constant expression is made of literals, constants, size, cast and operators). A division
// whose divisor names a variable is computed when the program runs, and traps there.
// Found by the random program tests (tests/differential).
func TestRegressionDivisionByFoldedLogicalOperator(test *testing.T) {
	result := compileChecked(test, `export i32 run(i32 value) { return 5 / (0 && value); }`)
	if !result.Ok {
		test.Fatalf("unexpected diagnostics %s", diagnosticCodes(result))
	}
	output := verify.Module(test, result.Wasm, "", `try { exports.run(3); console.log('no trap'); } catch (failure) { console.log(failure.message); }`)
	if output != "divide by zero" {
		test.Fatalf("run gives %q, want a trap 'divide by zero'", output)
	}
}

// The address of a global is not a constant of the language either.
func TestRegressionDivisionByFoldedAddressComparison(test *testing.T) {
	result := compileChecked(test, `i32 cell; export i32 run() { return 7 % (&cell != &cell); }`)
	if !result.Ok {
		test.Fatalf("unexpected diagnostics %s", diagnosticCodes(result))
	}
	output := verify.Module(test, result.Wasm, "", `try { exports.run(); console.log('no trap'); } catch (failure) { console.log(failure.message); }`)
	if output != "remainder by zero" {
		test.Fatalf("run gives %q, want a trap 'remainder by zero'", output)
	}
}

// The range of a small integer is checked for constants only; any other value is cut down
// to the low bits when it is stored (design, chapter 6).
func TestRegressionSmallIntegerRangeAfterFoldedLogicalOperator(test *testing.T) {
	result := compileChecked(test, `u8[4] cells;
export u32 run(u32 value) {
    cells[0] = cast(u32, 1 || (value != 0)) * 300;
    return cells[0];
}`)
	if !result.Ok {
		test.Fatalf("unexpected diagnostics %s", diagnosticCodes(result))
	}
	if output := verify.Module(test, result.Wasm, "", `console.log(exports.run(0));`); output != "44" {
		test.Fatalf("run gives %s, want 44", output)
	}
}

// A call of a built-in function is no constant expression (design, chapter 6; the compiler
// itself says so with B0222 when one is used in a const). Its value is therefore cut down
// when it is stored into a small integer, not checked against the range.
func TestRegressionSmallIntegerRangeAfterFoldedBuiltin(test *testing.T) {
	result := compileChecked(test, `u8[4] cells;
export u32 run() {
    cells[0] = u32.max(300, 400);
    cells[1] = u32.select(300, 400, 1);
    return cells[0] * 1000 + cells[1];
}`)
	if !result.Ok {
		test.Fatalf("unexpected diagnostics %s", diagnosticCodes(result))
	}
	if output := verify.Module(test, result.Wasm, "", `console.log(exports.run());`); output != "144044" {
		test.Fatalf("run gives %s, want 144044", output)
	}
}

// A literal without an expected type is an i32 (design, chapter 6). f32.reinterpret takes an
// i32 as well as a u32, so a negative literal is a valid argument.
func TestRegressionNegativeLiteralForReinterpret(test *testing.T) {
	result := compileChecked(test, `export f32 single() { return f32.reinterpret(-1); }
export f64 double() { return f64.reinterpret(-1); }`)
	if !result.Ok {
		test.Fatalf("unexpected diagnostics %s", diagnosticCodes(result))
	}
	output := verify.Module(test, result.Wasm, "", `console.log(Number.isNaN(exports.single()), Number.isNaN(exports.double()));`)
	if output != "true true" {
		test.Fatalf("the functions give %s, want two NaN", output)
	}
}

// buildCompiler builds the command once for the tests that must not share a process with the
// compiler, because the defect they document ends the process.
func buildCompiler(test *testing.T) string {
	test.Helper()
	goPath, lookupFailure := exec.LookPath("go")
	if lookupFailure != nil {
		test.Skip("go is not on PATH")
	}
	name := "cupbokki"
	if os.PathSeparator == '\\' {
		name += ".exe"
	}
	binary := filepath.Join(test.TempDir(), name)
	build := exec.Command(goPath, "build", "-o", binary, "github.com/multteog/cupbokki/command/cupbokki")
	if output, failure := build.CombinedOutput(); failure != nil {
		test.Fatalf("cannot build the command: %v\n%s", failure, output)
	}
	return binary
}

// The nesting limit of 1,000 levels protects the compiler against deep recursion, but a
// chain of postfix or binary operators is parsed without nesting and is generated with one
// recursion per link. A long chain must end in a diagnostic or a module, never in a crash.
// Found by the limit tests (tests/limits_test.go). Runs with CUPBOKKI_STRESS=1 only: it
// builds the command and feeds it megabytes of source.
func TestRegressionLongChainEndsTheProcess(test *testing.T) {
	if os.Getenv("CUPBOKKI_STRESS") == "" {
		test.Skip("set CUPBOKKI_STRESS=1 to run")
	}
	binary := buildCompiler(test)
	chains := map[string]string{
		"index":   "u32[4] table;\nexport u32 run() { return table" + strings.Repeat("[0]", 1500000) + "; }\n",
		"logical": "export i32 run(i32 value) { return value > 1" + strings.Repeat(" && value > 1", 1000000) + "; }\n",
	}
	for name, source := range chains {
		path := filepath.Join(test.TempDir(), name+".bokki")
		if failure := os.WriteFile(path, []byte(source), 0o600); failure != nil {
			test.Fatal(failure)
		}
		command := exec.Command(binary, path, "--check")
		output, failure := command.CombinedOutput()
		if failure == nil || command.ProcessState == nil || command.ProcessState.ExitCode() != 1 || !strings.Contains(string(output), "B0111") {
			test.Fatalf("%s chain: expected a nesting diagnostic, got %v:\n%s", name, failure, firstBytes(string(output), 2000))
		}
	}
}

func firstBytes(text string, count int) string {
	if len(text) > count {
		return text[:count]
	}
	return text
}

// growth compiles the program made for two sizes, the second four times the first, and
// returns how many times longer the larger one took. Linear work gives about 4.
func growth(test *testing.T, small int, make func(count int) string, expectedError string) float64 {
	test.Helper()
	median := func(source string) time.Duration {
		input := []byte(source)
		options := cupbokki.DefaultOptions()
		result := cupbokki.CompileBokki(input, options)
		if result.Ok != (expectedError == "") || (!result.Ok && (len(result.Diagnostics) == 0 || result.Diagnostics[0].Code != expectedError)) {
			test.Fatalf("unexpected result for %d bytes (expected error %q): %v", len(input), expectedError, result.Diagnostics)
		}
		// One compilation can be shorter than a single clock tick.
		var samples [3]time.Duration
		for attempt := range samples {
			start := time.Now()
			for count := 1; ; count++ {
				cupbokki.CompileBokki(input, options)
				if elapsed := time.Since(start); elapsed >= 50*time.Millisecond {
					samples[attempt] = elapsed / time.Duration(count)
					break
				}
			}
		}
		slices.Sort(samples[:])
		return samples[1]
	}
	first := median(make(small))
	second := median(make(4 * small))
	return float64(second) / float64(first)
}

// Compile time must grow in proportion to the input. Each case is four times larger in its
// second run. A ratio above ten flags possible repeated work. Found by the limit tests.
// Runs with CUPBOKKI_STRESS=1 only, because it measures time.
func TestRegressionSuperLinearCompileTime(test *testing.T) {
	if os.Getenv("CUPBOKKI_STRESS") == "" {
		test.Skip("set CUPBOKKI_STRESS=1 to run")
	}
	cases := []struct {
		name          string
		small         int
		expectedError string
		make          func(count int) string
	}{
		{"sum of variables", 900, "", func(count int) string {
			return "export i32 run(i32 value) { return value" + strings.Repeat(" + value", count) + "; }\n"
		}},
		{"chain of &&", 900, "", func(count int) string {
			return "export i32 run(i32 value) { return value > 1" + strings.Repeat(" && value > 1", count) + "; }\n"
		}},
		{"over-limit sum", 4000, "B0111", func(count int) string {
			return "export i32 run(i32 value) { return value" + strings.Repeat(" + value", count) + "; }\n"
		}},
		{"over-limit chain of &&", 4000, "B0111", func(count int) string {
			return "export i32 run(i32 value) { return value > 1" + strings.Repeat(" && value > 1", count) + "; }\n"
		}},
		{"fields of one structure", 8000, "", func(count int) string {
			var source strings.Builder
			source.WriteString("struct Wide {\n")
			for index := 0; index < count; index++ {
				source.WriteString("    u32 field" + decimalText(index) + ";\n")
			}
			source.WriteString("}\nWide wide;\nexport u32 run() { return wide.field0; }\n")
			return source.String()
		}},
		{"an error in every statement", 4000, "B0403", func(count int) string {
			return "export void run() {\n" + strings.Repeat("    missing = 1;\n", count) + "}\n"
		}},
		{"errors on one line", 4000, "B0403", func(count int) string {
			return "export void run() { " + strings.Repeat("missing = 1; ", count) + "}"
		}},
	}
	var slow []string
	for _, item := range cases {
		factor := growth(test, item.small, item.make, item.expectedError)
		test.Logf("%s: four times the input takes %.1f times as long", item.name, factor)
		if factor > 10 {
			slow = append(slow, item.name)
		}
	}
	if len(slow) != 0 {
		test.Errorf("compile time grows faster than the input for: %s", strings.Join(slow, ", "))
	}
}

func decimalText(value int) string {
	if value == 0 {
		return "0"
	}
	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

// The right operand of && and || is evaluated only when needed (docs/language.md, operators).
// T.select with a constant condition and a constant chosen operand gives a constant, yet the
// call in its other operand stays in the code; after a constant left operand that decides
// the result, the call must not run. Found by the random program tests (seed 4, program
// 93546).
func TestRegressionSelectDefeatsShortCircuit(test *testing.T) {
	result := compileChecked(test, `i32 calls;
i32 bump() { calls += 1; return 1; }
export i32 either() { calls = 0; i32 result = 1 || i32.select(0, bump(), 1); return calls * 10 + result; }
export i32 both() { calls = 0; i32 result = 0 && i32.select(0, bump(), 1); return calls * 10 + result; }
export i32 plain() { calls = 0; i32 result = 1 || bump(); return calls * 10 + result; }
export i32 alone() { calls = 0; i32 result = i32.select(5, bump(), 1); return calls * 10 + result; }`)
	if !result.Ok {
		test.Fatalf("unexpected diagnostics %s", diagnosticCodes(result))
	}
	output := verify.Module(test, result.Wasm, "", `console.log(exports.either(), exports.both(), exports.plain(), exports.alone());`)
	if output != "1 0 1 15" {
		test.Fatalf("the functions give %s, want 1 0 1 15", output)
	}
}
