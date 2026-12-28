package wat

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

func TestPrintedText(test *testing.T) {
	module := mustAssemble(test, `(module $demo
  (type $binary (func (param i32 i32) (result i32)))
  (import "env" "log" (func $log (param f64)))
  (import "env" "limit" (global $limit (mut i64)))
  (memory $heap 1 16)
  (table $callbacks 2 funcref)
  (global $counter (mut i32) (i32.const -3))
  (global f32 (f32.const -nan:0x1234))
  (func $add (export "add") (type $binary) (param $left i32) (param $right i32) (result i32)
    (local $sum i32) (local f64 f64) (local $flag i64)
    (local.set $sum (i32.add (local.get $left) (local.get $right)))
    (if (result i32) (i32.gt_s (local.get $sum) (i32.const 0))
      (then (block (result i32) (loop $again (br_if $again (i32.const 0))) (local.get $sum)))
      (else (call $log (f64.const 0.1)) (i32.load8_u offset=3 (i32.const 0)))))
  (func (param f32 f32) (result f32 f64)
    (f32.const 0x1p-149) (f64.const inf)
    (i64.store align=4 (i32.const 8) (global.get $limit))
    (v128.const i16x8 1 2 3 4 5 6 7 8) drop)
  (start 2)
  (elem $first (i32.const 0) $add 2)
  (elem declare funcref (ref.func $add) (ref.null func))
  (data $text (i32.const 16) "plain \"quoted\" back\\slash\00\n\ff tail")
  (data "")
  (export "memory" (memory $heap)))`)
	expected := `(module $demo
  (type (;0;) (func (param i32 i32) (result i32)))
  (type (;1;) (func (param f64)))
  (type (;2;) (func (param f32 f32) (result f32 f64)))
  (import "env" "log" (func $log (;0;) (type 1)))
  (import "env" "limit" (global $limit (;0;) (mut i64)))
  (func $add (;1;) (type 0) (param $left i32) (param $right i32) (result i32)
    (local $sum i32)
    (local f64 f64)
    (local $flag i64)
    local.get $left
    local.get $right
    i32.add
    local.set $sum
    local.get $sum
    i32.const 0
    i32.gt_s
    if (result i32)
      block (result i32)
        loop
          i32.const 0
          br_if 0
        end
        local.get $sum
      end
    else
      f64.const 0.1
      call $log
      i32.const 0
      i32.load8_u offset=3
    end
  )
  (func (;2;) (type 2) (param f32 f32) (result f32 f64)
    f32.const 1e-45
    f64.const inf
    i32.const 8
    global.get $limit
    i64.store align=4
    v128.const i32x4 0x00020001 0x00040003 0x00060005 0x00080007
    drop
  )
  (table $callbacks (;0;) 2 funcref)
  (memory $heap (;0;) 1 16)
  (global $counter (;1;) (mut i32) (i32.const -3))
  (global (;2;) f32 (f32.const -nan:0x1234))
  (export "add" (func $add))
  (export "memory" (memory $heap))
  (start 2)
  (elem $first (;0;) (i32.const 0) func $add 2)
  (elem (;1;) declare funcref (ref.func $add) (ref.null func))
  (data $text (;0;) (i32.const 16) "plain \22quoted\22 back\5cslash\00\0a\ff tail")
  (data (;1;) "")
)
`
	actual := string(Print(module, nil))
	if actual != expected {
		test.Fatalf("printed text:\n%s\nexpected:\n%s", actual, expected)
	}
	if string(Print(module, parallel.NewPool(8))) != expected {
		test.Fatal("the printed text depends on the number of workers")
	}
	expectRoundTrip(test, module, nil)
}

