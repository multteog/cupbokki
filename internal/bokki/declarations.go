package bokki

import (
	"path"
	"strings"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/wasm"
)

type symbolKind uint8

const (
	symbolImport symbolKind = iota + 1
	symbolConstant
	symbolStructure
	symbolFunction
	symbolGlobal
	symbolFunctionType
)

// isTypeName tells whether a symbol names a type, which no parameter and no variable may hide.
func (kind symbolKind) isTypeName() bool {
	return kind == symbolStructure || kind == symbolFunctionType
}

// symbol is what a top level name of a file stands for. index selects the table of its kind:
// fileInformation.imports, or the constants, structures, functions or globals of the compilation.
type symbol struct {
	kind       symbolKind
	index      int32
	isExported bool
}

type resolutionState uint8

const (
	stateUnresolved resolutionState = iota
	stateResolving
	stateResolved
)

type importInformation struct {
	name string
	// target is the index of the imported file, or NoImportTarget for a host import.
	target int
	isHost bool
	// hostFunctions maps the prototypes of a host import to compilation.hostFunctions.
	hostFunctions map[string]int32
}

type stringSlot struct {
	address uint32
	length  uint32
}

type fileInformation struct {
	index      int
	file       *File
	tree       *Tree
	source     []byte
	moduleName string
	scope      map[string]symbol
	imports    []importInformation
	// strings gives the place in static data of every string literal that is used.
	strings map[ExpressionIndex]stringSlot
	// isLocalName marks the name expressions that stand for a parameter or a variable which
	// hides a declaration of the file; nil when no function of the file hides one (local_names.go).
	isLocalName []bool
	// firstFunction is the index in compilation.functions of tree.Functions[0].
	firstFunction int
	// declarations evaluates the constant expressions of the file's declarations.
	declarations *generator
	locator      diagnostic.Locator
}

type constantInformation struct {
	file        int
	declaration uint32
	name        string
	state       resolutionState
	value       value
}

type globalInformation struct {
	file           int
	variable       uint32
	name           string
	variableType   Type
	isAddressTaken bool
	// isLive is set for a global that a function reachable from an export of the entry file
	// names. Only a live global gets an address or a WebAssembly global.
	isLive bool
	// inMemory is set for arrays, structures and globals whose address is taken: they lie in
	// static data at address. The others are WebAssembly globals starting at wasmIndex.
	inMemory  bool
	address   uint32
	wasmIndex uint32
	initial   value
	// addressedFunctions lists the functions the initial value names, coded like callees.
	addressedFunctions []int32
}

// functionTypeInformation is a declared function type. Two declarations are two types, also
// when their parameters and results are the same.
type functionTypeInformation struct {
	file        int
	declaration uint32
	name        string
	signature   signature
}

type parameterInformation struct {
	name          Span
	parameterType Type
}

type hostFunctionInformation struct {
	file      int
	prototype uint32
	module    string
	name      string
	signature signature
	isLive    bool
	wasmIndex uint32
	// tableIndex is the value that stands for the function, or 0 when its address is not taken.
	tableIndex uint32
}

type functionInformation struct {
	hotLoops bool // Set after validating training counters, before regeneration.
	signature
	file        int
	declaration uint32
	name        string
	isExported  bool
	// isLive is set for a function that can be reached from an export of the entry file.
	isLive    bool
	wasmIndex uint32
	// callees lists the functions this one calls: an index of compilation.functions, or
	// -1 - index for compilation.hostFunctions.
	callees []int32
	// calleeInLoop tells for every element of callees whether the call stands inside a while of
	// this function, in its condition or in its body.
	calleeInLoop []bool
	// isInline is set for a function that is declared with the marker "inline".
	isInline bool
	// referencedGlobals lists the globals the body names, as indices of compilation.globals.
	referencedGlobals []int32
	// isRecursive is set when the function can reach itself through calls by name.
	isRecursive bool
	// addressedFunctions lists the functions the body names as values, coded like callees.
	addressedFunctions []int32
	// tableIndex is the value that stands for the function, or 0 when no live function and no
	// live global takes its address.
	tableIndex uint32
	// isNamedAsValue is set for a function that any code names as a value of a function type:
	// its parameters are those of the type, whether or not its body uses them.
	isNamedAsValue bool
}

