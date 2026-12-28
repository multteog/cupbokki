package wat

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

func describeTypes(types []wasm.FunctionType) string {
	var description strings.Builder
	for _, functionType := range types {
		description.WriteString("(")
		for _, parameter := range functionType.Parameters {
			description.WriteString(parameter.Name() + " ")
		}
		description.WriteString("->")
		for _, result := range functionType.Results {
			description.WriteString(" " + result.Name())
		}
		description.WriteString(")")
	}
	return description.String()
}

func TestEmptyModules(test *testing.T) {
	for _, source := range []string{"", "(module)", "  ;; nothing\n", "(module $name)", "(; c ;)(module)(; c ;)"} {
		module := mustAssemble(test, source)
		expectBytes(test, source, encode(module), []byte{0, 0x61, 0x73, 0x6D, 1, 0, 0, 0})
	}
	if mustAssemble(test, "(module $name)").Identifier != "name" {
		test.Fatal("the module name was lost")
	}
}

func TestTypeDefinitionsAndUses(test *testing.T) {
	module := mustAssemble(test, `(module
  (type $none (func))
  (type $binary (func (param $left i32) (param i32) (result i32)))
  (type (func (param i64 f32) (param f64) (result v128 funcref) (result externref)))
  (func $a (type $binary))
  (func $b (type 1) (param i32 i32) (result i32))
  (func $c (param i32 i32) (result i32))
  (func $d (type $none))
  (func $e)
  (func $f (param $x i64) (param f32 f64) (result v128) (result funcref externref)))`)
	if describeTypes(module.Types) != "(->)(i32 i32 -> i32)(i64 f32 f64 -> v128 funcref externref)" {
		test.Fatalf("types: %s", describeTypes(module.Types))
	}
	expected := []uint32{1, 1, 1, 0, 0, 2}
	for position, typeIndex := range expected {
		if module.Functions[position].TypeIndex != typeIndex {
			test.Fatalf("function %d has type %d, expected %d", position, module.Functions[position].TypeIndex, typeIndex)
		}
	}
}

// TestImplicitTypesFollowSourceOrder checks the rule of the specification: types that only
// appear as uses are added after all explicit types, in the order of their first use in the text,
// including uses inside function bodies and in fields other than functions.
func TestImplicitTypesFollowSourceOrder(test *testing.T) {
	source := `(module
  (import "m" "early" (func (param v128)))
  (func $first (param f32)
    (block (param i32) (result i64) (unreachable))
    (call_indirect (param f64) (i32.const 0))
    (block (result i32) (i32.const 0)) drop
    (loop (param f32))
    (if (param i64 i64) (i32.const 0) (then) (else)))
  (func $second (result externref)
    (call_indirect (param i32) (result i64) (i32.const 0))
    (call_indirect (type $explicit) (i32.const 0))
    (block (type $explicit) (param funcref)))
  (type $explicit (func (param funcref)))
  (table 1 funcref)
  (type $duplicate (func (param funcref))))`
	expected := "(funcref ->)(funcref ->)(v128 ->)(f32 ->)(i32 -> i64)(f64 ->)(i64 i64 ->)(-> externref)"
	var first []byte
	for _, pool := range []*parallel.Pool{nil, parallel.NewPool(1), parallel.NewPool(8)} {
		module := mustAssembleWith(test, source, pool)
		if describeTypes(module.Types) != expected {
			test.Fatalf("types:\n  actual   %s\n  expected %s", describeTypes(module.Types), expected)
		}
		if first == nil {
			first = encode(module)
		}
		expectBytes(test, "worker count must not matter", encode(module), first)
	}
	module := mustAssemble(test, source)
	var body wasm.Body
	body.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: 4})
	body.Op(wasm.OpUnreachable)
	body.Op(wasm.OpEnd)
	body.OpI32(wasm.OpI32Const, 0)
	body.OpIndexPair(wasm.OpCallIndirect, 5, 0)
	body.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: wasm.BlockValue, Value: wasm.I32})
	body.OpI32(wasm.OpI32Const, 0)
	body.Op(wasm.OpEnd)
	body.Op(wasm.OpDrop)
	body.OpBlock(wasm.OpLoop, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: 3})
	body.Op(wasm.OpEnd)
	body.OpI32(wasm.OpI32Const, 0)
	body.OpBlock(wasm.OpIf, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: 6})
	body.Op(wasm.OpElse)
	body.Op(wasm.OpEnd)
	expectBytes(test, "first body", module.Functions[0].Code, body.Bytes())
	body.Reset()
	body.OpI32(wasm.OpI32Const, 0)
	body.OpIndexPair(wasm.OpCallIndirect, 4, 0)
	body.OpI32(wasm.OpI32Const, 0)
	body.OpIndexPair(wasm.OpCallIndirect, 0, 0)
	body.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: 0})
	body.Op(wasm.OpEnd)
	expectBytes(test, "second body", module.Functions[1].Code, body.Bytes())
}