func TestPrinterNames(test *testing.T) {
	module := &wasm.Module{
		Identifier: "not valid",
		Types:      []wasm.FunctionType{{Parameters: []wasm.ValueType{wasm.I32, wasm.I32, wasm.I32}}},
		Imports:    []wasm.Import{{Module: "m", Name: "n", Kind: wasm.ExternalFunction, Identifier: "same"}},
		Functions: []wasm.Function{
			{Identifier: "same", Locals: []wasm.ValueType{wasm.I64, wasm.I64}, LocalNames: []string{"x", "x", "has space", "", "x_1", "ignored", "ignored"}},
			{Identifier: "same_1"},
			{Identifier: "same"},
			{Identifier: "한글"},
			{Identifier: ""},
		},
	}
	var body wasm.Body
	for local := uint32(0); local < 6; local++ {
		body.OpIndex(wasm.OpLocalGet, local)
	}
	for function := uint32(0); function < 7; function++ {
		body.OpIndex(wasm.OpCall, function)
	}
	module.Functions[0].Code = body.Bytes()
	text := string(Print(module, nil))
	for _, wanted := range []string{
		"(module\n",
		`(func $same (;0;) (type 0))`,
		"(func $same_1 (;1;) (type 0) (param $x i32) (param $x_1 i32) (param i32)\n    (local i64)\n    (local $x_1_1 i64)\n",
		"local.get $x\n    local.get $x_1\n    local.get 2\n    local.get 3\n    local.get $x_1_1\n    local.get 5\n",
		"call $same\n    call $same_1\n    call $same_1_1\n    call $same_2\n    call 4\n    call 5\n    call 6\n",
		"(func $same_1_1 (;2;)", "(func $same_2 (;3;)", "(func (;4;)", "(func (;5;)",
	} {
		if !strings.Contains(text, wanted) {
			test.Fatalf("the text lacks %q:\n%s", wanted, text)
		}
	}
	expectRoundTrip(test, module, nil)
}

func TestPrinterMarksMalformedCode(test *testing.T) {
	module := &wasm.Module{
		Types:     []wasm.FunctionType{{}},
		Functions: []wasm.Function{{Code: []byte{0x01, 0x02, 0x40, 0x41}}, {Code: []byte{0x0B, 0x0B, 0x05, 0x01, 0xFF}}, {TypeIndex: 9, LocalNames: []string{"a"}, Locals: []wasm.ValueType{wasm.I32}}},
		Globals:   []wasm.Global{{Type: wasm.GlobalType{Type: wasm.I32}, Initializer: []byte{0x41}}, {Type: wasm.GlobalType{Type: wasm.I32}, Initializer: []byte{0x41, 0x01, 0x41, 0x02, 0x6A}}, {Type: wasm.GlobalType{Type: wasm.I32}}},
		Memories:  []wasm.Memory{{}},
		Data:      []wasm.DataSegment{{Offset: []byte{0x41, 0x01, 0x41, 0x02, 0x6A}}, {Offset: nil}, {Offset: []byte{0x02, 0x40}}},
	}
	text := string(Print(module, nil))
	for _, wanted := range []string{
		"    nop\n    block\n      (; malformed instruction bytes at offset 3 ;)\n  )\n",
		"    end\n    end\n    else\n      nop\n      (; malformed instruction bytes at offset 4 ;)\n",
		"(func (;2;) (type 9)\n    (local i32)\n  )",
		"(global (;0;) i32 (; malformed instruction bytes at offset 0 ;))",
		"(global (;1;) i32 i32.const 1 i32.const 2 i32.add)",
		"(global (;2;) i32)",
		"(data (;0;) (offset i32.const 1 i32.const 2 i32.add) \"\")",
		"(data (;1;) (offset) \"\")",
		"(data (;2;) (offset block) \"\")",
	} {
		if !strings.Contains(text, wanted) {
			test.Fatalf("the text lacks %q:\n%s", wanted, text)
		}
	}
}

