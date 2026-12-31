package tests

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

// The documentation is tested, not trusted. Every fenced code block of the Markdown files below
// is read by its info string:
//
//	```bokki                 a whole module; it must compile without a diagnostic
//	```bokki fragment        statements; the test wraps them in a function
//	```bokki error=B0209     must fail, and report exactly the listed codes (comma separated)
//	```bokki file=a.bokki    also readable by the other blocks of the same document as "a.bokki"
//	```bokki run             the module is run by the next ```js check block
//	```js imports            optional, between the two: a JavaScript expression for the import object
//	```js check              runs in Node.js through verify.Module
//	```text diagnostic       after an error block: every "error[…]: …" and "help: …" line must be
//	                         what the compiler really reports for that block
//
// More attributes of a bokki block: feature=relaxed-simd, stack-size=N, memory-pages=N,
// memory-limit=N, inline-limit=N. Blocks of other languages are not tested.
//
// The tables of the built-in functions (docs/language.md), of the diagnostic codes
// (docs/diagnostics.md), of the standard modules (docs/standard-library.md) and of the command
// line options (docs/command-line.md) are compared with the code in both directions, so the
// test fails when something is added to the compiler and not to the documentation.

const repositoryRoot = ".."

var documentationFiles = []string{
	"docs/language.md",
	"docs/standard-library.md",
	"docs/porting-from-c.md",
	"docs/javascript-host.md",
	"docs/command-line.md",
	"docs/diagnostics.md",
	"docs/reference.txt",
	"README.md",
	"README.ko.md",
	"README.ja.md",
	"README.zh-CN.md",
	"THIRD_PARTY_NOTICES.md",
}

// Every translation must offer the same runnable pages and distinct source links.
func TestReadmeExampleGallery(test *testing.T) {
	pages, failure := filepath.Glob(filepath.Join(repositoryRoot, "examples", "example-*", "index.html"))
	if failure != nil || len(pages) != 23 {
		test.Fatalf("expected 23 example pages, found %d (%v)", len(pages), failure)
	}
	for document, language := range map[string]string{
		"README.md": "en", "README.ko.md": "ko", "README.ja.md": "ja", "README.zh-CN.md": "zh-CN",
	} {
		text := readRepositoryFile(test, document)
		const gallery = "https://multteog.github.io/cupbokki/"
		if !strings.Contains(text, "]("+gallery+"?lang="+language+")") {
			test.Errorf("%s: missing localized gallery link", document)
		}
		for _, match := range markdownLinkPattern.FindAllStringSubmatch(text, -1) {
			if strings.HasPrefix(match[1], gallery+"example-") && !strings.Contains(match[1]+"&", "?lang="+language+"&") {
				test.Errorf("%s: incorrect language in %s", document, match[1])
			}
		}
		if strings.Contains(text, "](examples/README.md)") {
			test.Errorf("%s: the gallery must stay in the current language", document)
		}
		for _, page := range pages {
			folder := filepath.Base(filepath.Dir(page))
			link := gallery + folder + "/index.html?lang=" + language
			preview := "docs/screenshots/" + strings.TrimPrefix(folder, "example-") + ".png"
			if _, failure := os.Stat(filepath.Join(repositoryRoot, preview)); failure != nil {
				test.Fatal(failure)
			}
			found := false
			for row := range strings.Lines(text) {
				if strings.Contains(row, `href="`+strings.ReplaceAll(link, "&", "&amp;")+`"`) && strings.Contains(row, `src="`+preview+`"`) &&
					strings.Contains(row, "]("+link+")") && strings.Contains(row, "](examples/"+folder+"/scene.bokki)") {
					found = true
					break
				}
			}
			if !found {
				test.Errorf("%s: missing preview, live demo or source for %s", document, folder)
			}
		}
	}
}

