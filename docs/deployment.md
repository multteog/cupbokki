# Deploying a compiled module

The [v0.1.0-rc.13 executables](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.13) include these flags. Run `cupbokki --version` to check the installed version.

## Checked access

```sh
cupbokki kernel.bokki --safe --validate
```

`--validate` checks the generated module. `--safe` inserts runtime checks in bokki script, including imported source modules. Violations trap with `WebAssembly.RuntimeError`.

| Operation | Check |
| --- | --- |
| Fixed array or slice indexing, including writes | Reject negative indices and indices at or beyond the declared length. A slice captures its address and length before evaluating the index. |
| Indexed pointer | Reject negative indices and addresses where the element would extend beyond the 32-bit address space. |
| Dereference, field access through a pointer, slice indexing | Reject a zero base before adding an offset. |
| SIMD memory operations and bulk memory copy or fill | Reject null pointer arguments, including zero-byte operations. |

Raw pointers have no allocation length. Pointer arithmetic before a check can wrap. Array-to-pointer conversion loses the length. A fabricated slice can still claim an invalid length. Use slices where possible, verify external addresses and lengths at the host boundary and set resource limits. After a trap, discard the instance or follow the [stack recovery procedure](language.md#14-memory). Earlier writes remain visible. Compile untrusted input and execute its output with separate limits on time and memory.

## Loop reports

```sh
cupbokki kernel.bokki --optimize 2 --opt-report --validate > loops.jsonl
```

Each JSON line identifies the input, emitted function and byte offset at the start of the loop analysis, after any loop interchange. `hoisted` counts moved expressions. `vectorized` means the compiler emitted a guarded vector path. At runtime it may take the scalar path. Optional flags identify register transposition (`soa`), loop distribution (`distributed`) and the inner loop of an interchanged nest (`interchanged`). Interchange alone does not imply SIMD. The report uses stdout and leaves stderr available for diagnostics. In Go, set `Options.ReportLoops` and inspect `Result.Loops`. Worker count does not affect ordering within an input.

| Reason | Interpretation |
| --- | --- |
| `level-disabled` | Select level 2 to enable loop optimizations. |
| `nested-loop` | An outer loop contains another loop. Only innermost loops are candidates. |
| `instruction-limit`, `budget` | Analysis or transformation limit reached. |
| `short-loop`, `comparison`, `condition` | The loop header does not match the supported counter and less-than test. |
| `explicit-simd` | The body already contains SIMD instructions. These do not count as automatic vectorization. |
| `call`, `control-flow`, `multiple-stores` | A remaining call, extra branches or multiple writes prevent a single vector expression. The first reported blocker may not be the only one. |
| `reduction` | A local update does not match the supported independent integer accumulation pattern. |
| `memory.fill` | Bulk initialization was emitted instead of a vector loop. |
| `store`, `back-edge`, `stride` | The loop lacks the expected contiguous store and unit increment followed by a branch to the header. |
| `expression` | The body has unsupported operations, address forms, dependencies or runtime guards. |
| `cost` | A constant bound gives too little work to justify a SIMD batch and its guards. |
| `checked-limit`, `checked-range`, `checked-address` | The compiler could not establish a stable bound or recognize a checked address that follows the loop counter. |

In the current source build, `--safe --optimize 2` can vectorize unit-stride operations on pointers, fixed arrays and slices. Before entering the vector loop, the module checks nonzero bases and any declared lengths, along with memory bounds and overlap. If a guard fails, the original scalar loop retains the order of writes and traps. A zero-trip loop does not dereference its arguments. The scalar loop also processes remaining elements. Keep checks enabled when evaluating deployment latency.

## Compatibility and releases

Pin the compiler revision, options and dependency sources. Preserve the previous working Wasm for rollback. Version strings use `MAJOR.MINOR.PATCH`, with `-dev` for development and `-rc.N` for release candidates. Until 1.0, minor releases may change source or host interfaces. Patch releases target compatibility for documented CLI behavior, public Go APIs and exported Wasm calling conventions. Experimental level 2 and report details can evolve. Binary layout and optimization choices can change between releases.

1. Review changes to the language, CLI, Go API, memory layout and host imports. Document migrations and repeat application tests on the intended runtime.
2. Set the source version and use a matching `v` tag for release builds. A development version cannot pass the tagged bundle check. Verify the Linux x64, Linux ARM64 and Windows x64 jobs, browser jobs and performance comparisons for that revision.
3. CI assembles a review artifact from the tested executables. It checks OS, architecture, version, commit and SHA-256 and includes license notices and a manifest. Extract the archive and run `sha256sum --check SHA256SUMS`. Review the main-branch bundle before pushing a matching release candidate tag. In the upstream repository a new `vMAJOR.MINOR.PATCH-rc.N` tag starts a fresh verification run. Once that run and the bundle checks pass, CI publishes the verified assets as a pre-release and requests native macOS checks. It does not replace an existing release. Stable releases require separate publication.
4. macOS verification runs separately on Apple Silicon and Intel. A queued or cancelled job does not qualify. Only a successful native job for the release tag can add its binary to the release.

The [macOS queue](../.github/workflows/macos.yml) checks the latest published release, including a pre-release, at 03:23, 09:23, 15:23 and 21:23 UTC. Scheduled times are requests and can be delayed. It uses standard GitHub-hosted runners and skips architectures with both assets present. A missing ARM64 build gets a new attempt at the next slot. A main-branch build cannot publish.

After upload the workflow downloads each available macOS executable and checksum again, checks the tested revision, file format and digest, and commits the download and quick-start changes for all four READMEs together. It only updates documents that point to that release. A failed documentation push can be retried without a new Mac. Existing assets are never overwritten.

## Performance and engine checks

[CI](../.github/workflows/verify.yml) compares the current compiler with revision `1ba8651` built on the same runner. It alternates order, warms up three pairs and retains eleven pairs of timings in the performance artifact. It fails when both the median and at least eight paired measurements exceed the reference by over 30% for CLI compilation or 20% for Wasm execution. These thresholds flag large changes on shared runners. They are not application performance guarantees. The CLI samples include startup and validation, the Wasm samples each cover 1,000 calls over 65,536 elements. Inspect the samples before updating the baseline.

CI also builds the compiler and example kernels from `f47c3e7` and compares them with the current checkout at the first and last configured inputs. The default, size-oriented, loop and checked loop builds must agree on exported state, element counts and exposed buffers. These checks cover derived outputs such as terrain meshes, cloth colors and ray hits. They run after timing and exclude runtime statistics such as elapsed milliseconds. The [scene measurements](loop-benchmarks.md) use longer runs for timing.

The browser check runs all scene agreement tests and dedicated SIMD, wrapping address and checked-memory probes in headless Chromium, Firefox and WebKit. The deliberate linear-memory fault runs in a separate browser process. On Linux, Chromium uses explicit Wasm bounds checks for that probe. Scene execution and the partial-write check at a slice boundary use default engine settings. These are engine tests. They do not cover device-specific rendering or the full Safari application.

```sh
node tests/quality/compare.mjs /path/to/reference /path/to/current
node tests/quality/verify-cli.mjs /path/to/current
CUPBOKKI=/path/to/current node examples/tools/build.js
npm ci --prefix tests/browser --ignore-scripts
node tests/browser/node_modules/playwright/cli.js install chromium firefox webkit
node tests/browser/run.mjs /path/to/current
```
