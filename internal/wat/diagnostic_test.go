package wat

import (
	"strings"
	"testing"
)

// TestEverySyntaxAndSemanticCode has at least one failing source for each W02xx and W03xx code.
// The lexical codes are covered by TestLexicalErrors, TestSourceLengthLimit and TestNestingLimit.
func TestEverySyntaxAndSemanticCode(test *testing.T) {
	cases := []struct {
		source string
		code   string
		at     string
	}{
		{"(module (func)", CodeUnclosedParenthesis, "(module"},
		{"(module))", CodeUnexpectedClosing, ")"},
		{"(module (function))", CodeUnknownField, "function"},
		{"(module (func (param i32 $x)))", CodeUnexpectedToken, "$x"},
		{"(module (func (param $x i32 i64)))", CodeUnexpectedToken, "i64"},
		{"(module (func (result i32) (param i32)))", CodeUnexpectedToken, "param"},
		{"(module (func (local i31)))", CodeUnexpectedToken, "i31"},
		{"(module (func (block (param $x i32))))", CodeUnexpectedToken, "$x"},
		{"(module 5)", CodeUnexpectedToken, "5"},
		{"(module) (module)", CodeUnexpectedToken, "(module)"},
		{"(module ())", CodeUnexpectedToken, "))"},
		{"(module (type $t (struct)))", CodeUnexpectedToken, "(struct"},
		{"(module (type (func) 5))", CodeUnexpectedToken, "5"},
		{"(module (import \"a\" (func)))", CodeUnexpectedToken, "(func"},
		{"(module (import \"a\" \"b\" (tag)))", CodeUnexpectedToken, "tag"},
		{"(module (import \"a\" \"b\" (func) (func)))", CodeUnexpectedToken, "(func))"},
		{"(module (import \"a\" \"b\" (func (local i32))))", CodeUnexpectedToken, "(local"},
		{"(module (table 1))", CodeUnexpectedToken, "))"},
		{"(module (table 1 i32))", CodeUnexpectedToken, "i32"},
		{"(module (table funcref))", CodeUnexpectedToken, "funcref"},
		{"(module (memory))", CodeUnexpectedToken, "))"},
		{"(module (memory 1 2 3))", CodeUnexpectedToken, "3"},
		{"(module (memory (data 5)))", CodeUnexpectedToken, "5"},
		{"(module (global))", CodeUnexpectedToken, "))"},
		{"(module (global (mut i32 i32) (i32.const 0)))", CodeUnexpectedToken, "i32) "},
		{"(module (export \"a\"))", CodeUnexpectedToken, "))"},
		{"(module (export \"a\" (func 0) 1))", CodeUnexpectedToken, "1"},
		{"(module (start))", CodeUnexpectedToken, "))"},
		{"(module (func) (start 0 0))", CodeUnexpectedToken, "0)"},
		{"(module (elem (table 0) func))", CodeUnexpectedToken, "func"},
		{"(module (elem funcref 5))", CodeUnexpectedToken, "5"},
		{"(module (data (i32.const 0) 5))", CodeUnexpectedToken, "5"},
		{"(module (func 5))", CodeUnexpectedToken, "5"},
		{"(module (func (\"a\")))", CodeUnexpectedToken, "\"a\""},
		{"(module (func (i32.add 1 (i32.const 1))))", CodeUnexpectedToken, "1 ("},
		{"(module (func (i32.add (i32.const 1) i32.const)))", CodeUnexpectedToken, "i32.const)"},
		{"(module (func (if (i32.const 1))))", CodeUnexpectedToken, ")))"},
		{"(module (func (if (then) (else) (else))))", CodeUnexpectedToken, "(else)))"},
		{"(module (func i32.const))", CodeUnexpectedToken, "))"},
		{"(module (func i32.const 1.5))", CodeUnexpectedToken, "1.5"},
		{"(module (func f32.const x))", CodeUnexpectedToken, "x"},
		{"(module (func br_table))", CodeUnexpectedToken, "))"},
		{"(module (func ref.null any))", CodeUnexpectedToken, "any"},
		{"(module (func i8x16.shuffle 0 1 2))", CodeUnexpectedToken, "))"},
		{"(module (func i8x16.extract_lane_s))", CodeUnexpectedToken, "))"},
		{"(module (func select (result i33)))", CodeUnexpectedToken, "i33"},
		{"(module (func i32.ad))", CodeUnknownInstruction, "i32.ad"},
		{"(module (func (then)))", CodeUnknownInstruction, "then"},
		{"(module (func i32.load align=4 offset=4))", CodeUnknownInstruction, "offset=4"},
		{"(module (global i32 (i32.cnst 0)))", CodeUnknownInstruction, "i32.cnst"},
		{strings.Repeat("(", maximumNestingDepth+1) + strings.Repeat(")", maximumNestingDepth+1), CodeNestingTooDeep, "("},
		{"(module (func end))", CodeUnexpectedEnd, "end"},
		{"(module (func else))", CodeUnexpectedEnd, "else"},
		{"(module (func block else end))", CodeUnexpectedEnd, "else"},
		{"(module (func if else else end))", CodeUnexpectedEnd, "else end"},
		{"(module (func (block end)))", CodeUnexpectedEnd, "end"},
		{"(module (func block))", CodeMissingEnd, "block"},
		{"(module (func (block loop)))", CodeMissingEnd, "loop"},
		{"(module (func if else))", CodeMissingEnd, "if"},
		{"(module (func call $nope))", CodeUnknownName, "$nope"},
		{"(module (func local.get $nope))", CodeUnknownName, "$nope"},
		{"(module (func global.set $nope))", CodeUnknownName, "$nope"},
		{"(module (func br $nope))", CodeUnknownName, "$nope"},
		{"(module (func (block $a) (br $a)))", CodeUnknownName, "$a))"},
		{"(module (func table.get $nope))", CodeUnknownName, "$nope"},
		{"(module (func memory.init $nope))", CodeUnknownName, "$nope"},
		{"(module (func elem.drop $nope))", CodeUnknownName, "$nope"},
		{"(module (func (type $nope)))", CodeUnknownName, "$nope"},
		{"(module (export \"a\" (memory $nope)))", CodeUnknownName, "$nope"},
		{"(module (start $nope))", CodeUnknownName, "$nope"},
		{"(module (elem func $nope))", CodeUnknownName, "$nope"},
		{"(module (elem (table $nope) (i32.const 0) func))", CodeUnknownName, "$nope"},
		{"(module (data (memory $nope) (i32.const 0)))", CodeUnknownName, "$nope"},
		{"(module (func $f) (func $f))", CodeDuplicateName, "$f))"},
		{"(module (type $t (func)) (type $t (func)))", CodeDuplicateName, "$t (func)))"},
		{"(module (import \"a\" \"b\" (global $g i32)) (global $g i32 (i32.const 0)))", CodeDuplicateName, "$g i32 (i32.const"},
		{"(module (func (param $a i32) (local $a i32)))", CodeDuplicateName, "$a i32)))"},
		{"(module (memory $m 1) (memory $m 1))", CodeDuplicateName, "$m 1))"},
		{"(module (table $t 1 funcref) (table $t 1 funcref))", CodeDuplicateName, "$t 1 funcref))"},
		{"(module (elem $e func) (elem $e func))", CodeDuplicateName, "$e func))"},
		{"(module (data $d) (data $d))", CodeDuplicateName, "$d))"},
		{"(module (func) (import \"a\" \"b\" (func)))", CodeImportAfterDefinition, "import"},
		{"(module (memory 1) (import \"a\" \"b\" (func)))", CodeImportAfterDefinition, "import"},
		{"(module (global i32 (i32.const 0)) (func (import \"a\" \"b\")))", CodeImportAfterDefinition, "import"},
		{"(module (table 1 funcref) (global (import \"a\" \"b\") i32))", CodeImportAfterDefinition, "import"},
		{"(module (func (type 3)))", CodeUnknownType, "3"},
		{"(module (func (block (type 0))))", CodeUnknownType, "0"},
		{"(module (type $t (func (param i32))) (func (type $t) (param i64)))", CodeInlineTypeMismatch, "param i64"},
		{"(module (type $t (func (param i32))) (func (type $t) (param i32) (result i32)))", CodeInlineTypeMismatch, "param i32) (result"},
		{"(module (type $t (func (param i32))) (func (call_indirect (type $t) (result i32))))", CodeInlineTypeMismatch, "result"},
		{"(module (func block $a end $b))", CodeLabelMismatch, "$b"},
		{"(module (func block end $b))", CodeLabelMismatch, "$b"},
		{"(module (func if $a else $b end))", CodeLabelMismatch, "$b"},
		{"(module (func i32.const 4294967296))", CodeConstantOutOfRange, "4294967296"},
		{"(module (func i32.const -2147483649))", CodeConstantOutOfRange, "-2147483649"},
		{"(module (func i64.const 18446744073709551616))", CodeConstantOutOfRange, "18446744073709551616"},
		{"(module (func f32.const 1e39))", CodeConstantOutOfRange, "1e39"},
		{"(module (func f64.const -0x1p1024))", CodeConstantOutOfRange, "-0x1p1024"},
		{"(module (func f32.const nan:0x800000))", CodeConstantOutOfRange, "nan:0x800000"},
		{"(module (func f64.const nan:0x0))", CodeConstantOutOfRange, "nan:0x0"},
		{"(module (func call 4294967296))", CodeConstantOutOfRange, "4294967296"},
		{"(module (func call -1))", CodeConstantOutOfRange, "-1"},
		{"(module (func i32.load offset=4294967296))", CodeConstantOutOfRange, "offset=4294967296"},
		{"(module (func i32.load offset=-1))", CodeConstantOutOfRange, "offset=-1"},
		{"(module (func i8x16.extract_lane_u 256))", CodeConstantOutOfRange, "256"},
		{"(module (memory 4294967296))", CodeConstantOutOfRange, "4294967296"},
		{"(module (table 1 -2 funcref))", CodeConstantOutOfRange, "-2"},
		{"(module (func i32.load align=3))", CodeInvalidAlignment, "align=3"},
		{"(module (func i32.load align=0))", CodeInvalidAlignment, "align=0"},
		{"(module (func i64.store align=4294967296))", CodeInvalidAlignment, "align=4294967296"},
		{"(module (func $a) (start $a) (start $a))", CodeMultipleStart, "start $a))"},
		{"(module (func) (export \"\\ff\" (func 0)))", CodeInvalidName, "\"\\ff\""},
		{"(module (func (export \"\\c0\\80\")))", CodeInvalidName, "\"\\c0\\80\""},
		{"(module (import \"\\80\" \"b\" (func)))", CodeInvalidName, "\"\\80\""},
		{"(module (func (import \"a\" \"\\ed\\a0\\80\")))", CodeInvalidName, "\"\\ed\\a0\\80\""},
	}
	seen := map[string]bool{}
	for _, current := range cases {
		test.Run(current.code, func(test *testing.T) {
			diagnostics := expectFailure(test, current.source, current.code)
			expectedOffset := strings.LastIndex(current.source, current.at)
			if current.code == CodeUnclosedParenthesis || current.code == CodeNestingTooDeep || strings.HasPrefix(current.source, "(module) (module)") {
				expectedOffset = strings.Index(current.source, current.at)
				if current.code == CodeNestingTooDeep {
					expectedOffset = maximumNestingDepth
				}
				if strings.HasPrefix(current.source, "(module) (module)") {
					expectedOffset = len("(module) ")
				}
			}
			if diagnostics[0].Offset != expectedOffset {
				test.Fatalf("%s is reported at offset %d, expected %d (%q)\n%s", current.source, diagnostics[0].Offset, expectedOffset, current.at, describeDiagnostics(diagnostics))
			}
		})
		seen[current.code] = true
	}
	allCodes := []string{CodeUnclosedParenthesis, CodeUnexpectedClosing, CodeUnknownField, CodeUnexpectedToken, CodeUnknownInstruction, CodeNestingTooDeep,
		CodeUnexpectedEnd, CodeMissingEnd, CodeUnknownName, CodeDuplicateName, CodeImportAfterDefinition, CodeUnknownType, CodeInlineTypeMismatch,
		CodeLabelMismatch, CodeConstantOutOfRange, CodeInvalidAlignment, CodeMultipleStart, CodeInvalidName}
	for _, code := range allCodes {
		if !seen[code] {
			test.Fatalf("no case covers %s", code)
		}
	}
}

