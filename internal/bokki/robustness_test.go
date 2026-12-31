package bokki

import (
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
)

// survive tokenizes and parses source and fails the test when that panics.
// It also checks that nothing was dropped without a diagnostic.
func survive(test *testing.T, source []byte) {
	test.Helper()
	defer func() {
		if failure := recover(); failure != nil {
			test.Fatalf("panic %v for source:\n%q", failure, source)
		}
	}()
	list := &diagnostic.List{}
	tokens := Tokenize(source, testFileName, list)
	tree := Parse(source, tokens, testFileName, list)
	found := list.Sorted(nil)
	for _, item := range found {
		line, column := diagnostic.Locate(source, item.Offset)
		if item.Line != line || item.Column != column {
			test.Fatalf("diagnostic at offset %d says %d:%d, want %d:%d, for source:\n%q", item.Offset, item.Line, item.Column, line, column, source)
		}
		isPlaced := item.Offset >= 0 && item.Offset <= len(source) && item.Offset+item.Length <= len(source) && item.Line >= 1 && item.Column >= 1
		if !isPlaced || item.Code == "" || item.Message == "" {
			test.Fatalf("misplaced diagnostic %+v for source:\n%q", item, source)
		}
	}
	if len(found) == 0 {
		if problem := uncoveredToken(tree, tokens, source); problem != "" {
			test.Fatalf("%s, yet nothing was reported, for source:\n%q", problem, source)
		}
	}
}

// uncoveredToken looks for a token that no declaration and no statement of the tree accounts for.
func uncoveredToken(tree *Tree, tokens []Token, source []byte) string {
	var declarations []Span
	for _, declaration := range tree.Declarations {
		switch declaration.Kind {
		case DeclarationImport:
			declarations = append(declarations, tree.Imports[declaration.Index].Span)
		case DeclarationConstant:
			declarations = append(declarations, tree.Constants[declaration.Index].Span)
		case DeclarationEnum:
			declarations = append(declarations, tree.Enums[declaration.Index].Span)
		case DeclarationStructure:
			declarations = append(declarations, tree.Structures[declaration.Index].Span)
		case DeclarationFunction:
			declarations = append(declarations, tree.Functions[declaration.Index].Span)
		case DeclarationVariable:
			declarations = append(declarations, tree.Variables[declaration.Index].Span)
		case DeclarationFunctionType:
			declarations = append(declarations, tree.FunctionTypes[declaration.Index].Span)
		}
	}
	isInside := func(token Token, spans []Span) bool {
		for _, span := range spans {
			if token.Offset >= span.Offset && token.Offset+token.Length <= span.End() {
				return true
			}
		}
		return false
	}
	for _, token := range tokens {
		if token.Kind != TokenEnd && !isInside(token, declarations) {
			return "the token '" + string(token.Text(source)) + "' at offset " + decimal(int(token.Offset)) + " belongs to no declaration"
		}
	}
	for index := 1; index < len(tree.Statements); index++ {
		block := tree.Statements[index]
		if block.Kind != StatementBlock {
			continue
		}
		var children []Span
		for _, child := range tree.StatementList(block.Children) {
			children = append(children, tree.Statements[child].Span)
		}
		for _, token := range tokens {
			isBetweenBraces := token.Offset > block.Offset && token.Offset+token.Length < block.End()
			if isBetweenBraces && !isInside(token, children) {
				return "the token '" + string(token.Text(source)) + "' at offset " + decimal(int(token.Offset)) + " belongs to no statement of its block"
			}
		}
	}
	return ""
}

func robustnessSources() []string {
	sources := designModuleExamples()
	sources = append(sources, `import a "a.bokki";
import e "env" { void log(u8[] text, u32 level); f64 now(); }
export const u32 LIMIT = 0xFF + 0b1010 * size(Range);
const u8[] NAME = "가\n\x41\u{1F600}";
struct Range { u32 first; geometry.Point* corner; f32[16] cells; u8** table; }
f32[4] weights = { 1.0, 2.0e-3, 3.5, 4.0 };
export i32 run(Range* range, u8[] text) {
    u32 total = 0;
    i32 sign = -1;
    a * b = null;
    if (total > LIMIT && !(text.length == 0) || ~total != 0) { return sign; } else if (total == 'x') { total <<= 2; } else { total %= 3; }
    while (1) { if (*range.table[0] == '\'') { break; } continue; }
    { e.log(slice(text.address + 2, 5), cast(u32, total)); }
    range.cells[total & 3] = cast(f32, total) / 2.0;
    return cast(i32, total >> 1 ^ total | 4);
}
`)
	return sources
}

func TestRobustnessValidSourcesAreFullyCovered(test *testing.T) {
	for _, source := range robustnessSources() {
		parseClean(test, source)
		survive(test, []byte(source))
	}
}

func TestRobustnessTruncatedSources(test *testing.T) {
	for _, source := range robustnessSources() {
		for length := 0; length <= len(source); length++ {
			survive(test, []byte(source[:length]))
			survive(test, []byte(source[length:]))
		}
	}
}

func TestRobustnessReplacedBytes(test *testing.T) {
	replacements := []byte{'"', '\'', '\\', '{', '}', '(', ')', '[', ']', ';', ',', '.', '*', '/', '=', '?', '#', 0x00, 0x80, 0xFF, 0xE3, '\n', ' ', '0', 'x'}
	for _, source := range robustnessSources() {
		garbled := []byte(source)
		for position := range garbled {
			original := garbled[position]
			for _, replacement := range replacements {
				garbled[position] = replacement
				survive(test, garbled)
			}
			garbled[position] = original
		}
	}
}

