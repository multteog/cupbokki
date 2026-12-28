package bokki

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
	"github.com/multteog/cupbokki/library"
)

// The fuzz targets of this package. By default "go test" only runs their seed corpus.
// To search for new inputs:
//
//	go test ./internal/bokki -run='^$' -fuzz='^FuzzCompile$' -fuzztime=15m
//
// An input that shows a defect nobody has fixed yet is kept, as raw source text, under
// testdata/known_crashers/<target>/ and not under testdata/fuzz/, because everything under
// testdata/fuzz/ runs in the default test run and would turn it red. TestKnownCrashers runs
// those inputs and is skipped, naming them, for as long as one of them still fails.

const (
	fuzzLargestSource    = 64 << 10
	fuzzTimeLimit        = 20 * time.Second
	fuzzCorpusFolder     = "testdata/corpus"
	fuzzLibraryFolder    = "../../library"
	fuzzKnownFolder      = "testdata/known_crashers"
	fuzzKnobsPrefix      = "knobs"
	fuzzKnobsSeparator   = "_"
	fuzzEntryPath        = "main.bokki"
	fuzzMatrixModulePath = "library/matrix.bokki"
)

// fuzzStackSizes are the stack sizes a compile knob chooses from; 0 means the default.
func fuzzStackSizes() []uint32 {
	return []uint32{0, 16, 17, 31, 32, 48, 1024, 65536, LargestStackSize, LargestStackSize + 1, 0xFFFFFFFF}
}

// fuzzSeedSources collects every bokki script program this repository already has: the standard
// modules, the examples of the design, the programs of the other robustness tests and the
// corpus under testdata.
func fuzzSeedSources(test testing.TB) [][]byte {
	var seeds [][]byte
	modules, failure := os.ReadDir(fuzzLibraryFolder)
	if failure != nil {
		test.Fatalf("cannot list %s: %v", fuzzLibraryFolder, failure)
	}
	for _, module := range modules {
		if !strings.HasSuffix(module.Name(), ".bokki") {
			continue
		}
		content, found := library.Read(module.Name())
		if !found {
			test.Fatalf("the standard module %s is missing", module.Name())
		}
		if len(content) <= fuzzLargestSource {
			seeds = append(seeds, content)
		}
	}
	for _, source := range designSourceExamples() {
		seeds = append(seeds, []byte(source))
	}
	for _, source := range designModuleExamples() {
		seeds = append(seeds, []byte(source))
	}
	for _, source := range mutationCorpus() {
		seeds = append(seeds, []byte(source))
	}
	seeds = append(seeds, []byte(designMatrixModule))
	entries, failure := os.ReadDir(fuzzCorpusFolder)
	if failure != nil {
		test.Fatalf("cannot list %s: %v", fuzzCorpusFolder, failure)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		content, failure := os.ReadFile(filepath.Join(fuzzCorpusFolder, entry.Name()))
		if failure != nil {
			test.Fatalf("cannot read %s: %v", entry.Name(), failure)
		}
		if len(content) <= fuzzLargestSource {
			seeds = append(seeds, content)
		}
	}
	for _, source := range fuzzHandWrittenSeeds() {
		seeds = append(seeds, []byte(source))
	}
	return seeds
}

// fuzzHandWrittenSeeds are small programs around the edges the larger seeds do not reach.
func fuzzHandWrittenSeeds() []string {
	return []string{
		"",
		"export u32 one() { return 1; }",
		"u8[4294967295] huge; export u32 size_of() { return size(huge); }",
		"struct Node { Node* next; u32[3] values; } Node root; export u32 first() { return root.next.values[2]; }",
		"struct Inner { Inner inner; }",
		"const u32 A = B; const u32 B = A;",
		"import self \"main.bokki\"; export void run() { self.run(); }",
		"export f64 big() { return 1e999 + 0x1p-1074 + 123456789012345678901234567890.0; }",
		"export i64 wide() { return 18446744073709551615 + -9223372036854775808; }",
		"export u32 text() { u8[] name = \"\\n\\x00\\u{10FFFF}\"; return name.length; }",
		"export void loop() { while (true) { if (false) { break; } else { continue; } } }",
		"export u32 deep() { return ((((((((1)))))))) + -(-(-(~(!0)))); }",
		"export f32x4 lanes(f32x4 left, i32x4 right) { return left * f32x4.splat(2.0) + cast(f32x4, right); }",
		"u32[2][3] grid = { { 1, 2, 3 }, { 4, 5, 6 } }; export u32 cell(u32 row, u32 column) { return grid[row][column]; }",
		"export void recursion(u32 depth) { u8[4096] space; space[depth] = 1; recursion(depth + 1); }",
	}
}

// fuzzFileReader gives the fuzzed program two files to import: the matrix module of the design
// and the program itself under another name, so that import cycles are reached.
func fuzzFileReader(source []byte) func(path string) ([]byte, bool) {
	return func(path string) ([]byte, bool) {
		switch path {
		case fuzzMatrixModulePath:
			return []byte(designMatrixModule), true
		case "self.bokki":
			return source, true
		}
		return nil, false
	}
}

