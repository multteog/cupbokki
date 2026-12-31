# Compatibility during the release candidate series

Pin the complete version, including the rc number, in CI. Record the input tree,
flags, profile and executable checksum with each shipped build. Use the same
compiler for training and deployment. Rebuild the entire bundle on upgrade.

| Boundary | Policy |
| --- | --- |
| [Language](language.md) | Preserve documented behavior for valid programs. Report changes to accepted syntax and diagnostics in release notes. An invalid program can acquire new errors. Treat new warnings as migration guidance. |
| Data and calls | Keep host imports, export signatures, alignments and element types explicit. Version saved state yourself. Recreate memory views after growth and discard addresses when replacing an instance. |
| JavaScript | Ship the generated module and its matching Wasm under the same versioned URL. Regenerate declarations with them. Test on the browsers and Node versions you support. |
| CLI and Go | Pin the compiler and use named Go fields. Diagnostic prose, internal packages, debug maps, profiles, generated symbol names and exact bytes can change between candidates. |
| Optimization | Level 2 and profile guidance are opt-in. Check results and measure representative scenes before enabling them. Floating-point tolerances belong to the application. |

## Upgrade checks for a game

1. Build with checks and exercise invalid indices, allocation failure and memory
   growth. Review [checked access](deployment.md#checked-access) and [ownership](javascript-host.md#memory-ownership).
   Raw pointers still require valid lifetimes and sufficient storage.
2. Run a fixed input replay at the intended optimization level. Compare observable
   state and rendering inputs. Check save and resume separately. The repository
   includes a [continuous run](../tests/quality/game-stability.mjs) and a
   [voxel lighting scene](../examples/example-voxel-ao/).
3. Measure startup, memory high-water marks and frame-time percentiles on target
   devices. The gallery times CPU steps and excludes drawing. It cannot certify a
   frame rate for an entire game.
4. Keep the previous complete bundle available for rollback. Serve new code from
   a new URL and update the application entry point after all assets are present.