// TestReadmeQuickStart runs the host exactly as printed in every translation.
func TestReadmeQuickStart(test *testing.T) {
	for _, document := range documentationFiles {
		if !strings.HasPrefix(document, "README.") {
			continue
		}
		test.Run(document, func(test *testing.T) {
			var source, host, boundHost string
			for _, block := range readDocumentationBlocks(test, document) {
				switch block.language {
				case "bokki":
					if strings.Contains(block.content, "export f32 speed(") {
						source = block.content
					}
				case "js":
					if strings.Contains(block.content, "speed.wasm") {
						host = block.content
					} else if strings.Contains(block.content, "speed.mjs") {
						boundHost = block.content
					}
				}
			}
			if source == "" || host == "" || boundHost == "" {
				test.Fatal("missing speed example or Node.js host")
			}
			options := cupbokki.DefaultOptions()
			options.Validate = true
			options.EmitWat = true
			result := cupbokki.CompileBokki([]byte(source), options)
			if !result.Ok || len(result.Wasm) != 64 || !strings.Contains(string(result.Wat), "f32.sqrt") {
				test.Fatalf("unexpected speed example output (%d bytes): %v", len(result.Wasm), result.Diagnostics)
			}
			options.EmitTypeScript = true
			options.WasmFilename = "speed.wasm"
			bound := cupbokki.CompileBokki([]byte(source), options)
			if !bound.Ok || len(bound.TypeScript) == 0 || string(bound.Wasm) != string(result.Wasm) {
				test.Fatalf("unexpected binding output: %v", bound.Diagnostics)
			}
			if output := verify.Node(test, boundHost, map[string][]byte{"speed.wasm": result.Wasm, "speed.mjs": bound.JS}); output != "5" {
				test.Fatalf("bound speed(3, 4) printed %q", output)
			}
			if output := verify.Node(test, host, map[string][]byte{"speed.wasm": result.Wasm}); output != "5" {
				test.Fatalf("speed(3, 4) printed %q", output)
			}
		})
	}
}

type documentationBlock struct {
	document   string
	line       int
	language   string
	attributes map[string]string
	content    string
}

func (block *documentationBlock) has(name string) bool {
	_, exists := block.attributes[name]
	return exists
}

func (block *documentationBlock) label() string {
	return block.document + ":" + strconv.Itoa(block.line)
}

func readRepositoryFile(test testing.TB, name string) string {
	test.Helper()
	content, failure := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(name)))
	if failure != nil {
		test.Fatalf("cannot read %s: %v", name, failure)
	}
	return strings.ReplaceAll(string(content), "\r\n", "\n")
}

// readDocumentationBlocks returns the fenced code blocks of one document in order.
func readDocumentationBlocks(test testing.TB, document string) []documentationBlock {
	test.Helper()
	var blocks []documentationBlock
	lines := strings.Split(readRepositoryFile(test, document), "\n")
	isInside := false
	fence := ""
	var current documentationBlock
	var body []string
	for number, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !isInside {
			if !strings.HasPrefix(trimmed, "```") {
				continue
			}
			fence = trimmed[:len(trimmed)-len(strings.TrimLeft(trimmed, "`"))]
			words := strings.Fields(trimmed[len(fence):])
			current = documentationBlock{document: document, line: number + 1, attributes: map[string]string{}}
			if len(words) > 0 {
				current.language = words[0]
				for _, word := range words[1:] {
					name, value, _ := strings.Cut(word, "=")
					current.attributes[name] = value
				}
			}
			body = body[:0]
			isInside = true
			continue
		}
		if trimmed == fence {
			current.content = strings.Join(body, "\n") + "\n"
			blocks = append(blocks, current)
			isInside = false
			continue
		}
		body = append(body, line)
	}
	if isInside {
		test.Fatalf("%s:%d: the code block is not closed", document, current.line)
	}
	return blocks
}

var knownBokkiAttributes = map[string]bool{
	"fragment": true, "error": true, "file": true, "run": true, "feature": true,
	"stack-size": true, "memory-pages": true, "memory-limit": true, "inline-limit": true,
}

func documentationOptions(test testing.TB, block *documentationBlock, siblings map[string]string) cupbokki.Options {
	test.Helper()
	options := cupbokki.DefaultOptions()
	options.Validate = true
	options.Path = "example.bokki"
	if block.has("file") {
		options.Path = block.attributes["file"]
	}
	options.ReadFile = func(location string) ([]byte, bool) {
		content, exists := siblings[path.Base(strings.ReplaceAll(location, "\\", "/"))]
		return []byte(content), exists
	}
	number := func(name string) uint32 {
		parsed, failure := strconv.ParseUint(block.attributes[name], 10, 32)
		if failure != nil {
			test.Fatalf("%s: the attribute %s needs a number", block.label(), name)
		}
		return uint32(parsed)
	}
	for name, value := range block.attributes {
		switch name {
		case "feature":
			if value != "relaxed-simd" {
				test.Fatalf("%s: unknown feature %q", block.label(), value)
			}
			options.RelaxedSimd = true
		case "stack-size":
			options.StackSize = number(name)
		case "memory-pages":
			options.MemoryPages = number(name)
		case "memory-limit":
			options.MemoryLimit = number(name)
		case "inline-limit":
			options.InlineLimit = number(name)
		default:
			if !knownBokkiAttributes[name] {
				test.Fatalf("%s: unknown attribute %q of a bokki block", block.label(), name)
			}
		}
	}
	return options
}