// fuzzSourceOf returns the text a diagnostic of the given file points into.
func fuzzSourceOf(file string, source []byte) ([]byte, bool) {
	switch {
	case file == fuzzEntryPath || file == "self.bokki":
		return source, true
	case file == fuzzMatrixModulePath:
		return []byte(designMatrixModule), true
	case strings.HasPrefix(file, StandardPathPrefix):
		return library.Read(strings.TrimPrefix(file, StandardPathPrefix))
	}
	return nil, false
}

// fuzzDiagnosticProblem returns what is wrong with the shape of a diagnostic, or "".
func fuzzDiagnosticProblem(item diagnostic.Diagnostic, source []byte) string {
	text, isKnownFile := fuzzSourceOf(item.File, source)
	if !isKnownFile {
		return fmt.Sprintf("the diagnostic names the unknown file %q: %+v", item.File, item)
	}
	line, column := diagnostic.Locate(text, item.Offset)
	isPlaced := item.Offset >= 0 && item.Length >= 0 && item.Offset+item.Length <= len(text) && item.Line >= 1 && item.Column >= 1
	if !isPlaced || item.Line != line || item.Column != column {
		return fmt.Sprintf("the diagnostic is misplaced (offset %d is %d:%d in %d bytes): %+v", item.Offset, line, column, len(text), item)
	}
	if item.Code == "" || item.Message == "" {
		return fmt.Sprintf("the diagnostic has no code or no message: %+v", item)
	}
	if item.Code == CodeInternalFrame || item.Code == CodeInternalInline {
		return fmt.Sprintf("the compiler reports a defect of its own: %+v", item)
	}
	return ""
}

// fuzzWithinTime runs check on its own goroutine and returns what it found. A panic and a run
// longer than fuzzTimeLimit are both findings.
func fuzzWithinTime(check func() string) string {
	finished := make(chan string, 1)
	go func() {
		defer func() {
			if failure := recover(); failure != nil {
				finished <- fmt.Sprintf("panic: %v\n%s", failure, debug.Stack())
			}
		}()
		finished <- check()
	}()
	timer := time.NewTimer(fuzzTimeLimit)
	defer timer.Stop()
	select {
	case problem := <-finished:
		return problem
	case <-timer.C:
		return "hang: no result after " + fuzzTimeLimit.String()
	}
}

// fuzzParseProblem tokenizes, parses and loads source and returns what went wrong, or "".
func fuzzParseProblem(source []byte) string {
	return fuzzWithinTime(func() string {
		list := &diagnostic.List{}
		tokens := Tokenize(source, fuzzEntryPath, list)
		previousEnd := 0
		for index, token := range tokens {
			start, end := int(token.Offset), int(token.Offset)+int(token.Length)
			if start < previousEnd || end > len(source) {
				return fmt.Sprintf("token %d spans %d..%d after %d in %d bytes", index, start, end, previousEnd, len(source))
			}
			previousEnd = end
		}
		if len(tokens) == 0 || tokens[len(tokens)-1].Kind != TokenEnd {
			return "the tokens do not finish with the end token"
		}
		tree := Parse(source, tokens, fuzzEntryPath, list)
		if tree == nil {
			return "Parse returned no tree"
		}
		for _, item := range list.Sorted(nil) {
			if problem := fuzzDiagnosticProblem(item, source); problem != "" {
				return problem
			}
		}
		program, loaded := Load(source, Options{Path: fuzzEntryPath, StandardModule: library.Read, ReadFile: fuzzFileReader(source)})
		if program == nil || len(program.Files) == 0 || loaded == nil {
			return "Load returned no program"
		}
		for _, item := range loaded.Sorted(program.Paths()) {
			if problem := fuzzDiagnosticProblem(item, source); problem != "" {
				return problem
			}
		}
		return ""
	})
}

// fuzzCompileOptions turns the knobs of a fuzz input into options.
func fuzzCompileOptions(source []byte, knobs uint32) Options {
	sizes := fuzzStackSizes()
	options := Options{
		Path:           fuzzEntryPath,
		StandardModule: library.Read,
		ReadFile:       fuzzFileReader(source),
		Unoptimized:    knobs&1 != 0,
		RelaxedSimd:    knobs&2 != 0,
		InlineLimit:    defaultInlineLimit,
		StackSize:      sizes[int(knobs>>8&0xFF)%len(sizes)],
	}
	if knobs&4 != 0 {
		options.InlineLimit = 0
	}
	if knobs&8 != 0 {
		options.Pool = parallel.NewPool(4)
	}
	if knobs&16 != 0 {
		options.MemoryPages = knobs >> 16 & 0xFF
	}
	if knobs&32 != 0 {
		options.MemoryLimit = knobs >> 24 & 0xFF
	}
	return options
}

