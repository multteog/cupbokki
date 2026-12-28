package wasm_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
)

func requireEdit(test *testing.T, failure error) {
	test.Helper()
	if failure != nil {
		test.Fatal(failure)
	}
}

func TestSwapIdenticalLocals(test *testing.T) {
	source := `(module (func (export "run") (param $input i32) (result i32)
 (local $left i32) (local $right i32)
 local.get $input local.set $left
 i32.const 3 local.tee $right drop
 local.get $left local.get $right i32.sub))`
	assembled, messages := wat.Assemble([]byte(source), "locals.wat", nil)
	if assembled == nil {
		test.Fatal(messages)
	}
	for _, module := range []*wasm.Module{assembled, editableModule(test, source)} {
		function := &module.Functions[0]
		original := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
		requireEdit(test, function.SwapLocals(0, 1))
		resolved, failure := module.ResolveReferences(nil)
		requireEdit(test, failure)
		expected := []byte{32, 0, 33, 2, 65, 3, 34, 1, 26, 32, 2, 32, 1, 107}
		if !bytes.Equal(resolved.Functions[0].Code, expected) {
			test.Fatalf("wrong local references %x", resolved.Functions[0].Code)
		}
		if module == assembled && !slices.Equal(resolved.Functions[0].LocalNames, []string{"input", "right", "left"}) {
			test.Fatal(resolved.Functions[0].LocalNames)
		}
		encoded := editedBytes(test, module)
		named := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
		restored, failure := wasm.DecodeModule(named)
		requireEdit(test, failure)
		if !bytes.Contains(restored.CustomSections[0].Payload, []byte{1, 5, 'r', 'i', 'g', 'h', 't', 2, 4, 'l', 'e', 'f', 't'}) {
			test.Fatalf("incorrect local names %x", restored.CustomSections[0].Payload)
		}
		verify.Module(test, encoded, "", "assert.equal(exports.run(45),42)")
		requireEdit(test, function.SwapLocals(1, 0))
		if !bytes.Equal(original, wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)) {
			test.Fatal("swap did not invert")
		}
	}
}

func TestBranchTableEdit(test *testing.T) {
	module := editableModule(test, `(module (func (export "run") (param i32) (result i32) (local i32)
 block $outer
   block $inner
     local.get 0 br_table $inner $outer $inner
     unreachable
   end
   i32.const 42 local.set 1
 end
 local.get 1))`)
	function := &module.Functions[0]
	original := wasm.Encode(module, wasm.EncodeOptions{}, nil)
	requireEdit(test, function.WrapBlock(4, 11, wasm.OpBlock, wasm.BlockType{}))
	requireEdit(test, function.WrapBlock(6, 13, wasm.OpLoop, wasm.BlockType{}))
	content := editedBytes(test, module)
	restored, failure := wasm.DecodeModule(content)
	requireEdit(test, failure)
	if !bytes.Contains(restored.Functions[0].Code, []byte{14, 2, 2, 3, 2}) {
		test.Fatalf("wrong table depths %x", restored.Functions[0].Code)
	}
	script := "assert.equal(exports.run(0),42); assert.equal(exports.run(1),0); assert.equal(exports.run(5),42)"
	verify.Module(test, content, "", script)
	printed := wat.Print(module, nil)
	again, messages := wat.Assemble(printed, "branch.wat", nil)
	if again == nil {
		test.Fatal(messages)
	}
	verify.Module(test, wasm.Encode(again, wasm.EncodeOptions{}, nil), "", script)
	requireEdit(test, function.UnwrapBlock(4))
	requireEdit(test, function.UnwrapBlock(4))
	if !bytes.Equal(original, wasm.Encode(module, wasm.EncodeOptions{}, nil)) {
		test.Fatal("unwrapping did not restore original")
	}
}

func TestBranchScopeEdits(test *testing.T) {
	module := editableModule(test, `(module
 (func (export "conditional") (param i32) (result i32)
 block local.get 0 br_if 0 i32.const 7 return end i32.const 42)
 (func (export "exit") br 0 unreachable)
 (func (export "repeat") (param i32) (result i32)
 loop local.get 0 i32.const 1 i32.sub local.tee 0 br_if 0 end local.get 0)
 (func (export "both") (param i32)
 block local.get 0 if br 1 else br 1 end unreachable end))`)
	conditional := &module.Functions[0]
	conditional.Code = append([]byte{2, 64, 3, 64, 32, 0, 13, 0, 11}, conditional.Code[6:]...)
	requireEdit(test, module.Functions[1].WrapBlock(0, 2, wasm.OpBlock, wasm.BlockType{}))
	requireEdit(test, module.Functions[2].WrapBlock(2, 11, wasm.OpBlock, wasm.BlockType{}))
	requireEdit(test, module.Functions[3].WrapBlock(2, 12, wasm.OpLoop, wasm.BlockType{}))
	content := editedBytes(test, module)
	verify.Module(test, content, "", `
 assert.equal(exports.conditional(1),42)
 assert.equal(exports.conditional(0),7)
 exports.exit()
 assert.equal(exports.repeat(3),0)
 exports.both(0)
 exports.both(1)`)
}

