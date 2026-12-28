package wasm

import (
	"bytes"
	"testing"
)

func namedModule() *Module {
	return &Module{
		Identifier: "m",
		Types:      []FunctionType{{Parameters: []ValueType{I32}}},
		Imports: []Import{
			{Module: "e", Name: "g", Kind: ExternalGlobal, Global: GlobalType{Type: I32}, Identifier: "ignored"},
			{Module: "e", Name: "f", Kind: ExternalFunction, Identifier: "imp"},
		},
		Functions: []Function{
			{Locals: []ValueType{I32, I32}, Identifier: "run", LocalNames: []string{"a", "", "c"}},
			{Identifier: "", LocalNames: []string{""}},
		},
	}
}

func TestNameSectionBytes(test *testing.T) {
	expected := []byte{
		0x00, 0x21, 0x04, 'n', 'a', 'm', 'e',
		0x00, 0x02, 0x01, 'm',
		0x01, 0x0B, 0x02, 0x00, 0x03, 'i', 'm', 'p', 0x01, 0x03, 'r', 'u', 'n',
		0x02, 0x09, 0x01, 0x01, 0x02, 0x00, 0x01, 'a', 0x02, 0x01, 'c',
	}
	encoded := Encode(namedModule(), EncodeOptions{Names: true}, nil)
	if !bytes.HasSuffix(encoded, expected) {
		test.Fatalf("name section:\n  module ends with % X\n  expected        % X", encoded[len(encoded)-len(expected):], expected)
	}
	withoutNames := Encode(namedModule(), EncodeOptions{}, nil)
	expectBytes(test, "module without names", withoutNames, encoded[:len(encoded)-len(expected)])
}

func TestNameSectionIsOmittedWithoutIdentifiers(test *testing.T) {
	module := namedModule()
	module.Identifier = ""
	module.Imports[1].Identifier = ""
	module.Functions[0].Identifier = ""
	module.Functions[0].LocalNames = nil
	expectBytes(test, "module", Encode(module, EncodeOptions{Names: true}, nil), Encode(module, EncodeOptions{}, nil))
}

func TestNameSectionSkipsEmptySubsections(test *testing.T) {
	module := &Module{Types: []FunctionType{{}}, Functions: []Function{{Identifier: "only"}}}
	expected := []byte{0x00, 0x0E, 0x04, 'n', 'a', 'm', 'e', 0x01, 0x07, 0x01, 0x00, 0x04, 'o', 'n', 'l', 'y'}
	encoded := Encode(module, EncodeOptions{Names: true}, nil)
	if !bytes.HasSuffix(encoded, expected) {
		test.Fatalf("module ends with % X", encoded[len(encoded)-len(expected):])
	}
}