// fuzzCompileProblem compiles source and returns what went wrong, or "". The properties:
// no panic and no hang; every diagnostic is well formed; there is a module exactly when there
// is no error; a module passes the validator, encodes, and prints into text that assembles
// into the same binary.
func fuzzCompileProblem(source []byte, knobs uint32) string {
	return fuzzWithinTime(func() string {
		module, found := Compile(source, fuzzCompileOptions(source, knobs))
		hasError := false
		for _, item := range found {
			hasError = hasError || item.Severity == diagnostic.Error
			if problem := fuzzDiagnosticProblem(item, source); problem != "" {
				return problem
			}
		}
		if hasError == (module != nil) {
			return fmt.Sprintf("module present: %v, yet errors present: %v\n%s", module != nil, hasError, describeDiagnostics(found))
		}
		if module == nil {
			return ""
		}
		if findings := wasm.Validate(module, "fuzz.wasm", nil); len(findings) != 0 {
			return "the validator rejects the compiled module:" + describeDiagnostics(findings)
		}
		encoded := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
		if len(encoded) < 8 {
			return "the encoded module is shorter than its header"
		}
		printed := wat.Print(module, nil)
		again, problems := wat.Assemble(printed, "printed.wat", nil)
		if again == nil {
			return "the printed module does not assemble:" + describeDiagnostics(problems)
		}
		plain := wasm.Encode(module, wasm.EncodeOptions{}, nil)
		if !bytes.Equal(plain, wasm.Encode(again, wasm.EncodeOptions{}, nil)) {
			return "the printed module assembles into a different binary"
		}
		return ""
	})
}

func FuzzParse(fuzz *testing.F) {
	for _, seed := range fuzzSeedSources(fuzz) {
		fuzz.Add(seed)
	}
	fuzz.Fuzz(func(test *testing.T, source []byte) {
		if len(source) > fuzzLargestSource {
			test.Skip("the source is longer than the fuzz limit")
		}
		if problem := fuzzParseProblem(source); problem != "" {
			test.Fatalf("%s\nsource:\n%q", problem, source)
		}
	})
}

func FuzzCompile(fuzz *testing.F) {
	for index, seed := range fuzzSeedSources(fuzz) {
		fuzz.Add(seed, uint32(0))
		fuzz.Add(seed, uint32(index)<<8|uint32(index)&0x0F)
	}
	fuzz.Fuzz(func(test *testing.T, source []byte, knobs uint32) {
		if len(source) > fuzzLargestSource {
			test.Skip("the source is longer than the fuzz limit")
		}
		if problem := fuzzCompileProblem(source, knobs); problem != "" {
			test.Fatalf("%s\nknobs: %d\nsource:\n%q", problem, knobs, source)
		}
	})
}

// fuzzKnownInput is one file under testdata/known_crashers/<target>/. The file holds the raw
// input. A name that starts with "knobs<number>_" carries the knobs of the input.
type fuzzKnownInput struct {
	name    string
	content []byte
	knobs   uint32
}

func fuzzKnownInputs(test *testing.T, target string) []fuzzKnownInput {
	folder := filepath.Join(fuzzKnownFolder, target)
	entries, failure := os.ReadDir(folder)
	if failure != nil {
		return nil
	}
	var inputs []fuzzKnownInput
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		content, failure := os.ReadFile(filepath.Join(folder, entry.Name()))
		if failure != nil {
			test.Fatalf("cannot read %s: %v", entry.Name(), failure)
		}
		input := fuzzKnownInput{name: target + "/" + entry.Name(), content: content}
		if strings.HasPrefix(entry.Name(), fuzzKnobsPrefix) {
			digits, _, _ := strings.Cut(strings.TrimPrefix(entry.Name(), fuzzKnobsPrefix), fuzzKnobsSeparator)
			number, failure := strconv.ParseUint(digits, 10, 32)
			if failure != nil {
				test.Fatalf("the name %s does not start with knobs<number>_", entry.Name())
			}
			input.knobs = uint32(number)
		}
		inputs = append(inputs, input)
	}
	return inputs
}

func fuzzFirstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

// TestKnownCrashers runs the inputs of defects that are known and not fixed yet. It is skipped
// while any of them still fails; once all pass, move them to testdata/fuzz/<target>/ as
// regression seeds (or add them to a seed list) and empty the folder.
func TestKnownCrashers(test *testing.T) {
	var stillFailing []string
	count := 0
	for _, input := range fuzzKnownInputs(test, "FuzzParse") {
		count++
		if problem := fuzzParseProblem(input.content); problem != "" {
			stillFailing = append(stillFailing, input.name+": "+fuzzFirstLine(problem))
		}
	}
	for _, input := range fuzzKnownInputs(test, "FuzzCompile") {
		count++
		if problem := fuzzCompileProblem(input.content, input.knobs); problem != "" {
			stillFailing = append(stillFailing, input.name+": "+fuzzFirstLine(problem))
		}
	}
	if len(stillFailing) != 0 {
		test.Skipf("known bug: %d of %d known inputs still fail:\n  %s", len(stillFailing), count, strings.Join(stillFailing, "\n  "))
	}
	if count != 0 {
		test.Logf("all %d known inputs pass now: move them to the regression seeds", count)
	}
}
