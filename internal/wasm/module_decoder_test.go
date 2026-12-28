package wasm_test

import (
	"bytes"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func TestDecodeModuleRoundTrip(test *testing.T) {
	for index, original := range fuzzSeedModules(test) {
		encoded := wasm.Encode(original, wasm.EncodeOptions{Names: true}, nil)
		decoded, failure := wasm.DecodeModule(encoded)
		if failure != nil {
			test.Fatalf("seed %d: %v", index, failure)
		}
		expected := bytes.Clone(encoded)
		clear(encoded)
		if problems := wasm.Validate(decoded, "decoded", nil); len(problems) != 0 {
			test.Fatalf("seed %d: %v", index, problems)
		}
		if !bytes.Equal(expected, wasm.Encode(decoded, wasm.EncodeOptions{}, nil)) {
			test.Fatalf("seed %d changed after decoding", index)
		}
	}
}

func TestDecodeModuleBoundaries(test *testing.T) {
	header := wasm.Encode(&wasm.Module{}, wasm.EncodeOptions{}, nil)
	for _, suffix := range [][]byte{
		{0, 2, 1, 0xff}, {1, 1, 0, 1, 1, 0}, {5, 1, 0, 4, 1, 0},
		{12, 1, 1}, {3, 2, 1, 0}, {10, 1, 1}, {1, 5, 255, 255, 255, 255, 15},
		{3, 2, 1, 0, 10, 4, 1, 2, 0, 5},
		{3, 2, 1, 0, 10, 5, 1, 3, 0, 11, 11},
		{3, 2, 1, 0, 10, 6, 1, 4, 0, 2, 64, 11},
		{3, 2, 1, 0, 10, 7, 1, 5, 0, 63, 128, 0, 11},
		{3, 2, 1, 0, 10, 7, 1, 5, 0, 252, 9, 0, 11},
		{3, 2, 1, 0, 10, 10, 1, 8, 1, 255, 255, 255, 255, 15, 127, 11},
	} {
		if module, failure := wasm.DecodeModule(append(bytes.Clone(header), suffix...)); failure == nil || module != nil {
			test.Errorf("accepted malformed or oversized input %x", suffix)
		}
	}
	// A syntactically correct start index is checked by the validator.
	module, failure := wasm.DecodeModule(append(header, 8, 2, 128, 0))
	if failure != nil || len(wasm.Validate(module, "start", nil)) == 0 {
		test.Fatalf("wrong rejection stage for unknown start function: %v", failure)
	}
}

func FuzzDecodeModule(fuzz *testing.F) {
	for _, module := range fuzzSeedModules(fuzz) {
		fuzz.Add(wasm.Encode(module, wasm.EncodeOptions{}, nil))
		fuzz.Add(wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil))
	}
	fuzz.Fuzz(func(test *testing.T, content []byte) {
		if len(content) > fuzzLargestInput {
			return
		}
		module, failure := wasm.DecodeModule(content)
		if failure != nil {
			return
		}
		encoded := wasm.Encode(module, wasm.EncodeOptions{}, nil)
		if !bytes.Equal(content, encoded) {
			test.Fatal("original bytes changed")
		}
		if len(wasm.Validate(module, "input", nil)) != 0 {
			return
		}
		restored, failure := wasm.DecodeModule(encoded)
		if failure != nil {
			test.Fatal(failure)
		}
		if !bytes.Equal(encoded, wasm.Encode(restored, wasm.EncodeOptions{}, nil)) {
			test.Fatal("unstable binary round trip")
		}
	})
}
