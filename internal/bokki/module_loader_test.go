package bokki

import (
	"strings"
	"sync"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
)

// memoryFiles is a file system in memory that counts how often each path is read.
type memoryFiles struct {
	lock     sync.Mutex
	files    map[string]string
	standard map[string]string
	reads    map[string]int
}

func newMemoryFiles(files map[string]string, standard map[string]string) *memoryFiles {
	return &memoryFiles{files: files, standard: standard, reads: make(map[string]int)}
}

func (memory *memoryFiles) readFile(path string) ([]byte, bool) {
	memory.lock.Lock()
	defer memory.lock.Unlock()
	memory.reads[path]++
	content, exists := memory.files[path]
	return []byte(content), exists
}

func (memory *memoryFiles) standardModule(name string) ([]byte, bool) {
	memory.lock.Lock()
	defer memory.lock.Unlock()
	memory.reads[StandardPathPrefix+name]++
	content, exists := memory.standard[name]
	return []byte(content), exists
}

func (memory *memoryFiles) options(path string, pool *parallel.Pool, libraries ...string) Options {
	return Options{Path: path, ReadFile: memory.readFile, StandardModule: memory.standardModule, Libraries: libraries, Pool: pool}
}

func describeProgram(program *Program) string {
	text := ""
	for index, file := range program.Files {
		text += decimal(index) + " " + file.Path
		if file.IsStandard {
			text += " standard"
		}
		text += " ->"
		for _, target := range file.ImportTargets {
			text += " " + decimal(target)
		}
		text += "\n"
	}
	return text
}

func loadSorted(source string, options Options) (*Program, []diagnostic.Diagnostic) {
	program, list := Load([]byte(source), options)
	return program, list.Sorted(program.Paths())
}

func TestLoadSingleFile(test *testing.T) {
	program, found := loadSorted("u32 a = 1;", Options{Path: "main.bokki"})
	if len(found) != 0 || len(program.Files) != 1 {
		test.Fatalf("got %d files%s", len(program.Files), describeDiagnostics(found))
	}
	entry := program.Files[0]
	if entry.Path != "main.bokki" || entry.Tree == nil || len(entry.Tokens) != 6 || len(entry.Tree.Variables) != 1 || len(entry.ImportTargets) != 0 {
		test.Fatalf("the entry file is incomplete: %+v", entry)
	}
	unnamed, _ := loadSorted("", Options{})
	if unnamed.Files[0].Path != "main.bokki" {
		test.Errorf("an empty path becomes %q, want main.bokki", unnamed.Files[0].Path)
	}
}

func TestLoadDiamondParsesEachFileOnce(test *testing.T) {
	memory := newMemoryFiles(map[string]string{
		"source/left.bokki":        `import base "shared/base.bokki"; export u32 left = 1;`,
		"source/right.bokki":       `import base "./shared/../shared/base.bokki"; export u32 right = 2;`,
		"source/shared/base.bokki": `export u32 base = 0;`,
	}, nil)
	entry := `import left "left.bokki";
import right "right.bokki";
import environment "env" { void log(u32 value); }
import again "left.bokki";
`
	program, found := loadSorted(entry, memory.options("source/main.bokki", parallel.NewPool(4)))
	if len(found) != 0 {
		test.Fatalf("unexpected diagnostics%s", describeDiagnostics(found))
	}
	want := "0 source/main.bokki -> 1 2 -1 1\n1 source/left.bokki -> 3\n2 source/right.bokki -> 3\n3 source/shared/base.bokki ->\n"
	if got := describeProgram(program); got != want {
		test.Fatalf("got:\n%swant:\n%s", got, want)
	}
	for path, count := range memory.reads {
		if count != 1 {
			test.Errorf("%s was read %d times", path, count)
		}
	}
	for _, file := range program.Files {
		if file.Tree == nil || len(file.Tokens) == 0 || len(file.ImportTargets) != len(file.Tree.Imports) {
			test.Errorf("%s is incomplete", file.Path)
		}
	}
}

