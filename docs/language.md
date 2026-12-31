# bokki script — language reference

bokki script is a small, statically typed language that compiles to one WebAssembly module.
Source files end in `.bokki`. This document is the complete definition of the language as the
compiler `cupbokki` implements it. Every code block here is compiled by the test suite, and
every error message shown is what the compiler prints.

Related documents: [standard-library.md](standard-library.md) (the modules that ship with the
compiler), [porting-from-c.md](porting-from-c.md) (C and C++ to bokki),
[javascript-host.md](javascript-host.md) (using the output from JavaScript),
[command-line.md](command-line.md), [diagnostics.md](diagnostics.md), and
[reference.txt](reference.txt) (a compact version of all of them).

## Contents

1. [The language in one page](#1-the-language-in-one-page)
2. [Lexical structure](#2-lexical-structure)
3. [Grammar](#3-grammar)
4. [Types](#4-types)
5. [Top-level declarations](#5-top-level-declarations)
6. [Statements](#6-statements)
7. [Expressions and operators](#7-expressions-and-operators)
8. [Literals and their types](#8-literals-and-their-types)
9. [Conversions: `cast`](#9-conversions-cast)
10. [Built-in functions](#10-built-in-functions)
11. [Constant expressions](#11-constant-expressions)
12. [Names and scopes](#12-names-and-scopes)
13. [Modules, imports and exports](#13-modules-imports-and-exports)
14. [Memory](#14-memory)
15. [Strings](#15-strings)
16. [Vectors (SIMD)](#16-vectors-simd)
17. [Function types and function values](#17-function-types-and-function-values)
18. [Evaluation order](#18-evaluation-order)
19. [Run-time behaviour](#19-run-time-behaviour)
20. [What the compiler does to your code](#20-what-the-compiler-does-to-your-code)
21. [Limits](#21-limits)
22. [What does not exist](#22-what-does-not-exist)

## 1. The language in one page

Seven rules cover most of the language:

1. **A declaration is `type name`.** Variables, parameters, fields, functions and constants all
   use this order: `f32 ratio = 0.5;`
2. **One syntax for one thing.** The only loop is `while`, the only branch is `if`/`else`, the
   only conversion is `cast(type, value)`, the only comment is `//`.
3. **No implicit conversion.** Two operands of different types are an error, also `i32` and
   `u32`. Only literals adapt to their context.
4. **The sign is in the type.** `/`, `%`, `>>`, comparisons and widening conversions are signed
   for `i32`/`i64` and unsigned for `u32`/`u64`.
5. **An instruction without an operator is `type.instruction(…)`**, named as in WebAssembly:
   `f32.sqrt(x)`, `u32.clz(bits)`.
6. **A body is always `{ }`**, for `if`, `else`, `while` and functions, even for one statement.
7. **A statement is a declaration, an assignment, a call or control flow.** An assignment is not
   an expression; an expression alone is not a statement.

A complete module:

```bokki run
const u32 LIMIT = 1000;

u32 callCount = 0;                 // a global variable

struct Range {
    u32 first;
    u32 last;
}

u32 sumRange(Range* range) {
    callCount += 1;
    u32 total = 0;
    u32 value = range.first;       // '.' also works through a pointer
    while (value <= range.last) {
        if (total > LIMIT) {
            break;
        }
        total += value;
        value += 1;
    }
    return total;
}

export u32 sum(u32 first, u32 last) {
    Range range;                   // a local structure, zero at first
    range.first = first;
    range.last = last;
    return sumRange(&range);
}

export u32 calls() {
    return callCount;
}
```

```js check
assert.strictEqual(exports.sum(1, 10), 55);
assert.strictEqual(exports.sum(1, 100), 1035);   // stops after the total passes LIMIT
assert.strictEqual(exports.calls(), 2);
```

The module that results exports `memory` and the functions marked `export` in the file given to
the compiler (`sum` and `calls` here). See [section 13](#13-modules-imports-and-exports).

## 2. Lexical structure

**Source text** is UTF-8. Outside string literals, character literals and comments only ASCII is
allowed. Spaces, tabs and line breaks separate tokens and have no other meaning.

**Comments** start with `//` and end at the end of the line. There are no block comments.

```bokki error=B0003
/* a block comment */
export u32 one() { return 1; }
```

```text diagnostic
error[B0003]: block comments do not exist
help: start each comment line with //
```

**Identifiers** start with a letter or `_` and continue with letters, digits and `_`
(ASCII only). They are case sensitive.

**Keywords** — ten words that cannot be used as any name, not even as a field name:

```text
if  else  while  break  continue  return  struct  const  import  export
```

**Reserved names** are not keywords, but a top-level declaration, a parameter or a local
variable cannot have one of them as its name (B0402). A field can.

```text
true false null size cast slice unreachable memory void
i8 u8 i16 u16 i32 u32 i64 u64 f32 f64
v128 i8x16 u8x16 i16x8 u16x8 i32x4 u32x4 f32x4 i64x2 u64x2 f64x2
```

```bokki error=B0402
export u32 length(u8[] text) {
    u32 size = text.length;
    return text.length;
}
```

```text diagnostic
error[B0402]: 'size' is a reserved name and cannot be the name of a variable
```

`make`, `reinterpret`, `address`, `length` and the names of the built-in instructions (`sqrt`,
`min`, `select`, `load`, …) are ordinary identifiers. So is `function`: it starts a
[function type](#17-function-types-and-function-values) only at the top level in the form
`function result Name(parameters);` and is a free name everywhere else.

**Integer literals**: decimal `42`, hexadecimal `0xFF` (digits in either case), binary `0b1010`.
There are no suffixes (`1u`, `1L`), no octal literals, no digit separators, and a decimal
literal does not start with `0`. The prefixes `0x`, `0b` and the exponent marker `e` are lower
case.

**Real literals**: `1.5`, `0.25`, `2.0e-3`, `6.02e23`. There must be a digit on both sides of
the point, and a point is required: `1e3`, `.5`, `5.` and `1.0f` are errors.

```bokki error=B0012
export f32 half() {
    return 0.5f;
}
```

```text diagnostic
error[B0012]: number literals have no suffix; 'f' cannot follow a number
help: remove the suffix: the type comes from the context; use cast to convert
```

**Character literals**: `'A'`, `'가'`, `'\n'`. A character literal holds exactly one Unicode code
point and is an integer literal with the value of that code point (`'A'` is 65, `'가'` is 44032).

**String literals**: `"…"` on one line. The type is `u8[]`; see [section 15](#15-strings).
Adjacent string literals are not joined.

**Escapes** in character and string literals:

| Escape | Meaning |
| --- | --- |
| `\n` `\t` `\r` `\0` | line feed (10), tab (9), carriage return (13), zero |
| `\a` `\b` `\f` `\v` | bell (7), backspace (8), form feed (12), vertical tab (11), as in C |
| `\\` `\"` `\'` | the character itself |
| `\xHH` | one byte, exactly two hexadecimal digits. In a string it is that byte, also above 7F |
| `\u{H…}` | a code point up to 10FFFF, no surrogates. In a string it is encoded as UTF-8 |

**Predefined constants**: `true` is 1 and `false` is 0, both of type `i32` only. `null` is the
address 0 and is written where a pointer type is expected.

**Operators and punctuation**:

```text
+  -  *  /  %  &  |  ^  ~  <<  >>  !  &&  ||  ==  !=  <  <=  >  >=
=  +=  -=  *=  /=  %=  &=  |=  ^=  <<=  >>=
(  )  [  ]  {  }  ,  ;  .
```

## 3. Grammar

`{ x }` is zero or more times, `[ x ]` is optional, `|` separates alternatives. `name` is an
identifier; `number`, `character` and `string` are the literals of section 2.

```text
module      = { import | [ "export" ] declaration } ;
import      = "import" name string ( ";" | "{" { prototype } "}" ) ;
prototype   = type name "(" [ parameters ] ")" ";" ;
declaration = constant | structure | function | variable | functiontype | enumeration ;
enumeration = "enum" name "{" item { "," item } [ "," ] "}" ;
item        = name [ "=" [ "-" ] integer ] ;
functiontype = "function" result name "(" [ parameters ] ")" ";" ;
result      = type | "void" ;
constant    = "const" type name "=" expression ";" ;
structure   = "struct" name "{" { type name ";" } "}" ;
function    = [ "inline" ] type name "(" [ parameters ] ")" block ;
parameters  = type name { "," type name } ;
variable    = type name [ "=" ( expression | list | "uninitialized" ) ] ";" ;
list        = "{" expression { "," expression } "}" ;

type        = typename { "*" } [ "[" [ expression ] "]" ] ;
typename    = name [ "." name ] ;

block       = "{" { statement } "}" ;
statement   = variable | assignment | call ";" | if | while | for | switch | block
            | "break" ";" | "continue" ";" | "return" [ expression ] ";" ;
assignment  = unary assign expression ";" ;
assign      = "=" | "+=" | "-=" | "*=" | "/=" | "%=" | "&=" | "|=" | "^=" | "<<=" | ">>=" ;
if          = "if" "(" expression ")" block [ "else" ( if | block ) ] ;
while       = "while" "(" expression ")" block ;
for         = "for" "(" ( variable | [ update ] ";" ) [ expression ] ";" [ update ] ")" block ;
update      = unary assign expression | call ;
switch      = "switch" "(" expression ")" "{" { arm } "}" ;
arm         = ( "case" expression | "default" ) ":" { statement } ;
call        = postfix ;                      (* the last suffix must be a call; the callee is the
                                                name of a function or any expression whose
                                                type is a function type *)

expression  = or ;
or          = and     { "||" and } ;
and         = bitor   { "&&" bitor } ;
bitor       = bitxor  { "|" bitxor } ;
bitxor      = bitand  { "^" bitand } ;
bitand      = equal   { "&" equal } ;
equal       = compare { ( "==" | "!=" ) compare } ;
compare     = shift   { ( "<" | "<=" | ">" | ">=" ) shift } ;
shift       = sum     { ( "<<" | ">>" ) sum } ;
sum         = product { ( "+" | "-" ) product } ;
product     = unary   { ( "*" | "/" | "%" ) unary } ;
unary       = ( "-" | "!" | "~" | "*" | "&" ) unary | postfix ;
postfix     = primary { "(" [ arguments ] ")" | "[" expression "]" | "." name } ;
arguments   = expression { "," expression } ;
primary     = number | character | string | name | "(" expression ")"
            | "size" "(" type ")" | "cast" "(" type "," expression ")" ;
```

Consequences of the grammar:

- Structure, enum and function definitions do not end with `;`. There is no empty statement.
- A statement that starts with a type followed by a name is a declaration. Because an
  expression alone is not a statement, `a * b;` always declares the pointer variable `b`.
- A type appears inside an expression only in `size(…)` and `cast(…)`.
- `if (a = b)` is a syntax error (B0113), because an assignment is not an expression.
- A list `{ … }` initializes a global array or a structure. `uninitialized` initializes local arrays and
  local structures only ([section 4](#arrays)).
- `enum`, `for`, `switch`, `case`, `default`, `function`, `inline` and `uninitialized` are contextual words. Each has its meaning only at
  its place in the grammar and is an ordinary name everywhere else: `i32 inline = 3;` declares a
  variable.
- A type name is the name of a built-in type, of a structure, an enum or a function type; from another
  module it is `module.Name`.

## 4. Types

| Kind | Names | Size (bytes) | Alignment | Where it can be used | WebAssembly |
| --- | --- | --- | --- | --- | --- |
| Integer | `i32` `u32` `i64` `u64` | 4, 4, 8, 8 | its size | everywhere | `i32`, `i64` |
| Small integer | `i8` `u8` `i16` `u16` | 1, 1, 2, 2 | its size | in memory only: fields, elements, pointer targets | 8 and 16 bit loads and stores |
| Real | `f32` `f64` | 4, 8 | its size | everywhere | `f32`, `f64` |
| Vector | `v128` and ten lane types | 16 | 16 in a structure; none for loads and stores | everywhere except across the module boundary | `v128` |
| Pointer | `T*` | 4 | 4 | everywhere | `i32` address |
| Slice | `T[]` | 8 | 4 | everywhere | two `i32`: address, length |
| Function type | a name declared with `function` | 4 | 4 | everywhere except as the type of a `const` | `i32` index into the function table |
| Array | `T[N]` | N × element | element | globals, locals, fields | linear memory |
| Structure | `struct` name | see below | largest field | globals, locals, fields, pointer targets; parameters and results when it is a value structure | linear memory, or one value per field |
| None | `void` | – | – | only as the result of a function | no result |

A **value type** is a type whose values can be held in variables without memory, passed to
functions and returned: the four integers, the reals, vectors, pointers, slices, function types
([section 17](#17-function-types-and-function-values)) and value structures. Small integers, arrays and structures with an array field are not value types.

### Integers and small integers

`i32`, `u32`, `i64`, `u64` are the only integer types a variable, parameter, result or constant
can have. The small integers exist only in memory:

- Reading an `i8` or `i16` gives an `i32` (sign extended). Reading a `u8` or `u16` gives a `u32`
  (zero extended).
- Writing takes a 32 bit value of the same sign (`i32` for `i8`/`i16`, `u32` for `u8`/`u16`) and
  stores its low 8 or 16 bits. A value computed at run time is not checked.
- A **constant** stored in a small integer must be a number the place can hold, signed or
  unsigned: −128 … 255 for `i8` and `u8`, −32768 … 65535 for `i16` and `u16` (B0208 otherwise).
  The low bits are stored, so `-1` and `255` are the same byte. This holds for an assignment, a
  field argument of `Name.make` and an element of a global list.
- `cast` cannot produce a small integer. To keep low bits write `& 0xFF` or `& 0xFFFF`.

```bokki run
struct Pixel {
    u8 red;
    u8 green;
    u8 blue;
    i8 offset;
}

Pixel pixel;

export u32 brighten(u32 amount) {
    pixel.red = 250;
    u32 red = pixel.red;           // u8 -> u32
    pixel.red = red + amount;      // the low 8 bits are stored
    return pixel.red;
}

export i32 signedByte(i32 value) {
    pixel.offset = value;          // i8 takes an i32
    return pixel.offset;           // i8 -> i32, sign extended
}
```

```js check
assert.strictEqual(exports.brighten(3), 253);
assert.strictEqual(exports.brighten(10), 4);      // 260 & 0xFF
assert.strictEqual(exports.signedByte(200), -56);
```

```bokki run
u8[4] bytes;

export u32 store(u32 value) {
    bytes[0] = -1;                 // the byte 0xFF; the same as 255
    bytes[1] = 'A';
    bytes[2] = value;              // not a constant: the low 8 bits, whatever the value
    return bytes[0] + bytes[2];
}
```

```js check
assert.strictEqual(exports.store(300), 255 + 44);
```

```bokki error=B0208
export void store(u8* target) {
    *target = 300;
}
```

```text diagnostic
error[B0208]: the literal 300 does not fit the type u8
help: a constant stored in u8 lies between -128 and 255
```

Write `300 & 0xFF` when the low bits are what is meant. A small integer cannot be the type of a
variable:

```bokki error=B0202
export u32 low(u32 value) {
    u8 byte = value;
    return byte;
}
```

```text diagnostic
error[B0202]: a variable cannot have the type u8: small integers exist in memory only
help: use u32; small integers are for fields, elements and what a pointer leads to
```

### Reals

`f32` and `f64` are IEEE 754 binary32 and binary64. Arithmetic never traps.

### Pointers

`T*` is the address of a `T` in linear memory, a 32 bit number. `*` can be repeated: `u8**`.

- `*p` reads or writes the target. `p[i]` is `*(p + i)`.
- `p + n` and `p - n` move by `n × size(T)` bytes; `n` is an `i32` or a `u32`. The pointer is
  written first: `n + p` is an error. Two pointers cannot be subtracted; convert both with
  `cast(u32, …)` and divide by `size(T)`.
- An index is an `i32` or a `u32`.
- `.` reaches a field through a pointer to a structure (there is no `->`). `.`, `*` and `[ ]`
  follow exactly one level of pointer: with `P** pp`, write `(*pp).x`.
- Pointers of the same type can be compared with all six comparison operators.
- `cast` converts between any two pointer types, and between a pointer and `u32` only.
- There is no `void*`. Memory of no particular type is a `u8*`.
- `null` is the address 0.
- Nothing is checked: see [section 19](#19-run-time-behaviour).

```bokki run
i32[4] numbers = {10, 20, 30, 40};

export i32 third() {
    i32* cursor = numbers;         // an array name is a pointer to its first element
    cursor = cursor + 2;
    return *cursor;
}

export u32 distance() {
    i32* first = &numbers[0];
    i32* last = &numbers[3];
    return (cast(u32, last) - cast(u32, first)) / size(i32);
}

export i32 isNull(i32* pointer) {
    return pointer == null;
}
```

```js check
assert.strictEqual(exports.third(), 30);
assert.strictEqual(exports.distance(), 3);
assert.strictEqual(exports.isNull(0), 1);
```

### Slices

`T[]` is a pair (address, length): a `T*` and a `u32` count of elements.

- `s.address` is the `T*`, `s.length` the `u32`. Both can be assigned.
- `s[i]` is `s.address[i]`. The index is not checked against the length.
- `slice(pointer, length)` makes a slice from a `T*` and a `u32`.
- A slice is a value: assigning or passing it copies the two numbers, not the elements.
- Slices cannot be compared with `==`.
- There is no pointer to a slice; `&` cannot be applied to one.

```bokki run
f32[8] samples = {1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0};

f32 total(f32[] values) {
    f32 sum = 0.0;
    u32 index = 0;
    while (index < values.length) {
        sum += values[index];
        index += 1;
    }
    return sum;
}

export f32 middle() {
    f32[] all = slice(samples, 8);
    f32[] part = slice(all.address + 2, 4);    // elements 2..5, nothing is copied
    return total(part);
}
```

```js check
assert.strictEqual(exports.middle(), 18);
```

### Arrays

`T[N]` is N elements in memory. N is a constant expression of at least 1. A type has at most
one pair of brackets, so there are no arrays of arrays; use one array and compute the index
(`grid[row * WIDTH + column]`).

- Arrays are declared as globals, locals and fields. They cannot be parameters or results.
- In an expression the name of an array is a `T*` to its first element. `&array` is an error;
  `&array[0]` is allowed and is the same pointer.
- An array cannot be assigned as a whole. Copy with `memory.copy` or element by element.
- A local array lives on the stack ([section 14](#14-memory)) and starts as zero.
- `T[N] name = uninitialized;` declares a local array without the zeros: nothing is written
  to it, and an element read before it is written has an unspecified value (never a trap).
  Use it for a large buffer that the function fills itself. The same form works for a local
  structure (`Header header = uninitialized;`). It is an error for any other type (B0202) and
  for globals. `uninitialized` has this meaning only as the whole initializer and only when
  no variable, constant or function of that name is visible.
- The index is not checked. `array[index]` is `*(array + index)` for every array: a negative
  or too large index reads or writes the neighbouring memory.

```bokki run
const u32 WIDTH = 4;
const u32 HEIGHT = 3;

u8[WIDTH * HEIGHT] grid;

export void set(u32 row, u32 column, u32 value) {
    grid[row * WIDTH + column] = value;
}

export u32 rowSum(u32 row) {
    u32[WIDTH] copy;                                   // a local array, zero at first
    u32 column = 0;
    while (column < WIDTH) {
        copy[column] = grid[row * WIDTH + column];
        column += 1;
    }
    return copy[0] + copy[1] + copy[2] + copy[3];
}
```

```js check
exports.set(1, 0, 5); exports.set(1, 3, 7); exports.set(2, 0, 100);
assert.strictEqual(exports.rowSum(1), 12);
```

### Structures

```bokki
struct Particle {
    f32x4 position;   // offset 0
    f32   mass;       // offset 16
    u8    kind;       // offset 20
}                     // size 32, alignment 16

export u32 particleSize() {
    return size(Particle);
}
```

- Fields are laid out in the order written. Every field starts at a multiple of its alignment,
  and the size of the structure is rounded up to a multiple of its largest alignment. This is
  the layout a C compiler uses for the same fields.
- A field is `type name;`. One field per declaration, no initial value, no bit-fields.
- A structure cannot contain itself; it can contain a pointer to itself.
- Field access is `.` on a structure and on a pointer to a structure.
- `=` copies a whole structure when both sides have the same structure type, also one with
  array fields. It copies the fields; whether the padding bytes between fields are copied is
  not specified. When the bytes themselves matter (hashing, `bytes.compare`), clear with
  `memory.fill` and copy with `memory.copy`.
- Structures cannot be compared with `==`.
- Structures defined in another module are named `module.Name`.

**Value structures.** A structure is a value structure exactly when none of its fields is an
array and none of its fields is a structure that is not a value structure. Nothing marks it. A
value structure

- can be a parameter and a result. It is passed as one WebAssembly value for each scalar inside
  it, in field order, and returned the same way (multi-value);
- is built with `Name.make(field values in order)`;
- as a local variable costs no memory: each field is a WebAssembly local, unless the address of
  the variable is taken with `&`.

A structure with an array field is passed by pointer.

```bokki run
struct Vec2 {
    f32 x;
    f32 y;
}

Vec2 add(Vec2 left, Vec2 right) {
    return Vec2.make(left.x + right.x, left.y + right.y);
}

void scale(Vec2* vector, f32 factor) {
    vector.x *= factor;
    vector.y *= factor;
}

export f32 demo() {
    Vec2 sum = add(Vec2.make(1.0, 2.0), Vec2.make(3.0, 4.0));
    scale(&sum, 10.0);
    Vec2 copy = sum;               // copies both fields
    return copy.x + copy.y;
}
```

```js check
assert.strictEqual(exports.demo(), 100);
```

```bokki error=B0202
struct Buffer {
    u32 used;
    u8[64] bytes;
}

u32 used(Buffer buffer) {
    return buffer.used;
}
```

```text diagnostic
error[B0202]: a parameter cannot have the type Buffer: a structure with an array field is not a value
help: pass a pointer to it
```

### Address of: `&`

`&` gives the address of a variable, a parameter, a field or an element. A local variable or
parameter whose address is taken lives on the stack instead of in a WebAssembly local.
`&` cannot be applied to an array name (it already is an address), to a slice, or to a lane of
a vector.

### `void`

`void` is only the result type of a function without a result. There is no `void*` and no
`f(void)`: a function without parameters is written `f()`.

## 5. Top-level declarations

A file is a list of imports and declarations in any order. A name can be used before the place
where it is defined; there are no forward declarations and no prototypes (except in host
imports). Inside one file every top-level name is defined once: two functions cannot share a
name.

### Constants

```bokki
const u32 CAPACITY = 256;
const u32 MASK = CAPACITY - 1;
const i64 BIG = 1 << 40;
const f64 TAU = 6.283185307179586;
const u8[] GREETING = "hello";

export u32 wrap(u32 index) {
    return (index + GREETING.length) & MASK;
}
```

A constant has a value at compile time. Its type is `i32`, `u32`, `i64`, `u64`, `f32`, `f64` or
`u8[]` (a string). The value is a [constant expression](#11-constant-expressions). A constant
takes no memory (the bytes of a string constant are static data). `const` is allowed only at
the top level.

### Enumerations

`enum Mode { Idle, Moving = 5, Stopped, }` gives names to `i32` constants.
The first implicit value is zero. Each subsequent implicit value is the previous
value plus one. Explicit values are optionally negated integer literals in the signed
32-bit range. Member names must be unique. An implicit value cannot overflow.
The enum name is an alias for `i32`, so a variable of this type can also hold other
integers. Use `Mode.Idle`, `Mode.Moving` and `Mode.Stopped` (0, 5 and 6).
An `export enum` in an imported module is accessible as `module.Mode` and
`module.Mode.Idle`. The names add no WebAssembly exports or stored data.

### Global variables

```bokki
u32 counter;                              // zero
f32 gravity = -9.81;
u8* cursor = null;
u8[] name = "bokki";
i32[4] weights = {1, 2, 3};               // the last element is 0
f32[3] axis = {0, 1, 0};                  // integer literals become f32
u8[1024] scratch;                         // zero, costs no bytes in the file

export f32 fall(f32 seconds) {
    counter += 1;
    return gravity * seconds * axis[1] + cast(f32, weights[2]);
}
```

- The initial value is one constant expression. Without it the variable is zero.
- An array of numbers, pointers or function values can be initialized with a list
  `{ a, b, … }`. The list cannot be longer than the array; missing elements are zero (`null`).
  An element of small integer type must be a number the element can hold, signed or unsigned
  (−128 … 255 for `i8` and `u8`).
- A global of a function type can start with the name of a function: `Binary current = add;`.
- A global structure accepts one constant expression per field in declaration order
  when all fields are numbers, pointers or function values. Arrays of structures
  and vectors start at zero.
- Global variables are zero or have their initial value when the module is instantiated. There
  is no code that runs at start-up.

### Structures

See [Structures](#structures).

### Functions

```bokki
i32 clamp(i32 value, i32 low, i32 high) {
    if (value < low) {
        return low;
    }
    if (value > high) {
        return high;
    }
    return value;
}

export i32 percent(i32 value) {
    return clamp(value, 0, 100);
}
```

- The result is one value type or `void`.
- Parameters have value types. A parameter is a local variable and can be assigned.
- Recursion is allowed, direct and mutual.
- `inline` in front of the result type (after `export`, if any) makes the compiler expand
  the function at every call: `inline f32 lengthSquared(Particle* particle) { … }`. The
  program computes the same; see [section 20](#20-what-the-compiler-does-to-your-code).
- In a function with a result, every path must end with `return value;` (B0221). A path that
  ends in an endless `while (true)` or in `unreachable();` needs no return.
- A function can be stored, passed and called through a value: declare a function type
  (below and [section 17](#17-function-types-and-function-values)).
- There are no default arguments, no variadic functions, no overloading, no nested functions
  and no closures.
- Functions that are never called are still checked for errors, but are not part of the output.

```bokki error=B0221
export i32 sign(i32 value) {
    if (value > 0) {
        return 1;
    } else if (value < 0) {
        return -1;
    }
}
```

```text diagnostic
error[B0221]: the function 'sign' can reach its end without a return
help: every path of a function with a result ends with return; a path that ends in while (true) without break or in unreachable(); needs none
```

### Function types

```bokki
function i32 Binary(i32 left, i32 right);      // a type; note the ';' and no body

i32 add(i32 left, i32 right) { return left + right; }

export i32 applyTwice(i32 value) {
    Binary operation = add;                    // the bare name of a function is the value
    return operation(operation(value, 1), 1);
}
```

`function result Name(parameters);` declares the type of the functions with these parameter
types and this result. The parameter names are required and only document. `export` in front
makes the type visible to importing files. A function type may name itself in its result or
its parameters (`function State State(u32 input);`, a state that returns the next state). Everything about them is in
[section 17](#17-function-types-and-function-values).

## 6. Statements

| Statement | Rules |
| --- | --- |
| Local variable `T name = value;` | One variable per statement. Without an initial value it is zero, every time the declaration is reached, also inside a loop. Visible from the end of its declaration to the end of the block that declares it ([section 12](#12-names-and-scopes)). |
| Assignment `target = value;` | The target is a variable, `*pointer`, an element `a[i]`, a field `a.b` or a lane `v[2]`. Both sides have the same type. |
| Compound assignment `target += value;` | `+= -= *= /= %= &= \|= ^= <<= >>=`. Same as `target = target + value`, but the place of the target is computed once. |
| Call `f(x);` | The result, if any, is dropped. The callee is a function, or any expression of a function type: `table[i](x);` `object.handler(x);` |
| `if (c) { } else if (d) { } else { }` | The condition is an `i32`; non-zero is true. |
| `while (c) { }` | Repeats while the condition is non-zero. |
| `for (init; condition; step) { }` | Each part can be omitted. The initializer is a declaration, assignment or call. Its variable is scoped to the loop. Omitting the condition means true. The step is an assignment or call. |
| `switch (value) { case A: … default: … }` | Evaluate the integer selector once and run only its matching arm. Each arm has its own scope. Case constants have the selector type and distinct values. One optional default may appear anywhere. There is no fall-through. |
| `break;` | Leave the nearest enclosing loop or switch. |
| `continue;` | Continue the nearest enclosing loop, even inside a switch. In a `for`, execute the step before testing the condition again. |
| `return;` `return value;` | Without a value in a `void` function, with a value of the result type otherwise. |
| Block `{ }` | Limits the scope of the variables declared inside. |

A condition must have the type `i32`. A `u32`, an `i64`, a real or a pointer is not a condition:
compare it.

```bokki error=B0206
export u32 countDown(u32 count, u8* cursor) {
    while (count) {
        count -= 1;
    }
    return count;
}
```

```text diagnostic
error[B0206]: a condition has type i32, not u32
help: compare with 0: write count != 0
```

For a local value structure, a list supplies one expression per field from left to
right, just like `Name.make(…)`. Expressions may call functions. This example
combines a global initializer and a local one with enum constants and a loop.

```bokki run
enum Mode { Waiting, Active }
struct Actor { Mode mode; i32 speed; }
Actor first = {Mode.Active, 3};

export i32 distance(i32 steps) {
    Actor actor = {first.mode, first.speed};
    i32 total = 0;
    for (i32 i = 0; i < steps; i += 1) {
        switch (actor.mode) {
            case Mode.Waiting: continue;
            case Mode.Active: total += actor.speed; break;
            default: return -1;
        }
    }
    return total;
}
```

```js check
assert.strictEqual(exports.distance(4), 12);
```

Local arrays cannot be initialized with a list, and a variable declared in an inner block is
not visible after the block:

```bokki run
export i32 sumOfSquares(i32 count) {
    i32 total = 0;
    i32 index = 1;
    while (index <= count) {
        i32 square = index * index;       // a new 'square' each round
        if (square % 2 == 0) {
            index += 1;
            continue;                     // jumps to the condition: step first
        }
        total += square;
        index += 1;
    }
    return total;
}
```

```js check
assert.strictEqual(exports.sumOfSquares(5), 1 + 9 + 25);
```

`continue` jumps to the condition, so a loop that was a C `for` must repeat its step before
every `continue`.

## 7. Expressions and operators

### Precedence

From tightest to loosest. All binary operators group from left to right. This is the order of C.

| Level | Operators |
| --- | --- |
| 1 | postfix: call `f(x)`, index `a[i]`, member `a.b` |
| 2 | prefix: `-` `!` `~` `*` (read through pointer) `&` (address) |
| 3 | `*` `/` `%` |
| 4 | `+` `-` |
| 5 | `<<` `>>` |
| 6 | `<` `<=` `>` `>=` |
| 7 | `==` `!=` |
| 8 | `&` |
| 9 | `^` |
| 10 | `\|` |
| 11 | `&&` |
| 12 | `\|\|` |

As in C, `==` binds tighter than `&`: `flags & 1 == 0` is `flags & (1 == 0)`. Write
`(flags & 1) == 0`. When `flags` is not an `i32` the unparenthesized form is a type error whose
help names the parentheses. When `flags` is an `i32` it compiles, is always 0 exactly as in C,
and gets the **warning B0602** (`'==' binds tighter than '&': this is flags & (1 == 0)`), whose
help shows both parenthesized forms. The warning is given for a comparison without parentheses
as an operand of `&`, `|` or `^` when the other operand is not a truth itself:
`a == b & c == d` gets none. Warnings never change the module or the exit code; see
[diagnostics.md](diagnostics.md#bokki-script-warnings).

### Operand types and results

Both operands of a binary operator have exactly the same type. `i32` and `u32` are different
types.

| Operator | Operands | Result | Notes |
| --- | --- | --- | --- |
| `+` `-` `*` | integers, reals | same type | Integers wrap around on overflow. |
| `/` | integers, reals | same type | Integer: rounds toward zero; **traps** on division by zero and on the smallest signed value divided by −1. Real: IEEE 754, never traps. |
| `%` | integers | same type | The sign of the result is the sign of the left operand. **Traps** when the right operand is zero. The smallest signed value `% -1` is 0. Not defined for reals. |
| `&` `\|` `^` | integers | same type | |
| `~` | integer | same type | |
| `<<` `>>` | integers, both of the same type | same type | The count is taken modulo the bit width (32 or 64). `>>` is arithmetic for `i32`/`i64` and logical for `u32`/`u64`. |
| `==` `!=` `<` `<=` `>` `>=` | integers, reals, pointers | `i32`, 0 or 1 | Signed or unsigned by the operand type. Any comparison with NaN is 0, except `!=` which is 1. |
| `==` `!=` | two values of the same function type, or one and `null` | `i32`, 0 or 1 | The only operators of a function value. |
| `&&` `\|\|` | `i32` | `i32`, 0 or 1 | The right operand is evaluated only when needed. |
| `!` | `i32` | `i32`: 1 when the operand is 0, else 0 | |
| prefix `-` | `i32`, `i64`, reals | same type | Not defined for `u32`/`u64`: write `0 - x`. |
| `p + n` `p - n` | pointer and `i32` or `u32` | the pointer type | Moves by `n × size(T)` bytes. |

The type decides the instruction:

| Expression | `i32` / `i64` | `u32` / `u64` |
| --- | --- | --- |
| `a / b` | `div_s` | `div_u` |
| `a % b` | `rem_s` | `rem_u` |
| `a >> b` | `shr_s` | `shr_u` |
| `a < b` and the other orderings | `lt_s` … | `lt_u` … |
| reading 8 or 16 bits | `load8_s` `load16_s` | `load8_u` `load16_u` |
| `cast` to a wider integer or to a real | sign extends, `convert_…_s` | zero extends, `convert_…_u` |

`+ - * & | ^ ~ << == !=` are the same instruction for both signs.

```bokki run
export i32 signedShift(i32 value) { return value >> 1; }
export u32 unsignedShift(u32 value) { return value >> 1; }
export i32 remainder(i32 left, i32 right) { return left % right; }
export i32 isEven(i32 flags) { return (flags & 1) == 0; }
export i32 inRange(i32 value) { return value >= 0 && value < 10; }
```

```js check
assert.strictEqual(exports.signedShift(-8), -4);
assert.strictEqual(exports.unsignedShift(-8) >>> 0, 0x7FFFFFFC);
assert.strictEqual(exports.remainder(-7, 2), -1);
assert.strictEqual(exports.isEven(6), 1);
assert.strictEqual(exports.inRange(10), 0);
assert.throws(() => exports.remainder(1, 0), WebAssembly.RuntimeError);
```

Mixing types is the most common error. The compiler names both types and the fix:

```bokki error=B0203
export u32 offsetIndex(u32 index, i32 offset) {
    return index + offset;
}
```

```text diagnostic
error[B0203]: the operands of '+' have different types: u32 and i32
help: there is no implicit conversion; write cast(u32, …) or cast(i32, …)
```

```bokki
export u32 offsetIndex(u32 index, i32 offset) {
    return index + cast(u32, offset);
}
```

## 8. Literals and their types

A literal has no type of its own. It takes the type the context expects:

- the type of the variable being declared or assigned,
- the type of the parameter, for an argument,
- the result type of the function, in `return`,
- the type of the other operand of a binary operator,
- the target type of `cast`, when the cast contains only literals.

Without an expected type an integer literal is an `i32` and a real literal is an `f64`.

| Rule | Example |
| --- | --- |
| An integer literal can become a real type. | `f32 x = 3;` `x * 2` |
| A real literal cannot become an integer type (B0209). | `i32 n = 2.5;` is an error; write `cast(i32, 2.5)` |
| The value must fit the type (B0208). | `i32 x = 0xFFFFFFFF;` is an error; `u32 x = 0xFFFFFFFF;` is fine |
| A minus sign in front of a literal is part of the literal. | `i32 x = -2147483648;` is fine; `u32 x = -1;` is an error |
| A character literal is an integer literal. | `u32 c = 'A';` `i32 d = 'a' - 'A';` |
| `true` and `false` are always `i32`. | `u32 flag = true;` is an error |
| `null` needs a pointer type from the context. | `u8* p = null;` `p == null` `cast(u8*, null)` |
| A literal added to a pointer is an `i32`. | `p + 4` |

**Expressions made only of literals** (`1 + 2`, `~0`, `-(3)`, `7 / 2`, `1 << 20`) are typed as a
whole by the same rules and computed at compile time in that type. This differs from C when the
expected type is a real:

```bokki run
const i32 SEVEN = 7;

export f64 literalDivision() { return 7 / 2; }             // computed as f64: 3.5
export f64 integerDivision() { return cast(f64, SEVEN / 2); }   // i32 division: 3
export u64 large() { return 5000000000; }                  // u64 from the result type
export i64 shifted() { return cast(i64, 1) << 40; }
export u32 allOnes() { return ~0; }
```

```js check
assert.strictEqual(exports.literalDivision(), 3.5);
assert.strictEqual(exports.integerDivision(), 3);
assert.strictEqual(exports.large(), 5000000000n);
assert.strictEqual(exports.shifted(), 1099511627776n);
assert.strictEqual(exports.allOnes() >>> 0, 0xFFFFFFFF);
```

When nothing gives a type, a literal that does not fit `i32` is an error; give it one with
`cast(u64, 5000000000)`.

```bokki error=B0209
export i32 scaled(i32 value) {
    return value * 1.5;
}
```

```text diagnostic
error[B0209]: a real literal cannot be the integer type i32
help: the other operand is an i32: to compute with reals convert it with cast(f64, …), and convert the result back with cast(i32, …)
```

The help line shows how to turn the literal into an integer (which would give 1). What is
usually meant is real arithmetic: `cast(i32, cast(f64, value) * 1.5)`.

## 9. Conversions: `cast`

`cast(T, value)` is the only conversion. These are all the combinations; anything else is the
error B0207.

| From → to | What happens |
| --- | --- |
| integer → integer of the same width (`i32` ↔ `u32`, `i64` ↔ `u64`) | The bits stay. |
| `i32` → `i64` or `u64` | Sign extension (the source type decides). |
| `u32` → `i64` or `u64` | Zero extension. |
| `i64` or `u64` → `i32` or `u32` | The low 32 bits. |
| `i32` `i64` → `f32` `f64` | Signed conversion, rounded to nearest. |
| `u32` `u64` → `f32` `f64` | Unsigned conversion, rounded to nearest. |
| `f32` `f64` → integer | Truncation toward zero, **saturating**: a value outside the range of the target gives the smallest or largest value of the target; NaN gives 0. Never traps. The target type decides signed or unsigned, so a negative value to an unsigned type gives 0. |
| `f32` → `f64` | Exact. |
| `f64` → `f32` | Rounded to nearest; too large a value gives infinity. |
| pointer → pointer | The address stays. |
| pointer ↔ `u32` | The address stays. No other integer type converts to or from a pointer. |
| function type ↔ `u32` | The number of the function in the function table; 0 is `null`. |
| function type → another function type | The number stays. Calling through a type the function does not have traps. |
| the name of a function → a function type | `cast(Binary, add)`: the value of the function. The function must have exactly the signature of the type (B0233). |
| vector → vector | See [section 16](#16-vectors-simd). |
| the same type | Nothing. |

Not convertible: anything to or from `i8` `u8` `i16` `u16`, a slice, an array, a structure,
`void`; a pointer and `i32`/`i64`/`u64`/a real; a scalar and a vector.

```bokki run
export i32 toInt(f64 value) { return cast(i32, value); }
export u32 toUnsigned(f64 value) { return cast(u32, value); }
export i64 widenSigned(i32 value) { return cast(i64, value); }
export i64 widenUnsigned(u32 value) { return cast(i64, value); }
export u32 narrow(u64 value) { return cast(u32, value); }
export f32 fromUnsigned(u32 value) { return cast(f32, value); }
export u32 addressOf(f32* pointer) { return cast(u32, pointer); }
export u32 lowByte(u32 value) { return value & 0xFF; }
```

```js check
assert.strictEqual(exports.toInt(-1.9), -1);
assert.strictEqual(exports.toInt(3e9), 2147483647);
assert.strictEqual(exports.toInt(-3e9), -2147483648);
assert.strictEqual(exports.toInt(NaN), 0);
assert.strictEqual(exports.toUnsigned(-5), 0);
assert.strictEqual(exports.toUnsigned(5e9) >>> 0, 4294967295);
assert.strictEqual(exports.widenSigned(-1), -1n);
assert.strictEqual(exports.widenUnsigned(-1), 4294967295n);
assert.strictEqual(exports.narrow(0x1FFFFFFF5n) >>> 0, 0xFFFFFFF5);
assert.strictEqual(exports.fromUnsigned(-1), 4294967296);
assert.strictEqual(exports.addressOf(1024), 1024);
assert.strictEqual(exports.lowByte(0x1234), 0x34);
```

```bokki error=B0207
export i32* fromAddress(i32 address) {
    return cast(i32*, address);
}
```

```text diagnostic
error[B0207]: cast cannot convert i32 to i32*
help: only u32 converts to a pointer; write cast(i32*, cast(u32, …))
```

To read the bits of a real as an integer or the reverse, use `reinterpret`
([section 10](#10-built-in-functions)), not `cast`.

## 10. Built-in functions

### Without a name space

| Built-in | Result | Meaning |
| --- | --- | --- |
| `size(T)` | `u32` constant | The number of bytes a `T` takes in memory. `T` is any type, also an array type `size(i32[4])` or a structure. The argument is a type, never an expression. |
| `cast(T, value)` | `T` | Conversion, [section 9](#9-conversions-cast). |
| `slice(pointer, length)` | `T[]` | A slice from a `T*` and a `u32`. |
| `unreachable()` | – | Stops the program with a trap. It is a statement; a path that ends with it needs no `return`. |
| `Name.make(values…)` | the structure | A value of the value structure `Name`; one argument for each field in order, a nested structure as one argument. |

### Scalar instructions: `type.instruction(…)`

These are single WebAssembly instructions (integer `min` and `max` are two: a comparison and a
`select`, and integer `abs` is three: a shift, an exclusive or and a subtraction). `T.name`
exists exactly for the name spaces listed. There are no `sin`, `cos`, `pow`, …; they are in the modules
`math` and `math64` ([standard-library.md](standard-library.md)).

**`T.select(whenTrue, whenFalse, condition)` is not `?:`.** It is the WebAssembly instruction
`select`: all three operands are **always evaluated**, left to right, and then one of the two
values is taken. Use it for cheap operands without effects (it is branch free). When an operand
must not be evaluated — a division that could trap, a read through a pointer that may be null,
a call with an effect — use `if`/`else`.

<!-- builtins:start -->

| Name | Signatures | Instruction | Meaning |
| --- | --- | --- | --- |
| `clz` | `i32.clz(i32) -> i32`<br>`u32.clz(u32) -> u32`<br>`i64.clz(i64) -> i64`<br>`u64.clz(u64) -> u64` | `i32.clz` `i64.clz` | Number of leading zero bits; the bit width for 0. |
| `ctz` | `i32.ctz(i32) -> i32`<br>`u32.ctz(u32) -> u32`<br>`i64.ctz(i64) -> i64`<br>`u64.ctz(u64) -> u64` | `i32.ctz` `i64.ctz` | Number of trailing zero bits; the bit width for 0. |
| `popcnt` | `i32.popcnt(i32) -> i32`<br>`u32.popcnt(u32) -> u32`<br>`i64.popcnt(i64) -> i64`<br>`u64.popcnt(u64) -> u64` | `i32.popcnt` `i64.popcnt` | Number of one bits. |
| `rotl` | `i32.rotl(i32, i32) -> i32`<br>`u32.rotl(u32, u32) -> u32`<br>`i64.rotl(i64, i64) -> i64`<br>`u64.rotl(u64, u64) -> u64` | `i32.rotl` `i64.rotl` | Rotate left; the count is taken modulo the bit width. |
| `rotr` | `i32.rotr(i32, i32) -> i32`<br>`u32.rotr(u32, u32) -> u32`<br>`i64.rotr(i64, i64) -> i64`<br>`u64.rotr(u64, u64) -> u64` | `i32.rotr` `i64.rotr` | Rotate right; the count is taken modulo the bit width. |
| `abs` | `i32.abs(i32) -> i32`<br>`i64.abs(i64) -> i64`<br>`f32.abs(f32) -> f32`<br>`f64.abs(f64) -> f64` | `shr_s` + `xor` + `sub`; `f32.abs` `f64.abs` | Absolute value. Integers (signed only): no branch; the smallest value has no positive counterpart and wraps around to itself, `i32.abs(-2147483648)` is −2147483648. Reals: clears the sign bit, also of NaN. Like every built-in call, `i32.abs(-5)` is no constant expression. |
| `neg` | `f32.neg(f32) -> f32`<br>`f64.neg(f64) -> f64` | `f32.neg` `f64.neg` | Negation (flips the sign bit). Same as prefix `-`. |
| `sqrt` | `f32.sqrt(f32) -> f32`<br>`f64.sqrt(f64) -> f64` | `f32.sqrt` `f64.sqrt` | Square root; NaN for a negative operand. |
| `ceil` | `f32.ceil(f32) -> f32`<br>`f64.ceil(f64) -> f64` | `f32.ceil` `f64.ceil` | Round toward +∞. |
| `floor` | `f32.floor(f32) -> f32`<br>`f64.floor(f64) -> f64` | `f32.floor` `f64.floor` | Round toward −∞. |
| `trunc` | `f32.trunc(f32) -> f32`<br>`f64.trunc(f64) -> f64` | `f32.trunc` `f64.trunc` | Round toward zero. The result is still a real; use `cast` to get an integer. |
| `nearest` | `f32.nearest(f32) -> f32`<br>`f64.nearest(f64) -> f64` | `f32.nearest` `f64.nearest` | Round to the nearest integer, ties to even (2.5 → 2, 3.5 → 4). Not C `round`. |
| `min` | `i32.min(i32, i32) -> i32`<br>`u32.min(u32, u32) -> u32`<br>`i64.min(i64, i64) -> i64`<br>`u64.min(u64, u64) -> u64`<br>`f32.min(f32, f32) -> f32`<br>`f64.min(f64, f64) -> f64` | `lt_s`/`lt_u` + `select`; `f32.min` `f64.min` | Smaller operand. Integers: compared signed or unsigned by the name space; no branch. Reals: NaN if either is NaN; −0 is smaller than +0. |
| `max` | `i32.max(i32, i32) -> i32`<br>`u32.max(u32, u32) -> u32`<br>`i64.max(i64, i64) -> i64`<br>`u64.max(u64, u64) -> u64`<br>`f32.max(f32, f32) -> f32`<br>`f64.max(f64, f64) -> f64` | `gt_s`/`gt_u` + `select`; `f32.max` `f64.max` | Larger operand. Integers: compared signed or unsigned by the name space; no branch. Reals: NaN if either is NaN; +0 is larger than −0. |
| `select` | `i32.select(i32, i32, i32) -> i32`<br>`u32.select(u32, u32, i32) -> u32`<br>`i64.select(i64, i64, i32) -> i64`<br>`u64.select(u64, u64, i32) -> u64`<br>`f32.select(f32, f32, i32) -> f32`<br>`f64.select(f64, f64, i32) -> f64` | `select` | `T.select(whenTrue, whenFalse, condition)`: the first operand when the condition (an `i32`) is not 0, else the second. **All three operands are always evaluated**, in order. |
| `copysign` | `f32.copysign(f32, f32) -> f32`<br>`f64.copysign(f64, f64) -> f64` | `f32.copysign` `f64.copysign` | First operand with the sign of the second. |
| `reinterpret` | `f32.reinterpret(u32) -> f32`<br>`f32.reinterpret(i32) -> f32`<br>`u32.reinterpret(f32) -> u32`<br>`i32.reinterpret(f32) -> i32`<br>`f64.reinterpret(u64) -> f64`<br>`f64.reinterpret(i64) -> f64`<br>`u64.reinterpret(f64) -> u64`<br>`i64.reinterpret(f64) -> i64` | `f32.reinterpret_i32` `i32.reinterpret_f32` `f64.reinterpret_i64` `i64.reinterpret_f64` | The same bits read as the name space type. No conversion. |

### Memory

| Name | Signature | Instruction | Meaning |
| --- | --- | --- | --- |
| `memory.size` | `memory.size() -> u32` | `memory.size` | Current size of the memory in pages of 65,536 bytes. |
| `memory.grow` | `memory.grow(u32) -> i32` | `memory.grow` | Add that many pages. The result is the size before in pages, or -1 when the memory cannot grow. New pages are zero. |
| `memory.copy` | `memory.copy(pointer, pointer, u32) -> void` | `memory.copy` | `memory.copy(to, from, byteCount)`. Any two pointer types. The ranges may overlap. |
| `memory.fill` | `memory.fill(pointer, u32, u32) -> void` | `memory.fill` | `memory.fill(to, value, byteCount)`: every byte gets the low 8 bits of `value`. |
| `memory.heap` | `memory.heap() -> u8*` | `i32.const` | The first address after the static data, a multiple of 16. A compile-time constant of the module. |

`memory.copy` and `memory.fill` count bytes, not elements, and accept any pointer types. Both
trap when a range reaches outside the memory, and then copy or fill nothing.

```bokki run
f32[4] source = {1.5, 2.5, 3.5, 4.5};
f32[4] target;

export f32 copyAll() {
    memory.copy(target, source, 4 * size(f32));
    memory.fill(source, 0, size(f32[4]));
    return target[3] + source[3];
}

export u32 leadingZeros(u32 value) { return u32.clz(value); }
export f64 roundHalfEven(f64 value) { return f64.nearest(value); }
export u32 bitsOf(f32 value) { return u32.reinterpret(value); }
export i32 absolute(i32 value) { return i32.select(value, 0 - value, value >= 0); }
export i32 clamp(i32 value, i32 low, i32 high) { return i32.max(low, i32.min(value, high)); }
export u32 smaller(u32 left, u32 right) { return u32.min(left, right); }     // unsigned compare

export i32 safeDivide(i32 left, i32 right) {
    // NOT i32.select(left / right, 0, right != 0): the division would run, and trap, for 0.
    if (right != 0) {
        return left / right;
    }
    return 0;
}
```

```js check
assert.strictEqual(exports.clamp(15, 0, 9), 9);
assert.strictEqual(exports.clamp(-3, 0, 9), 0);
assert.strictEqual(exports.smaller(-1, 7), 7);             // 0xFFFFFFFF is large as a u32
assert.strictEqual(exports.safeDivide(7, 0), 0);
assert.strictEqual(exports.copyAll(), 4.5);
assert.strictEqual(exports.leadingZeros(1), 31);
assert.strictEqual(exports.leadingZeros(0), 32);
assert.strictEqual(exports.roundHalfEven(2.5), 2);
assert.strictEqual(exports.roundHalfEven(3.5), 4);
assert.strictEqual(exports.bitsOf(1) >>> 0, 0x3F800000);
assert.strictEqual(exports.absolute(-5), 5);
```

### Vector built-ins made by the compiler

`T` is a lane type, `E` its element type in memory, and the scalar type of a lane is `i32` or
`u32` for 8 and 16 bit lanes ([section 16](#16-vectors-simd)). In a signature `pointer` is any
pointer type, `vector` any vector type, and `lane` a constant expression that names a lane.

| Name | Signatures | Instruction | Meaning |
| --- | --- | --- | --- |
| `load` | `v128.load(pointer) -> v128`<br>`i8x16.load(i8*) -> i8x16`<br>`u8x16.load(u8*) -> u8x16`<br>`i16x8.load(i16*) -> i16x8`<br>`u16x8.load(u16*) -> u16x8`<br>`i32x4.load(i32*) -> i32x4`<br>`u32x4.load(u32*) -> u32x4`<br>`f32x4.load(f32*) -> f32x4`<br>`i64x2.load(i64*) -> i64x2`<br>`u64x2.load(u64*) -> u64x2`<br>`f64x2.load(f64*) -> f64x2` | `v128.load` | Read 16 bytes. No alignment is required. `v128.load` accepts any pointer. |
| `store` | `v128.store(pointer, v128) -> void`<br>`i8x16.store(i8*, i8x16) -> void`<br>`u8x16.store(u8*, u8x16) -> void`<br>`i16x8.store(i16*, i16x8) -> void`<br>`u16x8.store(u16*, u16x8) -> void`<br>`i32x4.store(i32*, i32x4) -> void`<br>`u32x4.store(u32*, u32x4) -> void`<br>`f32x4.store(f32*, f32x4) -> void`<br>`i64x2.store(i64*, i64x2) -> void`<br>`u64x2.store(u64*, u64x2) -> void`<br>`f64x2.store(f64*, f64x2) -> void` | `v128.store` | Write 16 bytes. No alignment is required. |
| `load_splat` | `i8x16.load_splat(i8*) -> i8x16`<br>`u8x16.load_splat(u8*) -> u8x16`<br>`i16x8.load_splat(i16*) -> i16x8`<br>`u16x8.load_splat(u16*) -> u16x8`<br>`i32x4.load_splat(i32*) -> i32x4`<br>`u32x4.load_splat(u32*) -> u32x4`<br>`f32x4.load_splat(f32*) -> f32x4`<br>`i64x2.load_splat(i64*) -> i64x2`<br>`u64x2.load_splat(u64*) -> u64x2`<br>`f64x2.load_splat(f64*) -> f64x2` | `v128.load8_splat` … `v128.load64_splat` | Read one element and put it in every lane. |
| `load_zero` | `i32x4.load_zero(i32*) -> i32x4`<br>`u32x4.load_zero(u32*) -> u32x4`<br>`f32x4.load_zero(f32*) -> f32x4`<br>`i64x2.load_zero(i64*) -> i64x2`<br>`u64x2.load_zero(u64*) -> u64x2`<br>`f64x2.load_zero(f64*) -> f64x2` | `v128.load32_zero` `v128.load64_zero` | Read one element into lane 0; the other lanes are 0. Only for 32 and 64 bit lanes. |
| `load8x8` | `i16x8.load8x8(i8*) -> i16x8`<br>`u16x8.load8x8(u8*) -> u16x8` | `v128.load8x8_s` `v128.load8x8_u` | Read 8 bytes as elements of half the lane width and widen each (sign or zero extension by the name space). |
| `load16x4` | `i32x4.load16x4(i16*) -> i32x4`<br>`u32x4.load16x4(u16*) -> u32x4` | `v128.load16x4_s` `v128.load16x4_u` | Read 8 bytes as elements of half the lane width and widen each (sign or zero extension by the name space). |
| `load32x2` | `i64x2.load32x2(i32*) -> i64x2`<br>`u64x2.load32x2(u32*) -> u64x2` | `v128.load32x2_s` `v128.load32x2_u` | Read 8 bytes as elements of half the lane width and widen each (sign or zero extension by the name space). |
| `load_lane` | `i8x16.load_lane(i8*, i8x16, lane) -> i8x16`<br>`u8x16.load_lane(u8*, u8x16, lane) -> u8x16`<br>`i16x8.load_lane(i16*, i16x8, lane) -> i16x8`<br>`u16x8.load_lane(u16*, u16x8, lane) -> u16x8`<br>`i32x4.load_lane(i32*, i32x4, lane) -> i32x4`<br>`u32x4.load_lane(u32*, u32x4, lane) -> u32x4`<br>`f32x4.load_lane(f32*, f32x4, lane) -> f32x4`<br>`i64x2.load_lane(i64*, i64x2, lane) -> i64x2`<br>`u64x2.load_lane(u64*, u64x2, lane) -> u64x2`<br>`f64x2.load_lane(f64*, f64x2, lane) -> f64x2` | `v128.load8_lane` … `v128.load64_lane` | The vector with one lane replaced by an element read from memory. |
| `store_lane` | `i8x16.store_lane(i8*, i8x16, lane) -> void`<br>`u8x16.store_lane(u8*, u8x16, lane) -> void`<br>`i16x8.store_lane(i16*, i16x8, lane) -> void`<br>`u16x8.store_lane(u16*, u16x8, lane) -> void`<br>`i32x4.store_lane(i32*, i32x4, lane) -> void`<br>`u32x4.store_lane(u32*, u32x4, lane) -> void`<br>`f32x4.store_lane(f32*, f32x4, lane) -> void`<br>`i64x2.store_lane(i64*, i64x2, lane) -> void`<br>`u64x2.store_lane(u64*, u64x2, lane) -> void`<br>`f64x2.store_lane(f64*, f64x2, lane) -> void` | `v128.store8_lane` … `v128.store64_lane` | Write one lane to memory. |
| `splat` | `i8x16.splat(i32) -> i8x16`<br>`u8x16.splat(u32) -> u8x16`<br>`i16x8.splat(i32) -> i16x8`<br>`u16x8.splat(u32) -> u16x8`<br>`i32x4.splat(i32) -> i32x4`<br>`u32x4.splat(u32) -> u32x4`<br>`f32x4.splat(f32) -> f32x4`<br>`i64x2.splat(i64) -> i64x2`<br>`u64x2.splat(u64) -> u64x2`<br>`f64x2.splat(f64) -> f64x2` | `T.splat`, or `v128.const` for a constant | Every lane has the value. For 8 and 16 bit lanes the argument is an `i32` or `u32` and its low bits are used. |
| `make` | `i8x16.make(i32, i32, i32, i32, i32, i32, i32, i32, i32, i32, i32, i32, i32, i32, i32, i32) -> i8x16`<br>`u8x16.make(u32, u32, u32, u32, u32, u32, u32, u32, u32, u32, u32, u32, u32, u32, u32, u32) -> u8x16`<br>`i16x8.make(i32, i32, i32, i32, i32, i32, i32, i32) -> i16x8`<br>`u16x8.make(u32, u32, u32, u32, u32, u32, u32, u32) -> u16x8`<br>`i32x4.make(i32, i32, i32, i32) -> i32x4`<br>`u32x4.make(u32, u32, u32, u32) -> u32x4`<br>`f32x4.make(f32, f32, f32, f32) -> f32x4`<br>`i64x2.make(i64, i64) -> i64x2`<br>`u64x2.make(u64, u64) -> u64x2`<br>`f64x2.make(f64, f64) -> f64x2` | `v128.const` + `T.replace_lane` | One argument for each lane, lane 0 first. Constant arguments cost nothing at run time. |
| `shuffle` | `i8x16.shuffle(i8x16, i8x16, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane) -> i8x16`<br>`u8x16.shuffle(u8x16, u8x16, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane, lane) -> u8x16`<br>`i16x8.shuffle(i16x8, i16x8, lane, lane, lane, lane, lane, lane, lane, lane) -> i16x8`<br>`u16x8.shuffle(u16x8, u16x8, lane, lane, lane, lane, lane, lane, lane, lane) -> u16x8`<br>`i32x4.shuffle(i32x4, i32x4, lane, lane, lane, lane) -> i32x4`<br>`u32x4.shuffle(u32x4, u32x4, lane, lane, lane, lane) -> u32x4`<br>`f32x4.shuffle(f32x4, f32x4, lane, lane, lane, lane) -> f32x4`<br>`i64x2.shuffle(i64x2, i64x2, lane, lane) -> i64x2`<br>`u64x2.shuffle(u64x2, u64x2, lane, lane) -> u64x2`<br>`f64x2.shuffle(f64x2, f64x2, lane, lane) -> f64x2` | `i8x16.shuffle` | Result lane i is the lane with the given constant number, counting the lanes of the first operand and then those of the second (0 to 2 × lanes − 1). |
| `reinterpret` | `v128.reinterpret(vector) -> v128`<br>`i8x16.reinterpret(vector) -> i8x16`<br>`u8x16.reinterpret(vector) -> u8x16`<br>`i16x8.reinterpret(vector) -> i16x8`<br>`u16x8.reinterpret(vector) -> u16x8`<br>`i32x4.reinterpret(vector) -> i32x4`<br>`u32x4.reinterpret(vector) -> u32x4`<br>`f32x4.reinterpret(vector) -> f32x4`<br>`i64x2.reinterpret(vector) -> i64x2`<br>`u64x2.reinterpret(vector) -> u64x2`<br>`f64x2.reinterpret(vector) -> f64x2` | none | The bits of any vector read as the name space type. Free at run time. |
| `bitselect` | `v128.bitselect(vector, vector, vector) -> vector` | `v128.bitselect` | `(a & mask) \| (b & ~mask)`. `a` and `b` have the same vector type, which is the type of the result; the mask is any vector. |
| `andnot` | `v128.andnot(vector, vector) -> vector` | `v128.andnot` | `a & ~b`. Both operands have the same vector type, which is the type of the result. |
| `any_true` | `v128.any_true(vector) -> i32` | `v128.any_true` | 1 when any bit is set, else 0. |
| `lane` | `i8x16.lane(i8x16, u32) -> i32`<br>`u8x16.lane(u8x16, u32) -> u32`<br>`i16x8.lane(i16x8, u32) -> i32`<br>`u16x8.lane(u16x8, u32) -> u32`<br>`i32x4.lane(i32x4, u32) -> i32`<br>`u32x4.lane(u32x4, u32) -> u32`<br>`f32x4.lane(f32x4, u32) -> f32`<br>`i64x2.lane(i64x2, u32) -> i64`<br>`u64x2.lane(u64x2, u32) -> u64`<br>`f64x2.lane(f64x2, u32) -> f64` | `T.extract_lane` for a constant number; else `i8x16.swizzle` + `T.extract_lane` (no memory access) | Read the lane whose number is computed at run time. The number is an `i32` or a `u32` (a literal is a `u32`) and is taken modulo the number of lanes, so it never traps. With a constant number it is exactly `v[number]`. |
| `reduce_add` | `i8x16.reduce_add(i8x16) -> i32`<br>`u8x16.reduce_add(u8x16) -> u32`<br>`i16x8.reduce_add(i16x8) -> i32`<br>`u16x8.reduce_add(u16x8) -> u32`<br>`i32x4.reduce_add(i32x4) -> i32`<br>`u32x4.reduce_add(u32x4) -> u32`<br>`f32x4.reduce_add(f32x4) -> f32`<br>`i64x2.reduce_add(i64x2) -> i64`<br>`u64x2.reduce_add(u64x2) -> u64`<br>`f64x2.reduce_add(f64x2) -> f64` | several | The sum of all lanes. 8 and 16 bit lanes are widened first, so their sum is exact; 32 and 64 bit integer lanes wrap. Real lanes are added in pairs, `(v[0] + v[1]) + (v[2] + v[3])`, which is not the order of a loop from lane 0. |
| `reduce_min` | `i8x16.reduce_min(i8x16) -> i32`<br>`u8x16.reduce_min(u8x16) -> u32`<br>`i16x8.reduce_min(i16x8) -> i32`<br>`u16x8.reduce_min(u16x8) -> u32`<br>`i32x4.reduce_min(i32x4) -> i32`<br>`u32x4.reduce_min(u32x4) -> u32`<br>`f32x4.reduce_min(f32x4) -> f32`<br>`i64x2.reduce_min(i64x2) -> i64`<br>`u64x2.reduce_min(u64x2) -> u64`<br>`f64x2.reduce_min(f64x2) -> f64` | several | The smallest lane, signed or unsigned by the lane type. Real lanes as `f32.min`: a NaN lane gives NaN, −0 is below +0. |
| `reduce_max` | `i8x16.reduce_max(i8x16) -> i32`<br>`u8x16.reduce_max(u8x16) -> u32`<br>`i16x8.reduce_max(i16x8) -> i32`<br>`u16x8.reduce_max(u16x8) -> u32`<br>`i32x4.reduce_max(i32x4) -> i32`<br>`u32x4.reduce_max(u32x4) -> u32`<br>`f32x4.reduce_max(f32x4) -> f32`<br>`i64x2.reduce_max(i64x2) -> i64`<br>`u64x2.reduce_max(u64x2) -> u64`<br>`f64x2.reduce_max(f64x2) -> f64` | several | The largest lane, as `reduce_min`. |
| `select` | `i8x16.select(i8x16, i8x16, i8x16) -> i8x16`<br>`u8x16.select(u8x16, u8x16, i8x16) -> u8x16`<br>`i16x8.select(i16x8, i16x8, i16x8) -> i16x8`<br>`u16x8.select(u16x8, u16x8, i16x8) -> u16x8`<br>`i32x4.select(i32x4, i32x4, i32x4) -> i32x4`<br>`u32x4.select(u32x4, u32x4, i32x4) -> u32x4`<br>`f32x4.select(f32x4, f32x4, i32x4) -> f32x4`<br>`i64x2.select(i64x2, i64x2, i64x2) -> i64x2`<br>`u64x2.select(u64x2, u64x2, i64x2) -> u64x2`<br>`f64x2.select(f64x2, f64x2, i64x2) -> f64x2` | `v128.bitselect` | `T.select(whenTrue, whenFalse, mask)`: for every bit, the bit of `whenTrue` where the bit of `mask` is 1, else the bit of `whenFalse`. The mask has the type that a comparison of two `T` gives. Both operands are evaluated. |

### Vector instructions

| Name | Signatures | Instruction | Meaning |
| --- | --- | --- | --- |
| `abs` | `i8x16.abs(i8x16) -> i8x16`<br>`i16x8.abs(i16x8) -> i16x8`<br>`i32x4.abs(i32x4) -> i32x4`<br>`i64x2.abs(i64x2) -> i64x2`<br>`f32x4.abs(f32x4) -> f32x4`<br>`f64x2.abs(f64x2) -> f64x2` | `i8x16.abs` `i16x8.abs` `i32x4.abs` `i64x2.abs` `f32x4.abs` `f64x2.abs` | Lane-wise absolute value. |
| `neg` | `i8x16.neg(i8x16) -> i8x16`<br>`i16x8.neg(i16x8) -> i16x8`<br>`i32x4.neg(i32x4) -> i32x4`<br>`i64x2.neg(i64x2) -> i64x2`<br>`f32x4.neg(f32x4) -> f32x4`<br>`f64x2.neg(f64x2) -> f64x2` | `i8x16.neg` `i16x8.neg` `i32x4.neg` `i64x2.neg` `f32x4.neg` `f64x2.neg` | Lane-wise negation. Same as prefix `-`. |
| `popcnt` | `i8x16.popcnt(i8x16) -> i8x16`<br>`u8x16.popcnt(u8x16) -> u8x16` | `i8x16.popcnt` | Number of one bits in each 8 bit lane. |
| `sqrt` | `f32x4.sqrt(f32x4) -> f32x4`<br>`f64x2.sqrt(f64x2) -> f64x2` | `f32x4.sqrt` `f64x2.sqrt` | Lane-wise square root. |
| `ceil` | `f32x4.ceil(f32x4) -> f32x4`<br>`f64x2.ceil(f64x2) -> f64x2` | `f32x4.ceil` `f64x2.ceil` | Lane-wise round toward +∞. |
| `floor` | `f32x4.floor(f32x4) -> f32x4`<br>`f64x2.floor(f64x2) -> f64x2` | `f32x4.floor` `f64x2.floor` | Lane-wise round toward −∞. |
| `trunc` | `f32x4.trunc(f32x4) -> f32x4`<br>`f64x2.trunc(f64x2) -> f64x2` | `f32x4.trunc` `f64x2.trunc` | Lane-wise round toward zero. |
| `nearest` | `f32x4.nearest(f32x4) -> f32x4`<br>`f64x2.nearest(f64x2) -> f64x2` | `f32x4.nearest` `f64x2.nearest` | Lane-wise round to nearest, ties to even. |
| `add_sat` | `i8x16.add_sat(i8x16, i8x16) -> i8x16`<br>`u8x16.add_sat(u8x16, u8x16) -> u8x16`<br>`i16x8.add_sat(i16x8, i16x8) -> i16x8`<br>`u16x8.add_sat(u16x8, u16x8) -> u16x8` | `i8x16.add_sat_s` `i8x16.add_sat_u` `i16x8.add_sat_s` `i16x8.add_sat_u` | Saturating addition: the result is clamped to the range of the lane. |
| `sub_sat` | `i8x16.sub_sat(i8x16, i8x16) -> i8x16`<br>`u8x16.sub_sat(u8x16, u8x16) -> u8x16`<br>`i16x8.sub_sat(i16x8, i16x8) -> i16x8`<br>`u16x8.sub_sat(u16x8, u16x8) -> u16x8` | `i8x16.sub_sat_s` `i8x16.sub_sat_u` `i16x8.sub_sat_s` `i16x8.sub_sat_u` | Saturating subtraction. |
| `min` | `i8x16.min(i8x16, i8x16) -> i8x16`<br>`u8x16.min(u8x16, u8x16) -> u8x16`<br>`i16x8.min(i16x8, i16x8) -> i16x8`<br>`u16x8.min(u16x8, u16x8) -> u16x8`<br>`i32x4.min(i32x4, i32x4) -> i32x4`<br>`u32x4.min(u32x4, u32x4) -> u32x4`<br>`f32x4.min(f32x4, f32x4) -> f32x4`<br>`f64x2.min(f64x2, f64x2) -> f64x2` | `i8x16.min_s` `i8x16.min_u` `i16x8.min_s` `i16x8.min_u` `i32x4.min_s` `i32x4.min_u` `f32x4.min` `f64x2.min` | Lane-wise minimum (signed or unsigned by the name space; reals as scalar `min`). |
| `max` | `i8x16.max(i8x16, i8x16) -> i8x16`<br>`u8x16.max(u8x16, u8x16) -> u8x16`<br>`i16x8.max(i16x8, i16x8) -> i16x8`<br>`u16x8.max(u16x8, u16x8) -> u16x8`<br>`i32x4.max(i32x4, i32x4) -> i32x4`<br>`u32x4.max(u32x4, u32x4) -> u32x4`<br>`f32x4.max(f32x4, f32x4) -> f32x4`<br>`f64x2.max(f64x2, f64x2) -> f64x2` | `i8x16.max_s` `i8x16.max_u` `i16x8.max_s` `i16x8.max_u` `i32x4.max_s` `i32x4.max_u` `f32x4.max` `f64x2.max` | Lane-wise maximum. |
| `pmin` | `f32x4.pmin(f32x4, f32x4) -> f32x4`<br>`f64x2.pmin(f64x2, f64x2) -> f64x2` | `f32x4.pmin` `f64x2.pmin` | `b < a ? b : a` per lane (the C++ `std::min`; NaN and ±0 are not treated specially). |
| `pmax` | `f32x4.pmax(f32x4, f32x4) -> f32x4`<br>`f64x2.pmax(f64x2, f64x2) -> f64x2` | `f32x4.pmax` `f64x2.pmax` | `a < b ? b : a` per lane. |
| `avgr` | `u8x16.avgr(u8x16, u8x16) -> u8x16`<br>`u16x8.avgr(u16x8, u16x8) -> u16x8` | `i8x16.avgr_u` `i16x8.avgr_u` | Rounding average `(a + b + 1) >> 1` without overflow. |
| `q15mulr_sat` | `i16x8.q15mulr_sat(i16x8, i16x8) -> i16x8` | `i16x8.q15mulr_sat_s` | Q15 fixed point multiply: saturate((a × b + 0x4000) >> 15). |
| `swizzle` | `i8x16.swizzle(i8x16, i8x16) -> i8x16`<br>`u8x16.swizzle(u8x16, u8x16) -> u8x16` | `i8x16.swizzle` | Result byte i is `a[b[i]]`, or 0 when `b[i]` ≥ 16. |
| `all_true` | `i8x16.all_true(i8x16) -> i32`<br>`u8x16.all_true(u8x16) -> i32`<br>`i16x8.all_true(i16x8) -> i32`<br>`u16x8.all_true(u16x8) -> i32`<br>`i32x4.all_true(i32x4) -> i32`<br>`u32x4.all_true(u32x4) -> i32`<br>`i64x2.all_true(i64x2) -> i32`<br>`u64x2.all_true(u64x2) -> i32` | `i8x16.all_true` `i16x8.all_true` `i32x4.all_true` `i64x2.all_true` | 1 when every lane is non-zero, else 0. |
| `bitmask` | `i8x16.bitmask(i8x16) -> u32`<br>`u8x16.bitmask(u8x16) -> u32`<br>`i16x8.bitmask(i16x8) -> u32`<br>`u16x8.bitmask(u16x8) -> u32`<br>`i32x4.bitmask(i32x4) -> u32`<br>`u32x4.bitmask(u32x4) -> u32`<br>`i64x2.bitmask(i64x2) -> u32`<br>`u64x2.bitmask(u64x2) -> u32` | `i8x16.bitmask` `i16x8.bitmask` `i32x4.bitmask` `i64x2.bitmask` | The top bit of every lane, lane 0 in bit 0. |
| `extend_low` | `i16x8.extend_low(i8x16) -> i16x8`<br>`u16x8.extend_low(u8x16) -> u16x8`<br>`i32x4.extend_low(i16x8) -> i32x4`<br>`u32x4.extend_low(u16x8) -> u32x4`<br>`i64x2.extend_low(i32x4) -> i64x2`<br>`u64x2.extend_low(u32x4) -> u64x2` | `i16x8.extend_low_i8x16_s` `i16x8.extend_low_i8x16_u` `i32x4.extend_low_i16x8_s` `i32x4.extend_low_i16x8_u` `i64x2.extend_low_i32x4_s` `i64x2.extend_low_i32x4_u` | Widen the low half of the lanes of the operand (sign or zero extension by the name space). |
| `extend_high` | `i16x8.extend_high(i8x16) -> i16x8`<br>`u16x8.extend_high(u8x16) -> u16x8`<br>`i32x4.extend_high(i16x8) -> i32x4`<br>`u32x4.extend_high(u16x8) -> u32x4`<br>`i64x2.extend_high(i32x4) -> i64x2`<br>`u64x2.extend_high(u32x4) -> u64x2` | `i16x8.extend_high_i8x16_s` `i16x8.extend_high_i8x16_u` `i32x4.extend_high_i16x8_s` `i32x4.extend_high_i16x8_u` `i64x2.extend_high_i32x4_s` `i64x2.extend_high_i32x4_u` | Widen the high half of the lanes of the operand. |
| `extadd_pairwise` | `i16x8.extadd_pairwise(i8x16) -> i16x8`<br>`u16x8.extadd_pairwise(u8x16) -> u16x8`<br>`i32x4.extadd_pairwise(i16x8) -> i32x4`<br>`u32x4.extadd_pairwise(u16x8) -> u32x4` | `i16x8.extadd_pairwise_i8x16_s` `i16x8.extadd_pairwise_i8x16_u` `i32x4.extadd_pairwise_i16x8_s` `i32x4.extadd_pairwise_i16x8_u` | Widen the lanes and add neighbouring pairs. |
| `promote_low` | `f64x2.promote_low(f32x4) -> f64x2` | `f64x2.promote_low_f32x4` | Convert the two low f32 lanes to f64. |
| `demote_zero` | `f32x4.demote_zero(f64x2) -> f32x4` | `f32x4.demote_f64x2_zero` | Convert the two f64 lanes to f32; the two high lanes are 0. |
| `trunc_sat_zero` | `i32x4.trunc_sat_zero(f64x2) -> i32x4`<br>`u32x4.trunc_sat_zero(f64x2) -> u32x4` | `i32x4.trunc_sat_f64x2_s_zero` `i32x4.trunc_sat_f64x2_u_zero` | Convert the two f64 lanes to saturated 32 bit integers; the two high lanes are 0. |
| `convert_low` | `f64x2.convert_low(i32x4) -> f64x2`<br>`f64x2.convert_low(u32x4) -> f64x2` | `f64x2.convert_low_i32x4_s` `f64x2.convert_low_i32x4_u` | Convert the two low 32 bit integer lanes to f64 (signed or unsigned by the operand type). |
| `narrow` | `i8x16.narrow(i16x8, i16x8) -> i8x16`<br>`u8x16.narrow(i16x8, i16x8) -> u8x16`<br>`i16x8.narrow(i32x4, i32x4) -> i16x8`<br>`u16x8.narrow(i32x4, i32x4) -> u16x8` | `i8x16.narrow_i16x8_s` `i8x16.narrow_i16x8_u` `i16x8.narrow_i32x4_s` `i16x8.narrow_i32x4_u` | Halve the lane width with saturation; the lanes of `a` come first, then those of `b`. The operands are always signed lanes; the name space picks signed or unsigned saturation. |
| `extmul_low` | `i16x8.extmul_low(i8x16, i8x16) -> i16x8`<br>`u16x8.extmul_low(u8x16, u8x16) -> u16x8`<br>`i32x4.extmul_low(i16x8, i16x8) -> i32x4`<br>`u32x4.extmul_low(u16x8, u16x8) -> u32x4`<br>`i64x2.extmul_low(i32x4, i32x4) -> i64x2`<br>`u64x2.extmul_low(u32x4, u32x4) -> u64x2` | `i16x8.extmul_low_i8x16_s` `i16x8.extmul_low_i8x16_u` `i32x4.extmul_low_i16x8_s` `i32x4.extmul_low_i16x8_u` `i64x2.extmul_low_i32x4_s` `i64x2.extmul_low_i32x4_u` | Widening multiply of the low halves of the operands. |
| `extmul_high` | `i16x8.extmul_high(i8x16, i8x16) -> i16x8`<br>`u16x8.extmul_high(u8x16, u8x16) -> u16x8`<br>`i32x4.extmul_high(i16x8, i16x8) -> i32x4`<br>`u32x4.extmul_high(u16x8, u16x8) -> u32x4`<br>`i64x2.extmul_high(i32x4, i32x4) -> i64x2`<br>`u64x2.extmul_high(u32x4, u32x4) -> u64x2` | `i16x8.extmul_high_i8x16_s` `i16x8.extmul_high_i8x16_u` `i32x4.extmul_high_i16x8_s` `i32x4.extmul_high_i16x8_u` `i64x2.extmul_high_i32x4_s` `i64x2.extmul_high_i32x4_u` | Widening multiply of the high halves of the operands. |
| `dot` | `i32x4.dot(i16x8, i16x8) -> i32x4` | `i32x4.dot_i16x8_s` | Multiply 16 bit lanes to 32 bits and add neighbouring pairs. |

### Relaxed SIMD

These need the feature `relaxed-simd` (`--feature relaxed-simd` on the command line,
`Options.RelaxedSimd` in the Go API). Without it they are the error B0231. Their results may
differ between engines for the inputs named below.

| Name | Signatures | Instruction | Meaning |
| --- | --- | --- | --- |
| `relaxed_swizzle` | `i8x16.relaxed_swizzle(i8x16, i8x16) -> i8x16`<br>`u8x16.relaxed_swizzle(u8x16, u8x16) -> u8x16` | `i8x16.relaxed_swizzle` | `swizzle`; the result for an index ≥ 16 depends on the engine. |
| `relaxed_trunc` | `i32x4.relaxed_trunc(f32x4) -> i32x4`<br>`u32x4.relaxed_trunc(f32x4) -> u32x4` | `i32x4.relaxed_trunc_f32x4_s` `i32x4.relaxed_trunc_f32x4_u` | f32x4 → 32 bit integers; out-of-range lanes and NaN depend on the engine. |
| `relaxed_trunc_zero` | `i32x4.relaxed_trunc_zero(f64x2) -> i32x4`<br>`u32x4.relaxed_trunc_zero(f64x2) -> u32x4` | `i32x4.relaxed_trunc_f64x2_s_zero` `i32x4.relaxed_trunc_f64x2_u_zero` | f64x2 → 32 bit integers in the low lanes; out-of-range lanes and NaN depend on the engine. |
| `relaxed_madd` | `f32x4.relaxed_madd(f32x4, f32x4, f32x4) -> f32x4`<br>`f64x2.relaxed_madd(f64x2, f64x2, f64x2) -> f64x2` | `f32x4.relaxed_madd` `f64x2.relaxed_madd` | `a * b + c`, fused or not depending on the engine. |
| `relaxed_nmadd` | `f32x4.relaxed_nmadd(f32x4, f32x4, f32x4) -> f32x4`<br>`f64x2.relaxed_nmadd(f64x2, f64x2, f64x2) -> f64x2` | `f32x4.relaxed_nmadd` `f64x2.relaxed_nmadd` | `-(a * b) + c`, fused or not depending on the engine. |
| `relaxed_laneselect` | `i8x16.relaxed_laneselect(i8x16, i8x16, i8x16) -> i8x16`<br>`u8x16.relaxed_laneselect(u8x16, u8x16, i8x16) -> u8x16`<br>`i16x8.relaxed_laneselect(i16x8, i16x8, i16x8) -> i16x8`<br>`u16x8.relaxed_laneselect(u16x8, u16x8, i16x8) -> u16x8`<br>`i32x4.relaxed_laneselect(i32x4, i32x4, i32x4) -> i32x4`<br>`u32x4.relaxed_laneselect(u32x4, u32x4, i32x4) -> u32x4`<br>`f32x4.relaxed_laneselect(f32x4, f32x4, i32x4) -> f32x4`<br>`i64x2.relaxed_laneselect(i64x2, i64x2, i64x2) -> i64x2`<br>`u64x2.relaxed_laneselect(u64x2, u64x2, i64x2) -> u64x2`<br>`f64x2.relaxed_laneselect(f64x2, f64x2, i64x2) -> f64x2` | `i8x16.relaxed_laneselect` `i16x8.relaxed_laneselect` `i32x4.relaxed_laneselect` `i64x2.relaxed_laneselect` | Like `v128.bitselect(a, b, mask)` when every mask lane is all ones or all zeros; otherwise the engine may select by the top bit of the lane. |
| `relaxed_min` | `f32x4.relaxed_min(f32x4, f32x4) -> f32x4`<br>`f64x2.relaxed_min(f64x2, f64x2) -> f64x2` | `f32x4.relaxed_min` `f64x2.relaxed_min` | `min`; the result for NaN and ±0 depends on the engine. |
| `relaxed_max` | `f32x4.relaxed_max(f32x4, f32x4) -> f32x4`<br>`f64x2.relaxed_max(f64x2, f64x2) -> f64x2` | `f32x4.relaxed_max` `f64x2.relaxed_max` | `max`; the result for NaN and ±0 depends on the engine. |
| `relaxed_q15mulr` | `i16x8.relaxed_q15mulr(i16x8, i16x8) -> i16x8` | `i16x8.relaxed_q15mulr_s` | `q15mulr_sat`; the result for −32768 × −32768 depends on the engine. |
| `relaxed_dot` | `i16x8.relaxed_dot(i8x16, i8x16) -> i16x8` | `i16x8.relaxed_dot_i8x16_i7x16_s` | Multiply 8 bit lanes (the second operand is taken as 7 bit) and add neighbouring pairs to 16 bits. |
| `relaxed_dot_add` | `i32x4.relaxed_dot_add(i8x16, i8x16, i32x4) -> i32x4` | `i32x4.relaxed_dot_i8x16_i7x16_add_s` | The same products added in groups of four to the 32 bit lanes of the third operand. |

<!-- builtins:end -->

```bokki error=B0231
f32x4 multiplyAdd(f32x4 a, f32x4 b, f32x4 c) {
    return f32x4.relaxed_madd(a, b, c);
}
```

```text diagnostic
error[B0231]: 'f32x4.relaxed_madd' is a relaxed SIMD instruction, and relaxed SIMD is not turned on
help: turn it on with --feature relaxed-simd; its results may differ between engines
```

```bokki feature=relaxed-simd
f32x4 multiplyAdd(f32x4 a, f32x4 b, f32x4 c) {
    return f32x4.relaxed_madd(a, b, c);
}
```

A WebAssembly instruction that is an operator in bokki has no built-in name: there is no
`i32.add`, `f32x4.mul`, `i32x4.eq`, `i32.eqz`, `f32x4.extract_lane` or `i32x4.trunc_sat`. Use
the operator, the index `v[2]` or `cast`.

## 11. Constant expressions

A constant expression is computed by the compiler. It is required for the value of a `const`,
the initial value of a global variable, the elements of a list, the length of an array and a
lane number.

Allowed: literals, constants (also `module.NAME` of an imported module), `size(T)`,
`cast(T, …)` between numbers and pointers, `null`, `true`, `false`, and the operators applied
to these.

Not allowed: any call, also of a built-in such as `f32.sqrt`; any variable; vectors; the value
of a function in a `const` or in the length of an array (the initial value of a global of a
function type and the elements of its list are names of functions).

**Constant is not the same as "known to the compiler".** The compiler computes more at compile
time than the language calls a constant expression: the result of a built-in call with literal
arguments (`u32.min(300, 400)`), `memory.heap()`, the address of a global, the `.length` of
a string literal, `a && b` whose left side decides. Such a value behaves exactly as a value
computed at run time: stored into a `u8` or `u16` place it is truncated (the range check
B0208 applies to constant expressions only), and a division by it compiles and traps at run
time (B0223 applies to constant expressions only).

- Integer arithmetic wraps exactly as at run time. Division or remainder by zero is the error
  B0223.
- Real arithmetic follows IEEE 754: `1.0 / 0.0` is infinity, `0.0 / 0.0` is NaN.
- Constants may refer to each other in any order, but not in a cycle (B0407).

```bokki
const u32 PAGE = 65536;
const u32 PAGES = 4;
const u32 BYTES = PAGE * PAGES;
const f64 INFINITY = 1.0 / 0.0;
const u32 ELEMENT = size(f64);

f64[BYTES / ELEMENT / 1024] table;

export u32 tableBytes() {
    return size(f64[BYTES / ELEMENT / 1024]);
}
```

```bokki error=B0222
const f32 ROOT_TWO = f32.sqrt(2.0);

export f32 rootTwo() {
    return ROOT_TWO;
}
```

```text diagnostic
error[B0222]: a constant expression cannot call a function
help: only literals, constants, size and cast are allowed
```

## 12. Names and scopes

- **Top level.** Every name of a file — constants, globals, structures, function types,
  functions and the names of imports — is visible in the whole file, before and after its
  declaration. A name is defined once per file (B0401).
- **Parameters** are visible in the whole body of their function.
- **Local variables** are visible from the end of their declaration statement to the end of the
  block that declares them (B0408 after that). The initial value of a declaration does not see
  the variable being declared.
- **The same name again in a block that lies next to it** is allowed, also with another type:
  two loops one after the other can both declare `i32 index` in their bodies, and an `if` and
  its `else` can both declare `u32 length`.
- **No shadowing between local scopes.** Declaring a name while a parameter or a variable of the
  same block or of an enclosing block with that name is still visible is the error B0401.
- **Hiding names of the file.** A parameter or a local variable may have the name of a function,
  a global variable, a constant or an import of the file. It hides that meaning: a parameter in
  the whole body, a variable from the end of its declaration to the end of its block — so
  `u32 length = length(values);` still calls the function `length`. After the block the name
  means the declaration of the file again.
- **Types cannot be hidden.** A parameter or a variable cannot have the name of a structure or of
  a function type of the file (B0410).
- **Reserved names** cannot be declared (section 2). Field names live in their structure and
  only cannot be keywords.
- **Convention:** variables and functions `camelCase`, structures and function types
  `PascalCase`, constants `UPPER_SNAKE`.

```bokki run
import text "text.bokki";

u32 total = 5;

u32 length(u32 value) { return value + 1; }

export u32 scopes(u8[] text) {                 // the parameter hides the import 'text'
    u32 length = length(text.length);          // the initial value still calls the function
    u32 sum = 0;
    {
        u32 index = 1;
        sum += index;
    }
    {
        u64 index = 2;                         // the same name in the next block, another type
        sum += cast(u32, index);
    }
    if (length > 3) {
        u32 total = length;                    // hides the global up to the end of this block
        sum += total;
    } else {
        u32 total = 100;
        sum += total;
    }
    return sum + total;                        // the global again: 5
}
```

```js check
assert.strictEqual(exports.scopes(1024, 3), 1 + 2 + 4 + 5);
assert.strictEqual(exports.scopes(1024, 1), 1 + 2 + 100 + 5);
```

An inner block cannot declare a name that is still visible from outside it:

```bokki error=B0401
export i32 twoLoops(i32 count) {
    i32 total = 0;
    i32 index = 0;
    {
        i32 index = count;
        total += index;
    }
    return total + index;
}
```

```text diagnostic
error[B0401]: 'index' is declared twice in the function 'twoLoops'
help: the earlier variable or parameter is still visible here; only blocks that lie next to each other can use the same name
```

Give the inner variable another name, or assign to the outer one. After the inner block has
ended its names are free again.

```bokki error=B0410
struct Total { u32 value; }

export u32 add(u32 Total) {
    return Total + 1;
}
```

```text diagnostic
error[B0410]: the parameter 'Total' has the name of a type of the file
help: the name of a type cannot be hidden; choose another name
```

## 13. Modules, imports and exports

### Importing another file

`import name "path";` makes the exported declarations of another `.bokki` file available as
`name.member`: functions, constants, global variables, structures and function types
(`name.Type`). Only declarations marked `export` are visible from outside their file.

```bokki file=geometry.bokki
export struct Point {
    f32 x;
    f32 y;
}

export const u32 CORNERS = 4;

export u32 calls = 0;

export f32 lengthSquared(Point point) {
    calls += 1;
    return point.x * point.x + point.y * point.y;
}

f32 notVisibleOutside() {
    return 0.0;
}
```

```bokki run
import geometry "geometry.bokki";

export f32 diagonal() {
    geometry.Point corner = geometry.Point.make(3.0, 4.0);
    return geometry.lengthSquared(corner) + cast(f32, geometry.CORNERS + geometry.calls);
}
```

```js check
assert.strictEqual(exports.diagonal(), 25 + 4 + 1);
assert.deepStrictEqual(Object.keys(exports).sort(), ['diagonal', 'memory']);
```

**Resolution.** The path in the string is looked for, in this order:

1. relative to the folder of the importing file (an absolute path is used as it is),
2. in each `--library` folder, in the order given,
3. among the standard modules inside the compiler (`allocator.bokki`, `text.bokki`, `math.bokki`, …;
   see [standard-library.md](standard-library.md)).

A file `heap.bokki` beside the importing file therefore hides the standard `heap.bokki`.

The importing file itself is skipped in this search: a file named `bytes.bokki` that writes
`import bytes "bytes.bokki";` gets the standard module, not itself. Only when nothing else has
that name does the import lead to the file itself (which is legal, like any cycle).

- A file is read once, however many files import it. Files may import each other in a cycle.
- Everything is compiled into **one** WebAssembly module. There is no linking step.
- Global variables of a module exist once in the program.
- The import name is a top-level name of the importing file.

```bokki error=B0404
import geometry "geometry.bokki";

export f32 hidden() {
    return geometry.notVisibleOutside();
}
```

```text diagnostic
error[B0404]: 'notVisibleOutside' is not exported by the module 'geometry'
help: write export in front of its declaration
```

### What the WebAssembly module exports

- `memory`, always.
- `table`, the function table, exactly when the program uses a function value
  ([section 17](#17-function-types-and-function-values)). A program without function values has
  no table.
- `stack_pointer`, a mutable `i32` global, exactly when at least one function of the output
  keeps something on the stack ([section 14](#14-memory)). The host uses it to put the stack
  back after a trap ([javascript-host.md](javascript-host.md#8-traps)).
- Every function marked `export` in the **entry file** — the file given to the compiler.

An exported function cannot be named `table` or `stack_pointer` in a module that makes that
export (B0411).

Nothing else: `export` on a function of an imported file, or on a structure, function type,
constant or global of any file, only makes the declaration visible to other bokki files. To let the host
read a global, export a function that returns it or its address.

Only what is reachable from the exported functions of the entry file is in the output:
unreachable functions, global variables, string literals and host imports are left out.

### Host imports

`import name "module" { prototypes }` declares functions the host provides. The string is the
WebAssembly import module name, and each prototype's name is the import field name. Only
functions can be imported.

```bokki run
import console "env" {
    void log(u8[] message);
    f64 now();
    i32 add(i32 left, i32 right);
}

export i32 run() {
    console.log("started");
    return console.add(40, 2);
}
```

```js imports
{ env: {
    log: (address, length) => { globalThis.lastLog = [address, length]; },
    now: () => Date.now(),
    add: (left, right) => left + right,
} }
```

```js check
assert.strictEqual(exports.run(), 42);
const [address, length] = globalThis.lastLog;
const text = new TextDecoder().decode(new Uint8Array(exports.memory.buffer, address, length));
assert.strictEqual(text, 'started');
// 'now' is declared but never called, so the module does not import it
assert.deepStrictEqual(WebAssembly.Module.imports(compiled).map((entry) => entry.name).sort(), ['add', 'log']);
```

Two import blocks may name the same host module. A host function that is not called from
reachable code is not imported by the module.

### Types at the module boundary

This applies to the parameters and results of exported functions and of host functions.

| bokki type | WebAssembly | In JavaScript |
| --- | --- | --- |
| `i32` | `i32` | Number |
| `u32`, any pointer | `i32` | Number. Results arrive **signed**: write `value >>> 0` |
| `i64`, `u64` | `i64` | BigInt. `u64` results arrive signed: `BigInt.asUintN(64, value)` |
| `f32`, `f64` | `f32`, `f64` | Number |
| slice `T[]` | two `i32` | As a parameter: two arguments, address then length. As a result: an array `[address, length]` |
| value structure | one value per scalar field, in order | As a parameter: one argument per field. As a result: an array |
| function type | `i32` | Number: the index of the function in `exports.table`; 0 is `null`. `exports.table.get(index)` is a callable function |
| vector types, structures that contain a vector | – | Cannot cross the boundary: error B0229 |
| arrays, structures with array fields, small integers | – | Cannot be parameters or results at all; pass a pointer |

```bokki run
struct Extent {
    u32 width;
    u32 height;
}

u8[16] letters = {104, 101, 108, 108, 111};

export u8[] tail(u8[] text, u32 start) {
    return slice(text.address + start, text.length - start);
}

export Extent double(Extent extent) {
    return Extent.make(extent.width * 2, extent.height * 2);
}

export u8* lettersAddress() { return letters; }
export u64 big() { return 0xFFFFFFFFFFFFFFFF; }
export u32 high() { return 4000000000; }
```

```js check
const address = exports.lettersAddress();
assert.deepStrictEqual(exports.tail(address, 5, 2), [address + 2, 3]);   // u8[] is (address, length)
assert.deepStrictEqual(exports.double(3, 4), [6, 8]);
assert.strictEqual(exports.big(), -1n);
assert.strictEqual(BigInt.asUintN(64, exports.big()), 0xFFFFFFFFFFFFFFFFn);
assert.strictEqual(exports.high(), -294967296);
assert.strictEqual(exports.high() >>> 0, 4000000000);
```

```bokki error=B0229
export f32x4 twice(f32x4 value) {
    return value + value;
}
```

```text diagnostic
error[B0229]: the result of the exported function 'twice' has the vector type f32x4
error[B0229]: the parameter 'value' of the exported function 'twice' has the vector type f32x4
help: a vector cannot cross the boundary of the module; pass a pointer to it or its lanes
```

## 14. Memory

A module has one linear memory, exported as `memory`. Addresses are 32 bit. From address 0
upward:

| Region | Addresses | Contents |
| --- | --- | --- |
| Guard | 0 – 15 | Never used, so that `null` points at no object. Reading `*null` does **not** trap; it reads these bytes. |
| Stack | 16 – (stack size − 1) | Grows downward from the top. Holds local arrays, local structures with array fields, and locals and parameters whose address is taken. Everything else is in WebAssembly locals, not in memory. |
| Static data | from the stack size, rounded up to 16 | String literals (identical contents are stored once), then global arrays and structures and globals whose address is taken. Other globals are WebAssembly globals. |
| Heap | from `memory.heap()` to the end of memory | Not managed by the language. `memory.heap()` is the first multiple of 16 after the static data. |

The stack size is 65,536 bytes by default (`--stack-size`, 1 to 1,073,741,824, the 16 guard
bytes included). With the default, static data starts at address 65536.

**Alignment of globals.** A global in memory starts at a multiple of the alignment of its type:
1 for `u8`, 4 for `i32` or `f32`, 8 for `f64`, 16 for vectors. In addition, **a global array
of 16 bytes or more always starts at a multiple of 16**, whatever its elements are: `u8[1024]
buffer;` and `f32[4] weights;` can be read and written with aligned vector instructions and
handed to the host as aligned typed arrays without a `v128[N]` declaration. The gap in front of
such an array is at most 15 bytes of memory and nothing in the file. A global array shorter
than 16 bytes, a global structure, a field inside a structure and a local array get the
alignment of their type only: a `u8[8]` can start at any address. `allocator.allocate` also
returns multiples of 16. (Vector loads and stores never require alignment.) A global array
without a list costs no bytes in the file, whatever its size; the memory starts as zero.

**Lifetime.** A pointer or slice to a local array, or to a local whose address was taken, is
valid until the function returns. Returning it, or storing it in a global, leaves a pointer
into stack memory that later calls overwrite. The compiler reports the returns that show it by
themselves as the **error B0234**: `return &local;`, `return &local.field;`,
`return &localArray[i];`, `return localArray;` and `return slice(localArray, n);` (also in
parentheses and inside `cast`), for a local variable and for a parameter.
It also tracks unambiguous local aliases, pointer arithmetic and slice construction.
A caller-owned pointer may be returned. Ambiguous branches, field and global
assignments and indirect memory writes can escape detection. Return data through a buffer of the caller, a
global or allocated memory.

```bokki run
u8[3] odd;                                         // shorter than 16 bytes: any address
v128[4] storage;                                   // 64 bytes at a multiple of 16

export u8* oddBuffer() { return odd; }             // the name of an array is the pointer
export u8* alignedBuffer() { return cast(u8*, storage); }
```

```js check
assert.strictEqual(exports.alignedBuffer() % 16, 0);
assert.ok(exports.oddBuffer() >= 65536);
```

**Memory size.** The initial size is the smallest number of 64 KiB pages that holds the stack
and the static data (`--memory-pages` sets a larger one). A module without static data has
exactly one page with the default stack, so `memory.heap()` equals the size of the memory and
the heap is empty until the memory grows. `memory.grow(pages)` adds pages;
`--memory-limit` sets a maximum number of pages, beyond which `memory.grow` returns −1.
The modules `allocator` (allocate and release single blocks) and `heap` (a bump allocator) of
the [standard library](standard-library.md) hand out this memory and grow it when needed.

**Stack frames.** A function that has something on the stack takes a frame when it is entered:
a multiple of 32 bytes. Before it takes the frame it checks that the frame fits; when it does
not, the function executes `unreachable` — a **stack overflow always traps** and never
overwrites other memory. Functions without a frame make no check and use no stack memory; deep
recursion in such functions is limited only by the call stack of the engine. A frame larger
than the whole stack is the compile error B0503.

After any trap the stack pointer of the instance is not restored: the frames of the calls
that the trap ended stay taken. A module with frames exports its stack pointer as the global
`stack_pointer`; a host that goes on using the instance saves its value before a call and
writes it back when the call traps, or it discards the instance
([javascript-host.md](javascript-host.md#8-traps)).

```bokki run stack-size=4096
export u8* heapStart() { return memory.heap(); }
export u32 pages() { return memory.size(); }

export u32 localAddress() {
    u32[4] local;
    local[0] = 1;
    return cast(u32, local);
}

export i32 deep(i32 depth) {
    u8[256] pad;                      // forces a frame of 256 bytes
    pad[0] = 1;
    if (depth == 0) {
        return 0;
    }
    return deep(depth - 1) + cast(i32, pad[0]);
}
```

```js check
assert.strictEqual(exports.heapStart(), 4096);       // no static data: the heap starts after the stack
assert.strictEqual(exports.pages(), 1);
const address = exports.localAddress();
assert.ok(address >= 16 && address < 4096);
assert.strictEqual(exports.deep(10), 10);
assert.throws(() => exports.deep(100), WebAssembly.RuntimeError);   // 100 frames do not fit in 4096 bytes
```

## 15. Strings

There is no string type. A string literal is a `u8[]`: its bytes are UTF-8 in static data,
with **no terminating zero**, and `.length` counts bytes, not characters.

| Task | How |
| --- | --- |
| One byte | `text[i]`, a `u32` |
| Part of a string | `slice(text.address + start, count)`; nothing is copied |
| A `u8*` | `text.address` (also directly on a literal: `"abc".address`) |
| Compare, search, parse, format | the modules `text` and `bytes` ([standard-library.md](standard-library.md)) |
| Zero-terminated strings | write `"abc\0"` and pass `.address` |

String literals are read-only by convention only: nothing stops a program from writing through
`.address`, and identical literals share their bytes.

```bokki run
const u8[] WORD = "héllo";

export u32 byteLength() { return WORD.length; }
export u32 secondByte() { return WORD[1]; }

export u32 countByte(u8[] text, u32 wanted) {
    u32 count = 0;
    u32 index = 0;
    while (index < text.length) {
        if (text[index] == wanted) {
            count += 1;
        }
        index += 1;
    }
    return count;
}

export u32 countL() { return countByte(WORD, 'l'); }
```

```js check
assert.strictEqual(exports.byteLength(), 6);          // é is two bytes
assert.strictEqual(exports.secondByte(), 0xC3);
assert.strictEqual(exports.countL(), 2);
```

A string literal is not a `u8*`:

```bokki error=B0204
export u8* name() {
    u8* text = "bokki";
    return text;
}
```

```text diagnostic
error[B0204]: the assigned value has type u8[], expected u8*
```

Write `u8* text = "bokki".address;` or keep the slice.

## 16. Vectors (SIMD)

Every vector is one WebAssembly `v128`: 128 bits. The lane type only tells the compiler which
instruction an operator means.

| Lanes | Signed | Unsigned | Real | Element in memory | Type of one lane when read |
| --- | --- | --- | --- | --- | --- |
| 16 × 8 bit | `i8x16` | `u8x16` | – | `i8` / `u8` | `i32` / `u32` |
| 8 × 16 bit | `i16x8` | `u16x8` | – | `i16` / `u16` | `i32` / `u32` |
| 4 × 32 bit | `i32x4` | `u32x4` | `f32x4` | `i32` / `u32` / `f32` | the same |
| 2 × 64 bit | `i64x2` | `u64x2` | `f64x2` | `i64` / `u64` / `f64` | the same |

`v128` is 128 bits without an interpretation; it has no operators and no lanes.

A module that uses a vector type needs an engine with WebAssembly SIMD. Vectors are not
constant expressions: there are no `const` vectors, and a global vector starts as zero.
Vectors, and structures that contain one, cannot be parameters or results of exported functions
or host functions (B0229); pass a pointer.

**`min`/`max` or `pmin`/`pmax`.** `f32x4.min`, `f32x4.max` and the `f64x2` forms follow IEEE
754: a NaN in either operand gives NaN, and −0 is below +0. x86 processors have no instruction
that does this, so an engine emits a sequence of several instructions for each. `pmin` and
`pmax` are the plain `b < a ? b : a` and `a < b ? b : a` and compile to one instruction
(`minps`/`maxps`). In hot code where no NaN occurs, or where it does not matter which operand
a NaN picks, prefer `pmin`/`pmax`: one author measured a factor of 2 on a ray–box (BVH slab)
test on x86. On ARM the two forms cost the same. The results are the same when no operand is
NaN and the operands are not zeros of opposite sign. The compiler never replaces one form by
the other, not even with a constant operand. A clamp is
`f32x4.pmin(f32x4.pmax(value, lowest), highest)`.

### Operators

Both operands have the same lane type. A scalar and a vector do not combine; use `T.splat(x)`.

| Expression | Defined for |
| --- | --- |
| `a + b` `a - b` | every lane type |
| `a * b` | every lane type except the 8 bit ones |
| `a / b` | `f32x4` `f64x2` |
| `a & b` `a \| b` `a ^ b` `~a` | integer lane types |
| `a << n` `a >> n` | integer lane types; `n` is a `u32` scalar, every lane is shifted by it; `>>` is arithmetic or logical by the sign of the lane type |
| prefix `-` | signed integer lane types, `f32x4` `f64x2` |
| `==` `!=` | every lane type |
| `<` `<=` `>` `>=` | every lane type except `u64x2` |
| `v[n]` | read lane `n`; `n` is a constant expression |
| `v[n] = x;` `v[n] += x;` | write lane `n` |

A comparison gives a **mask**: the signed integer lane type of the same shape (`f32x4` →
`i32x4`, `u8x16` → `i8x16`, `f64x2` → `i64x2`), where every lane is all ones (−1) for true and
0 for false. A vector is not a condition: reduce it with `v128.any_true(mask)`,
`T.all_true(mask)` or `T.bitmask(mask)`. Select between two vectors with
`T.select(whenTrue, whenFalse, mask)` (typed: the mask must be the mask type of `T`) or with
`v128.bitselect(a, b, mask)` (any vector as mask). The number of the first lane for which a
comparison holds is `u32.ctz(T.bitmask(mask))`; it is 32 when no lane holds.

### From a vector to one number

| Expression | Gives |
| --- | --- |
| `v[2]` | Lane 2; the number is a constant expression. |
| `T.lane(v, index)` | The lane whose number is computed at run time, modulo the number of lanes. |
| `T.reduce_add(v)` | The sum of the lanes. For `f32x4`: `(v[0] + v[1]) + (v[2] + v[3])`. |
| `T.reduce_min(v)`, `T.reduce_max(v)` | The smallest and the largest lane. |

The result has the type of one lane when read (table above): `u8x16.reduce_add` gives a
`u32` and cannot overflow.

```bokki run
f32[8] samples = {1.5, -2.0, 8.0, 0.5, 3.0, 3.0, 3.0, 3.0};
u8[16] bytes = {200, 200, 200, 200, 1, 2, 3, 4, 0, 0, 0, 0, 0, 0, 0, 0};

export f32 sum() {
    f32x4 total = f32x4.splat(0.0);
    u32 index = 0;
    while (index + 4 <= 8) {
        total += f32x4.load(samples + index);
        index += 4;
    }
    return f32x4.reduce_add(total);
}

export f32 largest() { return f32x4.reduce_max(f32x4.load(samples)); }
export f32 smallest() { return f32x4.reduce_min(f32x4.load(samples)); }
export u32 sumOfBytes() { return u8x16.reduce_add(u8x16.load(bytes)); }
export f32 pick(u32 index) { return f32x4.lane(f32x4.load(samples), index); }

export f32 clampedBelow(f32 floor) {                   // every lane at least 'floor'
    f32x4 loaded = f32x4.load(samples);
    f32x4 lowest = f32x4.splat(floor);
    return f32x4.reduce_add(f32x4.select(lowest, loaded, loaded < lowest));
}

export u32 firstNegative() {
    return u32.ctz(i32x4.bitmask(f32x4.load(samples) < f32x4.splat(0.0)));
}
```

```js check
assert.strictEqual(exports.sum(), 20);
assert.strictEqual(exports.largest(), 8);
assert.strictEqual(exports.smallest(), -2);
assert.strictEqual(exports.sumOfBytes(), 810);            // exact: the bytes are widened first
assert.strictEqual(exports.pick(2), 8);
assert.strictEqual(exports.pick(6), 8);                   // 6 modulo 4 lanes
assert.strictEqual(exports.clampedBelow(1.0), 1.5 + 1 + 8 + 1);
assert.strictEqual(exports.firstNegative(), 1);
```

```bokki error=B0222
f32 lane(f32x4 vector, u32 index) {
    return vector[index];
}

export f32 second(f32* values) {
    return lane(f32x4.load(values), 1);
}
```

```text diagnostic
error[B0222]: the lane number is not a constant expression
help: the lane number in brackets is a constant; a lane whose number is computed is read with f32x4.lane(vector, index)
```

### `cast` between vectors

| From → to | What happens |
| --- | --- |
| `i32x4` / `u32x4` → `f32x4` | Lane-wise conversion, signed or unsigned by the source. |
| `f32x4` → `i32x4` / `u32x4` | Lane-wise truncation, saturating; NaN gives 0. |
| `v128` ↔ any lane type | The bits stay. |
| two lane types that differ only in sign (`i8x16` ↔ `u8x16`, …) | The bits stay. |
| anything else | Error B0207. Use `T.reinterpret(v)` for the bits, or `f64x2.convert_low`, `f64x2.promote_low`, `f32x4.demote_zero`, `T.trunc_sat_zero`, `T.extend_low`, `T.narrow` for values. |

### Example

```bokki run
f32[10] left = {1, 2, 3, 4, 5, 6, 7, 8, 9, 10};
f32[10] right = {1, 1, 1, 1, 2, 2, 2, 2, 3, 3};

f32 dot(f32* a, f32* b, u32 count) {
    f32x4 sum = f32x4.splat(0.0);
    u32 index = 0;
    while (index + 4 <= count) {
        sum += f32x4.load(a + index) * f32x4.load(b + index);
        index += 4;
    }
    f32 total = sum[0] + sum[1] + sum[2] + sum[3];
    while (index < count) {                    // the rest, one at a time
        total += a[index] * b[index];
        index += 1;
    }
    return total;
}

export f32 dotAll() { return dot(left, right, 10); }

export u32 countAbove(f32 limit) {
    f32x4 values = f32x4.load(left);
    i32x4 mask = values > f32x4.splat(limit);          // -1 where true
    return u32.popcnt(i32x4.bitmask(mask));
}

export f32 clampedSum(f32 limit) {
    f32x4 values = f32x4.load(left);
    f32x4 limits = f32x4.splat(limit);
    f32x4 clamped = v128.bitselect(limits, values, values > limits);
    clamped[0] += 100.0;
    return clamped[0] + clamped[1] + clamped[2] + clamped[3];
}

export f32 crossZ() {
    f32x4 a = f32x4.make(1.0, 0.0, 0.0, 0.0);
    f32x4 b = f32x4.make(0.0, 1.0, 0.0, 0.0);
    f32x4 aYzx = f32x4.shuffle(a, a, 1, 2, 0, 3);
    f32x4 bYzx = f32x4.shuffle(b, b, 1, 2, 0, 3);
    f32x4 c = a * bYzx - aYzx * b;
    f32x4 cross = f32x4.shuffle(c, c, 1, 2, 0, 3);
    return cross[2];
}
```

```js check
assert.strictEqual(exports.dotAll(), 10 + 52 + 57);
assert.strictEqual(exports.countAbove(2.5), 2);
assert.strictEqual(exports.clampedSum(2.5), 101 + 2 + 2.5 + 2.5);
assert.strictEqual(exports.crossZ(), 1);
```

```bokki error=B0203
f32x4 scale(f32x4 vector, f32 factor) {
    return vector * factor;
}
```

```text diagnostic
error[B0203]: the operands of '*' have different types: f32x4 and f32
help: a scalar and a vector do not combine; write f32x4.splat(…)
```

All vector built-ins are listed in [section 10](#10-built-in-functions).

## 17. Function types and function values

A function can be stored in a variable, passed as an argument, kept in a table or in a field of
a structure, and called through that value. This is what C does with function pointers. The
type of such a value is a **function type**, and it always has a name.

### Declaring a function type

```bokki
function i32 Binary(i32 left, i32 right);      // functions that take two i32 and give an i32
function void Visitor(u32 index, f32 value);   // no result
function u32 Walker(Walker next, u32 depth);   // may mention itself and later declarations
export function i32 Compare(u8* left, u8* right);   // visible to importing files

export u32 sizes() {
    return size(Binary) + size(Binary[4]);     // 4 + 16
}
```

- The form is `function result Name(parameters);` at the top level of a file: the word
  `function`, then what a function declaration has, then `;` instead of a body. Parameter names
  are required; they only document.
- `function` is not a keyword. It starts a function type only in this form, and can be used as
  an ordinary name elsewhere.
- Typing is **by name**: two function types with the same parameters and result are two
  different types. Convert between them with `cast`.
- A function type is a value type of 4 bytes, alignment 4. It can be the type of a local
  variable, a parameter, a result, a global variable, a field, an array element, a pointer
  target (`Binary*`) and a slice element (`Binary[]`). It cannot be the type of a `const`.
- A function type of another module is `module.Name`, when it is declared with `export`.

```bokki error=B0119
function i32 Binary(i32 left, i32 right) {
    return left + right;
}
```

```text diagnostic
error[B0119]: a function type has no body
help: end it with ';', or remove 'function' to define a function
```

### Function values

The value of a function is its **bare name**, written where a function type is expected: the
initial value of a variable, the right side of an assignment, an argument, the value of
`return`, the other side of `==` or `!=`, an element of a global list, or `cast(Type, name)`.
There is no `&` in front of it, and no `*` to call it.

- The function must have exactly the parameter types and the result type of the function type
  (B0233). Nothing is converted.
- `alias.name` is the value of an exported function of an imported file, and also of a **host
  function** of an import block.
- `null` is a value of every function type. A variable of a function type without an initial
  value is `null`.
- The only operators are `==` and `!=`, between two values of the same function type or with
  `null`. A function value is not a condition: write `callback != null`.
- A call is `value(arguments)`, where the value is **any expression** of a function type:
  `callback(a)`, `table[index](a)`, `object.field(a)`, `choose(kind)(a)`, `module.global(a)`.
  The callee is evaluated first, then the arguments from left to right.

```bokki run
function i32 Binary(i32 left, i32 right);

i32 add(i32 left, i32 right) { return left + right; }
i32 multiply(i32 left, i32 right) { return left * right; }

Binary current = add;                          // a global that holds a function

// A callback parameter: fold(values, count, start, operation).
i32 fold(i32* values, u32 count, i32 start, Binary operation) {
    u32 index = 0;
    while (index < count) {
        start = operation(start, values[index]);
        index += 1;
    }
    return start;
}

i32[4] numbers = {1, 2, 3, 4};

export i32 sum() { return fold(numbers, 4, 0, add); }
export i32 product() { return fold(numbers, 4, 1, multiply); }

export void useMultiply() { current = multiply; }
export i32 isAdd() { return current == add; }
export i32 withCurrent(i32 left, i32 right) {
    if (current == null) {
        return 0;
    }
    return current(left, right);
}

Binary choose(i32 wantsProduct) {              // a function value as a result
    if (wantsProduct != 0) {
        return multiply;
    }
    return add;
}

export i32 chosen(i32 wantsProduct) {
    return choose(wantsProduct)(6, 7);         // the callee is an expression
}
```

```js check
assert.strictEqual(exports.sum(), 10);
assert.strictEqual(exports.product(), 24);
assert.strictEqual(exports.isAdd(), 1);
assert.strictEqual(exports.withCurrent(6, 7), 13);
exports.useMultiply();
assert.strictEqual(exports.isAdd(), 0);
assert.strictEqual(exports.withCurrent(6, 7), 42);
assert.strictEqual(exports.chosen(0), 13);
assert.strictEqual(exports.chosen(1), 42);
```

A function whose signature differs from the function type is rejected at compile time, and a
function is a value only where a function type is expected:

```bokki error=B0233
function i32 Binary(i32 left, i32 right);

i32 negate(i32 value) { return 0 - value; }

export i32 run() {
    Binary operation = negate;
    return operation(1, 2);
}
```

```text diagnostic
error[B0233]: the function 'negate' is i32(i32), but the function type 'Binary' is i32(i32, i32)
help: a function value needs exactly the parameter types and the result type of its function type
```

```bokki error=B0228
i32 twice(i32 value) { return value * 2; }

export u32 numberOf() {
    return cast(u32, twice);
}
```

```text diagnostic
error[B0228]: the function 'twice' is not a value here: no function type is expected
help: call it with twice(…), or use it where a function type is expected: declare one with function …; and write for example cast(Type, twice)
```

```bokki error=B0206
function void Callback(i32 value);

export void notify(Callback callback, i32 value) {
    if (callback) {
        callback(value);
    }
}
```

```text diagnostic
error[B0206]: a condition has type i32, not Callback
help: compare with null: write callback != null
```

### A comparator: sorting in any order

The function that orders two elements is a parameter. The host gets function values from
exported functions and passes them back as plain numbers.

```bokki run
function i32 Before(i32 left, i32 right);      // true when left must come before right

i32 ascending(i32 left, i32 right) { return left < right; }
i32 descending(i32 left, i32 right) { return left > right; }
i32 byMagnitude(i32 left, i32 right) {
    return i32.select(left, 0 - left, left >= 0) < i32.select(right, 0 - right, right >= 0);
}

export void sort(i32* values, u32 count, Before before) {       // insertion sort
    u32 index = 1;
    while (index < count) {
        i32 value = values[index];
        u32 position = index;
        while (position > 0 && before(value, values[position - 1])) {
            values[position] = values[position - 1];
            position -= 1;
        }
        values[position] = value;
        index += 1;
    }
}

export Before orderAscending() { return ascending; }
export Before orderDescending() { return descending; }
export Before orderByMagnitude() { return byMagnitude; }

i32[8] scratch;
export i32* buffer() { return scratch; }
```

```js check
const address = exports.buffer() >>> 0;
const view = new Int32Array(exports.memory.buffer, address, 5);
const input = [3, -7, 1, -2, 5];
view.set(input);
exports.sort(address, 5, exports.orderAscending());
assert.deepStrictEqual([...view], [-7, -2, 1, 3, 5]);
view.set(input);
exports.sort(address, 5, exports.orderDescending());
assert.deepStrictEqual([...view], [5, 3, 1, -2, -7]);
view.set(input);
exports.sort(address, 5, exports.orderByMagnitude());
assert.deepStrictEqual([...view], [1, -2, 3, 5, -7]);
```

### A dispatch table

A global array of a function type is initialized with a list of function names. Missing
elements are `null`. Check the index yourself: an index outside the array reads other memory,
as for every array.

```bokki run
function i32 Handler(i32 accumulator, i32 operand);

i32 load(i32 accumulator, i32 operand) { return operand; }
i32 add(i32 accumulator, i32 operand) { return accumulator + operand; }
i32 multiply(i32 accumulator, i32 operand) { return accumulator * operand; }
i32 negate(i32 accumulator, i32 operand) { return 0 - accumulator; }

const u32 HANDLER_COUNT = 5;
Handler[HANDLER_COUNT] handlers = { load, add, multiply, negate };     // handlers[4] is null

// A program is pairs of bytes: operation code, operand.
export i32 run(u8* program, u32 pairCount) {
    i32 accumulator = 0;
    u32 index = 0;
    while (index < pairCount) {
        u32 code = program[index * 2];
        if (code >= HANDLER_COUNT) {
            return -1;                                     // not an operation
        }
        accumulator = handlers[code](accumulator, cast(i32, program[index * 2 + 1]));
        index += 1;
    }
    return accumulator;
}

u8[16] code;
export u8* codeBuffer() { return code; }
```

```js check
const address = exports.codeBuffer() >>> 0;
const bytes = new Uint8Array(exports.memory.buffer, address, 16);
bytes.set([0, 5, 1, 2, 2, 6, 3, 0]);                       // load 5, add 2, multiply 6, negate
assert.strictEqual(exports.run(address, 4), -42);
bytes.set([9, 0]);
assert.strictEqual(exports.run(address, 1), -1);           // the range check
bytes.set([4, 0]);
assert.throws(() => exports.run(address, 1), WebAssembly.RuntimeError);   // handlers[4] is null
```

### Callbacks in structures

A field can have a function type. `object.field(arguments)` calls the function the field holds;
it is an ordinary call and passes nothing implicitly, so a "method" takes the object as an
explicit parameter. A structure with such fields is still a value structure, and `Name.make`
takes function names for them.

```bokki run
function f32 Area(Shape* self);                // mentions Shape, which is declared below

struct Shape {
    Area area;                                 // the "virtual function"
    f32 width;
    f32 height;
}

f32 boxArea(Shape* self) { return self.width * self.height; }
f32 triangleArea(Shape* self) { return self.width * self.height * 0.5; }

Shape[2] shapes;

export f32 totalArea() {
    shapes[0] = Shape.make(boxArea, 2.0, 3.0);
    shapes[1].area = triangleArea;
    shapes[1].width = 4.0;
    shapes[1].height = 5.0;
    f32 total = 0.0;
    u32 index = 0;
    while (index < 2) {
        Shape* shape = &shapes[index];
        total += shape.area(shape);            // the object is passed explicitly
        index += 1;
    }
    return total;
}
```

```js check
assert.strictEqual(exports.totalArea(), 6 + 10);
```

### `null`, casts and traps

| Conversion | Meaning |
| --- | --- |
| `cast(u32, value)` | The number of the function: its index in the function table. `null` is 0. |
| `cast(Type, number)` with a `u32` | The function value with that number. |
| `cast(OtherType, value)` | The same number seen as another function type. |
| `cast(Type, name)` | The value of the function `name`; the same as writing `name` where `Type` is expected. |

A call through a function value is checked **at run time** by the WebAssembly engine, and
traps when

- the value is `null`,
- the function behind the value does not have exactly the signature of the function type the
  call is made through (possible only after a `cast`),
- the number is not a number of the table.

Nothing else is checked. As after every trap, the host restores the stack pointer or discards
the instance ([section 14](#14-memory)).

```bokki run
function i32 Unary(i32 value);
function f32 UnaryReal(f32 value);

i32 twice(i32 value) { return value * 2; }

export i32 callNull() {
    Unary nothing = null;
    return nothing(1);
}

export f32 callWrongType() {
    UnaryReal wrong = cast(UnaryReal, cast(Unary, twice));      // compiles: a cast is believed
    return wrong(1.0);
}

export u32 numberOfTwice() { return cast(u32, cast(Unary, twice)); }
export i32 callByNumber(u32 number, i32 value) { return cast(Unary, number)(value); }
```

```js check
assert.throws(() => exports.callNull(), WebAssembly.RuntimeError);
assert.throws(() => exports.callWrongType(), WebAssembly.RuntimeError);
const number = exports.numberOfTwice();
assert.ok(number >= 1);
assert.strictEqual(exports.callByNumber(number, 21), 42);
assert.throws(() => exports.callByNumber(0, 21), WebAssembly.RuntimeError);      // null
assert.throws(() => exports.callByNumber(1000, 21), WebAssembly.RuntimeError);   // no such function
```

### The function table and the host

- A function value is a `u32`: an index into the one function table of the module. Index 0 is
  `null` and never holds a function.
- The table holds exactly the functions whose value is taken somewhere in reachable code,
  numbered from 1: host functions first, then the functions of the program in the order of
  their declarations. The numbers are the same for every build of the same source; do not
  write them into the source — get them with `cast(u32, …)` or from an exported function.
- The table has a fixed size (the number of such functions plus one) and is exported as
  **`table`** whenever the program takes or calls a function value. A program without function
  values has no table, and its module is the same as before function types existed.
- At the module boundary a function type is a number
  ([Types at the module boundary](#types-at-the-module-boundary)). In JavaScript
  `exports.table.get(number)` is a function that can be called directly.
- The host cannot add its own functions to the table: it cannot grow, and a plain JavaScript
  function is not a table element. To let the program call the host through a function value,
  declare the function in an import block and use `alias.name` as the value.
- A function whose value is taken stays in the module even when it is never called directly.

```bokki run
import host "env" {
    void report(i32 value);
    void forEachOdd(Visitor visitor, i32 limit);       // the host calls the visitor back
}

function void Visitor(i32 value);

i32 total = 0;

void accumulate(i32 value) { total += value; }

export i32 sumOfOdd(i32 limit) {
    total = 0;
    host.forEachOdd(accumulate, limit);                // a function of the program for the host
    return total;
}

export void each(i32 count, Visitor visitor) {
    i32 index = 0;
    while (index < count) {
        visitor(index);
        index += 1;
    }
}

export Visitor reporter() { return host.report; }      // a host function as a value
```

```js imports
{ env: {
    report: (value) => { (globalThis.reported ??= []).push(value); },
    forEachOdd: (visitor, limit) => {
        const call = globalThis.moduleExports.table.get(visitor);       // number -> function
        for (let value = 1; value < limit; value += 2) { call(value); }
    },
} }
```

```js check
globalThis.moduleExports = exports;
assert.ok(exports.table instanceof WebAssembly.Table);
assert.strictEqual(exports.sumOfOdd(10), 1 + 3 + 5 + 7 + 9);
exports.each(3, exports.reporter());                   // pass the number back in
assert.deepStrictEqual(globalThis.reported, [0, 1, 2]);
assert.strictEqual(exports.table.get(0), null);
assert.throws(() => exports.table.grow(1));
```

## 18. Evaluation order

Evaluation is strictly left to right, and every operand is evaluated exactly once:

- the operands of a binary operator: left, then right;
- the arguments of a call, in order; when the callee is a value of a function type
  (`table[next()](argument())`) the callee is evaluated first, then the arguments;
- all three operands of `T.select(whenTrue, whenFalse, condition)`, in that order, always;
- in an assignment: the place on the left (its index and pointer expressions) first, then the
  value on the right;
- in a compound assignment the place is computed once;
- `&&` and `||` evaluate the right operand only when the left one does not decide the result.

```bokki run
import host "env" {
    i32 note(i32 tag);
}

i32[8] cells;

i32 sum3(i32 a, i32 b, i32 c) { return a + b + c; }

export void order() {
    cells[host.note(1)] = host.note(2) + host.note(3) * host.note(4);
    sum3(host.note(5), host.note(6), host.note(7));
    cells[host.note(0)] += host.note(1);
    i32 both = host.note(0) && host.note(9);       // 9 is not evaluated
    i32 either = host.note(1) || host.note(9);     // 9 is not evaluated
}
```

```js imports
{ env: { note: (tag) => { (globalThis.notes ??= []).push(tag); return tag; } } }
```

```js check
exports.order();
assert.deepStrictEqual(globalThis.notes, [1, 2, 3, 4, 5, 6, 7, 0, 1, 0, 1]);
```

## 19. Run-time behaviour

The table below describes default builds. [Checked access](deployment.md#checked-access) with `--safe` adds index and null checks. Default builds check stack overflow. Everything else is the
behaviour of the WebAssembly instruction. A **trap** stops the call and surfaces in JavaScript
as a `WebAssembly.RuntimeError`.

| Situation | What happens |
| --- | --- |
| Integer `+ - *` overflow, negating the smallest value | Wraps around (two's complement). Defined, not an error. |
| Integer `/` or `%` by zero | **Trap.** |
| Smallest signed integer `/ -1` | **Trap.** (`% -1` is 0.) |
| Shift count ≥ bit width, or negative | The count is taken modulo 32 or 64. |
| Real arithmetic: overflow, division by zero, invalid operation | Infinity or NaN. Never traps. |
| `cast` real → integer out of range or NaN | Saturates; NaN gives 0. Never traps. |
| Index outside an array or slice | **Not checked.** Reads or writes whatever is at that address: the neighbouring global, or on the stack the frame of the caller. The address is computed in 32 bits and wraps, for a global array as for a pointer: `array[-1]` is the element before the array. Traps only when the address is outside the whole memory. |
| Reading an element of an `uninitialized` local before writing it | An unspecified value. Never traps. |
| Reading or writing through `null` | **Not checked.** Address 0 is inside the memory: a read gives the guard bytes (zero unless something wrote there), a write changes them. A field far from the start of a structure reaches past the guard into the stack. |
| Reading or writing outside the memory (any byte of the access) | **Trap.** A trapped write stores nothing. |
| Pointer arithmetic overflow | Wraps around modulo 2³². |
| Unaligned pointer | Works; alignment is never required. |
| Stack overflow in functions that use stack memory | **Trap** (`unreachable`), before anything is overwritten. |
| Any trap, or an exception thrown by a host function, while functions with stack memory are running | Their frames are not given back: the stack stays lowered until the host writes the export `stack_pointer` back ([section 14](#14-memory)). After a stack overflow no function with a frame can run until then. |
| Unbounded recursion in functions that use no stack memory | The engine's own call stack limit: a `RangeError` in JavaScript engines, not a `RuntimeError`. |
| `unreachable()` | **Trap.** |
| Calling a function value that is `null` | **Trap.** |
| Calling a function value whose function has another signature than the function type (after a `cast`) | **Trap.** |
| Calling a function value that is not a number of the table (made with `cast` from a `u32`) | **Trap.** |
| `T.select(a, b, condition)` | Evaluates `a` and `b` both, whatever the condition; a trap in either happens. |
| `memory.copy` / `memory.fill` with a range outside the memory | **Trap**; nothing is copied or filled. A count of 0 is allowed up to the size of the memory and traps beyond it. |
| `T.lane(v, index)` with an index ≥ the number of lanes | The index is taken modulo the number of lanes. |
| Storing a value into a `u8`/`i8`/`u16`/`i16` place | The low bits are stored. (Only a constant expression outside the range is the compile error B0208.) |
| `memory.grow` that cannot grow (the limit of the module or 65,536 pages) | Returns −1 and changes nothing. No trap. |
| A local variable without an initial value | Zero, every time the declaration is reached. |
| A global without an initial value | Zero. |
| Using a variable of an imported module before any "initialization" | There is no initialization order: globals have their constant initial values from the start. |

```bokki run
i32[4] table = {1, 2, 3, 4};
i32 neighbour = 99;

export i32* neighbourAddress() { return &neighbour; }      // puts 'neighbour' in memory after 'table'
export i32 read(u32 index) { return table[index]; }
export i32 divide(i32 left, i32 right) { return left / right; }
export i32 readNull() {
    i32* nothing = null;
    return *nothing;
}
export i32 overflow(i32 value) { return value + 1; }
export i32 shift(i32 value, i32 count) { return value << count; }
export void stop() { unreachable(); }
```

```js check
exports.neighbourAddress();
assert.strictEqual(exports.read(4), 99);                    // out of bounds: reads the next global
assert.strictEqual(exports.read(0xFFFFFFFF), 0);            // wraps: the 4 bytes before the array
assert.throws(() => exports.read(0x10000000), WebAssembly.RuntimeError);   // outside the memory
assert.throws(() => exports.divide(1, 0), WebAssembly.RuntimeError);
assert.throws(() => exports.divide(-2147483648, -1), WebAssembly.RuntimeError);
assert.strictEqual(exports.readNull(), 0);                  // no trap
assert.strictEqual(exports.overflow(2147483647), -2147483648);
assert.strictEqual(exports.shift(1, 33), 2);
assert.throws(() => exports.stop(), WebAssembly.RuntimeError);
```

## 20. What the compiler does to your code

- **Constant folding.** Constant expressions and expressions of literals are computed at
  compile time.
- **Dead code removal.** Only functions reachable from the exported functions of the entry
  file are emitted, with the globals, strings and host imports they use. Importing a large
  module and calling one function costs that function and what it calls.
- **Automatic inlining.** A function is expanded at its calls when it is not recursive,
  contains no `while` or `for`, needs no stack frame, and its body is at most `--inline-limit` bytes of
  WebAssembly (default 64, counting a vector constant or shuffle mask as 2 bytes). The
  compiler favors small functions and calls in a `while` even if inlining adds bytes.
  At levels 1 and 2, `--shrink` also applies the estimated size test to these calls.
  This estimate includes repeated calls, the full size of SIMD immediates and whether
  the function still needs a separate body. For a private multi-value helper
  called only once, the estimate also credits the parameter and result type
  bytes that may disappear when the helper is removed.
- **Repeated shifts.** At levels 1 and 2, `--shrink` can share an index such
  as `i << 2` across several array accesses. The compiler uses at most one
  extra i32 local per function. It requires at least three matching shifts
  in straight-line code and stops reuse at a write to the index or a control
  boundary. Each memory access and bounds check stays in its original order.
  The size target is the raw Wasm file. Compressed size and speed can vary.
- **`inline` functions.** A function marked `inline` is expanded at every call, whatever its
  size and whether or not the module gets larger, as long as one expansion stays within 16,384
  bytes of WebAssembly. It may contain `while`, early `return` and assignments to its
  parameters. It cannot be recursive, directly or through other functions, and cannot need
  stack memory (a local array, a structure with an array, a variable whose address is taken):
  both are the error B0232. Mark the small function that a hot loop calls when the automatic
  rule leaves it as a call.
- For both kinds: a function exported by the entry file, or used as a function value, also
  keeps a body of its own. A call through a function value is never expanded.
  `--inline-limit 0` turns all inlining off, the marked functions included (the marker then
  has no effect). Inlining never changes behaviour or the order of evaluation.
- **Size optimizations** that do not change what the program computes (shorter encodings of
  constants, `local.tee`, branch-free `&&`/`||` for cheap operands without effects).
  `--optimize 0` turns them off.
- **Integer operations.** At levels 1 and 2, the compiler removes identities such as
  `x * 1` and reduces multiplication by a constant power of two on the right to a shift.
  For unsigned integers, division and remainder by these constants can use a right shift
  and a mask. Signed division still rounds toward zero.
- **Loops.** Experimental `--optimize 2` can move pure, non-trapping invariant expressions
  out of inner loops and use SIMD for unit-stride stores, including `d[i] *= a`. The
  compiler skips short constant bounds when the estimated work cannot cover the guards.
  The scalar loop handles remaining elements, possible cross-lane dependencies and failed
  bounds checks, including those in `--safe` mode. Use `--opt-report` to inspect individual
  decisions. A module containing SIMD instructions needs a SIMD-capable engine.

```bokki run
struct Particle { f32 x; f32 y; }

Particle[3] particles;

inline f32 lengthSquared(Particle* particle) {
    return particle.x * particle.x + particle.y * particle.y;
}

inline u32 digits(u32 value) {                 // a loop and an assigned parameter are allowed
    u32 count = 1;
    while (value >= 10) {
        value /= 10;
        count += 1;
    }
    return count;
}

export f32 farthest() {
    particles[1].x = 3.0;
    particles[1].y = 4.0;
    f32 best = 0.0;
    u32 index = 0;
    while (index < 3) {
        best = f32.max(best, lengthSquared(&particles[index]));
        index += 1;
    }
    return best;
}

export u32 digitsOf(u32 value) { return digits(value); }
```

```js check
assert.strictEqual(exports.farthest(), 25);
assert.strictEqual(exports.digitsOf(12345), 5);
```

```bokki error=B0232
inline u32 factorial(u32 value) {
    if (value < 2) {
        return 1;
    }
    return value * factorial(value - 1);
}

export u32 run() { return factorial(5); }
```

```text diagnostic
error[B0232]: the function 'factorial' is marked inline, but it calls itself, directly or through other functions
help: remove 'inline', or write the repetition with while
```

```bokki error=B0120
inline i32 counter = 0;

export i32 next() {
    counter += 1;
    return counter;
}
```

```text diagnostic
error[B0120]: 'inline' marks a function, but this declares a variable
help: remove 'inline'
```

The output is deterministic: the same input and options give the same bytes on every platform
and for every `--jobs` count.

## 21. Limits

| Limit | Value |
| --- | --- |
| Size of one source file | below 4 GiB |
| Nesting of parentheses, blocks, `if`, `while` and call arguments | 998 levels inside a function; an `else if` chain has at most 997 links (B0111) |
| Length of one chain: `a + a + …`, `&&`/`||`, `.member`, `[index]` | 3,999 operators: at most 4,000 expressions inside one another (B0111). Compute a part into a variable first. |
| One expansion of an `inline` function | 16,384 bytes of WebAssembly |
| Diagnostics reported for one file | 1,000; then B0504 says how many more there are |
| Length of a message or help line | 400 bytes; a longer one keeps its first 240 and last 120 bytes |
| `*` in a pointer type | 255 |
| Brackets in a type | one pair |
| Size of one array or structure, and of all static data | 2,147,483,632 bytes (B0502) |
| Stack size | 1 to 1,073,741,824 bytes |
| Memory | 65,536 pages (4 GiB); addresses are 32 bit |
| Integer literal | must fit in 64 bits (B0015) |

## 22. What does not exist

Each of these is a compile error. The dedicated diagnostics name the replacement.

| Not in the language | Write instead |
| --- | --- |
| `do … while` | `while` |
| `goto`, labels | `while`, `break`, `continue`, `return` |
| `++`, `--` | `+= 1`, `-= 1` |
| `a ? b : c` | `if` / `else`; `T.min` / `T.max`; `T.select(b, c, a)` when both values may be evaluated |
| the comma operator, several declarations in one statement | separate statements |
| `(T)x`, `T(x)` | `cast(T, x)` |
| `->` | `.` |
| `sizeof` | `size(T)`, with a type |
| `typedef`, `union`, bit-fields | the type itself, `reinterpret` or masks and shifts |
| the preprocessor (`#define`, `#include`, `#if`) | `const`, small functions, `import` |
| block comments | `//` |
| `static`, `extern`, `unsigned`, `volatile`, `register`, `const` on variables | nothing; file-private is the default, `export` makes visible; a `static` local is a global |
| `static inline`, `inline` on anything but a top-level function | `inline` directly in front of the result type of a top-level function, or nothing |
| `char`, `short`, `int`, `long`, `float`, `double`, `bool`, `size_t` | `i8`/`u8`, `i16`, `i32`, `i64`, `f32`, `f64`, `i32`, `u32` |
| `int (*f)(int)`, `&function`, `(*f)(x)` | a named function type `function i32 F(i32 x);`, the bare name of the function, `f(x)` |
| methods, closures, anonymous functions | functions that take the object as a parameter; a function value in a field; state passed explicitly |
| variadic functions, default arguments, overloading | one function per signature, with distinct names |
| arrays of arrays, arrays passed by value | one array with a computed index; a pointer or a slice |
| shadowing a local or a parameter in an inner block | distinct names (blocks next to each other may repeat a name) |
| `abs` of an unsigned integer | nothing: it is never negative (`i32.abs` and `i64.abs` exist) |
| assignment as an expression, an expression as a statement | separate statements |
| string concatenation, adjacent string literals | build bytes in a buffer |
| exceptions, garbage collection, threads | result values, the `allocator` and `heap` modules, the host |
| initial values for global vectors, local array lists | assignments in a function |

```bokki error=B0005
export i32 sum(i32 count) {
    i32 total = 0;
    for (i32 index = 0; index < count; index++) {
        total += index;
    }
    return total;
}
```

```text diagnostic
error[B0005]: the operator '++' does not exist
help: write += 1
```

```bokki
export i32 sum(i32 count) {
    i32 total = 0;
    i32 index = 0;
    while (index < count) {
        total += index;
        index += 1;
    }
    return total;
}
```
