package tests

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/multteog/cupbokki"
)

// The tests of this file feed the compiler and the assembler deliberately nasty inputs:
// very deep nesting, very long chains, very large numbers, very many declarations, and the
// edges of every size option. In the default run they only assert that nothing panics, nothing
// hangs and every diagnostic is well formed; they log the time and the allocated bytes of each
// input at two or three sizes, with the growth between the two largest sizes as an exponent
// (1.0 is linear, 2.0 is quadratic). Run them with -v to read the table:
//
//	go test ./tests -run 'TestLimits' -v
//
// With CUPBOKKI_STRESS=1 every input is also measured at the large sizes.

const (
	limitsStressVariable = "CUPBOKKI_STRESS"
	limitsTimeLimit      = 60 * time.Second
	limitsStressLimit    = 10 * time.Minute
)

func limitsIsStress() bool {
	return os.Getenv(limitsStressVariable) != ""
}

// limitsInput is one nasty input: build gives the source and the options for a size.
type limitsInput struct {
	name        string
	sizes       []int
	stressSizes []int
	isWat       bool
	build       func(size int) ([]byte, cupbokki.Options)
}

type limitsMeasurement struct {
	size      int
	bytes     int
	elapsed   time.Duration
	allocated uint64
	verdict   string
}

func limitsRepeat(piece string, count int) string {
	return strings.Repeat(piece, count)
}

func limitsPlain(text string) ([]byte, cupbokki.Options) {
	return []byte(text), cupbokki.DefaultOptions()
}

// limitsRun compiles or assembles one input on its own goroutine. A panic that reaches the
// caller, the internal error code and a run longer than the time limit all fail the test.
func limitsRun(test *testing.T, name string, isWat bool, source []byte, options cupbokki.Options) (cupbokki.Result, time.Duration, uint64) {
	test.Helper()
	type outcome struct {
		result    cupbokki.Result
		elapsed   time.Duration
		allocated uint64
		panicText string
	}
	finished := make(chan outcome, 1)
	go func() {
		var found outcome
		defer func() {
			if failure := recover(); failure != nil {
				found.panicText = fmt.Sprintf("%v\n%s", failure, debug.Stack())
			}
			finished <- found
		}()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		if isWat {
			found.result = cupbokki.AssembleWat(source, options)
		} else {
			found.result = cupbokki.CompileBokki(source, options)
		}
		found.elapsed = time.Since(start)
		runtime.ReadMemStats(&after)
		found.allocated = after.TotalAlloc - before.TotalAlloc
	}()
	limit := limitsTimeLimit
	if limitsIsStress() {
		limit = limitsStressLimit
	}
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case found := <-finished:
		if found.panicText != "" {
			test.Fatalf("%s: panic: %s", name, found.panicText)
		}
		limitsCheckResult(test, name, found.result)
		return found.result, found.elapsed, found.allocated
	case <-timer.C:
		test.Fatalf("%s: hang: no result after %s", name, limit)
	}
	return cupbokki.Result{}, 0, 0
}

// limitsCheckResult checks what every result must satisfy, whatever the input was.
func limitsCheckResult(test *testing.T, name string, result cupbokki.Result) {
	test.Helper()
	hasError := false
	for _, item := range result.Diagnostics {
		if item.Code == cupbokki.InternalErrorCode {
			test.Fatalf("%s: internal error: %s\n%s", name, item.Message, item.Help)
		}
		isWellFormed := item.File != "" && item.Line >= 1 && item.Column >= 1 && item.Code != "" && item.Message != "" && item.Offset >= 0 && item.Length >= 0
		if !isWellFormed {
			test.Fatalf("%s: malformed diagnostic %+v", name, item)
		}
		hasError = hasError || item.Severity == cupbokki.Error
	}
	if result.Ok == hasError {
		test.Fatalf("%s: Ok is %v, yet errors present is %v", name, result.Ok, hasError)
	}
	if result.Ok && len(result.Wasm) < 8 {
		test.Fatalf("%s: Ok without a module", name)
	}
}

