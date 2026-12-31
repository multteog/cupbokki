# The `cupbokki` command and the Go API

`cupbokki` is one executable without dependencies. It turns bokki script (`.bokki`) and
WebAssembly text (`.wat`) into WebAssembly binaries (`.wasm`) or text (`.wat`). It reads no
configuration file and no environment variable, and never reads standard input. Only `--help`, `--version` and
`--opt-report` use standard output. Diagnostics go to standard error.

```sh
cupbokki <input>... [options]
```

## Quick reference

```sh
cupbokki kernel.bokki                              # writes kernel.wasm beside the input
cupbokki kernel.bokki --wat                        # writes kernel.wat (readable WebAssembly text)
cupbokki kernel.bokki --wat --wasm                 # writes both
cupbokki kernel.bokki --output build/              # writes build/kernel.wasm
cupbokki kernel.bokki --output out/app.wasm        # writes exactly that file
cupbokki module.wat                                # assembles WAT: writes module.wasm
cupbokki input.txt --from wat --output out.wasm    # the format does not come from the extension
cupbokki source/*.bokki --output build/ --jobs 4   # several inputs, each becomes one module
cupbokki kernel.bokki --check --diagnostics json   # check only; errors as JSON for tools
cupbokki simd.bokki --feature relaxed-simd         # allow the relaxed SIMD built-ins
cupbokki game.bokki --stack-size 1048576 --memory-pages 256 --memory-limit 1024
```

