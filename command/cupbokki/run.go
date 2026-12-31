package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/multteog/cupbokki"
)

const (
	exitSuccess          = 0
	exitSourceError      = 1
	exitUsageError       = 2
	exitInputOutputError = 3
	exitInternalError    = 4
)

const (
	outputFilePermission   = 0o644
	outputFolderPermission = 0o755
)

// toolchain is the two entry points of the compiler. Tests replace them.
type toolchain struct {
	compileBokki func(source []byte, options cupbokki.Options) cupbokki.Result
	assembleWat  func(source []byte, options cupbokki.Options) cupbokki.Result
}

func run(arguments []string, standardOutput io.Writer, standardError io.Writer) int {
	compilers := toolchain{compileBokki: cupbokki.CompileBokki, assembleWat: cupbokki.AssembleWat}
	return runWith(compilers, arguments, standardOutput, standardError)
}

func runWith(compilers toolchain, arguments []string, standardOutput io.Writer, standardError io.Writer) (exitCode int) {
	reporter := &errorReporter{format: requestedDiagnosticFormat(arguments), output: standardError}
	defer reporter.finish()
	defer func() {
		if value := recover(); value != nil {
			reporter.toolError(cupbokki.InternalErrorCode, "", fmt.Sprintf("internal error: %v", value))
			exitCode = exitInternalError
		}
	}()

	command, failure := parseArguments(arguments)
	if failure != nil {
		reporter.usageError(failure.Error())
		return exitUsageError
	}
	reporter.format = command.diagnostics
	if command.action == actionShowHelp {
		io.WriteString(standardOutput, helpText)
		return exitSuccess
	}
	if command.action == actionShowVersion {
		io.WriteString(standardOutput, "cupbokki "+cupbokki.Version()+"\n")
		return exitSuccess
	}

	inputs, unmatchedPatterns := expandWildcards(command.inputs)
	command.inputs = inputs
	exitCode = exitSuccess
	for _, pattern := range unmatchedPatterns {
		reporter.toolError(codeUnreadableInput, pattern, "no file matches '"+pattern+"'")
		exitCode = exitInputOutputError
	}
	if len(command.inputs) == 0 {
		return exitCode
	}

	if command.profileFile != "" {
		if len(inputs) != 1 {
			reporter.usageError("--profile-use requires a single input")
			return exitUsageError
		}
		data, err := os.ReadFile(command.profileFile)
		if err != nil {
			reporter.toolError(codeUnreadableInput, command.profileFile, err.Error())
			return exitInputOutputError
		}
		if command.profile = readProfile(data); command.profile == nil {
			reporter.usageError("--profile-use expects a nonempty JSON object of unsigned function counts")
			return exitUsageError
		}
	}
	plan, failure := planOutputs(command, isExistingFolder(command))
	if failure != nil {
		reporter.usageError(failure.Error())
		return exitUsageError
	}

	if command.watch {
		return watchInputs(compilers, plan, command, standardOutput, standardError)
	}
	return buildPlan(compilers, plan, command, standardOutput, reporter, exitCode)
}

func buildPlan(compilers toolchain, plan outputPlan, command commandLine, standardOutput io.Writer, reporter *errorReporter, exitCode int) int {
	jobs := command.jobs
	if jobs == 0 {
		jobs = runtime.NumCPU()
	}
	outcomes := compileInputs(compilers, plan.inputs, command, jobs)
	for index, planned := range plan.inputs {
		code := finishInput(planned, outcomes[index], plan.folder, reporter)
		if command.changes != nil {
			command.changes.record(planned, outcomes[index], code)
		}
		if command.reportLoops && code == exitSuccess {
			enc := json.NewEncoder(standardOutput)
			for _, decision := range outcomes[index].result.Loops {
				if err := enc.Encode(struct {
					Input string `json:"input"`
					cupbokki.LoopDecision
				}{planned.path, decision}); err != nil {
					reporter.toolError(codeUnwritableOutput, planned.path, err.Error())
					code = exitInputOutputError
					break
				}
			}
		}
		if code > exitCode {
			exitCode = code
		}
	}
	return exitCode
}

func isExistingFolder(command commandLine) bool {
	if !command.hasOutput {
		return false
	}
	information, failure := os.Stat(command.output)
	return failure == nil && information.IsDir()
}

// expandWildcards replaces an input that holds '*' or '?' and names no existing file with the files it
// matches, in sorted order. Shells that expand wildcards themselves never get here with one.
func expandWildcards(inputs []string) (expanded []string, unmatchedPatterns []string) {
	for _, input := range inputs {
		hasWildcard := strings.ContainsAny(input, "*?")
		if !hasWildcard {
			expanded = append(expanded, input)
			continue
		}
		if _, failure := os.Lstat(input); failure == nil {
			expanded = append(expanded, input)
			continue
		}
		matches, failure := filepath.Glob(input)
		if failure != nil {
			unmatchedPatterns = append(unmatchedPatterns, input)
			continue
		}
		sort.Strings(matches)
		fileCount := 0
		for _, match := range matches {
			information, failure := os.Stat(match)
			isFile := failure == nil && !information.IsDir()
			if isFile {
				expanded = append(expanded, match)
				fileCount++
			}
		}
		if fileCount == 0 {
			unmatchedPatterns = append(unmatchedPatterns, input)
		}
	}
	return expanded, unmatchedPatterns
}