// limitsVerdict says in a few words how a run ended: the size of the module, or the codes of the errors.
func limitsVerdict(result cupbokki.Result) string {
	if result.Ok {
		return "ok, " + strconv.Itoa(len(result.Wasm)) + " bytes of wasm"
	}
	counts := map[string]int{}
	first := map[string]string{}
	for _, item := range result.Diagnostics {
		if item.Severity != cupbokki.Error {
			continue
		}
		counts[item.Code]++
		if _, exists := first[item.Code]; !exists {
			first[item.Code] = item.Message
		}
	}
	codes := make([]string, 0, len(counts))
	for code := range counts {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	var text strings.Builder
	text.WriteString("rejected:")
	for _, code := range codes {
		message := first[code]
		if len(message) > 90 {
			message = message[:90] + "..."
		}
		text.WriteString(" " + code + " x" + strconv.Itoa(counts[code]) + " (" + message + ")")
	}
	return text.String()
}

// limitsMeasure runs one input at each of its sizes and logs one line per size and the growth.
func limitsMeasure(test *testing.T, input limitsInput) []limitsMeasurement {
	test.Helper()
	sizes := input.sizes
	if limitsIsStress() {
		sizes = append(append([]int(nil), sizes...), input.stressSizes...)
	}
	var measurements []limitsMeasurement
	for _, size := range sizes {
		source, options := input.build(size)
		options.Validate = true
		result, elapsed, allocated := limitsRun(test, input.name+" at "+strconv.Itoa(size), input.isWat, source, options)
		measurement := limitsMeasurement{size: size, bytes: len(source), elapsed: elapsed, allocated: allocated, verdict: limitsVerdict(result)}
		measurements = append(measurements, measurement)
		test.Logf("%-28s size %9d  source %9d B  time %10s  allocated %12d B  %s", input.name, size, len(source), elapsed.Round(10*time.Microsecond), allocated, measurement.verdict)
	}
	if len(measurements) >= 2 {
		last, previous := measurements[len(measurements)-1], measurements[len(measurements)-2]
		sizeRatio := float64(last.size) / float64(previous.size)
		canCompare := sizeRatio > 1 && previous.elapsed > 0 && previous.allocated > 0
		if canCompare {
			timeGrowth := math.Log(float64(last.elapsed)/float64(previous.elapsed)) / math.Log(sizeRatio)
			memoryGrowth := math.Log(float64(last.allocated)/float64(previous.allocated)) / math.Log(sizeRatio)
			test.Logf("%-28s growth between the two largest sizes: time ^%.2f, allocated ^%.2f", input.name, timeGrowth, memoryGrowth)
		}
	}
	return measurements
}

func limitsMeasureAll(test *testing.T, inputs []limitsInput) {
	for _, input := range inputs {
		test.Run(input.name, func(test *testing.T) {
			limitsMeasure(test, input)
		})
	}
}

func limitsBokkiNestingInputs() []limitsInput {
	deep := []int{500, 999, 1001, 100000}
	deeper := []int{1000000}
	return []limitsInput{
		{name: "parentheses", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { return " + limitsRepeat("(", size) + "1" + limitsRepeat(")", size) + "; }")
		}},
		{name: "parentheses never closed", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { return " + limitsRepeat("(", size))
		}},
		{name: "blocks", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export void run() { " + limitsRepeat("{", size) + limitsRepeat("}", size) + " }")
		}},
		{name: "blocks never closed", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export void run() " + limitsRepeat("{", size))
		}},
		{name: "unary complement", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { return " + limitsRepeat("~", size) + "value; }")
		}},
		{name: "unary minus", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export i32 run(i32 value) { return " + limitsRepeat("- ", size) + "value; }")
		}},
		{name: "unary not", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { if (" + limitsRepeat("!", size) + "(value == 1)) { return 1; } return 0; }")
		}},
		{name: "dereference", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32* value) { return " + limitsRepeat("*", size) + "value; }")
		}},
		{name: "pointer type", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("u8" + limitsRepeat("*", size) + " deep; export u32 run() { u32 seen = 0; if (deep == deep) { seen = 1; } return seen; }")
		}},
		{name: "array type dimensions", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("u8" + limitsRepeat("[1]", size) + " deep; export u32 run() { u32 seen = 0; if (deep == deep) { seen = 1; } return seen; }")
		}},
		{name: "nested if", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { " + limitsRepeat("if (value > 0) { ", size) + "value = 1;" + limitsRepeat(" }", size) + " return value; }")
		}},
		{name: "nested while", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { " + limitsRepeat("while (value > 0) { ", size) + "value -= 1;" + limitsRepeat(" }", size) + " return value; }")
		}},
		{name: "nested calls", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("u32 same(u32 value) { return value; } export u32 run() { return " + limitsRepeat("same(", size) + "1" + limitsRepeat(")", size) + "; }")
		}},
		{name: "nested index", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("u32[4] table; export u32 run() { return " + limitsRepeat("table[", size) + "0" + limitsRepeat("]", size) + "; }")
		}},
		{name: "nested initializer", sizes: deep, stressSizes: deeper, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("u32[1] table = " + limitsRepeat("{", size) + "0" + limitsRepeat("}", size) + "; export u32 run() { return table[0]; }")
		}},
		{name: "nested structures", sizes: []int{100, 400, 1600}, stressSizes: []int{6400, 100000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("struct Level0 { u32 value; }\n")
			for index := 1; index <= size; index++ {
				text.WriteString("struct Level" + strconv.Itoa(index) + " { Level" + strconv.Itoa(index-1) + " inner; }\n")
			}
			text.WriteString("Level" + strconv.Itoa(size) + " deep; export u32 run() { return size(Level" + strconv.Itoa(size) + "); }")
			return limitsPlain(text.String())
		}},
		{name: "member chain", sizes: []int{100, 400, 1600}, stressSizes: []int{6400, 100000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("struct Node { Node* next; u32 value; } Node root; export u32 run() { return root" + limitsRepeat(".next", size) + ".value; }")
		}},
	}
}