func TestHelpLines(test *testing.T) {
	cases := []struct {
		source string
		help   string
	}{
		{"(func i32.ad)", `did you mean "i32.add"?`},
		{"(func (i64.cosnt 1))", `did you mean "i64.const"?`},
		{"(func get_local 0)", `did you mean "local.get"?`},
		{"(func grow_memory)", `did you mean "memory.grow"?`},
		{"(func frobnicate)", ""},
		{"(func i32.load align=3)", "write the alignment in bytes: 1, 2, 4, 8 or 16"},
		{"(func) (import \"a\" \"b\" (func))", "move every import above the first definition"},
		{"(function)", "a module field is one of type, import, func, table, memory, global, export, start, elem or data"},
		{"(type (func (param $x i32)))  (func (block (param $y i32)))", "remove the name"},
		{"(func (result i32) (param i32))", "move every (param ...) before the first (result ...)"},
		{"(type $pair (func (param i32 i32))) (func (type $pair) (param i64))", "leave the parameters and results out, or write them as the type has them"},
		{"(func block $outer end $inner)", "write the label the block was opened with, or leave it out"},
		{"(func (@custom))", "remove the annotation"},
	}
	for _, current := range cases {
		_, diagnostics := Assemble([]byte(current.source), "test.wat", nil)
		if len(diagnostics) != 1 || diagnostics[0].Help != current.help {
			test.Fatalf("%s: expected help %q, got\n%s", current.source, current.help, describeDiagnostics(diagnostics))
		}
	}
}