// TestImplicitTypeIndicesNeedSeveralBytes makes pending block types use a long signed LEB128 index.
func TestImplicitTypeIndicesNeedSeveralBytes(test *testing.T) {
	var source strings.Builder
	source.WriteString("(module\n")
	valueTypes := []string{"i32", "i64", "f32", "f64"}
	const explicitCount = 70
	for index := 0; index < explicitCount; index++ {
		source.WriteString("(type (func (param")
		for digit, rest := 0, index; digit < 4; digit, rest = digit+1, rest/4 {
			source.WriteString(" " + valueTypes[rest%4])
		}
		source.WriteString(")))\n")
	}
	source.WriteString("(func (block (param v128) (result v128 v128) unreachable) (call_indirect (param v128 v128) (i32.const 0))))")
	module := mustAssemble(test, source.String())
	var body wasm.Body
	body.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: explicitCount + 1})
	body.Op(wasm.OpUnreachable)
	body.Op(wasm.OpEnd)
	body.OpI32(wasm.OpI32Const, 0)
	body.OpIndexPair(wasm.OpCallIndirect, explicitCount+2, 0)
	expectBytes(test, "body", module.Functions[0].Code, body.Bytes())
	if module.Functions[0].Code[1] != 0xC7 || module.Functions[0].Code[2] != 0x00 {
		test.Fatalf("the block type index must be a two-byte signed LEB128: % X", module.Functions[0].Code)
	}
	expectRoundTrip(test, module, nil)
}

func TestBlockTypeForms(test *testing.T) {
	prefix := "(module (type $empty (func)) (type $one (func (result i32))) (type $pair (func (param i32) (result i32))) (func "
	check := func(body string, kind wasm.BlockKind, index uint32) {
		test.Helper()
		module := mustAssemble(test, prefix+body+" end))")
		var expected wasm.Body
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: kind, Value: wasm.I32, Index: index})
		expected.Op(wasm.OpEnd)
		expectBytes(test, body, module.Functions[0].Code, expected.Bytes())
	}
	check("block", wasm.BlockEmpty, 0)
	check("block $l", wasm.BlockEmpty, 0)
	check("block (result i32)", wasm.BlockValue, 0)
	check("block (param i32) (result i32)", wasm.BlockTypeIndex, 2)
	check("block (type $pair)", wasm.BlockTypeIndex, 2)
	check("block (type $pair) (param i32) (result i32)", wasm.BlockTypeIndex, 2)
	// An explicit type use stays an index even when a short form exists.
	check("block (type $empty)", wasm.BlockTypeIndex, 0)
	check("block (type 1)", wasm.BlockTypeIndex, 1)
	check("block (type $one) (result i32)", wasm.BlockTypeIndex, 1)
	check("block (param) (result)", wasm.BlockEmpty, 0)
}

