package wasm

import (
	"bytes"
	"testing"

	"github.com/multteog/cupbokki/internal/binary"
	"github.com/multteog/cupbokki/internal/parallel"
)

var moduleHeader = []byte{0x00, 0x61, 0x73, 0x6D, 0x01, 0x00, 0x00, 0x00}

func TestEncodeEmptyModule(test *testing.T) {
	expectBytes(test, "empty module", Encode(&Module{}, EncodeOptions{}, nil), moduleHeader)
	expectBytes(test, "empty module with names", Encode(&Module{}, EncodeOptions{Names: true}, nil), moduleHeader)
}

func TestEncodeAddModule(test *testing.T) {
	module := &Module{}
	addFunction(module, "add", FunctionType{Parameters: []ValueType{I32, I32}, Results: []ValueType{I32}}, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpLocalGet, 1)
		body.Op(OpI32Add)
	})
	expected := append([]byte{}, moduleHeader...)
	expected = append(expected,
		0x01, 0x07, 0x01, 0x60, 0x02, 0x7F, 0x7F, 0x01, 0x7F,
		0x03, 0x02, 0x01, 0x00,
		0x07, 0x07, 0x01, 0x03, 'a', 'd', 'd', 0x00, 0x00,
		0x0A, 0x09, 0x01, 0x07, 0x00, 0x20, 0x00, 0x20, 0x01, 0x6A, 0x0B,
	)
	expectBytes(test, "add module", Encode(module, EncodeOptions{}, nil), expected)
}

func TestEncodeMemoryGlobalStartAndData(test *testing.T) {
	module := &Module{
		Types:     []FunctionType{{}},
		Imports:   []Import{{Module: "e", Name: "g", Kind: ExternalGlobal, Global: GlobalType{Type: I64}}},
		Functions: []Function{{TypeIndex: 0}},
		Tables:    []Table{{Type: TableType{Element: ExternalReference, Limits: Limits{Minimum: 1}}}},
		Memories:  []Memory{{Limits: Limits{Minimum: 1, Maximum: 200, HasMaximum: true}}},
		Globals:   []Global{{Type: GlobalType{Type: I32, Mutable: true}, Initializer: constantI32(-2)}},
		Exports:   []Export{{Name: "m", Kind: ExternalMemory, Index: 0}},
		Start:     0,
		HasStart:  true,
		Data:      []DataSegment{{Mode: SegmentActive, Offset: constantI32(8), Bytes: []byte("hi")}},
	}
	expected := append([]byte{}, moduleHeader...)
	expected = append(expected,
		0x01, 0x04, 0x01, 0x60, 0x00, 0x00,
		0x02, 0x08, 0x01, 0x01, 'e', 0x01, 'g', 0x03, 0x7E, 0x00,
		0x03, 0x02, 0x01, 0x00,
		0x04, 0x04, 0x01, 0x6F, 0x00, 0x01,
		0x05, 0x05, 0x01, 0x01, 0x01, 0xC8, 0x01,
		0x06, 0x06, 0x01, 0x7F, 0x01, 0x41, 0x7E, 0x0B,
		0x07, 0x05, 0x01, 0x01, 'm', 0x02, 0x00,
		0x08, 0x01, 0x00,
		0x0A, 0x04, 0x01, 0x02, 0x00, 0x0B,
		0x0B, 0x08, 0x01, 0x00, 0x41, 0x08, 0x0B, 0x02, 'h', 'i',
	)
	expectBytes(test, "module", Encode(module, EncodeOptions{}, nil), expected)
}

func TestEncodeImportKinds(test *testing.T) {
	module := &Module{
		Types: []FunctionType{{}},
		Imports: []Import{
			{Module: "a", Name: "f", Kind: ExternalFunction, TypeIndex: 0},
			{Module: "a", Name: "t", Kind: ExternalTable, Table: TableType{Element: FunctionReference, Limits: Limits{Minimum: 2, Maximum: 3, HasMaximum: true}}},
			{Module: "a", Name: "m", Kind: ExternalMemory, Memory: Limits{Minimum: 1}},
			{Module: "a", Name: "g", Kind: ExternalGlobal, Global: GlobalType{Type: F32, Mutable: true}},
		},
	}
	expected := append([]byte{}, moduleHeader...)
	expected = append(expected,
		0x01, 0x04, 0x01, 0x60, 0x00, 0x00,
		0x02, 0x1E, 0x04,
		0x01, 'a', 0x01, 'f', 0x00, 0x00,
		0x01, 'a', 0x01, 't', 0x01, 0x70, 0x01, 0x02, 0x03,
		0x01, 'a', 0x01, 'm', 0x02, 0x00, 0x01,
		0x01, 'a', 0x01, 'g', 0x03, 0x7D, 0x01,
	)
	expectBytes(test, "imports", Encode(module, EncodeOptions{}, nil), expected)
}