// The chains of one binary operator stop at 100,000 terms even under stress. KNOWN DEFECT: the
// parser builds a chain without recursion, so the nesting limit of 1,000 never sees it, but the
// generator walks it with recursion, about 1.7 kB of stack per term. A chain of 1,000,000
// terms ("value > 1 && value > 1 && ...", 13 MB of source) ends the whole process with
// "fatal error: stack overflow", which no recover can catch. Add that size here once a chain
// is either limited or generated without recursion. The same holds for a chain of members
// ("root.next.next...", about 0.85 kB per step) and of indices ("table[0][0][0]...", about
// 1.2 kB per step; 1,000,000 steps are 3 MB of source and end the process in two seconds).
func limitsBokkiLengthInputs() []limitsInput {
	long := []int{1000, 10000, 100000}
	longer := []int{1000000}
	return []limitsInput{
		{name: "sum of constants", sizes: []int{1000, 2000, 4000}, stressSizes: []int{10000, 20000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { return 1" + limitsRepeat(" + 1", size-1) + "; }")
		}},
		{name: "sum of variables", sizes: []int{1000, 2000, 4000}, stressSizes: []int{10000, 20000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { return value" + limitsRepeat(" + value", size-1) + "; }")
		}},
		{name: "logical and chain", sizes: []int{1000, 2000, 4000}, stressSizes: []int{10000, 100000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { if (value > 1" + limitsRepeat(" && value > 1", size-1) + ") { return 1; } return 0; }")
		}},
		{name: "logical or chain", sizes: []int{1000, 2000, 4000}, stressSizes: []int{10000, 100000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { if (value > 1" + limitsRepeat(" || value > 1", size-1) + ") { return 1; } return 0; }")
		}},
		{name: "comparison chain", sizes: []int{1000, 2000, 4000}, stressSizes: []int{10000, 100000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { if (value" + limitsRepeat(" + value == value", size-1) + ") { return 1; } return 0; }")
		}},
		{name: "else if chain", sizes: []int{100, 300, 1000, 10000}, stressSizes: []int{100000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("export u32 run(u32 value) { if (value == 0) { return 0; }")
			for index := 1; index < size; index++ {
				text.WriteString(" else if (value == " + strconv.Itoa(index) + ") { return " + strconv.Itoa(index) + "; }")
			}
			text.WriteString(" return 7; }")
			return limitsPlain(text.String())
		}},
		{name: "statements in a function", sizes: long, stressSizes: longer, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run(u32 value) { " + limitsRepeat("value += 3; ", size) + "return value; }")
		}},
		{name: "integer literal digits", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { return " + limitsRepeat("9", size) + "; }")
		}},
		{name: "integer literal zeros", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { return " + limitsRepeat("0", size) + "7; }")
		}},
		{name: "hexadecimal literal digits", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { return 0x" + limitsRepeat("F", size) + "; }")
		}},
		{name: "real literal digits", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export f64 run() { return " + limitsRepeat("9", size) + "." + limitsRepeat("9", size) + "; }")
		}},
		{name: "real literal fraction", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export f64 run() { return 0." + limitsRepeat("0", size) + "1; }")
		}},
		{name: "real literal exponent", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export f64 run() { return 1.0e" + limitsRepeat("9", size) + "; }")
		}},
		{name: "string literal", sizes: []int{10000, 100000, 1000000}, stressSizes: []int{16000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { u8[] text = \"" + limitsRepeat("a", size) + "\"; return text.length; }")
		}},
		{name: "string literal of escapes", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { u8[] text = \"" + limitsRepeat("\\n", size) + "\"; return text.length; }")
		}},
		{name: "string never closed", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export u32 run() { u8[] text = \"" + limitsRepeat("a", size))
		}},
		{name: "line comments", sizes: []int{10000, 100000, 1000000}, stressSizes: []int{10000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain(limitsRepeat("// comment\n", size/11) + "export u32 run() { return 1; }")
		}},
		{name: "one long comment", sizes: []int{10000, 100000, 1000000}, stressSizes: []int{10000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("//" + limitsRepeat("c", size) + "\nexport u32 run() { return 1; }")
		}},
		{name: "long name", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			name := limitsRepeat("n", size)
			return limitsPlain("export u32 run() { u32 " + name + " = 1; return " + name + "; }")
		}},
		{name: "invalid bytes", sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain(limitsRepeat("\xFF", size))
		}},
		{name: "stray symbols", sizes: []int{1000, 10000, 100000}, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain(limitsRepeat("@ ", size))
		}},
		{name: "errors in every statement", sizes: []int{1000, 2000, 4000}, stressSizes: []int{10000, 100000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("export void run() { " + limitsRepeat("missing = 1; ", size) + "}")
		}},
	}
}