func documentationSource(block *documentationBlock) string {
	if block.has("fragment") {
		return "export void documentationFragment() {\n" + block.content + "}\n"
	}
	return block.content
}

func diagnosticReport(diagnostics []cupbokki.Diagnostic) string {
	var report strings.Builder
	for _, item := range diagnostics {
		report.WriteString(item.File + ":" + strconv.Itoa(item.Line) + ":" + strconv.Itoa(item.Column) + ": " + item.Severity.String() + "[" + item.Code + "]: " + item.Message + "\n")
		if item.Help != "" {
			report.WriteString("  help: " + item.Help + "\n")
		}
	}
	return report.String()
}

func TestDocumentationCodeBlocks(test *testing.T) {
	for _, document := range documentationFiles {
		_, statFailure := os.Stat(filepath.Join(repositoryRoot, filepath.FromSlash(document)))
		if statFailure != nil {
			test.Errorf("%s is missing", document)
			continue
		}
		blocks := readDocumentationBlocks(test, document)
		siblings := map[string]string{}
		for index := range blocks {
			block := &blocks[index]
			if block.language != "bokki" || !block.has("file") {
				continue
			}
			name := block.attributes["file"]
			if _, exists := siblings[name]; exists {
				test.Fatalf("%s: the file name %q is used twice in the document", block.label(), name)
			}
			siblings[name] = block.content
		}
		for index := range blocks {
			block := &blocks[index]
			following := blocks[index+1:]
			switch {
			case block.language == "bokki":
				test.Run(block.label(), func(test *testing.T) {
					test.Parallel()
					checkBokkiBlock(test, block, following, siblings)
				})
			case block.language == "js" && (block.has("check") || block.has("imports")):
				isAttached := false
				for back := index - 1; back >= 0 && !isAttached; back-- {
					previous := &blocks[back]
					if previous.language == "bokki" {
						isAttached = previous.has("run")
						break
					}
					if !(previous.language == "js" && previous.has("imports")) {
						break
					}
				}
				if !isAttached {
					test.Errorf("%s: a js check or js imports block must follow a bokki run block", block.label())
				}
			case block.language == "text" && block.has("diagnostic"):
				isAttached := index > 0 && blocks[index-1].language == "bokki" && blocks[index-1].has("error")
				if !isAttached {
					test.Errorf("%s: a text diagnostic block must follow a bokki error block", block.label())
				}
			}
		}
	}
}

func checkBokkiBlock(test *testing.T, block *documentationBlock, following []documentationBlock, siblings map[string]string) {
	options := documentationOptions(test, block, siblings)
	result := cupbokki.CompileBokki([]byte(documentationSource(block)), options)
	if block.has("error") {
		checkExpectedErrors(test, block, following, result)
		return
	}
	if !result.Ok || len(result.Diagnostics) != 0 {
		test.Fatalf("%s: the block does not compile:\n%s", block.label(), diagnosticReport(result.Diagnostics))
	}
	if !block.has("run") {
		return
	}
	imports := ""
	position := 0
	if position < len(following) && following[position].language == "js" && following[position].has("imports") {
		imports = strings.TrimSpace(following[position].content)
		position++
	}
	if position >= len(following) || following[position].language != "js" || !following[position].has("check") {
		test.Fatalf("%s: a bokki run block must be followed by a js check block", block.label())
	}
	verify.Module(test, result.Wasm, imports, following[position].content)
}

