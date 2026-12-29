package differential

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/multteog/cupbokki"
)

// configuration is one way to compile a program. Every program is compiled in all of them,
// each with one worker and with eight.
type configuration struct {
	inlineLimit   uint32
	unoptimized   bool
	optimizeLoops bool
}

func configurations() []configuration {
	return []configuration{
		{inlineLimit: 0, unoptimized: true},
		{inlineLimit: 0},
		{inlineLimit: 64, unoptimized: true},
		{inlineLimit: 64},
		{inlineLimit: 64, optimizeLoops: true},
		{inlineLimit: 1024, unoptimized: true},
		{inlineLimit: 1024},
	}
}

func (item configuration) label() string {
	text := "inline" + strconv.FormatUint(uint64(item.inlineLimit), 10)
	if item.optimizeLoops {
		return text + "-loops"
	}
	if item.unoptimized {
		return text + "-unoptimized"
	}
	return text + "-optimized"
}

// binary is one distinct module a program compiles to and the configurations that give it.
type binary struct {
	labels []string
	wasm   []byte
}

// compileProgram compiles the files in every configuration. problems names what the compiler
// got wrong on its own: a diagnostic for a correct program, an internal error, a module its
// own validator refuses, or output that depends on the number of workers.
func compileProgram(files map[string]string, relaxedSimd bool) (binaries []binary, problems []string) {
	readFile := func(path string) ([]byte, bool) {
		text, isKnown := files[filepath.ToSlash(path)]
		return []byte(text), isKnown
	}
	for _, item := range configurations() {
		var first []byte
		for _, jobs := range []int{1, 8} {
			options := cupbokki.DefaultOptions()
			options.Path = "main.bokki"
			options.ReadFile = readFile
			options.Validate = true
			options.Jobs = jobs
			options.InlineLimit = item.inlineLimit
			options.Unoptimized = item.unoptimized
			options.OptimizeLoops = item.optimizeLoops
			options.RelaxedSimd = relaxedSimd
			result := cupbokki.CompileBokki([]byte(files["main.bokki"]), options)
			if !result.Ok || hasErrorAmong(result.Diagnostics) {
				problem := item.label() + ": the compiler reports"
				for index, found := range result.Diagnostics {
					if index == 3 {
						break
					}
					problem += " " + found.File + ":" + strconv.Itoa(found.Line) + ":" + strconv.Itoa(found.Column) + " [" + found.Code + "] " + found.Message
					if found.Code == cupbokki.InternalErrorCode {
						problem += " " + firstLines(found.Help, 12)
					}
				}
				return nil, []string{problem}
			}
			if jobs == 1 {
				first = result.Wasm
				continue
			}
			if !bytes.Equal(first, result.Wasm) {
				problems = append(problems, item.label()+": the output with eight workers differs from the output with one")
			}
		}
		isNew := true
		for index := range binaries {
			if bytes.Equal(binaries[index].wasm, first) {
				binaries[index].labels = append(binaries[index].labels, item.label())
				isNew = false
				break
			}
		}
		if isNew {
			binaries = append(binaries, binary{labels: []string{item.label()}, wasm: first})
		}
	}
	return binaries, problems
}

func firstLines(text string, count int) string {
	lines := strings.Split(text, "\n")
	if len(lines) > count {
		lines = lines[:count]
	}
	return strings.Join(lines, " | ")
}

// candidate is one program on its way through the engine.
type candidate struct {
	name     string
	program  *program
	files    map[string]string
	model    string
	binaries []binary
	// problems is what went wrong; empty for a program on which compiler and model agree.
	problems []string
	// kind sorts the problems: "compile", "model", "mismatch" or "" for none.
	kind    string
	outcome string
}

type manifestEntry struct {
	Name     string   `json:"name"`
	Model    string   `json:"model"`
	Binaries []string `json:"binaries"`
}

type manifest struct {
	Programs []manifestEntry `json:"programs"`
}

type engineFailure struct {
	Binary      string   `json:"binary"`
	Differences []string `json:"differences"`
}

type engineResult struct {
	Name       string          `json:"name"`
	ModelError string          `json:"modelError"`
	Outcome    string          `json:"outcome"`
	Failures   []engineFailure `json:"failures"`
}

// prepare prints and compiles a program.
func prepare(name string, item *program) *candidate {
	found := &candidate{name: name, program: item}
	found.files = printBokki(item)
	found.model = printJavascript(item)
	found.binaries, found.problems = compileProgram(found.files, false)
	if len(found.problems) != 0 {
		found.kind = "compile"
	}
	return found
}

