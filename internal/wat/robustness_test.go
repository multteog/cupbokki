package wat

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

// assembleWithoutPanic assembles source and fails the test, naming the source, when it panics.
// It also checks that a failed run reports at least one well-formed error.
func assembleWithoutPanic(test *testing.T, source []byte, pool *parallel.Pool) *wasm.Module {
	test.Helper()
	defer func() {
		if value := recover(); value != nil {
			test.Fatalf("Assemble panicked with %v on:\n%s", value, source)
		}
	}()
	module, diagnostics := Assemble(source, "test.wat", pool)
	if module == nil && len(diagnostics) == 0 {
		test.Fatalf("no module and no diagnostic for:\n%s", source)
	}
	if module != nil && len(diagnostics) != 0 {
		test.Fatalf("a module together with diagnostics for:\n%s", source)
	}
	for _, item := range diagnostics {
		insideSource := item.Offset >= 0 && item.Offset+item.Length <= len(source) && item.Line >= 1 && item.Column >= 1
		if !insideSource || item.Message == "" || item.Code == "" || item.Severity != diagnostic.Error {
			test.Fatalf("malformed diagnostic %+v for:\n%s", item, source)
		}
	}
	return module
}

func robustnessSources() []string {
	sources := []string{
		`(module (type $t (func (param i32) (result i32))) (import "a" "b" (func $i (type $t)))
  (table $tab 2 funcref) (memory 1) (global $g (mut i32) (i32.const 0)) (export "e" (func $f)) (start $s)
  (elem (table $tab) (offset (i32.const 0)) funcref (ref.func $f) (item ref.null func)) (data (memory 0) (offset (i32.const 0)) "a\00\u{41}")
  (func $s) (func $f (type $t) (param $p i32) (result i32) (local $l i64)
    block $b (result i32) local.get $p if (result i32) i32.const 1 else i32.const 2 end $b end
    (call_indirect $tab (type $t) (i32.load offset=4 align=2 (i32.const 0)) (i32.const 0)) drop
    (select (result i32) (i32.const 1) (i32.const 2) (i32.const 3)) drop
    (v128.const f32x4 1.5 -inf nan:0x1 0x1p-3) drop (i8x16.shuffle 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 (v128.const i64x2 0 0) (v128.const i64x2 0 0)) drop
    (br_table $b 0 (i32.const 0)) (memory.init 0 (i32.const 0) (i32.const 0) (i32.const 0)) (table.copy $tab $tab (i32.const 0) (i32.const 0) (i32.const 0))))`,
	}
	for _, current := range programs() {
		sources = append(sources, current.source)
	}
	return sources
}

func TestTruncatedSourcesDoNotPanic(test *testing.T) {
	pool := parallel.NewPool(4)
	for _, source := range robustnessSources() {
		for length := 0; length <= len(source); length++ {
			assembleWithoutPanic(test, []byte(source[:length]), pool)
		}
		for start := 1; start < len(source); start += 7 {
			assembleWithoutPanic(test, []byte(source[start:]), nil)
		}
	}
}

func TestSourcesWithATokenRemovedOrRepeatedDoNotPanic(test *testing.T) {
	for _, source := range robustnessSources() {
		list := &diagnostic.List{}
		tokens := tokenize([]byte(source), "test.wat", list)
		for position := 0; position+1 < len(tokens); position++ {
			start := int(tokens[position].offset)
			end := start + int(tokens[position].length)
			removed := source[:start] + source[end:]
			module := assembleWithoutPanic(test, []byte(removed), nil)
			if module != nil {
				// Whatever still assembles must also print and assemble again.
				expectRoundTrip(test, module, nil)
			}
			repeated := source[:end] + " " + source[start:end] + source[end:]
			assembleWithoutPanic(test, []byte(repeated), nil)
			swapped := source[:start] + "(" + source[start:end] + ")" + source[end:]
			assembleWithoutPanic(test, []byte(swapped), nil)
		}
	}
}

func TestGarbledSourcesDoNotPanic(test *testing.T) {
	generator := rand.New(rand.NewSource(20261227))
	fragments := []string{"(", ")", "(", ")", "\"", "$x", " ", "\n", "(;", ";)", ";;", "0x", "-", "nan:0x", "\\", "(type", "(param", "(result", "(local", "(then",
		"(else", "end", "else", "block", "if", "loop", "offset=", "align=", "(elem", "(data", "(import \"a\" \"b\"", "(export \"e\"", "i32", "funcref", "func",
		"(func", "(module", "(table", "(memory", "(global", "(mut", "(item", "(offset", "declare", "(start", "call_indirect", "select", "v128.const", "i32x4",
		"br_table", "\x00", "\xff", "é", "4294967296", "1e999", "@", "(@a", "\\u{", "}", "memory.init", "table.init", "ref.null", "i8x16.shuffle"}
	sources := robustnessSources()
	pool := parallel.NewPool(3)
	for round := 0; round < 6000; round++ {
		source := []byte(sources[generator.Intn(len(sources))])
		changes := 1 + generator.Intn(4)
		for change := 0; change < changes && len(source) > 0; change++ {
			place := generator.Intn(len(source))
			fragment := fragments[generator.Intn(len(fragments))]
			switch generator.Intn(4) {
			case 0:
				source = append(source[:place:place], append([]byte(fragment), source[place:]...)...)
			case 1:
				end := min(len(source), place+1+generator.Intn(12))
				source = append(source[:place:place], source[end:]...)
			case 2:
				source[place] = byte(generator.Intn(256))
			default:
				end := min(len(source), place+1+generator.Intn(6))
				source = append(source[:place:place], append([]byte(fragment), source[end:]...)...)
			}
		}
		usedPool := pool
		if round%2 == 0 {
			usedPool = nil
		}
		assembleWithoutPanic(test, source, usedPool)
	}
}

