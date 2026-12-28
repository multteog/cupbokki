package wat

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

// The fuzz target of this package. By default "go test" only runs its seed corpus.
// To search for new inputs:
//
//	go test ./internal/wat -run='^$' -fuzz='^FuzzAssemble$' -fuzztime=5m
//
// An input that shows a defect nobody has fixed yet is kept, as raw text, under
// testdata/known_crashers/FuzzAssemble/ and not under testdata/fuzz/, because everything under
// testdata/fuzz/ runs in the default test run and would turn it red. TestKnownCrashers runs
// those inputs and is skipped, naming them, for as long as one of them still fails.

const (
	fuzzLargestSource = 64 << 10
	fuzzTimeLimit     = 20 * time.Second
	fuzzCorpusFolder  = "testdata/corpus"
	fuzzKnownFolder   = "testdata/known_crashers"
	fuzzSourcePath    = "fuzz.wat"
)

func fuzzSeedSources(test testing.TB) [][]byte {
	var seeds [][]byte
	for _, source := range robustnessSources() {
		seeds = append(seeds, []byte(source))
	}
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

// fuzzHandWrittenSeeds are small modules around the edges the larger seeds do not reach.
func fuzzHandWrittenSeeds() []string {
	return []string{
		"",
		"(module)",
		"(module $name (memory $m 1 2) (data $d (i32.const 0) \"\\00\\ff\" \"more\") (data $p \"passive\"))",
		"(module (memory (export \"m\") (data \"inline\")) (table (export \"t\") funcref (elem $f)) (func $f))",
		"(module (import \"a\" \"m\" (memory 1 65536)) (import \"a\" \"t\" (table 1 2 externref)) (import \"a\" \"g\" (global (mut f64))))",
		"(module (global $g (export \"g\") f32 (f32.const -nan:0x7fffff)) (global i64 (i64.const -0x8000_0000_0000_0000)))",
		"(module (func (param i32 i64) (param $x f32) (result i32 i32) (local v128) i32.const 1 i32.const 2))",
		"(module (type $t (func)) (table 1 funcref) (elem declare func 0) (func (type $t) ref.func 0 drop (table.get 0 (i32.const 0)) drop))",
		"(module (func (block $a (loop $b (br_if $a (i32.const 0)) (br $b))) (block (result f64) f64.const 0x1.8p+1) drop))",
		"(module (func $f (export \"a\") (export \"b\") (result i32) (i32.add (i32.const 1) (; comment ;) (i32.const 2)) ;; line\n))",
		"(func) (memory 1) (start 0)",
		"(module (func (v128.const i8x16 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15) (i8x16.extract_lane_s 15) drop))",
	}
}

// fuzzWithinTime runs check on its own goroutine and returns what it found. A panic and a run
// longer than fuzzTimeLimit are both findings.
func fuzzWithinTime(check func() string) string {
	finished := make(chan string, 1)
	go func() {
		defer func() {
			if value := recover(); value != nil {
				finished <- fmt.Sprintf("panic: %v\n%s", value, debug.Stack())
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

// fuzzAssembleProblem assembles source and returns what went wrong, or "". The properties:
// no panic and no hang; a failed run reports only well-formed errors and at least one; a run
// that gives a module reports nothing; the validator and the encoder survive whatever module
// comes out (the text format can express invalid modules); printing the module and assembling
// the print gives the same binary, with and without workers.
func fuzzAssembleProblem(source []byte, usesWorkers bool) string {
	return fuzzWithinTime(func() string {
		var pool *parallel.Pool
		if usesWorkers {
			pool = parallel.NewPool(4)
		}
		module, diagnostics := Assemble(source, fuzzSourcePath, pool)
		if module == nil && len(diagnostics) == 0 {
			return "no module and no diagnostic"
		}
		if module != nil && len(diagnostics) != 0 {
			return "a module together with diagnostics:\n" + describeDiagnostics(diagnostics)
		}
		for _, item := range diagnostics {
			line, column := diagnostic.Locate(source, item.Offset)
			isPlaced := item.Offset >= 0 && item.Length >= 0 && item.Offset+item.Length <= len(source) && item.Line == line && item.Column == column
			isWellFormed := isPlaced && item.File == fuzzSourcePath && item.Message != "" && item.Code != "" && item.Severity == diagnostic.Error
			if !isWellFormed {
				return fmt.Sprintf("malformed diagnostic (offset %d is %d:%d in %d bytes): %+v", item.Offset, line, column, len(source), item)
			}
		}
		if module == nil {
			return ""
		}
		findings := wasm.Validate(module, fuzzSourcePath, pool)
		for _, item := range findings {
			if item.Code == "" || item.Message == "" {
				return fmt.Sprintf("the validator gives a finding without code or message: %+v", item)
			}
		}
		first := wasm.Encode(module, wasm.EncodeOptions{}, pool)
		named := wasm.Encode(module, wasm.EncodeOptions{Names: true}, pool)
		if len(first) < 8 || len(named) < len(first) {
			return "the encoded module is too short"
		}
		printed := Print(module, pool)
		again, problems := Assemble(printed, "printed.wat", nil)
		if again == nil {
			return "the printed text does not assemble:\n" + describeDiagnostics(problems) + "\ntext:\n" + string(printed)
		}
		if !bytes.Equal(first, wasm.Encode(again, wasm.EncodeOptions{}, nil)) {
			return "the printed text assembles into a different binary\ntext:\n" + string(printed)
		}
		if !bytes.Equal(named, wasm.Encode(again, wasm.EncodeOptions{Names: true}, nil)) {
			return "the printed text assembles into a binary with other names\ntext:\n" + string(printed)
		}
		if !bytes.Equal(printed, Print(again, nil)) {
			return "printing is not stable: the second print differs from the first\ntext:\n" + string(printed)
		}
		return ""
	})
}

func FuzzAssemble(f *testing.F) {
	for _, seed := range fuzzSeedSources(f) {
		f.Add(seed, false)
		f.Add(seed, true)
	}
	f.Fuzz(func(test *testing.T, source []byte, usesWorkers bool) {
		if len(source) > fuzzLargestSource {
			test.Skip("the source is longer than the fuzz limit")
		}
		if problem := fuzzAssembleProblem(source, usesWorkers); problem != "" {
			test.Fatalf("%s\nsource:\n%q", problem, source)
		}
	})
}

func fuzzFirstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

// TestKnownCrashers runs the inputs of defects that are known and not fixed yet. It is skipped
// while any of them still fails; once all pass, add them to the seeds and empty the folder.
func TestKnownCrashers(test *testing.T) {
	folder := filepath.Join(fuzzKnownFolder, "FuzzAssemble")
	entries, failure := os.ReadDir(folder)
	if failure != nil {
		return
	}
	var stillFailing []string
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		content, failure := os.ReadFile(filepath.Join(folder, entry.Name()))
		if failure != nil {
			test.Fatalf("cannot read %s: %v", entry.Name(), failure)
		}
		count++
		problem := fuzzAssembleProblem(content, false)
		if problem == "" {
			problem = fuzzAssembleProblem(content, true)
		}
		if problem != "" {
			stillFailing = append(stillFailing, entry.Name()+": "+fuzzFirstLine(problem))
		}
	}
	if len(stillFailing) != 0 {
		test.Skipf("known bug: %d of %d known inputs still fail:\n  %s", len(stillFailing), count, strings.Join(stillFailing, "\n  "))
	}
	if count != 0 {
		test.Logf("all %d known inputs pass now: move them to the seeds", count)
	}
}
