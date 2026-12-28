package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
)

const functionValueProgram = `
export function i32 Comparator(i32 left, i32 right);
function void Handler(u32 value);
function u32 Step(u32 input);
function f32 Measure(Pair pair, f32 scale);
function u32 Walker(Walker next, u32 depth);
struct Pair { f32 first; f32 second; }
struct Entry { u32 key; Comparator compare; Handler handle; }
struct Machine { u32 state; Step[3] steps; }

i32 ascending(i32 left, i32 right) { return left - right; }
i32 descending(i32 left, i32 right) { return right - left; }
i32 tiny(i32 left, i32 right) { return left; }

export void sort(i32* data, u32 count, Comparator compare) {
    u32 i = 1;
    while (i < count) {
        i32 key = data[i];
        u32 j = i;
        while (j > 0 && compare(data[j - 1], key) > 0) { data[j] = data[j - 1]; j -= 1; }
        data[j] = key;
        i += 1;
    }
}
export void sortEither(i32* data, u32 count, i32 down) {
    Comparator chosen = ascending;
    if (down != 0) { chosen = descending; }
    sort(data, count, chosen);
}

u32 total = 0;
void add(u32 value) { total += value; }
void addTwice(u32 value) { total += value * 2; }
Handler[4] handlers = { add, addTwice, null, add };
Handler fallback = addTwice;
Handler unset;
export u32 dispatch(u32 which, u32 value) { handlers[which](value); return total; }
export u32 dispatchFallback(u32 value) { fallback(value); return total; }
export void callUnset() { unset(1); }
export void replace(u32 which, Handler handler) { handlers[which] = handler; }
export Handler handlerAt(u32 which) { return handlers[which]; }

u32 idle(u32 input) { if (input > 0) { return 1; } return 0; }
u32 running(u32 input) { if (input > 9) { return 2; } return 1; }
u32 done(u32 input) { return 2; }
Machine machine;
export void start() { machine.state = 0; machine.steps[0] = idle; machine.steps[1] = running; machine.steps[2] = done; }
export u32 feed(u32 input) {
    Machine* current = &machine;
    current.state = current.steps[current.state](input);
    return current.state;
}

export i32 throughStructure(i32 a, i32 b, i32 down) {
    Entry entry = Entry.make(7, ascending, add);
    if (down != 0) { entry.compare = descending; }
    entry.handle(entry.key);
    return entry.compare(a, b);
}
export i32 throughPointer(i32 a, i32 b) {
    Entry entry;
    Entry* pointer = &entry;
    pointer.compare = tiny;
    return pointer.compare(a, b) + entry.compare(b, a);
}

f32 weighted(Pair pair, f32 scale) { return (pair.first + pair.second) * scale; }
export f32 measure(f32 first, f32 second, f32 scale) {
    Measure measureWith = weighted;
    return measureWith(Pair.make(first, second), scale);
}

u32 descend(Walker next, u32 depth) { if (depth == 0) { return 0; } return next(next, depth - 1) + 1; }
export u32 walk(u32 depth) { return descend(descend, depth); }

export i32 same(Comparator left, Comparator right) { return left == right; }
export i32 isAscending(Comparator compare) { return compare == ascending; }
export i32 isSet(Comparator compare) { return compare != null; }
export Comparator pick(i32 down) { if (down != 0) { return descending; } return ascending; }
export u32 number(Comparator compare) { return cast(u32, compare); }
export i32 callNumber(u32 index, i32 a, i32 b) { return cast(Comparator, index)(a, b); }
export i32 callWrongType(i32 a, i32 b) { return cast(Comparator, cast(Handler, add))(a, b); }
export i32 callNull(i32 a) { Comparator compare = null; return compare(a, a); }
export i32 callTiny(i32 a, i32 b) { return tiny(a, b) + pick(0)(a, b); }

u32 order = 0;
Comparator noted(u32 mark) { order = order * 10 + mark; return ascending; }
i32 mark(i32 value) { order = order * 10 + cast(u32, value); return value; }
Comparator[1] slot = { ascending };
i32 swapSlot(i32 value) { slot[0] = descending; return value; }
export u32 calleeFirst() { order = 0; noted(1)(mark(2), mark(3)); return order; }
export i32 calleeReadFirst() { slot[0] = ascending; return slot[0](swapSlot(5), 3); }
export u32 totalNow() { return total; }
`