func checkExpectedErrors(test *testing.T, block *documentationBlock, following []documentationBlock, result cupbokki.Result) {
	if result.Ok {
		test.Fatalf("%s: the block compiles, but it is marked error=%s", block.label(), block.attributes["error"])
	}
	found := map[string]bool{}
	for _, item := range result.Diagnostics {
		found[item.Code] = true
	}
	wanted := map[string]bool{}
	for _, code := range strings.Split(block.attributes["error"], ",") {
		wanted[code] = true
	}
	if !sameSet(found, wanted) {
		test.Fatalf("%s: the block is marked error=%s, but the compiler reports:\n%s", block.label(), block.attributes["error"], diagnosticReport(result.Diagnostics))
	}
	if len(following) == 0 || following[0].language != "text" || !following[0].has("diagnostic") {
		return
	}
	shown := &following[0]
	for _, line := range strings.Split(shown.content, "\n") {
		line = strings.TrimSpace(line)
		isKnown := false
		switch {
		case strings.Contains(line, "error["):
			text := line[strings.Index(line, "error["):]
			for _, item := range result.Diagnostics {
				isKnown = isKnown || text == "error["+item.Code+"]: "+item.Message
			}
		case strings.HasPrefix(line, "help: "):
			for _, item := range result.Diagnostics {
				isKnown = isKnown || line == "help: "+item.Help
			}
		default:
			continue
		}
		if !isKnown {
			test.Errorf("%s: the compiler does not print %q for the block before; it prints:\n%s", shown.label(), line, diagnosticReport(result.Diagnostics))
		}
	}
}

func sameSet(left map[string]bool, right map[string]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for name := range left {
		if !right[name] {
			return false
		}
	}
	return true
}