// inputOutcome is everything one input produced. Workers fill their own element; nothing is shared.
type inputOutcome struct {
	source      []byte
	readFailure error
	result      cupbokki.Result
	panicked    bool
	panicText   string
	inputs      map[string]string
}

// compileInputs reads and compiles every input. At most jobs goroutines work at once, counting the
// workers each compilation uses inside one file.
func compileInputs(compilers toolchain, inputs []plannedInput, command commandLine, jobs int) []inputOutcome {
	outcomes := make([]inputOutcome, len(inputs))
	workerCount := jobs
	if workerCount > len(inputs) {
		workerCount = len(inputs)
	}
	jobsPerInput := jobs / workerCount
	if workerCount == 1 {
		for index := range inputs {
			outcomes[index] = compileInput(compilers, inputs[index], command, jobsPerInput)
		}
		return outcomes
	}
	var next atomic.Int64
	var workers sync.WaitGroup
	for worker := 0; worker < workerCount; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				index := int(next.Add(1)) - 1
				if index >= len(inputs) {
					return
				}
				outcomes[index] = compileInput(compilers, inputs[index], command, jobsPerInput)
			}
		}()
	}
	workers.Wait()
	return outcomes
}

func readFileFromDisk(path string) ([]byte, bool) {
	content, failure := os.ReadFile(path)
	return content, failure == nil
}

func optionsFor(planned plannedInput, command commandLine, jobs int) cupbokki.Options {
	options := cupbokki.DefaultOptions()
	options.Path = planned.path
	options.ReadFile = readFileFromDisk
	options.ConfineImports = true
	options.EmitWasm = planned.wasmPath != ""
	options.EmitWat = planned.watPath != ""
	options.Names = command.names
	options.EmitJS = command.js
	options.EmitTypeScript = command.typescript
	if command.js {
		options.WasmFilename = filepath.Base(planned.wasmPath)
	}
	options.Debug = command.debug
	options.Validate = command.validate || command.check
	options.Jobs = jobs
	options.RelaxedSimd = command.relaxedSimd
	options.Libraries = command.libraries
	options.MemoryPages = command.memoryPages
	options.MemoryLimit = command.memoryLimit
	options.Unoptimized = command.unoptimized
	options.OptimizeLoops = command.optimizeLoops
	options.Shrink = command.shrink
	options.Safe = command.safe
	options.ReportLoops = command.reportLoops
	options.ProfileGenerate = command.profileGenerate
	options.Profile = command.profile
	if command.hasStackSize {
		options.StackSize = command.stackSize
	}
	if command.hasInlineLimit {
		options.InlineLimit = command.inlineLimit
	}
	return options
}

func compileInput(compilers toolchain, planned plannedInput, command commandLine, jobs int) (outcome inputOutcome) {
	defer func() {
		if value := recover(); value != nil {
			outcome.panicked = true
			outcome.panicText = fmt.Sprint(value)
		}
	}()
	if command.changes != nil {
		outcome.inputs = make(map[string]string)
	}
	outcome.source, outcome.readFailure = os.ReadFile(planned.path)
	if outcome.inputs != nil {
		outcome.inputs[planned.path] = fingerprint(outcome.source, outcome.readFailure == nil)
	}
	if outcome.readFailure != nil {
		return outcome
	}
	options := optionsFor(planned, command, jobs)
	if command.changes != nil {
		// Imports are read concurrently, including unsuccessful candidates.
		var mu sync.Mutex
		options.ReadFile = func(path string) ([]byte, bool) {
			b, ok := command.changes.read(path)
			digest := fingerprint(b, ok)
			mu.Lock()
			outcome.inputs[path] = digest
			mu.Unlock()
			return b, ok
		}
	}
	if planned.format == formatWat {
		outcome.result = compilers.assembleWat(outcome.source, options)
	} else {
		outcome.result = compilers.compileBokki(outcome.source, options)
	}
	outcome.result = applyWarningMode(outcome.result, command.warnings)
	return outcome
}

// applyWarningMode does what --warnings asks: "off" takes the warnings out of the result, and
// "error" makes each of them an error, so that the input fails and writes nothing.
func applyWarningMode(result cupbokki.Result, mode warningMode) cupbokki.Result {
	if mode == warningsShown {
		return result
	}
	kept := make([]cupbokki.Diagnostic, 0, len(result.Diagnostics))
	for _, item := range result.Diagnostics {
		if item.Severity != cupbokki.Warning {
			kept = append(kept, item)
			continue
		}
		if mode == warningsAsErrors {
			item.Severity = cupbokki.Error
			kept = append(kept, item)
			result.Ok = false
			result.Wasm = nil
			result.Wat = nil
		}
	}
	result.Diagnostics = kept
	return result
}