func TestLabels(test *testing.T) {
	expectBody(test, `block $a loop $b block $c br $c br $b br $a br 0 br 1 br 2 br 7 end end end`, func(expected *wasm.Body) {
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{})
		expected.OpBlock(wasm.OpLoop, wasm.BlockType{})
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{})
		for _, depth := range []uint32{0, 1, 2, 0, 1, 2, 7} {
			expected.OpIndex(wasm.OpBr, depth)
		}
		expected.Op(wasm.OpEnd)
		expected.Op(wasm.OpEnd)
		expected.Op(wasm.OpEnd)
	})
	// The innermost of two equal names wins; a folded if keeps its label for both branches.
	expectBody(test, `(block $x (block $x (br $x)) (br $x)) (if $y (i32.const 1) (then (br $y)) (else (br_if $y (i32.const 0)) (br_table $y 0 $y)))`, func(expected *wasm.Body) {
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{})
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{})
		expected.OpIndex(wasm.OpBr, 0)
		expected.Op(wasm.OpEnd)
		expected.OpIndex(wasm.OpBr, 0)
		expected.Op(wasm.OpEnd)
		expected.OpI32(wasm.OpI32Const, 1)
		expected.OpBlock(wasm.OpIf, wasm.BlockType{})
		expected.OpIndex(wasm.OpBr, 0)
		expected.Op(wasm.OpElse)
		expected.OpI32(wasm.OpI32Const, 0)
		expected.OpIndex(wasm.OpBrIf, 0)
		expected.OpBranchTable(wasm.OpBrTable, []uint32{0, 0}, 0)
		expected.Op(wasm.OpEnd)
	})
	expectBody(test, `if $l else $l end $l`, func(expected *wasm.Body) {
		expected.OpBlock(wasm.OpIf, wasm.BlockType{})
		expected.Op(wasm.OpElse)
		expected.Op(wasm.OpEnd)
	})
	// Flat blocks may sit inside folded ones and the other way round.
	expectBody(test, `(block block (loop) end) loop (block) end`, func(expected *wasm.Body) {
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{})
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{})
		expected.OpBlock(wasm.OpLoop, wasm.BlockType{})
		expected.Op(wasm.OpEnd)
		expected.Op(wasm.OpEnd)
		expected.Op(wasm.OpEnd)
		expected.OpBlock(wasm.OpLoop, wasm.BlockType{})
		expected.OpBlock(wasm.OpBlock, wasm.BlockType{})
		expected.Op(wasm.OpEnd)
		expected.Op(wasm.OpEnd)
	})
}

func TestFoldedOperandOrder(test *testing.T) {
	expectBody(test, `(i32.store offset=4 (i32.const 1) (i32.add (i32.const 2) (i32.const 3))) (drop (br_table 0 0 (i32.const 9)))`, func(expected *wasm.Body) {
		expected.OpI32(wasm.OpI32Const, 1)
		expected.OpI32(wasm.OpI32Const, 2)
		expected.OpI32(wasm.OpI32Const, 3)
		expected.Op(wasm.OpI32Add)
		expected.OpMemory(wasm.OpI32Store, 2, 4)
		expected.OpI32(wasm.OpI32Const, 9)
		expected.OpBranchTable(wasm.OpBrTable, []uint32{0}, 0)
		expected.Op(wasm.OpDrop)
	})
	expectBody(test, `(if (result i32) (i32.const 1) (i32.eqz) (then (i32.const 2)) (else (i32.const 3))) drop`, func(expected *wasm.Body) {
		expected.OpI32(wasm.OpI32Const, 1)
		expected.Op(wasm.OpI32Eqz)
		expected.OpBlock(wasm.OpIf, wasm.BlockType{Kind: wasm.BlockValue, Value: wasm.I32})
		expected.OpI32(wasm.OpI32Const, 2)
		expected.Op(wasm.OpElse)
		expected.OpI32(wasm.OpI32Const, 3)
		expected.Op(wasm.OpEnd)
		expected.Op(wasm.OpDrop)
	})
}

