# Porting C and C++ to bokki script

This guide tells how each C and C++ construct is written in bokki script. It assumes the
[language reference](language.md); the modules named here are in the
[standard library](standard-library.md), the JavaScript side is in
[javascript-host.md](javascript-host.md), and every diagnostic code is in
[diagnostics.md](diagnostics.md).

See the [compact reference](reference.txt) for a summary of the language and APIs.

Every `bokki` block in this file is compiled by the test suite. Blocks followed by a `js` block
are also run in Node.js with the shown checks.

Read these four differences first. They cause most porting errors.

1. **No implicit conversion.** Both operands of an operator have the same type, and so do a value
   and the place it goes to. Only literals adapt. Follow [the conversion rule](#implicit-conversions--the-mechanical-rule).
2. **A condition is an `i32`.** `if (count)` and `if (pointer)` are errors; write `count != 0`,
   `pointer != null`.
3. **Control flow.** Use braces for `for`, `while` and `if`/`else`. Switch arms never fall through. No `do`,
   `goto`, `++`, `?:` (`T.select` is not a replacement for every `?:`: it evaluates
   both values).
4. **Small integers live in memory only.** `i8 u8 i16 u16` are types of fields, elements and
   pointer targets. Variables, parameters and results are `i32 u32 i64 u64 f32 f64`.

## Contents

- [Summary table](#summary-table)
- [Types](#types)
- [Implicit conversions — the mechanical rule](#implicit-conversions--the-mechanical-rule)
- [Literals](#literals)
- [Control flow](#control-flow): [`for`](#for--while), [`do … while`](#do--while), [`switch`](#switch--if-chain), [`goto`](#goto), [ternary](#ternary-operator), [`++`/`--`](#increment-and-decrement), [comma and assignment expressions](#comma-operator-and-assignment-expressions)
- [Declarations](#declarations): [`sizeof`](#sizeof), [`typedef`](#typedef), [`enum`](#enum), [`#define`](#define-and-macros), [`#include`](#include-and-headers--modules), [`static`/`extern`](#static-and-extern), [globals](#globals-and-initializers)
- [Arrays](#arrays), [Pointers](#pointers), [Strings](#strings)
- [Structures](#structures), [Unions and bit-fields](#unions-and-bit-fields)
- [Function pointers](#function-pointers)
- [Memory](#memory): [`malloc`/`free`](#malloc-and-free), [`memcpy`/`memset`/`memcmp`](#memcpy-memset-memcmp)
- [Input and output](#printf-and-io--host-imports)
- [`math.h`](#mathh)
- [Other C features](#other-c-features)
- [C++](#c)
- [SIMD intrinsics](#simd-intrinsics)
- [Worked ports](#worked-ports): [CRC-32](#port-1--crc-32), [quicksort](#port-2--in-place-quicksort), [particles](#port-3--particle-update)
- [Checklist](#checklist)

## Summary table

| C / C++ | bokki script | Section |
|---|---|---|
| `int`, `unsigned`, `long long`, `float`, `double` | `i32`, `u32`, `i64`, `f32`, `f64` | [Types](#types) |
| `char`, `short`, `uint8_t` … as variables | `i32` or `u32`; the small type only in fields and elements | [Types](#types) |
| `bool`, `true`, `false` | `i32`, `true` (1), `false` (0) | [Types](#types) |
| `size_t`, `uintptr_t`, `ptrdiff_t` | `u32`, `u32`, `i32` | [Types](#types) |
| implicit conversion, promotion | explicit `cast(T, x)` | [Rule](#implicit-conversions--the-mechanical-rule) |
| `(T)x` | `cast(T, x)`; to a small type: `x & 0xFF` | [Rule](#implicit-conversions--the-mechanical-rule) |
| `10u`, `10L`, `1.5f`, `010`, `1e3` | `10`, `10`, `1.5`, `8`, `1.0e3` | [Literals](#literals) |
| `if (x)`, `if (p)`, `!x` | `if (x != 0)`, `if (p != null)`, `x == 0` | [Rule](#implicit-conversions--the-mechanical-rule) |
| `for (init; cond; step)` | `init; while (cond) { … step; }` | [`for`](#for--while) |
| `do { … } while (c);` | `while (true) { … if (!(c)) { break; } }` | [`do`](#do--while) |
| `switch` | `if` / `else if` chain | [`switch`](#switch--if-chain) |
| `goto` | `break`, a helper function, or a one-pass `while` | [`goto`](#goto) |
| `c ? a : b` | `if`/`else`; `T.select(a, b, c)` when both values may be evaluated; `T.min`/`T.max` | [Ternary](#ternary-operator) |
| `abs(x)`, `MIN(a, b)`, `MAX(a, b)` on integers | `i32.abs(x)` (`i64.abs`), `i32.min(a, b)`, `i32.max(a, b)` (`u32.` compares unsigned) | [Ternary](#ternary-operator) |
| `i++`, `--i` | `i += 1;`, `i -= 1;` as statements | [`++`](#increment-and-decrement) |
| `a = b = 0;`, `a, b` | separate statements | [Comma](#comma-operator-and-assignment-expressions) |
| `sizeof(T)`, `sizeof x` | `size(T)` (a type only) | [`sizeof`](#sizeof) |
| `typedef` | none; write the type itself | [`typedef`](#typedef) |
| `enum { A, B }` | `const i32 A = 0; const i32 B = 1;` | [`enum`](#enum) |
| `#define N 16` | `const u32 N = 16;` | [`#define`](#define-and-macros) |
| `#define SQ(x) ((x)*(x))` | a small function per type (inlined automatically) | [`#define`](#define-and-macros) |
| `#include "x.h"` | `import x "x.bokki";` then `x.name` | [`#include`](#include-and-headers--modules) |
| `static` function or global | a declaration without `export` | [`static`](#static-and-extern) |
| `extern`, prototypes | none; order of definitions is free | [`static`](#static-and-extern) |
| `int a[4] = {1,2,3,4};` (global) | `i32[4] a = {1, 2, 3, 4};` | [Globals](#globals-and-initializers) |
| `int a[4] = {…};` (local) | `i32[4] a;` then element assignments | [Arrays](#arrays) |
| `int m[3][4]` | `i32[12] m;` and `m[row * 4 + column]` | [Arrays](#arrays) |
| `T *p`, `p->f`, `*p`, `p[i]`, `&x` | `T* p`, `p.f`, `*p`, `p[i]`, `&x` | [Pointers](#pointers) |
| `void *` | `u8*` | [Pointers](#pointers) |
| `NULL`, `nullptr` | `null` | [Pointers](#pointers) |
| `q - p` | `(cast(u32, q) - cast(u32, p)) / size(T)` | [Pointers](#pointers) |
| `const char *s` (zero terminated) | `u8[] s` (address and length) | [Strings](#strings) |
| `struct P p = {1, 2};` | `P p = P.make(1, 2);` | [Structures](#structures) |
| `union`, bit-fields | `T.reinterpret`, pointer casts, masks and shifts | [Unions](#unions-and-bit-fields) |
| function pointer, callback, `qsort` comparator | a function type `function i32 F(i32 x);`, the bare function name as the value | [Function pointers](#function-pointers) |
| `malloc`, `free`, `realloc`, `calloc` | `allocator.allocate`, `allocator.release`, `allocator.resize`, `allocator.allocateArray`; arenas with `heap` | [`malloc`](#malloc-and-free) |
| `memcpy`, `memmove`, `memset` | `memory.copy`, `memory.copy`, `memory.fill` | [`memcpy`](#memcpy-memset-memcmp) |
| `printf`, files, time | host imports | [I/O](#printf-and-io--host-imports) |
| `sqrt`, `fabs`, `floor`, `sin` … | `f64.sqrt`, `f64.abs`, `f64.floor`, `math64.sin` … | [`math.h`](#mathh) |
| variadic functions | one function per argument list, or a slice | [Other](#other-c-features) |
| class, method, `this` | `struct` and functions taking `T* self` | [C++](#c) |
| template, overload | one function per type, distinct names | [C++](#c) |
| virtual function | a function value in the structure or in a shared table structure; or a kind field and an `if` chain | [C++](#c) |
| exception | status result; `unreachable()` for fatal errors | [C++](#c) |
| `__m128`, `float32x4_t` | `f32x4` and the other lane types | [SIMD](#simd-intrinsics) |

## Types

| C type | As variable, parameter, result | As field, array element, pointer target |
|---|---|---|
| `char` (text), `unsigned char`, `uint8_t` | `u32` | `u8` |
| `signed char`, `int8_t` | `i32` | `i8` |
| `short`, `int16_t` | `i32` | `i16` |
| `unsigned short`, `uint16_t` | `u32` | `u16` |
| `int`, `int32_t`, `long` (32 bit) | `i32` | `i32` |
| `unsigned`, `uint32_t`, `size_t`, `uintptr_t` | `u32` | `u32` |
| `ptrdiff_t`, `intptr_t`, `ssize_t` | `i32` | `i32` |
| `long long`, `int64_t` | `i64` | `i64` |
| `unsigned long long`, `uint64_t` | `u64` | `u64` |
| `float` | `f32` | `f32` |
| `double`, `long double` | `f64` | `f64` |
| `bool`, `_Bool` | `i32` | `u8` or `i32` |
| `T *` | `T*` | `T*` |
| `void *` | `u8*` | `u8*` |
| `void` (result) | `void` | — |

- A WebAssembly address has 32 bits: pointers and `size_t` are 4 bytes. C `long` is 32 or 64
  bits depending on the platform the code came from; choose by what the code needs.
- There is no 128 bit integer and no `long double` wider than `f64`.
- Reading a `u8` or `u16` gives a `u32`; reading an `i8` or `i16` gives an `i32`. Storing takes
  the 32 bit type of the same sign and keeps the low bits.
- A function without parameters is written `i32 f()`; `i32 f(void)` is an error.

```bokki
struct Header {
    u8 kind;       // unsigned char kind;
    i16 offset;    // short offset;
    u32 length;    // size_t length;
}

export i32 describe(Header* header) {
    u32 kind = header.kind;         // u8 → u32
    i32 offset = header.offset;     // i16 → i32
    header.kind = kind + 1;         // stores the low 8 bits
    return offset + cast(i32, kind);
}
```

A small integer type in any other place is an error:

```bokki error=B0202
export u8 first(u8* text) {
    u8 value = *text;
    return value;
}
```

```text diagnostic
error[B0202]: a result cannot have the type u8: small integers exist in memory only
help: use u32
error[B0202]: a variable cannot have the type u8: small integers exist in memory only
help: use u32; small integers are for fields, elements and what a pointer leads to
```

## Implicit conversions — the mechanical rule

C converts silently in five places: integer promotion, the usual arithmetic conversions between
the two operands of an operator, assignment, argument passing and `return`. bokki script
converts nowhere. Apply these steps to every expression, from the leaves upward.

**Step 1 — give every leaf its bokki type.**

| Leaf | Type |
|---|---|
| variable, parameter, call | its declared type (after the [type table](#types)) |
| read of a `u8`/`u16` field, element or pointer target | `u32` |
| read of an `i8`/`i16` field, element or pointer target | `i32` |
| comparison, `&&`, `\|\|`, `!` | `i32` (0 or 1) |
| `size(T)`, `slice.length` | `u32` |
| literal, or an expression made of literals only | no type yet; it takes the type step 3 asks for |

**Step 2 — find the type C computes in.** For a binary arithmetic, bitwise or comparison
operator, with both operands at least 32 bits wide after step 1:

| Operand types in C (after promotion) | C computes in | Write |
|---|---|---|
| same type | that type | nothing |
| `int` and `unsigned` | `unsigned` | `cast(u32, theIntOperand)` |
| 32 bit and `long long` | `long long` | `cast(i64, the32BitOperand)` |
| 32 bit and `unsigned long long` | `unsigned long long` | `cast(u64, the32BitOperand)` |
| `long long` and `unsigned long long` | `unsigned long long` | `cast(u64, theSignedOperand)` |
| integer and `float` | `float` | `cast(f32, theIntegerOperand)` |
| integer or `float` and `double` | `double` | `cast(f64, theOtherOperand)` |

`cast` from a 32 bit to a 64 bit integer extends by the sign of the **source** type, as C does:
`cast(i64, u32Value)` zero-extends, `cast(u64, i32Value)` sign-extends.

**Step 3 — convert at the five places.** Where the type of a value differs from the type of the
other operand (step 2), of the assigned place, of the parameter or of the result, wrap it in
`cast(Target, value)`. A literal needs no cast: it takes the wanted type by itself.

**Step 4 — correct the C `int` promotion of small unsigned values.** C promotes `unsigned char`
and `unsigned short` to *signed* `int` before arithmetic; bokki script reads them as `u32`. The
low 32 bits agree for `+ - * & | ^ ~ << == !=`. They do not agree for `/ % >> < <= > >=`, for a
conversion to 64 bits or to a real, and whenever a difference may be negative. In those cases
cast the read to `i32` first.

```c
// C: the difference is an int and may be negative
int delta(const unsigned char *a, const unsigned char *b) {
    return a[0] - b[0];
}
int isBelow(const unsigned char *a, const unsigned char *b) {
    return a[0] - b[0] < 0;
}
```

```bokki run
export i32 delta(u8* a, u8* b) {
    return cast(i32, a[0]) - cast(i32, b[0]);
}

export i32 isBelow(u8* a, u8* b) {
    return cast(i32, a[0]) - cast(i32, b[0]) < 0;
}

// Wrong port: u32 arithmetic wraps around and is never below zero.
export i32 isBelowWrong(u8* a, u8* b) {
    return a[0] - b[0] < 0;
}

u8[16] scratch;

export u8* buffer() {
    return scratch;
}
```

```js check
const bytes8 = new Uint8Array(exports.memory.buffer);
const address = exports.buffer() >>> 0;
bytes8[address] = 3;
bytes8[address + 1] = 5;
assert.strictEqual(exports.delta(address, address + 1), -2);
assert.strictEqual(exports.isBelow(address, address + 1), 1);
assert.strictEqual(exports.isBelowWrong(address, address + 1), 0);
```

**Step 5 — conversions to a small type.** `cast` has no small integer target. A C cast to a small
type that is used as a *value* is a mask or a sign extension; a store into a small field or
element truncates by itself.

| C | bokki script |
|---|---|
| `(uint8_t)x`, `(unsigned char)x` | `x & 0xFF` |
| `(uint16_t)x` | `x & 0xFFFF` |
| `(int8_t)x` with `i32 x` | `(x << 24) >> 24` |
| `(int16_t)x` with `i32 x` | `(x << 16) >> 16` |
| `p->byteField = x;` with `i32 x` | `p.byteField = cast(u32, x);` (for `i8`/`i16` fields no cast) |

**Step 6 — conditions.** The condition of `if` and `while` and the operands of `&&`, `||`, `!`
are `i32`.

| C | bokki script |
|---|---|
| `if (n)` with `int n` | `if (n != 0)` — `if (n)` is accepted for `i32`, rejected for every other type |
| `if (u)` with unsigned, 64 bit or real `u` | `if (u != 0)`, `if (x != 0.0)` |
| `if (p)`, `if (!p)` | `if (p != null)`, `if (p == null)` |
| `!n` with non-`i32` `n` | `n == 0` |
| `while (*s)` | `while (*s != 0)` |
| `flag = a < b;` | the same; the result of a comparison is an `i32` |
| `count += (a < b);` with `u32 count` | `count += cast(u32, a < b);` |

**Step 7 — things that C leaves undefined and bokki script defines.**

| Operation | C | bokki script |
|---|---|---|
| signed overflow of `+ - *` | undefined | wraps around |
| shift by the width or more | undefined | the count is taken modulo 32 or 64 |
| `>>` of a negative signed value | implementation defined | arithmetic shift (`i32`, `i64`); logical for `u32`, `u64` |
| `/` or `%` by zero | undefined | trap |
| `INT_MIN / -1` | undefined | trap; `INT_MIN % -1` is 0 |
| real to integer out of range | undefined | saturates to the nearest end of the range; NaN gives 0 |
| index out of bounds, null dereference | undefined | not checked; reads or writes other memory, traps only outside the memory |

The sign of `/ % >> < <= > >=` and of widening comes from the operand type. A C expression that
relies on a cast for the signedness of one operation needs the same cast here:

```bokki
// C: (unsigned)value >> 28          arithmetic versus logical shift
export u32 topBits(i32 value) {
    return cast(u32, value) >> 28;
}

// C: i < n   with int i and unsigned n; C compares as unsigned
export i32 isInside(i32 index, u32 count) {
    return cast(u32, index) < count;
}

// C: long long product = (long long)a * b;
export i64 wideProduct(i32 a, i32 b) {
    return cast(i64, a) * cast(i64, b);
}

// C: float mean = total / count;    float divided by unsigned
export f32 mean(f32 total, u32 count) {
    return total / cast(f32, count);
}

// C: x << n   with unsigned long long x and int n: both operands of a shift have one type
export u64 shiftLeft(u64 value, i32 count) {
    return value << cast(u64, count);
}
```

What the compiler prints when a conversion is missing:

```bokki error=B0203
export u32 offsetOf(u32 index, i32 offset) {
    return index + offset;
}
```

```text diagnostic
error[B0203]: the operands of '+' have different types: u32 and i32
help: there is no implicit conversion; write cast(u32, …) or cast(i32, …)
```

```bokki error=B0204
export i64 widen(i32 value) {
    i64 wide = value;
    return wide;
}
```

```text diagnostic
error[B0204]: the assigned value has type i32, expected i64
help: there is no implicit conversion; write cast(i64, …)
```

```bokki error=B0206
export i32 isSet(u32 flags) {
    if (flags) {
        return 1;
    }
    return 0;
}
```

```text diagnostic
error[B0206]: a condition has type i32, not u32
help: compare with 0: write flags != 0
```

## Literals

| C | bokki script | Note |
|---|---|---|
| `10u`, `10U`, `10L`, `10ULL` | `10` | no suffixes; the context gives the type |
| `1.5f` | `1.5` | |
| `1e3`, `.5`, `5.` | `1.0e3`, `0.5`, `5.0` | a point with a digit on both sides |
| `010` (octal) | `8` or `0x8` | no octal |
| `0XFF`, `0B11` | `0xFF`, `0b11` | lower case prefix |
| `1'000'000` | `1000000` | no digit separators |
| `'a'`, `'\n'`, `'\x41'` | the same | an integer literal with the code point as value |
| `"text"` | `"text"` | a `u8[]` slice **without** a terminating zero |
| `"a" "b"` | `"ab"` | adjacent literals are not joined |

Rules that differ from C:

- A literal takes the type of the place it is used in: the other operand, the declared type, the
  parameter, the result. Without such a place an integer literal is `i32` and a real literal `f64`.
- The value must fit the type. `u32 x = -1;` and `i32 x = 0xFFFFFFFF;` are errors: write
  `0xFFFFFFFF` for the `u32` and `-1` for the `i32`. For "all bits set" of any integer type write `~0`.
- An integer literal may become a real: `f32 one = 1;` and `x * 2` with a real `x` are fine. A
  real literal never becomes an integer: `i32 n = 2.0;` is error B0209.
- A value above the `i32` range with no typed place needs one: `cast(u64, 5000000000)`.
- **An expression of literals only is typed as a whole.** In a real context `1 / 2` is `0.5`, not
  the `0` of C integer division, and `cast(f64, 7 / 2)` is `3.5`. Where the C code relies on
  integer division of two literals, write the result (`3`) or give one operand a type through a
  constant.

```bokki run
const i32 SEVEN = 7;

export f64 literalQuotient() {
    return 7 / 2;                    // 3.5: both literals are f64 here
}

export f64 integerQuotient() {
    return cast(f64, SEVEN / 2);     // 3.0: SEVEN is an i32, so the division is an integer division
}

export u32 allBits() {
    return ~0;
}

export u64 large() {
    return cast(u64, 5000000000) + 1;
}
```

```js check
assert.strictEqual(exports.literalQuotient(), 3.5);
assert.strictEqual(exports.integerQuotient(), 3);
assert.strictEqual(exports.allBits() >>> 0, 0xFFFFFFFF);
assert.strictEqual(exports.large(), 5000000001n);
```

```bokki error=B0012
export f32 scale(f32 value) {
    return value * 0.5f;
}
```

```text diagnostic
error[B0012]: number literals have no suffix; 'f' cannot follow a number
help: remove the suffix: the type comes from the context; use cast to convert
```

## Control flow

### `for` → `while`

You can retain a counted loop directly as `for (i32 i = 0; i < count; i += 1) { … }`.
The step runs on `continue`. When converting to `while`, use the following rules.

Move the initialization before the loop and the step to the end of the body. **Every `continue`
of the C loop needs the step in front of it**, because `continue` in a `while` jumps straight to
the condition.

The loop variable of a C `for` belongs to the loop; after the move it belongs to the block
around the loop. Two C loops in the same block that each declare `int i` would therefore
declare `i` twice in one block, which is an error (B0401). Either declare it once and assign
it again, as below, or put each loop with its variable in a block of its own —
`{ i32 i = 0; while (i < count) { … } }` — which is exactly the C scope: blocks that lie next
to each other can use the same name. An inner block cannot declare a name that is still
visible from an outer block or is a parameter.

```c
int sumOdd(const int *values, int count) {
    int total = 0;
    for (int i = 0; i < count; i++) {
        if (values[i] % 2 == 0) continue;
        total += values[i];
    }
    for (int i = 0; i < count; i++) {
        if (values[i] < 0) break;
        total += 1;
    }
    return total;
}
```

```bokki
export i32 sumOdd(i32* values, i32 count) {
    i32 total = 0;
    i32 i = 0;
    while (i < count) {
        if (values[i] % 2 == 0) {
            i += 1;          // the step, repeated before continue
            continue;
        }
        total += values[i];
        i += 1;
    }
    i = 0;                   // the second loop uses the same variable again
    while (i < count) {
        if (values[i] < 0) {
            break;
        }
        total += 1;
        i += 1;
    }
    return total;
}
```

`for (;;)` is `while (true)`. An index may be `i32` or `u32`.

```bokki error=B0005
export i32 sum(i32 count) {
    i32 total = 0;
    for (i32 i = 0; i < count; i++) {
        total += i;
    }
    return total;
}
```

```text diagnostic
error[B0005]: the operator '++' does not exist
help: write += 1
```

### `do … while`

```c
do {
    value /= 10;
    digits++;
} while (value != 0);
```

```bokki
export i32 countDigits(u32 value) {
    i32 digits = 0;
    while (true) {
        value /= 10;
        digits += 1;
        if (!(value != 0)) {     // the C condition, negated
            break;
        }
    }
    return digits;
}
```

A `continue` inside a C `do` body jumps to the condition. In this form it would skip the
condition, so replace it by an `if`/`else` around the rest of the body.

### `switch` → `if` chain

Keep the switch when each case stands on its own. Every arm ends implicitly
and may also use `break;`. There is no fall-through, even for an empty case.
When several cases share a body, an `if` chain can be simpler.

Each `case` is one comparison; cases that share a body are joined with `||`; `default` is the
last `else`. A `break` of the C `switch` disappears. (A `break` inside the chain would now end
the enclosing `while`.)

```c
int daysIn(int month, int isLeap) {
    switch (month) {
    case 2:
        return isLeap ? 29 : 28;
    case 4: case 6: case 9: case 11:
        return 30;
    default:
        return 31;
    }
}
```

```bokki
export i32 daysIn(i32 month, i32 isLeap) {
    if (month == 2) {
        if (isLeap != 0) {
            return 29;
        }
        return 28;
    } else if (month == 4 || month == 6 || month == 9 || month == 11) {
        return 30;
    } else {
        return 31;
    }
}
```

Evaluate the switched expression once into a variable when it has side effects or is not
trivial. Fall-through from one case body into the next has no direct form: repeat the shared
statements, move them into a function, or order the code so that the shared tail follows the
chain. A dense `switch` used as a jump table compiles to a linear chain of comparisons; when
that matters, test ranges first (`if (code < 16) { … } else { … }`), or make each case a function and
index a global array of function values ([function pointers](#function-pointers)).

### `goto`

There are no labels. The usual uses have these forms:

| C use of `goto` | bokki script |
|---|---|
| leave a nested loop | put the loops in a function and `return`, or set a flag and `break` twice |
| `goto cleanup;` on error | a one-pass `while (true) { … break; }` followed by the cleanup, or a helper function whose caller cleans up |
| `goto retry;` | `while (true) { … if (done) { break; } }` |
| state machine | a `state` variable and an `if` chain inside `while` |

```bokki
import heap "heap.bokki";

i32 process(u8* block) {
    if (block[0] != 0) {
        return -1;                // was: goto fail;
    }
    block[0] = 1;
    return 0;
}

export i32 run() {
    i32 status = -1;
    u8* block = heap.allocate(64, 1);
    while (true) {                // one pass; break is the "goto cleanup"
        if (block == null) {
            break;
        }
        if (process(block) != 0) {
            break;
        }
        status = 0;
        break;
    }
    heap.reset();                 // cleanup:
    return status;
}
```

### Ternary operator

There are three replacements. Choose by what the two values are.

| C | bokki script | When |
|---|---|---|
| `a < b ? a : b`, `MIN`, `MAX`, clamps | `T.min(a, b)`, `T.max(a, b)` for `i32 u32 i64 u64 f32 f64` | always; `u32.min` compares unsigned, `i32.min` signed |
| `c ? a : b` with two cheap values | `T.select(a, b, c)` — the **condition is the last argument** and is an `i32` | only when evaluating **both** `a` and `b` is harmless |
| any other `c ? a : b` | a variable and `if`/`else` | a value that may trap or has an effect: `p ? p->x : 0`, `n ? total / n : 0`, `ok ? next() : 0` |

`T.select` is the WebAssembly `select` instruction, not a branch: it always evaluates its three
operands, in order, and then picks one. `i32.select(total / n, 0, n != 0)` divides by zero and
traps; `i32.select(p.x, 0, p != null)` reads through the null pointer.

```bokki run
export i32 clampIndex(i32 index, i32 count) {
    // C: int last = count > 0 ? count - 1 : 0;   return index < last ? index : last;
    i32 last = i32.select(count - 1, 0, count > 0);
    return i32.min(index, last);
}

export i32 absolute(i32 value) {
    // C: abs(value)
    return i32.select(value, 0 - value, value >= 0);
}

export i32 average(i32 total, i32 count) {
    // C: count ? total / count : 0     — the division must not run for 0: if/else
    if (count != 0) {
        return total / count;
    }
    return 0;
}

export f32 clampUnit(f32 value) {
    // C: value < 0 ? 0 : value > 1 ? 1 : value
    return f32.min(f32.max(value, 0.0), 1.0);
}
```

```js check
assert.strictEqual(exports.clampIndex(7, 5), 4);
assert.strictEqual(exports.clampIndex(7, 0), 0);
assert.strictEqual(exports.absolute(-9), 9);
assert.strictEqual(exports.average(9, 0), 0);
assert.strictEqual(exports.clampUnit(1.5), 1);
```

`f32.min`/`f32.max` return NaN when either argument is NaN; `a < b ? a : b` returns `b` then.
Use `f32.select(a, b, a < b)` or the `if` form when that difference matters.

### Increment and decrement

`++` and `--` do not exist. Write `x += 1;` and `x -= 1;` as statements of their own, placed
where the C side effect happens: before the use for a prefix operator, after it for a postfix one.

| C | bokki script |
|---|---|
| `i++;`, `++i;` | `i += 1;` |
| `x = a[i++];` | `x = a[i]; i += 1;` |
| `x = a[--i];` | `i -= 1; x = a[i];` |
| `*p++ = v;` | `*p = v; p += 1;` |
| `while (n--) { … }` | `while (n != 0) { n -= 1; … }` and, if `n` is used after the loop, `n -= 1;` after it |
| `while ((c = *s++) != 0) { … }` | below |

```bokki
export u32 countSpaces(u8* text) {
    u32 count = 0;
    while (true) {
        u32 character = *text;     // c = *s++
        text += 1;
        if (character == 0) {
            break;
        }
        if (character == ' ') {
            count += 1;
        }
    }
    return count;
}
```

A variable declared in a loop body without an initial value is set to zero each time the
declaration is passed.

### Comma operator and assignment expressions

An assignment is a statement, not an expression, and there is no comma operator. Split.

| C | bokki script |
|---|---|
| `a = b = 0;` | `a = 0; b = 0;` |
| `int a = 0, b = 1;` | `i32 a = 0; i32 b = 1;` |
| `for (i = 0, j = n; …; i++, j--)` | `i = 0; j = n; while (…) { … i += 1; j -= 1; }` |
| `if ((n = read()) > 0)` | `n = read(); if (n > 0)` |
| `f(x), g(x);` | `f(x); g(x);` |

A call may stand alone as a statement and its result is dropped. Any other expression alone
(`x;`, `a + b;`) is an error. To drop a `(void)value;` cast, delete the line.

## Declarations

### `sizeof`

`size(T)` takes a **type** and is a `u32` constant. There is no `sizeof expression`: name the
type of the expression. For the element count of an array use the constant the array was
declared with.

```bokki
struct Sample {
    f64 time;
    f32 value;
    u8 channel;
}

const u32 SAMPLE_COUNT = 64;
Sample[SAMPLE_COUNT] samples;

export u32 bytesUsed() {
    // C: sizeof samples, sizeof samples / sizeof samples[0]
    return size(Sample[SAMPLE_COUNT]) + size(Sample) * SAMPLE_COUNT;
}
```

Structure layout follows the C rule for natural alignment: fields in order, each at a multiple
of its alignment, the size rounded up to the largest alignment. `Sample` above is 16 bytes. Two
differences from common C targets: pointers and `size_t` are 4 bytes, and the lane types and
`v128` are aligned to 16.

### `typedef`

There is none. Write the underlying type. A structure is named directly (`Point p;`, never
`struct Point p;`). Handle and index types become `u32` or `i32`. The trailing `;` after a
C `struct { … };` is an error (B0112): remove it.

### `enum`

Use `enum Shape { Circle, Box }` and refer to `Shape.Circle` and `Shape.Box` for scoped i32 values.
For unqualified names or bit masks use one `const` per value. Constant expressions may refer to other
constants.

```bokki
// enum Shape { SHAPE_CIRCLE, SHAPE_BOX, SHAPE_COUNT };
const i32 SHAPE_CIRCLE = 0;
const i32 SHAPE_BOX = SHAPE_CIRCLE + 1;
const i32 SHAPE_COUNT = SHAPE_BOX + 1;

// enum Flags { FLAG_VISIBLE = 1 << 0, FLAG_SOLID = 1 << 1 };
const u32 FLAG_VISIBLE = 1 << 0;
const u32 FLAG_SOLID = 1 << 1;

export i32 isSolidBox(i32 shape, u32 flags) {
    return shape == SHAPE_BOX && (flags & FLAG_SOLID) != 0;
}
```

`==` binds tighter than `&`, as in C: keep the parentheses in `(flags & FLAG_SOLID) != 0`.
Without them the compiler gives the warning B0602 (or, when the types then differ, the error
B0203).

### `#define` and macros

There is no preprocessor.

| C | bokki script |
|---|---|
| `#define N 16` | `const u32 N = 16;` (types: `i32 u32 i64 u64 f32 f64`, and `u8[]` for text) |
| `#define PI 3.14159f` | `const f32 PI = 3.14159;` |
| `#define NAME "demo"` | `const u8[] NAME = "demo";` |
| `#define SQUARE(x) ((x) * (x))` | a function for each type that is used |
| `#define MIN(a, b)` | `f32.min`, or a function for each integer type |
| `#ifdef DEBUG … #endif` | no conditional compilation; keep two entry files that import the shared module, or an `if` on a constant |
| `#x`, `a##b`, `__FILE__`, `__LINE__` | no equivalent |
| `assert(c)` | `if (!(c)) { unreachable(); }` |
| include guards, `#pragma once` | delete; a module is read once |

A `const` is a compile-time value and takes no memory; it exists only at the top level of a
file. A constant expression may use literals, other constants, `size`, `cast` and operators — no
function calls, not even built-in ones (`const f32 R = f32.sqrt(2.0);` is error B0222; write the
number).

Small functions without loops are inlined by the compiler, so a function costs nothing over a
macro. Unlike a macro, a function evaluates each argument once. A C `static inline` helper
that is larger, or has a loop, and must still be expanded in a hot loop keeps the word:
`inline f32 lengthSquared(Particle* particle) { … }` is expanded at every call
([language.md](language.md#20-what-the-compiler-does-to-your-code)). It cannot be recursive
and cannot declare a local array (B0232).

```bokki
const u32 CAPACITY = 16;
const f32 PI = 3.14159265;
const u8[] NAME = "demo";

f32 square(f32 value) {
    return value * value;
}

i32 squareInteger(i32 value) {
    return value * value;
}

export f32 circleArea(f32 radius) {
    return PI * square(radius);
}

export i32 check(i32 value) {
    if (!(value >= 0)) {           // assert(value >= 0);
        unreachable();
    }
    return squareInteger(value) + cast(i32, CAPACITY + NAME.length);
}
```

### `#include` and headers → modules

A `.c`/`.h` pair becomes one `.bokki` file. What the header declared gets `export`; everything
else is private to the file. The user writes `import name "file.bokki";` and reaches members as
`name.member`. All files are compiled into **one** WebAssembly module; there is no linking step.

```bokki file=vector2.bokki
export struct Vector2 {
    f32 x;
    f32 y;
}

export const f32 EPSILON = 0.0001;

export i32 callCount = 0;      // an exported global variable

f32 square(f32 value) {        // private: no export
    return value * value;
}

export f32 lengthSquared(Vector2 v) {
    callCount += 1;
    return square(v.x) + square(v.y);
}
```

```bokki
import vector2 "vector2.bokki";

export i32 isTiny(f32 x, f32 y) {
    vector2.Vector2 v = vector2.Vector2.make(x, y);
    return vector2.lengthSquared(v) < vector2.EPSILON;
}

export i32 calls() {
    return vector2.callCount;
}
```

- A path is looked up beside the importing file, then in the `--library` folders, then among the
  standard modules (`heap.bokki`, `text.bokki`, `math.bokki`, `math64.bokki`, …).
- Only the `export` functions of the **entry file** (the file given to `cupbokki`) become
  WebAssembly exports. `export` in an imported file means "visible to importers".
- Functions, globals and strings that the entry file's exports do not reach are left out of the output.
- System headers have no counterpart: see [`math.h`](#mathh), [memory](#memory),
  [strings](#strings) and [I/O](#printf-and-io--host-imports).

### `static` and `extern`

| C | bokki script |
|---|---|
| `static` function, `static` global | no keyword; a declaration without `export` is private to its file |
| `static` local variable | a global variable with a unique name |
| `extern int counter;` | `export i32 counter;` in the module that owns it; `module.counter` elsewhere |
| function prototype `int f(int);` | delete; definitions may come in any order |
| `register`, `auto` | delete |
| `inline`, `static inline` | delete (small functions are inlined automatically), or keep `inline` alone, directly in front of the result type, to force expansion at every call |

The keywords themselves are errors, and the help line of the diagnostic names the keyword and
what to write:

```bokki error=B0107
static i32 counter;

export i32 next() {
    counter += 1;
    return counter;
}
```

```text diagnostic
error[B0107]: expected ';' after 'i32'
help: 'static' does not exist; a declaration is private to its file unless it starts with export, and a variable that keeps its value between calls is a global
```

```bokki
u32 nextIdentifier = 1;        // was: static unsigned next = 1; inside the function

export u32 makeIdentifier() {
    u32 result = nextIdentifier;
    nextIdentifier += 1;
    return result;
}
```

### Globals and initializers

- A global starts with one **constant expression**, or with zero when it has none.
- A global array of numbers or pointers may start with a list `{ … }`; missing elements are zero.
- Structures with scalar fields support positional constant lists. Arrays of structures and vectors start as zero. Fill them in an exported `initialize`
  function that the host calls once, or lazily behind a flag.
- A local variable cannot have a list; assign the elements.
- A global array of a function type may start with a list of function names.
- A parameter or local variable may have the name of a global, a function, a constant or an
  import of the file and then hides it; it may not have the name of a structure or of a
  function type (B0410). A local is not shadowed in an inner block (B0401).

```c
static const int primes[5] = {2, 3, 5, 7, 11};
static struct { float x, y; } origin = {1.0f, 2.0f};
static const char *names[2] = {"north", "south"};
```

```bokki run
i32[5] primes = {2, 3, 5, 7, 11};

struct Point {
    f32 x;
    f32 y;
}

Point origin;                 // without an initializer, starts as zero

struct Name {
    u8[] text;
}

Name[2] names;                // slices cannot be listed either
i32 isReady = 0;

void initialize() {
    origin = Point.make(1.0, 2.0);
    names[0].text = "north";
    names[1].text = "south";
    isReady = 1;
}

export f32 sum() {
    if (isReady == 0) {
        initialize();
    }
    return origin.x + origin.y + cast(f32, primes[4]) + cast(f32, names[1].text.length);
}
```

```js check
assert.strictEqual(exports.sum(), 1 + 2 + 11 + 5);
```

Global data is not read-only: there is no `const` storage, and a stray write through a pointer
changes it.

## Arrays

| C | bokki script |
|---|---|
| `int a[8];` | `i32[8] a;` — the length follows the type |
| `int a[] = {1, 2, 3};` | `i32[3] a = {1, 2, 3};` (global only; the length is always written) |
| `int a[N]` with a variable `N` (VLA), `alloca` | allocate from the heap; lengths are constant expressions ≥ 1 |
| `int m[3][4];`, `m[r][c]` | `i32[12] m;`, `m[r * 4 + c]` |
| `void f(int a[])`, `void f(int *a, size_t n)` | `void f(i32* a, u32 n)` or `void f(i32[] a)` |
| array to pointer decay | the same: an array name is a `T*` to its first element |
| `&a[0]`, `&a` | `a` or `&a[0]`; `&a` is an error (B0211) |
| `a = b;` for arrays, array as a value | `memory.copy(a, b, size(T[N]));` |
| `sizeof a / sizeof a[0]` | the length constant |

- A local array lives on the linear-memory stack (64 KiB by default, `--stack-size`); it is zero
  when declared. A function that has one checks at entry that its frame fits and traps otherwise.
  C leaves a local array uninitialized; the bokki form of that is
  `u8[4096] buffer = uninitialized;`, which saves the zero fill of a large buffer that the
  function fills itself. As in C, a pointer to a local array is dead after the function returns;
  `return localArray;` and `return &local;` are the error B0234.
- A global array of 16 bytes or more starts at a multiple of 16, whatever its elements are,
  which is what C code with `alignas(16)` buffers needs; `allocator.allocate` returns
  multiples of 16 too. A shorter global array, a field and a local array are aligned to their
  element type only: a `u8[8]` can start at any address.
- An index is `i32` or `u32`. **Indices are not checked.**
- A slice `T[]` is an address with a length, two values passed together. Make one from a pointer
  with `slice(pointer, length)`; read `s.address`, `s.length`, `s[i]`. Prefer a slice where C
  passes a pointer and a count side by side.

```bokki run
const u32 ROWS = 3;
const u32 COLUMNS = 4;
f32[ROWS * COLUMNS] matrix;

f32 total(f32[] values) {
    f32 result = 0.0;
    u32 index = 0;
    while (index < values.length) {
        result += values[index];
        index += 1;
    }
    return result;
}

export f32 fillAndSum() {
    u32 row = 0;
    while (row < ROWS) {
        u32 column = 0;
        while (column < COLUMNS) {
            matrix[row * COLUMNS + column] = cast(f32, row * 10 + column);
            column += 1;
        }
        row += 1;
    }
    f32[4] copy;                                             // a local array, on the stack
    memory.copy(copy, matrix + 2 * COLUMNS, size(f32[4]));   // row 2
    return total(slice(copy, 4)) + total(slice(matrix, ROWS * COLUMNS));
}
```

```js check
// row 2 is 20 21 22 23; all rows: 0+1+2+3 + 10+11+12+13 + 20+21+22+23
assert.strictEqual(exports.fillAndSum(), 86 + 138);
```

```bokki error=B0106
i32[3][4] grid;
```

```text diagnostic
error[B0106]: a type has at most one pair of brackets
help: arrays of arrays do not exist; use one array and write m[row * 4 + column]
```

## Pointers

| C | bokki script |
|---|---|
| `int *p;`, `int **pp;` | `i32* p;`, `i32** pp;` — `*` belongs to the type |
| `int *a, b;` | `i32* a; i32 b;` |
| `*p`, `p[i]`, `&x`, `&a[i]`, `&s.f` | the same |
| `p->field`, `(*p).field` | `p.field` |
| `p + n`, `p - n`, `p += n` | the same; `n` is `i32` or `u32`, the step is `size(T)`; write the pointer first (`n + p` is an error) |
| `p++` | `p += 1;` |
| `q - p` | `(cast(u32, q) - cast(u32, p)) / size(T)` |
| `p < q`, `p == q` | the same, for two pointers of one type |
| `NULL`, `nullptr`, `0` as a pointer | `null` |
| `if (p)`, `if (!p)` | `if (p != null)`, `if (p == null)` |
| `void *` | `u8*` |
| `(T *)p` | `cast(T*, p)` |
| `(uintptr_t)p`, `(T *)address` | `cast(u32, p)`, `cast(T*, address)` with a `u32` address |
| `const T *`, `T *const`, `restrict`, `volatile` | drop the qualifier |
| pointer to a function | [none](#function-pointers) |

- `.`, `*` and `[ ]` follow one level of pointer. With a `P** pp` write `(*pp).x`.
- Only `u32` converts to and from a pointer. From an `i32`: `cast(T*, cast(u32, value))`.
- Address 0 is not mapped away: `*p` with a null `p` reads the 16 guard bytes at address 0,
  which are zero unless something wrote there. **A null dereference does not trap.**
- Taking the address of a local variable moves that variable to the linear-memory stack. The
  pointer is invalid after the function returns, as in C.
- Loads and stores through a pointer that is not aligned for its type work.

```c
int sumList(const struct Node *node) {
    int total = 0;
    for (; node; node = node->next) total += node->value;
    return total;
}
ptrdiff_t distance(const int *first, const int *last) { return last - first; }
void swap(int *a, int *b) { int t = *a; *a = *b; *b = t; }
```

```bokki
struct Node {
    i32 value;
    Node* next;
}

export i32 sumList(Node* node) {
    i32 total = 0;
    while (node != null) {
        total += node.value;
        node = node.next;
    }
    return total;
}

export i32 distance(i32* first, i32* last) {
    return cast(i32, (cast(u32, last) - cast(u32, first)) / size(i32));
}

void swap(i32* a, i32* b) {
    i32 saved = *a;
    *a = *b;
    *b = saved;
}

export i32 swapped(i32 x, i32 y) {
    swap(&x, &y);            // x and y now live on the stack
    return x - y;
}
```

```bokki error=B0006
struct Node {
    i32 value;
}

export i32 valueOf(Node* node) {
    return node->value;
}
```

```text diagnostic
error[B0006]: the operator '->' does not exist
help: write '.', which also works through a pointer
```

## Strings

A C string is a `char *` to bytes that end with a zero. A bokki string is a **slice `u8[]`**: an
address and a byte count, no terminator. A string literal is a `u8[]` whose bytes are UTF-8.

| C | bokki script |
|---|---|
| `const char *s` parameter | `u8[] s` — the host passes two numbers, address and length |
| `strlen(s)` | `s.length` |
| `s[i]` | `s[i]` (a `u32`) |
| `s + n` (suffix) | `slice(s.address + n, s.length - n)` — no copy |
| `strcmp`, `strncmp`, `strstr`, `strchr` | `text.compare`/`text.equal`, `text.startsWith`, `text.find`, `text.findByte` |
| `atoi`, `strtol`, `strtod` | `text.parseInteger`, `text.parseReal` (result: value and bytes read) |
| `sprintf(buffer, "%d", n)` | `text.formatInteger(n, buffer)`; also `formatUnsigned`, `formatReal`, `formatReal32` |
| `strcpy`, `memcpy` of text | `text.copy(s, buffer)` (returns the written part), or `memory.copy(target, s.address, s.length)` |
| `strcat`, building text | `text.concatenate(left, right, buffer)`; for many pieces write into a buffer and keep the position |
| `char *` from other code → slice, slice → `char *` | `text.fromZeroTerminated(p)` (no copy), `text.toZeroTerminated(s, buffer)` (copies and appends the zero; null when the buffer is too short) |
| `tolower`, `isdigit`, `strtok` | `text.toLowerCase`, `text.isDigit`, `text.nextToken`; see [standard-library.md](standard-library.md#text) |
| `char buffer[64];` | `u8[64] buffer;` and `slice(buffer, 64)` |
| `char *p = "abc";` | `u8[] s = "abc";` — or `u8* p = "abc".address;` when only the address is wanted (no terminator follows the bytes) |
| a literal that must end with zero | write the zero: `"abc\0"` |
| `'a'`, `c - '0'`, `c >= 'a' && c <= 'z'` | the same, with `c` a `u32` |

Converting at the edges:

```bokki run
import text "text.bokki";

// C string to slice: count the bytes up to the zero.
u8[] fromCString(u8* start) {
    u32 length = 0;
    while (start[length] != 0) {
        length += 1;
    }
    return slice(start, length);
}

// Slice to C string: copy and append a zero. The target must hold length + 1 bytes.
u8* toCString(u8[] source, u8* target) {
    memory.copy(target, source.address, source.length);
    target[source.length] = 0;
    return target;
}

u8[32] scratch;

export i32 roundTrip() {
    u8[] greeting = "hello";
    u8* terminated = toCString(greeting, scratch);
    u8[] back = fromCString(terminated);
    return text.equal(back, "hello") && back.length == 5;
}

// "key=value" → the number after '='; -1 when there is none
export i64 valueOf(u8[] line) {
    i32 position = text.findByte(line, '=');
    if (position < 0) {
        return -1;
    }
    u32 start = cast(u32, position) + 1;
    text.ParsedInteger parsed = text.parseInteger(slice(line.address + start, line.length - start));
    if (parsed.length == 0) {
        return -1;
    }
    return parsed.value;
}

// writes "<n> items" into the buffer and returns the bytes written
export u32 describe(i64 count, u8* buffer) {
    u8[] digits = text.formatInteger(count, slice(buffer, 20));
    u8[] suffix = " items";
    memory.copy(buffer + digits.length, suffix.address, suffix.length);
    return digits.length + suffix.length;
}

export u8* scratchAddress() {
    return scratch;
}
```

```js check
assert.strictEqual(exports.roundTrip(), 1);
const memory = new Uint8Array(exports.memory.buffer);
const address = exports.scratchAddress() >>> 0;
const line = new TextEncoder().encode('width=640');
memory.set(line, address);
assert.strictEqual(exports.valueOf(address, line.length), 640n);     // a u8[] parameter is two arguments
const written = exports.describe(-12n, address);
assert.strictEqual(new TextDecoder().decode(memory.subarray(address, address + written)), '-12 items');
```

`.length` counts bytes, not characters. Text from the host arrives as UTF-8 bytes written into
the memory by JavaScript (`TextEncoder`); see [javascript-host.md](javascript-host.md).

```bokki error=B0204
export u32 firstByte() {
    u8* name = "demo";
    return *name;
}
```

```text diagnostic
error[B0204]: the assigned value has type u8[], expected u8*
```

Write `u8[] name = "demo";` and use `name[0]`, or `u8* name = "demo".address;`.

## Structures

| C | bokki script |
|---|---|
| `struct P { float x, y; };` | `struct P { f32 x; f32 y; }` — one field per declaration, no `;` after `}` |
| `struct P p;` | `P p;` |
| `struct P p = {1, 2};`, `(struct P){1, 2}` | `P p = P.make(1.0, 2.0);` — every field, in order |
| `struct P p = {.y = 2};` | `P p;` (all zero) then `p.y = 2.0;` |
| `struct P p = {0};`, `memset(&p, 0, sizeof p)` | `P p;` — a declaration without a value is zero |
| `p.x`, `q->x` | `p.x`, `q.x` |
| `a = b;` (copy) | `a = b;`, also `*p = *q;` |
| `a == b` for structures | none in C either; compare the fields |
| passing and returning by value | allowed for a structure **without array fields** (a *value structure*) |
| structure with an array field | pass a pointer; `=` still copies it |
| nested structure field | the same |
| anonymous `struct`/`union` field, flexible array member | none; name the field, keep a pointer and a count |
| `struct P *next;` inside `P` | `P* next;` |
| `offsetof`, packed structures, `#pragma pack` | none; layout is always natural alignment |

A value structure is passed as one WebAssembly value per field and returned as several results;
its local variables are WebAssembly locals, not memory. It costs nothing to pass small structures
by value, and **a function can return several values** by returning a structure, which replaces C
"out" parameters.

```c
typedef struct { float x, y; } Vec2;
typedef struct { Vec2 position; Vec2 velocity; float mass; } Body;

Vec2 add(Vec2 a, Vec2 b) { return (Vec2){a.x + b.x, a.y + b.y}; }
Vec2 scale(Vec2 v, float s) { return (Vec2){v.x * s, v.y * s}; }
void step(Body *body, float dt) {
    body->position = add(body->position, scale(body->velocity, dt));
}
int divide(int a, int b, int *remainder) { *remainder = a % b; return a / b; }
```

```bokki run
struct Vec2 {
    f32 x;
    f32 y;
}

struct Body {
    Vec2 position;
    Vec2 velocity;
    f32 mass;
}

Vec2 add(Vec2 a, Vec2 b) {
    return Vec2.make(a.x + b.x, a.y + b.y);
}

Vec2 scale(Vec2 v, f32 factor) {
    return Vec2.make(v.x * factor, v.y * factor);
}

void step(Body* body, f32 dt) {
    body.position = add(body.position, scale(body.velocity, dt));
}

struct Division {
    i32 quotient;
    i32 remainder;
}

export Division divide(i32 a, i32 b) {        // two results instead of an out parameter
    return Division.make(a / b, a % b);
}

Body ball;

export f32 run() {
    ball.velocity = Vec2.make(2.0, -1.0);
    ball.mass = 1.0;
    step(&ball, 0.5);
    step(&ball, 0.5);
    return ball.position.x * 10.0 + ball.position.y;
}
```

```js check
assert.strictEqual(exports.run(), 19);
assert.deepStrictEqual(exports.divide(17, 5), [3, 2]);      // a structure result arrives as an array
```

```bokki error=B0202
struct Matrix {
    f32[16] cells;
}

export f32 trace(Matrix m) {
    return m.cells[0] + m.cells[5] + m.cells[10] + m.cells[15];
}
```

```text diagnostic
error[B0202]: a parameter cannot have the type Matrix: a structure with an array field is not a value
help: pass a pointer to it
```

## Unions and bit-fields

There is no `union`. Choose by what the union was for.

**Reading the bits of a real as an integer** — `T.reinterpret`:

```c
float absolute(float x) { union { float f; uint32_t u; } v = { x }; v.u &= 0x7FFFFFFF; return v.f; }
```

```bokki
export f32 absolute(f32 x) {
    return f32.reinterpret(u32.reinterpret(x) & 0x7FFFFFFF);
}

export u64 bitsOf(f64 x) {
    return u64.reinterpret(x);
}
```

**Tagged union (variant)** — a structure with a kind and either the fields of every variant, or
a byte array that is read through a cast pointer:

```bokki run
const i32 KIND_INTEGER = 0;
const i32 KIND_REAL = 1;

struct Value {
    i32 kind;
    u8[8] payload;          // union { int64_t integer; double real; }
}

void setReal(Value* value, f64 real) {
    value.kind = KIND_REAL;
    *cast(f64*, value.payload) = real;
}

void setInteger(Value* value, i64 integer) {
    value.kind = KIND_INTEGER;
    *cast(i64*, value.payload) = integer;
}

f64 asReal(Value* value) {
    if (value.kind == KIND_REAL) {
        return *cast(f64*, value.payload);
    }
    return cast(f64, *cast(i64*, value.payload));
}

Value first;
Value second;

export f64 total() {
    setReal(&first, 1.5);
    setInteger(&second, 40);
    return asReal(&first) + asReal(&second);
}
```

```js check
assert.strictEqual(exports.total(), 41.5);
```

`payload` has alignment 1, so the `f64` inside is not aligned; that is allowed. Put an `i64` or
`f64` field first in the structure if alignment matters for speed.

**Bit-fields** — one integer field, masks and shifts:

```c
struct Flags { unsigned visible : 1; unsigned layer : 3; unsigned id : 12; };
```

```bokki run
const u32 VISIBLE_MASK = 0x1;
const u32 LAYER_SHIFT = 1;
const u32 LAYER_MASK = 0x7;
const u32 ID_SHIFT = 4;
const u32 ID_MASK = 0xFFF;

u32 layerOf(u32 flags) {
    return (flags >> LAYER_SHIFT) & LAYER_MASK;
}

u32 withLayer(u32 flags, u32 layer) {
    return (flags & ~(LAYER_MASK << LAYER_SHIFT)) | ((layer & LAYER_MASK) << LAYER_SHIFT);
}

u32 withId(u32 flags, u32 id) {
    return (flags & ~(ID_MASK << ID_SHIFT)) | ((id & ID_MASK) << ID_SHIFT);
}

export u32 pack(u32 layer, u32 id) {
    return withId(withLayer(VISIBLE_MASK, layer), id);
}

export u32 unpackLayer(u32 flags) {
    return layerOf(flags);
}
```

```js check
const packed = exports.pack(5, 0xABC) >>> 0;
assert.strictEqual(packed, 1 | (5 << 1) | (0xABC << 4));
assert.strictEqual(exports.unpackLayer(packed), 5);
```

The bit order of C bit-fields is implementation defined; when the layout is shared with other
code or a file format, take the masks from that format, not from the C declaration.

## Function pointers

A C function pointer type becomes a **function type**: a type with a name, declared at the top
level with the word `function` ([language.md](language.md#17-function-types-and-function-values)).
The value of a function is its bare name, and a call through a value looks like any call.

| C | bokki script |
|---|---|
| `typedef int (*Operation)(int, int);` | `function i32 Operation(i32 a, i32 b);` |
| `int (*operation)(int, int)` written in place, without a `typedef` | declare a named function type and use the name; there is no anonymous form |
| `operation = add;`, `operation = &add;` | `operation = add;` — no `&` |
| `operation(a, b)`, `(*operation)(a, b)` | `operation(a, b)` |
| `if (operation)`, `if (!operation)` | `if (operation != null)`, `if (operation == null)` |
| `static Operation table[] = {add, subtract};` | `Operation[2] table = { add, subtract };` (a global; a local array is filled by assignments) |
| `handlers[opcode](x)` | `handlers[opcode](x)` |
| `object->update(object, dt)` | `object.update(object, dt)` |
| `void *context` passed with the callback | `u8* context`; the callback casts it to the real pointer type |
| `(Other)operation` | `cast(Other, operation)` |
| `(uintptr_t)operation` | `cast(u32, operation)` |
| callback **from the host** | an exported function, or a function value: `exports.table.get(number)` ([javascript-host.md](javascript-host.md#7-function-values-and-the-table)) |
| callback **into the host** | a host import; `alias.name` is its function value |

What differs from C:

- **The signature is exact.** `i32 compare(i32* a, i32* b)` is not a value of
  `function i32 Compare(u8* a, u8* b);` — C lets `int (*)(const int*, const int*)` pass as a
  `qsort` comparator after a cast; here the function itself takes `u8*` and casts inside.
- **Types are distinct by name.** Two function types with the same signature do not mix
  without `cast`.
- **A wrong call traps.** Calling `null`, or calling through a type the function does not have,
  stops the program with a trap (undefined behaviour in C).
- **Not a constant.** A function value cannot be a `const`; use a global variable.
- A function value is a number (an index into the exported `table`), not an address in the
  linear memory. It fits a `u32` field and can be stored in any structure.

```c
typedef int (*Operation)(int, int);
static int add(int a, int b) { return a + b; }
static int subtract(int a, int b) { return a - b; }
static int multiply(int a, int b) { return a * b; }
static const Operation operations[3] = { add, subtract, multiply };
int fold(const int *values, int count, int start, Operation operation) {
    for (int i = 0; i < count; i++) start = operation(start, values[i]);
    return start;
}
int foldByCode(const int *values, int count, int start, unsigned code) {
    return code < 3 ? fold(values, count, start, operations[code]) : 0;
}
```

```bokki run
function i32 Operation(i32 a, i32 b);

i32 add(i32 a, i32 b) { return a + b; }
i32 subtract(i32 a, i32 b) { return a - b; }
i32 multiply(i32 a, i32 b) { return a * b; }

Operation[3] operations = { add, subtract, multiply };

i32 fold(i32* values, i32 count, i32 start, Operation operation) {
    i32 i = 0;
    while (i < count) {
        start = operation(start, values[i]);
        i += 1;
    }
    return start;
}

export i32 foldByCode(i32* values, i32 count, i32 start, u32 code) {
    if (code < 3) {
        return fold(values, count, start, operations[code]);
    }
    return 0;
}

i32[4] numbers = {1, 2, 3, 4};
export i32* numbersAddress() { return numbers; }
```

```js check
const numbers = exports.numbersAddress();
assert.strictEqual(exports.foldByCode(numbers, 4, 0, 0), 10);
assert.strictEqual(exports.foldByCode(numbers, 4, 100, 1), 90);
assert.strictEqual(exports.foldByCode(numbers, 4, 1, 2), 24);
assert.strictEqual(exports.foldByCode(numbers, 4, 1, 7), 0);
```

A function is a value only where a function type is expected. `cast(u32, twice)` is an error
because `u32` is not a function type; write `cast(u32, cast(Operation, twice))`:

```bokki error=B0228
i32 twice(i32 value) {
    return value * 2;
}

export u32 addressOf() {
    return cast(u32, twice);
}
```

```text diagnostic
error[B0228]: the function 'twice' is not a value here: no function type is expected
help: call it with twice(…), or use it where a function type is expected: declare one with function …; and write for example cast(Type, twice)
```

### `qsort` with a comparator

`qsort(base, count, size, compare)` sorts elements of any type through `void*`. The port keeps
that shape: `u8*` for `void*`, a function type for the comparator, `memory.copy` to move the
elements. The comparator has exactly the parameter types of the function type and casts to the
element type inside, as the C comparator does.

```c
typedef struct { int id; float score; } Player;

static int byScoreDescending(const void *a, const void *b) {
    const Player *left = a, *right = b;
    return (left->score < right->score) - (left->score > right->score);
}
static int byId(const void *a, const void *b) {
    return ((const Player *)a)->id - ((const Player *)b)->id;
}
/* qsort(players, count, sizeof(Player), byScoreDescending); */
```

```bokki run
function i32 Compare(u8* left, u8* right);     // < 0, 0, > 0 as for qsort

struct Player {
    i32 id;
    f32 score;
}

i32 byScoreDescending(u8* a, u8* b) {
    Player* left = cast(Player*, a);
    Player* right = cast(Player*, b);
    return (left.score < right.score) - (left.score > right.score);
}

i32 byId(u8* a, u8* b) {
    return cast(Player*, a).id - cast(Player*, b).id;
}

const u32 LARGEST_ELEMENT = 64;

// qsort: an insertion sort over elements of elementBytes bytes each (at most LARGEST_ELEMENT).
void sortElements(u8* base, u32 count, u32 elementBytes, Compare compare) {
    u8[LARGEST_ELEMENT] moved;                 // the element being inserted
    u32 index = 1;
    while (index < count) {
        memory.copy(moved, base + index * elementBytes, elementBytes);
        u32 position = index;
        while (position > 0 && compare(moved, base + (position - 1) * elementBytes) < 0) {
            memory.copy(base + position * elementBytes, base + (position - 1) * elementBytes, elementBytes);
            position -= 1;
        }
        memory.copy(base + position * elementBytes, moved, elementBytes);
        index += 1;
    }
}

Player[4] players;

export Player* playersAddress() { return players; }
export void sortByScore() { sortElements(cast(u8*, players), 4, size(Player), byScoreDescending); }
export void sortById() { sortElements(cast(u8*, players), 4, size(Player), byId); }
```

```js check
const address = exports.playersAddress() >>> 0;
const view = new DataView(exports.memory.buffer, address, 32);
[[7, 1.5], [3, 9.0], [9, 4.25], [1, 4.5]].forEach(([id, score], index) => {
  view.setInt32(index * 8, id, true);
  view.setFloat32(index * 8 + 4, score, true);
});
const ids = () => [0, 1, 2, 3].map((index) => view.getInt32(index * 8, true));
exports.sortByScore();
assert.deepStrictEqual(ids(), [3, 1, 9, 7]);
exports.sortById();
assert.deepStrictEqual(ids(), [1, 3, 7, 9]);
```

For arrays of plain numbers in ascending order the module `sort` is shorter and much faster
(`sort.sortI32`, `sort.sortF32`, …, and `sort.sortU32ByKey` to order records by a key): a call
through a function value is never inlined. When the comparator is known at compile time and the
loop is hot, write the comparison into the loop instead of passing it.

### Other uses

| C use | bokki script |
|---|---|
| table of handlers `handlers[opcode](…)` | a global array of a function type with a list; check the index before the call ([dispatch table](language.md#a-dispatch-table)) |
| state machine with `state = nextStateFunction` | a variable of a function type; a state function may return the next one: `function State State(u32 input);` |
| virtual method table | function values in the structure, or in one shared table structure per class ([C++](#c)) |
| function chosen once at start-up | a global of a function type: `Operation current = add;` |
| a small closed set of targets in a hot loop | an integer code and an `if` chain of direct calls is still the fastest form: direct calls are inlined, calls through a value are not |

## Memory

### `malloc` and `free`

The language does not manage a heap. The memory from `memory.heap()` upward is free for the
program, and two standard modules hand it out ([standard-library.md](standard-library.md)):

- `allocator` — a general allocator with individual release: the direct counterpart of
  `malloc`/`free`/`realloc`/`calloc`. Use it when ported code frees blocks one by one.
- `heap` — a bump allocator: `heap.allocate` only moves a pointer, `heap.reset()` gives
  everything back at once. Smaller and faster; use it when all blocks die together.

| C | bokki script |
|---|---|
| `malloc(n)` | `allocator.allocate(n)` — a `u8*` at a multiple of 16; `null` when the memory cannot grow |
| `(T *)malloc(count * sizeof(T))` | `cast(T*, allocator.allocate(count * size(T)))` |
| `calloc(count, n)` | `allocator.allocateArray(count, n)` (zeroed; `null` when the product overflows) |
| `realloc(p, n)` | `allocator.resize(p, n)` — on `null` the old block is still valid |
| `free(p)` | `allocator.release(p)`; `null` is allowed |
| `aligned_alloc(a, n)` | `allocator.allocateAligned(n, a)` |
| `malloc_usable_size(p)` | `allocator.usableSize(p)` |
| `alloca`, VLA | a fixed local array, or `heap.allocate` in an arena |
| arena / region allocation | `heap.allocate(n, alignment)` and `heap.reset()` |

`allocator.release` and `allocator.resize` trap (`unreachable`) when the address is plainly not
a block in use (not a multiple of 16, outside the allocator's memory, released twice in a row).
As in C, use after release and writes past the end of a block are not detected.

```bokki run
import allocator "allocator.bokki";

struct Node {
    i32 value;
    Node* next;
}

Node* head = null;

export i32 push(i32 value) {
    Node* node = cast(Node*, allocator.allocate(size(Node)));
    if (node == null) {
        return 0;                              // out of memory
    }
    node.value = value;
    node.next = head;
    head = node;
    return 1;
}

export i32 pop() {
    Node* node = head;
    if (node == null) {
        return -1;
    }
    i32 value = node.value;
    head = node.next;
    allocator.release(cast(u8*, node));        // free(node)
    return value;
}

export u32 inUse() {
    return allocator.bytesInUse();
}
```

```js check
assert.strictEqual(exports.inUse(), 0);
for (let value = 1; value <= 1000; value++) assert.strictEqual(exports.push(value), 1);
assert.ok(exports.inUse() >= 1000 * 8);
for (let value = 1000; value >= 1; value--) assert.strictEqual(exports.pop(), value);
assert.strictEqual(exports.pop(), -1);
assert.strictEqual(exports.inUse(), 0);          // everything was given back
```

For `heap.allocate` the `alignment` is a power of two: 1 for bytes, 4 for `i32`/`f32`/pointers,
8 for `i64`/`f64`, 16 for vectors. `heap.reset()` makes every earlier block of `heap` invalid.
When a program uses both modules, see the note on mixing them in
[standard-library.md](standard-library.md). Two patterns need no general allocator:

**Arena (frame allocator).** Allocate freely during one unit of work — a frame, a request, a
parse — and call `heap.reset()` at its start. This fits most ported code whose `free` calls are
all at the end.

**Fixed-size pool with a free list.** For objects of one type that are created and destroyed in
any order (`malloc`/`free` of nodes, particles, entities), write a pool. Freed objects are linked
through their own first bytes:

```bokki run
import heap "heap.bokki";

struct Particle {
    Particle* nextFree;      // used only while the particle is free
    f32 x;
    f32 y;
    f32 life;
}

Particle* freeList = null;
u32 liveCount = 0;

Particle* allocateParticle() {
    Particle* particle = freeList;
    if (particle != null) {
        freeList = particle.nextFree;            // reuse a freed one
    } else {
        particle = cast(Particle*, heap.allocate(size(Particle), 4));
        if (particle == null) {
            return null;
        }
    }
    memory.fill(particle, 0, size(Particle));
    liveCount += 1;
    return particle;
}

void freeParticle(Particle* particle) {
    particle.nextFree = freeList;
    freeList = particle;
    liveCount -= 1;
}

export u32 exercise() {
    Particle* first = allocateParticle();
    Particle* second = allocateParticle();
    freeParticle(first);
    Particle* third = allocateParticle();        // gets the memory of first
    u32 reused = cast(u32, third == first);
    freeParticle(second);
    freeParticle(third);
    return reused * 100 + liveCount;
}
```

```js check
assert.strictEqual(exports.exercise(), 100);
```

**Growable array (`realloc` pattern, `std::vector`).** Keep pointer, count and capacity; on
overflow allocate double and copy. With the bump allocator the old block is not reclaimed, so
reserve the expected capacity up front where it is known.

```bokki run
import heap "heap.bokki";

struct IntegerList {
    i32* items;
    u32 count;
    u32 capacity;
}

i32 push(IntegerList* list, i32 value) {
    if (list.count == list.capacity) {
        u32 capacity = list.capacity * 2;
        if (capacity == 0) {
            capacity = 8;
        }
        i32* items = cast(i32*, heap.allocate(capacity * size(i32), 4));
        if (items == null) {
            return false;
        }
        memory.copy(items, list.items, list.count * size(i32));
        list.items = items;
        list.capacity = capacity;
    }
    list.items[list.count] = value;
    list.count += 1;
    return true;
}

IntegerList squares;

export i32 build(i32 count) {
    heap.reset();
    squares.items = null;
    squares.count = 0;
    squares.capacity = 0;
    i32 index = 0;
    while (index < count) {
        if (!push(&squares, index * index)) {
            return -1;
        }
        index += 1;
    }
    return squares.items[count - 1] + cast(i32, squares.capacity);
}
```

```js check
assert.strictEqual(exports.build(100), 99 * 99 + 128);
```

The host can also allocate: export a function that calls `heap.allocate` and let JavaScript write
its input there ([javascript-host.md](javascript-host.md)). Memory grows in pages of 64 KiB and
never shrinks; a typed-array view made in JavaScript is detached when the memory grows.

### `memcpy`, `memset`, `memcmp`

| C | bokki script |
|---|---|
| `memcpy(to, from, n)`, `memmove(to, from, n)` | `memory.copy(to, from, n);` — any pointer types, `n` a `u32` byte count, overlap is safe |
| `memset(to, value, n)` | `memory.fill(to, value, n);` — `value` a `u32`, its low 8 bits are used |
| `memset(a, 0, sizeof a)` | `memory.fill(a, 0, size(T[N]));` |
| `memcmp(a, b, n)` | `bytes.compare(a, b, n)` (−1, 0, 1) or `bytes.equal(a, b, n)` from the module `bytes`; `text.compare` for slices; or the loop below |
| `memchr(p, value, n)` | `bytes.find(p, value, n)` or `text.findByte(slice(p, n), value)` — a position or −1, not a pointer |
| `strlen`, `strcpy` … | [Strings](#strings) |

The standard modules `bytes`, `sort` and `random` cover the usual `string.h` and `stdlib.h`
helpers:

```bokki run
import bytes "bytes.bokki";
import sort "sort.bokki";
import random "random.bokki";

i32[6] values = {5, -3, 9, 0, -3, 7};
i32[6] expected = {-3, -3, 0, 5, 7, 9};

export i32 sortAndCompare() {
    sort.sortI32(values, 6);                                              // qsort
    return bytes.compare(cast(u8*, values), cast(u8*, expected), size(i32[6]));   // memcmp
}

export u32 dice() {
    return random.randomBelow(6) + 1;                                     // rand() % 6 + 1
}
```

```js check
assert.strictEqual(exports.sortAndCompare(), 0);
for (let roll = 0; roll < 100; roll++) {
  const value = exports.dice();
  assert.ok(value >= 1 && value <= 6);
}
```

Both built-ins trap when the range leaves the memory. A count multiplies by the element size
explicitly: `memory.copy(to, from, count * size(f32))`.

```bokki
i32 compareBytes(u8* left, u8* right, u32 count) {
    u32 index = 0;
    while (index < count) {
        if (left[index] != right[index]) {
            return cast(i32, left[index]) - cast(i32, right[index]);
        }
        index += 1;
    }
    return 0;
}

f32[8] source = {1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0};
f32[8] target;

export i32 copyAndCompare() {
    memory.copy(target, source, size(f32[8]));
    memory.fill(target + 6, 0, 2 * size(f32));      // the last two elements
    return compareBytes(cast(u8*, target), cast(u8*, source), 6 * size(f32));
}
```

## `printf` and I/O → host imports

A WebAssembly module has no console, files, clock or random source. Everything outside the
memory is a function the host provides. Declare it in a host import block; the string after the
name is the WebAssembly import module, the function name is the import field.

| C | bokki script |
|---|---|
| `printf`, `puts`, `fputs(stderr)` | an imported `void print(u8[] message)`; format numbers with the `text` module first |
| `printf("%d\n", n)` while debugging | an imported `void logNumber(f64 value)` |
| `fopen`, `fread`, `fwrite` | the host reads the file and passes the bytes as a slice |
| `time`, `clock` | an imported `f64 now()` |
| `rand`, `srand` | the module `random` (`random.randomU32()`, `random.randomBelow(n)`, `random.seedShared(seed)`), or a generator of your own (below) |
| `exit`, `abort` | `unreachable();` traps; the host catches `WebAssembly.RuntimeError` and then writes the saved `exports.stack_pointer.value` back or discards the instance (a trap does not give stack frames back; [javascript-host.md](javascript-host.md#8-traps)) |
| `getenv`, `argv` | parameters of exported functions |
| `main` | exported functions that the host calls; there is no start function |

Only functions can be imported. Their parameters and results follow the rules of exports:
numbers, pointers (numbers), slices (two numbers), value structures (one number per field); no
vectors.

```bokki run
import environment "env" {
    void print(u8[] message);
    f64 now();
}

import text "text.bokki";

u32 randomState = 2463534242;

// xorshift32, a replacement for rand()
u32 nextRandom() {
    randomState ^= randomState << 13;
    randomState ^= randomState >> 17;
    randomState ^= randomState << 5;
    return randomState;
}

u8[64] line;

// printf("%s: %d\n", label, value);
void printLabelled(u8[] label, i64 value) {
    u8* cursor = line;
    memory.copy(cursor, label.address, label.length);
    cursor += label.length;
    u8[] separator = ": ";
    memory.copy(cursor, separator.address, separator.length);
    cursor += separator.length;
    u8[] digits = text.formatInteger(value, slice(cursor, 20));
    cursor += digits.length;
    environment.print(slice(line, cast(u32, cursor) - cast(u32, cast(u8*, line))));
}

export void report() {
    printLabelled("random", cast(i64, nextRandom() % 100));
    printLabelled("elapsed", cast(i64, environment.now()));
}
```

```js imports
{
  env: {
    print: (address, length) => {
      const bytes = new Uint8Array(instance.exports.memory.buffer, address, length);
      (globalThis.printed ??= []).push(new TextDecoder().decode(bytes));
    },
    now: () => 1234.9,
  },
}
```

```js check
exports.report();
assert.strictEqual(globalThis.printed.length, 2);
assert.match(globalThis.printed[0], /^random: \d{1,2}$/);
assert.strictEqual(globalThis.printed[1], 'elapsed: 1234');
```

## `math.h`

Three places hold the functions of `math.h`:

- **built-in instructions**, written `f32.name(…)` or `f64.name(…)` — one WebAssembly
  instruction each, no import;
- the standard modules **`math`** (`f32`) and **`math64`** (`f64`), written in bokki script —
  `import math "math.bokki";` then `math.sin(x)`;
- the few that remain: write them from the two above (right column).

In the table `T` is `f32` or `f64`, `M` is `math` for `f32` and `math64` for `f64`. The `f`
suffix of the C `float` functions (`sqrtf`, `sinf`) disappears: the type prefix or the module
chooses the width.

| C | bokki script | Note |
|---|---|---|
| `sqrt` | `T.sqrt(x)` | built-in |
| `fabs` | `T.abs(x)` | built-in |
| `floor`, `ceil`, `trunc` | `T.floor(x)`, `T.ceil(x)`, `T.trunc(x)` | built-in |
| `rint`, `nearbyint`, `roundeven` | `T.nearest(x)` | built-in; ties go to the even neighbour |
| `round` | `roundHalfAway` below | `round` rounds ties away from zero; `T.nearest` does not |
| `fmin`, `fmax` | `T.min(a, b)`, `T.max(a, b)` | built-in; give NaN if either argument is NaN (C gives the other argument) |
| `copysign` | `T.copysign(x, y)` | built-in |
| `-x` | `-x` or `T.neg(x)` | |
| `sin cos tan asin acos atan` | `M.sin(x)` … | module |
| `atan2(y, x)` | `M.atan2(y, x)` | module |
| `exp`, `log` | `M.exp(x)`, `M.log(x)` | module; `log` is the natural logarithm |
| `pow(x, y)` | `M.pow(x, y)`; `x * x` for squares | module |
| `fmod(x, y)` | `M.fmod(x, y)` | module; exact, the sign of `x`. There is no `%` for reals |
| `remainder(x, y)` | `M.remainder(x, y)` | module; rounds the quotient to nearest, ties to even |
| `log2 log10 log1p` | `M.log2(x)`, `M.log10(x)`, `M.log1p(x)` | module |
| `exp2 expm1` | `M.exp2(x)`, `M.expm1(x)` | module |
| `cbrt(x)` | `M.cbrt(x)` | module |
| `hypot(x, y)` | `M.hypot(x, y)` | module; does not overflow early as `T.sqrt(x * x + y * y)` does |
| `sinh cosh tanh asinh acosh atanh` | `M.sinh(x)` … | module |
| `pow(x, n)` with an integer `n` | `M.powi(x, n)` | module; `n` is an `i32` |
| `fma(a, b, c)` | `a * b + c` | not fused: rounded twice |
| `isnan(x)` | `x != x` | |
| `isinf(x)` | `T.abs(x) == INFINITY` with `const f64 INFINITY = 1.0 / 0.0;` | |
| `signbit(x)` | `(u32.reinterpret(x) >> 31) != 0` for `f32`; shift by 63 with `u64` for `f64` | |
| `NAN`, `INFINITY`, `HUGE_VAL` | `const f64 INFINITY = 1.0 / 0.0;`, NaN as `0.0 / 0.0` in a constant | |
| `M_PI` and the other constants | `const f64 PI = 3.141592653589793;` | none are predefined |
| `abs`, `labs`, `llabs` (integers) | `i32.abs(x)`, `i64.abs(x)` | no branch; `abs` of the smallest value is that value, where C leaves it undefined |
| `lround`, `(int)x` | `cast(i32, roundHalfAway(x))`, `cast(i32, x)` | `cast` truncates toward zero and saturates |
| `frexp`, `ldexp`, `modf` | `T.reinterpret` and bit operations; `M.powi(2.0, n)` for a scale; `x - T.trunc(x)` | |
| `rand` | the module `random`, or [a generator](#printf-and-io--host-imports) | |

Check the [standard library](standard-library.md) before writing one of the functions in the
right column: modules are added over time.

The module functions are computed inside the module, without the host, and give the same bits on
every engine. They do not always give the same last bit as a C library or as JavaScript `Math`.

```bokki run
import math "math.bokki";
import math64 "math64.bokki";

const f64 INFINITY = 1.0 / 0.0;

f64 roundHalfAway(f64 x) {
    f64 whole = f64.trunc(x);
    if (f64.abs(x - whole) >= 0.5) {
        whole += f64.copysign(1.0, x);
    }
    return whole;
}

export f64 rounded(f64 x) {
    return roundHalfAway(x);
}

export f64 nearestEven(f64 x) {
    return f64.nearest(x);
}

export f64 modulo(f64 x, f64 y) {
    return math64.fmod(x, y);
}

export f64 log10(f64 x) {
    return math64.log10(x);
}

export f32 hypotenuse(f32 x, f32 y) {
    return math.hypot(x, y);
}

export f64 cubeRoot(f64 x) {
    return math64.cbrt(x);
}

export f64 hyperbolicTangent(f64 x) {
    return math64.tanh(x);
}

export f32 eighth(f32 x) {
    return math.powi(x, 8);
}

export f64 binaryLogarithm(f64 x) {
    return math64.log2(x) + math64.exp2(3.0);
}

export f32 sine(f32 x) {
    return math.sin(x);
}

export i32 classify(f64 x) {
    if (x != x) {
        return 2;                             // NaN
    }
    return f64.abs(x) == INFINITY;            // 1 for an infinity
}
```

```js check
assert.strictEqual(exports.rounded(2.5), 3);
assert.strictEqual(exports.rounded(-2.5), -3);
assert.strictEqual(exports.rounded(0.49999999999999994), 0);
assert.strictEqual(exports.nearestEven(2.5), 2);
assert.strictEqual(exports.modulo(7.5, 2), 1.5);
assert.strictEqual(exports.modulo(-7.5, 2), -1.5);
assert.ok(Math.abs(exports.log10(1000) - 3) < 1e-15);
assert.strictEqual(exports.hypotenuse(3, 4), 5);
assert.strictEqual(exports.cubeRoot(-27), -3);
assert.ok(Math.abs(exports.hyperbolicTangent(0.5) - Math.tanh(0.5)) < 1e-15);
assert.strictEqual(exports.eighth(2), 256);
assert.strictEqual(exports.binaryLogarithm(1024), 18);
assert.ok(Math.abs(exports.sine(0.5) - Math.fround(Math.sin(0.5))) < 1e-7);
assert.strictEqual(exports.classify(NaN), 2);
assert.strictEqual(exports.classify(-Infinity), 1);
assert.strictEqual(exports.classify(1), 0);
```

```bokki error=B0218
export f32 sine(f32 x) {
    return f32.sin(x);
}
```

```text diagnostic
error[B0218]: there is no built-in function 'f32.sin'
```

Integer helpers that C has as operators or library calls and bokki script has as built-ins:
`T.clz`, `T.ctz`, `T.popcnt`, `T.rotl`, `T.rotr` for `i32 u32 i64 u64` (the GCC
`__builtin_clz`, `__builtin_ctz`, `__builtin_popcount`; note `T.clz(0)` is the bit width, not
undefined).

## Other C features

| C | bokki script |
|---|---|
| variadic function (`...`, `va_list`) | one function per argument list (`log1`, `log2`), or pass a slice / pointer and count; host imports are fixed too |
| default promotion of `float` to `double` in variadic calls | does not apply; cast explicitly |
| recursion | allowed; mutual recursion needs no prototype |
| deep recursion | the WebAssembly engine limits the call depth; frames with local arrays or address-taken locals also use the linear-memory stack (`--stack-size`, default 65536) and overflow traps |
| `float` versus `double` evaluation | each operation is done in the type of its operands; no excess precision |
| `x = 0.1f * y` with `double` literal `0.1 * y` | a literal takes the other operand's type: `0.1 * y` is an `f32` product for `f32 y`; cast `y` to `f64` to keep a C `double` computation |
| `volatile`, `restrict`, `const` on parameters, pointers, locals | delete |
| `const` global table | a plain global (writable) or `const` scalars |
| `_Static_assert` | none |
| `setjmp`/`longjmp`, signals | none; return status codes |
| threads, atomics, `_Thread_local` | none; a module runs on one thread |
| `inline` assembly, attributes, `__builtin_expect` | delete |
| `offsetof`, `alignof` | none; compute from `size` or keep constants |
| integer `abs`, `min`, `max` | `i32.abs(x)`, `i64.abs(x)`; `i32.min(a, b)`, `i32.max(a, b)`, also for `u32 i64 u64` |
| `swap` | a small function per type |
| nested functions, statement expressions (GCC) | ordinary functions |
| comments `/* … */` | `//` on each line |
| identifiers | may not be a keyword (`if else while break continue return struct const import export`) or a reserved name (type names, `true false null size cast slice unreachable memory`); rename C variables called `size`, `slice`, `memory`, `export`, `import` |

Name conflicts that appear only after porting:

```bokki error=B0402
export u32 total(u32* values, u32 size) {
    return values[size - 1];
}
```

```text diagnostic
error[B0402]: 'size' is a reserved name and cannot be the name of a parameter
```

## C++

Port C++ as "C with structures": data in `struct`, behaviour in functions.

| C++ | bokki script |
|---|---|
| `class` / `struct` with members | `struct` with the data members; everything is public |
| method `T::f(args)` | function `tF(T* self, args)`; small value types take `T self` by value |
| `this->x`, implicit member access | `self.x` — always explicit |
| constructor | a function returning the value (`T.make(…)` or `makeT(…)`), or `initializeT(T* self, …)` for structures with arrays |
| destructor, RAII | an explicit `releaseT(self)` call at every exit path; with an arena, nothing |
| `new T`, `delete p` | [`allocator.allocate` / `allocator.release`](#malloc-and-free), or a pool |
| reference `T&`, `const T&` | pointer `T*`; value structure by value |
| `namespace n { … }` | a module: `import n "n.bokki";`, `n.name` |
| function overloading | distinct names: `lengthOfVec2`, `lengthOfVec3` |
| default arguments | a second function that passes the default |
| operator overloading | named functions (`add(a, b)`); the lane types (`f32x4` …) do have operators |
| template | write the code once per type that is used |
| `constexpr`, `static const` | `const` |
| `enum class` | `const i32` values |
| `bool`, `nullptr`, `auto` | `i32`, `null`, the written type |
| inheritance | the base structure as the first field, `cast(Base*, derived)` |
| virtual function | a function value in a table structure the object points to (below); for a small closed set, a kind field and an `if` chain |
| `dynamic_cast`, RTTI | compare the table pointer (or test a kind field), then `cast` |
| exception (`throw`, `try`) | a status result (often in a value structure together with the value); `unreachable()` for errors that must stop everything |
| lambda, `std::function` | a named function passed as a [function value](#function-pointers); captured state in a structure passed by pointer next to it |
| `std::vector<T>` | pointer, count, capacity ([growable array](#malloc-and-free)); a slice `T[]` for a view |
| `std::array<T, N>` | `T[N]` |
| `std::string`, `std::string_view` | `u8[]` into a buffer you manage |
| `std::map`, `std::unordered_map`, `std::set` | write the container for the key type that is used (sorted array with binary search, open-addressing hash table) |
| `std::sort`, `<algorithm>` | `sort.sortI32(values, count)` and the other functions of the module `sort` for arrays of numbers; a sort of your own with a [comparator](#qsort-with-a-comparator) for anything else ([quicksort](#port-2--in-place-quicksort)) |
| `std::unique_ptr`, `std::shared_ptr` | plain pointers with explicit ownership, pools, arenas |
| iostream | [host imports](#printf-and-io--host-imports) |
| `std::thread`, coroutines | none |

A class hierarchy with a virtual function:

```cpp
struct Shape { virtual float area() const = 0; virtual ~Shape() {} };
struct Circle : Shape { float radius; float area() const override { return 3.14159265f * radius * radius; } };
struct Box : Shape { float width, height; float area() const override { return width * height; } };
float totalArea(const std::vector<Shape*>& shapes) {
    float total = 0;
    for (const Shape* shape : shapes) total += shape->area();
    return total;
}
```

```bokki run
const f32 PI = 3.14159265;

function f32 AreaMethod(Shape* self);

struct ShapeMethods {       // the vtable: one global instance for each class
    AreaMethod area;
}

struct Shape {              // the base class
    ShapeMethods* methods;  // the vtable pointer
}

struct Circle {
    Shape base;             // first field: a Circle* is also a Shape*
    f32 radius;
}

struct Box {
    Shape base;
    f32 width;
    f32 height;
}

f32 circleArea(Shape* self) {
    Circle* circle = cast(Circle*, self);
    return PI * circle.radius * circle.radius;
}

f32 boxArea(Shape* self) {
    Box* box = cast(Box*, self);
    return box.width * box.height;
}

ShapeMethods circleMethods;
ShapeMethods boxMethods;

f32 totalArea(Shape** shapes, u32 count) {
    f32 total = 0.0;
    u32 index = 0;
    while (index < count) {
        Shape* shape = shapes[index];
        total += shape.methods.area(shape);    // the virtual call shape->area()
        index += 1;
    }
    return total;
}

Circle circle;
Box box;
Shape*[2] scene;

export f32 run() {
    circleMethods.area = circleArea;       // structures have no initial values: fill the vtables once
    boxMethods.area = boxArea;
    circle.base.methods = &circleMethods;  // the constructors
    circle.radius = 1.0;
    box.base.methods = &boxMethods;
    box.width = 2.0;
    box.height = 3.0;
    scene[0] = cast(Shape*, &circle);
    scene[1] = cast(Shape*, &box);
    return totalArea(scene, 2);
}
```

```js check
assert.strictEqual(exports.run(), Math.fround(Math.fround(3.14159265) + 6));
```

A class with several virtual functions has one field for each in its table structure. A call
through a function value is never inlined. When the set of classes is closed and small, a
`kind` field and an `if` chain of direct calls (`if (self.kind == SHAPE_CIRCLE) { return
circleArea(…); }`) is the faster form, and one structure with a kind and the union of the
fields, stored by value in one array, is simpler than pointers to separate objects.

A template instantiated for two types becomes two functions:

```bokki
// template <typename T> T clamp(T value, T low, T high)
i32 clampI32(i32 value, i32 low, i32 high) {
    return i32.max(low, i32.min(value, high));
}

f32 clampF32(f32 value, f32 low, f32 high) {
    return f32.min(f32.max(value, low), high);
}

export f32 demo(i32 index, f32 weight) {
    return cast(f32, clampI32(index, 0, 9)) * clampF32(weight, 0.0, 1.0);
}
```

An exception becomes a status that travels with the result:

```bokki
struct Parsed {
    i32 isValid;
    u32 value;
}

// unsigned parseDigit(char c) { if (c < '0' || c > '9') throw std::invalid_argument("digit"); return c - '0'; }
Parsed parseDigit(u32 character) {
    if (character < '0' || character > '9') {
        return Parsed.make(false, 0);
    }
    return Parsed.make(true, character - '0');
}

export i32 digitOrMinusOne(u32 character) {
    Parsed parsed = parseDigit(character);
    if (!parsed.isValid) {
        return -1;
    }
    return cast(i32, parsed.value);
}
```

## SIMD intrinsics

WebAssembly has 128 bit vectors. bokki script has ten *lane types* that carry the element type
and the sign, so the arithmetic intrinsics become **operators** and the rest become built-in
functions `T.name(…)`. The complete list is in [language.md](language.md).

| SSE / AVX-128 type | NEON type | bokki script |
|---|---|---|
| `__m128` | `float32x4_t` | `f32x4` |
| `__m128d` | `float64x2_t` | `f64x2` |
| `__m128i` (by use) | `int8x16_t` `uint8x16_t` `int16x8_t` `uint16x8_t` `int32x4_t` `uint32x4_t` `int64x2_t` `uint64x2_t` | `i8x16` `u8x16` `i16x8` `u16x8` `i32x4` `u32x4` `i64x2` `u64x2` |
| untyped bits | — | `v128` |

`__m128i` has no element type; choose the lane type from the intrinsic that is applied
(`_mm_add_epi16` → `i16x8`) and convert between views with `T.reinterpret(v)` or `cast(T, v)`
(both free). 256 and 512 bit vectors (`__m256`, AVX) have no counterpart: process two or four
128 bit halves.

| SSE | NEON | bokki script |
|---|---|---|
| `_mm_loadu_ps(p)`, `_mm_load_ps(p)` | `vld1q_f32(p)` | `f32x4.load(p)` — no alignment needed |
| `_mm_storeu_ps(p, v)` | `vst1q_f32(p, v)` | `f32x4.store(p, v)` |
| `_mm_set1_ps(x)` | `vdupq_n_f32(x)` | `f32x4.splat(x)` |
| `_mm_setr_ps(a, b, c, d)` | — | `f32x4.make(a, b, c, d)` (lane 0 first; `_mm_set_ps` lists lane 3 first) |
| `_mm_setzero_ps()` | `vdupq_n_f32(0)` | `f32x4.splat(0.0)`, or a declaration without a value |
| `_mm_add_ps`, `_mm_sub_ps`, `_mm_mul_ps`, `_mm_div_ps` | `vaddq_f32`, `vsubq_f32`, `vmulq_f32`, `vdivq_f32` | `a + b`, `a - b`, `a * b`, `a / b` |
| `_mm_add_epi32`, `_mm_mullo_epi32` | `vaddq_s32`, `vmulq_s32` | `a + b`, `a * b` on `i32x4` |
| `_mm_and_si128`, `_mm_or_si128`, `_mm_xor_si128` | `vandq_*`, `vorrq_*`, `veorq_*` | `a & b`, `a \| b`, `a ^ b` (integer lanes) |
| `_mm_andnot_si128(a, b)` (= `~a & b`) | `vbicq_*(b, a)` | `v128.andnot(b, a)` (= `b & ~a`) |
| `_mm_slli_epi32(v, n)`, `_mm_srai_epi32`, `_mm_srli_epi32` | `vshlq_n_*`, `vshrq_n_*` | `v << n`, `v >> n` with a `u32` count; the sign of the lane type chooses the shift |
| `_mm_sqrt_ps`, `_mm_min_ps`, `_mm_max_ps` | `vsqrtq_f32`, `vminq_f32`, `vmaxq_f32` | `f32x4.sqrt(v)`, `f32x4.pmin(b, a)`/`f32x4.min(a, b)`, `f32x4.pmax`/`f32x4.max` |
| `_mm_cmplt_ps(a, b)`, `_mm_cmpeq_epi8` | `vcltq_f32`, `vceqq_u8` | `a < b`, `a == b` — the result is the signed integer lane type of the same shape (`i32x4`, `i8x16`), all bits set where true |
| `_mm_blendv_ps(b, a, mask)` | `vbslq_f32(mask, a, b)` | `f32x4.select(a, b, mask)` with the mask of a comparison, or `v128.bitselect(a, b, mask)` with any vector — bits of `a` where the mask is 1 |
| `_mm_movemask_epi8(v)`, `_mm_movemask_ps` | — | `i8x16.bitmask(v)`, `i32x4.bitmask(v)` (a `u32`) |
| `_mm_testz_si128` style tests | `vmaxvq_u32(v) != 0` | `v128.any_true(v)`, `T.all_true(v)` (an `i32`) |
| `_mm_cvtepi32_ps(v)`, `_mm_cvttps_epi32(v)` | `vcvtq_f32_s32`, `vcvtq_s32_f32` | `cast(f32x4, v)`, `cast(i32x4, v)` (saturating, NaN gives 0) |
| `_mm_castps_si128(v)` | `vreinterpretq_s32_f32(v)` | `i32x4.reinterpret(v)` |
| `_mm_cvtss_f32(v)`, `_mm_extract_epi16(v, 2)` | `vgetq_lane_f32(v, 0)` | `v[0]`, `v[2]` — a constant lane number; `T.lane(v, index)` for a computed one (C: storing to an array and indexing it) |
| `_mm_insert_epi16(v, x, 2)` | `vsetq_lane_s16(x, v, 2)` | `v[2] = x;` |
| `_mm_shuffle_ps(a, b, imm)` | `vextq_*`, `vzipq_*` … | `f32x4.shuffle(a, b, i0, i1, i2, i3)` — lanes 0–3 are `a`, 4–7 are `b` |
| `_mm_shuffle_epi8(v, indices)` | `vqtbl1q_u8` | `u8x16.swizzle(v, indices)` (an index ≥ 16 gives 0) |
| `_mm_adds_epu8`, `_mm_subs_epi16` | `vqaddq_u8`, `vqsubq_s16` | `u8x16.add_sat(a, b)`, `i16x8.sub_sat(a, b)` |
| `_mm_avg_epu8` | `vrhaddq_u8` | `u8x16.avgr(a, b)` |
| `_mm_madd_epi16(a, b)` | — | `i32x4.dot(a, b)` |
| `_mm_packs_epi32`, `_mm_packus_epi16` | `vqmovn_*` | `i16x8.narrow(a, b)`, `u8x16.narrow(a, b)` |
| `_mm_cvtepu8_epi16` | `vmovl_u8` | `u16x8.extend_low(v)` |
| `_mm_fmadd_ps(a, b, c)` | `vfmaq_f32(c, a, b)` | `a * b + c`; with `--feature relaxed-simd`: `f32x4.relaxed_madd(a, b, c)` |
| `_mm_rsqrt_ps`, `_mm_rcp_ps` | `vrsqrteq_f32`, `vrecpeq_f32` | none; `f32x4.splat(1.0) / f32x4.sqrt(v)` |
| `_mm_hadd_ps`, horizontal sums | `vaddvq_f32` | `f32x4.reduce_add(v)`, which adds `(v[0] + v[1]) + (v[2] + v[3])`; write `v[0] + v[1] + v[2] + v[3]` when the C code adds in that order and the last bit matters |
| horizontal minimum / maximum | `vminvq_*`, `vmaxvq_*` | `T.reduce_min(v)`, `T.reduce_max(v)` |
| `__builtin_ctz(_mm_movemask_ps(mask))`: first lane that holds | — | `u32.ctz(i32x4.bitmask(mask))` (32 when none) |
| `_mm_prefetch`, `_mm_stream_*`, `_mm_sfence` | — | delete |

Differences to keep in mind:

- A scalar and a vector do not mix: `v * 2.0` is an error, write `v * f32x4.splat(2.0)`.
- A comparison of vectors is a vector. It cannot be a condition; reduce it with
  `v128.any_true(…)`, `T.all_true(…)` or `T.bitmask(…)`.
- `f32x4.min`/`max` follow IEEE (NaN wins, `-0 < +0`); `_mm_min_ps(a, b)` is `a < b ? a : b`,
  which is `f32x4.pmin(b, a)`.
- Vectors cannot be parameters or results of **exported** or host functions (B0229). Pass a
  pointer and load. Inside the module they are ordinary values.
- A vector global starts as zero and cannot have an initializer; build constants in the function
  with `T.splat` or `T.make` (constant arguments become one `v128.const`).
- No instruction is detected at run time: a module that uses a vector type needs an engine with
  WebAssembly SIMD ([javascript-host.md](javascript-host.md)).

```c
// y[i] += a * x[i]
void saxpy(float *y, const float *x, float a, size_t n) {
    __m128 scale = _mm_set1_ps(a);
    size_t i = 0;
    for (; i + 4 <= n; i += 4)
        _mm_storeu_ps(y + i, _mm_add_ps(_mm_loadu_ps(y + i), _mm_mul_ps(scale, _mm_loadu_ps(x + i))));
    for (; i < n; i++) y[i] += a * x[i];
}

// index of the first zero byte in a 16 byte block, 16 if none
int firstZero(const unsigned char *block) {
    int mask = _mm_movemask_epi8(_mm_cmpeq_epi8(_mm_loadu_si128((const __m128i *)block), _mm_setzero_si128()));
    return mask ? __builtin_ctz(mask) : 16;
}
```

```bokki run
export void saxpy(f32* y, f32* x, f32 a, u32 n) {
    f32x4 scale = f32x4.splat(a);
    u32 i = 0;
    while (i + 4 <= n) {
        f32x4.store(y + i, f32x4.load(y + i) + scale * f32x4.load(x + i));
        i += 4;
    }
    while (i < n) {
        y[i] += a * x[i];
        i += 1;
    }
}

export u32 firstZero(u8* block) {
    u32 mask = i8x16.bitmask(u8x16.load(block) == u8x16.splat(0));
    if (mask != 0) {
        return u32.ctz(mask);
    }
    return 16;
}

u8[128] scratch;

export u8* buffer() {
    return scratch;
}
```

```js check
const base = exports.buffer() >>> 0;
const y = new Float32Array(exports.memory.buffer, base, 6);
const x = new Float32Array(exports.memory.buffer, base + 24, 6);
y.set([1, 2, 3, 4, 5, 6]);
x.set([10, 20, 30, 40, 50, 60]);
exports.saxpy(y.byteOffset, x.byteOffset, 0.5, 6);
assert.deepStrictEqual([...y], [6, 12, 18, 24, 30, 36]);

const block = new Uint8Array(exports.memory.buffer, base + 64, 16);
block.fill(7);
assert.strictEqual(exports.firstZero(block.byteOffset), 16);
block[11] = 0;
assert.strictEqual(exports.firstZero(block.byteOffset), 11);
```

## Worked ports

Each port shows the C original, the bokki script result and a Node.js check that the test suite
runs.

### Port 1 — CRC-32

```c
#include <stddef.h>
#include <stdint.h>

static uint32_t table[256];
static int tableIsBuilt = 0;

static void buildTable(void) {
    for (uint32_t n = 0; n < 256; n++) {
        uint32_t c = n;
        for (int k = 0; k < 8; k++)
            c = (c & 1) ? 0xEDB88320u ^ (c >> 1) : c >> 1;
        table[n] = c;
    }
    tableIsBuilt = 1;
}

uint32_t crc32(const unsigned char *data, size_t length) {
    if (!tableIsBuilt) buildTable();
    uint32_t c = 0xFFFFFFFFu;
    for (size_t i = 0; i < length; i++)
        c = table[(c ^ data[i]) & 0xFF] ^ (c >> 8);
    return c ^ 0xFFFFFFFFu;
}
```

What changed: `static` dropped; two `for` loops became `while`; the ternary became `if`/`else`;
the literal suffixes went away; `(c & 1)` as a condition became `(c & 1) != 0`; `!tableIsBuilt`
is allowed because the variable is an `i32`; `data[i]` is a `u32` already, so `c ^ data[i]` needs
no cast. `input` and `inputBuffer` are added so that the host has a place to write the bytes.

```bokki run
u32[256] table;
i32 tableIsBuilt = 0;

void buildTable() {
    u32 n = 0;
    while (n < 256) {
        u32 c = n;
        i32 k = 0;
        while (k < 8) {
            if ((c & 1) != 0) {
                c = 0xEDB88320 ^ (c >> 1);
            } else {
                c = c >> 1;
            }
            k += 1;
        }
        table[n] = c;
        n += 1;
    }
    tableIsBuilt = 1;
}

export u32 crc32(u8* data, u32 length) {
    if (!tableIsBuilt) {
        buildTable();
    }
    u32 c = 0xFFFFFFFF;
    u32 i = 0;
    while (i < length) {
        c = table[(c ^ data[i]) & 0xFF] ^ (c >> 8);
        i += 1;
    }
    return c ^ 0xFFFFFFFF;
}

u8[64] input;

export u8* inputBuffer() {
    return input;
}
```

```js check
const address = exports.inputBuffer() >>> 0;
const crc = (string) => {
  const input = new TextEncoder().encode(string);
  new Uint8Array(exports.memory.buffer).set(input, address);
  return exports.crc32(address, input.length) >>> 0;       // a u32 result arrives signed
};
assert.strictEqual(crc('123456789'), 0xCBF43926);
assert.strictEqual(crc(''), 0);
assert.strictEqual(crc('The quick brown fox jumps over the lazy dog'), 0x414FA339);
```

The same function over a slice, as a bokki-style interface would have it (FNV-1a shown for
brevity; `2166136261` and `16777619` are the 32 bit FNV offset and prime):

```bokki run
export u32 fnv1a(u8[] data) {
    u32 hash = 2166136261;
    u32 index = 0;
    while (index < data.length) {
        hash = (hash ^ data[index]) * 16777619;
        index += 1;
    }
    return hash;
}

u8[64] input;

export u8* inputBuffer() {
    return input;
}
```

```js check
const address = exports.inputBuffer() >>> 0;
const hash = (string) => {
  const input = new TextEncoder().encode(string);
  new Uint8Array(exports.memory.buffer).set(input, address);
  return exports.fnv1a(address, input.length) >>> 0;       // the slice is two arguments
};
assert.strictEqual(hash(''), 0x811C9DC5);
assert.strictEqual(hash('a'), 0xE40C292C);
assert.strictEqual(hash('foobar'), 0xBF9CF968);
```

### Port 2 — in-place quicksort

```c
static void swap(int *a, int *b) { int t = *a; *a = *b; *b = t; }

static int partition(int *values, int low, int high) {
    int pivot = values[low + (high - low) / 2];
    int i = low - 1, j = high + 1;
    for (;;) {
        do { i++; } while (values[i] < pivot);
        do { j--; } while (values[j] > pivot);
        if (i >= j) return j;
        swap(&values[i], &values[j]);
    }
}

static void quicksort(int *values, int low, int high) {
    if (low < high) {
        int p = partition(values, low, high);
        quicksort(values, low, p);
        quicksort(values, p + 1, high);
    }
}

void sort(int *values, int count) { quicksort(values, 0, count - 1); }
```

What changed: `int i = low - 1, j = high + 1;` became two declarations; `for (;;)` became
`while (true)`; each `do { i++; } while (cond);` became `i += 1; while (cond) { i += 1; }`, which
is the same when the body is a single step; recursion is unchanged. The function ends with a
loop that never falls through, so no `return` is needed after it.

```bokki run
import heap "heap.bokki";

void swap(i32* a, i32* b) {
    i32 saved = *a;
    *a = *b;
    *b = saved;
}

i32 partition(i32* values, i32 low, i32 high) {
    i32 pivot = values[low + (high - low) / 2];
    i32 i = low - 1;
    i32 j = high + 1;
    while (true) {
        i += 1;
        while (values[i] < pivot) {
            i += 1;
        }
        j -= 1;
        while (values[j] > pivot) {
            j -= 1;
        }
        if (i >= j) {
            return j;
        }
        swap(&values[i], &values[j]);
    }
}

void quicksort(i32* values, i32 low, i32 high) {
    if (low < high) {
        i32 p = partition(values, low, high);
        quicksort(values, low, p);
        quicksort(values, p + 1, high);
    }
}

export void sort(i32* values, i32 count) {
    quicksort(values, 0, count - 1);
}

// For the host: room for count values.
export i32* allocate(u32 count) {
    return cast(i32*, heap.allocate(count * size(i32), 4));
}
```

```js check
const count = 50000;
const address = exports.allocate(count) >>> 0;             // may grow the memory: make views afterwards
const view = new Int32Array(exports.memory.buffer, address, count);
let state = 12345;
for (let index = 0; index < count; index++) {
  state = (Math.imul(state, 1103515245) + 12345) | 0;
  view[index] = state >> 8;
}
const expected = [...view].sort((a, b) => a - b);
exports.sort(address, count);
assert.deepStrictEqual([...view], expected);

view.set([5, 5, -1, 5, 0], 0);                             // duplicates, short input
exports.sort(address, 5);
assert.deepStrictEqual([...view.subarray(0, 5)], [-1, 0, 5, 5, 5]);
exports.sort(address, 0);                                  // an empty range does nothing
```

### Port 3 — particle update

```c
typedef struct { float x, y; } Vec2;
typedef struct { Vec2 position; Vec2 velocity; float life; } Particle;

#define GRAVITY (-9.8f)
#define RESTITUTION 0.5f

static Vec2 add(Vec2 a, Vec2 b) { return (Vec2){a.x + b.x, a.y + b.y}; }
static Vec2 scale(Vec2 v, float s) { return (Vec2){v.x * s, v.y * s}; }

/* Advances every particle and returns how many are still alive. */
int update(Particle *particles, int count, float dt) {
    int alive = 0;
    for (int i = 0; i < count; i++) {
        Particle *p = &particles[i];
        if (p->life <= 0.0f) continue;
        p->velocity.y += GRAVITY * dt;
        p->position = add(p->position, scale(p->velocity, dt));
        if (p->position.y < 0.0f) {
            p->position.y = -p->position.y;
            p->velocity.y = -p->velocity.y * RESTITUTION;
        }
        p->life -= dt;
        if (p->life > 0.0f) alive++;
    }
    return alive;
}
```

What changed: the `typedef struct` became two `struct` declarations; the macros became `const`;
`(Vec2){…}` became `Vec2.make(…)`; `->` became `.`; `continue` in the `for` loop needed the step
`i += 1` in front of it; the `f` suffixes went away. The layout of `Particle` is the same as in
C: five `f32`, 20 bytes.

```bokki run
import heap "heap.bokki";

struct Vec2 {
    f32 x;
    f32 y;
}

struct Particle {
    Vec2 position;
    Vec2 velocity;
    f32 life;
}

const f32 GRAVITY = -9.8;
const f32 RESTITUTION = 0.5;

Vec2 add(Vec2 a, Vec2 b) {
    return Vec2.make(a.x + b.x, a.y + b.y);
}

Vec2 scale(Vec2 v, f32 s) {
    return Vec2.make(v.x * s, v.y * s);
}

// Advances every particle and returns how many are still alive.
export i32 update(Particle* particles, i32 count, f32 dt) {
    i32 alive = 0;
    i32 i = 0;
    while (i < count) {
        Particle* p = &particles[i];
        if (p.life <= 0.0) {
            i += 1;
            continue;
        }
        p.velocity.y += GRAVITY * dt;
        p.position = add(p.position, scale(p.velocity, dt));
        if (p.position.y < 0.0) {
            p.position.y = -p.position.y;
            p.velocity.y = -p.velocity.y * RESTITUTION;
        }
        p.life -= dt;
        if (p.life > 0.0) {
            alive += 1;
        }
        i += 1;
    }
    return alive;
}

export u32 particleSize() {
    return size(Particle);
}

export Particle* allocateParticles(u32 count) {
    return cast(Particle*, heap.allocate(count * size(Particle), 4));
}
```

```js check
assert.strictEqual(exports.particleSize(), 20);
const count = 3;
const address = exports.allocateParticles(count) >>> 0;
const fields = new Float32Array(exports.memory.buffer, address, count * 5);
//          x    y    vx   vy   life
fields.set([0,   1,   2,   0,   1.0,
            5,   0.1, -1,  -3,  0.25,
            9,   9,   9,   9,   0]);            // dead: must not move

// The same computation in JavaScript, rounded to f32 after every operation as the module does.
const f = Math.fround;
const reference = Array.from(fields);
const step = (dt) => {
  let alive = 0;
  for (let index = 0; index < count; index++) {
    const p = index * 5;
    if (reference[p + 4] <= 0) continue;
    reference[p + 3] = f(reference[p + 3] + f(f(-9.8) * dt));
    reference[p] = f(reference[p] + f(reference[p + 2] * dt));
    reference[p + 1] = f(reference[p + 1] + f(reference[p + 3] * dt));
    if (reference[p + 1] < 0) {
      reference[p + 1] = -reference[p + 1];
      reference[p + 3] = f(-reference[p + 3] * f(0.5));
    }
    reference[p + 4] = f(reference[p + 4] - dt);
    if (reference[p + 4] > 0) alive++;
  }
  return alive;
};

const dt = f(1 / 60);
for (let frame = 0; frame < 120; frame++) {
  assert.strictEqual(exports.update(address, count, dt), step(dt), 'alive count in frame ' + frame);
}
assert.deepStrictEqual(Array.from(fields), reference);
assert.ok(fields[1] >= 0 && fields[4] <= 0);          // bounced above the floor, and expired
```

## Checklist

Before compiling a port, check each line:

1. No `do`, `goto`, `++`, `--`, `?:`, `->`, `sizeof`, `typedef`,
   `union`, `static`, `extern`, `unsigned`, `/* */`, `#…`. Every `T.select` that replaced a `?:`
   has two values that are safe to evaluate.
2. Every `if`, `else`, `while` body is in `{ }`.
3. One variable per declaration; no local is declared again in the same block or in a block
   inside its scope; no local has the name of a structure or a function type; no variable is
   called `size`, `slice`, `cast`, `memory`. Function pointers are named function types, and
   every function used as a value has exactly the signature of its type.
4. No `i8 u8 i16 u16` variable, parameter or result.
5. The two operands of every operator have one type; every assignment, argument and `return` has
   the exact type; casts inserted by [the rule](#implicit-conversions--the-mechanical-rule).
6. Small unsigned reads that C would treat as signed `int` are cast to `i32`.
7. Conditions are `i32`: `!= 0`, `!= null`, `!= 0.0` added.
8. Literals have no suffix; reals have a digit on both sides of the point; no octal;
   literal-only divisions checked.
9. When translating a `for` into a `while`, put the step before each `continue` in that loop.
10. Every path of a function with a result ends in `return` (or `unreachable();`, or an endless loop).
11. Strings are `u8[]`; no code relies on a terminating zero unless it was written as `\0`.
12. Structures passed by value have no array field; use positional lists for structures or global scalar arrays.
13. The entry file exports what the host calls; vectors do not appear in exported signatures.
14. Host-facing `u32` results are read with `>>> 0` in JavaScript, 64 bit values as `BigInt`.
15. Check without writing a file, and repeat until the list is empty:
    `cupbokki port.bokki --check --diagnostics json` ([command-line.md](command-line.md#diagnostics)).
    Each entry has a `help` text with the fix.