func TestSeveralErrorsInOneRun(test *testing.T) {
	source := `(module
  (func $a i32.ad)
  (func $a (call $missing))
  (global i32 (i32.const 99999999999))
  (export "x" (func $nowhere))
  (frob)
  (func (block))
  (func (result i32) (i32.const 1) end)
  (memory 1 2 3)
  (start $a) (start $a))`
	diagnostics := expectFailure(test, source, CodeUnknownInstruction, CodeDuplicateName, CodeUnknownName, CodeConstantOutOfRange, CodeUnknownName,
		CodeUnknownField, CodeUnexpectedEnd, CodeUnexpectedToken, CodeMultipleStart)
	lines := []int{2, 3, 3, 4, 5, 6, 8, 9, 10}
	for position, line := range lines {
		if diagnostics[position].Line != line {
			test.Fatalf("diagnostic %d is on line %d, expected %d\n%s", position, diagnostics[position].Line, line, describeDiagnostics(diagnostics))
		}
	}
}

func TestPositionsCountCodePoints(test *testing.T) {
	source := "(module\n  (data \"한글\") (func i32.ad))"
	diagnostics := expectFailure(test, source, CodeUnknownInstruction)
	if diagnostics[0].Line != 2 || diagnostics[0].Column != 21 || diagnostics[0].Length != len("i32.ad") {
		test.Fatalf("position: %+v", diagnostics[0])
	}
}