func limitsBokkiCountInputs() []limitsInput {
	many := []int{1000, 10000, 100000}
	return []limitsInput{
		{name: "functions", sizes: many, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			for index := 0; index < size; index++ {
				text.WriteString("export u32 function" + strconv.Itoa(index) + "(u32 value) { return value + " + strconv.Itoa(index) + "; }\n")
			}
			return limitsPlain(text.String())
		}},
		{name: "functions in a call chain", sizes: many, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("u32 function0(u32 value) { return value * 3 + 1; }\n")
			for index := 1; index < size; index++ {
				text.WriteString("u32 function" + strconv.Itoa(index) + "(u32 value) { return function" + strconv.Itoa(index-1) + "(value) + function" + strconv.Itoa(index-1) + "(value + 1); }\n")
			}
			text.WriteString("export u32 run(u32 value) { return function" + strconv.Itoa(size-1) + "(value); }")
			return limitsPlain(text.String())
		}},
		{name: "functions never called", sizes: many, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			for index := 0; index < size; index++ {
				text.WriteString("u32 function" + strconv.Itoa(index) + "(u32 value) { return value + " + strconv.Itoa(index) + "; }\n")
			}
			text.WriteString("export u32 run() { return 1; }")
			return limitsPlain(text.String())
		}},
		{name: "globals", sizes: many, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			for index := 0; index < size; index++ {
				text.WriteString("u32 global" + strconv.Itoa(index) + " = " + strconv.Itoa(index) + ";\n")
			}
			text.WriteString("export u32 run() { return global0 + global" + strconv.Itoa(size-1) + "; }")
			return limitsPlain(text.String())
		}},
		{name: "globals all used", sizes: many, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			for index := 0; index < size; index++ {
				text.WriteString("u32 global" + strconv.Itoa(index) + " = " + strconv.Itoa(index) + ";\n")
			}
			text.WriteString("export u32 run() { u32 total = 0;\n")
			for index := 0; index < size; index++ {
				text.WriteString("total += global" + strconv.Itoa(index) + ";\n")
			}
			text.WriteString("return total; }")
			return limitsPlain(text.String())
		}},
		{name: "constants in a chain", sizes: many, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			for index := size - 1; index > 0; index-- {
				text.WriteString("const u32 C" + strconv.Itoa(index) + " = C" + strconv.Itoa(index-1) + " + 1;\n")
			}
			text.WriteString("const u32 C0 = 0; export u32 run() { return C" + strconv.Itoa(size-1) + "; }")
			return limitsPlain(text.String())
		}},
		{name: "locals", sizes: many, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("export u32 run(u32 value) {\n")
			for index := 0; index < size; index++ {
				text.WriteString("u32 local" + strconv.Itoa(index) + " = value + " + strconv.Itoa(index) + ";\n")
			}
			text.WriteString("return local0 + local" + strconv.Itoa(size-1) + "; }")
			return limitsPlain(text.String())
		}},
		{name: "locals whose address is taken", sizes: []int{1000, 10000, 30000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("u32 read(u32* place) { return *place; }\nexport u32 run(u32 value) { u32 total = 0;\n")
			for index := 0; index < size; index++ {
				text.WriteString("u32 local" + strconv.Itoa(index) + " = value; total += read(&local" + strconv.Itoa(index) + ");\n")
			}
			text.WriteString("return total; }")
			source, options := limitsPlain(text.String())
			options.StackSize = 1 << 20
			return source, options
		}},
		{name: "parameters", sizes: []int{100, 1000, 10000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("u32 wide(")
			for index := 0; index < size; index++ {
				if index > 0 {
					text.WriteString(", ")
				}
				text.WriteString("u32 p" + strconv.Itoa(index))
			}
			text.WriteString(") { return p0 + p" + strconv.Itoa(size-1) + "; }\nexport u32 run() { return wide(1" + limitsRepeat(", 1", size-1) + "); }")
			return limitsPlain(text.String())
		}},
		{name: "structure fields", sizes: []int{1000, 2000, 4000}, stressSizes: []int{10000, 100000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("struct Wide {\n")
			for index := 0; index < size; index++ {
				text.WriteString("u32 field" + strconv.Itoa(index) + ";\n")
			}
			text.WriteString("}\nWide wide; export u32 run() { return wide.field" + strconv.Itoa(size-1) + " + size(Wide); }")
			return limitsPlain(text.String())
		}},
		{name: "structures", sizes: many, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			for index := 0; index < size; index++ {
				text.WriteString("struct Shape" + strconv.Itoa(index) + " { u32 value; f32 other; }\n")
			}
			text.WriteString("export u32 run() { return size(Shape" + strconv.Itoa(size-1) + "); }")
			return limitsPlain(text.String())
		}},
		{name: "array initializer items", sizes: many, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("u32[" + strconv.Itoa(size) + "] table = { 1" + limitsRepeat(", 1", size-1) + " }; export u32 run(u32 index) { return table[index]; }")
		}},
		{name: "duplicate names", sizes: []int{1000, 2000, 4000}, stressSizes: []int{30000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain(limitsRepeat("u32 same;\n", size) + "export u32 run() { return same; }")
		}},
		{name: "string literals", sizes: many, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("u32 measure(u8[] text) { return text.length; }\nexport u32 run() { u32 total = 0;\n")
			for index := 0; index < size; index++ {
				text.WriteString("total += measure(\"text" + strconv.Itoa(index) + "\");\n")
			}
			text.WriteString("return total; }")
			return limitsPlain(text.String())
		}},
	}
}

// limitsImportOptions gives options whose ReadFile serves files from memory.
func limitsImportOptions(files map[string]string) cupbokki.Options {
	options := cupbokki.DefaultOptions()
	options.ReadFile = func(path string) ([]byte, bool) {
		content, found := files[path]
		return []byte(content), found
	}
	return options
}

func limitsImportInputs() []limitsInput {
	return []limitsInput{
		{name: "imports of distinct files", sizes: []int{100, 1000, 10000}, stressSizes: []int{100000}, build: func(size int) ([]byte, cupbokki.Options) {
			files := map[string]string{}
			var text strings.Builder
			for index := 0; index < size; index++ {
				name := "m" + strconv.Itoa(index)
				files[name+".bokki"] = "export u32 value() { return " + strconv.Itoa(index) + "; }"
				text.WriteString("import " + name + " \"" + name + ".bokki\";\n")
			}
			text.WriteString("export u32 run() { return m0.value() + m" + strconv.Itoa(size-1) + ".value(); }")
			return []byte(text.String()), limitsImportOptions(files)
		}},
		{name: "imports of one file", sizes: []int{100, 1000, 10000}, build: func(size int) ([]byte, cupbokki.Options) {
			files := map[string]string{"shared.bokki": "export u32 value() { return 1; }"}
			var text strings.Builder
			for index := 0; index < size; index++ {
				text.WriteString("import m" + strconv.Itoa(index) + " \"shared.bokki\";\n")
			}
			text.WriteString("export u32 run() { return m0.value() + m" + strconv.Itoa(size-1) + ".value(); }")
			return []byte(text.String()), limitsImportOptions(files)
		}},
		{name: "import chain", sizes: []int{100, 1000, 10000}, stressSizes: []int{100000}, build: func(size int) ([]byte, cupbokki.Options) {
			files := map[string]string{}
			for index := 0; index < size; index++ {
				name := "m" + strconv.Itoa(index) + ".bokki"
				if index == size-1 {
					files[name] = "export u32 value() { return 1; }"
				} else {
					files[name] = "import next \"m" + strconv.Itoa(index+1) + ".bokki\"; export u32 value() { return next.value() + 1; }"
				}
			}
			return []byte("import first \"m0.bokki\"; export u32 run() { return first.value(); }"), limitsImportOptions(files)
		}},
		{name: "import cycle", sizes: []int{2, 100, 1000, 10000}, build: func(size int) ([]byte, cupbokki.Options) {
			files := map[string]string{}
			for index := 0; index < size; index++ {
				files["m"+strconv.Itoa(index)+".bokki"] = "import next \"m" + strconv.Itoa((index+1)%size) + ".bokki\"; export u32 value() { return " + strconv.Itoa(index) + "; } export u32 around() { return next.value(); }"
			}
			return []byte("import first \"m0.bokki\"; export u32 run() { return first.value() + first.around(); }"), limitsImportOptions(files)
		}},
		{name: "import cycle of calls", sizes: []int{2, 100, 1000}, build: func(size int) ([]byte, cupbokki.Options) {
			files := map[string]string{}
			for index := 0; index < size; index++ {
				files["m"+strconv.Itoa(index)+".bokki"] = "import next \"m" + strconv.Itoa((index+1)%size) + ".bokki\"; export u32 value(u32 depth) { if (depth == 0) { return 0; } return next.value(depth - 1) + 1; }"
			}
			return []byte("import first \"m0.bokki\"; export u32 run() { return first.value(9); }"), limitsImportOptions(files)
		}},
		{name: "import of itself", sizes: []int{1}, build: func(size int) ([]byte, cupbokki.Options) {
			source := "import self \"main.bokki\"; export u32 run() { return self.other(); } export u32 other() { return 1; }"
			return []byte(source), limitsImportOptions(map[string]string{"main.bokki": source})
		}},
		{name: "cycle of constants over files", sizes: []int{1}, build: func(size int) ([]byte, cupbokki.Options) {
			files := map[string]string{"other.bokki": "import main \"main.bokki\"; export const u32 B = main.A + 1;"}
			return []byte("import other \"other.bokki\"; export const u32 A = other.B + 1; export u32 run() { return A; }"), limitsImportOptions(files)
		}},
		{name: "cycle of structures over files", sizes: []int{1}, build: func(size int) ([]byte, cupbokki.Options) {
			files := map[string]string{"other.bokki": "import main \"main.bokki\"; export struct B { main.A inner; }"}
			return []byte("import other \"other.bokki\"; export struct A { other.B inner; } A value; export u32 run() { return size(A); }"), limitsImportOptions(files)
		}},
	}
}

