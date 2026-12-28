package wasm_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
)

func editableModule(test *testing.T, source string) *wasm.Module {
	test.Helper()
	original, messages := wat.Assemble([]byte(source), "input.wat", nil)
	if original == nil {
		test.Fatal(messages)
	}
	if problems := wasm.Validate(original, "input", nil); len(problems) > 0 {
		test.Fatal(problems)
	}
	decoded, failure := wasm.DecodeModule(wasm.Encode(original, wasm.EncodeOptions{Names: true}, nil))
	if failure != nil {
		test.Fatal(failure)
	}
	return decoded
}

func editedBytes(test *testing.T, module *wasm.Module) []byte {
	test.Helper()
	pool := parallel.NewPool(4)
	if findings := wasm.Validate(module, "edited", pool); len(findings) > 0 {
		test.Fatal(findings)
	}
	encoded, failure := wasm.EncodeChecked(module, wasm.EncodeOptions{}, pool)
	if failure != nil {
		test.Fatal(failure)
	}
	if !bytes.Equal(encoded, wasm.Encode(module, wasm.EncodeOptions{}, nil)) {
		test.Fatal("non-deterministic reference edits")
	}
	restored, failure := wasm.DecodeModule(encoded)
	if failure != nil {
		test.Fatal(failure)
	}
	if problems := wasm.Validate(restored, "restored", nil); len(problems) > 0 {
		test.Fatal(problems)
	}
	if !bytes.Equal(encoded, wasm.Encode(restored, wasm.EncodeOptions{}, pool)) {
		test.Fatal("second encoding changed references")
	}
	return encoded
}

func TestExecuteEditedReferences(test *testing.T) {
	module := editableModule(test, `(module
 (type $number (func (result i32)))
 (type $void (func))
 (import "host" "read" (func $read (type $number)))
 (import "host" "offset" (global $offset i32))
 (global $value (export "value") (mut i32) (i32.const 0))
 (global $initial (export "initial") i32 (global.get $offset))
 (global $target (export "target") funcref (ref.func $answer))
 (memory (export "memory") 1)
 (table $dispatch (export "table") 2 funcref)
 (table $other 2 funcref)
 (elem (table $dispatch) (offset (global.get $offset)) func $answer)
 (elem (table $other) (offset (i32.const 0)) funcref (ref.func $read))
 (data (global.get $offset) "Q")
 (func $answer (export "answer") (type $number) call $read i32.const 2 i32.add)
 (func $start (type $void) call $answer global.set $value)
 (start $start)
 (func $run (export "run") (type $number) (local i32)
   (block (type $number) (call_indirect $dispatch (type $number) (global.get $offset)))
   local.set 0 local.get 0 global.get $value i32.add)
 (func (export "ref") (result funcref) ref.func $answer))`)
	oldBody := bytes.Clone(module.Functions[2].Code)
	module.Imports = append([]wasm.Import{
		{Kind: wasm.ExternalFunction, Module: "host", Name: "extra", TypeIndex: 1},
		{Kind: wasm.ExternalGlobal, Module: "host", Name: "other", Global: wasm.GlobalType{Type: wasm.I32}},
	}, module.Imports...)
	module.Types[0], module.Types[1] = module.Types[1], module.Types[0]
	module.Functions[0], module.Functions[1] = module.Functions[1], module.Functions[0]
	slices.Reverse(module.Tables)
	slices.Reverse(module.Globals)
	module.Functions[2].Locals = []wasm.ValueType{wasm.I64, wasm.I32}
	module.Exports = append(module.Exports, wasm.Export{Kind: wasm.ExternalFunction, Name: "new", Index: 0})
	encoded := editedBytes(test, module)
	if !bytes.Equal(oldBody, module.Functions[2].Code) {
		test.Fatal("modified input body")
	}
	printed := wat.Print(module, nil)
	reassembled, messages := wat.Assemble(printed, "edited.wat", nil)
	if reassembled == nil {
		test.Fatalf("%s: %v", printed, messages)
	}
	imports := `{host:{read:()=>40,extra:()=>99,offset:1,other:0}}`
	script := `
 assert.equal(exports.answer(),42)
 assert.equal(exports.new(),99)
 assert.equal(exports.value.value,42)
 assert.equal(exports.initial.value,1)
 assert.equal(exports.run(),84)
 assert.equal(exports.ref(),exports.answer)
 assert.equal(exports.target.value,exports.answer)
 assert.equal(exports.table.get(1),exports.answer)
 assert.equal(new Uint8Array(exports.memory.buffer)[1],81)`
	verify.Module(test, encoded, imports, script)
	verify.Module(test, wasm.Encode(reassembled, wasm.EncodeOptions{}, nil), imports, script)
}

func TestExecuteEditedSegments(test *testing.T) {
	module := editableModule(test, `(module
 (type $number (func (result i32)))
 (memory 1)
 (table $a 1 funcref) (table $b 1 funcref)
 (func $first (result i32) i32.const 7)
 (func $second (result i32) i32.const 9)
 (elem $one func $first) (elem $two func $second)
 (data $alpha "A") (data $beta "B")
 (func (export "run") (result i32)
 i32.const 0 i32.const 0 i32.const 1 table.init $a $one
 elem.drop $one
 i32.const 0 i32.const 0 i32.const 1 table.copy $b $a
 i32.const 0 i32.const 0 i32.const 1 memory.init $alpha
 data.drop $alpha
 i32.const 0 call_indirect $b (type $number)
 i32.const 0 i32.load8_u i32.add))`)
	slices.Reverse(module.Data)
	slices.Reverse(module.Elements)
	slices.Reverse(module.Tables)
	slices.Reverse(module.Functions)
	encoded := editedBytes(test, module)
	verify.Module(test, encoded, "", "assert.equal(exports.run(),72)")
}

