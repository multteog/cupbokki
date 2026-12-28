// Package wat reads and writes the WebAssembly text format.
package wat

import (
	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

// Assemble turns WAT text into a module. path names the source in diagnostics.
// When any diagnostic is an error the returned module is nil.
//
// The work has three stages: one sequential scan of the top-level fields fixes every index and
// name; function bodies are then encoded on the pool, one wasm.Body per function; a sequential
// last stage reads the remaining fields and puts the module together. The result does not
// depend on the number of workers.
func Assemble(source []byte, path string, pool *parallel.Pool) (*wasm.Module, []diagnostic.Diagnostic) {
	module, messages := assemble(source, path, pool)
	if module != nil {
		module.TrackReferences()
	}
	return module, messages
}

// Print turns a module into WAT text. The output must assemble back into the same binary.
// Function bodies are printed on the pool, each into its own buffer.
// It returns nil if edits left dangling references.
func Print(module *wasm.Module, pool *parallel.Pool) []byte {
	module, failure := module.ResolveReferences(pool)
	if failure != nil {
		return nil
	}
	return printModule(module, pool)
}