func sortedNames(set map[string]bool) []string {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// compareSets reports what the documentation lacks and what it has too much.
func compareSets(test *testing.T, subject string, documented map[string]bool, existing map[string]bool) {
	test.Helper()
	for _, name := range sortedNames(existing) {
		if !documented[name] {
			test.Errorf("%s: %s exists in the code but is not documented", subject, name)
		}
	}
	for _, name := range sortedNames(documented) {
		if !existing[name] {
			test.Errorf("%s: %s is documented but does not exist in the code", subject, name)
		}
	}
}

// ───────────────────────────── built-in functions ─────────────────────────────

// A built-in function is documented in docs/language.md as a code span of this form, anywhere
// between the lines "<!-- builtins:start -->" and "<!-- builtins:end -->":
//
//	`f32x4.load_lane(f32*, f32x4, lane) -> f32x4`
//
// The parameter "lane" stands for a constant lane number, "pointer" for any pointer and
// "vector" for any vector type.
var builtinSignaturePattern = regexp.MustCompile("`([a-z0-9]+)\\.([a-z0-9_]+)\\(([^`)]*)\\) -> ([a-z0-9*\\[\\]]+)`")

type documentedBuiltin struct {
	namespace  string
	name       string
	parameters []string
	result     string
}

func (builtin *documentedBuiltin) signature() string {
	return builtin.namespace + "." + builtin.name + "(" + strings.Join(builtin.parameters, ", ") + ") -> " + builtin.result
}

func readDocumentedBuiltins(test *testing.T) []documentedBuiltin {
	test.Helper()
	text := readRepositoryFile(test, "docs/language.md")
	var builtins []documentedBuiltin
	seen := map[string]bool{}
	rest := text
	sectionCount := 0
	for {
		start := strings.Index(rest, "<!-- builtins:start -->")
		if start < 0 {
			break
		}
		rest = rest[start:]
		end := strings.Index(rest, "<!-- builtins:end -->")
		if end < 0 {
			test.Fatalf("docs/language.md: a builtins:start marker has no builtins:end")
		}
		sectionCount++
		for _, match := range builtinSignaturePattern.FindAllStringSubmatch(rest[:end], -1) {
			builtin := documentedBuiltin{namespace: match[1], name: match[2], result: match[4]}
			for _, parameter := range strings.Split(match[3], ",") {
				parameter = strings.TrimSpace(parameter)
				if parameter != "" {
					builtin.parameters = append(builtin.parameters, parameter)
				}
			}
			if seen[builtin.signature()] {
				test.Errorf("docs/language.md: %s is documented twice", builtin.signature())
			}
			seen[builtin.signature()] = true
			builtins = append(builtins, builtin)
		}
		rest = rest[end:]
	}
	if sectionCount == 0 {
		test.Fatalf("docs/language.md has no builtins:start marker")
	}
	return builtins
}

var vectorTypeNames = []string{"v128", "i8x16", "u8x16", "i16x8", "u16x8", "i32x4", "u32x4", "f32x4", "i64x2", "u64x2", "f64x2"}
var builtinNamespaces = append([]string{"memory", "i32", "u32", "i64", "u64", "f32", "f64", "i8", "u8", "i16", "u16"}, vectorTypeNames...)

var kindConstantNames = map[string]string{
	"kindI32": "i32", "kindU32": "u32", "kindI64": "i64", "kindU64": "u64", "kindF32": "f32", "kindF64": "f64",
	"kindMemory": "memory", "kindV128": "v128", "kindI8x16": "i8x16", "kindU8x16": "u8x16", "kindI16x8": "i16x8",
	"kindU16x8": "u16x8", "kindI32x4": "i32x4", "kindU32x4": "u32x4", "kindF32x4": "f32x4", "kindI64x2": "i64x2",
	"kindU64x2": "u64x2", "kindF64x2": "f64x2",
}

// comparisonMaskNames gives the lane type of the result of a comparison.
var comparisonMaskNames = map[string]string{
	"i8x16": "i8x16", "u8x16": "i8x16", "i16x8": "i16x8", "u16x8": "i16x8", "i32x4": "i32x4", "u32x4": "i32x4",
	"f32x4": "i32x4", "i64x2": "i64x2", "u64x2": "i64x2", "f64x2": "i64x2",
}

var scalarBuiltinRowPattern = regexp.MustCompile(`\{(kind\w+), "(\w+)", wasm\.\w+, (\d), \[3\]typeKind\{([^}]*)\}, (kind\w+)\}`)
var tableRowStartPattern = regexp.MustCompile(`(?m)^\s*\{kind\w+, "`)
var vectorBuiltinRowPattern = regexp.MustCompile(`\{(kind\w+), "(\w+)", wasm\.\w+, (form\w+), (kind\w+)\}`)

func kindName(test *testing.T, constant string) string {
	test.Helper()
	name, exists := kindConstantNames[strings.TrimSpace(constant)]
	if !exists {
		test.Fatalf("the test does not know the kind %q; add it to kindConstantNames", constant)
	}
	return name
}

// readBuiltinTables reads the rows of builtinTable and vectorBuiltinTable from the source of the
// compiler and gives the signature of each row as the documentation writes it.
func readBuiltinTables(test *testing.T) map[string]bool {
	test.Helper()
	signatures := map[string]bool{}
	scalarSource := readRepositoryFile(test, "internal/bokki/builtins.go")
	scalarRows := scalarBuiltinRowPattern.FindAllStringSubmatch(scalarSource, -1)
	if len(scalarRows) != len(tableRowStartPattern.FindAllString(scalarSource, -1)) {
		test.Errorf("internal/bokki/builtins.go: the test read %d rows of builtinTable, which is not every row; the pattern of the test is out of date", len(scalarRows))
	}
	for _, row := range scalarRows {
		var parameters []string
		for _, parameter := range strings.Split(row[4], ",") {
			if strings.TrimSpace(parameter) != "" {
				parameters = append(parameters, kindName(test, parameter))
			}
		}
		builtin := documentedBuiltin{namespace: kindName(test, row[1]), name: row[2], parameters: parameters, result: kindName(test, row[5])}
		signatures[builtin.signature()] = true
	}
	vectorSource := readRepositoryFile(test, "internal/bokki/vector_builtin_table.go")
	tableStart := strings.Index(vectorSource, "var vectorBuiltinTable")
	if tableStart < 0 {
		test.Fatalf("internal/bokki/vector_builtin_table.go has no vectorBuiltinTable")
	}
	vectorRows := vectorBuiltinRowPattern.FindAllStringSubmatch(vectorSource[tableStart:], -1)
	if len(vectorRows) != len(tableRowStartPattern.FindAllString(vectorSource[tableStart:], -1)) {
		test.Errorf("internal/bokki/vector_builtin_table.go: the test read %d rows of vectorBuiltinTable, which is not every row; the pattern of the test is out of date", len(vectorRows))
	}
	for _, row := range vectorRows {
		namespace, operand := kindName(test, row[1]), kindName(test, row[4])
		builtin := documentedBuiltin{namespace: namespace, name: row[2], result: namespace}
		switch row[3] {
		case "formOne":
			builtin.parameters = []string{operand}
		case "formTwo":
			builtin.parameters = []string{operand, operand}
		case "formThree":
			builtin.parameters = []string{operand, operand, operand}
		case "formTruth":
			builtin.parameters = []string{operand}
			builtin.result = "i32"
		case "formBits":
			builtin.parameters = []string{operand}
			builtin.result = "u32"
		case "formSelect":
			builtin.parameters = []string{namespace, namespace, comparisonMaskNames[namespace]}
		case "formAccumulate":
			builtin.parameters = []string{operand, operand, namespace}
		default:
			test.Fatalf("the test does not know the form %q of vectorBuiltinTable", row[3])
		}
		signatures[builtin.signature()] = true
	}
	return signatures
}

var memberLiteralPattern = regexp.MustCompile(`"([a-z][a-z0-9_]*)"`)

// builtinExists asks the compiler whether namespace.name is a built-in function: a call without
// arguments then compiles, or fails only because arguments are missing (B0216).
func builtinExists(namespace string, name string) bool {
	options := cupbokki.DefaultOptions()
	options.RelaxedSimd = true
	source := "void probe() {\n    " + namespace + "." + name + "();\n}\n"
	result := cupbokki.CompileBokki([]byte(source), options)
	if result.Ok {
		return true
	}
	takesArguments := false
	for _, item := range result.Diagnostics {
		takesArguments = takesArguments || item.Code == "B0216"
	}
	return takesArguments
}

// TestDocumentationListsEveryBuiltin compares the built-in functions of docs/language.md with
// the compiler: every row of the two tables has its signature in the documentation, every
// built-in the compiler generates by code (load, splat, make, memory.copy, …) is documented in
// each name space where it exists, and nothing is documented that does not exist.
func TestDocumentationListsEveryBuiltin(test *testing.T) {
	documented := readDocumentedBuiltins(test)
	documentedSignatures := map[string]bool{}
	documentedPairs := map[string]bool{}
	candidates := map[string]bool{}
	for index := range documented {
		documentedSignatures[documented[index].signature()] = true
		documentedPairs[documented[index].namespace+"."+documented[index].name] = true
		candidates[documented[index].name] = true
	}
	tableSignatures := readBuiltinTables(test)
	tablePairs := map[string]bool{}
	for signature := range tableSignatures {
		tablePairs[signature[:strings.Index(signature, "(")]] = true
	}
	for _, name := range sortedNames(tableSignatures) {
		if !documentedSignatures[name] {
			test.Errorf("docs/language.md: the built-in %s is a row of the compiler's table but is not documented", name)
		}
	}
	for index := range documented {
		pair := documented[index].namespace + "." + documented[index].name
		if tablePairs[pair] && !tableSignatures[documented[index].signature()] {
			test.Errorf("docs/language.md: %s is documented, but the compiler's table has no such row", documented[index].signature())
		}
	}
	for _, file := range []string{"builtins.go", "vector_builtins.go", "vector_builtin_table.go", "vector.go"} {
		for _, match := range memberLiteralPattern.FindAllStringSubmatch(readRepositoryFile(test, "internal/bokki/"+file), -1) {
			candidates[match[1]] = true
		}
	}
	existingPairs := map[string]bool{}
	for _, namespace := range builtinNamespaces {
		for name := range candidates {
			if builtinExists(namespace, name) {
				existingPairs[namespace+"."+name] = true
			}
		}
	}
	compareSets(test, "docs/language.md, built-in functions", documentedPairs, existingPairs)
}

// builtinPlaceholderType gives a type for the two words that stand for several types in a
// documented signature: "pointer" is any pointer and "vector" is any vector.
func builtinPlaceholderType(name string) string {
	switch name {
	case "pointer":
		return "u16*"
	case "vector":
		return "i16x8"
	}
	return name
}

// TestDocumentedBuiltinSignaturesCompile calls every documented built-in with arguments of the
// documented types and stores the result in a variable of the documented type.
func TestDocumentedBuiltinSignaturesCompile(test *testing.T) {
	for _, builtin := range readDocumentedBuiltins(test) {
		var source strings.Builder
		var arguments []string
		source.WriteString("void probe(")
		parameterCount := 0
		for _, parameter := range builtin.parameters {
			if parameter == "lane" {
				arguments = append(arguments, "0")
				continue
			}
			parameter = builtinPlaceholderType(parameter)
			if parameterCount > 0 {
				source.WriteString(", ")
			}
			name := "argument" + strconv.Itoa(parameterCount)
			source.WriteString(parameter + " " + name)
			arguments = append(arguments, name)
			parameterCount++
		}
		call := builtin.namespace + "." + builtin.name + "(" + strings.Join(arguments, ", ") + ")"
		source.WriteString(") {\n")
		if builtin.result == "void" {
			source.WriteString("    " + call + ";\n")
		} else {
			source.WriteString("    " + builtinPlaceholderType(builtin.result) + " result = " + call + ";\n")
		}
		source.WriteString("}\n")
		options := cupbokki.DefaultOptions()
		options.RelaxedSimd = true
		result := cupbokki.CompileBokki([]byte(source.String()), options)
		if !result.Ok || len(result.Diagnostics) != 0 {
			test.Errorf("docs/language.md: %s does not compile as documented:\n%s%s", builtin.signature(), source.String(), diagnosticReport(result.Diagnostics))
		}
	}
}

// ───────────────────────────── diagnostic codes ─────────────────────────────

var codeConstantPattern = regexp.MustCompile(`(?m)^\s*(?:const\s+)?\w+\s*=\s*"([BWVXT]\d{4})"`)
var documentedCodePattern = regexp.MustCompile("(?m)^\\| `([BWVXT]\\d{4})` \\|")

// TestDocumentationListsEveryDiagnosticCode compares the rows of docs/diagnostics.md, which
// start with "| `B0101` |", with the code constants of the compiler.
func TestDocumentationListsEveryDiagnosticCode(test *testing.T) {
	existing := map[string]bool{}
	sources := []string{"cupbokki.go"}
	for _, folder := range []string{"internal/bokki", "internal/wat", "internal/wasm", "command/cupbokki"} {
		entries, failure := os.ReadDir(filepath.Join(repositoryRoot, filepath.FromSlash(folder)))
		if failure != nil {
			test.Fatalf("cannot list %s: %v", folder, failure)
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
				sources = append(sources, folder+"/"+name)
			}
		}
	}
	for _, source := range sources {
		for _, match := range codeConstantPattern.FindAllStringSubmatch(readRepositoryFile(test, source), -1) {
			existing[match[1]] = true
		}
	}
	if len(existing) < 100 {
		test.Fatalf("the test found only %d diagnostic codes in the code; its pattern is out of date", len(existing))
	}
	documented := map[string]bool{}
	for _, match := range documentedCodePattern.FindAllStringSubmatch(readRepositoryFile(test, "docs/diagnostics.md"), -1) {
		if documented[match[1]] {
			test.Errorf("docs/diagnostics.md: %s has two rows", match[1])
		}
		documented[match[1]] = true
	}
	compareSets(test, "docs/diagnostics.md", documented, existing)
}