// reasonOf drops the operation and the path from a file system error; the caller names the path itself.
func reasonOf(failure error) string {
	var pathFailure *fs.PathError
	if errors.As(failure, &pathFailure) {
		return pathFailure.Err.Error()
	}
	return failure.Error()
}

// finishInput prints what one input reported and writes its outputs. It returns the exit code of that input.
func finishInput(planned plannedInput, outcome inputOutcome, folder string, reporter *errorReporter) int {
	if outcome.readFailure != nil {
		reporter.toolError(codeUnreadableInput, planned.path, "cannot read '"+planned.path+"': "+reasonOf(outcome.readFailure))
		return exitInputOutputError
	}
	if outcome.panicked {
		reporter.toolError(cupbokki.InternalErrorCode, planned.path, "internal error while compiling '"+planned.path+"': "+outcome.panicText)
		return exitInternalError
	}
	readSource := func(path string) ([]byte, bool) {
		if path == planned.path {
			return outcome.source, true
		}
		return readFileFromDisk(path)
	}
	reporter.sourceDiagnostics(outcome.result.Diagnostics, readSource)
	if !outcome.result.Ok {
		if hasInternalErrorDiagnostic(outcome.result.Diagnostics) {
			return exitInternalError
		}
		if hasErrorDiagnostic(outcome.result.Diagnostics) {
			return exitSourceError
		}
		reporter.toolError(cupbokki.InternalErrorCode, planned.path, "internal error: '"+planned.path+"' failed without an error message")
		return exitInternalError
	}
	wasmIsMissing := planned.wasmPath != "" && outcome.result.Wasm == nil
	watIsMissing := planned.watPath != "" && outcome.result.Wat == nil
	if wasmIsMissing || watIsMissing {
		reporter.toolError(cupbokki.InternalErrorCode, planned.path, "internal error: '"+planned.path+"' succeeded without the output that was asked for")
		return exitInternalError
	}
	if folder != "" {
		if failure := os.MkdirAll(folder, outputFolderPermission); failure != nil {
			reporter.toolError(codeUnwritableOutput, folder, "cannot make the folder '"+folder+"': "+reasonOf(failure))
			return exitInputOutputError
		}
	}
	files := [...]artifact{
		{path: planned.wasmPath, data: outcome.result.Wasm},
		{path: planned.watPath, data: outcome.result.Wat},
		{path: planned.jsPath, data: outcome.result.JS},
		{path: planned.tsPath, data: outcome.result.TypeScript},
		{path: planned.mtsPath, data: outcome.result.TypeScript},
		{path: planned.debugPath, data: outcome.result.DebugMap},
	}
	defer func() {
		for _, file := range files {
			if file.temp != "" {
				os.Remove(file.temp)
			}
		}
	}()
	for i := range files {
		file := &files[i]
		if file.path == "" {
			continue
		}
		if len(file.data) == 0 && file.path != planned.wasmPath && file.path != planned.watPath {
			reporter.toolError(cupbokki.InternalErrorCode, file.path, "missing companion output")
			return exitInternalError
		}
		if err := file.stage(); err != nil {
			reporter.toolError(codeUnwritableOutput, file.path, "cannot write '"+file.path+"': "+reasonOf(err))
			return exitInputOutputError
		}
	}
	// Rename companions first so the module is the final publication point.
	for i := len(files) - 1; i >= 0; i-- {
		file := &files[i]
		if file.temp == "" {
			continue
		}
		if err := os.Rename(file.temp, file.path); err != nil {
			reporter.toolError(codeUnwritableOutput, file.path, "cannot write '"+file.path+"': "+reasonOf(err))
			return exitInputOutputError
		}
		file.temp = ""
	}
	return exitSuccess
}

func hasInternalErrorDiagnostic(diagnostics []cupbokki.Diagnostic) bool {
	for index := range diagnostics {
		if diagnostics[index].Code == cupbokki.InternalErrorCode {
			return true
		}
	}
	return false
}

// Reject ambiguous duplicate keys and nulls, which unmarshalling a map of
// integers would silently accept. Keep all 64 bits of each training count.
func readProfile(data []byte) map[string]uint64 {
	d := json.NewDecoder(bytes.NewReader(data))
	open, err := d.Token()
	if err != nil || open != json.Delim('{') {
		return nil
	}
	profile := make(map[string]uint64)
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok || name == "" {
			return nil
		}
		var value *uint64
		if _, seen := profile[name]; seen || d.Decode(&value) != nil || value == nil {
			return nil
		}
		profile[name] = *value
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') || len(profile) == 0 {
		return nil
	}
	if _, err := d.Token(); err != io.EOF {
		return nil
	}
	return profile
}
