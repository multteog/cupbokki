# Diagnostic codes

Every problem `cupbokki` reports has a code that never changes its meaning. The form of a
diagnostic (text and JSON) is described in [command-line.md](command-line.md#diagnostics). A
diagnostic is an error, or a [warning](#bokki-script-warnings) (`B0602` and above in `B06xx`),
which never fails a compilation.

One run reports the syntax errors **and** the type errors: after a syntax error the compiler
still checks every function that was read completely. A function with a syntax error inside is
not checked further, and a name that the faulty declaration would have defined is not reported
as undefined.

In the message patterns below `…` stands for a name, a type or a token of the program. Many
diagnostics carry a `help:` line with the fix; it is quoted where it exists.

| Range | Subject |
| --- | --- |
| `B00xx` | bokki script: characters, numbers, strings |
| `B01xx` | bokki script: syntax |
| `B02xx` | bokki script: types |
| `B03xx` | bokki script: importing files |
| `B04xx` | bokki script: names and scopes |
| `B05xx` | bokki script: memory options and size limits |
| `B06xx` | bokki script: warnings (`B0601` is reserved) |
| `B09xx`, `X0001` | defects of the compiler |
| `W01xx` – `W03xx` | WebAssembly text (WAT): characters, syntax, names |
| `V01xx`, `V02xx` | validation of a module, of a function body |
| `T0001` – `T0003` | the command line tool (JSON form only) |

## The ten you will meet most

| You wrote | Code | Fix |
| --- | --- | --- |
| `u32 + i32`, `f32 * u32`, `u64 << u32` | `B0203` | `cast` one operand to the type of the other |
| a value of another type assigned, passed or returned | `B0204` | `cast(T, …)`; for a string literal to `u8*` use `.address` |
| `if (count)`, `while (pointer)`, `!value` on a non-`i32` | `B0206` | compare: `count != 0`, `pointer != null` |
| `if (x) return 1;` | `B0108` | wrap the body in `{ }` |
| `i++` | `B0005` | `i += 1;` |
| `do { … } while (…);` | `B0409` | use `while` |
| `u8 c = …;`, an array or array-holding structure as a parameter | `B0202` | use `u32`; pass a pointer |
| `i32 n = x * 1.5;` | `B0209` | compute in a real type, then `cast` |
| a local declared again inside a block while the outer one is still visible; a local named like a structure or a function type | `B0401`, `B0410` | rename (blocks next to each other may repeat a name; a local may hide a function, a global, a constant or an import) |
| a path without `return` | `B0221` | add the `return` (none is needed after `while (true)` without `break` and after `unreachable();`) |

## bokki script: lexical errors

| Code | Message | Cause and fix |
| --- | --- | --- |
| `B0001` | `unexpected character …` / `unexpected text '…'` | A character that starts no token (`@`, `$`, `` ` ``, `#` inside a line, `\`), or non-ASCII text outside strings and comments. Names have ASCII letters, digits and `_`. |
| `B0002` | `the source is not valid UTF-8 here` | Save the file as UTF-8. |
| `B0003` | `block comments do not exist` | `/* … */`. Start each comment line with `//`. |
| `B0004` | `there is no preprocessor` | A line that starts with `#`. Use `const` for values and `import` for other files. |
| `B0005` | `the operator '++' does not exist` / `'--'` | Write `+= 1` or `-= 1` as a statement. |
| `B0006` | `the operator '->' does not exist` | Write `.`, which also works through a pointer. |
| `B0007` | `the operator '?:' does not exist` / `'case' and ':' belong to switch` / `the label '…:' does not exist` / `bit-fields do not exist` | A `?` or a `:`. For `a ? b : c` use `if`/`else`, `T.min`/`T.max`, or `T.select(b, c, a)` (which evaluates both values). Place `case` inside `switch`; for a label use `while`, `break` and `continue`. For a C bit-field (`u32 flag : 1;`, the last message; help: `declare one u32 field for all the bits and read a part with a shift and a mask, as in (flags >> 3) & 7`) use masks and shifts. |
| `B0008` | `the source file is larger than 4 gigabytes` | Split the file. |
| `B0010` | `hexadecimal digits are missing after '0x'` / `binary digits are missing after '0b'` / `a binary literal has only the digits 0 and 1` | Complete the literal. |
| `B0011` | `a decimal literal does not start with 0; octal literals do not exist` | Remove the leading zeros, or write the value with `0x`. |
| `B0012` | `number literals have no suffix; '…' cannot follow a number` / `digit separators do not exist` / `a real literal needs a point before the exponent` | `1u`, `1L`, `1.0f`, `1_000`, `1e3`. Drop the suffix (the type comes from the context); write `1.0e3`. |
| `B0013` | `a real literal needs a digit on both sides of the point` | `5.` → `5.0`. (`.5` is reported as B0104.) |
| `B0014` | `digits are missing in the exponent` | `1.0e` → `1.0e3`. |
| `B0015` | `the integer literal does not fit in 64 bits` | Use a smaller value. |
| `B0016` | `the hexadecimal prefix is written in lower case` (also binary prefix, exponent marker) | Write `0x`, `0b`, `e`. |
| `B0020` | `the string literal is not closed on its line` | Close it with `"`. A string cannot span lines; write `\n`. |
| `B0021` | `the character literal is not closed on its line` | Close it with `'`. |
| `B0022` | `unknown escape sequence` | The escapes are `\n \t \r \0 \a \b \f \v \\ \" \' \xHH \u{H…}`. |
| `B0023` | ``the escape \x needs exactly two hexadecimal digits`` | `\x7` → `\x07`. |
| `B0024` | ``the escape \u needs hexadecimal digits inside braces`` | Write for example `\u{AC00}`. |
| `B0025` | `the escape does not name a Unicode code point` | A code point is at most 10FFFF and is not a surrogate. |
| `B0026` | `the character literal is empty` | `''`. Write one character. |
| `B0027` | `a character literal holds exactly one code point` | `'ab'`. Use a string literal for text. |

## bokki script: syntax errors

| Code | Message | Cause and fix |
| --- | --- | --- |
| `B0101` | `expected '…', found …` | A token is missing. Also: a constant without a value, a field with an initial value, an unclosed block. (A `do` loop of C is B0409.) |
| `B0102` | `expected a declaration, found …` | Something at the top level that is not an import, a constant, a structure, a function or a variable. Statements belong inside a function. |
| `B0103` | `a statement is a declaration, an assignment, a call or control flow; a value alone is not a statement` / `expected an assignment or a call, found …` | `x;`, `a + b;`, `do { … }`. Remove the statement or assign the value. |
| `B0104` | `expected an expression, found …` | An operand is missing. `.5` → `0.5`. |
| `B0105` | `expected a type, found …` / `expected a parameter after ',', found ')'` | Where a type has to stand: in `cast`, `size` or a parameter list. (`const u8* p` is B0110.) |
| `B0106` | `expected the name of …, found …` / `a type has at most one pair of brackets` / `'*' cannot follow the brackets of a type` | A name is missing or is a keyword; `f(void)` (help: `a function without parameters has empty parentheses: write () instead of (void)`); `i32[4][4]` (use one array and compute the index); `u8[]*` (write the `*` before the brackets). |
| `B0107` | `expected ';' after '…'` | A missing `;`. Also what C keywords the language does not have end in; the help line then names the keyword and the replacement: `static` (`'static' does not exist; a declaration is private to its file unless it starts with export, and a variable that keeps its value between calls is a global`), `extern` (import the file that declares the name), `unsigned int` / `signed` (the type says it: `u32`, `i32`, …), `inline` `register` `volatile` `restrict` (remove it), `typedef`, `enum` (one `const` for each value), `union`, `switch (x) {` (a chain of `if` and `else`), the comma operator (`return a, b;`: one statement for each expression), adjacent string literals (write one literal). |
| `B0108` | `the body of … is a block, but found …` | `if (x) return;`. Wrap the body in `{ }`, even when it is one statement. |
| `B0109` | `an import cannot be exported` / `'export' is written once` | Remove `export`. |
| `B0110` | `… is allowed only at the top level of a file` / `a function cannot be declared inside a function` / `'const' is only for top-level constants; remove it` | `struct`, `import`, `export` or a function inside a function: move it out. The last message is for the `const` of C in front of the type of a parameter, a local variable or a field (`const u8* text`, `const i32 n = 1;` in a function); it is reported once and the declaration is read as if the word were not there. Remove it, or move a real constant to the top level. |
| `B0111` | `the code is nested too deeply` / `the expression is too long a chain: more than 4000 expressions lie inside one another` | More than 998 nested parentheses, blocks, `if`, `while` or call arguments (997 links of `else if`); or one chain `a + a + …` (also `&&`, `||`, `.member`, `[index]`) with more than 3,999 operators. Split it: compute a part into a variable first, or move code into a function. |
| `B0112` | `unexpected ';'` / `unexpected '}'` | A `;` after a structure or a function, an empty statement `;;`, or an extra `}`. Remove it. |
| `B0113` | `an assignment is not an expression` | `if (a = b)`, `a = b = 0;`. To compare write `==`; make each assignment a statement of its own. |
| `B0114` | `one variable is declared in a statement` / `one field is declared at a time` | `i32 a, b;`. Write a separate declaration for each. |
| `B0115` | `a function needs a body` | `i32 f(i32 a);`. Prototypes appear only inside a host import block; definitions may come in any order. |
| `B0116` | `'else' does not follow the block of an 'if'` | An `else` without an `if`. |
| `B0117` | `expected an operator after ')', found …` | A C cast `(f32)x`. Write `cast(f32, x)`. |
| `B0118` | `a host function has no body` | Inside `import … { }` end each prototype with `;`. |
| `B0119` | `a function type has no body` | `function i32 F(i32 a) { … }`. End a function type with `;`, or remove the word `function` to define a function. |
| `B0120` | `'inline' marks a function, but this declares a variable` / `'inline' marks a function, but 'struct' follows` (also `const`, `import`, `export`) | `inline` stands only directly in front of the result type of a top-level function: `inline i32 name(…) { … }`, `export inline i32 name(…) { … }`. Remove it anywhere else. (Inside a function, `inline i32 y = x;` is B0107 with the same advice.) |

## bokki script: type errors

| Code | Message | Cause and fix |
| --- | --- | --- |
| `B0201` | `the type '…' is not defined` / `'…' is not an imported module` / `size takes a type, but '…' is a value` | A type name that does not exist (`int`, `char`, `bool`, `float`, `size_t`, `uint8_t`, `unsigned`, a misspelt structure); for a C type the help names the bokki type (`write i32`). `size(x)` with a variable: the help gives `size(`the type of x`)`. The types are `i8 u8 i16 u16 i32 u32 i64 u64 f32 f64`, the vector types and your structures; a structure of another module is `module.Name`. |
| `B0202` | `… cannot have the type …: small integers exist in memory only` / `… cannot be an array: arrays are not passed by value` / `… cannot have the type …: a structure with an array field is not a value` / `there is no pointer to void` / `a constant is an integer (i32 u32 i64 u64), a real or a u8[] string, not …` / `'uninitialized' leaves a local array or structure without its zeros, but '…' has the type i32` | A type used where it is not allowed. Use `i32`/`u32` for variables; pass a pointer or a slice; use `u8*` for untyped memory. |
| `B0203` | `the operands of '…' have different types: … and …` | No implicit conversion: `cast` one operand. For a pointer write the pointer first (`p + n`); pointers cannot be subtracted (convert both with `cast(u32, …)`); a scalar and a vector do not combine (`T.splat(…)`); a vector is shifted by a `u32`. For `x & 1 == 0` with a non-`i32` `x` the help says `'==' binds tighter than '&': put the '&' operation in parentheses, as in (a & b) == c` (with an `i32` `x` the expression is valid, compiles silently and is always 0). |
| `B0204` | `… has type …, expected …` | The assigned value, an argument, the returned value or an argument of a built-in has the wrong type. `cast(T, …)`. |
| `B0205` | `the operator '…' is not defined for the type …` | `%` on reals, `-` on unsigned (`0 - x`), `==` on structures or slices, bit operators on reals, an operator WebAssembly does not have for a lane type, any operator but `==` and `!=` on function values. |
| `B0206` | `a condition has type i32, not …` / `the operand of '!' has type i32, not …` / `an operand of && and \|\| has type i32, not …` | Compare with 0 or `null`. The help writes the comparison with the operand of the program: `compare with 0: write count != 0`, `compare with null: write p != null`, and for `!count` and `if (!p)`: `write count == 0 instead of !count`, `write p == null instead of !p`. For a slice: `text.length != 0`. For a vector: `v128.any_true(…)` or `T.all_true(…)`. |
| `B0207` | `cast cannot convert … to …` | Not one of the conversions of [language.md](language.md#9-conversions-cast). Small integers: mask with `& 0xFF`. Pointers convert to and from `u32` only. Vectors: see the help line. |
| `B0208` | `the literal … does not fit the type …` / `the value … does not fit the type …` / `a negative literal does not fit the unsigned type …` | The literal or constant is out of range for the type the context gives it. Use a wider type, or `cast`. A constant stored in a small integer (`*p = 300;`, a field argument of `make`, a list element) lies between −128 and 255 for `i8`/`u8` and between −32768 and 65535 for `i16`/`u16`; keep the low bits with `& 255`. |
| `B0209` | `a real literal cannot be the integer type …` | `i32 n = 2.5;` (write `cast(i32, 2.5)`), `count * 0.5` with an integer `count`: convert the other operand with `cast(f64, …)` and `cast` the result back. |
| `B0210` | `the left side of an assignment is a variable, *pointer, an element or a field` / `an array cannot be assigned as a whole` | Assign to a place. Copy arrays with `memory.copy` or element by element. |
| `B0211` | `'&' takes the address of a variable, a field or an element` / `the name of an array already is the address of its first element` / `a lane of a vector has no address` / `there is no pointer to a slice` | Remove `&` for an array; take the address of something that is in memory. |
| `B0212` | `'*' reads through a pointer, but the operand has type …` | `*` applied to a non-pointer. |
| `B0213` | `a value of type … cannot be indexed` / `a v128 has no lanes` | Only pointers, slices, arrays and lane vectors have elements. Give a `v128` a lane type with `cast`. |
| `B0214` | `an index has type i32 or u32, not …` / `argument 2 of 'f32x4.lane' has type i32 or u32, not f32` | `cast(u32, …)` the index. |
| `B0215` | `the structure '…' has no field '…'` / `a slice has the members address and length, not '…'` / `a value of type … has no member '…'` | A misspelt field; `.` through two levels of pointer (`(*pp).x`). |
| `B0216` | `'…' takes N arguments, but M were given` | Fix the call. |
| `B0217` | `'…' is not a function` / `the variable '…' cannot be called: its type is …, not a function type` / `only a function and a value of a function type can be called` | The callee is a function or a value of a function type. A local variable that hides a function of the same name cannot be called. Methods do not exist: `a.b(…)` calls the field `b` when its type is a function type. |
| `B0218` | `there is no built-in function '…'` / `a structure has the built-in function make only, not '…'` | The help names the replacement: `f32.sin` and the other 25 names of the module → `import math "math.bokki";` and `math.sin(…)` (`math64` for `f64`); `u32.abs` → an unsigned integer is never negative (`abs` exists for `i32` and `i64`); `T.clamp` → `T.max(low, T.min(x, high))`; `f32.round` → `f32.nearest`; `f32.fabs` → `f32.abs`; any other unknown name → the list of the built-ins of that type. `i32x4.add`: use the operator. The built-ins are listed in [language.md](language.md#10-built-in-functions). |
| `B0219` | `… has no value: the function called has no result` | The result of a `void` function was used. |
| `B0220` | `the function '…' has no result, but return gives a value` / `return needs a value of type …` | Make `return` agree with the result type. |
| `B0221` | `the function '…' can reach its end without a return` | Every path of a function with a result ends with `return`. A path that ends in `while (true)` without `break`, or in `unreachable();`, needs none (the help says so). |
| `B0222` | `a constant expression cannot call a function` / `a constant expression cannot read the variable '…'` / `the value of the function '…' is not known in a constant or in the length of an array` / `… is not a constant expression` / `the lane number is not a constant expression` | Constants, global initial values, array lengths and lane numbers allow only literals, constants, `size` and `cast`. A built-in call is never a constant expression, even with literal arguments. For a lane whose number is computed write `f32x4.lane(vector, index)` instead of `vector[index]`. |
| `B0223` | `the constant expression divides by zero` | Integer `/` or `%` by zero at compile time. |
| `B0224` | `'break' is used outside a loop or switch` / `'continue' is used outside a loop` | Use `break` inside a loop or switch and `continue` inside a loop. |
| `B0225` | `a list initializes a structure or a global array` / `a list initializes an array of numbers or pointers, not …` / `an array is initialized with a list` / `the list has N elements, but the array has M` | Lists supply one value per structure field, or elements of a global scalar array. Set local arrays element by element. |
| `B0226` | `the length of an array is at least 1` | No zero-length arrays. |
| `B0227` | `the pointer type of null cannot be told here` | Use `null` where a pointer type is expected, or write `cast(T*, null)`. |
| `B0228` | `'…' is not a value` / `the function '…' is not a value here: no function type is expected` / `the structure '…' is a type, not a value` / `the function type '…' is a type, not a value` / `the import '…' is not a value` | A reserved name, a type or a module name used as a value; or the name of a function where no function type is expected (`u32 x = f;`, `cast(u32, f)`). Call it with `f(…)`, or declare a function type and use the name where that type is expected, for example `cast(Type, f)`. |
| `B0229` | `the parameter '…' of the exported function '…' has the vector type …` (also `the result of …`, and for host functions) | A vector, or a structure that holds one, cannot cross the boundary of the module: pass a pointer to it or its lanes. (Until this version the code was shared with what is now B0233.) |
| `B0230` | `the lane number is N, but it has to be below M` | A lane index or shuffle index out of range. |
| `B0231` | `'…' is a relaxed SIMD instruction, and relaxed SIMD is not turned on` | Compile with `--feature relaxed-simd`. |
| `B0233` | `the function '…' is i32(i32), but the function type '…' is i32(i32, i32)` | A function used as a value of a function type needs exactly the parameter types and the result type of that type: change the function, or declare a function type that fits. |
| `B0234` | `the function '…' returns the address of its local variable '…', whose memory is given back when the function returns` (also `its parameter '…'`) | `return &local;`, `return &local.field;`, `return &localArray[i];`, `return localArray;`, `return slice(localArray, n);`, also in parentheses and inside `cast`, in a function whose result is a pointer or a slice. The stack frame is released on return, so the pointer leads to memory the next call overwrites. Let the caller pass a pointer to the memory, or keep the data in a global or in heap memory. The compiler also follows pointer offsets, slice construction and local copies with a known frame origin. A pointer supplied by the caller may still be returned. Indirect writes, aliases across loops, conflicting branch origins and very large control-flow graphs may prevent detection. To read the address of a frame as a number, return `cast(u32, …)` from a function with the result `u32`. |
| `B0232` | `the function '…' is marked inline, but it calls itself, directly or through other functions` / `the function '…' is marked inline, but it needs stack memory: it declares an array or a structure with an array, or takes the address of a variable` | A function that is expanded at every call cannot be recursive and cannot have a stack frame. Remove `inline`; or write the repetition with `while`; or let the caller pass a pointer to the memory. |

## bokki script: importing files

| Code | Message | Cause and fix |
| --- | --- | --- |
| `B0301` | `cannot find the imported file "…"` | The help lists the places searched. Check the path, or add a `--library` folder. |
| `B0302` | `cannot read the imported file "…": no file reader was given and no standard module has that name` | Go API only: set `Options.ReadFile`. |
| `B0303` | `the path of the import is empty` / `the path of the import contains the character with the code 0` | `import x "";`, or a path with `\0` in it. |
| `B0304` | `the imported file "../x.bokki" lies outside the folder of the entry file and outside the library folders` | Command line only (Go API: `Options.ConfineImports`). An import may read only below the folder of the entry file and below the `--library` folders; `..` that leaves them, an absolute path and a drive letter are refused. Move the file, or name its folder with `--library`. |

## bokki script: names and scopes

| Code | Message | Cause and fix |
| --- | --- | --- |
| `B0401` | `'…' is defined twice in this file` / `'…' is declared twice in the function '…'` / `the parameter '…' is declared twice` / `the field '…' is declared twice in the structure '…'` / `the host function '…' is declared twice in this import` | A name is defined once per file. In a function, a name cannot be declared while a parameter or a variable of the same or of an enclosing block with that name is still visible (help: `the earlier variable or parameter is still visible here; only blocks that lie next to each other can use the same name`). Functions cannot share a name. Rename. |
| `B0402` | `'…' is a reserved name and cannot be defined` (or `… cannot be the name of a variable` / `… of a parameter`) | `size`, `slice`, `cast`, `memory`, `unreachable`, `true`, `false`, `null` and the type names. Choose another name (`byteCount`, `part`, …). |
| `B0403` | `'…' is not defined` / `the function '…' is not defined` | A misspelt or missing name. A member of another module is `module.name`. |
| `B0404` | `'…' is not exported by the module '…'` | Write `export` in front of its declaration. |
| `B0405` | `the module '…' has no member '…'` / `the host import '…' has no function '…'` | A misspelt member. |
| `B0406` | `the structure '…' contains itself` | A structure can hold a pointer to itself, not itself. |
| `B0407` | `the constant '…' depends on itself` | A cycle between constants. |
| `B0408` | `'…' is not visible here: the block that declares it has ended` | Declare the variable in an enclosing block. (A name that was never declared is B0403.) |
| `B0409` | `'sizeof' does not exist` / `a conversion is not written as a call of the type` / `'do' does not exist; write the loop with while` | Write `size(type)`; write `cast(f32, value)` instead of `f32(value)`. Rewrite `do { … } while (…);` (help: `write while (true) { …; if (!(condition)) { break; } }`). |
| `B0410` | `the parameter '…' has the name of a type of the file` / `the variable '…' has the name of a type of the file` | The name of a structure or of a function type cannot be hidden; choose another name. (A local or a parameter **may** have the name of a function, a global, a constant or an import of the file, and hides it in its scope.) |

| `B0411` | `the exported function 'stack_pointer' has the name under which the module exports its stack pointer` / `the exported function 'table' has the name under which the module exports the table of its function values` | The module itself exports `stack_pointer` (when a function keeps data on the stack) and `table` (when function values are used). Give the function another name. |

## bokki script: memory options and limits

| Code | Message | Cause and fix |
| --- | --- | --- |
| `B0501` | `the stack and the static data need N pages of memory, but only M were asked for` / `the memory limit of N pages is below the first size of the memory, M` / `the stack size … is larger than the largest allowed, …` | Reported at line 1 of the entry file; when one global alone is too large for the pages asked for, at the name of that global (help: `the global '…' takes N bytes; …`). Raise `--memory-pages` / `--memory-limit` or lower `--stack-size`. |
| `B0502` | `the array is larger than the memory of a module can be` / `the structure '…' is larger …` / `the static data is larger …` | More than 2,147,483,632 bytes. |
| `B0503` | `the local variables of '…' need more memory than the whole stack has` | Make the stack larger (`--stack-size`) or put the data in a global. |
| `B0504` | `too many errors in this file: N more are not shown` | After 1,000 diagnostics in a file, the summary counts omitted errors, warnings or both. When only warnings are omitted the summary is a warning and does not fail the build. |
| `B0506` | Incompatible debug settings | Disable profiling, shrinking, loop optimization and loop reports when requesting a debug build through the Go API. |
| `B0505` | Profile does not match the program or contains no observations | Rebuild the training module from the same sources and collect fresh counts. Use automatic inlining without `--shrink`. |
| `B0900` | `internal error: the stack frame of '…' changed between two runs` | A defect of the compiler. Please report it. |
| `B0901` | `internal error: the inlined function '…' returns early without a block` | A defect of the compiler. Please report it; `--inline-limit 0` avoids it. |

## bokki script: warnings

A warning names code that compiles and is probably not what was meant. It is printed like an
error, with `warning[B0602]` in place of `error[…]`, and has `"severity":"warning"` in the JSON
form. It never changes the module, never fails the compilation and leaves the exit code 0;
`--warnings off` hides warnings and `--warnings error` makes them errors
([command-line.md](command-line.md#options)). A function gets warnings only when it has no
error. The standard modules get none.

| Code | Message | Cause and fix |
| --- | --- | --- |
| `B0601` | (not reported by this version) | Reserved for parts of the language that are not implemented. |
| `B0602` | `'==' binds tighter than '&': this is x & (1 == 0)` (any comparison with `&`, `\|`, `^`) | A comparison without parentheses is an operand of `&`, `\|` or `^`, and the other operand is not a truth itself. As in C the comparison is computed first, so `x & 1 == 0` is `x & 0`. The help writes both forms: `write (x & 1) == 0; to keep the meaning it has now, write x & (1 == 0)`. No warning when the comparison is parenthesized, and none for `a == b & c == d`, where both operands are truths. |
| `B0603` | `the variable '…' is never used` | A local variable that is never referenced in its scope. A reference to the same spelling in a sibling scope or a reference to the file-level name in the initializer does not count. Remove the declaration. Not reported when the initial value calls a function, because the call may be there for what it does. |
| `B0604` | `the parameter '…' of the function '…' is never used` | The body never names the parameter. Remove it and the argument of every call. Not reported for an exported function and for a function that is used as a value of a function type: their parameters are fixed by whoever calls them. |

## WebAssembly text: lexical errors

| Code | Message | Cause and fix |
| --- | --- | --- |
| `W0101` | `unexpected character` | A character that cannot be part of WAT. |
| `W0102` | `this string is not closed before the end of the line` / `this string is never closed` | Close the string. |
| `W0103` | `invalid escape sequence in string` | Use `\n \t \r \\ \" \'`, `\hh` or `\u{…}`. |
| `W0104` | `this block comment is never closed` | Close `(; … ;)`. |
| `W0105` | `malformed token "…"` / `an identifier needs at least one character after "$"` | Fix the token. |
| `W0106` | `annotations are not supported` | Remove the `(@…)` annotation. |
| `W0107` | `a string cannot hold a raw control character` | Write the character as an escape. |
| `W0108` | `malformed number "…"` | Fix the number. |
| `W0109` | `the source is too large to assemble` | Split the file. |

## WebAssembly text: syntax errors

| Code | Message | Cause and fix |
| --- | --- | --- |
| `W0201` | `this parenthesis is never closed` | Add the `)`. |
| `W0202` | `this parenthesis closes nothing` | Remove the `)`. |
| `W0203` | `unknown module field …` | The fields are `type import func table memory global export start elem data`. |
| `W0204` | `expected …` / `unexpected …` / `parameters must come before results` | A token where the grammar wants another. |
| `W0205` | `unknown instruction "…"` | A misspelt instruction, or one outside WebAssembly 2.0 + SIMD + relaxed SIMD. |
| `W0206` | `parentheses are nested too deeply` | Flatten the expression. |
| `W0207` | `this else does not belong to an open if` / `this end closes no block, loop or if` | Balance the control instructions. |
| `W0208` | `this … is never closed` | A `block`, `loop` or `if` without `end`. |

## WebAssembly text: names and values

| Code | Message | Cause and fix |
| --- | --- | --- |
| `W0301` | `unknown function $…` (or global, type, memory, …) / `unknown label …` | A `$name` that nothing defines. |
| `W0302` | `the … name $… is already used` / `the local name $… is already used in this function` | Rename. |
| `W0303` | `an import cannot come after a function, table, memory or global definition` | Move the imports to the front. |
| `W0304` | `unknown type …` | A `(type $t)` use that names no type. |
| `W0305` | `the parameters and results written here differ from the type the use names` | Make the inline signature agree with the type. |
| `W0306` | `the label … does not match …` | The label after `end` or `else` differs from the one of the block. |
| `W0307` | `the constant … is out of range for …` (also lane index, offset) | The value does not fit the instruction. |
| `W0308` | `the alignment … is not a power of two` | Fix `align=`. |
| `W0309` | `a module can have only one start function` | Remove one `(start …)`. |
| `W0310` | `a name must be valid UTF-8` | Fix the import or export name. |

## Validation of a module

Reported with `--validate` or `--check`. The message starts with what is wrong where, for
example `function 4 at offset 4: …`. The compiler's own output always validates; these codes
are met with hand-written WAT.

| Code | Meaning |
| --- | --- |
| `V0101` | A type index names no type. |
| `V0102` | A value type that does not exist in a type or a global. |
| `V0103` | An import of an unknown kind. |
| `V0104` | A table type with invalid limits or element type. |
| `V0105` | Memory limits that are invalid: more than 65,536 pages, or a maximum below the minimum. |
| `V0106` | More than one memory. |
| `V0107` | The initial value of a global is not a constant expression of the global's type. |
| `V0108` | An export names something that does not exist. |
| `V0109` | Two exports share a name. |
| `V0110` | The start function does not exist or has parameters or results. |
| `V0111` | An element segment is invalid: its table, offset or items. |
| `V0112` | A data segment is invalid: its memory or offset. |
| `V0113` | The name of an import or of an export is not valid UTF-8. |
| `V0114` | An edit removed a referenced item or made an existing reference impossible to rewrite. |

## Validation of a function body

| Code | Meaning |
| --- | --- |
| `V0201` | A malformed or unknown instruction. |
| `V0202` | An instruction finds operands of the wrong type on the stack. |
| `V0203` | `else` or `end` without a matching `block`, `loop` or `if`; blocks left open. |
| `V0204` | Values are left on the stack at the end of a block or of the function. |
| `V0205` | A branch names a label that does not exist. |
| `V0206` | An instruction names a local, global, function, table, type, data or element index that does not exist. |
| `V0207` | `global.set` writes a global that is not mutable. |
| `V0208` | A memory instruction in a module without a memory. |
| `V0209` | An alignment larger than the natural alignment of the access. |
| `V0210` | A lane number the vector does not have. |
| `V0211` | `ref.func` names a function that no element segment or export declares. |
| `V0212` | `select` with operands it does not accept, or with more than one type. |
| `V0213` | A block type that names no type. |
| `V0214` | A table instruction used with a table or segment of the wrong element type. |
| `V0215` | A local with a value type that does not exist. |
| `V0216` | A call of a function whose type index is out of range. |

## The command line tool

These codes appear only with `--diagnostics json`; in the text form the same problems are
printed as `cupbokki: …` lines. `line` and `column` are 0.

| Code | Meaning | Exit code |
| --- | --- | --- |
| `T0001` | An error in the arguments: unknown option, missing or invalid value, no input, clashing outputs. `help` is `run 'cupbokki --help' for usage`. | 2 |
| `T0002` | An input could not be read, or a pattern matched no file. | 3 |
| `T0003` | An output could not be written. | 3 |

## Internal error

| Code | Meaning |
| --- | --- |
| `X0001` | The compiler itself failed. The message starts with `internal error:` and `help` holds a stack trace. The exit code is 4. This is always a defect of the compiler, never of the program; please report it with the input. |