func TestDeletedReferenceFailsClosed(test *testing.T) {
	for _, item := range []struct {
		name, source string
		remove       func(*wasm.Module)
	}{
		{"call", "(module (func) (func call 0))", func(module *wasm.Module) { module.Functions = module.Functions[1:] }},
		{"export", "(module (func (export \"first\")) (func))", func(module *wasm.Module) { module.Functions = module.Functions[1:] }},
		{"start", "(module (func) (func) (start 0))", func(module *wasm.Module) { module.Functions = module.Functions[1:] }},
		{"local", "(module (func (local i32 i64) local.get 0 drop))", func(module *wasm.Module) { module.Functions[0].Locals = module.Functions[0].Locals[1:] }},
		{"memory", "(module (memory 1) (func memory.size drop))", func(module *wasm.Module) { module.Memories = []wasm.Memory{{}} }},
		{"type", "(module (type (func)) (func (type 0)))", func(module *wasm.Module) { module.Types = nil }},
	} {
		test.Run(item.name, func(test *testing.T) {
			module := editableModule(test, item.source)
			item.remove(module)
			if content, failure := wasm.EncodeChecked(module, wasm.EncodeOptions{}, nil); failure == nil || content != nil {
				test.Fatal("accepted dangling reference")
			}
			if wasm.Encode(module, wasm.EncodeOptions{}, nil) != nil || wat.Print(module, nil) != nil {
				test.Fatal("produced output for dangling reference")
			}
			if findings := wasm.Validate(module, "test", nil); len(findings) != 1 || findings[0].Code != wasm.CodeReferenceEdit {
				test.Fatal(findings)
			}
		})
	}
}

func TestEditAcrossIndexWidths(test *testing.T) {
	module := &wasm.Module{
		Types: []wasm.FunctionType{{Results: []wasm.ValueType{wasm.I32}}},
		Functions: []wasm.Function{
			{Code: []byte{65, 42}},
			{Code: []byte{2, 0, 16, 0, 65, 0, 4, 64, 11, 11}},
		},
		Exports:        []wasm.Export{{Name: "run", Kind: wasm.ExternalFunction, Index: 1}},
		CustomSections: []wasm.CustomSection{{Name: "metadata.code.branch_hint", Payload: []byte{1, 1, 1, 7, 1, 1}}},
	}
	module.TrackReferences()
	module.Types = append(make([]wasm.FunctionType, 64), module.Types...)
	module.Functions = append(make([]wasm.Function, 128), module.Functions...)
	encoded := editedBytes(test, module)
	decoded, failure := wasm.DecodeModule(encoded)
	if failure != nil {
		test.Fatal(failure)
	}
	if !bytes.Equal(decoded.Functions[129].Code, []byte{2, 192, 0, 16, 128, 1, 65, 0, 4, 64, 11, 11}) {
		test.Fatalf("wrong signed block index or call index %x", decoded.Functions[129].Code)
	}
	if !bytes.Equal(decoded.CustomSections[0].Payload, []byte{1, 129, 1, 1, 9, 1, 1}) {
		test.Fatalf("wrong hint %x", decoded.CustomSections[0].Payload)
	}
	verify.Module(test, encoded, "", "assert.equal(exports.run(),42)")
}

func TestAssembledReferenceEdits(test *testing.T) {
	module, messages := wat.Assemble([]byte(`(module
 (func $unused (result i32) i32.const 0)
 (func $target (result i32) i32.const 42)
 (func (export "run") (result i32) call $target))`), "edit.wat", nil)
	if module == nil {
		test.Fatal(messages)
	}
	module.Functions = module.Functions[1:]
	module.Functions = append(module.Functions, wasm.Function{TypeIndex: 0, Code: []byte{16, 0}})
	module.Exports = append(module.Exports, wasm.Export{Name: "extra", Kind: wasm.ExternalFunction, Index: 2})
	verify.Module(test, editedBytes(test, module), "", "assert.equal(exports.run(),42); assert.equal(exports.extra(),42)")
}

func TestEditPaddedOperand(test *testing.T) {
	module := &wasm.Module{
		Types:     []wasm.FunctionType{{}},
		Tables:    []wasm.Table{{Type: wasm.TableType{Element: wasm.FunctionReference}}, {Type: wasm.TableType{Element: wasm.FunctionReference}}},
		Functions: []wasm.Function{{Code: []byte{0, 17, 128, 0, 1}}},
	}
	module.TrackReferences()
	slices.Reverse(module.Tables)
	resolved, failure := module.ResolveReferences(nil)
	if failure != nil {
		test.Fatal(failure)
	}
	if !bytes.Equal(resolved.Functions[0].Code, []byte{0, 17, 128, 0, 0}) {
		test.Fatalf("unchanged operand lost padding %x", resolved.Functions[0].Code)
	}
}