func TestLocalsAndNames(test *testing.T) {
	module := mustAssemble(test, `(module (func $f (param $a i32) (param i64 f32) (param $d f64) (local i32) (local $x v128) (local funcref externref)
    local.get $a local.get 1 local.set $d local.tee $x local.get 7))`)
	function := &module.Functions[0]
	var expected wasm.Body
	expected.OpIndex(wasm.OpLocalGet, 0)
	expected.OpIndex(wasm.OpLocalGet, 1)
	expected.OpIndex(wasm.OpLocalSet, 3)
	expected.OpIndex(wasm.OpLocalTee, 5)
	expected.OpIndex(wasm.OpLocalGet, 7)
	expectBytes(test, "code", function.Code, expected.Bytes())
	if fmt.Sprint(function.Locals) != fmt.Sprint([]wasm.ValueType{wasm.I32, wasm.V128, wasm.FunctionReference, wasm.ExternalReference}) {
		test.Fatalf("locals: %v", function.Locals)
	}
	if strings.Join(function.LocalNames, ",") != "a,,,d,,x,," || function.Identifier != "f" {
		test.Fatalf("names: %q %q", function.Identifier, function.LocalNames)
	}
	// With an explicit type and no inline parameters, locals are numbered after the type's parameters.
	module = mustAssemble(test, `(module (type $t (func (param i32 i32))) (func (type $t) (local $x i64) local.get $x))`)
	expected.Reset()
	expected.OpIndex(wasm.OpLocalGet, 2)
	expectBytes(test, "code", module.Functions[0].Code, expected.Bytes())
	if mustAssemble(test, "(module (func (param i32) (local i32)))").Functions[0].LocalNames != nil {
		test.Fatal("a function without named locals must have no LocalNames")
	}
}

func TestImportsOfEveryKind(test *testing.T) {
	module := mustAssemble(test, `(module
  (type $t (func (param i32)))
  (import "a" "f" (func $f (type $t)))
  (import "a" "t" (table $t 1 2 externref))
  (import "a" "m" (memory $m 3))
  (import "a" "g" (global $g (mut i64)))
  (func $f2 (export "f2") (export "again") (import "b" "f") (param f32))
  (table $t2 (export "t2") (import "b" "t") 5 funcref)
  (memory $m2 (import "b" "m") 6 7)
  (global $g2 (export "g2") (import "b" "g") f64)
  (import "" "\u{48}i" (func))
  (func $own (call $f2 (f32.const 0)) (call 3))
  (export "own" (func $own))
  (export "m2" (memory $m2)) (export "t" (table 0)) (export "g" (global $g)))`)
	expectedImports := []wasm.Import{
		{Module: "a", Name: "f", Kind: wasm.ExternalFunction, TypeIndex: 0, Identifier: "f"},
		{Module: "a", Name: "t", Kind: wasm.ExternalTable, Table: wasm.TableType{Element: wasm.ExternalReference, Limits: wasm.Limits{Minimum: 1, Maximum: 2, HasMaximum: true}}, Identifier: "t"},
		{Module: "a", Name: "m", Kind: wasm.ExternalMemory, Memory: wasm.Limits{Minimum: 3}, Identifier: "m"},
		{Module: "a", Name: "g", Kind: wasm.ExternalGlobal, Global: wasm.GlobalType{Type: wasm.I64, Mutable: true}, Identifier: "g"},
		{Module: "b", Name: "f", Kind: wasm.ExternalFunction, TypeIndex: 1, Identifier: "f2"},
		{Module: "b", Name: "t", Kind: wasm.ExternalTable, Table: wasm.TableType{Element: wasm.FunctionReference, Limits: wasm.Limits{Minimum: 5}}, Identifier: "t2"},
		{Module: "b", Name: "m", Kind: wasm.ExternalMemory, Memory: wasm.Limits{Minimum: 6, Maximum: 7, HasMaximum: true}, Identifier: "m2"},
		{Module: "b", Name: "g", Kind: wasm.ExternalGlobal, Global: wasm.GlobalType{Type: wasm.F64}, Identifier: "g2"},
		{Module: "", Name: "Hi", Kind: wasm.ExternalFunction, TypeIndex: 2},
	}
	if !slices.EqualFunc(module.Imports, expectedImports, func(actual, expected wasm.Import) bool {
		return actual.Module == expected.Module && actual.Name == expected.Name && actual.Kind == expected.Kind &&
			actual.TypeIndex == expected.TypeIndex && actual.Table == expected.Table && actual.Memory == expected.Memory &&
			actual.Global == expected.Global && actual.Identifier == expected.Identifier
	}) {
		test.Fatalf("imports:\n  actual   %v\n  expected %v", module.Imports, expectedImports)
	}
	expectedExports := []wasm.Export{
		{Name: "f2", Kind: wasm.ExternalFunction, Index: 1}, {Name: "again", Kind: wasm.ExternalFunction, Index: 1},
		{Name: "t2", Kind: wasm.ExternalTable, Index: 1}, {Name: "g2", Kind: wasm.ExternalGlobal, Index: 1},
		{Name: "own", Kind: wasm.ExternalFunction, Index: 3}, {Name: "m2", Kind: wasm.ExternalMemory, Index: 1},
		{Name: "t", Kind: wasm.ExternalTable, Index: 0}, {Name: "g", Kind: wasm.ExternalGlobal, Index: 0},
	}
	if !slices.EqualFunc(module.Exports, expectedExports, func(actual, expected wasm.Export) bool {
		return actual.Name == expected.Name && actual.Kind == expected.Kind && actual.Index == expected.Index
	}) {
		test.Fatalf("exports:\n  actual   %v\n  expected %v", module.Exports, expectedExports)
	}
	if describeTypes(module.Types) != "(i32 ->)(f32 ->)(->)" {
		test.Fatalf("types: %s", describeTypes(module.Types))
	}
	expectRoundTrip(test, module, nil)
}