const functionValueScript = `
const memory = new Int32Array(exports.memory.buffer);
const fill = values => { memory.set(values, 20000); return 80000; };
const read = count => Array.from(memory.subarray(20000, 20000 + count));
const table = exports.table;
assert.ok(table instanceof WebAssembly.Table);
assert.strictEqual(table.get(0), null);

exports.sortEither(fill([5, -2, 9, 0, 3]), 5, 0);
assert.deepStrictEqual(read(5), [-2, 0, 3, 5, 9]);
exports.sortEither(fill([5, -2, 9, 0, 3]), 5, 1);
assert.deepStrictEqual(read(5), [9, 5, 3, 0, -2]);
const ascending = exports.pick(0), descending = exports.pick(1);
assert.notStrictEqual(ascending, 0);
assert.notStrictEqual(ascending, descending);
exports.sort(fill([4, 1, 3]), 3, descending);
assert.deepStrictEqual(read(3), [4, 3, 1]);
assert.strictEqual(table.get(ascending)(7, 2), 5);
assert.strictEqual(table.get(descending)(7, 2), -5);

assert.strictEqual(exports.dispatch(0, 5), 5);
assert.strictEqual(exports.dispatch(1, 5), 15);
assert.strictEqual(exports.dispatch(3, 1), 16);
assert.throws(() => exports.dispatch(2, 1), WebAssembly.RuntimeError);
assert.throws(() => exports.dispatch(4, 1), WebAssembly.RuntimeError);
assert.strictEqual(exports.dispatchFallback(2), 20);
assert.throws(() => exports.callUnset(), WebAssembly.RuntimeError);
exports.replace(2, exports.handlerAt(1));
assert.strictEqual(exports.dispatch(2, 10), 40);
assert.strictEqual(exports.handlerAt(0), exports.handlerAt(3));

exports.start();
assert.deepStrictEqual([0, 3, 5, 10, 0, 1].map(input => exports.feed(input)), [0, 1, 1, 2, 2, 2]);

assert.strictEqual(exports.throughStructure(8, 3, 0), 5);
assert.strictEqual(exports.throughStructure(8, 3, 1), -5);
assert.strictEqual(exports.totalNow(), 54);
assert.strictEqual(exports.throughPointer(8, 3), 11);
assert.strictEqual(exports.measure(1.5, 2.5, 2), 8);
assert.strictEqual(exports.walk(0), 0);
assert.strictEqual(exports.walk(50), 50);

assert.strictEqual(exports.same(ascending, ascending), 1);
assert.strictEqual(exports.same(ascending, descending), 0);
assert.strictEqual(exports.isAscending(ascending), 1);
assert.strictEqual(exports.isAscending(descending), 0);
assert.strictEqual(exports.isSet(0), 0);
assert.strictEqual(exports.isSet(descending), 1);
assert.strictEqual(exports.number(descending), descending);
assert.strictEqual(exports.callNumber(ascending, 9, 4), 5);
assert.throws(() => exports.callNumber(0, 9, 4), WebAssembly.RuntimeError);
assert.throws(() => exports.callNumber(1000, 9, 4), WebAssembly.RuntimeError);
assert.throws(() => exports.callWrongType(1, 2), WebAssembly.RuntimeError);
assert.throws(() => exports.callNull(1), WebAssembly.RuntimeError);
assert.strictEqual(exports.callTiny(9, 4), 9 + 5);
assert.strictEqual(exports.calleeFirst(), 123);
assert.strictEqual(exports.calleeReadFirst(), 2);
`

func TestFunctionValuesRun(test *testing.T) {
	test.Parallel()
	runProgram(test, functionValueProgram, functionValueScript)
}