func TestLimitsBokkiNesting(test *testing.T) {
	limitsMeasureAll(test, limitsBokkiNestingInputs())
}

func TestLimitsBokkiLength(test *testing.T) {
	limitsMeasureAll(test, limitsBokkiLengthInputs())
}

func TestLimitsBokkiCount(test *testing.T) {
	limitsMeasureAll(test, limitsBokkiCountInputs())
}

func TestLimitsImports(test *testing.T) {
	limitsMeasureAll(test, limitsImportInputs())
}

// The sizes of arrays and structures around the edges of the 32-bit address space. Each program
// is one size; none may take long or allocate what it declares.
func TestLimitsTypeSizes(test *testing.T) {
	programs := []string{
		"u8[2147483632] big; export u32 run() { return big[0]; }",
		"u8[2147483633] big; export u32 run() { return big[0]; }",
		"u8[2147483647] big; export u32 run() { return big[0]; }",
		"u8[2147483648] big; export u32 run() { return big[0]; }",
		"u8[4294967295] big; export u32 run() { return big[0]; }",
		"u8[4294967296] big; export u32 run() { return big[0]; }",
		"u8[18446744073709551615] big; export u32 run() { return big[0]; }",
		"u8[18446744073709551616] big; export u32 run() { return big[0]; }",
		"u8[0] none; export u32 run() { return none[0]; }",
		"u32[1073741823] big; export u32 run() { return big[0]; }",
		"u32[1073741824] big; export u32 run() { return big[0]; }",
		"u64[536870912] big; export u32 run() { return big[0]; }",
		"f32x4[268435456] big; export u32 run() { return big[0]; }",
		"struct Row { u8[65536] cells; } Row[65536] big; export u32 run() { return big[0].cells[0]; }",
		"struct Row { u8[65536] cells; } Row[65535] big; export u32 run() { return big[65534].cells[65535]; }",
		"u8[16777216] big = { 1 }; export u32 run() { return big[16777215]; }",
		"u8[67108864] big = { 1 }; export u32 run() { return big[67108863]; }",
		"u8[1073741824] first; u8[1073741824] second; u8[1073741824] third; u8[1073741824] fourth; export u32 run() { return first[0] + second[0] + third[0] + fourth[0]; }",
		"u8[2147483632] first; u8[2147483632] second; export u32 run() { return first[0] + second[0]; }",
		"struct Big { u8[1073741824] a; u8[1073741824] b; u8[1073741824] c; u8[1073741824] d; } Big big; export u32 run() { return size(Big); }",
		"struct Big { u8[2147483632] a; u8[2147483632] b; } export u32 run() { return size(Big); }",
		"struct Half { u8[65536] bytes; } Half[65536] big; export u32 run() { return big[1].bytes[0]; }",
		"struct Half { u8[2147483632] bytes; } Half[2] big; export u32 run() { return big[1].bytes[0]; }",
		"export u32 run() { u8[2147483632] local; return local[0]; }",
		"export u32 run() { u8[4294967295] local; return local[0]; }",
		"export u32 run() { u8[65520] local; return local[0]; }",
		"export u32 run() { u8[65521] local; return local[0]; }",
		"export u32 run() { u8[40000] first; u8[40000] second; return first[0] + second[0]; }",
		"u8[2147483632] big; export u32 run(u32 index) { return big[index]; }",
		"u8[16] small; export u32 run() { return small[4294967295]; }",
		"u8[16] small; export u32 run() { return small[16]; }",
		"u8[16] small; export u8* run() { return &small[0] + 4294967295; }",
		"const u32 COUNT = 4294967295; u8[COUNT] big; export u32 run() { return big[0]; }",
		"const u32 COUNT = 4294967295 + 1; u8[COUNT] big; export u32 run() { return big[0]; }",
		"const u32 COUNT = 0 - 1; u8[COUNT] big; export u32 run() { return big[0]; }",
		"const i32 COUNT = -1; u8[COUNT] big; export u32 run() { return big[0]; }",
		"u8[-1] big; export u32 run() { return big[0]; }",
		"u8[1.5] big; export u32 run() { return big[0]; }",
		"u8[] text = \"\"; export u32 run() { return slice(text.address, 4294967295).length; }",
		"export void run(u8* target) { memory.fill(target, 0, 4294967295); memory.copy(target, target + 4294967295, 4294967295); }",
	}
	if limitsIsStress() {
		// Both make the compiler allocate the whole array (1 GiB and 2 GiB) for one byte of data.
		programs = append(programs,
			"u8[1073741824] big = { 1 }; export u32 run() { return big[1073741823]; }",
			"u8[2147483632] big = { 1 }; export u32 run() { return big[0]; }",
		)
	}
	for _, program := range programs {
		options := cupbokki.DefaultOptions()
		options.Validate = true
		result, elapsed, allocated := limitsRun(test, program, false, []byte(program), options)
		test.Logf("time %10s  allocated %12d B  %s\n    %s", elapsed.Round(10*time.Microsecond), allocated, limitsVerdict(result), program)
	}
}