func TestLoadCyclesAreAllowed(test *testing.T) {
	memory := newMemoryFiles(map[string]string{
		"main.bokki": `this text is never parsed because the entry source is given directly`,
		"a.bokki":    `import b "b.bokki"; import main "main.bokki"; export u32 a = 1;`,
		"b.bokki":    `import a "a.bokki"; import self "b.bokki"; export u32 b = 2;`,
	}, nil)
	program, found := loadSorted(`import a "a.bokki"; import me "./main.bokki";`, memory.options("main.bokki", parallel.NewPool(3)))
	if len(found) != 0 {
		test.Fatalf("unexpected diagnostics%s", describeDiagnostics(found))
	}
	want := "0 main.bokki -> 1 0\n1 a.bokki -> 2 0\n2 b.bokki -> 1 2\n"
	if got := describeProgram(program); got != want {
		test.Fatalf("got:\n%swant:\n%s", got, want)
	}
	if memory.reads["main.bokki"] != 0 {
		test.Errorf("the entry file was read again from the file system")
	}
}

func TestLoadMissingFile(test *testing.T) {
	memory := newMemoryFiles(map[string]string{
		"app/found.bokki": `import deeper "nowhere.bokki";`,
	}, map[string]string{})
	entry := "import found \"found.bokki\";\nimport missing \"missing/file.bokki\";\nimport empty \"\";\nu32 after = 1;"
	program, found := loadSorted(entry, memory.options("app/main.bokki", nil, "first", "second"))
	if len(found) != 3 {
		test.Fatalf("got %d diagnostics, want 3%s", len(found), describeDiagnostics(found))
	}
	missing := found[0]
	wantOffset := strings.Index(entry, "\"missing/file.bokki\"")
	if missing.Code != CodeImportNotFound || missing.File != "app/main.bokki" || missing.Line != 2 || missing.Offset != wantOffset || missing.Length != len("\"missing/file.bokki\"") {
		test.Errorf("wrong diagnostic for the missing file: %+v", missing)
	}
	wantHelp := "searched: app/missing/file.bokki, first/missing/file.bokki, second/missing/file.bokki, the standard modules"
	if missing.Help != wantHelp {
		test.Errorf("got help %q, want %q", missing.Help, wantHelp)
	}
	if found[1].Code != CodeImportPathEmpty || found[1].Line != 3 {
		test.Errorf("wrong diagnostic for the empty path: %+v", found[1])
	}
	if found[2].Code != CodeImportNotFound || found[2].File != "app/found.bokki" {
		test.Errorf("wrong diagnostic for the nested missing file: %+v", found[2])
	}
	want := "0 app/main.bokki -> 1 -1 -1\n1 app/found.bokki -> -1\n"
	if got := describeProgram(program); got != want {
		test.Fatalf("got:\n%swant:\n%s", got, want)
	}
	if len(program.Files[0].Tree.Variables) != 1 {
		test.Errorf("the rest of the entry file was not parsed")
	}
}

func TestLoadWithoutFileReader(test *testing.T) {
	standard := map[string]string{"heap.bokki": `export void reset() { }`}
	memory := newMemoryFiles(nil, standard)
	options := Options{Path: "main.bokki", StandardModule: memory.standardModule}
	program, found := loadSorted("import heap \"heap.bokki\";\nimport other \"other.bokki\";", options)
	if len(found) != 1 || found[0].Code != CodeImportWithoutRead || found[0].Line != 2 {
		test.Fatalf("want one diagnostic about the missing reader, got%s", describeDiagnostics(found))
	}
	want := "0 main.bokki -> 1 -1\n1 <standard>/heap.bokki standard ->\n"
	if got := describeProgram(program); got != want {
		test.Fatalf("got:\n%swant:\n%s", got, want)
	}
	_, found = loadSorted(`import other "other.bokki";`, Options{Path: "main.bokki"})
	if len(found) != 1 || found[0].Code != CodeImportWithoutRead {
		test.Fatalf("want one diagnostic about the missing reader, got%s", describeDiagnostics(found))
	}
}