func TestElementForms(test *testing.T) {
	offset := constantI32(1)
	indices := []uint32{5, 6}
	var referenceFunction Body
	referenceFunction.OpIndex(OpRefFunc, 5)
	var nullFunction Body
	nullFunction.OpReferenceType(OpRefNull, FunctionReference)
	var nullExternal Body
	nullExternal.OpReferenceType(OpRefNull, ExternalReference)
	functionExpressions := [][]byte{referenceFunction.Bytes(), nullFunction.Bytes()}
	externalExpressions := [][]byte{nullExternal.Bytes()}

	cases := []struct {
		name     string
		element  Element
		expected []byte
	}{
		{"form 0", Element{Mode: SegmentActive, Offset: offset, FunctionIndices: indices},
			[]byte{0x00, 0x41, 0x01, 0x0B, 0x02, 0x05, 0x06}},
		{"form 0 with type set", Element{Mode: SegmentActive, Offset: offset, Type: FunctionReference, FunctionIndices: indices},
			[]byte{0x00, 0x41, 0x01, 0x0B, 0x02, 0x05, 0x06}},
		{"form 1", Element{Mode: SegmentPassive, Type: FunctionReference, FunctionIndices: indices},
			[]byte{0x01, 0x00, 0x02, 0x05, 0x06}},
		{"form 2", Element{Mode: SegmentActive, TableIndex: 2, Offset: offset, Type: FunctionReference, FunctionIndices: indices},
			[]byte{0x02, 0x02, 0x41, 0x01, 0x0B, 0x00, 0x02, 0x05, 0x06}},
		{"form 3", Element{Mode: SegmentDeclarative, Type: FunctionReference, FunctionIndices: indices},
			[]byte{0x03, 0x00, 0x02, 0x05, 0x06}},
		{"form 4", Element{Mode: SegmentActive, Offset: offset, Type: FunctionReference, UsesExpressions: true, Expressions: functionExpressions},
			[]byte{0x04, 0x41, 0x01, 0x0B, 0x02, 0xD2, 0x05, 0x0B, 0xD0, 0x70, 0x0B}},
		{"form 5", Element{Mode: SegmentPassive, Type: FunctionReference, UsesExpressions: true, Expressions: functionExpressions},
			[]byte{0x05, 0x70, 0x02, 0xD2, 0x05, 0x0B, 0xD0, 0x70, 0x0B}},
		{"form 5 with external references", Element{Mode: SegmentPassive, Type: ExternalReference, UsesExpressions: true, Expressions: externalExpressions},
			[]byte{0x05, 0x6F, 0x01, 0xD0, 0x6F, 0x0B}},
		{"form 6", Element{Mode: SegmentActive, TableIndex: 2, Offset: offset, Type: FunctionReference, UsesExpressions: true, Expressions: functionExpressions},
			[]byte{0x06, 0x02, 0x41, 0x01, 0x0B, 0x70, 0x02, 0xD2, 0x05, 0x0B, 0xD0, 0x70, 0x0B}},
		{"form 6 because table 0 holds external references", Element{Mode: SegmentActive, Offset: offset, Type: ExternalReference, UsesExpressions: true, Expressions: externalExpressions},
			[]byte{0x06, 0x00, 0x41, 0x01, 0x0B, 0x6F, 0x01, 0xD0, 0x6F, 0x0B}},
		{"form 7", Element{Mode: SegmentDeclarative, Type: FunctionReference, UsesExpressions: true, Expressions: functionExpressions[:1]},
			[]byte{0x07, 0x70, 0x01, 0xD2, 0x05, 0x0B}},
		{"empty passive", Element{Mode: SegmentPassive},
			[]byte{0x01, 0x00, 0x00}},
	}
	for _, testCase := range cases {
		var writer binary.Writer
		writeElement(&writer, &testCase.element)
		expectBytes(test, testCase.name, writer.Bytes, testCase.expected)
	}
}