const limitsOptionProgram = `
u32[64] table = { 1, 2, 3 };
u32 fill(u32* target, u32 value) { *target = value; return value; }
export u32 run(u32 value) { u32[8] local; u32 kept = value; fill(&kept, 2); local[value & 7] = kept; return local[0] + table[1]; }
`

// The edges of the stack size and the two memory options.
func TestLimitsOptions(test *testing.T) {
	type optionCase struct {
		name    string
		change  func(options *cupbokki.Options)
		program string
	}
	var cases []optionCase
	for _, size := range []uint32{0, 1, 15, 16, 17, 31, 32, 33, 48, 64, 65535, 65536, 65537, 1 << 20, cupbokki.LargestStackSize - 1, cupbokki.LargestStackSize, cupbokki.LargestStackSize + 1, 1 << 31, 0xFFFFFFF0, 0xFFFFFFFF} {
		cases = append(cases, optionCase{name: "StackSize " + strconv.FormatUint(uint64(size), 10), program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.StackSize = size }})
	}
	for _, pages := range []uint32{0, 1, 2, 3, 65535, 65536, 65537, 1 << 31, 0xFFFFFFFF} {
		cases = append(cases, optionCase{name: "MemoryPages " + strconv.FormatUint(uint64(pages), 10), program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.MemoryPages = pages }})
		cases = append(cases, optionCase{name: "MemoryLimit " + strconv.FormatUint(uint64(pages), 10), program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.MemoryLimit = pages }})
	}
	pairs := [][2]uint32{{2, 1}, {1, 1}, {65536, 65536}, {65536, 65535}, {65537, 65537}, {4, 0}, {0, 4}, {16385, 16384}}
	for _, pair := range pairs {
		name := "MemoryPages " + strconv.FormatUint(uint64(pair[0]), 10) + " with MemoryLimit " + strconv.FormatUint(uint64(pair[1]), 10)
		cases = append(cases, optionCase{name: name, program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.MemoryPages, options.MemoryLimit = pair[0], pair[1] }})
	}
	cases = append(cases,
		optionCase{name: "StackSize largest with MemoryPages 1", program: limitsOptionProgram, change: func(options *cupbokki.Options) {
			options.StackSize, options.MemoryPages = cupbokki.LargestStackSize, 1
		}},
		optionCase{name: "StackSize largest with MemoryLimit 1", program: limitsOptionProgram, change: func(options *cupbokki.Options) {
			options.StackSize, options.MemoryLimit = cupbokki.LargestStackSize, 1
		}},
		optionCase{name: "StackSize largest with a 3 GiB global", program: "u8[1073741824] a; u8[1073741824] b; u8[1073741824] c; export u32 run() { u32 kept = 1; u32* place = &kept; return a[0] + b[0] + c[0] + *place; }", change: func(options *cupbokki.Options) {
			options.StackSize = cupbokki.LargestStackSize
		}},
		optionCase{name: "InlineLimit 0xFFFFFFFF", program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.InlineLimit = 0xFFFFFFFF }},
		optionCase{name: "Jobs -1", program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.Jobs = -1 }},
		optionCase{name: "Jobs 100000", program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.Jobs = 100000 }},
		optionCase{name: "every output off", program: limitsOptionProgram, change: func(options *cupbokki.Options) { options.EmitWasm = false }},
		optionCase{name: "zero Options", program: limitsOptionProgram, change: func(options *cupbokki.Options) { *options = cupbokki.Options{} }},
	)
	for _, current := range cases {
		options := cupbokki.DefaultOptions()
		options.Validate = true
		current.change(&options)
		start := time.Now()
		result := limitsRunQuietly(test, current.name, false, []byte(current.program), options)
		test.Logf("%-48s time %10s  %s", current.name, time.Since(start).Round(10*time.Microsecond), limitsOptionVerdict(result, options))
	}
}

// limitsRunQuietly is limitsRun for options that turn the module output off, where Ok comes
// without bytes.
func limitsRunQuietly(test *testing.T, name string, isWat bool, source []byte, options cupbokki.Options) cupbokki.Result {
	test.Helper()
	if options.EmitWasm {
		result, _, _ := limitsRun(test, name, isWat, source, options)
		return result
	}
	options.EmitWat = true
	result, _, _ := limitsRunText(test, name, isWat, source, options)
	return result
}

// limitsRunText runs an input that asks for text only.
func limitsRunText(test *testing.T, name string, isWat bool, source []byte, options cupbokki.Options) (cupbokki.Result, time.Duration, uint64) {
	test.Helper()
	defer func() {
		if failure := recover(); failure != nil {
			test.Fatalf("%s: panic: %v\n%s", name, failure, debug.Stack())
		}
	}()
	start := time.Now()
	var result cupbokki.Result
	if isWat {
		result = cupbokki.AssembleWat(source, options)
	} else {
		result = cupbokki.CompileBokki(source, options)
	}
	for _, item := range result.Diagnostics {
		if item.Code == cupbokki.InternalErrorCode {
			test.Fatalf("%s: internal error: %s\n%s", name, item.Message, item.Help)
		}
	}
	if result.Ok && len(result.Wat) == 0 {
		test.Fatalf("%s: Ok without text", name)
	}
	return result, time.Since(start), 0
}

