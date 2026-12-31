// Package bokki compiles bokki script into a WebAssembly module.
package bokki

import (
	"bytes"
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

// Options controls one compilation.
type Options struct {
	Debug *DebugInfo
	// Path names the entry file in diagnostics and anchors relative imports.
	Path string
	// ReadFile returns the bytes of an already resolved path. It may be called from several goroutines.
	ReadFile func(path string) ([]byte, bool)
	// StandardModule returns a built-in module by file name, such as "heap.bokki".
	StandardModule func(name string) ([]byte, bool)
	// Libraries lists the folders searched for imports, in order.
	Libraries []string
	// ConfineImports refuses, with B0304 and without asking ReadFile, every imported file that
	// lies outside the folder of the entry file and outside the library folders. The paths are
	// compared as text: ReadFile decides what a link inside those folders leads to.
	ConfineImports bool
	// StackSize is the size of the stack in bytes, the 16 guard bytes at address 0 included.
	// 0 means 65536.
	StackSize uint32
	// MemoryPages is the initial memory size in pages. 0 means the smallest that fits.
	MemoryPages uint32
	// MemoryLimit is the maximum memory size in pages. 0 means no limit.
	MemoryLimit uint32
	// InlineLimit is the largest generated body, in bytes, that is inlined. 0 turns inlining off.
	InlineLimit uint32
	// ProfileGenerate adds exported function, loop and site counters for training only.
	ProfileGenerate bool
	// Profile maps the exported counter names to observed counts.
	// Compile with the same sources used to generate the profile.
	Profile map[string]uint64
	// Unoptimized turns off everything that only makes the module smaller: the code is generated
	// in its plain form, and every function within InlineLimit is inlined whether or not that
	// pays. Tests compare a program with and without it.
	Unoptimized   bool
	OptimizeLoops bool
	Shrink        bool
	Safe          bool
	ReportLoop    func(LoopDecision)
	// Bindings receives optional host files, without adding sections to the module.
	Bindings *Bindings
	// RelaxedSimd allows the relaxed SIMD instructions.
	RelaxedSimd bool
	// Pool runs the parallel stages. nil means sequential.
	Pool *parallel.Pool
}

// LargestStackSize is the largest Options.StackSize a compilation accepts.
const LargestStackSize = maximumStackSize

// Compile turns bokki script into a module.
// When any diagnostic is an error the returned module is nil.
//
// Compilation stages:
//
//	① Load reads and parses every file (parallel by file).
//	② The declaration pass is sequential. It gives every name its symbol, lays out the
//	  structures, evaluates the constants, finds the functions that are reachable from the
//	  exports and the globals those functions name, places every string literal and every such
//	  global, and numbers the functions and the globals. After it nothing in the shared tables changes until stage ④.
//	③ Every function is checked and generated on its own (parallel by function) into its own
//	  body and its own list of diagnostics. A function body never adds anything to a shared
//	  table: string addresses come from ②, and no block needs a function type, because no
//	  statement or expression of the language leaves more than one value at the end of a block.
//	④ The inline decision is sequential (inliner.go). From the body sizes of ③ and the calls it
//	  chooses the functions that are inlined, takes the functions nothing calls any more out of
//	  the module and numbers the remaining ones anew.
//	⑤ The functions that call an inlined function, or a function whose number changed, are
//	  generated again (parallel by function). Like ③ this only reads the shared tables.
//	⑥ The module is put together in function order.
//
// The output is therefore the same for any number of workers.
func Compile(source []byte, options Options) (*wasm.Module, []diagnostic.Diagnostic) {
	program, diagnostics := loadProgram(source, options, true)
	defer program.releaseSyntax()
	// After a syntax error the compilation goes on as far as checking: the declarations and
	// every function that was read completely report their errors in the same run.
	if diagnostics.HasErrors() && !hasOnlySyntaxErrors(diagnostics.Sorted(nil)) {
		return nil, limitDiagnostics(diagnostics.Sorted(program.Paths()))
	}
	compilation := declareProgram(program, diagnostics, options)
	defer compilation.releaseDeclarations()
	generated := compilation.generateFunctions()
	compilation.checkFixedExportNames(generated)
	initialPages, maximumPages, hasMaximum := compilation.memoryLimits()
	for _, file := range compilation.files {
		for _, item := range file.declarations.found {
			diagnostics.Add(item)
		}
	}
	for index := range generated {
		for _, item := range generated[index].found {
			diagnostics.Add(item)
		}
	}
	sorted := limitDiagnostics(diagnostics.Sorted(program.Paths()))
	if diagnostics.HasErrors() {
		return nil, sorted
	}
	heat, err := compilation.profileHeat(generated)
	if err != nil {
		return nil, append(sorted, diagnostic.Diagnostic{File: options.Path, Line: 1, Column: 1, Code: CodeProfile, Message: err.Error(), Help: "train a fresh profile with --profile-generate using the same sources"})
	}
	if regenerated := compilation.decideInlining(generated, heat); regenerated != nil {
		compilation.regenerateFunctions(generated, regenerated)
		// The functions were free of errors in ③, so anything found now is a defect of the compiler.
		for index := range generated {
			if regenerated[index] {
				for _, item := range generated[index].found {
					diagnostics.Add(item)
				}
			}
		}
		if diagnostics.HasErrors() {
			return nil, limitDiagnostics(diagnostics.Sorted(program.Paths()))
		}
	}
	limits := wasm.Limits{Minimum: initialPages, Maximum: maximumPages, HasMaximum: hasMaximum}
	module := compilation.buildModule(generated, limits)
	if options.ProfileGenerate {
		compilation.instrument(module, generated)
	}
	module.TrackReferences()
	if options.Bindings != nil {
		compilation.emitBindings(options.Bindings)
	}
	return module, sorted
}

// MostDiagnosticsOfOneFile is the number of diagnostics a compilation reports for one file.
// Where a file has more, one diagnostic with the code B0504 takes the place of the rest.
const MostDiagnosticsOfOneFile = 1000

// limitDiagnostics keeps the first MostDiagnosticsOfOneFile diagnostics of every file of a
// sorted list and says, in the place of the next one, how many it leaves out.
func limitDiagnostics(sorted []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	for index := range sorted {
		sorted[index].Message = shortenedText(sorted[index].Message)
		sorted[index].Help = shortenedText(sorted[index].Help)
	}
	if len(sorted) <= MostDiagnosticsOfOneFile {
		return sorted
	}
	kept := make([]diagnostic.Diagnostic, 0, len(sorted))
	for first := 0; first < len(sorted); {
		end := first
		for end < len(sorted) && sorted[end].File == sorted[first].File {
			end++
		}
		if end-first <= MostDiagnosticsOfOneFile {
			kept = append(kept, sorted[first:end]...)
		} else {
			cut := first + MostDiagnosticsOfOneFile
			kept = append(kept, sorted[first:cut]...)
			kept = append(kept, diagnosticSummary(sorted[cut:end]))
		}
		first = end
	}
	return kept
}

// A warning-only overflow must not fail a build. Conversely, an error
// after the cutoff must remain visible even if the first omissions were warnings.
func diagnosticSummary(omitted []diagnostic.Diagnostic) diagnostic.Diagnostic {
	summary := omitted[0]
	errors := 0
	for _, item := range omitted {
		if item.Severity == diagnostic.Error {
			if errors == 0 {
				summary = item
			}
			errors++
		}
	}
	kind := "diagnostics"
	if errors == 0 {
		kind = "warnings"
		summary.Help = ""
	} else if errors == len(omitted) {
		kind = "errors"
		summary.Help = "correct the first errors and compile again; many of the later ones follow from them"
	} else {
		summary.Help = shortenedText("first omitted error: " + summary.Message)
	}
	summary.Code = CodeTooManyErrors
	summary.Message = "too many " + kind + " in this file: " + unsignedText(uint64(len(omitted))) + " more are not shown"
	summary.Length = 0
	return summary
}

// longestDiagnosticText is the number of bytes of a message or a help line from which the
// middle is left out. A message quotes the source, and a literal or a name can be megabytes long.
const longestDiagnosticText = 400

// shortenedText keeps the start and the end of a long text and puts " … " between them. It
// cuts between code points.
func shortenedText(text string) string {
	if len(text) <= longestDiagnosticText {
		return text
	}
	const keptAtStart, keptAtEnd = 240, 120
	startEnd := keptAtStart
	for startEnd > 0 && !utf8.RuneStart(text[startEnd]) {
		startEnd--
	}
	endStart := len(text) - keptAtEnd
	for endStart < len(text) && !utf8.RuneStart(text[endStart]) {
		endStart++
	}
	return text[:startEnd] + " … " + text[endStart:]
}

// declareProgram is stage ②, the sequential declaration pass. What it returns is complete:
// generateFunction only reads it.
func declareProgram(program *Program, diagnostics *diagnostic.List, options Options) *compilation {
	compilation := &compilation{options: options, program: program, diagnostics: diagnostics, stringOffsets: make(map[string]uint32)}
	compilation.declareNames()
	compilation.prepareStack()
	compilation.resolveDeclarations()
	compilation.scanBodies()
	compilation.markLive()
	compilation.layoutMemory()
	return compilation
}

// generateFunctions checks and generates every function. The functions that are not emitted
// are checked too, so that their errors are reported, except those of the standard modules.
// A function with a syntax error inside is passed over: what is left of its body would only
// give errors that follow from the first one.
func (compilation *compilation) generateFunctions() []generatedFunction {
	if len(compilation.functions) == 0 {
		return nil
	}
	generated := compilation.scratch.generated[:len(compilation.functions)]
	compilation.options.Pool.Each(len(compilation.functions), func(index int) {
		information := compilation.functions[index]
		file := compilation.files[information.file]
		isSkipped := (!information.isLive && file.file.IsStandard) || file.tree.Functions[information.declaration].IsIncomplete
		if !isSkipped {
			generated[index] = compilation.generateFunction(index)
		}
	})
	return generated
}

// checkFixedExportNames reports an exported function of the entry file that has the name of
// an export the module makes itself: the table of the function values, and the stack pointer
// of a module in which a function has a stack frame. ("memory" is a reserved name.) Inlining
// changes neither: a function with a frame is never inlined, and a call of a value moves into
// a function that is emitted.
func (compilation *compilation) checkFixedExportNames(generated []generatedFunction) {
	hasTable := len(compilation.tableFunctions) > 0
	hasStack := false
	for index, information := range compilation.functions {
		if information.isLive {
			hasTable = hasTable || generated[index].usesFunctionTypes
			hasStack = hasStack || generated[index].usesStackPointer
		}
	}
	entry := compilation.files[0]
	for index := range entry.tree.Functions {
		declaration := &entry.tree.Functions[index]
		if !declaration.Exported {
			continue
		}
		name := string(declaration.Name.Text(entry.source))
		owner := ""
		switch {
		case name == functionTableName && hasTable:
			owner = "the table of its function values"
		case name == stackPointerName && hasStack:
			owner = "its stack pointer"
		}
		if owner != "" {
			entry.declarations.report(CodeExportNameTaken, "the exported function '"+name+"' has the name under which the module exports "+owner, "give the function another name", declaration.Name)
		}
	}
}

// The stack pointer is exported, as a mutable global, by every module in which a function has
// a stack frame. A trap leaves it where it was, below the frames that were open; a host that
// goes on with the instance after a trap puts back the value it read before the call.
const (
	memoryExportName    = "memory"
	stackPointerName    = "stack_pointer"
	sliceAddressNameEnd = ".address"
	sliceLengthNameEnd  = ".length"
	// signatureKeySeparator is no value type, so the key of a function type is unambiguous.
	signatureKeySeparator = "\x00"
)

// The final live set is known after inlining. Reserve the emitted rows
// and put fixed exports before user exports without copying the latter.
func (c *compilation) prepareSections(module *wasm.Module, generated []generatedFunction) bool {
	functions, exports := 0, 1 // memory is always exported
	callsValues, usesStack := false, false
	for i, f := range c.functions {
		if !f.isLive {
			continue
		}
		functions++
		if f.isExported && f.file == 0 {
			exports++
		}
		callsValues = callsValues || generated[i].usesFunctionTypes
		usesStack = usesStack || generated[i].usesStackPointer
	}
	c.addFunctionTable(module, callsValues)
	globals := c.wasmGlobalCount
	if usesStack {
		globals++
		exports++
	}
	if globals > 0 {
		module.Globals = make([]wasm.Global, 0, globals)
	}
	if functions > 0 {
		module.Functions = make([]wasm.Function, 0, functions)
	}
	module.Exports = make([]wasm.Export, 0, exports+len(module.Tables))
	module.Exports = append(module.Exports, wasm.Export{Name: memoryExportName, Kind: wasm.ExternalMemory})
	if len(module.Tables) > 0 {
		module.Exports = append(module.Exports, wasm.Export{Name: functionTableName, Kind: wasm.ExternalTable})
	}
	if usesStack {
		module.Exports = append(module.Exports, wasm.Export{Name: stackPointerName, Kind: wasm.ExternalGlobal, Index: c.stackPointerGlobal})
	}
	return usesStack
}

// buildModule puts the module together: imports, functions and globals in the order of their numbers.
func (compilation *compilation) buildModule(generated []generatedFunction, limits wasm.Limits) *wasm.Module {
	module := &wasm.Module{}
	typeIndices := make(map[string]uint32)
	typeIndexOf := func(shape *signature) uint32 {
		key := string(valueTypeBytes(shape.parameterTypes)) + signatureKeySeparator + string(valueTypeBytes(shape.resultTypes))
		index, exists := typeIndices[key]
		if !exists {
			index = uint32(len(module.Types))
			module.Types = append(module.Types, wasm.FunctionType{Parameters: shape.parameterTypes, Results: shape.resultTypes})
			typeIndices[key] = index
		}
		return index
	}
	for _, information := range compilation.hostFunctions {
		if !information.isLive {
			continue
		}
		importName := compilation.files[information.file].moduleName + "." + information.module + "." + information.name
		module.Imports = append(module.Imports, wasm.Import{
			Module:     information.module,
			Name:       information.name,
			Kind:       wasm.ExternalFunction,
			TypeIndex:  typeIndexOf(&information.signature),
			Identifier: importName,
		})
	}
	usesStackPointer := compilation.prepareSections(module, generated)
	for index, information := range compilation.functions {
		if !information.isLive {
			continue
		}
		identifier := information.name
		if information.file != 0 {
			identifier = compilation.files[information.file].moduleName + "." + information.name
		}
		typeIndex := typeIndexOf(&information.signature)
		for _, d := range generated[index].loops {
			d.Function = identifier
			compilation.options.ReportLoop(d)
		}
		code := generated[index].code
		if generated[index].usesFunctionTypes {
			code = compilation.retypeIndirectCalls(code, typeIndexOf)
		}
		if !compilation.options.Unoptimized && len(generated[index].locals) != 0 {
			if compilation.options.OptimizeLoops && !compilation.options.Shrink {
				code = eliminateDeadDefinitions(code, len(information.parameterTypes)+len(generated[index].locals))
			}
			code = compactLocals(code, &generated[index], len(information.parameterTypes))
		}
		if !compilation.options.Unoptimized && (compilation.options.Shrink || (compilation.options.OptimizeLoops && bytes.IndexByte(code, 0xfd) >= 0)) {
			code = shareShifts(code, &generated[index], len(information.parameterTypes), compilation.options.Shrink)
			// Preserve common shift prefixes until shareShifts has cached them.
			// Only the size pass trades a scaled address for a shorter multiply.
			scales := compilation.options.Shrink && bytes.Contains(code, []byte{byte(wasm.OpI32Mul), byte(wasm.OpI32Const)})
			if scales {
				code, _ = finishBody(code, true, foldScales)
			} else if bytes.Contains(code, []byte{byte(wasm.OpI32Shl), byte(wasm.OpI32Const)}) {
				code, _ = finishBody(code, true, foldShifts)
			}
		}
		if compilation.options.OptimizeLoops && !compilation.options.Unoptimized && !compilation.options.Shrink {
			code = shareAddresses(code, &generated[index], len(information.parameterTypes))
		}
		if compilation.options.OptimizeLoops && information.hotLoops {
			code = rotateProfiled(code, information.loopVisits)
			code = optimizeIndirect(code, information.loopVisits)
		}
		if debug := compilation.options.Debug; debug != nil {
			file := compilation.files[information.file]
			code = debug.extract(code, identifier, information.wasmIndex, file.file.Path, file.source)
		}
		module.Functions = append(module.Functions, wasm.Function{
			TypeIndex:  typeIndex,
			Locals:     generated[index].locals,
			Code:       code,
			Identifier: identifier,
			LocalNames: generated[index].localNames,
		})
		if information.isExported && information.file == 0 {
			module.Exports = append(module.Exports, wasm.Export{Name: information.name, Kind: wasm.ExternalFunction, Index: information.wasmIndex})
		}
	}
	module.Memories = []wasm.Memory{{Limits: limits, Identifier: memoryExportName}}
	for _, information := range compilation.globals {
		if information.inMemory || !information.isLive || !information.variableType.isValid() {
			continue
		}
		identifier := information.name
		if information.file != 0 {
			identifier = compilation.files[information.file].moduleName + "." + information.name
		}
		for position, part := range compilation.leavesOf(information.variableType) {
			bits := information.initial.bits
			name := identifier
			if information.variableType.isSlice() {
				name += sliceAddressNameEnd
				if position == 1 {
					bits >>= 32
					name = identifier + sliceLengthNameEnd
				}
			}
			var initializer wasm.Body
			writeConstant(&initializer, part.storage, bits)
			module.Globals = append(module.Globals, wasm.Global{
				Type:        wasm.GlobalType{Type: kindTable[part.storage].wasmType, Mutable: true},
				Initializer: initializer.Bytes(),
				Identifier:  name,
			})
		}
	}
	if usesStackPointer {
		var initializer wasm.Body
		initializer.OpI32(wasm.OpI32Const, int32(compilation.stackTop))
		module.Globals = append(module.Globals, wasm.Global{
			Type:        wasm.GlobalType{Type: wasm.I32, Mutable: true},
			Initializer: initializer.Bytes(),
			Identifier:  stackPointerName,
		})
	}
	module.Data = compilation.dataSegments()
	return module
}

// shortestSplittingZeroRun is the number of zero bytes in the static data from which leaving
// them out pays for the second data segment that this takes: its mode, its address and its length.
const shortestSplittingZeroRun = 10

// dataSegments gives the static data as active segments. Memory starts as zero, so the zeros
// at both ends are left out, and so is every long run of zeros inside: a large array without
// an initializer between two tables costs nothing in the module. Options.Unoptimized keeps the
// data in one segment.
func (compilation *compilation) dataSegments() []wasm.DataSegment {
	data := compilation.staticData
	var segments []wasm.DataSegment
	appendSegment := func(first int, end int) {
		var offset wasm.Body
		offset.OpI32(wasm.OpI32Const, int32(compilation.staticBase+uint32(first)))
		segments = append(segments, wasm.DataSegment{Mode: wasm.SegmentActive, Offset: offset.Bytes(), Bytes: data[first:end]})
	}
	last := len(data)
	for last > 0 && data[last-1] == 0 {
		last--
	}
	first := 0
	for first < last && data[first] == 0 {
		first++
	}
	zeroRun := 0
	for position := first; position < last; position++ {
		if data[position] == 0 {
			zeroRun++
			continue
		}
		isSplit := zeroRun >= shortestSplittingZeroRun && !compilation.options.Unoptimized
		if isSplit {
			appendSegment(first, position-zeroRun)
			first = position
		}
		zeroRun = 0
	}
	if first < last {
		appendSegment(first, last)
	}
	return segments
}

func valueTypeBytes(types []wasm.ValueType) []byte {
	bytes := make([]byte, len(types))
	for index, valueType := range types {
		bytes[index] = byte(valueType)
	}
	return bytes
}

func writeConstant(body *wasm.Body, storage typeKind, bits uint64) {
	switch kindTable[storage].wasmType {
	case wasm.I64:
		body.OpI64(wasm.OpI64Const, int64(bits))
	case wasm.F32:
		body.OpF32(wasm.OpF32Const, uint32(bits))
	case wasm.F64:
		body.OpF64(wasm.OpF64Const, bits)
	case wasm.V128:
		body.OpBytes16(wasm.OpV128Const, [16]byte{})
	default:
		body.OpI32(wasm.OpI32Const, int32(uint32(bits)))
	}
}