// The module is the same for every number of workers, and its text form assembles to the same bytes.
func TestFunctionValuesAreDeterministic(test *testing.T) {
	test.Parallel()
	for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
		var first []byte
		for _, pool := range testPools() {
			module := compileModule(test, functionValueProgram, Options{InlineLimit: inlineLimit, Pool: pool})
			encoded := wasm.Encode(module, wasm.EncodeOptions{}, nil)
			if first == nil {
				first = encoded
				printed := wat.Print(module, nil)
				again, problems := wat.Assemble(printed, "printed.wat", nil)
				if len(problems) != 0 {
					test.Fatalf("the printed module does not assemble:\n%s", describeDiagnostics(problems))
				}
				if !bytes.Equal(wasm.Encode(again, wasm.EncodeOptions{}, nil), encoded) {
					test.Errorf("the printed module assembles to other bytes")
				}
				continue
			}
			if !bytes.Equal(first, encoded) {
				test.Errorf("the module differs between worker pools with the inline limit %d", inlineLimit)
			}
		}
	}
}

// The table holds exactly the functions whose address live code takes, after the empty element 0.
func TestFunctionTableHoldsOnlyLiveAddresses(test *testing.T) {
	test.Parallel()
	source := `
function u32 Step(u32 input);
u32 used(u32 input) { return input + 1; }
u32 onlyInDeadCode(u32 input) { return input + 2; }
u32 onlyInDeadGlobal(u32 input) { return input + 3; }
u32 inLiveGlobal(u32 input) { return input + 4; }
u32 onlyCalled(u32 input) { return input + 5; }
Step deadGlobal = onlyInDeadGlobal;
Step liveGlobal = inLiveGlobal;
u32 dead() { Step step = onlyInDeadCode; return step(1) + deadGlobal(1); }
export u32 run(u32 input) { Step step = used; return step(input) + liveGlobal(input) + onlyCalled(input); }
`
	for _, inlineLimit := range []uint32{0, defaultInlineLimit} {
		module := compileModule(test, source, Options{InlineLimit: inlineLimit})
		names := functionNames(module)
		for _, name := range names {
			if strings.HasPrefix(name, "onlyIn") || name == "dead" {
				test.Errorf("inline limit %d: the function %s is in the module", inlineLimit, name)
			}
		}
		if len(module.Tables) != 1 || module.Tables[0].Type.Limits.Minimum != 3 || module.Tables[0].Type.Limits.Maximum != 3 {
			test.Fatalf("inline limit %d: the table is %+v", inlineLimit, module.Tables)
		}
		element := module.Elements[0]
		if len(element.FunctionIndices) != 2 || module.Functions[element.FunctionIndices[0]].Identifier != "used" || module.Functions[element.FunctionIndices[1]].Identifier != "inLiveGlobal" {
			test.Errorf("inline limit %d: the elements are %v of %v", inlineLimit, element.FunctionIndices, names)
		}
	}
	plain := compileModule(test, `u32 one(u32 a) { return a; } export u32 run(u32 a) { return one(a); }`, Options{})
	if len(plain.Tables) != 0 || len(plain.Elements) != 0 || len(plain.Exports) != 2 {
		test.Errorf("a program without function values has a table: %+v %+v", plain.Tables, plain.Exports)
	}
	unused := compileModule(test, `function u32 Step(u32 input); export u32 run(Step step) { return step(1); }`, Options{})
	if len(unused.Tables) != 1 || unused.Tables[0].Type.Limits.Minimum != 1 || len(unused.Elements) != 0 {
		test.Errorf("a program that calls values and takes no address has the table %+v", unused.Tables)
	}
}

