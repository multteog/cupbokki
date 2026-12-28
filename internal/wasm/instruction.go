package wasm

// ImmediateKind says what follows an instruction's opcode in the binary format,
// and which index space a text-format name refers to.
type ImmediateKind byte

const (
	ImmediateNone ImmediateKind = iota
	ImmediateBlock
	ImmediateLabel
	ImmediateBranchTable
	ImmediateFunction
	ImmediateCallIndirect
	ImmediateLocal
	ImmediateGlobal
	ImmediateTable
	ImmediateTablePair
	ImmediateElementTable
	ImmediateElement
	ImmediateMemory
	ImmediateMemoryPair
	ImmediateDataMemory
	ImmediateData
	ImmediateMemoryAccess
	ImmediateMemoryAccessLane
	ImmediateLane
	ImmediateI32
	ImmediateI64
	ImmediateF32
	ImmediateF64
	ImmediateBytes16
	ImmediateShuffle
	ImmediateSelectTypes
	ImmediateReferenceType
)

// Instruction is one row of the instruction table.
//
// Parameters and Results give the stack signature when it is fixed (HasSignature true).
// Instructions whose types depend on context (control flow, locals, globals, calls, select,
// drop, table and reference instructions) have HasSignature false.
// NaturalAlignment is the base-2 logarithm of the access width for loads and stores.
// LaneCount is the number of lanes a lane immediate may address (32 for i8x16.shuffle).
// Relaxed marks the relaxed SIMD instructions (0xFD 0x100 to 0x113), which are not part of WebAssembly 2.0.
type Instruction struct {
	Name             string
	Opcode           Opcode
	Immediate        ImmediateKind
	Parameters       []ValueType
	Results          []ValueType
	HasSignature     bool
	NaturalAlignment uint32
	LaneCount        byte
	Relaxed          bool
}

// Decoded is one instruction read back from instruction bytes.
// Only the fields that match Instruction.Immediate are meaningful.
type Decoded struct {
	Opcode      Opcode
	Instruction *Instruction
	Index       uint32
	SecondIndex uint32
	Block       BlockType
	Alignment   uint32
	Offset      uint32
	Lane        byte
	I32         int32
	I64         int64
	F32Bits     uint32
	F64Bits     uint64
	Bytes16     [16]byte
	Labels      []uint32
	Types       []ValueType
	// ReferenceType is the type named by ref.null.
	ReferenceType ValueType
}

// EncodeOptions controls Encode.
type EncodeOptions struct {
	// Names adds a "name" section from Identifier fields if none is present.
	Names bool
}