func TestDataSegmentForms(test *testing.T) {
	cases := []struct {
		name     string
		segment  DataSegment
		expected []byte
	}{
		{"active", DataSegment{Mode: SegmentActive, Offset: constantI32(16), Bytes: []byte("hi")}, []byte{0x00, 0x41, 0x10, 0x0B, 0x02, 'h', 'i'}},
		{"passive", DataSegment{Mode: SegmentPassive, Bytes: []byte("hi")}, []byte{0x01, 0x02, 'h', 'i'}},
		{"explicit memory", DataSegment{Mode: SegmentActive, MemoryIndex: 1, Offset: constantI32(16), Bytes: []byte("hi")}, []byte{0x02, 0x01, 0x41, 0x10, 0x0B, 0x02, 'h', 'i'}},
		{"empty", DataSegment{Mode: SegmentPassive}, []byte{0x01, 0x00}},
	}
	for _, testCase := range cases {
		var writer binary.Writer
		writeDataSegment(&writer, &testCase.segment)
		expectBytes(test, testCase.name, writer.Bytes, testCase.expected)
	}
}

func TestDirectSectionBoundaries(t *testing.T) {
	// Check the declared section lengths against independently appended bytes,
	// including multi-byte vector sizes, body prefixes and explicit memories.
	module := &Module{Types: []FunctionType{{}}}
	for i := 0; i < 130; i++ {
		n := []int{0, 1, 125, 126, 127, 128, 16381, 16382, 16383, 16384}[i%10]
		fn := Function{Code: bytes.Repeat([]byte{byte(OpNop)}, n)}
		if i >= 10 {
			for j := 0; j < i; j++ {
				fn.Locals = append(fn.Locals, []ValueType{I32, I64}[j%2])
			}
		}
		module.Functions = append(module.Functions, fn)
		segment := DataSegment{Mode: SegmentActive, MemoryIndex: uint32(i), Offset: constantI32(int32(i)), Bytes: bytes.Repeat([]byte{byte(i)}, n)}
		if i%3 == 0 {
			segment.Mode = SegmentPassive
		}
		module.Data = append(module.Data, segment)
	}
	var expected, vector binary.Writer
	expected.Raw(moduleHeader)
	writeVectorSection(&expected, &vector, sectionType, 1, func(int) { writeFunctionType(&vector, &module.Types[0]) })
	writeVectorSection(&expected, &vector, sectionFunction, len(module.Functions), func(int) { vector.Unsigned(0) })
	writeVectorSection(&expected, &vector, sectionCode, len(module.Functions), func(i int) { vector.Raw(encodeFunctionBody(&module.Functions[i])) })
	writeVectorSection(&expected, &vector, sectionData, len(module.Data), func(i int) { writeDataSegment(&vector, &module.Data[i]) })
	for _, pool := range []*parallel.Pool{nil, parallel.NewPool(8)} {
		if !bytes.Equal(encodeStandardSections(module, pool), expected.Bytes) {
			t.Fatal("section length or offset mismatch")
		}
	}
}

func encodeFunctionBody(function *Function) []byte {
	var writer binary.Writer
	layoutBody(function, 0).write(&writer, function)
	return writer.Bytes
}

func TestFunctionBodyCompressesLocals(test *testing.T) {
	cases := []struct {
		name     string
		function Function
		expected []byte
	}{
		{"no locals, no code", Function{}, []byte{0x02, 0x00, 0x0B}},
		{"runs", Function{Locals: []ValueType{I32, I32, I64, I32, F64, F64, F64}, Code: []byte{0x01}},
			[]byte{0x0B, 0x04, 0x02, 0x7F, 0x01, 0x7E, 0x01, 0x7F, 0x03, 0x7C, 0x01, 0x0B}},
	}
	for _, testCase := range cases {
		expectBytes(test, testCase.name, encodeFunctionBody(&testCase.function), testCase.expected)
	}

	manyLocals := make([]ValueType, 300)
	for position := range manyLocals {
		manyLocals[position] = V128
	}
	longCode := bytes.Repeat([]byte{0x01}, 200)
	expected := append([]byte{0xCD, 0x01, 0x01, 0xAC, 0x02, 0x7B}, longCode...)
	expected = append(expected, 0x0B)
	expectBytes(test, "long run and long code", encodeFunctionBody(&Function{Locals: manyLocals, Code: longCode}), expected)
}