func TestLoadSearchOrder(test *testing.T) {
	entry := `import a "a.bokki"; import b "b.bokki"; import c "c.bokki"; import heap "heap.bokki"; import nested "kit/tool.bokki";`
	memory := newMemoryFiles(map[string]string{
		"project/a.bokki":         `u32 fromImporterFolder;`,
		"first/a.bokki":           `u32 wrong;`,
		"second/a.bokki":          `u32 wrong;`,
		"first/b.bokki":           `u32 fromFirstLibrary;`,
		"second/b.bokki":          `u32 wrong;`,
		"second/c.bokki":          `u32 fromSecondLibrary;`,
		"second/kit/tool.bokki":   `import helper "helper.bokki"; import a "a.bokki";`,
		"second/kit/helper.bokki": `u32 nextToTheImporter;`,
	}, map[string]string{
		"a.bokki":    `u32 wrong;`,
		"b.bokki":    `u32 wrong;`,
		"heap.bokki": `import text "text.bokki"; import b "b.bokki";`,
		"text.bokki": `u32 fromStandard;`,
	})
	program, found := loadSorted(entry, memory.options("project/main.bokki", parallel.NewPool(2), "first", `second\`))
	if len(found) != 0 {
		test.Fatalf("unexpected diagnostics%s", describeDiagnostics(found))
	}
	want := `0 project/main.bokki -> 1 2 3 4 5
1 project/a.bokki ->
2 first/b.bokki ->
3 second/c.bokki ->
4 <standard>/heap.bokki standard -> 6 2
5 second/kit/tool.bokki -> 7 8
6 <standard>/text.bokki standard ->
7 second/kit/helper.bokki ->
8 first/a.bokki ->
`
	if got := describeProgram(program); got != want {
		test.Fatalf("got:\n%swant:\n%s", got, want)
	}
	firstVariable := func(index int) string {
		file := program.Files[index]
		return string(file.Tree.Variables[0].Name.Text(file.Source))
	}
	if firstVariable(1) != "fromImporterFolder" || firstVariable(2) != "fromFirstLibrary" || firstVariable(3) != "fromSecondLibrary" || firstVariable(6) != "fromStandard" || firstVariable(7) != "nextToTheImporter" {
		test.Errorf("a file came from the wrong place")
	}
}

func TestLoadWindowsPaths(test *testing.T) {
	memory := newMemoryFiles(map[string]string{
		"C:/work/app/part/one.bokki": `import two "..\\two.bokki";`,
		"C:/work/app/two.bokki":      `u32 two;`,
		"D:/kit/three.bokki":         `u32 three;`,
	}, nil)
	entry := `import one "part\\one.bokki"; import three "D:/kit/three.bokki";`
	program, found := loadSorted(entry, memory.options(`C:\work\app\main.bokki`, nil))
	if len(found) != 0 {
		test.Fatalf("unexpected diagnostics%s", describeDiagnostics(found))
	}
	want := "0 C:\\work\\app\\main.bokki -> 1 2\n1 C:/work/app/part/one.bokki -> 3\n2 D:/kit/three.bokki ->\n3 C:/work/app/two.bokki ->\n"
	if got := describeProgram(program); got != want {
		test.Fatalf("got:\n%swant:\n%s", got, want)
	}
}

func TestLoadReportsErrorsOfImportedFiles(test *testing.T) {
	memory := newMemoryFiles(map[string]string{
		"a.bokki": "u32 x = ;\nu32 y = @;",
		"b.bokki": "void f() { return 1 }",
	}, nil)
	program, found := loadSorted("import b \"b.bokki\";\nimport a \"a.bokki\";\nu32 z = 017;", memory.options("main.bokki", parallel.NewPool(4)))
	got := ""
	for _, item := range found {
		got += item.File + ":" + decimal(item.Line) + ":" + item.Code + " "
	}
	want := "main.bokki:3:B0011 b.bokki:1:B0107 a.bokki:1:B0104 a.bokki:2:B0001 "
	if got != want {
		test.Fatalf("got %s\nwant %s", got, want)
	}
	if len(program.Files) != 3 {
		test.Fatalf("got %d files", len(program.Files))
	}
}

// wideProgram builds a program of many files with shared imports, cycles, errors and missing files.
func wideProgram() (string, *memoryFiles) {
	const fileCount = 60
	files := make(map[string]string)
	name := func(index int) string {
		return "module" + decimal(index) + ".bokki"
	}
	for index := 0; index < fileCount; index++ {
		text := ""
		for _, step := range []int{1, 2, 7, 13} {
			target := (index*step + step + 3) % (fileCount + 2)
			text += "import m" + decimal(step) + " \"" + name(target) + "\";\n"
		}
		text += "export u32 value" + decimal(index) + " = " + decimal(index) + ";\n"
		if index%5 == 0 {
			text += "u32 broken = ;\nvoid f() { x = 1 y = @; }\n"
		}
		if index%11 == 0 {
			text += "import heap \"heap.bokki\";\n"
		}
		files[name(index)] = text
	}
	entry := "import first \"module0.bokki\";\nimport second \"module31.bokki\";\nu32 a = \"open;\n"
	return entry, newMemoryFiles(files, map[string]string{"heap.bokki": "export void reset() { }\nu32 bad = 1_0;"})
}

func TestLoadIsTheSameForAnyWorkerCount(test *testing.T) {
	var wantProgram string
	var wantDiagnostics string
	pools := []*parallel.Pool{nil, parallel.NewPool(1), parallel.NewPool(2), parallel.NewPool(8), parallel.NewPool(8), parallel.NewPool(32)}
	for round, pool := range pools {
		entry, memory := wideProgram()
		program, list := Load([]byte(entry), memory.options("main.bokki", pool))
		gotProgram := describeProgram(program)
		gotDiagnostics := describeDiagnostics(list.Sorted(program.Paths()))
		for path, count := range memory.reads {
			if count != 1 {
				test.Errorf("%d workers: %s was read %d times", pool.Jobs(), path, count)
			}
		}
		seen := make(map[string]bool)
		for _, file := range program.Files {
			if seen[file.Path] {
				test.Errorf("%d workers: %s appears twice", pool.Jobs(), file.Path)
			}
			seen[file.Path] = true
		}
		if round == 0 {
			wantProgram, wantDiagnostics = gotProgram, gotDiagnostics
			if len(program.Files) < 50 || !strings.Contains(gotDiagnostics, CodeImportNotFound) || !strings.Contains(gotDiagnostics, CodeNumberSuffix) {
				test.Fatalf("the test program is not what the test expects:\n%s%s", gotProgram, gotDiagnostics)
			}
			continue
		}
		if gotProgram != wantProgram {
			test.Errorf("%d workers: the program differs:\n%s\nwant:\n%s", pool.Jobs(), gotProgram, wantProgram)
		}
		if gotDiagnostics != wantDiagnostics {
			test.Errorf("%d workers: the diagnostics differ:%s\nwant:%s", pool.Jobs(), gotDiagnostics, wantDiagnostics)
		}
	}
}

func TestLoadFileOrderIsBreadthFirst(test *testing.T) {
	memory := newMemoryFiles(map[string]string{
		"a.bokki": `import c "c.bokki"; import d "d.bokki";`,
		"b.bokki": `import d "d.bokki"; import e "e.bokki";`,
		"c.bokki": `import f "f.bokki";`,
		"d.bokki": ``,
		"e.bokki": ``,
		"f.bokki": ``,
	}, nil)
	program, _ := loadSorted(`import a "a.bokki"; import b "b.bokki";`, memory.options("main.bokki", parallel.NewPool(8)))
	got := strings.Join(program.Paths(), " ")
	want := "main.bokki a.bokki b.bokki c.bokki d.bokki e.bokki f.bokki"
	if got != want {
		test.Fatalf("got %s, want %s", got, want)
	}
}

// A file never resolves an import to itself: a file with the name of a standard module imports
// that module, and only a name that nothing else has leads to the file itself.
func TestLoadNeverImportsTheImportingFile(test *testing.T) {
	test.Parallel()
	source := `import bytes "bytes.bokki"; export u32 mismatch(u32 left) { return bytes.mismatch(left); }`
	memory := newMemoryFiles(map[string]string{"bytes.bokki": source}, map[string]string{"bytes.bokki": `export u32 mismatch(u32 left) { return left + 1; }`})
	program, found := loadSorted(source, memory.options("bytes.bokki", nil))
	if len(found) != 0 {
		test.Fatalf("unexpected diagnostics:\n%s", describeDiagnostics(found))
	}
	if described := describeProgram(program); described != "0 bytes.bokki -> 1\n1 <standard>/bytes.bokki standard ->\n" {
		test.Errorf("the program is\n%s", described)
	}
	module, found := Compile([]byte(source), memory.options("bytes.bokki", nil))
	if len(found) != 0 || module == nil || len(module.Functions) == 0 {
		test.Fatalf("unexpected diagnostics:\n%s", describeDiagnostics(found))
	}

	memory = newMemoryFiles(map[string]string{"folder/bytes.bokki": source, "library/bytes.bokki": `export u32 mismatch(u32 left) { return left; }`}, nil)
	program, found = loadSorted(source, memory.options("folder/bytes.bokki", nil, "folder", "library"))
	if len(found) != 0 || describeProgram(program) != "0 folder/bytes.bokki -> 1\n1 library/bytes.bokki ->\n" {
		test.Errorf("the library folder after the file itself was not searched:\n%s%s", describeProgram(program), describeDiagnostics(found))
	}

	memory = newMemoryFiles(map[string]string{"self.bokki": `import self "self.bokki";`}, nil)
	program, found = loadSorted(`import self "self.bokki";`, memory.options("self.bokki", nil))
	if len(found) != 0 || describeProgram(program) != "0 self.bokki -> 0\n" {
		test.Errorf("a name that nothing else has leads to the file itself:\n%s%s", describeProgram(program), describeDiagnostics(found))
	}

	cycle := newMemoryFiles(map[string]string{"first.bokki": `import second "second.bokki";`, "second.bokki": `import first "first.bokki";`}, nil)
	if _, found = loadSorted(`import second "second.bokki";`, cycle.options("first.bokki", nil)); len(found) != 0 {
		test.Errorf("a cycle of two files is allowed:\n%s", describeDiagnostics(found))
	}
}

func TestLoadConfinesImportsWhenAsked(test *testing.T) {
	cases := []struct {
		entry     string
		libraries []string
		written   string
		asked     string
		code      string
	}{
		{"main.bokki", nil, "other.bokki", "other.bokki", CodeImportNotFound},
		{"main.bokki", nil, "deep/../other.bokki", "other.bokki", CodeImportNotFound},
		{"main.bokki", nil, "../other.bokki", "", CodeImportOutside},
		{"main.bokki", nil, "/etc/passwd", "", CodeImportOutside},
		{"main.bokki", nil, "C:/Windows/x.bokki", "", CodeImportOutside},
		{"main.bokki", nil, `..\\..\\x.bokki`, "", CodeImportOutside},
		{"source/app/main.bokki", nil, "../x.bokki", "", CodeImportOutside},
		{"source/app/main.bokki", nil, "part/x.bokki", "source/app/part/x.bokki", CodeImportNotFound},
		{"source/application/main.bokki", []string{"source/app"}, "../app/x.bokki", "source/app/x.bokki", CodeImportNotFound},
		{"source/app/main.bokki", []string{"../shared"}, "x.bokki", "source/app/x.bokki ../shared/x.bokki", CodeImportNotFound},
		{"source/app/main.bokki", []string{"../shared"}, "../x.bokki", "", CodeImportOutside},
		{"C:\\project\\main.bokki", nil, "../x.bokki", "", CodeImportOutside},
		{"/project/main.bokki", nil, "sub/x.bokki", "/project/sub/x.bokki", CodeImportNotFound},
	}
	for _, current := range cases {
		var lock sync.Mutex
		var asked []string
		options := Options{Path: current.entry, Libraries: current.libraries, ConfineImports: true}
		options.ReadFile = func(location string) ([]byte, bool) {
			lock.Lock()
			asked = append(asked, location)
			lock.Unlock()
			return nil, false
		}
		_, diagnostics := Load([]byte("import other \""+current.written+"\";"), options)
		sorted := diagnostics.Sorted(nil)
		if len(sorted) != 1 || sorted[0].Code != current.code {
			test.Errorf("entry %q, import %q: found %v, wanted one %s", current.entry, current.written, sorted, current.code)
		}
		if strings.Join(asked, " ") != current.asked {
			test.Errorf("entry %q, import %q: the reader was asked for %q, wanted %q", current.entry, current.written, asked, current.asked)
		}
	}
}

func TestLoadRefusesThePathWithACharacterZero(test *testing.T) {
	options := Options{ReadFile: func(string) ([]byte, bool) {
		test.Error("the reader was asked")
		return nil, false
	}}
	_, diagnostics := Load([]byte("import other \"x\\0.bokki\";"), options)
	sorted := diagnostics.Sorted(nil)
	if len(sorted) != 1 || sorted[0].Code != CodeImportPathEmpty {
		test.Errorf("found %v, wanted one %s", sorted, CodeImportPathEmpty)
	}
}
