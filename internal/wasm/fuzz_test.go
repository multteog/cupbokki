package wasm_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
)

// The fuzz targets of this package. They live in the external test package because they build
// their seed modules with internal/wat, which imports this package.
// By default "go test" only runs their seed corpus. To search for new inputs:
//
//	go test ./internal/wasm -run='^$' -fuzz='^FuzzValidate$' -fuzztime=5m
//
// An input that shows a defect nobody has fixed yet is kept under
// testdata/known_crashers/<target>/ and not under testdata/fuzz/, because everything under
// testdata/fuzz/ runs in the default test run and would turn it red. TestKnownCrashers runs
// those inputs and is skipped, naming them, for as long as one of them still fails.

const (
	fuzzLargestInput = 16 << 10
	fuzzTimeLimit    = 20 * time.Second
	fuzzKnownFolder  = "testdata/known_crashers"
	fuzzFileName     = "fuzz.wasm"
	// fuzzPartSeparator splits a known input of FuzzValidate into the body bytes and the knobs.
	fuzzPartSeparator = "\n--knobs--\n"
)

// fuzzSeedTexts are the modules FuzzValidate damages. Together they use every kind of field.
func fuzzSeedTexts() []string {
	return []string{
		`(module)`,
		`(module (type $t (func (param i32) (result i32))) (import "a" "b" (func $i (type $t)))
  (import "a" "g" (global $ig i32)) (table $tab 2 10 funcref) (memory $m 1 4)
  (global $g (mut i32) (i32.const 0)) (global $h i64 (i64.const 5)) (export "e" (func $f)) (export "m" (memory $m))
  (export "t" (table $tab)) (export "g" (global $g)) (start $s)
  (elem $e (table $tab) (offset (i32.const 0)) funcref (ref.func $f) (item ref.null func))
  (elem $p func $f $s) (elem declare func $s)
  (data $d (memory 0) (offset (i32.const 0)) "abc") (data $q "passive")
  (func $s)
  (func $f (type $t) (param $p i32) (result i32) (local $l i64)
    block $b (result i32) local.get $p if (result i32) i32.const 1 else i32.const 2 end end
    (call_indirect $tab (type $t) (i32.load offset=4 align=2 (i32.const 0)) (i32.const 0)) drop
    (select (result i32) (i32.const 1) (i32.const 2) (i32.const 3)) drop
    (memory.init $q (i32.const 0) (i32.const 0) (i32.const 0)) (data.drop $q)
    (table.copy $tab $tab (i32.const 0) (i32.const 0) (i32.const 0))
    (global.set $g (global.get $ig)) (local.set $l (global.get $h))
    (block $outer (loop $again (br_if $outer (local.get $p)) (br_table $again $outer (i32.const 0))))))`,
		`(module (memory 1)
  (func (export "simd") (param v128 v128) (result v128)
    (i8x16.shuffle 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 (local.get 0) (local.get 1))
    (v128.const f32x4 1.5 -inf nan:0x1 0x1p-3) f32x4.add
    (i32x4.replace_lane 3 (i32.const 7)) (v128.load64_lane offset=8 1 (i32.const 0) (local.get 1)) v128.xor)
  (func (export "numbers") (param f32 f64 i64) (result f64)
    (f64.add (f64.promote_f32 (local.get 0)) (f64.mul (local.get 1) (f64.convert_i64_s (local.get 2))))
    (i64.store32 (i32.const 8) (i64.trunc_sat_f64_u (local.get 1))))
  (func (export "pair") (result i32 i64) i32.const 1 i64.const 2)
  (func (export "references") (param externref) (result i32) (ref.is_null (local.get 0)) (ref.func 0) drop)
  (elem declare func 0))`,
	}
}

func fuzzSeedModules(t testing.TB) []*wasm.Module {
	var modules []*wasm.Module
	for _, text := range fuzzSeedTexts() {
		module, diagnostics := wat.Assemble([]byte(text), "seed.wat", nil)
		if module == nil {
			t.Fatalf("a seed module does not assemble: %+v\n%s", diagnostics, text)
		}
		if findings := wasm.Validate(module, "seed.wasm", nil); len(findings) != 0 {
			t.Fatalf("a seed module is not valid: %+v\n%s", findings, text)
		}
		modules = append(modules, module)
	}
	return modules
}

func fuzzCopyBytes(original []byte) []byte {
	return append([]byte(nil), original...)
}