// ───────────────────────────── standard modules ─────────────────────────────

var exportedFunctionPattern = regexp.MustCompile(`(?m)^export ([^\n={]+\))\s*\{`)
var exportedOtherPattern = regexp.MustCompile(`(?m)^export (struct \w+|const [^\n=]+|[^\n=(){]+)\s*[={;]`)
var documentedMemberPattern = regexp.MustCompile("(?m)^#{2,6} `(\\w+)\\.(\\w+)`")

// TestDocumentationListsEveryStandardExport compares docs/standard-library.md with the modules
// in library/: every exported function, structure, constant and variable has a heading of the
// form "### `module.name`", and the prototype of every exported function appears in the
// document, and in docs/reference.txt, exactly as the module declares it.
func TestDocumentationListsEveryStandardExport(test *testing.T) {
	document := readRepositoryFile(test, "docs/standard-library.md")
	compact := readRepositoryFile(test, "docs/reference.txt")
	entries, failure := os.ReadDir(filepath.Join(repositoryRoot, "library"))
	if failure != nil {
		test.Fatalf("cannot list library: %v", failure)
	}
	existing := map[string]bool{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".bokki") {
			continue
		}
		module := strings.TrimSuffix(entry.Name(), ".bokki")
		source := readRepositoryFile(test, "library/"+entry.Name())
		for _, match := range exportedFunctionPattern.FindAllStringSubmatch(source, -1) {
			prototype := strings.Join(strings.Fields(match[1]), " ")
			name := prototype[:strings.Index(prototype, "(")]
			name = name[strings.LastIndex(name, " ")+1:]
			existing[module+"."+name] = true
			if !strings.Contains(document, prototype) {
				test.Errorf("docs/standard-library.md: the prototype of %s.%s is not in the document as the module declares it: %s", module, name, prototype)
			}
			if !strings.Contains(compact, prototype) {
				test.Errorf("docs/reference.txt: the prototype of %s.%s is not in the list of the standard library: %s", module, name, prototype)
			}
		}
		for _, match := range exportedOtherPattern.FindAllStringSubmatch(source, -1) {
			words := strings.Fields(match[1])
			existing[module+"."+words[len(words)-1]] = true
		}
	}
	documented := map[string]bool{}
	for _, match := range documentedMemberPattern.FindAllStringSubmatch(document, -1) {
		documented[match[1]+"."+match[2]] = true
	}
	compareSets(test, "docs/standard-library.md", documented, existing)
}