// A function whose address is taken stays in the module and is still inlined where it is called by name.
func TestAddressOfInlinedFunction(test *testing.T) {
	test.Parallel()
	source := `
function i32 Unary(i32 value);
i32 negate(i32 value) { return 0 - value; }
export i32 direct(i32 value) { return negate(value) + negate(value + 1); }
export Unary address() { return negate; }
export i32 through(Unary unary, i32 value) { return unary(value); }
`
	module := compileModule(test, source, Options{InlineLimit: defaultInlineLimit})
	if names := functionNames(module); !sameNames(names, "negate", "direct", "address", "through") {
		test.Errorf("the functions are %v", names)
	}
	for index := range module.Functions {
		if module.Functions[index].Identifier == "direct" && strings.Contains(listing(test, module.Functions[index].Code), "call") {
			test.Errorf("negate is not inlined into direct: %s", listing(test, module.Functions[index].Code))
		}
	}
	runProgram(test, source, `
assert.strictEqual(exports.direct(5), -11);
assert.strictEqual(exports.through(exports.address(), 5), -5);
assert.strictEqual(exports.table.get(exports.address())(9), -9);
`)
}

func TestFunctionValuesAcrossModules(test *testing.T) {
	test.Parallel()
	files := map[string]string{
		"order.bokki": `
export function i32 Comparator(i32 left, i32 right);
export i32 ascending(i32 left, i32 right) { return left - right; }
i32 hidden(i32 left, i32 right) { return 0; }
export Comparator standard = ascending;
export i32 largest(i32* data, u32 count, Comparator compare) {
    i32 best = data[0];
    u32 index = 1;
    while (index < count) { if (compare(data[index], best) > 0) { best = data[index]; } index += 1; }
    return best;
}`,
	}
	source := `
import order "order.bokki";
import host "env" { i32 hostCompare(i32 left, i32 right); void unused(); }
i32 descending(i32 left, i32 right) { return right - left; }
order.Comparator[3] choices = { order.ascending, descending, host.hostCompare };
export i32 largest(i32* data, u32 count, u32 choice) { return order.largest(data, count, choices[choice]); }
export i32 largestStandard(i32* data, u32 count) { return order.largest(data, count, order.standard); }
export i32 standardDirect(i32 a, i32 b) { return order.standard(a, b); }
export order.Comparator hostAddress() { order.Comparator compare = host.hostCompare; return compare; }
`
	options := Options{Path: "main.bokki", ReadFile: fileReader(files), MemoryPages: testMemoryPages}
	output := runProgramWith(test, source, options, `{ env: { hostCompare: (left, right) => Math.abs(left) - Math.abs(right), unused: () => {} } }`, `
new Int32Array(exports.memory.buffer).set([3, -8, 5, 1], 20000);
assert.strictEqual(exports.largest(80000, 4, 0), 5);
assert.strictEqual(exports.largest(80000, 4, 1), -8);
assert.strictEqual(exports.largest(80000, 4, 2), -8);
assert.strictEqual(exports.largestStandard(80000, 4), 5);
assert.strictEqual(exports.standardDirect(9, 2), 7);
assert.strictEqual(exports.table.get(exports.hostAddress())(-4, 1), 3);
assert.strictEqual(WebAssembly.Module.imports(compiled).length, 1);
`)
	if output != "" {
		test.Log(output)
	}
}

func TestFunctionValueCode(test *testing.T) {
	test.Parallel()
	prelude := "function i32 Binary(i32 left, i32 right); struct Holder { u32 key; Binary run; } Binary[4] table; i32 next() { table[0] = null; return 1; }\n"
	for _, item := range []struct{ source, want string }{
		{`export i32 f(Binary run, i32 a) { return run(a, 2); }`, "local.get 1; i32.const 2; local.get 0; call_indirect"},
		{`export i32 f(Holder* holder, i32 a) { return holder.run(a, 2); }`, "local.get 1; i32.const 2; local.get 0; i32.load offset=4; call_indirect"},
		{`export i32 f(u32 index, i32 a) { return table[index](a, 2); }`, "local.get 1; i32.const 2; local.get 0; i32.const 2; i32.shl; i32.const 65536; i32.add; i32.load; call_indirect"},
		{`export i32 f(u32 index, i32 a) { return table[index](next(), 2); }`, "local.get 0; i32.const 2; i32.shl; i32.const 65536; i32.add; i32.load; local.set 2; call 0; i32.const 2; local.get 2; call_indirect"},
		{`export i32 f(Binary run) { return run == null; }`, "local.get 0; i32.eqz"},
	} {
		module := compileModule(test, prelude+item.source, Options{})
		got := listing(test, module.Functions[len(module.Functions)-1].Code)
		if got != item.want {
			test.Errorf("%s\ngot  %s\nwant %s", item.source, got, item.want)
		}
	}
}