// compilation holds everything the files of one program share. The sequential declaration pass
// fills it; while the functions are generated nothing in it changes.
type compilation struct {
	options     Options
	program     *Program
	files       []*fileInformation
	diagnostics *diagnostic.List

	structures    []*structureInformation
	constants     []*constantInformation
	globals       []*globalInformation
	functions     []*functionInformation
	hostFunctions []*hostFunctionInformation
	functionTypes []*functionTypeInformation
	// tableFunctions lists the functions whose address a live function or a live global takes,
	// in the order of the table of the module: a function of compilation.functions, or
	// -1 - index for compilation.hostFunctions. The first one has the table index 1, because
	// the element 0 stays empty: it is null. isTableNumbered is set once the list is complete.
	tableFunctions  []int32
	isTableNumbered bool

	// stackSize is the number of bytes the frames can take: from the guard up to stackTop.
	stackSize          uint32
	stackTop           uint32
	staticBase         uint32
	stringData         []byte
	stringOffsets      map[string]uint32
	staticData         []byte
	heapStart          uint32
	wasmGlobalCount    uint32
	ssaGlobalTypes     []wasm.ValueType
	stackPointerGlobal uint32

	// lostNames is the union of Tree.LostNames of every file; nil in a program without a
	// syntax error.
	lostNames map[string]bool

	// inlinePlans is nil until stage ④ has chosen functions for inlining; see inliner.go.
	inlinePlans []inlinePlan
}

func isReservedName(name []byte) bool {
	switch string(name) {
	case "true", "false", "null", "size", "cast", "slice", "unreachable", "memory":
		return true
	}
	return kindByName(name) != kindInvalid
}

func moduleNameOf(location string) string {
	base := path.Base(strings.TrimPrefix(location, StandardPathPrefix))
	return strings.TrimSuffix(base, path.Ext(base))
}

// declareNames gives every top level name of every file its symbol. Nothing is resolved yet,
// so the declarations of a file, and the files, may refer to each other in any order.
func (compilation *compilation) declareNames() {
	for _, file := range compilation.program.Files {
		for name := range file.Tree.LostNames {
			if compilation.lostNames == nil {
				compilation.lostNames = make(map[string]bool)
			}
			compilation.lostNames[name] = true
		}
	}
	for fileIndex, file := range compilation.program.Files {
		information := &fileInformation{
			index:      fileIndex,
			file:       file,
			tree:       file.Tree,
			source:     file.Source,
			moduleName: moduleNameOf(usesForwardSlashes(file.Path)),
			scope:      make(map[string]symbol, len(file.Tree.Declarations)),
			strings:    make(map[ExpressionIndex]stringSlot),
		}
		information.declarations = newGenerator(compilation, information)
		information.declarations.constantOnly = true
		information.declarations.isSequential = true
		compilation.files = append(compilation.files, information)
		information.firstFunction = len(compilation.functions)
		tree := file.Tree
		for index := range tree.Functions {
			declaration := &tree.Functions[index]
			compilation.functions = append(compilation.functions, &functionInformation{
				file:        fileIndex,
				declaration: uint32(index),
				name:        string(declaration.Name.Text(file.Source)),
				isExported:  declaration.Exported,
				isInline:    declaration.Inline,
			})
		}
		for _, declaration := range tree.Declarations {
			compilation.declareName(information, declaration)
		}
	}
}

