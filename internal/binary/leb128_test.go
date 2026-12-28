package binary

import (
	"bytes"
	"math"
	"testing"
)

func TestUnsignedBytes(test *testing.T) {
	cases := []struct {
		value    uint64
		expected []byte
	}{
		{0, []byte{0x00}},
		{1, []byte{0x01}},
		{127, []byte{0x7F}},
		{128, []byte{0x80, 0x01}},
		{624485, []byte{0xE5, 0x8E, 0x26}},
		{math.MaxUint32, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0x0F}},
		{math.MaxUint64, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x01}},
	}
	for _, item := range cases {
		actual := AppendUnsigned(nil, item.value)
		if !bytes.Equal(actual, item.expected) {
			test.Errorf("AppendUnsigned(%d) = % X, expected % X", item.value, actual, item.expected)
		}
		if length := UnsignedLength(item.value); length != len(item.expected) {
			test.Errorf("UnsignedLength(%d) = %d, expected %d", item.value, length, len(item.expected))
		}
		value, next, wellFormed := ReadUnsigned(append([]byte{0xAA}, actual...), 1)
		if !wellFormed || value != item.value || next != 1+len(actual) {
			test.Errorf("ReadUnsigned of % X = %d, %d, %v", actual, value, next, wellFormed)
		}
	}
}

func TestSignedBytes(test *testing.T) {
	cases := []struct {
		value    int64
		expected []byte
	}{
		{0, []byte{0x00}},
		{1, []byte{0x01}},
		{-1, []byte{0x7F}},
		{63, []byte{0x3F}},
		{64, []byte{0xC0, 0x00}},
		{-64, []byte{0x40}},
		{-65, []byte{0xBF, 0x7F}},
		{-123456, []byte{0xC0, 0xBB, 0x78}},
		{math.MaxInt32, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0x07}},
		{math.MinInt32, []byte{0x80, 0x80, 0x80, 0x80, 0x78}},
		{math.MaxInt64, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00}},
		{math.MinInt64, []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x7F}},
	}
	for _, item := range cases {
		actual := AppendSigned(nil, item.value)
		if !bytes.Equal(actual, item.expected) {
			test.Errorf("AppendSigned(%d) = % X, expected % X", item.value, actual, item.expected)
		}
		value, next, wellFormed := ReadSigned(actual, 0)
		if !wellFormed || value != item.value || next != len(actual) {
			test.Errorf("ReadSigned of % X = %d, %d, %v", actual, value, next, wellFormed)
		}
	}
}

func TestReadRejectsUnfinishedNumbers(test *testing.T) {
	unfinished := [][]byte{{}, {0x80}, {0xFF, 0xFF}, bytes.Repeat([]byte{0x80}, 16)}
	for _, encoded := range unfinished {
		if _, _, wellFormed := ReadUnsigned(encoded, 0); wellFormed {
			test.Errorf("ReadUnsigned accepted % X", encoded)
		}
		if _, _, wellFormed := ReadSigned(encoded, 0); wellFormed {
			test.Errorf("ReadSigned accepted % X", encoded)
		}
	}
}

func TestWriter(test *testing.T) {
	var writer Writer
	writer.Byte(0x01)
	writer.Raw([]byte{0x02, 0x03})
	writer.Unsigned(300)
	writer.Signed(-2)
	writer.Fixed32(0x04030201)
	writer.Fixed64(0x0807060504030201)
	writer.Name("hi")
	writer.Sized([]byte{0xAA})
	expected := []byte{0x01, 0x02, 0x03, 0xAC, 0x02, 0x7E, 0x01, 0x02, 0x03, 0x04, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x02, 'h', 'i', 0x01, 0xAA}
	if !bytes.Equal(writer.Bytes, expected) || writer.Length() != len(expected) {
		test.Fatalf("\nactual   % X\nexpected % X", writer.Bytes, expected)
	}
	writer.Grow(1000)
	if cap(writer.Bytes)-len(writer.Bytes) < 1000 || !bytes.Equal(writer.Bytes, expected) {
		test.Errorf("Grow should make room and keep the bytes")
	}
	writer.Reset()
	if writer.Length() != 0 {
		test.Errorf("Reset should empty the writer")
	}
}