func TestElementSegmentForms(test *testing.T) {
	module := mustAssemble(test, `(module
  (table $t 10 funcref) (table $u 10 externref)
  (func $f) (func $g)
  (elem (i32.const 1) $f $g)
  (elem $named (offset (i32.const 2)) func $g)
  (elem (table $t) (i32.const 3) func)
  (elem (table 1) (offset i32.const 4) externref (ref.null extern) (item ref.null extern))
  (elem func $f 1)
  (elem funcref (ref.func $f) (item (ref.func $g)) (ref.null func))
  (elem declare func $g)
  (elem declare funcref (ref.func $f))
  (elem externref)
  (elem (table $t) (offset (i32.const 5)) funcref (item ref.func $f))
  (elem)
  (table $inline funcref (elem (ref.func $g) (ref.null func)))
  (func (elem.drop $named) (table.init $u 3 (i32.const 0) (i32.const 0) (i32.const 0))))`)
	offset := func(value int32) []byte {
		var body wasm.Body
		body.OpI32(wasm.OpI32Const, value)
		return body.Bytes()
	}
	nullOf := func(referenceType wasm.ValueType) []byte {
		var body wasm.Body
		body.OpReferenceType(wasm.OpRefNull, referenceType)
		return body.Bytes()
	}
	functionReference := func(index uint32) []byte {
		var body wasm.Body
		body.OpIndex(wasm.OpRefFunc, index)
		return body.Bytes()
	}
	expected := []wasm.Element{
		{Mode: wasm.SegmentActive, Offset: offset(1), Type: wasm.FunctionReference, FunctionIndices: []uint32{0, 1}},
		{Mode: wasm.SegmentActive, Offset: offset(2), Type: wasm.FunctionReference, FunctionIndices: []uint32{1}, Identifier: "named"},
		{Mode: wasm.SegmentActive, Offset: offset(3), Type: wasm.FunctionReference},
		{Mode: wasm.SegmentActive, TableIndex: 1, Offset: offset(4), Type: wasm.ExternalReference, UsesExpressions: true, Expressions: [][]byte{nullOf(wasm.ExternalReference), nullOf(wasm.ExternalReference)}},
		{Mode: wasm.SegmentPassive, Type: wasm.FunctionReference, FunctionIndices: []uint32{0, 1}},
		{Mode: wasm.SegmentPassive, Type: wasm.FunctionReference, UsesExpressions: true, Expressions: [][]byte{functionReference(0), functionReference(1), nullOf(wasm.FunctionReference)}},
		{Mode: wasm.SegmentDeclarative, Type: wasm.FunctionReference, FunctionIndices: []uint32{1}},
		{Mode: wasm.SegmentDeclarative, Type: wasm.FunctionReference, UsesExpressions: true, Expressions: [][]byte{functionReference(0)}},
		{Mode: wasm.SegmentPassive, Type: wasm.ExternalReference, UsesExpressions: true},
		{Mode: wasm.SegmentActive, Offset: offset(5), Type: wasm.FunctionReference, UsesExpressions: true, Expressions: [][]byte{functionReference(0)}},
		{Mode: wasm.SegmentPassive, Type: wasm.FunctionReference},
		{Mode: wasm.SegmentActive, TableIndex: 2, Offset: offset(0), Type: wasm.FunctionReference, UsesExpressions: true, Expressions: [][]byte{functionReference(1), nullOf(wasm.FunctionReference)}},
	}
	if len(module.Elements) != len(expected) {
		test.Fatalf("got %d element segments, expected %d", len(module.Elements), len(expected))
	}
	for position := range expected {
		actual, want := module.Elements[position], expected[position]
		if actual.Mode != want.Mode || actual.TableIndex != want.TableIndex || actual.Type != want.Type ||
			actual.Identifier != want.Identifier || actual.UsesExpressions != want.UsesExpressions ||
			!bytes.Equal(actual.Offset, want.Offset) || !slices.Equal(actual.FunctionIndices, want.FunctionIndices) ||
			!slices.EqualFunc(actual.Expressions, want.Expressions, bytes.Equal) {
			test.Fatalf("element segment %d:\n  actual   %+v\n  expected %+v", position, module.Elements[position], expected[position])
		}
	}
	inlineTable := module.Tables[2].Type
	if inlineTable != (wasm.TableType{Element: wasm.FunctionReference, Limits: wasm.Limits{Minimum: 2, Maximum: 2, HasMaximum: true}}) {
		test.Fatalf("inline table: %+v", inlineTable)
	}
	var body wasm.Body
	body.OpIndex(wasm.OpElemDrop, 1)
	body.OpI32(wasm.OpI32Const, 0)
	body.OpI32(wasm.OpI32Const, 0)
	body.OpI32(wasm.OpI32Const, 0)
	body.OpIndexPair(wasm.OpTableInit, 3, 1)
	expectBytes(test, "body", module.Functions[2].Code, body.Bytes())
	expectRoundTrip(test, module, nil)
}

