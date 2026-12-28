package wasm

import "testing"

func TestBodyTruncateReusesPrefix(test *testing.T) {
	var body Body
	body.Raw([]byte{1, 2, 3})
	first := &body.Bytes()[0]
	body.Truncate(2)
	body.Raw([]byte{4})
	if &body.Bytes()[0] != first || string(body.Bytes()) != "\x01\x02\x04" {
		test.Fatalf("expected the original prefix and replacement suffix, got %v", body.Bytes())
	}
	body.Truncate(0)
	if body.Length() != 0 {
		test.Fatal("expected an empty body")
	}
}

func TestBodyWritesExactBytes(test *testing.T) {
	cases := []struct {
		name     string
		write    func(body *Body)
		expected []byte
	}{
		{"one byte", func(body *Body) { body.Op(OpI32Add) }, []byte{0x6A}},
		{"0xFC prefix", func(body *Body) { body.Op(OpI64TruncSatF64U) }, []byte{0xFC, 0x07}},
		{"0xFD prefix needing two bytes", func(body *Body) { body.Op(OpI32x4Add) }, []byte{0xFD, 0xAE, 0x01}},
		{"relaxed", func(body *Body) { body.Op(OpF32x4RelaxedMadd) }, []byte{0xFD, 0x85, 0x02}},
		{"index", func(body *Body) { body.OpIndex(OpLocalGet, 128) }, []byte{0x20, 0x80, 0x01}},
		{"call_indirect", func(body *Body) { body.OpIndexPair(OpCallIndirect, 3, 0) }, []byte{0x11, 0x03, 0x00}},
		{"memory.copy", func(body *Body) { body.OpIndexPair(OpMemoryCopy, 0, 0) }, []byte{0xFC, 0x0A, 0x00, 0x00}},
		{"empty block", func(body *Body) { body.OpBlock(OpBlock, BlockType{}) }, []byte{0x02, 0x40}},
		{"value block", func(body *Body) { body.OpBlock(OpIf, BlockType{Kind: BlockValue, Value: I64}) }, []byte{0x04, 0x7E}},
		{"type index block", func(body *Body) { body.OpBlock(OpLoop, BlockType{Kind: BlockTypeIndex, Index: 64}) }, []byte{0x03, 0xC0, 0x00}},
		{"load", func(body *Body) { body.OpMemory(OpI32Load, 2, 16) }, []byte{0x28, 0x02, 0x10}},
		{"lane load", func(body *Body) { body.OpMemoryLane(OpV128Load8Lane, 0, 1, 15) }, []byte{0xFD, 0x54, 0x00, 0x01, 0x0F}},
		{"lane", func(body *Body) { body.OpLane(OpI32x4ExtractLane, 2) }, []byte{0xFD, 0x1B, 0x02}},
		{"typed select", func(body *Body) { body.OpTypes(OpSelectTyped, []ValueType{FunctionReference}) }, []byte{0x1C, 0x01, 0x70}},
		{"ref.null", func(body *Body) { body.OpReferenceType(OpRefNull, ExternalReference) }, []byte{0xD0, 0x6F}},
		{"br_table", func(body *Body) { body.OpBranchTable(OpBrTable, []uint32{0, 1}, 2) }, []byte{0x0E, 0x02, 0x00, 0x01, 0x02}},
		{"i32.const -1", func(body *Body) { body.OpI32(OpI32Const, -1) }, []byte{0x41, 0x7F}},
		{"i32.const 64", func(body *Body) { body.OpI32(OpI32Const, 64) }, []byte{0x41, 0xC0, 0x00}},
		{"i64.const", func(body *Body) { body.OpI64(OpI64Const, -129) }, []byte{0x42, 0xFF, 0x7E}},
		{"f32.const", func(body *Body) { body.OpF32(OpF32Const, 0x3F800000) }, []byte{0x43, 0x00, 0x00, 0x80, 0x3F}},
		{"f64.const", func(body *Body) { body.OpF64(OpF64Const, 0x3FF0000000000000) }, []byte{0x44, 0, 0, 0, 0, 0, 0, 0xF0, 0x3F}},
		{"raw", func(body *Body) { body.Raw([]byte{0x01, 0x01}); body.Op(OpNop) }, []byte{0x01, 0x01, 0x01}},
	}
	for _, testCase := range cases {
		var body Body
		testCase.write(&body)
		expectBytes(test, testCase.name, body.Bytes(), testCase.expected)
		if body.Length() != len(testCase.expected) {
			test.Errorf("%s: Length is %d", testCase.name, body.Length())
		}
		body.Reset()
		if body.Length() != 0 {
			test.Errorf("%s: Reset left %d bytes", testCase.name, body.Length())
		}
	}
}

func TestBodyWritesShuffleBytes(test *testing.T) {
	var body Body
	lanes := [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	body.OpBytes16(OpI8x16Shuffle, lanes)
	expectBytes(test, "shuffle", body.Bytes(), append([]byte{0xFD, 0x0D}, lanes[:]...))
}
