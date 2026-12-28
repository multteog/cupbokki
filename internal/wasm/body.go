package wasm

import "github.com/multteog/cupbokki/internal/binary"

type BlockKind byte

const (
	BlockEmpty BlockKind = iota
	BlockValue
	BlockTypeIndex
)

// BlockType is the type of a block, loop or if.
type BlockType struct {
	Kind  BlockKind
	Value ValueType
	Index uint32
}

// Body builds the instruction bytes of one function body or constant expression.
// Each Body owns its buffer, so different goroutines may fill different bodies at the same time.
// None of the methods write the final "end" of a function; write "end" only to close block, loop and if.
type Body struct {
	writer binary.Writer
}

// Bytes returns the instruction bytes written so far.
func (body *Body) Bytes() []byte {
	return body.writer.Bytes
}

// Length returns the number of bytes written so far.
func (body *Body) Length() int {
	return len(body.writer.Bytes)
}

// Grow makes room for at least capacity more bytes, so that many are written without allocating again.
func (body *Body) Grow(capacity int) {
	body.writer.Grow(capacity)
}

func (body *Body) Reset() {
	body.writer.Reset()
}

// Truncate discards the suffix after length bytes without copying the prefix.
func (body *Body) Truncate(length int) {
	if length > len(body.writer.Bytes) {
		panic("wasm: cannot extend a body by truncating it")
	}
	body.writer.Bytes = body.writer.Bytes[:length]
}

// Raw appends already encoded instruction bytes (used when inlining).
func (body *Body) Raw(bytes []byte) {
	body.writer.Raw(bytes)
}

func (body *Body) opcode(opcode Opcode) {
	prefix := opcode.Prefix()
	if prefix == 0 {
		body.writer.Byte(byte(opcode))
		return
	}
	body.writer.Byte(prefix)
	body.writer.Unsigned(uint64(opcode.Number()))
}

// Op writes an instruction that has no immediates.
func (body *Body) Op(opcode Opcode) {
	body.opcode(opcode)
}

// OpIndex writes an instruction followed by one index:
// local, global, function, label, table, memory, data or element index.
func (body *Body) OpIndex(opcode Opcode, index uint32) {
	body.opcode(opcode)
	body.writer.Unsigned(uint64(index))
}

// OpIndexPair writes an instruction followed by two indices in binary order,
// for example call_indirect (type, table), memory.copy (destination, source),
// memory.init (data, memory), table.init (element, table), table.copy (destination, source).
func (body *Body) OpIndexPair(opcode Opcode, first uint32, second uint32) {
	body.opcode(opcode)
	body.writer.Unsigned(uint64(first))
	body.writer.Unsigned(uint64(second))
}

// OpBlock writes block, loop or if with its block type.
func (body *Body) OpBlock(opcode Opcode, block BlockType) {
	body.opcode(opcode)
	switch block.Kind {
	case BlockEmpty:
		body.writer.Byte(0x40)
	case BlockValue:
		body.writer.Byte(byte(block.Value))
	case BlockTypeIndex:
		body.writer.Signed(int64(block.Index))
	}
}

// OpMemory writes a load or store. alignment is the base-2 logarithm of the byte alignment.
func (body *Body) OpMemory(opcode Opcode, alignment uint32, offset uint32) {
	body.opcode(opcode)
	body.writer.Unsigned(uint64(alignment))
	body.writer.Unsigned(uint64(offset))
}

// OpMemoryLane writes a SIMD load or store that also names a lane, such as v128.load32_lane.
func (body *Body) OpMemoryLane(opcode Opcode, alignment uint32, offset uint32, lane byte) {
	body.OpMemory(opcode, alignment, offset)
	body.writer.Byte(lane)
}

// OpLane writes a SIMD extract_lane or replace_lane.
func (body *Body) OpLane(opcode Opcode, lane byte) {
	body.opcode(opcode)
	body.writer.Byte(lane)
}

// OpBytes16 writes v128.const or i8x16.shuffle with its sixteen immediate bytes.
func (body *Body) OpBytes16(opcode Opcode, bytes [16]byte) {
	body.opcode(opcode)
	body.writer.Raw(bytes[:])
}

// OpTypes writes the typed select: the instruction followed by a vector of value types.
func (body *Body) OpTypes(opcode Opcode, types []ValueType) {
	body.opcode(opcode)
	body.writer.Unsigned(uint64(len(types)))
	for _, valueType := range types {
		body.writer.Byte(byte(valueType))
	}
}

// OpReferenceType writes ref.null with its reference type.
func (body *Body) OpReferenceType(opcode Opcode, referenceType ValueType) {
	body.opcode(opcode)
	body.writer.Byte(byte(referenceType))
}

// OpBranchTable writes br_table with its labels and default label.
func (body *Body) OpBranchTable(opcode Opcode, labels []uint32, fallback uint32) {
	body.opcode(opcode)
	body.writer.Unsigned(uint64(len(labels)))
	for _, label := range labels {
		body.writer.Unsigned(uint64(label))
	}
	body.writer.Unsigned(uint64(fallback))
}

// OpI32 writes i32.const.
func (body *Body) OpI32(opcode Opcode, value int32) {
	body.opcode(opcode)
	body.writer.Signed(int64(value))
}

// OpI64 writes i64.const.
func (body *Body) OpI64(opcode Opcode, value int64) {
	body.opcode(opcode)
	body.writer.Signed(value)
}

// OpF32 writes f32.const from the raw bits of the value, so NaN payloads survive.
func (body *Body) OpF32(opcode Opcode, bits uint32) {
	body.opcode(opcode)
	body.writer.Fixed32(bits)
}

// OpF64 writes f64.const from the raw bits of the value.
func (body *Body) OpF64(opcode Opcode, bits uint64) {
	body.opcode(opcode)
	body.writer.Fixed64(bits)
}
