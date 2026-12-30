package bokki

import (
	"bytes"
	"path"
	"strings"
	"sync"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

// NoImportTarget marks an import that leads to no file: a host import block or a file that was not found.
const NoImportTarget = -1

// StandardPathPrefix starts the path of a module that came from Options.StandardModule.
const StandardPathPrefix = "<standard>/"

const defaultEntryPath = "main.bokki"

// File is one source file of a program.
type File struct {
	// Path names the file in diagnostics. The entry file keeps Options.Path as it was given.
	// Other files have the resolved path with forward slashes, or StandardPathPrefix and the module name.
	Path string
	// IsStandard is set for a module that came from Options.StandardModule.
	IsStandard bool
	Source     []byte
	Tokens     []Token
	Tree       *Tree
	// ImportTargets runs parallel to Tree.Imports: the index in Program.Files of the imported file,
	// or NoImportTarget.
	ImportTargets []int

	identity string
	syntax   *parseScratch
}

// Program is the entry file and every file it imports, directly or through other files.
//
// Files[0] is the entry file. The others follow in breadth-first order: first the files the entry
// file imports, in the order of its import declarations, then the files those import, and so on.
// A file reached more than once keeps the place of its first appearance. The order depends only
// on the sources, never on the number of workers.
type Program struct {
	Files []*File
}

// Paths returns the path of every file in program order, as diagnostic.List.Sorted expects.
func (program *Program) Paths() []string {
	paths := make([]string, len(program.Files))
	for index, file := range program.Files {
		paths[index] = file.Path
	}
	return paths
}

type sourceRead struct {
	once    sync.Once
	content []byte
	found   bool
}

// sourceCache reads every path at most once, however many files import it at the same time.
type sourceCache struct {
	lock    sync.Mutex
	entries map[string]*sourceRead
}

func (cache *sourceCache) read(identity string, load func() ([]byte, bool)) ([]byte, bool) {
	cache.lock.Lock()
	entry, exists := cache.entries[identity]
	if !exists {
		entry = &sourceRead{}
		cache.entries[identity] = entry
	}
	cache.lock.Unlock()
	entry.once.Do(func() {
		entry.content, entry.found = load()
	})
	return entry.content, entry.found
}

type resolvedImport struct {
	found      bool
	isStandard bool
	identity   string
	path       string
	content    []byte
}

func usesForwardSlashes(location string) string {
	return strings.ReplaceAll(location, "\\", "/")
}

func isAbsoluteLocation(location string) bool {
	hasDrive := len(location) >= 2 && location[1] == ':'
	return strings.HasPrefix(location, "/") || hasDrive
}

type loader struct {
	recycle bool
	options Options
	cache   sourceCache
	// roots are the folders a confined compilation reads from: the folder of the entry file and
	// the library folders.
	roots []string
}

// isInsideFolder tells, from the two paths alone, whether a cleaned path lies in a cleaned
// folder or below it. The folder "." holds every relative path that does not climb out of it.
func isInsideFolder(location string, folder string) bool {
	if folder == "." {
		return !isAbsoluteLocation(location) && location != ".." && !strings.HasPrefix(location, "../")
	}
	if folder == "/" {
		return strings.HasPrefix(location, "/")
	}
	return strings.HasPrefix(location, folder+"/")
}

// isAllowed tells whether the loader may ask the file reader for a path.
func (loader *loader) isAllowed(candidate string) bool {
	if !loader.options.ConfineImports {
		return true
	}
	for _, root := range loader.roots {
		if isInsideFolder(candidate, root) {
			return true
		}
	}
	return false
}

// resolve finds the file an import names: next to the importing file, then in each library folder
// in the order given, then among the standard modules. The importing file itself is passed over,
// so that a file with the name of a standard module can import that module; namesItself tells
// that this happened. Only when nothing else has the name does the import lead to the file itself.
func (loader *loader) resolve(importer *File, written string) (result resolvedImport, searched []string, namesItself bool, isRefused bool) {
	location := usesForwardSlashes(written)
	var candidates []string
	if isAbsoluteLocation(location) {
		candidates = append(candidates, path.Clean(location))
	} else {
		if !importer.IsStandard {
			candidates = append(candidates, path.Join(path.Dir(importer.identity), location))
		}
		for _, folder := range loader.options.Libraries {
			candidates = append(candidates, path.Join(usesForwardSlashes(folder), location))
		}
	}
	if loader.options.ReadFile != nil {
		for _, candidate := range candidates {
			if candidate == importer.identity {
				namesItself = true
				continue
			}
			if !loader.isAllowed(candidate) {
				isRefused = true
				continue
			}
			content, found := loader.cache.read(candidate, func() ([]byte, bool) {
				return loader.options.ReadFile(candidate)
			})
			if found {
				return resolvedImport{found: true, identity: candidate, path: candidate, content: content}, candidates, namesItself, false
			}
		}
	}
	if loader.options.StandardModule != nil {
		identity := StandardPathPrefix + location
		if identity == importer.identity {
			return resolvedImport{}, candidates, true, isRefused
		}
		content, found := loader.cache.read(identity, func() ([]byte, bool) {
			return loader.options.StandardModule(location)
		})
		if found {
			return resolvedImport{found: true, isStandard: true, identity: identity, path: identity, content: content}, candidates, namesItself, false
		}
	}
	return resolvedImport{}, candidates, namesItself, isRefused
}

// parseFile tokenizes and parses one file and resolves its imports. It touches only that file
// and the read cache, so any number of files can be parsed at the same time.
func (loader *loader) parseFile(file *File, diagnostics *diagnostic.List) []resolvedImport {
	if loader.recycle && len(file.Source) <= maxScratchSource {
		file.syntax = acquireSyntax(len(file.Source))
		file.syntax.tokens = tokenizeInto(file.Source, file.Path, diagnostics, file.syntax.tokens[:0])
		file.Tree = parseInto(file.Source, file.syntax.tokens, file.Path, diagnostics, file.syntax)
	} else {
		file.Tokens = Tokenize(file.Source, file.Path, diagnostics)
		file.Tree = Parse(file.Source, file.Tokens, file.Path, diagnostics)
	}
	markIncompleteFunctions(file.Tree, diagnostics.Sorted(nil))
	imports := file.Tree.Imports
	resolved := make([]resolvedImport, len(imports))
	var decoded []byte
	for index := range imports {
		declaration := &imports[index]
		if declaration.IsHost {
			continue
		}
		written, isWellFormed := DecodeStringLiteral(declaration.Path.Text(file.Source), decoded[:0])
		decoded = written
		if !isWellFormed {
			continue
		}
		offset, length := int(declaration.Path.Offset), int(declaration.Path.Length)
		if len(written) == 0 {
			reportError(diagnostics, file.Path, file.Source, CodeImportPathEmpty, "the path of the import is empty", "", offset, length)
			continue
		}
		if bytes.IndexByte(written, 0) >= 0 {
			reportError(diagnostics, file.Path, file.Source, CodeImportPathEmpty, "the path of the import contains the character with the code 0", "a path names a file; write it without \\x00 and \\0", offset, length)
			continue
		}
		result, searched, namesItself, isRefused := loader.resolve(file, string(written))
		if !result.found && namesItself {
			// Nothing else has the name: the import stands for the file itself, as it always did.
			result = resolvedImport{found: true, isStandard: file.IsStandard, identity: file.identity, path: file.Path, content: file.Source}
		}
		if result.found {
			resolved[index] = result
			continue
		}
		quoted := `"` + string(written) + `"`
		if loader.options.ReadFile == nil {
			reportError(diagnostics, file.Path, file.Source, CodeImportWithoutRead, "cannot read the imported file "+quoted+": no file reader was given and no standard module has that name", "set Options.ReadFile", offset, length)
			continue
		}
		if isRefused {
			reportError(diagnostics, file.Path, file.Source, CodeImportOutside, "the imported file "+quoted+" lies outside the folder of the entry file and outside the library folders", "an import reads below "+strings.Join(loader.roots, ", ")+"; move the file there, or give its folder as a library folder (--library)", offset, length)
			continue
		}
		places := append(searched, "the standard modules")
		reportError(diagnostics, file.Path, file.Source, CodeImportNotFound, "cannot find the imported file "+quoted, "searched: "+strings.Join(places, ", "), offset, length)
	}
	return resolved
}

// markIncompleteFunctions sets Function.IsIncomplete for every function inside whose text one
// of the errors of its file lies. found is sorted by position.
func markIncompleteFunctions(tree *Tree, found []diagnostic.Diagnostic) {
	functions := tree.Functions
	position := 0
	for _, item := range found {
		for position < len(functions) && int(functions[position].End()) < item.Offset {
			position++
		}
		if position < len(functions) && int(functions[position].Offset) <= item.Offset {
			functions[position].IsIncomplete = true
		}
	}
}

// hasOnlySyntaxErrors tells whether every error of a load is a lexical or a syntax error, after
// which the declarations and the functions that were read completely can still be checked. An
// import that was not found is none: nothing is known about the names of the missing file.
func hasOnlySyntaxErrors(found []diagnostic.Diagnostic) bool {
	for index := range found {
		code := found[index].Code
		isSyntax := len(code) == 5 && (code[:3] == "B00" || code[:3] == "B01")
		if found[index].Severity == diagnostic.Error && !isSyntax {
			return false
		}
	}
	return true
}

// Load reads the entry source and every file it imports, directly or through other files, and
// tokenizes and parses each file exactly once. Files that import each other are allowed, so a
// cycle is not an error; each file of the cycle is loaded once.
//
// The work runs on options.Pool one import distance at a time: all files of a distance are parsed
// together, then their imports are merged on the calling goroutine in program order. The files,
// the import targets and the order of the diagnostics are therefore the same for any worker count.
// The diagnostics are added file by file in program order, each file's by position.
func Load(source []byte, options Options) (*Program, *diagnostic.List) {
	return loadProgram(source, options, false)
}

func loadProgram(source []byte, options Options, recycle bool) (*Program, *diagnostic.List) {
	diagnostics := &diagnostic.List{}
	entryPath := options.Path
	if entryPath == "" {
		entryPath = defaultEntryPath
	}
	state := loader{options: options, recycle: recycle}
	state.cache.entries = make(map[string]*sourceRead)
	entry := &File{Path: entryPath, Source: source, identity: path.Clean(usesForwardSlashes(entryPath))}
	state.roots = append(state.roots, path.Dir(entry.identity))
	for _, folder := range options.Libraries {
		state.roots = append(state.roots, path.Clean(usesForwardSlashes(folder)))
	}
	state.cache.read(entry.identity, func() ([]byte, bool) {
		return source, true
	})
	program := &Program{Files: []*File{entry}}
	indexOfIdentity := map[string]int{entry.identity: 0}
	wave := []int{0}
	for len(wave) > 0 {
		resolved := make([][]resolvedImport, len(wave))
		found := make([]*diagnostic.List, len(wave))
		for position := range found {
			found[position] = &diagnostic.List{}
		}
		files := program.Files
		options.Pool.Each(len(wave), func(position int) {
			resolved[position] = state.parseFile(files[wave[position]], found[position])
		})
		var following []int
		for position, fileIndex := range wave {
			for _, item := range found[position].Sorted(nil) {
				diagnostics.Add(item)
			}
			file := program.Files[fileIndex]
			file.ImportTargets = make([]int, len(resolved[position]))
			for importIndex, result := range resolved[position] {
				if !result.found {
					file.ImportTargets[importIndex] = NoImportTarget
					continue
				}
				target, isKnown := indexOfIdentity[result.identity]
				if !isKnown {
					target = len(program.Files)
					indexOfIdentity[result.identity] = target
					program.Files = append(program.Files, &File{Path: result.path, IsStandard: result.isStandard, Source: result.content, identity: result.identity})
					following = append(following, target)
				}
				file.ImportTargets[importIndex] = target
			}
		}
		wave = following
	}
	return program, diagnostics
}