func TestFunctionValueDiagnostics(test *testing.T) {
	test.Parallel()
	prelude := `
function i32 Binary(i32 left, i32 right);
function i32 Other(i32 left, i32 right);
function void Plain();
i32 add(i32 left, i32 right) { return left + right; }
i32 single(i32 value) { return value; }
u32 wrongResult(i32 left, i32 right) { return 0; }
void nothing() { }
Binary global;
`
	for _, item := range []errorCase{
		{CodeFunctionSignature, `Binary b = ⟪single⟫;`},
		{CodeFunctionSignature, `Binary b = ⟪wrongResult⟫;`},
		{CodeFunctionSignature, `void f() { Plain p = ⟪add⟫; }`},
		{CodeNotAValue, `void f() { i32 x = ⟪add⟫; }`},
		{CodeNotAValue, `i32 f(Binary b) { return ⟪add⟫ == b; }`},
		{CodeNotAValue, `void f() { Binary b = ⟪Binary⟫; }`},
		{CodeTypeMismatch, `void f(Other o) { Binary b = ⟪o⟫; }`},
		{CodeOperandTypesDiffer, `i32 f(Other o, Binary b) { return ⟪o == b⟫; }`},
		{CodeOperatorType, `i32 f(Binary a, Binary b) { return ⟪a < b⟫; }`},
		{CodeOperatorType, `void f(Binary a) { ⟪a += 1;⟫ }`},
		{CodeConditionType, `void f(Binary a) { if (⟪a⟫) { } }`},
		{CodeArgumentCount, `i32 f(Binary b) { return ⟪b(1)⟫; }`},
		{CodeTypeMismatch, `i32 f(Binary b, f32 x) { return b(1, ⟪x⟫); }`},
		{CodeNotCallable, `i32 f(i32 b) { return ⟪b⟫(1, 2); }`},
		{CodeNotCallable, `i32 f(i32* b) { return ⟪b[0]⟫(1, 2); }`},
		{CodeNotCallable, `i32 f(i32 b) { return ⟪(b)⟫(1, 2); }`},
		{CodeInvalidCast, `i32 f(Binary b) { return ⟪cast(i32, b)⟫; }`},
		{CodeInvalidCast, `u8* f(Binary b) { return ⟪cast(u8*, b)⟫; }`},
		{CodeInvalidCast, `Binary f(f32 x) { return ⟪cast(Binary, x)⟫; }`},
		{CodeNotConstant, `const u32 N = cast(u32, cast(Binary, ⟪add⟫));`},
		{CodeTypeMisuse, `const ⟪Binary⟫ B = add;`},
		{CodeVoidValue, `i32 f(Plain p) { return ⟪p()⟫; }`},
		{CodeFunctionTypeWithBody, `function i32 Body(i32 a) ⟪{⟫ return a; }`},
		{CodeDuplicateName, `function void ⟪Binary⟫();`},
		{CodeShadowedName, `void f() { u32 ⟪Binary⟫ = 1; }`},
		{CodeReservedName, `function void ⟪size⟫();`},
		{CodeUnknownType, `function ⟪Missing⟫ Maker();`},
		{CodeNullWithoutPointer, `void f() { i32 x = ⟪null⟫; }`},
	} {
		item.source = prelude + item.source
		checkErrorCase(test, item, Options{})
	}
}

// The word "function" stays a name everywhere a function type cannot start.
func TestFunctionWordStaysAName(test *testing.T) {
	test.Parallel()
	runProgram(test, `
struct function { u32 value; }
function global;
function make(u32 value) { return function.make(value); }
export u32 run(u32 value) { global = make(value); u32 result = global.value; return result + value; }
`, `assert.strictEqual(exports.run(4), 8);`)
	runProgram(test, `
u32 function = 3;
export u32 run() { function += 1; return function; }
`, `assert.strictEqual(exports.run(), 4);`)
}