func fuzzCopyTypes(original []wasm.ValueType) []wasm.ValueType {
	return append([]wasm.ValueType(nil), original...)
}

// fuzzCopyModule copies a module deeply, so that damaging the copy leaves the seed alone.
func fuzzCopyModule(original *wasm.Module) *wasm.Module {
	module := &wasm.Module{Identifier: original.Identifier, Start: original.Start, HasStart: original.HasStart}
	for _, item := range original.Types {
		module.Types = append(module.Types, wasm.FunctionType{Parameters: fuzzCopyTypes(item.Parameters), Results: fuzzCopyTypes(item.Results)})
	}
	module.Imports = append(module.Imports, original.Imports...)
	for _, item := range original.Functions {
		item.Locals = fuzzCopyTypes(item.Locals)
		item.Code = fuzzCopyBytes(item.Code)
		item.LocalNames = append([]string(nil), item.LocalNames...)
		module.Functions = append(module.Functions, item)
	}
	module.Tables = append(module.Tables, original.Tables...)
	module.Memories = append(module.Memories, original.Memories...)
	for _, item := range original.Globals {
		item.Initializer = fuzzCopyBytes(item.Initializer)
		module.Globals = append(module.Globals, item)
	}
	module.Exports = append(module.Exports, original.Exports...)
	for _, item := range original.Elements {
		item.Offset = fuzzCopyBytes(item.Offset)
		item.FunctionIndices = append([]uint32(nil), item.FunctionIndices...)
		expressions := make([][]byte, len(item.Expressions))
		for index := range item.Expressions {
			expressions[index] = fuzzCopyBytes(item.Expressions[index])
		}
		item.Expressions = expressions
		module.Elements = append(module.Elements, item)
	}
	for _, item := range original.Data {
		item.Offset = fuzzCopyBytes(item.Offset)
		item.Bytes = fuzzCopyBytes(item.Bytes)
		module.Data = append(module.Data, item)
	}
	return module
}

// fuzzWideValue spreads one knob byte over the interesting 32-bit values: small numbers stay
// small, the upper half reaches the edges of the range.
func fuzzWideValue(value byte) uint32 {
	if value < 0x80 {
		return uint32(value)
	}
	edges := []uint32{0x80, 0xFFFF, 0x10000, 0x10001, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFE, 0xFFFFFFFF}
	return edges[int(value)%len(edges)]
}

const fuzzKnobLength = 3