func TestDataSegmentForms(test *testing.T) {
	module := mustAssemble(test, `(module
  (memory $m 1)
  (data (i32.const 1) "a" "b")
  (data $named (offset (i32.const 2)))
  (data (memory $m) (offset i32.const 3) "\00")
  (data (memory 0) (global.get 0) "x")
  (data "passive")
  (data $empty)
  (global i32 (i32.const 0))
  (func (data.drop $empty) (memory.init $named (i32.const 0) (i32.const 0) (i32.const 0))))`)
	type summary struct {
		mode       wasm.SegmentMode
		offset     string
		bytes      string
		identifier string
	}
	expected := []summary{
		{wasm.SegmentActive, "\x41\x01", "ab", ""},
		{wasm.SegmentActive, "\x41\x02", "", "named"},
		{wasm.SegmentActive, "\x41\x03", "\x00", ""},
		{wasm.SegmentActive, "\x23\x00", "x", ""},
		{wasm.SegmentPassive, "", "passive", ""},
		{wasm.SegmentPassive, "", "", "empty"},
	}
	if len(module.Data) != len(expected) {
		test.Fatalf("got %d data segments", len(module.Data))
	}
	for position, wanted := range expected {
		segment := module.Data[position]
		actual := summary{segment.Mode, string(segment.Offset), string(segment.Bytes), segment.Identifier}
		if actual != wanted || segment.MemoryIndex != 0 {
			test.Fatalf("data segment %d: %+v, expected %+v", position, actual, wanted)
		}
	}
	expectRoundTrip(test, module, nil)
}