// TestRoundTripOfHandBuiltModule checks the invariant on shapes the assembler does not produce
// from ordinary text, such as constant expressions with several instructions.
func TestRoundTripOfHandBuiltModule(test *testing.T) {
	constant := func(value int32) []byte {
		var body wasm.Body
		body.OpI32(wasm.OpI32Const, value)
		return body.Bytes()
	}
	sum := append(append(constant(1), constant(2)...), byte(wasm.OpI32Add))
	var code wasm.Body
	code.OpBlock(wasm.OpBlock, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: 0})
	code.OpMemory(wasm.OpI32Load, 0, 0xFFFFFFFF)
	code.OpMemory(wasm.OpI64Store, 3, 1)
	code.OpMemoryLane(wasm.OpV128Load64Lane, 2, 7, 1)
	code.OpIndex(wasm.OpMemorySize, 0)
	code.OpIndexPair(wasm.OpMemoryCopy, 0, 0)
	code.OpIndexPair(wasm.OpMemoryInit, 1, 0)
	code.OpIndexPair(wasm.OpTableInit, 2, 1)
	code.OpIndexPair(wasm.OpTableCopy, 1, 0)
	code.OpIndexPair(wasm.OpCallIndirect, 1, 1)
	code.OpIndexPair(wasm.OpCallIndirect, 0, 0)
	code.OpTypes(wasm.OpSelectTyped, nil)
	code.OpTypes(wasm.OpSelectTyped, []wasm.ValueType{wasm.V128, wasm.FunctionReference})
	code.OpBranchTable(wasm.OpBrTable, []uint32{0, 1, 300}, 2)
	code.OpI32(wasm.OpI32Const, -2147483648)
	code.OpI64(wasm.OpI64Const, -9223372036854775808)
	code.OpF32(wasm.OpF32Const, 0xFFC00001)
	code.OpF64(wasm.OpF64Const, 0x7FF0000000000001)
	code.OpF64(wasm.OpF64Const, 0x8000000000000000)
	code.OpBytes16(wasm.OpV128Const, [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 255})
	code.OpBytes16(wasm.OpI8x16Shuffle, [16]byte{31, 0, 255})
	code.OpReferenceType(wasm.OpRefNull, wasm.ExternalReference)
	code.Op(wasm.OpEnd)
	module := &wasm.Module{
		Types:    []wasm.FunctionType{{}, {Parameters: []wasm.ValueType{wasm.ExternalReference}, Results: []wasm.ValueType{wasm.I32, wasm.V128}}},
		Imports:  []wasm.Import{{Module: "", Name: "\x00\"\\\n", Kind: wasm.ExternalTable, Table: wasm.TableType{Element: wasm.ExternalReference, Limits: wasm.Limits{Minimum: 0, Maximum: 4294967295, HasMaximum: true}}}},
		Tables:   []wasm.Table{{Type: wasm.TableType{Element: wasm.FunctionReference, Limits: wasm.Limits{Minimum: 3}}}},
		Memories: []wasm.Memory{{Limits: wasm.Limits{Minimum: 1, Maximum: 65536, HasMaximum: true}}},
		Globals:  []wasm.Global{{Type: wasm.GlobalType{Type: wasm.I32}, Initializer: sum}, {Type: wasm.GlobalType{Type: wasm.I32, Mutable: true}}},
		Functions: []wasm.Function{
			{TypeIndex: 1, Locals: []wasm.ValueType{wasm.I32, wasm.I32, wasm.F64, wasm.I32}, Code: code.Bytes(), LocalNames: []string{"", "second"}},
		},
		Exports: []wasm.Export{{Name: "", Kind: wasm.ExternalGlobal, Index: 1}, {Name: "유니코드 \u2603", Kind: wasm.ExternalTable, Index: 1}},
		Elements: []wasm.Element{
			{Mode: wasm.SegmentActive, Offset: sum, FunctionIndices: []uint32{0}},
			{Mode: wasm.SegmentActive, TableIndex: 1, Offset: constant(0), UsesExpressions: true, Expressions: [][]byte{{0xD2, 0x00}, {}, {0xD0, 0x70}}},
			{Mode: wasm.SegmentActive, TableIndex: 0, Offset: constant(0), Type: wasm.ExternalReference, UsesExpressions: true},
			{Mode: wasm.SegmentPassive, Type: wasm.ExternalReference, UsesExpressions: true, Expressions: [][]byte{{0xD0, 0x6F}}},
			{Mode: wasm.SegmentDeclarative, FunctionIndices: []uint32{0, 0}},
			{Mode: wasm.SegmentPassive, Type: wasm.FunctionReference},
		},
		Data: []wasm.DataSegment{{Mode: wasm.SegmentActive, Offset: sum, Bytes: []byte{0, 1, 2, 255}}, {Mode: wasm.SegmentPassive}, {Mode: wasm.SegmentActive, MemoryIndex: 3, Offset: constant(5), Bytes: []byte("x")}},
	}
	expectRoundTrip(test, module, nil)
	expectRoundTrip(test, module, parallel.NewPool(8))
}