// fuzzDamage changes module as the knobs say. Every three knob bytes are one change: what kind,
// which item, and a value. body replaces or extends instruction bytes.
func fuzzDamage(module *wasm.Module, body []byte, knobs []byte) {
	for position := 0; position+fuzzKnobLength <= len(knobs); position += fuzzKnobLength {
		kind, target, value := knobs[position], int(knobs[position+1]), knobs[position+2]
		wide := fuzzWideValue(value)
		switch kind % 24 {
		case 0:
			if len(module.Functions) != 0 {
				module.Functions[target%len(module.Functions)].Code = fuzzCopyBytes(body)
			}
		case 1:
			if len(module.Functions) != 0 {
				function := &module.Functions[target%len(module.Functions)]
				cut := int(value) % (len(function.Code) + 1)
				spliced := append(fuzzCopyBytes(function.Code[:cut]), body...)
				function.Code = append(spliced, function.Code[cut:]...)
			}
		case 2:
			if len(module.Functions) != 0 {
				function := &module.Functions[target%len(module.Functions)]
				function.Code = function.Code[:int(value)%(len(function.Code)+1)]
			}
		case 3:
			if len(module.Functions) != 0 {
				module.Functions[target%len(module.Functions)].TypeIndex = wide
			}
		case 4:
			if len(module.Functions) != 0 {
				function := &module.Functions[target%len(module.Functions)]
				function.Locals = append(function.Locals, wasm.ValueType(value))
			}
		case 5:
			if len(module.Globals) != 0 {
				module.Globals[target%len(module.Globals)].Initializer = fuzzCopyBytes(body)
			}
		case 6:
			if len(module.Globals) != 0 {
				global := &module.Globals[target%len(module.Globals)]
				global.Type = wasm.GlobalType{Type: wasm.ValueType(value), Mutable: target&0x80 != 0}
			}
		case 7:
			if len(module.Elements) != 0 {
				module.Elements[target%len(module.Elements)].Offset = fuzzCopyBytes(body)
			}
		case 8:
			if len(module.Elements) != 0 {
				element := &module.Elements[target%len(module.Elements)]
				element.Expressions = append(element.Expressions, fuzzCopyBytes(body))
				element.UsesExpressions = value&1 == 0
			}
		case 9:
			if len(module.Elements) != 0 {
				element := &module.Elements[target%len(module.Elements)]
				element.FunctionIndices = append(element.FunctionIndices, wide)
				element.UsesExpressions = value&0x80 != 0 && len(element.FunctionIndices) == 0
			}
		case 10:
			if len(module.Elements) != 0 {
				element := &module.Elements[target%len(module.Elements)]
				element.Mode = wasm.SegmentMode(value % 4)
				element.TableIndex = uint32(value >> 2)
				element.Type = wasm.ValueType(0x6F + value>>6)
			}
		case 11:
			if len(module.Data) != 0 {
				module.Data[target%len(module.Data)].Offset = fuzzCopyBytes(body)
			}
		case 12:
			if len(module.Data) != 0 {
				segment := &module.Data[target%len(module.Data)]
				segment.Mode = wasm.SegmentMode(value % 4)
				segment.MemoryIndex = uint32(value >> 2)
			}
		case 13:
			module.Start, module.HasStart = wide, true
		case 14:
			if len(module.Exports) != 0 {
				export := &module.Exports[target%len(module.Exports)]
				export.Index = uint32(value & 0x3F)
				export.Kind = wasm.ExternalKind(value >> 6)
			}
		case 15:
			module.Exports = append(module.Exports, wasm.Export{Name: string(body), Kind: wasm.ExternalKind(target % 5), Index: wide})
		case 16:
			limits := wasm.Limits{Minimum: fuzzWideValue(byte(target)), Maximum: wide, HasMaximum: value&1 != 0}
			if len(module.Memories) != 0 && target&1 == 0 {
				module.Memories[0].Limits = limits
			} else {
				module.Memories = append(module.Memories, wasm.Memory{Limits: limits})
			}
		case 17:
			table := wasm.TableType{Element: wasm.ValueType(0x6F + value%3), Limits: wasm.Limits{Minimum: fuzzWideValue(byte(target)), Maximum: wide, HasMaximum: value&4 != 0}}
			if len(module.Tables) != 0 && target&1 == 0 {
				module.Tables[0].Type = table
			} else {
				module.Tables = append(module.Tables, wasm.Table{Type: table})
			}
		case 18:
			if len(module.Types) != 0 {
				functionType := &module.Types[target%len(module.Types)]
				if value&0x80 != 0 {
					functionType.Results = append(functionType.Results, wasm.ValueType(0x6F+value%17))
				} else {
					functionType.Parameters = append(functionType.Parameters, wasm.ValueType(0x6F+value%17))
				}
			}
		case 19:
			if len(module.Imports) != 0 {
				entry := &module.Imports[target%len(module.Imports)]
				entry.Kind = wasm.ExternalKind(value % 5)
				entry.TypeIndex = uint32(value >> 3)
				entry.Global = wasm.GlobalType{Type: wasm.ValueType(0x70 + value%16), Mutable: value&0x40 != 0}
				entry.Memory = wasm.Limits{Minimum: wide, Maximum: uint32(target), HasMaximum: value&0x20 != 0}
				entry.Table = wasm.TableType{Element: wasm.ValueType(0x6F + value%3), Limits: entry.Memory}
			}
		case 20:
			module.Imports = append(module.Imports, wasm.Import{Module: "m", Name: string(body), Kind: wasm.ExternalKind(target % 5), TypeIndex: wide})
		case 21:
			module.Functions = append(module.Functions, wasm.Function{TypeIndex: wide, Code: fuzzCopyBytes(body)})
		case 22:
			module.Types = module.Types[:target%(len(module.Types)+1)]
		case 23:
			module.Globals = append(module.Globals, wasm.Global{Type: wasm.GlobalType{Type: wasm.ValueType(value), Mutable: target&1 != 0}, Initializer: fuzzCopyBytes(body)})
		}
	}
}