func TestInlineMemoryData(test *testing.T) {
	module := mustAssemble(test, `(module (memory $small (export "small") (data "abc" "\00")))`)
	if module.Memories[0].Limits != (wasm.Limits{Minimum: 1, Maximum: 1, HasMaximum: true}) || string(module.Data[0].Bytes) != "abc\x00" {
		test.Fatalf("memory %+v data %+v", module.Memories[0], module.Data[0])
	}
	module = mustAssemble(test, `(module (memory (data)))`)
	if module.Memories[0].Limits != (wasm.Limits{HasMaximum: true}) {
		test.Fatalf("empty inline data: %+v", module.Memories[0])
	}
	module = mustAssemble(test, `(module (memory (data "`+strings.Repeat("x", wasmPageSize)+`" "y")))`)
	if module.Memories[0].Limits.Minimum != 2 || len(module.Data[0].Bytes) != wasmPageSize+1 {
		test.Fatalf("large inline data: %+v", module.Memories[0])
	}
}

func TestGlobalsAndStart(test *testing.T) {
	module := mustAssemble(test, `(module
  (start $main)
  (global $a i32 (i32.const -1))
  (global $b (mut f32) f32.const 1)
  (global funcref (ref.func $main))
  (global externref ref.null extern)
  (global $v v128 (v128.const i64x2 1 2))
  (global $c i32 (global.get $a))
  (func $helper)
  (func $main (global.set $b (f32.const 2)) (drop (global.get $c))))`)
	if !module.HasStart || module.Start != 1 {
		test.Fatalf("start: %v %d", module.HasStart, module.Start)
	}
	expectBytes(test, "a", module.Globals[0].Initializer, []byte{0x41, 0x7F})
	expectBytes(test, "funcref", module.Globals[2].Initializer, []byte{0xD2, 0x01})
	expectBytes(test, "externref", module.Globals[3].Initializer, []byte{0xD0, 0x6F})
	expectBytes(test, "c", module.Globals[5].Initializer, []byte{0x23, 0x00})
	if !module.Globals[1].Type.Mutable || module.Globals[1].Type.Type != wasm.F32 || module.Globals[4].Type.Type != wasm.V128 {
		test.Fatalf("global types: %+v", module.Globals)
	}
	expectRoundTrip(test, module, nil)
}

// TestWorkerCountDoesNotChangeTheResult assembles a large module, in which bodies use implicit
// types in an order that differs from their first use in headers, with different pools.
func TestWorkerCountDoesNotChangeTheResult(test *testing.T) {
	valueTypes := []string{"i32", "i64", "f32", "f64", "v128", "funcref", "externref"}
	var source strings.Builder
	source.WriteString("(module (table 1 funcref)\n")
	const functionCount = 400
	for index := 0; index < functionCount; index++ {
		first := valueTypes[index%7]
		second := valueTypes[(index/7)%7]
		third := valueTypes[(index*5+3)%7]
		source.WriteString(fmt.Sprintf("(func $f%d (param %s) (result %s)\n", index, first, second))
		source.WriteString(fmt.Sprintf("  (block $b (param %s %s) (result %s) unreachable)\n", third, first, second))
		source.WriteString(fmt.Sprintf("  (call_indirect (param %s) (result %s %s) (i32.const 0))\n", second, third, first))
		source.WriteString(fmt.Sprintf("  (loop (param %s %s) (call $f%d) unreachable)\n", second, second, (index*31+7)%functionCount))
		source.WriteString("  unreachable)\n")
	}
	source.WriteString(")")
	reference := mustAssembleWith(test, source.String(), nil)
	referenceBytes := encode(reference)
	referenceText := Print(reference, nil)
	for _, jobs := range []int{1, 2, 3, 8, 16} {
		pool := parallel.NewPool(jobs)
		for repetition := 0; repetition < 5; repetition++ {
			module := mustAssembleWith(test, source.String(), pool)
			if !bytes.Equal(wasm.Encode(module, wasm.EncodeOptions{Names: true}, pool), wasm.Encode(reference, wasm.EncodeOptions{Names: true}, nil)) {
				test.Fatalf("a pool of %d workers produced a different module", jobs)
			}
			if describeTypes(module.Types) != describeTypes(reference.Types) {
				test.Fatalf("a pool of %d workers produced different types", jobs)
			}
			if !bytes.Equal(Print(module, pool), referenceText) {
				test.Fatalf("a pool of %d workers printed different text", jobs)
			}
		}
	}
	again := mustAssembleWith(test, string(referenceText), parallel.NewPool(8))
	expectBytes(test, "round trip", encode(again), referenceBytes)
}