func limitsOptionVerdict(result cupbokki.Result, options cupbokki.Options) string {
	if !result.Ok {
		return limitsVerdict(result)
	}
	if !options.EmitWasm {
		return "ok, " + strconv.Itoa(len(result.Wat)) + " bytes of text"
	}
	return limitsVerdict(result)
}

func limitsWatInputs() []limitsInput {
	deep := []int{1000, 4999, 5001, 100000}
	long := []int{1000, 10000, 100000}
	return []limitsInput{
		{name: "wat folded expression", isWat: true, sizes: deep, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func (result i32) " + limitsRepeat("(i32.eqz ", size) + "(i32.const 1)" + limitsRepeat(")", size) + "))")
		}},
		{name: "wat folded blocks", isWat: true, sizes: deep, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func " + limitsRepeat("(block ", size) + limitsRepeat(")", size) + "))")
		}},
		{name: "wat open parentheses", isWat: true, sizes: deep, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain(limitsRepeat("(", size))
		}},
		{name: "wat close parentheses", isWat: true, sizes: []int{1000, 4000, 16000}, stressSizes: []int{100000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module" + limitsRepeat(")", size))
		}},
		{name: "wat flat blocks", isWat: true, sizes: long, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func " + limitsRepeat("block ", size) + limitsRepeat("end ", size) + "))")
		}},
		{name: "wat flat blocks printed", isWat: true, sizes: []int{500, 1000, 2000}, stressSizes: []int{8000}, build: func(size int) ([]byte, cupbokki.Options) {
			// The printer indents every nested block, so the text grows with the square of the depth.
			source, options := limitsPlain("(module (func " + limitsRepeat("block ", size) + limitsRepeat("end ", size) + "))")
			options.EmitWat = true
			return source, options
		}},
		{name: "wat flat blocks with branch", isWat: true, sizes: []int{1000, 4000, 16000}, stressSizes: []int{100000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func " + limitsRepeat("block $outer ", size) + limitsRepeat("br $outer ", 64) + limitsRepeat("end ", size) + "))")
		}},
		{name: "wat nested block comments", isWat: true, sizes: long, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain(limitsRepeat("(;", size) + limitsRepeat(";)", size) + "(module)")
		}},
		{name: "wat functions", isWat: true, sizes: long, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("(module\n")
			for index := 0; index < size; index++ {
				text.WriteString("(func $f" + strconv.Itoa(index) + " (param i32) (result i32) local.get 0 i32.const " + strconv.Itoa(index) + " i32.add)\n")
			}
			text.WriteString("(export \"last\" (func $f" + strconv.Itoa(size-1) + ")))")
			return limitsPlain(text.String())
		}},
		{name: "wat functions calling by name", isWat: true, sizes: long, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("(module\n")
			for index := 0; index < size; index++ {
				text.WriteString("(func $f" + strconv.Itoa(index) + " (result i32) call $f" + strconv.Itoa(size-1-index) + ")\n")
			}
			text.WriteString(")")
			return limitsPlain(text.String())
		}},
		{name: "wat distinct types", isWat: true, sizes: []int{1000, 4000, 16000}, stressSizes: []int{100000}, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("(module\n")
			for index := 0; index < size; index++ {
				text.WriteString("(func" + limitsRepeat(" (param i32)", index%7) + limitsRepeat(" (param i64)", index/7%7) + limitsRepeat(" (param f32)", index/49%7) + limitsRepeat(" (param f64)", index/343%7) + limitsRepeat(" (param v128)", index/2401) + ")\n")
			}
			text.WriteString(")")
			return limitsPlain(text.String())
		}},
		{name: "wat globals", isWat: true, sizes: long, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("(module\n")
			for index := 0; index < size; index++ {
				text.WriteString("(global $g" + strconv.Itoa(index) + " (mut i32) (i32.const " + strconv.Itoa(index) + "))\n")
			}
			text.WriteString("(func (result i32) global.get $g" + strconv.Itoa(size-1) + "))")
			return limitsPlain(text.String())
		}},
		{name: "wat locals", isWat: true, sizes: long, build: func(size int) ([]byte, cupbokki.Options) {
			var text strings.Builder
			text.WriteString("(module (func (result i32)\n")
			for index := 0; index < size; index++ {
				text.WriteString("(local $l" + strconv.Itoa(index) + " i32)\n")
			}
			text.WriteString("local.get $l" + strconv.Itoa(size-1) + "))")
			return limitsPlain(text.String())
		}},
		{name: "wat instructions in a body", isWat: true, sizes: []int{10000, 100000, 1000000}, stressSizes: []int{10000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func (result i32) i32.const 0 " + limitsRepeat("i32.const 1 i32.add ", size/2) + "))")
		}},
		{name: "wat values left on the stack", isWat: true, sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func " + limitsRepeat("i32.const 1 ", size) + limitsRepeat("drop ", size) + "))")
		}},
		{name: "wat data segment", isWat: true, sizes: []int{10000, 100000, 1000000}, stressSizes: []int{16000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (memory 300) (data (i32.const 0) \"" + limitsRepeat("a", size) + "\"))")
		}},
		{name: "wat data segment of escapes", isWat: true, sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (memory 300) (data (i32.const 0) \"" + limitsRepeat("\\00", size) + "\"))")
		}},
		{name: "wat data strings", isWat: true, sizes: long, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (memory 300) (data (i32.const 0) " + limitsRepeat("\"ab\" ", size) + "))")
		}},
		{name: "wat element items", isWat: true, sizes: long, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (table " + strconv.Itoa(size) + " funcref) (func $f) (elem (i32.const 0) func" + limitsRepeat(" $f", size) + "))")
		}},
		{name: "wat branch table labels", isWat: true, sizes: long, stressSizes: []int{1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func (block (br_table" + limitsRepeat(" 0", size) + " (i32.const 0)))))")
		}},
		{name: "wat integer digits", isWat: true, sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func (result i32) i32.const " + limitsRepeat("9", size) + "))")
		}},
		{name: "wat real digits", isWat: true, sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func (result f64) f64.const " + limitsRepeat("9", size) + "." + limitsRepeat("9", size) + "e-" + limitsRepeat("9", 20) + "))")
		}},
		{name: "wat hexadecimal real digits", isWat: true, sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func (result f64) f64.const 0x" + limitsRepeat("F", size) + "." + limitsRepeat("F", size) + "p-1))")
		}},
		{name: "wat long name", isWat: true, sizes: []int{10000, 100000, 1000000}, build: func(size int) ([]byte, cupbokki.Options) {
			name := "$" + limitsRepeat("n", size)
			return limitsPlain("(module (func " + name + ") (export \"e\" (func " + name + ")))")
		}},
		{name: "wat unknown instructions", isWat: true, sizes: long, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func " + limitsRepeat("i32.adx ", size) + "))")
		}},
		{name: "wat exports of one name", isWat: true, sizes: []int{1000, 10000, 30000}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (func $f) " + limitsRepeat("(export \"same\" (func $f)) ", size) + ")")
		}},
		{name: "wat memory limits", isWat: true, sizes: []int{65536, 65537}, build: func(size int) ([]byte, cupbokki.Options) {
			return limitsPlain("(module (memory " + strconv.Itoa(size) + " " + strconv.Itoa(size) + ") (table 4294967295 4294967295 funcref))")
		}},
	}
}

