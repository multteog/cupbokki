package binary

// AppendUnsigned appends an unsigned LEB128 integer.
func AppendUnsigned(destination []byte, value uint64) []byte {
	for value >= 0x80 {
		destination = append(destination, byte(value)|0x80)
		value >>= 7
	}
	return append(destination, byte(value))
}

// UnsignedLength returns how many bytes AppendUnsigned writes for value.
func UnsignedLength(value uint64) int {
	length := 1
	for value >= 0x80 {
		value >>= 7
		length++
	}
	return length
}

// AppendSigned appends a signed LEB128 integer.
func AppendSigned(destination []byte, value int64) []byte {
	for {
		low := byte(value & 0x7F)
		value >>= 7
		signBitSet := low&0x40 != 0
		done := (value == 0 && !signBitSet) || (value == -1 && signBitSet)
		if done {
			return append(destination, low)
		}
		destination = append(destination, low|0x80)
	}
}

// ReadUnsigned reads an unsigned LEB128 integer starting at offset.
// It returns the value, the offset after it, and whether the bytes were well formed.
func ReadUnsigned(bytes []byte, offset int) (uint64, int, bool) {
	var value uint64
	var shift uint
	for offset < len(bytes) && shift < 64 {
		current := bytes[offset]
		offset++
		value |= uint64(current&0x7F) << shift
		if current&0x80 == 0 {
			return value, offset, true
		}
		shift += 7
	}
	return 0, offset, false
}

// ReadSigned reads a signed LEB128 integer starting at offset.
func ReadSigned(bytes []byte, offset int) (int64, int, bool) {
	var value int64
	var shift uint
	for offset < len(bytes) && shift < 70 {
		current := bytes[offset]
		offset++
		value |= int64(current&0x7F) << shift
		shift += 7
		if current&0x80 == 0 {
			if shift < 64 && current&0x40 != 0 {
				value |= -1 << shift
			}
			return value, offset, true
		}
	}
	return 0, offset, false
}
