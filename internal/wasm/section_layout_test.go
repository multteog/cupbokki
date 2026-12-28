package wasm

import (
	"bytes"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
)

func TestCustomSectionLayout(test *testing.T) {
	original := append(bytes.Clone(moduleHeader),
		0, 0x84, 0, 0x81, 0, 'x', 0xff,
		1, 1, 0,
		0, 1, 0,
		0, 3, 1, 'x', 0,
		12, 1, 0,
		0, 5, 4, 'n', 'a', 'm', 'e',
		10, 1, 0,
		0, 2, 0, 0xfe,
	)
	input := bytes.Clone(original)
	module, failure := DecodeModule(input)
	if failure != nil {
		test.Fatal(failure)
	}
	clear(input)
	if len(module.CustomSections) != 5 {
		test.Fatal(module.CustomSections)
	}
	for index, expected := range []CustomSection{
		{Name: "x", Payload: []byte{255}},
		{AfterSection: sectionType},
		{AfterSection: sectionType, Name: "x", Payload: []byte{0}},
		{AfterSection: sectionDataCount, Name: "name"},
		{AfterSection: sectionCode, Payload: []byte{254}},
	} {
		actual := module.CustomSections[index]
		if actual.Name != expected.Name || actual.AfterSection != expected.AfterSection || !bytes.Equal(actual.Payload, expected.Payload) {
			test.Fatalf("section %d: %+v", index, actual)
		}
	}
	module.Identifier = "do not duplicate existing names"
	for _, names := range []bool{false, true} {
		encoded := Encode(module, EncodeOptions{Names: names}, nil)
		expectBytes(test, "metadata", encoded, original)
		clear(encoded)
	}
	module.CustomSections[0].Payload[0] = 42
	module.CustomSections[2].Name = "메타데이터"
	module.CustomSections[2].Payload = bytes.Repeat([]byte{0xab}, 256)
	module.Types = append(module.Types, FunctionType{})
	module.Data = []DataSegment{{Mode: SegmentPassive, Bytes: []byte("data")}}
	changed := Encode(module, EncodeOptions{}, nil)
	restored, failure := DecodeModule(changed)
	if failure != nil {
		test.Fatal(failure)
	}
	if len(restored.Types) != 1 || len(restored.Data) != 1 || restored.CustomSections[0].Payload[0] != 42 || restored.CustomSections[2].Name != "메타데이터" || !bytes.Equal(restored.CustomSections[2].Payload, module.CustomSections[2].Payload) {
		test.Fatal("lost edits")
	}
}

func TestAlternativeSectionEncoding(test *testing.T) {
	original := append(bytes.Clone(moduleHeader),
		1, 4, 1, 0x60, 0, 0,
		3, 0x83, 0, 1, 0x80, 0,
		0, 2, 1, 'a',
		10, 8, 1, 6, 2, 1, 0x7f, 1, 0x7f, 0x0b,
	)
	module, failure := DecodeModule(original)
	if failure != nil {
		test.Fatal(failure)
	}
	expectBytes(test, "split locals", Encode(module, EncodeOptions{}, nil), original)
	module.Functions[0].Code = []byte{byte(OpNop)}
	expected := append(bytes.Clone(original[:len(original)-10]), 10, 7, 1, 5, 1, 2, 0x7f, 1, 0x0b)
	expectBytes(test, "modified code", Encode(module, EncodeOptions{}, nil), expected)
}

func TestPreserveDebugNames(test *testing.T) {
	original := Encode(namedModule(), EncodeOptions{Names: true}, nil)
	decoded, failure := DecodeModule(original)
	if failure != nil {
		test.Fatal(failure)
	}
	if len(decoded.CustomSections) != 1 || decoded.CustomSections[0].Name != "name" {
		test.Fatal("missing name section")
	}
	for _, jobs := range []int{1, 4} {
		expectBytes(test, "debug names", Encode(decoded, EncodeOptions{Names: true}, parallel.NewPool(jobs)), original)
	}
	decoded.CustomSections = nil
	expectBytes(test, "removed names", Encode(decoded, EncodeOptions{}, nil), Encode(namedModule(), EncodeOptions{}, nil))
}