Every input becomes one module of its own. A bokki input is the **entry file** of its module:
the files it imports are compiled into the same module, and only the entry file's exported
functions become WebAssembly exports ([language.md](language.md#13-modules-imports-and-exports)).

**Which files an import may read.** The command line reads imported files only below the
folder of the entry file and below the `--library` folders. A path with `..` that leaves
these folders, an absolute path and a path with a drive letter are the error B0304, before any
file is opened. The check compares the text of the path; it does not follow links. To import
from a folder beside the entry folder, name it with `--library`.

## Development builds

Run `cupbokki game.bokki physics.bokki --watch --debug --js` and stop with Ctrl+C.
Watch mode polls entry files and import candidates about every 350 ms. It
rebuilds a whole entry if its contents or dependencies change, including when
a missing import appears or an output disappears. The cache lives in the process.
Restart after adding a new entry to a wildcard. Watch uses text diagnostics and
does not take `--profile-use`. A source error leaves the previous build on disk.
Replacement is per file. Deploy a complete successful build together.

Bindings and debugging require Wasm output. Debug mode disables optimization and
inlining. Omit profiling, shrinking, loop reports, explicit inline limits and
optimization levels above zero. Use a separate directory for release builds.
The JSON map uses the SHA-256 of the entire Wasm file and absolute byte offsets.
Within a function, use the last entry at or before the instruction and below the
exclusive function end. Line and column start at one. With `--js`, the module
also embeds the map for [trap diagnostics](javascript-host.md#debugging-a-generated-module).
These files can reveal source paths. See the [compatibility policy](compatibility.md).

## Options

| Option | Value, default | Meaning |
| --- | --- | --- |
| `--from` | `bokki` or `wat`; default: by extension | The format of every input. Without it `.bokki` and `.wat` are recognised (in any letter case); another extension is an error. |
| `--wasm` | – | Write the binary (`.wasm`). |
| `--wat` | – | Write WebAssembly text (`.wat`). With neither `--wasm` nor `--wat` the binary is written. |
| `--output` | path; default: beside each input | Output file or folder. See [Output paths](#output-paths). |
| `--names` | – | Put the name section into the binary, so that engines show function names in stack traces. |
| `--validate` | – | Validate the module that was made with the built-in validator (codes `V…`). The compiler's own output always validates; this is for WAT input and as a self-check. |
| `--check` | – | Check every input and write no file. The module is validated as with `--validate`. Cannot be combined with `--output`, `--wasm`, `--wat`, `--names`, `--profile-generate`, `--js`, `--typescript`, `--debug`. |
| `--diagnostics` | `text` or `json`; default `text` | The form of errors and warnings on standard error. See [Diagnostics](#diagnostics). |
| `--warnings` | `on`, `off` or `error`; default `on` | What becomes of warnings (codes `B06xx`). `on` prints them; they never fail an input and never change the exit code. `off` hides them. `error` makes each one an error: the input fails with exit code 1 and writes nothing. |
| `--feature` | name; may be repeated | Turn on an optional feature. The only feature is `relaxed-simd`. bokki only. |
| `--library` | folder; may be repeated | A folder in which imported modules are looked for, after the folder of the importing file and before the standard modules. Folders are searched in the order given. An imported file must lie below the folder of the entry file or below one of these folders (see below). bokki only. |
| `--stack-size` | bytes, 1 to 1073741824; default 65536 | The size of the stack, the 16 guard bytes at address 0 included. Static data starts at this address rounded up to 16. bokki only. |
| `--memory-pages` | pages, 0 to 65536; default 0 | Initial size of the memory in pages of 64 KiB. 0 means the smallest size that holds the stack and the static data. A value that is too small is the error B0501. bokki only. |
| `--memory-limit` | pages, 0 to 65536; default 0 | Maximum size of the memory. 0 means no limit. Must not be below the initial size. bokki only. |
| `--inline-limit` | bytes, 0 to 4294967295; default 64 | Largest function body, in bytes of WebAssembly, that is inlined automatically. Functions marked `inline` are expanded whatever their size. 0 turns all inlining off, the marked functions included. bokki only. |
| `--shrink` | switch, off | Prefer smaller output at levels 1 and 2. Automatic inlining must fit the estimated byte budget even inside loops. Explicit `inline` requests still apply. bokki only. |
| `--js` | off | Generate a sibling [ES module](javascript-host.md#generated-bindings) for bokki. |
| `--typescript` | off | Generate the ES module and matching .d.ts and .d.mts declarations. |
| `--debug` | off | Generate named, checked bokki with a .debug.json file. |
| `--watch` | off | Recheck inputs and rebuild affected entries until interrupted. |
| `--safe` | switch, off | [Check indexed access and null pointers](deployment.md#checked-access). bokki only. |
| `--opt-report` | switch, off | Write one JSON object per generated loop to stdout. [Fields and reasons](deployment.md#loop-reports). bokki only. |
| `--profile-generate` | switch, off | Export 64-bit function, loop, call-site and branch counters for training. Disables inlining. [Profile guide](profile.md). |
| `--profile-use` | JSON file | Use measured counts to optimize one bokki program. The source closure must match. |
| `--optimize` | `0`, `1` (default), `2` | 0 disables size optimizations. 1 enables them. 2 adds [experimental loop optimizations](loop-benchmarks.md) and can emit SIMD. bokki only. |
| `--jobs` | 1 to 1024; default: number of processors | Number of workers. A single input is also split up inside the file. 1 means no parallel work. The output is byte-for-byte the same for every count. |
| `--help` | – | Print the usage to standard output and exit with 0. |
| `--version` | – | Print `cupbokki 0.1.0-rc.11` (the version) to standard output and exit with 0. |

## Arguments

- Options are whole words that start with `--`. There are no one-letter options (`-o` is an
  error) and no abbreviations.
- A value follows its option as `--output build` or `--output=build`. A value cannot start
  with `--`. Numbers are decimal digits.
- Options and inputs may come in any order. Everything after a lone `--` is an input.
- An input that contains `*` or `?` and does not name an existing file is expanded by the tool
  itself (so quoting it in a shell is fine). The matches are taken in name order; no match is
  an input/output error.
- An option not marked "may be repeated" may be given once.
- `--feature`, `--library`, `--stack-size`, `--memory-pages`, `--memory-limit`,
  `--inline-limit`, `--safe`, `--shrink`, `--opt-report`, `--profile-generate`, `--profile-use` and `--optimize` apply to bokki script. They are an error when every input
  is WAT.
- An unknown option is an error that names the closest option:

```text
cupbokki: unknown option '--jbos'; did you mean '--jobs'?
Run 'cupbokki --help' for usage.
```

## Output paths

| `--output` | Result |
| --- | --- |
| not given | Each output goes beside its input, with the same name and the extension `.wasm` or `.wat`. |
| ends with `/` or `\`, or names an existing folder | Outputs go into that folder under the same names. The folder is created when missing. |
| anything else | The output file itself. This needs exactly one input and one output format. |

- Existing files are overwritten without asking.
- An input that has an error writes nothing and leaves an existing output untouched.
- An output may not be the same file as an input; two inputs may not write the same file; the
  same input may not be given twice. Each is a usage error.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Every input succeeded, with or without warnings. |
| 1 | An error in a source file: syntax, types, or validation. |
| 2 | An error in the arguments. Nothing was processed. |
| 3 | A file could not be read or written, or a pattern matched no file. The other inputs are still processed. |
| 4 | Internal error: a defect in the compiler (diagnostic `X0001`). Please report it. |

With several inputs all of them are processed and the largest code is the exit code.

## Diagnostics

All diagnostics go to standard error. A diagnostic is an error or a warning. A **warning**
(codes `B06xx`) names code that compiles and is probably not what was meant: the module is
written all the same, with the same bytes, and the exit code stays 0. `--warnings off` hides
warnings and `--warnings error` turns them into errors. The codes are listed in
[diagnostics.md](diagnostics.md) and never change their meaning.

### Text form (default)

```text
bad.bokki:1:37: error[B0203]: the operands of '+' have different types: u32 and i32
    1 | export u32 f(u32 a, i32 b) { return a + b; }
      |                                     ^^^^^
  help: there is no implicit conversion; write cast(u32, …) or cast(i32, …)
```

- The first line is `file:line:column: error[CODE]: message`, or `warning[CODE]` for a
  warning. Lines and columns start at 1; a column counts Unicode code points.
- The source line and a row of `^` under the faulty span follow. They are left out when the
  line is longer than 200 code points.
- A `help:` line follows when the compiler knows how to fix the error.
- Diagnostics are ordered by file, then by position. The compiler reports every error it
  finds in one run, not only the first: after a syntax error it still checks the types of
  every function that was read completely, so one run shows both kinds. A function with a
  syntax error inside is not checked further, and a name that the faulty declaration would
  have defined is not reported as undefined.

Usage errors are two lines (`cupbokki: …` and ``Run 'cupbokki --help' for usage.``); read and
write errors are one line (`cupbokki: cannot read 'x.bokki': …`).

### JSON form (`--diagnostics json`)

Standard error then holds exactly one JSON document: an array with one object for every
problem, for the inputs in the order given. It is `[]` when there is none.

```json
[
  {"file":"bad.bokki","line":1,"column":37,"length":5,"severity":"error","code":"B0203","message":"the operands of '+' have different types: u32 and i32","help":"there is no implicit conversion; write cast(u32, …) or cast(i32, …)"}
]
```

| Member | Meaning |
| --- | --- |
| `file` | The path of the file, as given or as resolved for an imported file. `""` for an argument error. |
| `line`, `column` | Start at 1. `column` counts code points. Both are 0 for a problem that is not in a source text. |
| `length` | Length of the faulty span in bytes. |
| `severity` | `"error"` or `"warning"`. Only errors make the exit code 1. |
| `code` | The diagnostic code. |
| `message` | One English sentence. |
| `help` | How to fix it, or `""`. |

Problems outside a source text use these codes in the JSON form: `T0001` error in the
arguments, `T0002` an input could not be read, `T0003` an output could not be written,
`X0001` internal error.

To integrate bokki checks into an editor or build tool, follow these steps.

```sh
cupbokki program.bokki --check --diagnostics json 2> errors.json   # exit code 0: no errors; read the warnings too
cupbokki program.bokki --output program.wasm                       # then build
```

## WAT input

`cupbokki module.wat` assembles the WebAssembly text format (WebAssembly 2.0 with SIMD and
relaxed SIMD instructions) into a binary; `--wat` on a WAT input prints it back in a normal
form. Not supported: `.wast` script commands, several modules in one file, multiple memories,
64 bit memories, annotations. Errors have the codes `W…`; `--validate` adds the validator
(`V…`).

`cupbokki program.bokki --wat` is the way to see what a bokki program compiles to.

## Building the tool

The tool is written in Go and has no dependencies outside the standard library.

```sh
go build ./command/cupbokki        # makes ./cupbokki (cupbokki.exe on Windows)
go test ./...                      # runs the tests; some need Node.js on PATH and are skipped without it
```

## Go API

The package `cupbokki` (the root of the repository) is the whole public API; the command is a
thin shell around it. The functions keep no global state, may be called concurrently, read and
write no files themselves, and do not panic (an internal defect comes back as the diagnostic
`X0001`).

```go
package main

import (
	"fmt"
	"os"

	"github.com/multteog/cupbokki"
)

func main() {
	source, _ := os.ReadFile("kernel.bokki")
	options := cupbokki.DefaultOptions()
	options.Path = "kernel.bokki"
	options.EmitWat = true
	options.ReadFile = func(path string) ([]byte, bool) { // needed for imports of other files
		content, failure := os.ReadFile(path)
		return content, failure == nil
	}
	result := cupbokki.CompileBokki(source, options)
	for _, item := range result.Diagnostics {
		fmt.Fprintf(os.Stderr, "%s:%d:%d: %s[%s]: %s\n", item.File, item.Line, item.Column, item.Severity, item.Code, item.Message)
	}
	if result.Ok {
		os.WriteFile("kernel.wasm", result.Wasm, 0o644)
		os.WriteFile("kernel.wat", result.Wat, 0o644)
	}
}
```

| Function | Purpose |
| --- | --- |
| `DefaultOptions() Options` | Options with every default: `EmitWasm` true, `StackSize` 65536, `InlineLimit` 64. Start from it. |
| `CompileBokki(source []byte, options Options) Result` | Compiles bokki script. |
| `AssembleWat(source []byte, options Options) Result` | Assembles WebAssembly text. |
| `Version() string` | The version, `"0.1.0-rc.11"`. |

`Result`:

| Field | Type | Meaning |
| --- | --- | --- |
| `Ok` | `bool` | True when there is no error. |
| `Wasm` | `[]byte` | The binary; nil when not asked for or on failure. |
| `Wat` | `[]byte` | The text; nil when not asked for or on failure. |
| `JS`, `TypeScript` | `[]byte` | ES module and declaration source when requested. |
| `DebugMap` | `[]byte` | Statement locations for the generated Wasm. |
| `Loops` | `[]LoopDecision` | Loop decisions in emission order when `ReportLoops` is set. |
| `Diagnostics` | `[]Diagnostic` | In file and position order. |

`Diagnostic`: `Severity` (`Error` or `Warning`), `Code`, `Message`, `Help` (may be empty),
`File`, `Line`, `Column` (from 1, in code points), `Length` and `Offset` (in bytes).

`Options`:

| Field | Type, default | Meaning | bokki | WAT |
| --- | --- | --- | --- | --- |
| `Path` | `string`; `main.bokki` / `module.wat` | The path named in diagnostics and the base of relative imports. | yes | yes |
| `ReadFile` | `func(path string) ([]byte, bool)`; nil | Reads an imported file by its resolved path. May be called from several goroutines. With nil only standard modules can be imported. The API user decides here which paths may be read; it receives the joined and cleaned path. | yes | – |
| `ConfineImports` | `bool`; false | Refuse imports that leave the folder of `Path` and the `Libraries` folders (B0304), as the command line does. With false, `ReadFile` alone decides. | yes | – |
| `EmitWasm`, `EmitWat` | `bool`; true, false | Which outputs to make. | yes | yes |
| `Names`, `Validate` | `bool`; false | Name section; run the validator. | yes | yes |
| `Jobs` | `int`; 0 | Workers. 0 or less: the number of processors. 1: sequential. | yes | yes |
| `RelaxedSimd` | `bool`; false | Allow the relaxed SIMD built-ins. | yes | – |
| `Libraries` | `[]string`; none | Folders searched for imports. | yes | – |
| `StackSize` | `uint32`; 65536 | Stack size in bytes; 0 means 65536; at most `LargestStackSize`. | yes | – |
| `MemoryPages`, `MemoryLimit` | `uint32`; 0 | Initial pages (0: smallest), maximum pages (0: none). | yes | – |
| `InlineLimit` | `uint32`; 64 | Largest inlined body in bytes; 0 turns inlining off. | yes | – |
| `Unoptimized` | `bool`; false | Disable size and loop optimizations (`--optimize 0`). | yes | – |
| `Debug` | `bool`, false | Enable a debug build. | yes | – |
| `EmitJS`, `EmitTypeScript` | `bool`, false | Generate bindings and optional declarations. | yes | – |
| `WasmFilename` | `string`, empty | Sibling Wasm filename for bindings. | yes | – |
| `Safe` | `bool`; false | Emit index and null checks (`--safe`). | yes | – |
| `ReportLoops` | `bool`; false | Collect loop decisions (`--opt-report`). | yes | – |
| `ProfileGenerate` | `bool` | Export function, loop, call-site and branch counters for a training build. | yes | – |
| `Profile` | `map[string]uint64` | Counter export names and observed counts from a matching build. | yes | – |
| `Shrink` | `bool`, false | Prefer smaller output (`--shrink`). Ignored if `Unoptimized` is true. | yes | – |
| `OptimizeLoops` | `bool`; false | Enable SSA, address and loop optimizations, including SLP (`--optimize 2`). Ignored if `Unoptimized` is true. | yes | – |

The package import path is `github.com/multteog/cupbokki`.

### Editing modules inside the repository

The editor in `internal/wasm` is internal to this module. For a decoded function, use
`SwapLocals` for equally typed locals and `WrapBlock` or `UnwrapBlock` for block edits.
Raw slices cannot identify a swap of identical entries or distinguish repeated blocks.
The [editing notes and tests](../tests/specification/README.md) cover branch targets,
metadata and rejected edits. Validate the result after editing.
