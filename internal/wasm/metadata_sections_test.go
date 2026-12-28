package wasm

import (
	"bytes"
	"slices"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
)

func metadataRoundTrip(test *testing.T, module *Module) *Module {
	test.Helper()
	encoded := Encode(module, EncodeOptions{}, nil)
	expectBytes(test, "parallel metadata", Encode(module, EncodeOptions{}, parallel.NewPool(4)), encoded)
	decoded, failure := DecodeModule(encoded)
	if failure != nil {
		test.Fatal(failure)
	}
	expectBytes(test, "stable metadata", Encode(decoded, EncodeOptions{}, nil), encoded)
	return decoded
}

func TestFunctionMetadataEdits(test *testing.T) {
	names := []byte{
		0, 2, 1, 'm',
		1, 10, 3, 0, 1, 'i', 1, 1, 'a', 2, 1, 'b',
		2, 9, 1, 1, 2, 0, 1, 'p', 1, 1, 'x',
		3, 6, 1, 1, 1, 0, 1, 'l',
		42, 2, 255, 254,
	}
	original := &Module{
		Types:          []FunctionType{{Parameters: []ValueType{I32}}},
		Imports:        []Import{{Kind: ExternalFunction}},
		Functions:      []Function{{Locals: []ValueType{I64}, Code: []byte{2, 64, 11}}, {}},
		CustomSections: []CustomSection{{Name: "name", Payload: names}, {Name: "vendor", Payload: []byte{1, 0, 255}}},
	}
	module := metadataRoundTrip(test, original)
	module.Imports = append(module.Imports, Import{Kind: ExternalFunction})
	module.Functions[0], module.Functions[1] = module.Functions[1], module.Functions[0]
	module.Types[0].Parameters = []ValueType{F32, I32}
	module.Functions[1].Locals = []ValueType{F64, I64}
	module.Functions[1].Code = []byte{3, 64, 11, 2, 64, 11}
	changed := metadataRoundTrip(test, module)
	expected := []byte{
		0, 2, 1, 'm',
		1, 10, 3, 0, 1, 'i', 2, 1, 'b', 3, 1, 'a',
		2, 9, 1, 3, 2, 1, 1, 'p', 3, 1, 'x',
		3, 6, 1, 3, 1, 1, 1, 'l',
		42, 2, 255, 254,
	}
	expectBytes(test, "names after insert and reorder", changed.CustomSections[0].Payload, expected)
	expectBytes(test, "input remains unchanged", module.CustomSections[0].Payload, names)
	expectBytes(test, "opaque metadata", changed.CustomSections[1].Payload, []byte{1, 0, 255})
	module.Imports = nil
	module.Functions = module.Functions[:1]
	changed = metadataRoundTrip(test, module)
	expectBytes(test, "after deletion", changed.CustomSections[0].Payload, []byte{
		0, 2, 1, 'm', 1, 4, 1, 0, 1, 'b', 2, 1, 0, 3, 1, 0, 42, 2, 255, 254,
	})
}

func TestMetadataSpaces(test *testing.T) {
	var names, expected []byte
	for _, kind := range []byte{4, 5, 6, 7, 8, 9} {
		names = append(names, kind, 4, 1, 0, 1, 'a')
		expected = append(expected, kind, 4, 1, 1, 1, 'a')
	}
	module := metadataRoundTrip(test, &Module{
		Types:    []FunctionType{{}, {}},
		Tables:   []Table{{Type: TableType{Element: FunctionReference}}},
		Memories: []Memory{{}}, Globals: []Global{{Type: GlobalType{Type: I32}, Initializer: []byte{65, 0}}},
		Elements:       []Element{{Mode: SegmentPassive}, {Mode: SegmentPassive}},
		Data:           []DataSegment{{Mode: SegmentPassive}, {Mode: SegmentPassive}},
		CustomSections: []CustomSection{{Name: "name", Payload: names}},
	})
	slices.Reverse(module.Types)
	slices.Reverse(module.Elements)
	slices.Reverse(module.Data)
	module.Imports = []Import{{Kind: ExternalTable, Table: TableType{Element: FunctionReference}}, {Kind: ExternalGlobal, Global: GlobalType{Type: I32}}, {Kind: ExternalMemory}}
	expectBytes(test, "index spaces", metadataRoundTrip(test, module).CustomSections[0].Payload, expected)
}