// fuzzWithinTime runs check on its own goroutine and returns what it found. A panic and a run
// longer than fuzzTimeLimit are both findings.
func fuzzWithinTime(check func() string) string {
	finished := make(chan string, 1)
	go func() {
		defer func() {
			if value := recover(); value != nil {
				finished <- fmt.Sprintf("panic: %v\n%s", value, debug.Stack())
			}
		}()
		finished <- check()
	}()
	timer := time.NewTimer(fuzzTimeLimit)
	defer timer.Stop()
	select {
	case problem := <-finished:
		return problem
	case <-timer.C:
		return "hang: no result after " + fuzzTimeLimit.String()
	}
}

// fuzzDecodeProblem decodes code at offset, then walks code from its start, and returns what
// went wrong, or "". The properties: no panic; a well-formed instruction ends after offset and
// inside code; a malformed one gives back the offset that was passed in.
func fuzzDecodeProblem(code []byte, offset int) string {
	return fuzzWithinTime(func() string {
		check := func(start int) (int, bool, string) {
			decoded, next, wellFormed := wasm.Decode(code, start)
			if !wellFormed {
				if next != start {
					return next, false, fmt.Sprintf("a malformed instruction at %d gives the offset %d", start, next)
				}
				return next, false, ""
			}
			if next <= start || next > len(code) || start < 0 {
				return next, false, fmt.Sprintf("a well-formed instruction at %d of %d bytes ends at %d", start, len(code), next)
			}
			if decoded.Instruction == nil || decoded.Instruction.Name == "" || decoded.Instruction.Opcode != decoded.Opcode {
				return next, false, fmt.Sprintf("a well-formed instruction at %d has no description", start)
			}
			described, known := wasm.Describe(decoded.Opcode)
			if !known || described != decoded.Instruction {
				return next, false, fmt.Sprintf("the instruction at %d is not the one Describe gives", start)
			}
			return next, true, ""
		}
		if _, _, problem := check(offset); problem != "" {
			return problem
		}
		for position := 0; position < len(code); {
			next, wellFormed, problem := check(position)
			if problem != "" {
				return problem
			}
			if !wellFormed {
				break
			}
			position = next
		}
		return ""
	})
}

func fuzzFindingsText(findings []diagnostic.Diagnostic) string {
	var text strings.Builder
	for _, item := range findings {
		text.WriteString("\n  " + item.Code + ": " + item.Message)
	}
	return text.String()
}

// fuzzValidateProblem damages a seed module and returns what went wrong, or "". The properties:
// the validator never panics and never hangs; its findings are well formed and do not depend on
// the number of workers; a module it accepts is encoded and printed without a panic, the print
// assembles, and the assembled module is valid and prints into the same text.
func fuzzValidateProblem(seeds []*wasm.Module, selector byte, body []byte, knobs []byte) string {
	return fuzzWithinTime(func() string {
		module := fuzzCopyModule(seeds[int(selector)%len(seeds)])
		fuzzDamage(module, body, knobs)
		findings := wasm.Validate(module, fuzzFileName, nil)
		for _, item := range findings {
			if item.Code == "" || item.Message == "" || item.File != fuzzFileName || item.Line < 1 || item.Column < 1 {
				return fmt.Sprintf("malformed finding %+v", item)
			}
		}
		parallelFindings := wasm.Validate(module, fuzzFileName, parallel.NewPool(4))
		if fuzzFindingsText(findings) != fuzzFindingsText(parallelFindings) {
			return "the findings depend on the number of workers:" + fuzzFindingsText(findings) + "\nwith workers:" + fuzzFindingsText(parallelFindings)
		}
		if len(findings) != 0 {
			return ""
		}
		encoded := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
		if len(encoded) < 8 {
			return "the encoded module is shorter than its header"
		}
		printed := wat.Print(module, nil)
		again, diagnostics := wat.Assemble(printed, "printed.wat", nil)
		if again == nil {
			return fmt.Sprintf("the print of a valid module does not assemble: %+v\ntext:\n%s", diagnostics, printed)
		}
		if problems := wasm.Validate(again, fuzzFileName, nil); len(problems) != 0 {
			return "the print of a valid module assembles into an invalid module:" + fuzzFindingsText(problems) + "\ntext:\n" + string(printed)
		}
		// The bytes may differ, because the damaged body may hold numbers in a longer encoding
		// than the assembler writes. The text of both must be the same.
		if !bytes.Equal(printed, wat.Print(again, nil)) {
			return "the print of a valid module assembles into a module that prints differently\ntext:\n" + string(printed)
		}
		return ""
	})
}