func TestRejectBrokenControlEdits(test *testing.T) {
	module := editableModule(test, "(module (func block block br 1 end end))")
	function := &module.Functions[0]
	if function.WrapBlock(1, 2, wasm.OpBlock, wasm.BlockType{}) == nil || function.UnwrapBlock(4) == nil || function.SwapLocals(0, 0) == nil {
		test.Fatal("accepted invalid edit")
	}
	requireEdit(test, function.UnwrapBlock(0))
	if encoded, failure := wasm.EncodeChecked(module, wasm.EncodeOptions{}, nil); encoded != nil || failure == nil {
		test.Fatal("silently redirected branch")
	}
	module = editableModule(test, "(module (func block br 0 end))")
	module.Functions[0].Code = []byte{2, 64, 11, 12, 0}
	if findings := wasm.Validate(module, "scope", nil); len(findings) != 1 || findings[0].Code != wasm.CodeReferenceEdit {
		test.Fatal(findings)
	}
}

func TestDepthAndLocalWidthChanges(test *testing.T) {
	var body wasm.Body
	for range 127 {
		body.OpBlock(wasm.OpBlock, wasm.BlockType{})
	}
	body.OpIndex(wasm.OpBr, 127)
	for range 127 {
		body.Op(wasm.OpEnd)
	}
	body.Op(wasm.OpUnreachable)
	locals := make([]wasm.ValueType, 129)
	for index := range locals {
		locals[index] = wasm.I32
	}
	module := &wasm.Module{
		Types:     []wasm.FunctionType{{}, {Results: []wasm.ValueType{wasm.I32}}},
		Functions: []wasm.Function{{Code: body.Bytes()}, {TypeIndex: 1, Locals: locals, Code: []byte{65, 42, 33, 0, 32, 0}}},
		Exports:   []wasm.Export{{Name: "exit"}, {Name: "read", Index: 1}},
	}
	module.TrackReferences()
	requireEdit(test, module.Functions[0].WrapBlock(254, 256, wasm.OpBlock, wasm.BlockType{}))
	requireEdit(test, module.Functions[1].SwapLocals(0, 128))
	content := editedBytes(test, module)
	restored, failure := wasm.DecodeModule(content)
	requireEdit(test, failure)
	if !bytes.Contains(restored.Functions[0].Code, []byte{12, 128, 1}) || !bytes.Equal(restored.Functions[1].Code, []byte{65, 42, 33, 128, 1, 32, 128, 1}) {
		test.Fatal("wrong depth or local LEB128 width")
	}
	verify.Module(test, content, "", "exports.exit(); assert.equal(exports.read(),42)")
	requireEdit(test, restored.Functions[0].UnwrapBlock(254))
	reduced, failure := restored.ResolveReferences(nil)
	requireEdit(test, failure)
	if !bytes.Equal(reduced.Functions[0].Code, body.Bytes()) {
		test.Fatal("depth did not shrink")
	}
}

func TestBranchMetadataAndMixedTargets(test *testing.T) {
	module := &wasm.Module{
		Types:          []wasm.FunctionType{{}},
		Functions:      []wasm.Function{{Code: []byte{2, 64, 2, 64, 65, 0, 14, 2, 0, 1, 2, 11, 11}}},
		CustomSections: []wasm.CustomSection{{Name: "name", Payload: []byte{3, 9, 1, 0, 2, 0, 1, 'a', 1, 1, 'b'}}},
	}
	module.TrackReferences()
	requireEdit(test, module.Functions[0].WrapBlock(2, 12, wasm.OpBlock, wasm.BlockType{}))
	restored, failure := wasm.DecodeModule(editedBytes(test, module))
	requireEdit(test, failure)
	if !bytes.Contains(restored.Functions[0].Code, []byte{14, 2, 0, 2, 3}) {
		test.Fatal(restored.Functions[0].Code)
	}
	if !bytes.Equal(restored.CustomSections[0].Payload, []byte{3, 9, 1, 0, 2, 0, 1, 'a', 2, 1, 'b'}) {
		test.Fatal(restored.CustomSections[0].Payload)
	}
}

func TestBranchWrapIfAndHints(test *testing.T) {
	module := &wasm.Module{
		Types:          []wasm.FunctionType{{}},
		Functions:      []wasm.Function{{Code: []byte{65, 1, 26, 65, 1, 13, 0, 0}}},
		CustomSections: []wasm.CustomSection{{Name: "metadata.code.branch_hint", Payload: []byte{1, 0, 1, 6, 1, 1}}},
		Exports:        []wasm.Export{{Name: "run"}},
	}
	module.TrackReferences()
	function := &module.Functions[0]
	function.Code = slices.Delete(function.Code, 2, 3)
	requireEdit(test, function.WrapBlock(2, 6, wasm.OpIf, wasm.BlockType{}))
	content := editedBytes(test, module)
	decoded, failure := wasm.DecodeModule(content)
	requireEdit(test, failure)
	if !bytes.Equal(decoded.CustomSections[0].Payload, []byte{1, 0, 1, 7, 1, 1}) {
		test.Fatal(decoded.CustomSections[0].Payload)
	}
	verify.Module(test, content, "", "exports.run()")
}