// ───────────────────────────── command line options ─────────────────────────────

var optionPattern = regexp.MustCompile(`--[a-z][a-z-]*[a-z]`)

// TestDocumentationListsEveryOption compares the options named by cupbokki --help with the
// options that docs/command-line.md names outside its text blocks, which quote messages.
func TestDocumentationListsEveryOption(test *testing.T) {
	existing := map[string]bool{}
	for _, option := range optionPattern.FindAllString(readRepositoryFile(test, "command/cupbokki/help.go"), -1) {
		existing[option] = true
	}
	document := readRepositoryFile(test, "docs/command-line.md")
	for _, block := range readDocumentationBlocks(test, "docs/command-line.md") {
		if block.language == "text" {
			document = strings.Replace(document, block.content, "", 1)
		}
	}
	documented := map[string]bool{}
	for _, option := range optionPattern.FindAllString(document, -1) {
		documented[option] = true
	}
	compareSets(test, "docs/command-line.md", documented, existing)
}

// ───────────────────────────── links ─────────────────────────────

var markdownLinkPattern = regexp.MustCompile(`\]\(([^)\s]+)\)`)
var inlineCodePattern = regexp.MustCompile("`[^`\\n]*`")
var markdownHeadingPattern = regexp.MustCompile(`(?m)^#{1,6} +(.+?)\s*$`)

