// Package binary writes and reads the primitive encodings of the WebAssembly binary format.
package binary

import "slices"

// Writer appends bytes to a growing buffer.
type Writer struct {
	Bytes []byte
}

func (writer *Writer) Reset() {
	writer.Bytes = writer.Bytes[:0]
}

// Grow makes room for at least capacity more bytes.
func (writer *Writer) Grow(capacity int) {
	writer.Bytes = slices.Grow(writer.Bytes, capacity)
}

func (writer *Writer) Length() int {
	return len(writer.Bytes)
}

func (writer *Writer) Byte(value byte) {
	writer.Bytes = append(writer.Bytes, value)
}

func (writer *Writer) Raw(bytes []byte) {
	writer.Bytes = append(writer.Bytes, bytes...)
}

// Unsigned writes an unsigned LEB128 integer.
func (writer *Writer) Unsigned(value uint64) {
	writer.Bytes = AppendUnsigned(writer.Bytes, value)
}

// Signed writes a signed LEB128 integer.
func (writer *Writer) Signed(value int64) {
	writer.Bytes = AppendSigned(writer.Bytes, value)
}

// Fixed32 writes four bytes in little-endian order.
func (writer *Writer) Fixed32(value uint32) {
	writer.Bytes = append(writer.Bytes, byte(value), byte(value>>8), byte(value>>16), byte(value>>24))
}

// Fixed64 writes eight bytes in little-endian order.
func (writer *Writer) Fixed64(value uint64) {
	writer.Fixed32(uint32(value))
	writer.Fixed32(uint32(value >> 32))
}

// Name writes a byte count followed by the UTF-8 bytes of the text.
func (writer *Writer) Name(text string) {
	writer.Unsigned(uint64(len(text)))
	writer.Bytes = append(writer.Bytes, text...)
}

// Sized writes a byte count followed by the bytes.
func (writer *Writer) Sized(bytes []byte) {
	writer.Unsigned(uint64(len(bytes)))
	writer.Bytes = append(writer.Bytes, bytes...)
}