func TestDiagnosticsDoNotDependOnWorkerCount(test *testing.T) {
	var source strings.Builder
	source.WriteString("(module\n")
	for index := 0; index < 200; index++ {
		switch index % 4 {
		case 0:
			source.WriteString("(func (result i32) i32.cons 1)\n")
		case 1:
			source.WriteString("(func (call $missing" + decimal(index) + "))\n")
		case 2:
			source.WriteString("(func (i32.const 99999999999) (block))\n")
		default:
			source.WriteString("(func (param $a i32) (local.get $a))\n")
		}
	}
	source.WriteString(")")
	_, reference := Assemble([]byte(source.String()), "test.wat", nil)
	if len(reference) != 150 {
		test.Fatalf("expected 150 diagnostics, got %d", len(reference))
	}
	for position := 1; position < len(reference); position++ {
		if reference[position].Offset <= reference[position-1].Offset {
			test.Fatal("diagnostics are not sorted by position")
		}
	}
	for repetition := 0; repetition < 5; repetition++ {
		module, diagnostics := Assemble([]byte(source.String()), "test.wat", parallel.NewPool(8))
		if module != nil || describeDiagnostics(diagnostics) != describeDiagnostics(reference) {
			test.Fatal("the diagnostics depend on the number of workers")
		}
	}
}

// TestImplicitTypeNamedByNumber covers type uses that name an implicit type by its index.
// Such functions are encoded after all others, by the sequential stage.
func TestImplicitTypeNamedByNumber(test *testing.T) {
	source := `(module
  (import "m" "f" (func (param i32)))
  (type $explicit (func))
  (func $user (type 2) (local $x f64)
    (local.set $x (f64.const 1))
    (block (type 1) (drop))
    (call_indirect (type 2) (i32.const 0) (i32.const 0))
    (i64.const 0))
  (func $definer (param i32) (result i64) (i64.const 0))
  (table 1 funcref))`
	for _, pool := range []*parallel.Pool{nil, parallel.NewPool(8)} {
		module := mustAssembleWith(test, source, pool)
		if describeTypes(module.Types) != "(->)(i32 ->)(i32 -> i64)" || module.Functions[0].TypeIndex != 2 {
			test.Fatalf("types: %s, function type %d", describeTypes(module.Types), module.Functions[0].TypeIndex)
		}
		var body wasm.Body
		body.OpF64(wasm.OpF64Const, 0x3FF0000000000000)
		body.OpIndex(wasm.OpLocalSet, 1)
		body.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: 1})
		body.Op(wasm.OpDrop)
		body.Op(wasm.OpEnd)
		body.OpI32(wasm.OpI32Const, 0)
		body.OpI32(wasm.OpI32Const, 0)
		body.OpIndexPair(wasm.OpCallIndirect, 2, 0)
		body.OpI64(wasm.OpI64Const, 0)
		expectBytes(test, "body", module.Functions[0].Code, body.Bytes())
	}
	expectFailure(test, "(module (func (param i32)) (func (type 1)))", CodeUnknownType)
	expectFailure(test, "(module (func (param i32)) (func (block (type 1))) (func (call_indirect (type 9))))", CodeUnknownType, CodeUnknownType)
}