// headingAnchors gives the anchors a Markdown renderer makes for the headings of a document:
// lower case, without anything but letters, digits, '-', '_' and spaces, spaces as '-', and a
// number after the anchor of a repeated heading.
func headingAnchors(test *testing.T, document string) map[string]bool {
	test.Helper()
	text := readRepositoryFile(test, document)
	for _, block := range readDocumentationBlocks(test, document) {
		text = strings.Replace(text, block.content, "", 1)
	}
	anchors := map[string]bool{}
	for _, match := range markdownHeadingPattern.FindAllStringSubmatch(text, -1) {
		var anchor strings.Builder
		for _, character := range strings.ToLower(match[1]) {
			switch {
			case character == ' ':
				anchor.WriteRune('-')
			case character == '-' || character == '_' || unicode.IsLetter(character) || unicode.IsDigit(character):
				anchor.WriteRune(character)
			}
		}
		name := anchor.String()
		for repeat := 1; anchors[name]; repeat++ {
			name = anchor.String() + "-" + strconv.Itoa(repeat)
		}
		anchors[name] = true
	}
	return anchors
}

// TestDocumentationLinks checks every relative link of the documents: the file exists, and the
// part after '#' is the anchor of a heading of that file.
func TestDocumentationLinks(test *testing.T) {
	for _, document := range documentationFiles {
		text := readRepositoryFile(test, document)
		for _, block := range readDocumentationBlocks(test, document) {
			text = strings.Replace(text, block.content, "", 1)
		}
		text = inlineCodePattern.ReplaceAllString(text, "")
		for _, match := range markdownLinkPattern.FindAllStringSubmatch(text, -1) {
			link := match[1]
			if strings.Contains(link, "://") || strings.HasPrefix(link, "mailto:") {
				continue
			}
			file, anchor, _ := strings.Cut(link, "#")
			target := document
			if file != "" {
				target = path.Join(path.Dir(document), file)
			}
			information, failure := os.Stat(filepath.Join(repositoryRoot, filepath.FromSlash(target)))
			if failure != nil {
				if !strings.HasPrefix(document, "README.") && (target == "examples" || strings.HasPrefix(target, "examples/")) {
					continue
				}
				test.Errorf("%s: the link %s leads to no file", document, link)
				continue
			}
			if anchor == "" || information.IsDir() {
				continue
			}
			if !headingAnchors(test, target)[anchor] {
				test.Errorf("%s: the link %s names no heading of %s", document, link, target)
			}
		}
	}
}
