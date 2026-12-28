// Package wasm holds the in-memory form of a WebAssembly module and turns it into bytes.
//
// Both front ends (internal/wat and internal/bokki) produce a *Module.
// Everything after that (validation, binary encoding, text printing) reads a *Module.
package wasm

// ValueType is the binary code of a value type.
type ValueType byte

const (
	I32               ValueType = 0x7F
	I64               ValueType = 0x7E
	F32               ValueType = 0x7D
	F64               ValueType = 0x7C
	V128              ValueType = 0x7B
	FunctionReference ValueType = 0x70
	ExternalReference ValueType = 0x6F
)

// Name returns the text-format name of the value type.
func (valueType ValueType) Name() string {
	switch valueType {
	case I32:
		return "i32"
	case I64:
		return "i64"
	case F32:
		return "f32"
	case F64:
		return "f64"
	case V128:
		return "v128"
	case FunctionReference:
		return "funcref"
	case ExternalReference:
		return "externref"
	}
	return "unknown"
}

type FunctionType struct {
	origin     *metadataOrigin
	Parameters []ValueType
	Results    []ValueType
}

// Equal reports whether two function types have the same parameters and results.
func (functionType FunctionType) Equal(other FunctionType) bool {
	sameLengths := len(functionType.Parameters) == len(other.Parameters) && len(functionType.Results) == len(other.Results)
	if !sameLengths {
		return false
	}
	for index, parameter := range functionType.Parameters {
		if parameter != other.Parameters[index] {
			return false
		}
	}
	for index, result := range functionType.Results {
		if result != other.Results[index] {
			return false
		}
	}
	return true
}

type Limits struct {
	Minimum    uint32
	Maximum    uint32
	HasMaximum bool
}

type TableType struct {
	Element ValueType
	Limits  Limits
}

type GlobalType struct {
	Type    ValueType
	Mutable bool
}

type ExternalKind byte

const (
	ExternalFunction ExternalKind = 0
	ExternalTable    ExternalKind = 1
	ExternalMemory   ExternalKind = 2
	ExternalGlobal   ExternalKind = 3
)

// Import describes one imported item. Only the field matching Kind is used.
// Identifier is the debug name (without "$"); it may be empty.
type Import struct {
	origin     *metadataOrigin
	Module     string
	Name       string
	Kind       ExternalKind
	TypeIndex  uint32
	Table      TableType
	Memory     Limits
	Global     GlobalType
	Identifier string
}

// Function is one function defined in the module.
// Code holds the instruction bytes of the body WITHOUT the final "end" (0x0B); the encoder adds it.
// Locals lists the local variables after the parameters, one entry per local.
// LocalNames, when not nil, names parameters first and then locals.
type Function struct {
	origin     *metadataOrigin
	edits      *functionEdits
	TypeIndex  uint32
	Locals     []ValueType
	Code       []byte
	Identifier string
	LocalNames []string
}

type Table struct {
	origin     *metadataOrigin
	Type       TableType
	Identifier string
}

type Memory struct {
	origin     *metadataOrigin
	Limits     Limits
	Identifier string
}

// Global is one global defined in the module.
// Initializer holds the instruction bytes of the constant expression WITHOUT the final "end".
type Global struct {
	origin      *metadataOrigin
	Type        GlobalType
	Initializer []byte
	Identifier  string
}

type Export struct {
	origin *metadataOrigin
	Name   string
	Kind   ExternalKind
	Index  uint32
}

type SegmentMode byte

const (
	SegmentActive      SegmentMode = 0
	SegmentPassive     SegmentMode = 1
	SegmentDeclarative SegmentMode = 2
)

// Element is one element segment.
// When UsesExpressions is false the items are FunctionIndices; otherwise each item is a
// constant expression in Expressions (instruction bytes WITHOUT the final "end").
// Offset is used only when Mode is SegmentActive, also WITHOUT the final "end".
type Element struct {
	origin          *metadataOrigin
	Mode            SegmentMode
	TableIndex      uint32
	Offset          []byte
	Type            ValueType
	FunctionIndices []uint32
	Expressions     [][]byte
	UsesExpressions bool
	Identifier      string
}

// DataSegment is one data segment. Offset is used only when Mode is SegmentActive.
type DataSegment struct {
	origin      *metadataOrigin
	Mode        SegmentMode
	MemoryIndex uint32
	Offset      []byte
	Bytes       []byte
	Identifier  string
}

// CustomSection holds opaque metadata. AfterSection is the preceding standard
// section ID, or zero for placement immediately after the module header.
// Entries with the same placement are emitted in slice order.
type CustomSection struct {
	Name                 string
	Payload              []byte
	AfterSection         byte
	sizeWidth, nameWidth int
	source               *metadataLayout
	// Remap overrides automatic handling for a decoded section with a private format.
	// The callback must leave its input unchanged and be safe for concurrent encoding.
	Remap func(payload []byte, indices MetadataIndices) []byte
}

// Module is a whole module. Index spaces follow the specification: imported items come first.
// Function index = (number of imported functions) + position in Functions. The same holds for
// tables, memories and globals.
type Module struct {
	source            *metadataLayout
	Identifier        string
	Types             []FunctionType
	Imports           []Import
	Functions         []Function
	Tables            []Table
	Memories          []Memory
	Globals           []Global
	Exports           []Export
	Start             uint32
	HasStart          bool
	Elements          []Element
	Data              []DataSegment
	CustomSections    []CustomSection
	alternateSections []sectionEncoding
	explicitDataCount bool
}

// ImportCount returns how many imports have the given kind.
func (module *Module) ImportCount(kind ExternalKind) int {
	count := 0
	for index := range module.Imports {
		if module.Imports[index].Kind == kind {
			count++
		}
	}
	return count
}

// TypeIndex returns the index of an equal function type, adding it when it is missing.
// It is NOT safe for concurrent use: call it only from sequential stages.
func (module *Module) TypeIndex(functionType FunctionType) uint32 {
	for index := range module.Types {
		if module.Types[index].Equal(functionType) {
			return uint32(index)
		}
	}
	module.Types = append(module.Types, functionType)
	return uint32(len(module.Types) - 1)
}