func (compilation *compilation) declareName(file *fileInformation, declaration Declaration) {
	tree := file.tree
	var name Span
	var declared symbol
	switch declaration.Kind {
	case DeclarationImport:
		imported := &tree.Imports[declaration.Index]
		name = imported.Name
		declared = symbol{kind: symbolImport, index: int32(len(file.imports))}
		file.imports = append(file.imports, compilation.declareImport(file, int(declaration.Index)))
	case DeclarationConstant:
		constant := &tree.Constants[declaration.Index]
		name = constant.Name
		declared = symbol{kind: symbolConstant, index: int32(len(compilation.constants)), isExported: constant.Exported}
		compilation.constants = append(compilation.constants, &constantInformation{file: file.index, declaration: declaration.Index, name: string(name.Text(file.source))})
	case DeclarationStructure:
		structure := &tree.Structures[declaration.Index]
		name = structure.Name
		declared = symbol{kind: symbolStructure, index: int32(len(compilation.structures)), isExported: structure.Exported}
		compilation.structures = append(compilation.structures, &structureInformation{file: file.index, declaration: declaration.Index, name: string(name.Text(file.source))})
	case DeclarationFunction:
		function := &tree.Functions[declaration.Index]
		name = function.Name
		declared = symbol{kind: symbolFunction, index: int32(file.firstFunction) + int32(declaration.Index), isExported: function.Exported}
	case DeclarationVariable:
		variable := &tree.Variables[declaration.Index]
		name = variable.Name
		declared = symbol{kind: symbolGlobal, index: int32(len(compilation.globals)), isExported: variable.Exported}
		compilation.globals = append(compilation.globals, &globalInformation{file: file.index, variable: declaration.Index, name: string(name.Text(file.source))})
	case DeclarationFunctionType:
		functionType := &tree.FunctionTypes[declaration.Index]
		name = functionType.Name
		declared = symbol{kind: symbolFunctionType, index: int32(len(compilation.functionTypes)), isExported: functionType.Exported}
		compilation.functionTypes = append(compilation.functionTypes, &functionTypeInformation{file: file.index, declaration: declaration.Index, name: string(name.Text(file.source))})
	}
	text := name.Text(file.source)
	if isReservedName(text) {
		file.declarations.report(CodeReservedName, "'"+string(text)+"' is a reserved name and cannot be defined", "", name)
		return
	}
	if _, exists := file.scope[string(text)]; exists {
		file.declarations.report(CodeDuplicateName, "'"+string(text)+"' is defined twice in this file", "a name is defined once in a module; functions cannot share a name", name)
		return
	}
	file.scope[string(text)] = declared
}

func (compilation *compilation) declareImport(file *fileInformation, index int) importInformation {
	tree := file.tree
	imported := &tree.Imports[index]
	information := importInformation{name: string(imported.Name.Text(file.source)), target: NoImportTarget, isHost: imported.IsHost}
	if !imported.IsHost {
		information.target = file.file.ImportTargets[index]
		return information
	}
	moduleName, _ := DecodeStringLiteral(imported.Path.Text(file.source), nil)
	information.hostFunctions = make(map[string]int32, imported.Prototypes.Count)
	for offset := uint32(0); offset < imported.Prototypes.Count; offset++ {
		prototypeIndex := imported.Prototypes.Start + offset
		prototype := &tree.Prototypes[prototypeIndex]
		name := string(prototype.Name.Text(file.source))
		if _, exists := information.hostFunctions[name]; exists {
			file.declarations.report(CodeDuplicateName, "the host function '"+name+"' is declared twice in this import", "", prototype.Name)
			continue
		}
		information.hostFunctions[name] = int32(len(compilation.hostFunctions))
		compilation.hostFunctions = append(compilation.hostFunctions, &hostFunctionInformation{
			file:      file.index,
			prototype: prototypeIndex,
			module:    string(moduleName),
			name:      name,
		})
	}
	return information
}

// ───────────────────────────── constants ─────────────────────────────

func (compilation *compilation) resolveConstant(index int32) {
	information := compilation.constants[index]
	information.state = stateResolving
	file := compilation.files[information.file]
	generator := file.declarations
	declaration := &file.tree.Constants[information.declaration]
	constantType := generator.resolveType(declaration.Type, usageConstant)
	if constantType.isValid() {
		information.value = generator.constantExpression(declaration.Value, constantType, "the value of the constant '"+information.name+"'")
	}
	information.state = stateResolved
}