func TestRandomTokenSoupDoesNotPanic(test *testing.T) {
	generator := rand.New(rand.NewSource(7))
	words := []string{"(", ")", "(", ")", "(", ")", "module", "func", "type", "param", "result", "local", "import", "export", "table", "memory", "global", "elem",
		"data", "start", "mut", "offset", "item", "declare", "block", "loop", "if", "then", "else", "end", "br", "br_if", "br_table", "call", "call_indirect",
		"select", "local.get", "global.set", "i32.const", "f64.const", "v128.const", "i32x4", "i8x16.shuffle", "ref.null", "ref.func", "memory.init",
		"table.init", "table.copy", "i32.load", "offset=1", "align=2", "v128.load8_lane", "funcref", "externref", "i32", "i64", "extern", "$a", "$b", "0", "1",
		"-1", "1.5", "nan", "\"s\"", "\"\""}
	for round := 0; round < 6000; round++ {
		var source strings.Builder
		source.WriteString("(module ")
		count := 1 + generator.Intn(40)
		for position := 0; position < count; position++ {
			source.WriteString(words[generator.Intn(len(words))])
			source.WriteString(" ")
		}
		module := assembleWithoutPanic(test, []byte(source.String()), nil)
		if module != nil {
			expectRoundTrip(test, module, nil)
		}
	}
}

func printWithoutPanic(test *testing.T, module *wasm.Module, pool *parallel.Pool) []byte {
	test.Helper()
	defer func() {
		if value := recover(); value != nil {
			test.Fatalf("Print panicked with %v on %+v", value, module)
		}
	}()
	return Print(module, pool)
}

func TestPrintingMalformedModulesDoesNotPanic(test *testing.T) {
	generator := rand.New(rand.NewSource(99))
	randomBytes := func(longest int) []byte {
		bytes := make([]byte, generator.Intn(longest+1))
		for position := range bytes {
			bytes[position] = byte(generator.Intn(256))
		}
		return bytes
	}
	pool := parallel.NewPool(4)
	for round := 0; round < 3000; round++ {
		module := &wasm.Module{
			Identifier: string(randomBytes(4)),
			Types:      []wasm.FunctionType{{Parameters: []wasm.ValueType{wasm.I32, wasm.ValueType(generator.Intn(256))}, Results: []wasm.ValueType{wasm.F64}}},
			Imports: []wasm.Import{
				{Module: string(randomBytes(3)), Name: "n", Kind: wasm.ExternalKind(generator.Intn(6)), TypeIndex: generator.Uint32(), Identifier: "same"},
				{Module: "m", Name: "n", Kind: wasm.ExternalGlobal, Identifier: "same"},
			},
			Tables:   []wasm.Table{{Type: wasm.TableType{Element: wasm.ValueType(generator.Intn(256))}, Identifier: "same"}},
			Memories: []wasm.Memory{{Identifier: "bad name"}},
			Globals:  []wasm.Global{{Type: wasm.GlobalType{Type: wasm.ValueType(generator.Intn(256))}, Initializer: randomBytes(12), Identifier: "same"}},
			Exports:  []wasm.Export{{Name: string(randomBytes(5)), Kind: wasm.ExternalKind(generator.Intn(8)), Index: generator.Uint32()}},
			Start:    generator.Uint32(),
			HasStart: true,
			Elements: []wasm.Element{
				{Mode: wasm.SegmentMode(generator.Intn(4)), TableIndex: generator.Uint32(), Offset: randomBytes(8), FunctionIndices: []uint32{generator.Uint32()}},
				{Mode: wasm.SegmentMode(generator.Intn(4)), UsesExpressions: true, Type: wasm.ValueType(generator.Intn(256)), Expressions: [][]byte{randomBytes(8), nil}},
			},
			Data: []wasm.DataSegment{{Mode: wasm.SegmentMode(generator.Intn(4)), MemoryIndex: generator.Uint32(), Offset: randomBytes(8), Bytes: randomBytes(20)}},
		}
		for count := generator.Intn(4); count >= 0; count-- {
			module.Functions = append(module.Functions, wasm.Function{
				TypeIndex:  uint32(generator.Intn(3)),
				Locals:     []wasm.ValueType{wasm.I64, wasm.ValueType(generator.Intn(256))},
				Code:       randomBytes(60),
				Identifier: "same",
				LocalNames: []string{"a", "a", "", "b c", "a", "extra", "more"}[:generator.Intn(8)],
			})
		}
		text := printWithoutPanic(test, module, pool)
		// The text may not be valid, but reading it must not panic either.
		assembleWithoutPanic(test, text, pool)
	}
	if printWithoutPanic(test, nil, nil) != nil || len(printWithoutPanic(test, &wasm.Module{}, nil)) == 0 {
		test.Fatal("unexpected text for a missing or empty module")
	}
}
