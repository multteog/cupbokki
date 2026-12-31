package main

const helpText = `Usage: cupbokki <input>... [options]

Turns bokki script (.bokki) and WebAssembly text (.wat) into WebAssembly.
Every input becomes one module. Nothing is printed when all of them succeed
without a warning.

Examples:
  cupbokki kernel.bokki                      writes kernel.wasm
  cupbokki kernel.bokki --wat                writes kernel.wat
  cupbokki kernel.bokki --wat --wasm         writes kernel.wat and kernel.wasm
  cupbokki module.wat                        writes module.wasm
  cupbokki input.txt --from wat --output out.wasm
  cupbokki source/*.bokki --output build/ --jobs 4
  cupbokki kernel.bokki --check --diagnostics json

Options:
  --from bokki|wat        Input format of every input. Default: the file
                          extension decides, .bokki or .wat.
  --wasm                  Write the WebAssembly binary (.wasm).
  --wat                   Write WebAssembly text (.wat). With neither --wasm
                          nor --wat, the binary is written.
  --output <path>         Output file or folder. Default: beside each input.
  --js                    Write an ESM wrapper beside the bokki Wasm output.
  --typescript            Also write .d.ts and .d.mts (implies --js).
  --debug                 Write .debug.json and enable names, checks and
                          --optimize 0 without inlining (bokki only).
  --watch                 Rebuild changed inputs and their dependents.
  --names                 Put the name section into the binary.
  --opt-report            Write loop decisions as JSON lines to stdout.
  --profile-generate      Export function, loop, call-site and branch counters.
  --profile-use <file>    Use JSON counts to guide inlining.
  --safe                  Check array and slice bounds and null pointers.
  --shrink                Favor smaller Wasm output at levels 1 and 2.
  --validate              Validate the module that was made.
  --feature <name>        Turn on an optional feature. May be repeated.
                          The only feature is relaxed-simd.
  --library <folder>      Folder in which imported modules are looked for.
                          May be repeated; folders are searched in the order
                          given.
  --stack-size <bytes>    Size of the stack, 1 to 1073741824. Default: 65536.
  --memory-pages <pages>  Initial memory size in pages of 64 KiB, 0 to 65536.
                          Default: 0, the smallest size that fits.
  --memory-limit <pages>  Largest memory size in pages, 0 to 65536.
                          Default: 0, no limit.
  --inline-limit <bytes>  Largest function body that is inlined. 0 turns
                          inlining off. Default: 64.
  --optimize 0|1|2        0 disables size optimizations. 1 is the default.
                          2 also optimizes loops (experimental, may use SIMD).
  --jobs <count>          Number of workers, 1 to 1024. Default: the number of
                          processors. A single input is split up inside the
                          file. 1 means no parallel work. The output is the
                          same for every count.
  --check                 Check every input and write no file. The module is
                          validated as with --validate.
  --diagnostics text|json Form of the errors and warnings on standard error.
                          Default: text.
  --warnings on|off|error What becomes of warnings. on prints them; they
                          never fail an input. off hides them. error makes
                          each one an error. Default: on.
  --help                  Print this text and exit.
  --version               Print the version and exit.

Arguments:
  Options are whole words that start with '--'. A value follows its option
  as '--output build' or '--output=build'. Options and inputs may come in
  any order. Everything after a lone '--' is an input. An input that holds
  '*' or '?' and names no existing file stands for every file it matches.
  An option not marked "May be repeated" may be given once.
  --feature, --library, --stack-size, --memory-pages, --memory-limit,
  --inline-limit, --safe, --shrink, --opt-report, --profile-generate,
  --profile-use and --optimize apply to bokki script.
  They are an error when every input is WAT.
  --output, --wasm, --wat, --names and --profile-generate cannot be combined
  with --check.

Output paths:
  Without --output, each output goes beside its input, with the same name
  and the extension .wasm or .wat.
  When --output ends with '/' or '\' or names an existing folder, outputs go
  into that folder under the same names. The folder is made when missing.
  Otherwise --output names the output file itself. That needs exactly one
  input and one output format.
  Existing files are overwritten without asking. An input that has an error
  writes nothing. An output may not be the same file as an input, and two
  inputs may not write the same file.

Diagnostics go to standard error in this form:
  kernel.bokki:12:18: error[B0203]: operands have different types
A warning has the same form with "warning" in place of "error". It names
code that compiles and is probably not what was meant; the module is written
all the same and the exit code stays 0.

With --diagnostics json, standard error holds one JSON document instead: an
array with one object for every error and warning, inputs in the order given.
It is [] when there is none. Every object has these members:
  {"file":"kernel.bokki","line":12,"column":18,"length":1,
   "severity":"error","code":"B0203","message":"...","help":"..."}
line and column start at 1; column counts code points, length counts bytes.
help is "" when there is no advice. A problem that is not in a source text
has line 0 and one of these codes:
  T0001  error in the arguments
  T0002  an input could not be read
  T0003  an output could not be written
  X0001  internal error: a defect in the compiler
--help and --version print nothing to standard error.

Exit codes:
  0  every input succeeded, with or without warnings
  1  error in a source file: syntax, types or validation
  2  error in the arguments
  3  a file could not be read or written
  4  internal error: a defect in the compiler
  With several inputs all of them are processed and the largest code wins.
`