func TestBranchHintEdits(test *testing.T) {
	module := metadataRoundTrip(test, &Module{
		Types:          []FunctionType{{}},
		Functions:      []Function{{Code: []byte{65, 0, 4, 64, 11}}},
		CustomSections: []CustomSection{{Name: branchHintSection, Payload: []byte{1, 0, 1, 3, 1, 1}}},
	})
	module.Functions = append([]Function{{}}, module.Functions...)
	module.Functions[1].Locals = []ValueType{I32}
	module.Functions[1].Code = append([]byte{1}, module.Functions[1].Code...)
	changed := metadataRoundTrip(test, module)
	if problems := Validate(changed, "hint", nil); len(problems) != 0 {
		test.Fatal(problems)
	}
	expectBytes(test, "function and byte offset", changed.CustomSections[0].Payload, []byte{1, 1, 1, 6, 1, 1})
	module.Functions[1].Code = nil
	expectBytes(test, "deleted branch", metadataRoundTrip(test, module).CustomSections[0].Payload, []byte{1, 1, 0})
}

func TestMetadataWidthAndPrivateFormat(test *testing.T) {
	malformed := []byte{1, 5, 1, 0, 4, 'x'}
	module := metadataRoundTrip(test, &Module{
		Types: []FunctionType{{}}, Functions: []Function{{}},
		CustomSections: []CustomSection{
			{Name: "name", Payload: []byte{1, 4, 1, 0, 1, 'a'}},
			{Name: "name", Payload: malformed},
			{Name: "private", Payload: []byte{0}},
		},
	})
	module.CustomSections[2].Remap = func(payload []byte, indices MetadataIndices) []byte {
		index, found := indices.Lookup(FunctionNames, uint32(payload[0]))
		if !found {
			return nil
		}
		return []byte{byte(index)}
	}
	module.Functions = append(make([]Function, 128), module.Functions...)
	changed := metadataRoundTrip(test, module)
	expectBytes(test, "LEB width", changed.CustomSections[0].Payload, []byte{1, 5, 1, 128, 1, 1, 'a'})
	expectBytes(test, "malformed metadata", changed.CustomSections[1].Payload, malformed)
	expectBytes(test, "custom mapping", changed.CustomSections[2].Payload, []byte{128})
	if !bytes.Equal(module.CustomSections[2].Payload, []byte{0}) {
		test.Fatal("changed source payload")
	}
}

func TestMetadataRepeatedEdits(test *testing.T) {
	original := &Module{
		Types: []FunctionType{{}},
		Functions: []Function{
			{Identifier: "first", Locals: []ValueType{I64, I32}, LocalNames: []string{"wide", "narrow"}},
			{Identifier: "second"},
		},
	}
	module, failure := DecodeModule(Encode(original, EncodeOptions{Names: true}, nil))
	if failure != nil {
		test.Fatal(failure)
	}
	slices.Reverse(module.Functions)
	module.Functions[1].Locals = []ValueType{I32, I64, I32}
	original.Functions[0].Locals = []ValueType{I32, I64, I32}
	original.Functions[0].LocalNames = []string{"", "wide", "narrow"}
	slices.Reverse(original.Functions)
	for range 2 {
		expected := Encode(original, EncodeOptions{Names: true}, nil)
		expectBytes(test, "rebuilt names", Encode(module, EncodeOptions{}, nil), expected)
		module = metadataRoundTrip(test, module)
		module.Functions = module.Functions[1:]
		original.Functions = original.Functions[1:]
	}
}

func TestMetadataPaddedIndices(test *testing.T) {
	payload := []byte{1, 0x85, 0, 1, 0x80, 0, 1, 'x', 42, 0x81, 0, 99}
	module := metadataRoundTrip(test, &Module{
		Types: []FunctionType{{}}, Functions: []Function{{}},
		CustomSections: []CustomSection{{Name: "name", Payload: payload}},
	})
	expectBytes(test, "untouched padding", module.CustomSections[0].Payload, payload)
	module.Functions = append([]Function{{}}, module.Functions...)
	expectBytes(test, "opaque subsection padding", metadataRoundTrip(test, module).CustomSections[0].Payload, []byte{1, 4, 1, 1, 1, 'x', 42, 0x81, 0, 99})
}
