// Package cupbokki turns bokki script and WebAssembly text into WebAssembly binaries.
package cupbokki

import (
	"fmt"
	"runtime/debug"

	"github.com/multteog/cupbokki/internal/bokki"
	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
	"github.com/multteog/cupbokki/library"
)

const version = "0.1.0-rc.2"

// InternalErrorCode marks a diagnostic that reports a defect in the compiler itself.
const InternalErrorCode = "X0001"

type Diagnostic = diagnostic.Diagnostic

type Severity = diagnostic.Severity

const (
	Error   = diagnostic.Error
	Warning = diagnostic.Warning
)

// Options controls CompileBokki and AssembleWat. Start from DefaultOptions.
type Options struct {
	Path        string
	ReadFile    func(path string) ([]byte, bool)
	EmitWasm    bool
	EmitWat     bool
	Names       bool
	Validate    bool
	Jobs        int
	RelaxedSimd bool
	Libraries   []string
	// ConfineImports refuses (B0304) every import that leads outside the folder of Path and
	// outside Libraries, before ReadFile is asked. The command line sets it; without it,
	// which files a program may read is decided by ReadFile alone.
	ConfineImports bool
	StackSize      uint32
	MemoryPages    uint32
	MemoryLimit    uint32
	InlineLimit    uint32
	// ProfileGenerate adds exported function counters for training only.
	ProfileGenerate bool
	// Profile maps the exported counter names to observed invocation counts.
	// Compile with the same sources used to generate the profile.
	Profile map[string]uint64
	// Unoptimized turns off the size optimizations of the bokki compiler (the command line: --optimize 0).
	Unoptimized bool
	// OptimizeLoops enables experimental SIMD and invariant motion unless Unoptimized is set.
	OptimizeLoops bool
	// Shrink limits automatic inlining and shares repeated integer shifts
	// to reduce uncompressed Wasm size at optimization levels 1 and 2.
	// Unoptimized takes precedence.
	Shrink bool
	// Safe checks array and slice indices, indexed address overflow and null memory operands.
	Safe bool
	// ReportLoops records loop decisions in Result.Loops.
	ReportLoops bool
}

// LoopDecision describes one loop in an emitted function.
type LoopDecision = bokki.LoopDecision

// Result is what CompileBokki and AssembleWat return.
type Result struct {
	Loops       []LoopDecision
	Ok          bool
	Wasm        []byte
	Wat         []byte
	Diagnostics []Diagnostic
}

// LargestStackSize is the largest Options.StackSize that CompileBokki accepts.
const LargestStackSize = bokki.LargestStackSize

// DefaultOptions returns the options every field of which has its documented default.
func DefaultOptions() Options {
	return Options{EmitWasm: true, StackSize: 65536, InlineLimit: 64}
}

// Version returns the version of the compiler.
func Version() string {
	return version
}

// CompileBokki compiles bokki script.
func CompileBokki(source []byte, options Options) (result Result) {
	path := options.Path
	if path == "" {
		path = "main.bokki"
	}
	defer recoverInternalError(path, &result)
	pool := parallel.NewPool(options.Jobs)
	var loops []LoopDecision
	var report func(LoopDecision)
	if options.ReportLoops {
		report = func(d LoopDecision) { loops = append(loops, d) }
	}
	module, diagnostics := bokki.Compile(source, bokki.Options{
		Path:            path,
		ReadFile:        options.ReadFile,
		StandardModule:  library.Read,
		Libraries:       options.Libraries,
		ConfineImports:  options.ConfineImports,
		StackSize:       options.StackSize,
		MemoryPages:     options.MemoryPages,
		MemoryLimit:     options.MemoryLimit,
		InlineLimit:     options.InlineLimit,
		ProfileGenerate: options.ProfileGenerate,
		Profile:         options.Profile,
		Unoptimized:     options.Unoptimized,
		OptimizeLoops:   options.OptimizeLoops,
		Shrink:          options.Shrink,
		Safe:            options.Safe,
		ReportLoop:      report,
		RelaxedSimd:     options.RelaxedSimd,
		Pool:            pool,
	})
	result = finish(module, diagnostics, path, options, pool)
	result.Loops = loops
	return result
}

// AssembleWat assembles WebAssembly text.
func AssembleWat(source []byte, options Options) (result Result) {
	path := options.Path
	if path == "" {
		path = "module.wat"
	}
	defer recoverInternalError(path, &result)
	pool := parallel.NewPool(options.Jobs)
	module, diagnostics := wat.Assemble(source, path, pool)
	return finish(module, diagnostics, path, options, pool)
}

func finish(module *wasm.Module, diagnostics []Diagnostic, path string, options Options, pool *parallel.Pool) Result {
	result := Result{Diagnostics: diagnostics}
	failed := module == nil || hasErrors(diagnostics)
	if failed {
		return result
	}
	if options.Validate {
		problems := wasm.Validate(module, path, pool)
		result.Diagnostics = append(result.Diagnostics, problems...)
		if hasErrors(problems) {
			return result
		}
	}
	if options.EmitWasm {
		result.Wasm = wasm.Encode(module, wasm.EncodeOptions{Names: options.Names}, pool)
	}
	if options.EmitWat {
		result.Wat = wat.Print(module, pool)
	}
	result.Ok = true
	return result
}

func hasErrors(diagnostics []Diagnostic) bool {
	for index := range diagnostics {
		if diagnostics[index].Severity == diagnostic.Error {
			return true
		}
	}
	return false
}

// recoverInternalError turns a panic into a diagnostic, so the public functions never panic.
func recoverInternalError(path string, result *Result) {
	value := recover()
	if value == nil {
		return
	}
	message := fmt.Sprintf("internal error: %v", value)
	*result = Result{Diagnostics: []Diagnostic{{
		Severity: diagnostic.Error,
		Code:     InternalErrorCode,
		Message:  message,
		Help:     string(debug.Stack()),
		File:     path,
		Line:     1,
		Column:   1,
	}}}
}