func TestLimitsWat(test *testing.T) {
	limitsMeasureAll(test, limitsWatInputs())
}

// TestLimitsImportPaths records which paths Options.ReadFile is asked for. ReadFile is the only
// place where a user of the library decides which files a program may read, so what it receives
// for "..", for absolute paths and for backslashes matters: the compiler joins and cleans the
// path, but it does not confine it to any folder.
func TestLimitsImportPaths(test *testing.T) {
	cases := []struct {
		entry     string
		libraries []string
		written   string
		expected  []string
	}{
		{"main.bokki", nil, "other.bokki", []string{"other.bokki"}},
		{"main.bokki", nil, "./other.bokki", []string{"other.bokki"}},
		{"main.bokki", nil, "../../x.bokki", []string{"../../x.bokki"}},
		{"source/app/main.bokki", nil, "../../x.bokki", []string{"x.bokki"}},
		{"source/app/main.bokki", nil, "../../../x.bokki", []string{"../x.bokki"}},
		{"source/main.bokki", nil, "a/../../../b.bokki", []string{"../b.bokki"}},
		{"main.bokki", nil, "/etc/passwd", []string{"/etc/passwd"}},
		{"main.bokki", nil, "/a/../../etc/x.bokki", []string{"/etc/x.bokki"}},
		{"main.bokki", nil, `C:\\Windows\\x.bokki`, []string{"C:/Windows/x.bokki"}},
		{"main.bokki", nil, "C:/Windows/../x.bokki", []string{"C:/x.bokki"}},
		{"main.bokki", nil, `..\\..\\x.bokki`, []string{"../../x.bokki"}},
		{"main.bokki", nil, `\\\\server\\share\\x.bokki`, []string{"/server/share/x.bokki"}},
		{"main.bokki", nil, "//server/share/x.bokki", []string{"/server/share/x.bokki"}},
		{"main.bokki", []string{"library", "../outside"}, "x.bokki", []string{"x.bokki", "library/x.bokki", "../outside/x.bokki"}},
		{"main.bokki", []string{"library"}, "../x.bokki", []string{"../x.bokki", "x.bokki"}},
		{`C:\project\main.bokki`, nil, "../x.bokki", []string{"C:/x.bokki"}},
		{"/project/main.bokki", nil, "../../../x.bokki", []string{"/x.bokki"}},
		{"main.bokki", nil, "x\\u{0}.bokki", nil},
		{"main.bokki", nil, "heap.bokki", []string{"heap.bokki"}},
		{"main.bokki", nil, "../heap.bokki", []string{"../heap.bokki"}},
		{"main.bokki", nil, "file:///etc/passwd", []string{"file:/etc/passwd"}},
		{"main.bokki", nil, "https://example.com/x.bokki", []string{"https:/example.com/x.bokki"}},
	}
	for _, current := range cases {
		var lock sync.Mutex
		var asked []string
		options := cupbokki.DefaultOptions()
		options.Path = current.entry
		options.Libraries = current.libraries
		options.ReadFile = func(path string) ([]byte, bool) {
			lock.Lock()
			asked = append(asked, path)
			lock.Unlock()
			return nil, false
		}
		source := "import other \"" + current.written + "\"; export u32 run() { return 1; }"
		result := cupbokki.CompileBokki([]byte(source), options)
		for _, item := range result.Diagnostics {
			if item.Code == cupbokki.InternalErrorCode {
				test.Fatalf("internal error for the import %q: %s\n%s", current.written, item.Message, item.Help)
			}
		}
		test.Logf("entry %-24q libraries %-24q import %-32s -> ReadFile%q (%s)", current.entry, current.libraries, current.written, asked, limitsVerdict(result))
		if strings.Join(asked, "\n") != strings.Join(current.expected, "\n") {
			test.Errorf("entry %q, import %s: ReadFile was asked for %q, expected %q", current.entry, current.written, asked, current.expected)
		}
	}
}