func TestRobustnessTokenEdits(test *testing.T) {
	for _, source := range robustnessSources() {
		tokens, _ := tokenizeText(source)
		tokens = tokens[:len(tokens)-1]
		for index, token := range tokens {
			start, end := int(token.Offset), int(token.Offset+token.Length)
			removed := source[:start] + source[end:]
			doubled := source[:end] + " " + source[start:]
			survive(test, []byte(removed))
			survive(test, []byte(doubled))
			if index+1 < len(tokens) {
				next := tokens[index+1]
				nextStart, nextEnd := int(next.Offset), int(next.Offset+next.Length)
				swapped := source[:start] + source[nextStart:nextEnd] + " " + source[start:end] + source[nextEnd:]
				survive(test, []byte(swapped))
			}
		}
	}
}

// sequence is a small repeatable generator of numbers; the tests must not depend on chance.
type sequence struct {
	state uint64
}

func (numbers *sequence) next(limit int) int {
	numbers.state = numbers.state*6364136223846793005 + 1442695040888963407
	return int((numbers.state >> 33) % uint64(limit))
}

func TestRobustnessTokenSoup(test *testing.T) {
	vocabulary := strings.Fields(`if else while break continue return struct const import export
		( ) { } [ ] ; , . = += -= *= /= %= &= |= ^= <<= >>= || && | ^ & == != < <= > >= << >> + - * / % ! ~
		a b u32 f32x4 size cast slice memory true null 0 42 0xFF 0b1 1.5 2.0e-3 'x' '\n' "text" "" "a.bokki"
		++ -- -> ? : # @ $ /* */ // " ' \ 1. .5 0x 1e5 017 가`)
	numbers := sequence{state: 20261227}
	for round := 0; round < 4000; round++ {
		count := 1 + numbers.next(60)
		var text strings.Builder
		for index := 0; index < count; index++ {
			text.WriteString(vocabulary[numbers.next(len(vocabulary))])
			switch numbers.next(8) {
			case 0:
				text.WriteByte('\n')
			case 1:
			default:
				text.WriteByte(' ')
			}
		}
		survive(test, []byte(text.String()))
		survive(test, []byte("void f() { "+text.String()+"\n}"))
	}
}

func TestRobustnessRandomBytes(test *testing.T) {
	numbers := sequence{state: 5}
	for round := 0; round < 2000; round++ {
		garbage := make([]byte, numbers.next(80))
		for index := range garbage {
			garbage[index] = byte(numbers.next(256))
		}
		survive(test, garbage)
	}
	for value := 0; value < 256; value++ {
		survive(test, []byte{byte(value)})
		survive(test, []byte{'a', byte(value), 'b'})
		survive(test, []byte{'"', byte(value), '"'})
		survive(test, []byte{'\'', byte(value), '\''})
		survive(test, []byte{'"', '\\', byte(value), '"'})
		survive(test, []byte{'1', byte(value), '2'})
		survive(test, []byte{byte(value), byte(value)})
	}
}

func TestRobustnessDeepNesting(test *testing.T) {
	const depth = 100000
	shapes := []string{
		strings.Repeat("(", depth),
		"u32 a = " + strings.Repeat("(", depth),
		"u32 a = " + strings.Repeat("-", depth) + "1;",
		"u32 a = " + strings.Repeat("f(", depth),
		"u32 a = " + strings.Repeat("a[", depth),
		"u32 a = " + strings.Repeat("cast(u32[", depth),
		"u32 a = 1" + strings.Repeat(" + (1", depth),
		"void f() " + strings.Repeat("{", depth),
		"void f() { " + strings.Repeat("if (a) {", depth),
		"void f() { " + strings.Repeat("if (a) { } else ", depth),
		"void f() { " + strings.Repeat("while (a) {", depth) + strings.Repeat("}", depth) + " }",
		"u32" + strings.Repeat("*", depth) + " p;",
		"u32 a = a" + strings.Repeat(".b", depth) + ";",
		"u32 a = a" + strings.Repeat("[1]", depth) + ";",
		"u32 a = 1" + strings.Repeat(" + 1", depth) + ";",
		"u32 a" + strings.Repeat("[", depth),
		strings.Repeat("}", depth),
		strings.Repeat("struct P { ", depth),
		strings.Repeat("import ", depth),
		strings.Repeat("x = 1 ", depth),
		"void f() { " + strings.Repeat("x = 1 ", depth),
		strings.Repeat("@ ", depth),
		strings.Repeat("\"", depth),
	}
	for _, shape := range shapes {
		list := &diagnostic.List{}
		source := []byte(shape)
		tokens := Tokenize(source, testFileName, list)
		Parse(source, tokens, testFileName, list)
	}
}

func TestRobustnessLoadNeverPanics(test *testing.T) {
	sources := robustnessSources()
	files := make(map[string]string)
	for index, source := range sources {
		files["file"+decimal(index)+".bokki"] = "import next \"file" + decimal((index+1)%len(sources)) + ".bokki\";\nimport gone \"gone.bokki\";\n" + source[:len(source)*2/3]
	}
	memory := newMemoryFiles(files, nil)
	defer func() {
		if failure := recover(); failure != nil {
			test.Fatalf("panic %v", failure)
		}
	}()
	program, list := Load([]byte(`import first "file0.bokki";`), memory.options("main.bokki", parallel.NewPool(8)))
	if len(program.Files) != len(sources)+1 || !list.HasErrors() {
		test.Fatalf("got %d files", len(program.Files))
	}
}