// runCandidates runs the programs that compiled in one Node.js process and records where
// the binaries and the model disagree.
func runCandidates(test testing.TB, nodePath string, candidates []*candidate) {
	directory, failure := os.MkdirTemp("", "cupbokki-differential-")
	if failure != nil {
		test.Fatalf("cannot make a temporary folder: %v", failure)
	}
	defer os.RemoveAll(directory)
	write := func(name string, content []byte) {
		if failure := os.WriteFile(filepath.Join(directory, name), content, 0o600); failure != nil {
			test.Fatalf("cannot write %s: %v", name, failure)
		}
	}
	var list manifest
	byName := map[string]*candidate{}
	for _, item := range candidates {
		if len(item.binaries) == 0 {
			continue
		}
		byName[item.name] = item
		entry := manifestEntry{Name: item.name, Model: item.name + ".js"}
		write(entry.Model, []byte(item.model))
		for index := range item.binaries {
			fileName := item.name + "_" + strconv.Itoa(index) + ".wasm"
			write(fileName, item.binaries[index].wasm)
			entry.Binaries = append(entry.Binaries, fileName)
		}
		list.Programs = append(list.Programs, entry)
	}
	if len(list.Programs) == 0 {
		return
	}
	encoded, failure := json.Marshal(list)
	if failure != nil {
		test.Fatalf("cannot encode the manifest: %v", failure)
	}
	write("manifest.json", encoded)
	write("harness.mjs", []byte(modelRuntime+vectorRuntime+harnessScript))
	limit, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	command := exec.CommandContext(limit, nodePath, "harness.mjs")
	command.Dir = directory
	var standardOutput bytes.Buffer
	var standardError bytes.Buffer
	command.Stdout = &standardOutput
	command.Stderr = &standardError
	runFailure := command.Run()
	seen := map[string]bool{}
	for _, line := range strings.Split(standardOutput.String(), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var result engineResult
		if failure := json.Unmarshal([]byte(line), &result); failure != nil {
			test.Fatalf("the harness printed %q: %v", line, failure)
		}
		item := byName[result.Name]
		seen[result.Name] = true
		item.outcome = result.Outcome
		if result.ModelError != "" {
			item.kind = "model"
			item.problems = append(item.problems, "the model fails: "+result.ModelError)
			continue
		}
		for _, found := range result.Failures {
			index, _ := strconv.Atoi(strings.TrimSuffix(found.Binary[strings.LastIndex(found.Binary, "_")+1:], ".wasm"))
			item.kind = "mismatch"
			item.problems = append(item.problems, strings.Join(item.binaries[index].labels, ", ")+": "+strings.Join(found.Differences, "; "))
		}
	}
	if runFailure != nil {
		// The process died or ran out of time: the first program without a result did it.
		for _, entry := range list.Programs {
			if !seen[entry.Name] {
				item := byName[entry.Name]
				item.kind = "mismatch"
				item.problems = append(item.problems, "Node.js stopped at this program: "+runFailure.Error()+" "+firstLines(standardError.String(), 6))
				break
			}
		}
	}
}

// writeFailure saves a failing program below failures/ and returns the folder.
func writeFailure(test testing.TB, item *candidate, note string) string {
	directory := filepath.Join("failures", item.name)
	if failure := os.MkdirAll(directory, 0o755); failure != nil {
		test.Fatalf("cannot make %s: %v", directory, failure)
	}
	for name, text := range item.files {
		if name == "runtime.bokki" && !strings.Contains(item.files["main.bokki"], "runtime.") {
			continue
		}
		os.WriteFile(filepath.Join(directory, name), []byte(text), 0o644)
	}
	os.WriteFile(filepath.Join(directory, "model.js"), []byte(item.model), 0o644)
	report := note + "\nkind: " + item.kind + "\nthe model: " + item.outcome + "\n" + strings.Join(item.problems, "\n") + "\n"
	os.WriteFile(filepath.Join(directory, "report.txt"), []byte(report), 0o644)
	return directory
}

// hasErrorAmong passes over the warnings: a generated program is free to compare inside a bit
// operation and to leave a variable unused.
func hasErrorAmong(found []cupbokki.Diagnostic) bool {
	for _, item := range found {
		if item.Severity == cupbokki.Error {
			return true
		}
	}
	return false
}
