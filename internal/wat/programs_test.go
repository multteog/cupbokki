package wat

// program is a realistic module with the script that proves a real engine runs it correctly.
type program struct {
	name     string
	source   string
	imports  string
	script   string
	expected string
}

func programs() []program {
	return []program{
		{
			name: "recursion",
			source: `(module
  (func $factorial (export "factorial") (param $n i64) (result i64)
    (if (result i64) (i64.le_s (local.get $n) (i64.const 1))
      (then (i64.const 1))
      (else (i64.mul (local.get $n) (call $factorial (i64.sub (local.get $n) (i64.const 1)))))))
  (func $fibonacci (export "fibonacci") (param i32) (result i32)
    local.get 0
    i32.const 2
    i32.lt_s
    if (result i32)
      local.get 0
    else
      local.get 0
      i32.const 1
      i32.sub
      call $fibonacci
      local.get 0
      i32.const 2
      i32.sub
      call $fibonacci
      i32.add
    end)
  ;; mutual recursion through a forward reference
  (func $even (export "even") (param i32) (result i32)
    (if (result i32) (i32.eqz (local.get 0))
      (then (i32.const 1))
      (else (call $odd (i32.sub (local.get 0) (i32.const 1))))))
  (func $odd (param i32) (result i32)
    (if (result i32) (i32.eqz (local.get 0))
      (then (i32.const 0))
      (else (call $even (i32.sub (local.get 0) (i32.const 1)))))))`,
			script:   `console.log([String(exports.factorial(20n)), exports.fibonacci(20), exports.even(10), exports.even(7)].join(' '));`,
			expected: "2432902008176640000 6765 1 0",
		},
		{
			name: "loops",
			source: `(module
  (func (export "sum") (param $n i32) (result i32)
    (local $i i32) (local $total i32)
    (block $done
      (loop $again
        (br_if $done (i32.gt_s (local.get $i) (local.get $n)))
        (local.set $total (i32.add (local.get $total) (local.get $i)))
        (local.set $i (i32.add (local.get $i) (i32.const 1)))
        (br $again)))
    (local.get $total))
  (func (export "classify") (param i32) (result i32)
    block $default
      block $two
        block $one
          block $zero
            local.get 0
            br_table $zero $one $two $default
          end $zero
          i32.const 100
          return
        end $one
        i32.const 101
        return
      end
      i32.const 102
      return
    end
    i32.const 199)
  (func (export "countdown") (param i32) (result i32)
    (local i32)
    loop $l (result i32)
      local.get 1
      local.get 0
      i32.add
      local.set 1
      local.get 0
      i32.const 1
      i32.sub
      local.tee 0
      br_if $l
      local.get 1
    end)
  (func (export "nested") (result i32)
    (local $count i32)
    (block $outer
      (loop $rows
        (block $inner
          (loop $columns
            (local.set $count (i32.add (local.get $count) (i32.const 1)))
            (br_if 1 (i32.eqz (i32.rem_u (local.get $count) (i32.const 3))))
            (br $columns)))
        (br_if $outer (i32.ge_u (local.get $count) (i32.const 9)))
        (br 0)))
    (local.get $count)))`,
			script:   `console.log([exports.sum(100), exports.classify(0), exports.classify(1), exports.classify(2), exports.classify(3), exports.classify(9), exports.countdown(4), exports.nested()].join(' '));`,
			expected: "5050 100 101 102 199 199 10 9",
		},
		{
			name: "memory and data",
			source: `(module
  (memory $m (export "memory") 1 4)
  (data (i32.const 16) "hello" "\00\01\ff")
  (data $second (offset (i32.const 0x100)) "\u{1F600}\t\"quoted\"")
  (func (export "byte") (param i32) (result i32) (i32.load8_u (local.get 0)))
  (func (export "signed") (param i32) (result i32) (i32.load8_s offset=16 (local.get 0)))
  (func (export "store") (param i32 i64)
    local.get 0 local.get 1 i64.store offset=8 align=4)
  (func (export "load") (param i32) (result i64)
    (i64.load offset=8 align=1 (local.get 0)))
  (func (export "grow") (result i32) (memory.grow (i32.const 1)) drop memory.size))`,
			script: `exports.store(64, 0x1122334455667788n);
const text = Array.from(new Uint8Array(exports.memory.buffer, 0x100, 13)).join(',');
console.log([exports.byte(16), exports.signed(7), exports.load(64).toString(16), exports.grow(), text].join(' '));`,
			expected: "104 -1 1122334455667788 2 240,159,152,128,9,34,113,117,111,116,101,100,34",
		},
		{
			name: "tables and call_indirect",
			source: `(module
  (type $binary (func (param i32 i32) (result i32)))
  (table $t 4 funcref)
  (elem (i32.const 0) $add $sub)
  (elem (table $t) (offset (i32.const 2)) func $mul)
  (func $add (type $binary) (i32.add (local.get 0) (local.get 1)))
  (func $sub (type $binary) (param i32 i32) (result i32) (i32.sub (local.get 0) (local.get 1)))
  (func $mul (param $a i32) (param $b i32) (result i32) (i32.mul (local.get $a) (local.get $b)))
  (func (export "apply") (param $which i32) (param i32 i32) (result i32)
    (call_indirect $t (type $binary) (local.get 1) (local.get 2) (local.get $which)))
  (func (export "applyInline") (param i32 i32 i32) (result i32)
    local.get 1 local.get 2 local.get 0
    call_indirect (param i32 i32) (result i32))
  (table $inline (export "inline") funcref (elem $mul $add)))`,
			script:   `console.log([exports.apply(0, 7, 3), exports.apply(1, 7, 3), exports.apply(2, 7, 3), exports.applyInline(2, 5, 5), exports.inline.length, exports.inline.get(0)(3, 4)].join(' '));`,
			expected: "10 4 21 25 2 12",
		},
		{
			name: "globals",
			source: `(module
  (import "env" "base" (global $base i32))
  (global $counter (mut i32) (i32.const 10))
  (global $big (export "big") i64 (i64.const -5))
  (global $pi f64 (f64.const 3.5))
  (global $fromImport i32 (global.get $base))
  (global (export "mutable") (mut f32) f32.const 1.5)
  (func (export "next") (result i32)
    (global.set $counter (i32.add (global.get $counter) (i32.const 1)))
    (global.get $counter))
  (func (export "sum") (result f64)
    (f64.add (global.get $pi) (f64.convert_i32_s (global.get $fromImport)))))`,
			imports:  `{env: {base: 40}}`,
			script:   `console.log([exports.next(), exports.next(), String(exports.big.value), exports.sum(), exports.mutable.value].join(' '));`,
			expected: "11 12 -5 43.5 1.5",
		},
		{
			name: "multiple values",
			source: `(module
  (func $divmod (export "divmod") (param i32 i32) (result i32 i32)
    (i32.div_u (local.get 0) (local.get 1))
    (i32.rem_u (local.get 0) (local.get 1)))
  (func (export "swapSub") (param i32 i32) (result i32)
    local.get 0 local.get 1
    block (param i32 i32) (result i32 i32)
      call $swap
    end
    i32.sub)
  (func $swap (param i32 i32) (result i32 i32) local.get 1 local.get 0)
  (func (export "sumOfDivmod") (param i32 i32) (result i32)
    (call $divmod (local.get 0) (local.get 1))
    i32.add)
  (func (export "pick") (param i32) (result i32)
    (i32.const 3) (i32.const 4)
    (if (param i32 i32) (result i32) (local.get 0)
      (then i32.add)
      (else i32.mul))))`,
			script:   `console.log([exports.divmod(17, 5).join(','), exports.swapSub(10, 3), exports.sumOfDivmod(17, 5), exports.pick(1), exports.pick(0)].join(' '));`,
			expected: "3,2 -7 5 7 12",
		},
		{
			name: "bulk memory",
			source: `(module
  (memory (export "memory") 1)
  (table $t 4 funcref)
  (data $passive "abcdef")
  (elem $functions func $one $two)
  (func $one (result i32) (i32.const 1))
  (func $two (result i32) (i32.const 2))
  (func (export "run") (result i32)
    (memory.fill (i32.const 0) (i32.const 0x2A) (i32.const 8))
    (memory.init $passive (i32.const 16) (i32.const 1) (i32.const 4))
    (data.drop $passive)
    (memory.copy (i32.const 32) (i32.const 16) (i32.const 4))
    (table.init $t $functions (i32.const 1) (i32.const 0) (i32.const 2))
    (elem.drop $functions)
    (table.copy $t $t (i32.const 0) (i32.const 2) (i32.const 1))
    (i32.add (call_indirect (result i32) (i32.const 0)) (i32.load8_u (i32.const 33)))))`,
			script:   `console.log([exports.run(), new Uint8Array(exports.memory.buffer)[7], new Uint8Array(exports.memory.buffer)[8]].join(' '));`,
			expected: "101 42 0",
		},
		{
			name: "simd",
			source: `(module
  (memory 1)
  (func (export "lanes") (result i32)
    (i32x4.extract_lane 2 (i32x4.add (v128.const i32x4 1 2 3 4) (v128.const i32x4 10 20 30 40))))
  (func (export "shuffle") (result i32)
    (i8x16.extract_lane_u 0
      (i8x16.shuffle 31 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0
        (v128.const i8x16 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15)
        (v128.const i16x8 0 0 0 0 0 0 0 0xAB00))))
  (func (export "float") (result f64)
    (f64x2.extract_lane 1 (f64x2.mul (v128.const f64x2 1.5 2.5) (v128.const f64x2 2 -4))))
  (func (export "floats") (result f32)
    (f32x4.extract_lane 3 (v128.const f32x4 0 1 -inf 0x1p-1)))
  (func (export "wide") (result i64)
    (i64x2.extract_lane 1 (v128.const i64x2 -1 0x7fff_ffff_ffff_ffff)))
  (func (export "stored") (result i32)
    (v128.store (i32.const 0) (v128.const i32x4 7 8 9 10))
    (i32x4.extract_lane 0 (v128.load32_splat offset=4 (i32.const 0))))
  (func (export "laneStore") (result i32)
    i32.const 64
    v128.const i8x16 -1 -2 -3 -4 -5 -6 -7 -8 -9 -10 -11 -12 -13 -14 -15 -16
    v128.store16_lane offset=2 align=1 3
    (i32.load16_u (i32.const 66))))`,
			script:   `console.log([exports.lanes(), exports.shuffle(), exports.float(), exports.floats(), String(exports.wide()), exports.stored(), exports.laneStore()].join(' '));`,
			expected: "33 171 -10 0.5 9223372036854775807 8 63737",
		},
		{
			name: "start function",
			source: `(module
  (global $ready (mut i32) (i32.const 0))
  (start $initialize)
  (func $initialize (global.set $ready (i32.const 77)))
  (func (export "ready") (result i32) (global.get $ready)))`,
			script:   `console.log(exports.ready());`,
			expected: "77",
		},
		{
			name: "imports",
			source: `(module
  (import "env" "log" (func $log (param i32)))
  (import "env" "add" (func $add (param f64 f64) (result f64)))
  (func $twice (import "env" "twice") (param i32) (result i32))
  (import "env" "memory" (memory 1))
  (import "env" "table" (table $table 2 funcref))
  (global $offset (import "env" "offset") i32)
  (func (export "run") (param i32) (result f64)
    (call $log (call $twice (local.get 0)))
    (i32.store (global.get $offset) (i32.const 0x01020304))
    (call $add (f64.const 0.25) (f64.convert_i32_u (table.size $table)))))`,
			imports: `(() => {
  globalThis.logged = [];
  globalThis.sharedMemory = new WebAssembly.Memory({initial: 1});
  return {env: {
    log: (value) => globalThis.logged.push(value),
    add: (left, right) => left + right,
    twice: (value) => value * 2,
    memory: globalThis.sharedMemory,
    table: new WebAssembly.Table({initial: 2, element: 'anyfunc'}),
    offset: 8,
  }};
})()`,
			script:   `const result = exports.run(21); console.log([result, globalThis.logged[0], new Uint8Array(globalThis.sharedMemory.buffer)[8]].join(' '));`,
			expected: "2.25 42 4",
		},
		{
			name: "reference types",
			source: `(module
  (table $refs 2 externref)
  (table $functions 1 funcref)
  (table $filled 3 funcref)
  (elem declare func $seven)
  (elem (table $filled) (offset (i32.const 0)) funcref (ref.func $seven) (item ref.null func) (item (ref.func $seven)))
  (func $seven (result i32) (i32.const 7))
  (func (export "isNull") (param externref) (result i32) (ref.is_null (local.get 0)))
  (func (export "nullFunction") (result i32) (ref.is_null (ref.null func)))
  (func (export "keep") (param externref) (result externref)
    (table.set $refs (i32.const 1) (local.get 0))
    (table.get $refs (i32.const 1)))
  (func (export "grow") (result i32)
    (drop (table.grow $refs (ref.null extern) (i32.const 3)))
    (table.fill $refs (i32.const 2) (ref.null extern) (i32.const 3))
    (table.size $refs))
  (func (export "viaReference") (result i32)
    (table.set $functions (i32.const 0) (ref.func $seven))
    (call_indirect $functions (result i32) (i32.const 0)))
  (func (export "filled") (result i32)
    (i32.add (ref.is_null (table.get $filled (i32.const 1))) (call_indirect $filled (result i32) (i32.const 2))))
  (func (export "choose") (param i32 externref externref) (result externref)
    (select (result externref) (local.get 1) (local.get 2) (local.get 0)))
  (func (export "plainSelect") (param i32) (result i32)
    (select (i32.const 10) (i32.const 20) (local.get 0))))`,
			script:   `console.log([exports.isNull(null), exports.isNull({}), exports.nullFunction(), exports.keep('x'), exports.grow(), exports.viaReference(), exports.filled(), exports.choose(1, 'a', 'b'), exports.plainSelect(0)].join(' '));`,
			expected: "1 0 1 x 5 7 8 a 20",
		},
		{
			name: "bare fields and comments",
			source: `;; a module may be written without the (module ...) wrapper
(; block comments (; nest ;) ;)
(func (export "answer") (result i32)
  i32.const 40 (; inline ;) i32.const 2 ;; to the end of the line
  i32.add)
(func (export "floats") (result f64)
  (f64.add (f64.promote_f32 (f32.const 0x1.8p1)) (f64.const 1e-1)))`,
			script:   `console.log([exports.answer(), exports.floats()].join(' '));`,
			expected: "42 3.1",
		},
	}
}