// sectionIdentifiers walks the sections of an encoded module and fails when a size is wrong.
func sectionIdentifiers(test *testing.T, encoded []byte) []byte {
	test.Helper()
	if !bytes.HasPrefix(encoded, moduleHeader) {
		test.Fatal("missing module header")
	}
	var identifiers []byte
	offset := len(moduleHeader)
	for offset < len(encoded) {
		identifiers = append(identifiers, encoded[offset])
		size, next, wellFormed := binary.ReadUnsigned(encoded, offset+1)
		minimal := next-offset-1 == binary.UnsignedLength(size)
		if !wellFormed || !minimal || uint64(len(encoded)-next) < size {
			test.Fatalf("bad section size at offset %d", offset)
		}
		offset = next + int(size)
	}
	return identifiers
}

func TestSectionOrder(test *testing.T) {
	module := &Module{
		Identifier: "everything",
		Types:      []FunctionType{{}},
		Imports:    []Import{{Module: "a", Name: "f", Kind: ExternalFunction}},
		Functions:  []Function{{Identifier: "run", Code: []byte{0xFC, 0x09, 0x00}}},
		Tables:     []Table{{Type: TableType{Element: FunctionReference, Limits: Limits{Minimum: 1}}}},
		Memories:   []Memory{{Limits: Limits{Minimum: 1}}},
		Globals:    []Global{{Type: GlobalType{Type: I32}, Initializer: constantI32(0)}},
		Exports:    []Export{{Name: "run", Kind: ExternalFunction, Index: 1}},
		Start:      1,
		HasStart:   true,
		Elements:   []Element{{Mode: SegmentActive, Offset: constantI32(0), FunctionIndices: []uint32{1}}},
		Data:       []DataSegment{{Mode: SegmentPassive, Bytes: []byte{1}}},
	}
	identifiers := sectionIdentifiers(test, Encode(module, EncodeOptions{Names: true}, nil))
	expectBytes(test, "section order", identifiers, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 10, 11, 0})

	withoutNames := sectionIdentifiers(test, Encode(module, EncodeOptions{}, nil))
	expectBytes(test, "section order without names", withoutNames, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 10, 11})

	// The data count section is only there for functions that name a data segment.
	module.Functions[0].Code = nil
	withoutDataCount := sectionIdentifiers(test, Encode(module, EncodeOptions{}, nil))
	expectBytes(test, "section order without data.drop", withoutDataCount, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
}

func largeModule(functionCount int) *Module {
	module := &Module{Identifier: "large"}
	localKinds := []ValueType{I32, I64, F32, F64, V128}
	for position := 0; position < functionCount; position++ {
		locals := make([]ValueType, position%17)
		for local := range locals {
			locals[local] = localKinds[(local/(1+position%3))%len(localKinds)]
		}
		name := ""
		if position%5 != 0 {
			name = "function_" + string(rune('a'+position%26))
		}
		parameters := make([]ValueType, position%4)
		for parameter := range parameters {
			parameters[parameter] = I32
		}
		functionIndex := addFunction(module, name, FunctionType{Parameters: parameters, Results: []ValueType{I32}}, locals, func(body *Body) {
			body.OpI32(OpI32Const, int32(position))
			for repeat := 0; repeat < position%300; repeat++ {
				body.OpI32(OpI32Const, int32(repeat*position))
				body.Op(OpI32Add)
			}
		})
		module.Exports[len(module.Exports)-1].Name = "export_" + string(rune('0'+position%10)) + "_" + name
		module.Functions[functionIndex].LocalNames = []string{"first", "", "third"}[:position%4%3]
	}
	return module
}

func TestEncodeDoesNotDependOnWorkerCount(test *testing.T) {
	module := largeModule(700)
	options := EncodeOptions{Names: true}
	sequential := Encode(module, options, nil)
	sectionIdentifiers(test, sequential)
	for _, jobs := range []int{1, 2, 8, 64} {
		for round := 0; round < 5; round++ {
			parallelBytes := Encode(module, options, parallel.NewPool(jobs))
			if !bytes.Equal(sequential, parallelBytes) {
				test.Fatalf("%d workers, round %d: output differs from the sequential output", jobs, round)
			}
		}
	}
}

func TestEncodedCodeDecodesBack(test *testing.T) {
	module := largeModule(40)
	for position := range module.Functions {
		code := module.Functions[position].Code
		offset := 0
		for offset < len(code) {
			_, next, wellFormed := Decode(code, offset)
			if !wellFormed {
				test.Fatalf("function %d: malformed at %d", position, offset)
			}
			offset = next
		}
	}
}

func BenchmarkEncode(benchmark *testing.B) {
	module := largeModule(2000)
	pool := parallel.NewPool(0)
	for benchmark.Loop() {
		Encode(module, EncodeOptions{Names: true}, pool)
	}
}