// constantExpression evaluates an expression that must be known at compile time and must have
// the wanted type. The result is the invalid value when it is not.
func (generator *generator) constantExpression(index ExpressionIndex, wanted Type, role string) value {
	return generator.constantExpressionFor(index, wanted, wanted, role)
}

// constantExpressionFor is constantExpression with an expected type for the literals that is
// not the wanted type: the small integer a literal is stored in.
func (generator *generator) constantExpressionFor(index ExpressionIndex, wanted Type, expected Type, role string) value {
	wasConstantOnly := generator.constantOnly
	generator.constantOnly = true
	result := generator.generateExpression(index, expected)
	generator.constantOnly = wasConstantOnly
	span := generator.tree.Expressions[index].Span
	if !result.valueType.isValid() {
		return value{}
	}
	if !result.isConstant {
		generator.report(CodeNotConstant, role+" is not a constant expression", "only literals, constants, size and cast are allowed", span)
		return value{}
	}
	if wanted.isValid() && !generator.expectType(result.valueType, wanted, span, role) {
		return value{}
	}
	return result
}

// ───────────────────────────── signatures and globals ─────────────────────────────

func (compilation *compilation) resolveDeclarations() {
	for index := range compilation.structures {
		compilation.structure(int32(index))
	}
	for index, information := range compilation.constants {
		if information.state == stateUnresolved {
			compilation.resolveConstant(int32(index))
		}
	}
	for _, information := range compilation.globals {
		file := compilation.files[information.file]
		variable := &file.tree.Variables[information.variable]
		information.variableType = file.declarations.resolveType(variable.Type, usageVariable)
	}
	for _, information := range compilation.functionTypes {
		file := compilation.files[information.file]
		declaration := &file.tree.FunctionTypes[information.declaration]
		information.signature = file.declarations.resolveSignature(declaration.Result, declaration.Parameters, true)
	}
	for _, information := range compilation.functions {
		file := compilation.files[information.file]
		declaration := &file.tree.Functions[information.declaration]
		information.signature = file.declarations.resolveSignature(declaration.Result, declaration.Parameters, true)
	}
	for _, information := range compilation.hostFunctions {
		file := compilation.files[information.file]
		prototype := &file.tree.Prototypes[information.prototype]
		information.signature = file.declarations.resolveSignature(prototype.Result, prototype.Parameters, false)
	}
	compilation.checkVectorBoundary()
}

func (generator *generator) resolveSignature(result TypeIndex, parameters Range, checksNames bool) signature {
	compilation := generator.compilation
	resolved := signature{result: generator.resolveType(result, usageResult)}
	resolved.resultTypes = compilation.appendWasmTypes(nil, resolved.result)
	seen := make(map[string]bool, parameters.Count)
	for _, parameter := range generator.tree.ParameterList(parameters) {
		parameterType := generator.resolveType(parameter.Type, usageParameter)
		name := parameter.Name.Text(generator.source)
		switch {
		case !checksNames:
		case isReservedName(name):
			generator.report(CodeReservedName, "'"+string(name)+"' is a reserved name and cannot be the name of a parameter", "", parameter.Name)
		case seen[string(name)]:
			generator.report(CodeDuplicateName, "the parameter '"+string(name)+"' is declared twice", "", parameter.Name)
		default:
			if found, exists := generator.file.scope[string(name)]; exists && found.kind.isTypeName() {
				generator.report(CodeShadowedName, "the parameter '"+string(name)+"' has the name of a type of the file", "the name of a type cannot be hidden; choose another name", parameter.Name)
			}
		}
		seen[string(name)] = true
		resolved.parameters = append(resolved.parameters, parameterInformation{name: parameter.Name, parameterType: parameterType})
		resolved.parameterTypes = compilation.appendWasmTypes(resolved.parameterTypes, parameterType)
	}
	return resolved
}