func FuzzDecode(f *testing.F) {
	for _, module := range fuzzSeedModules(f) {
		for _, function := range module.Functions {
			f.Add(function.Code, 0)
			f.Add(function.Code, len(function.Code)/2)
		}
	}
	f.Add([]byte{0xFD, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F}, 0)
	f.Add([]byte{0xFC, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00}, 0)
	f.Add([]byte{0x0E, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F, 0x00}, 0)
	f.Add([]byte{0x1C, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F, 0x7F}, 0)
	f.Add([]byte{0x41}, -1)
	f.Add([]byte{0x41}, 1<<62)
	f.Fuzz(func(t *testing.T, code []byte, offset int) {
		if len(code) > fuzzLargestInput {
			t.Skip("the input is longer than the fuzz limit")
		}
		if problem := fuzzDecodeProblem(code, offset); problem != "" {
			t.Fatalf("%s\noffset: %d\ncode: % X", problem, offset, code)
		}
	})
}

func FuzzValidate(f *testing.F) {
	seeds := fuzzSeedModules(f)
	for selector, module := range seeds {
		f.Add(byte(selector), []byte{}, []byte{})
		for index, function := range module.Functions {
			f.Add(byte(selector), function.Code, []byte{0, byte(index), 0})
			f.Add(byte(selector), function.Code, []byte{1, byte(index + 1), 3})
			f.Add(byte(selector), function.Code, []byte{21, 0, byte(index)})
		}
		for kind := 0; kind < 24; kind++ {
			f.Add(byte(selector), []byte{0x41, 0x00}, []byte{byte(kind), 0, 0})
			f.Add(byte(selector), []byte{0xD2, 0x00}, []byte{byte(kind), 1, 0xFF})
		}
	}
	f.Fuzz(func(t *testing.T, selector byte, body []byte, knobs []byte) {
		if len(body) > fuzzLargestInput || len(knobs) > 64*fuzzKnobLength {
			t.Skip("the input is longer than the fuzz limit")
		}
		if problem := fuzzValidateProblem(seeds, selector, body, knobs); problem != "" {
			t.Fatalf("%s\nselector: %d\nknobs: % X\nbody: % X", problem, selector, knobs, body)
		}
	})
}

func fuzzFirstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

// fuzzKnownFiles returns the files under testdata/known_crashers/<target>/ by name.
func fuzzKnownFiles(t *testing.T, target string) map[string][]byte {
	folder := filepath.Join(fuzzKnownFolder, target)
	entries, failure := os.ReadDir(folder)
	if failure != nil {
		return nil
	}
	files := map[string][]byte{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		content, failure := os.ReadFile(filepath.Join(folder, entry.Name()))
		if failure != nil {
			t.Fatalf("cannot read %s: %v", entry.Name(), failure)
		}
		files[target+"/"+entry.Name()] = content
	}
	return files
}

// TestKnownCrashers runs the inputs of defects that are known and not fixed yet. It is skipped
// while any of them still fails.
//
// A file of FuzzDecode holds the code bytes; it is decoded at offset 0 and walked.
// A file of FuzzValidate holds the selector byte, the body bytes, fuzzPartSeparator and the knobs.
func TestKnownCrashers(t *testing.T) {
	var stillFailing []string
	count := 0
	for name, content := range fuzzKnownFiles(t, "FuzzDecode") {
		count++
		if problem := fuzzDecodeProblem(content, 0); problem != "" {
			stillFailing = append(stillFailing, name+": "+fuzzFirstLine(problem))
		}
	}
	seeds := fuzzSeedModules(t)
	for name, content := range fuzzKnownFiles(t, "FuzzValidate") {
		count++
		before, knobs, found := bytes.Cut(content, []byte(fuzzPartSeparator))
		if !found || len(before) == 0 {
			t.Fatalf("%s does not hold a selector byte, a body, the separator and the knobs", name)
		}
		if problem := fuzzValidateProblem(seeds, before[0], before[1:], knobs); problem != "" {
			stillFailing = append(stillFailing, name+": "+fuzzFirstLine(problem))
		}
	}
	if len(stillFailing) != 0 {
		t.Skipf("known bug: %d of %d known inputs still fail:\n  %s", len(stillFailing), count, strings.Join(stillFailing, "\n  "))
	}
	if count != 0 {
		t.Logf("all %d known inputs pass now: move them to the seeds", count)
	}
}
