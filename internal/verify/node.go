// Package verify lets tests prove that generated WebAssembly is accepted and run correctly by a
// real engine. It drives Node.js, and skips the calling test when "node" is not on PATH.
// It is meant to be imported only from *_test.go files.
package verify

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const moduleFileName = "module.wasm"

// Node runs an ECMAScript module with Node.js and returns what it printed to standard output,
// without surrounding white space.
//
// Every entry of files is written into a fresh temporary directory under its key (a plain file
// name), and the script runs with that directory as its working directory, so it can read them
// with readFileSync from node:fs. The test fails when the script throws or exits with
// a non-zero status; the failure message carries standard error. The test is skipped when
// Node.js is not installed.
func Node(test testing.TB, script string, files map[string][]byte) string {
	test.Helper()
	nodePath, lookupFailure := exec.LookPath("node")
	if lookupFailure != nil {
		test.Skip("node is not on PATH; skipping the check against a real WebAssembly engine")
	}
	directory := test.TempDir()
	for name, content := range files {
		writeFile(test, filepath.Join(directory, name), content)
	}
	scriptPath := filepath.Join(directory, "verify_script.mjs")
	writeFile(test, scriptPath, []byte(script))

	var standardOutput bytes.Buffer
	var standardError bytes.Buffer
	command := exec.Command(nodePath, scriptPath)
	command.Dir = directory
	command.Stdout = &standardOutput
	command.Stderr = &standardError
	runFailure := command.Run()
	if runFailure != nil {
		test.Fatalf("node failed: %v\nstandard output:\n%s\nstandard error:\n%s", runFailure, standardOutput.String(), standardError.String())
	}
	return strings.TrimSpace(standardOutput.String())
}

// Module compiles and instantiates one module in Node.js and then runs script, returning what
// the script printed with console.log.
//
// Inside script these names are in scope: bytes (the module as a Buffer), compiled (the
// WebAssembly.Module), instance (the WebAssembly.Instance), exports (instance.exports) and
// assert (node:assert). The module is instantiated with the import object produced by the
// JavaScript expression imports; pass "" when the module imports nothing.
// The test fails when the module does not validate, does not instantiate, or the script throws.
func Module(test testing.TB, module []byte, imports string, script string) string {
	test.Helper()
	if imports == "" {
		imports = "{}"
	}
	wrapped := `import assert from 'node:assert';
import { readFileSync } from 'node:fs';
const bytes = readFileSync('` + moduleFileName + `');
assert.ok(WebAssembly.validate(bytes), 'WebAssembly.validate rejected the module');
const compiled = new WebAssembly.Module(bytes);
const instance = new WebAssembly.Instance(compiled, ` + imports + `);
{
const exports = instance.exports;
` + script + `
}
`
	return Node(test, wrapped, map[string][]byte{moduleFileName: module})
}

func writeFile(test testing.TB, path string, content []byte) {
	test.Helper()
	writeFailure := os.WriteFile(path, content, 0o600)
	if writeFailure != nil {
		test.Fatalf("cannot write %s: %v", path, writeFailure)
	}
}
