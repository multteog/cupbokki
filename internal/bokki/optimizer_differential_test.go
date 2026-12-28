package bokki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
)

// The differential safety net of the size optimizations: random programs are compiled plainly
// and with every combination of the optimizations and inlining, and all of them have to return
// the same, call the imported function with the same values in the same order, and leave the
// same linear memory behind.

type randomVariable struct {
	name       string
	kind       string
	isReadOnly bool
}

type randomHelper struct {
	name       string
	parameters []string
	result     string
	// shape is the function type of the helper and pointer a global of that type that holds it.
	shape   string
	pointer string
}

// programWriter writes one random program. Everything follows from the seed.
type programWriter struct {
	state     uint64
	text      strings.Builder
	nameCount int
	variables []randomVariable
	helpers   []randomHelper
	loopDepth int
	result    string
	budget    int
	// reusedIsVisible is set inside a block that declares the names that blocks next to each
	// other share, one of which hides a global.
	reusedIsVisible bool
	// needsFrame is set when the function being written takes the address of a variable.
	needsFrame bool
}

const pairKind = "Pair"

var numberKinds = []string{"i32", "u32", "i64", "f32", "f64"}

func (writer *programWriter) below(limit int) int {
	writer.state ^= writer.state << 13
	writer.state ^= writer.state >> 7
	writer.state ^= writer.state << 17
	return int((writer.state >> 11) % uint64(limit))
}

func (writer *programWriter) oneOf(choices ...string) string {
	return choices[writer.below(len(choices))]
}

func (writer *programWriter) newName(stem string) string {
	writer.nameCount++
	return stem + unsignedText(uint64(writer.nameCount))
}

// anyVariable gives one of the visible variables, or one without a kind when there is none.
func (writer *programWriter) anyVariable() randomVariable {
	if len(writer.variables) == 0 {
		return randomVariable{isReadOnly: true}
	}
	// The variables declared last are read and written most, so that a fresh variable is used
	// while it still holds what its declaration gave it.
	if recent := 3; len(writer.variables) >= recent && writer.below(2) == 0 {
		return writer.variables[len(writer.variables)-1-writer.below(recent)]
	}
	return writer.variables[writer.below(len(writer.variables))]
}

func isRealKind(kind string) bool {
	return kind == "f32" || kind == "f64"
}

func (writer *programWriter) literal(kind string) string {
	if isRealKind(kind) {
		return writer.oneOf("0.0", "1.0", "2.0", "0.5", "0.1", "3.25", "100.0", "1.0e9", "7", "0.75", "65536.0", "8191.0", "8192.0", "1.0e-3")
	}
	if kind == "i64" {
		return writer.oneOf("0", "1", "2", "3", "7", "100", "65535", "4294967296", "1000000007")
	}
	return writer.oneOf("0", "1", "2", "3", "5", "7", "8", "31", "63", "64", "100", "255", "1000", "65536")
}

// leaf gives a variable, a global or, when allowed, a literal of the kind.
func (writer *programWriter) leaf(kind string, allowLiteral bool) (string, bool) {
	if kind == pairKind {
		for attempt := 0; attempt < 4; attempt++ {
			variable := writer.anyVariable()
			if variable.kind == pairKind {
				return variable.name, false
			}
		}
		return "Pair.make(" + writer.literal("i32") + ", " + writer.literal("f64") + ")", false
	}
	if allowLiteral && writer.below(3) == 0 {
		return writer.literal(kind), true
	}
	for attempt := 0; attempt < 6; attempt++ {
		variable := writer.anyVariable()
		switch {
		case variable.kind == kind:
			return variable.name, false
		case variable.kind == pairKind && kind == "i32":
			return variable.name + ".a", false
		case variable.kind == pairKind && kind == "f64":
			return variable.name + ".b", false
		}
	}
	if kind == "i32" && writer.below(3) == 0 {
		return writer.oneOf("table", "sparse", "tail") + "[" + writer.oneOf("0", "1", "2", "3") + "]", false
	}
	return "global_" + kind, false
}

func (writer *programWriter) nonLiteral(kind string, depth int) string {
	text, isLiteral := writer.expression(kind, depth)
	if isLiteral {
		text, _ = writer.leaf(kind, false)
	}
	return text
}

func (writer *programWriter) plain(kind string, depth int) string {
	text, _ := writer.expression(kind, depth)
	return text
}

func (writer *programWriter) call(kind string, depth int) (string, bool) {
	for attempt := 0; attempt < 4 && len(writer.helpers) > 0; attempt++ {
		helper := writer.helpers[writer.below(len(writer.helpers))]
		if helper.result != kind {
			continue
		}
		arguments := make([]string, len(helper.parameters))
		for position, parameter := range helper.parameters {
			arguments[position] = writer.plain(parameter, depth-1)
		}
		return writer.callee(helper) + "(" + strings.Join(arguments, ", ") + ")", true
	}
	return "", false
}

// callee gives a way to call a helper: by its name, or through a value of its function type
// that lies in a global, in a local variable, in an array, or comes out of a cast.
func (writer *programWriter) callee(helper randomHelper) string {
	switch writer.below(8) {
	case 0:
		return helper.pointer
	case 1:
		for _, variable := range writer.variables {
			if variable.kind == helper.shape {
				return variable.name
			}
		}
	case 2:
		return "cast(" + helper.shape + ", cast(u32, " + helper.pointer + "))"
	case 3:
		return helper.pointer + "_list[" + writer.oneOf("0", "1", writer.nonLiteral("i32", 1)+" & 1") + "]"
	}
	return helper.name
}

func (writer *programWriter) comparison(depth int) string {
	kind := numberKinds[writer.below(len(numberKinds))]
	return "(" + writer.nonLiteral(kind, depth-1) + " " + writer.oneOf("==", "!=", "<", "<=", ">", ">=") + " " + writer.plain(kind, depth-1) + ")"
}

// condition gives an i32 expression that favours what conditions are made of.
func (writer *programWriter) condition(depth int) string {
	if depth <= 0 {
		return writer.comparison(1)
	}
	switch writer.below(11) {
	case 9:
		// Truths whose low bits are zero: their product is zero although both are true.
		return "(" + writer.nonLiteral("i32", depth-1) + " << " + writer.oneOf("16", "24", "31") + ")"
	case 10:
		// A division that traps when the divisor is zero.
		kind := writer.oneOf("i32", "u32", "i64")
		return "(" + writer.nonLiteral(kind, depth-1) + " " + writer.oneOf("/", "%") + " " + writer.nonLiteral(kind, depth-1) + " != 3)"
	case 0, 1:
		return "(" + writer.condition(depth-1) + " && " + writer.condition(depth-1) + ")"
	case 2, 3:
		return "(" + writer.condition(depth-1) + " || " + writer.condition(depth-1) + ")"
	case 4:
		return "!" + writer.condition(depth-1)
	case 5:
		return "(host.note(" + writer.plain("i32", depth-1) + ") " + writer.oneOf("!= 0", "> 3", "== 0", "< 100") + ")"
	case 6:
		return writer.plain("i32", depth-1)
	}
	return writer.comparison(depth)
}

func (writer *programWriter) expression(kind string, depth int) (string, bool) {
	if depth <= 0 || writer.below(4) == 0 {
		return writer.leaf(kind, true)
	}
	if kind == pairKind {
		if text, isFound := writer.call(kind, depth); isFound && writer.below(2) == 0 {
			return text, false
		}
		if writer.below(2) == 0 {
			return writer.leaf(kind, false)
		}
		return "Pair.make(" + writer.plain("i32", depth-1) + ", " + writer.plain("f64", depth-1) + ")", false
	}
	choice := writer.below(12)
	isInteger := !isRealKind(kind)
	switch {
	case choice < 4:
		operator := writer.oneOf("+", "-", "*")
		if isInteger && writer.below(2) == 0 {
			operator = writer.oneOf("&", "|", "^")
		}
		if isRealKind(kind) && writer.below(5) == 0 {
			operator = "/"
		}
		return "(" + writer.nonLiteral(kind, depth-1) + " " + operator + " " + writer.plain(kind, depth-1) + ")", false
	case choice == 4 && isInteger:
		return "(" + writer.nonLiteral(kind, depth-1) + " " + writer.oneOf("<<", ">>") + " " + writer.oneOf("0", "1", "3", "7", "31") + ")", false
	case choice == 5 && isInteger:
		return "(" + writer.nonLiteral(kind, depth-1) + " " + writer.oneOf("/", "%") + " " + writer.oneOf("1", "2", "3", "7", "10") + ")", false
	case choice == 4 && kind != "u32":
		return "-(" + writer.nonLiteral(kind, depth-1) + ")", false
	case choice == 6:
		other := numberKinds[writer.below(len(numberKinds))]
		return "cast(" + kind + ", " + writer.nonLiteral(other, depth-1) + ")", false
	case choice == 7:
		if text, isFound := writer.call(kind, depth); isFound {
			return text, false
		}
	case choice == 8 && kind == "i32" && writer.below(3) != 0:
		return writer.condition(depth - 1), false
	case choice >= 8 && choice <= 10 && (kind == "i32" || kind == "u32" || kind == "i64") && writer.below(2) == 0:
		return writer.vectorExpression(kind, depth), false
	case choice == 9 && kind == "i32":
		return "host.note(" + writer.plain("i32", depth-1) + ")", false
	case choice == 10 && kind == "i32":
		return writer.oneOf("table", "sparse", "tail") + "[" + writer.nonLiteral("i32", depth-1) + " & 3]", false
	case choice == 11 && isInteger && writer.below(2) == 0:
		return kind + "." + writer.oneOf("min", "max") + "(" + writer.plain(kind, depth-1) + ", " + writer.plain(kind, depth-1) + ")", false
	case choice == 11:
		return kind + ".select(" + writer.plain(kind, depth-1) + ", " + writer.plain(kind, depth-1) + ", " + writer.condition(depth-1) + ")", false
	}
	return writer.leaf(kind, true)
}

// vectorExpression gives an integer that is computed with a vector of integer lanes: a
// reduction, a lane with a computed number, or a selection by a comparison. The lanes are
// expressions themselves, so their order of evaluation shows.
func (writer *programWriter) vectorExpression(kind string, depth int) string {
	laneType, laneCount := kind+"x4", 4
	if kind == "i64" {
		laneType, laneCount = "i64x2", 2
	}
	vector := func() string {
		lanes := make([]string, laneCount)
		for position := range lanes {
			lanes[position] = writer.plain(kind, depth-1)
		}
		if writer.below(4) == 0 {
			return laneType + ".splat(" + lanes[0] + ")"
		}
		return laneType + ".make(" + strings.Join(lanes, ", ") + ")"
	}
	reduce := laneType + "." + writer.oneOf("reduce_add", "reduce_min", "reduce_max")
	switch writer.below(4) {
	case 0:
		return laneType + ".lane(" + vector() + ", " + writer.oneOf(writer.nonLiteral("i32", depth-1), "0", "1", "6", "9") + ")"
	case 1:
		return reduce + "(" + laneType + ".select(" + vector() + ", " + vector() + ", " + vector() + " " + writer.oneOf("<", ">", "==", "!=") + " " + vector() + "))"
	case 2:
		return reduce + "(" + vector() + " " + writer.oneOf("+", "-", "&", "^") + " " + vector() + ")"
	}
	return reduce + "(" + vector() + ")"
}

func (writer *programWriter) line(indent int, text string) {
	writer.text.WriteString(strings.Repeat("    ", indent) + text + "\n")
}

func (writer *programWriter) assignable() (randomVariable, bool) {
	for attempt := 0; attempt < 6; attempt++ {
		variable := writer.anyVariable()
		if !variable.isReadOnly {
			return variable, true
		}
	}
	return randomVariable{}, false
}

func (writer *programWriter) block(indent int, statements int) {
	visible := len(writer.variables)
	for count := 0; count < statements && writer.budget > 0; count++ {
		writer.statement(indent)
	}
	writer.variables = writer.variables[:visible]
}

func (writer *programWriter) returnStatement(indent int) {
	if writer.result == "" {
		writer.line(indent, "return;")
		return
	}
	writer.line(indent, "return "+writer.plain(writer.result, 2)+";")
}

func (writer *programWriter) statement(indent int) {
	writer.budget--
	isNested := indent > 1
	switch choice := writer.below(24); {
	case choice < 5:
		kind := numberKinds[writer.below(len(numberKinds))]
		if writer.below(6) == 0 {
			kind = pairKind
		}
		name := writer.newName("local")
		switch form := writer.below(6); {
		case form == 0:
			writer.line(indent, kind+" "+name+";")
		case form <= 2 && kind == pairKind:
			writer.line(indent, kind+" "+name+" = Pair.make(0, 0.0);")
		case form <= 2:
			writer.line(indent, kind+" "+name+" = "+writer.oneOf("0", "0", "(0)")+";")
		default:
			writer.line(indent, kind+" "+name+" = "+writer.plain(kind, 3)+";")
		}
		writer.variables = append(writer.variables, randomVariable{name: name, kind: kind})
	case choice < 9:
		variable, isFound := writer.assignable()
		if !isFound {
			return
		}
		target := variable.name
		kind := variable.kind
		if kind == pairKind && writer.below(3) != 0 {
			kind = "i32"
			target += ".a"
			if writer.below(2) == 0 {
				kind = "f64"
				target = variable.name + ".b"
			}
		}
		if kind == pairKind || writer.below(2) == 0 {
			writer.line(indent, target+" = "+writer.plain(kind, 3)+";")
			return
		}
		operator := writer.oneOf("+=", "-=", "*=")
		if !isRealKind(kind) && writer.below(3) == 0 {
			operator = writer.oneOf("&=", "|=", "^=")
		}
		writer.line(indent, target+" "+operator+" "+writer.plain(kind, 2)+";")
	case choice < 11:
		writer.line(indent, writer.oneOf("table", "sparse", "tail")+"["+writer.nonLiteral("i32", 2)+" & 3] = "+writer.plain("i32", 2)+";")
	case choice == 11:
		kind := numberKinds[writer.below(len(numberKinds))]
		writer.line(indent, "global_"+kind+" = "+writer.plain(kind, 3)+";")
	case choice < 15:
		writer.line(indent, "if ("+writer.condition(3)+") {")
		writer.block(indent+1, 1+writer.below(3))
		if writer.below(2) == 0 {
			writer.line(indent, "} else {")
			writer.block(indent+1, 1+writer.below(3))
		}
		writer.line(indent, "}")
	case choice == 15 && writer.loopDepth > 0:
		writer.line(indent, "if ("+writer.condition(2)+") { "+writer.oneOf("break", "continue")+"; }")
	case choice == 16 && isNested:
		writer.line(indent, "if ("+writer.condition(2)+") {")
		writer.returnStatement(indent + 1)
		writer.line(indent, "}")
	case choice < 19 && writer.loopDepth < 2:
		counter := writer.newName("counter")
		limit := writer.oneOf("1", "2", "3", "4")
		writer.line(indent, "i32 "+counter+" = 0;")
		writer.variables = append(writer.variables, randomVariable{name: counter, kind: "i32", isReadOnly: true})
		isEndless := writer.below(4) == 0
		switch {
		case isEndless:
			writer.line(indent, "while ("+writer.oneOf("true", "1 == 1", "true || "+writer.condition(1))+") {")
			writer.line(indent+1, counter+" += 1;")
			writer.line(indent+1, "if ("+counter+" > "+limit+") { break; }")
		default:
			writer.line(indent, "while ("+writer.oneOf(
				counter+" < "+limit,
				counter+" < "+limit+" && "+writer.condition(2),
				writer.condition(2)+" && "+counter+" < "+limit,
				counter+" < "+limit+" && ("+writer.condition(1)+" || "+counter+" < 2)",
				"!("+counter+" >= "+limit+")",
			)+") {")
			writer.line(indent+1, counter+" += 1;")
		}
		writer.loopDepth++
		writer.block(indent+1, 1+writer.below(4))
		writer.loopDepth--
		writer.line(indent, "}")
	case choice == 19:
		writer.line(indent, "host.note("+writer.plain("i32", 2)+");")
	case choice == 20:
		for attempt := 0; attempt < 4 && len(writer.helpers) > 0; attempt++ {
			helper := writer.helpers[writer.below(len(writer.helpers))]
			if helper.result == "" {
				arguments := make([]string, len(helper.parameters))
				for position, parameter := range helper.parameters {
					arguments[position] = writer.plain(parameter, 2)
				}
				writer.line(indent, writer.callee(helper)+"("+strings.Join(arguments, ", ")+");")
				return
			}
		}
	case choice == 21:
		boxed := writer.newName("boxed")
		pointer := writer.newName("pointer")
		writer.line(indent, "i32 "+boxed+" = "+writer.plain("i32", 2)+";")
		writer.line(indent, "i32* "+pointer+" = &"+boxed+";")
		writer.needsFrame = true
		writer.line(indent, "*"+pointer+" += "+writer.plain("i32", 2)+";")
		writer.variables = append(writer.variables, randomVariable{name: boxed, kind: "i32"})
	case choice == 22:
		writer.line(indent, "{")
		visible := len(writer.variables)
		declaresReused := !writer.reusedIsVisible
		if declaresReused {
			// Blocks next to each other declare the same names with different types, and one
			// of them hides a global until the block ends.
			kind := numberKinds[writer.below(len(numberKinds))]
			writer.line(indent+1, kind+" reused = "+writer.plain(kind, 2)+";")
			writer.line(indent+1, "i32 global_i32 = "+writer.plain("i32", 2)+";")
			writer.variables = append(writer.variables, randomVariable{name: "reused", kind: kind}, randomVariable{name: "global_i32", kind: "i32"})
			writer.reusedIsVisible = true
		}
		writer.block(indent+1, 1+writer.below(3))
		if declaresReused {
			writer.reusedIsVisible = false
		}
		writer.variables = writer.variables[:visible]
		writer.line(indent, "}")
	case choice == 23 && len(writer.helpers) > 0:
		helper := writer.helpers[writer.below(len(writer.helpers))]
		name := writer.newName("chosen")
		writer.line(indent, helper.shape+" "+name+" = "+writer.oneOf(helper.name, helper.pointer, helper.pointer+"_list[1]")+";")
		writer.variables = append(writer.variables, randomVariable{name: name, kind: helper.shape, isReadOnly: true})
	}
}

func (writer *programWriter) function(header string, name string, parameters []string, result string, statements int) {
	writer.variables = writer.variables[:0]
	names := make([]string, len(parameters))
	for position, kind := range parameters {
		parameter := writer.newName("parameter")
		names[position] = kind + " " + parameter
		writer.variables = append(writer.variables, randomVariable{name: parameter, kind: kind, isReadOnly: writer.below(2) == 0})
	}
	resultName := result
	if result == "" {
		resultName = "void"
	}
	writer.line(0, header+resultName+" "+name+"("+strings.Join(names, ", ")+") {")
	writer.result = result
	writer.budget = statements
	writer.loopDepth = 0
	visible := len(writer.variables)
	for writer.budget > 0 {
		writer.statement(1)
	}
	if result != "" {
		writer.returnStatement(1)
	}
	writer.variables = writer.variables[:visible]
	writer.line(0, "}")
}

// randomProgram writes the program of a seed: globals with and without zeros in their data,
// a few helpers that call the earlier ones, and the two exported functions.
func randomProgram(seed uint64) string {
	writer := &programWriter{state: seed*0x9E3779B97F4A7C15 + 0x1234567}
	writer.line(0, `import host "env" { i32 note(i32 value); }`)
	writer.line(0, "struct Pair { i32 a; f64 b; }")
	writer.line(0, "i32 global_i32 = 5; u32 global_u32 = 7; i64 global_i64 = 9; f32 global_f32 = 1.5; f64 global_f64 = 2.25;")
	writer.line(0, "i32[4] table = { 3, 1, 4, 1 };")
	writer.line(0, "u8["+writer.oneOf("1", "7", "8", "9", "40", "300")+"] gap;")
	writer.line(0, "i32[4] sparse = { 0, 0, "+writer.oneOf("0", "7")+", 0 };")
	writer.line(0, "u8["+writer.oneOf("3", "16", "100")+"] hole;")
	writer.line(0, "i32[4] tail = { "+writer.oneOf("0", "1")+", 0, 0, 2 };")
	helperCount := 2 + writer.below(4)
	for index := 0; index < helperCount; index++ {
		helper := randomHelper{name: writer.newName("helper")}
		for count := writer.below(4); count > 0; count-- {
			kind := numberKinds[writer.below(len(numberKinds))]
			if writer.below(6) == 0 {
				kind = pairKind
			}
			helper.parameters = append(helper.parameters, kind)
		}
		helper.result = writer.oneOf("", "i32", "i32", "u32", "i64", "f32", "f64", "f64", pairKind)
		// A marked helper is inlined whatever its size and although it may hold loops. A helper
		// that needs a stack frame cannot be marked.
		isMarked := writer.below(3) == 0
		start := writer.text.Len()
		writer.needsFrame = false
		writer.function("", helper.name, helper.parameters, helper.result, 1+writer.below(6))
		if isMarked && !writer.needsFrame {
			written := writer.text.String()
			writer.text.Reset()
			writer.text.WriteString(written[:start] + "inline " + written[start:])
		}
		helper.shape = writer.newName("Shape")
		helper.pointer = "pointer_" + helper.name
		shapeParameters := make([]string, len(helper.parameters))
		for position, kind := range helper.parameters {
			shapeParameters[position] = kind + " value" + unsignedText(uint64(position))
		}
		shapeResult := helper.result
		if shapeResult == "" {
			shapeResult = "void"
		}
		writer.line(0, "function "+shapeResult+" "+helper.shape+"("+strings.Join(shapeParameters, ", ")+");")
		writer.line(0, helper.shape+" "+helper.pointer+" = "+helper.name+";")
		writer.line(0, helper.shape+"[2] "+helper.pointer+"_list = { "+helper.name+", "+helper.name+" };")
		writer.helpers = append(writer.helpers, helper)
	}
	writer.function("export ", "run", []string{"i32", "i32"}, "i32", 4+writer.below(8))
	writer.function("export ", "measure", []string{"f64"}, "f64", 2+writer.below(6))
	writer.line(0, "export void touch() { gap[0] = 1; hole[1] = 2; }")
	return writer.text.String()
}

// differentialScript runs every module named in the list "modules" and prints one line for each:
// its name and a digest of what it returned, of the calls of the imported function and of its memory.
const differentialScript = `
import fs from 'node:fs';
import crypto from 'node:crypto';
import { Worker, isMainThread, parentPort } from 'node:worker_threads';
const show = (value) => typeof value === 'bigint' ? value + 'n' : Object.is(value, -0) ? '-0' : String(value);
const runAll = () => {
  for (const name of modules) {
    parentPort.postMessage(name);
    const noted = [];
    const imports = { env: { note: (value) => { noted.push(value); return (Math.imul(value, 7) + noted.length) | 0; } } };
    const instance = new WebAssembly.Instance(new WebAssembly.Module(fs.readFileSync(name)), imports);
    const results = [];
    const attempt = (action) => { try { results.push(show(action())); } catch (failure) { results.push('trap ' + failure.message); } };
    attempt(() => instance.exports.touch());
    for (const [first, second] of [[0, 0], [1, 2], [7, -3], [-2147483648, 65537], [100, 5]]) attempt(() => instance.exports.run(first, second));
    for (const value of [0, -0, 1.5, -1e10, NaN, 3]) attempt(() => instance.exports.measure(value));
    const digest = crypto.createHash('sha1');
    digest.update(results.join(',') + '|' + noted.join(','));
    digest.update(new Uint8Array(instance.exports.memory.buffer));
    console.log(name + ' ' + digest.digest('hex').slice(0, 20));
  }
};
// A wrongly compiled loop may never end, so the programs run on a second thread that this one gives up on.
if (isMainThread) {
  let current = '';
  const worker = new Worker(new URL(import.meta.url));
  const watchdog = setTimeout(() => { console.error('no end after two minutes; the program that was running: ' + current); process.exit(1); }, 120000);
  worker.on('message', (name) => { current = name; });
  worker.on('error', (failure) => { console.error(failure); process.exit(1); });
  worker.on('exit', (code) => { clearTimeout(watchdog); process.exitCode = code; });
} else {
  runAll();
}
`

type differentialVariant struct {
	name    string
	options Options
}

func differentialVariants() []differentialVariant {
	return []differentialVariant{
		{"plain", Options{Unoptimized: true}},
		{"small", Options{}},
		{"plainInlined", Options{Unoptimized: true, InlineLimit: defaultInlineLimit}},
		{"smallInlined", Options{InlineLimit: defaultInlineLimit}},
		{"smallInlinedFar", Options{InlineLimit: 100000}},
	}
}

func TestOptimizationsNeverChangeBehavior(test *testing.T) {
	const programCount = 3000
	const batchSize = 500
	if testing.Short() {
		test.Skip("the differential test runs thousands of programs")
	}
	wide := parallel.NewPool(8)
	variants := differentialVariants()
	for first := 0; first < programCount; first += batchSize {
		first := first
		test.Run("from"+unsignedText(uint64(first)), func(test *testing.T) {
			test.Parallel()
			files := make(map[string][]byte)
			var names []string
			sources := make([]string, batchSize)
			for index := range sources {
				seed := uint64(first + index)
				source := randomProgram(seed)
				sources[index] = source
				var distinct [][]byte
				for _, variant := range variants {
					options := variant.options
					options.MemoryPages = 2
					module, found := Compile([]byte(source), options)
					if len(errorsAmong(found)) != 0 || module == nil {
						test.Fatalf("seed %d, %s: unexpected diagnostics:\n%s\nsource:\n%s", seed, variant.name, describeDiagnostics(found), source)
					}
					if findings := wasm.Validate(module, "test.wasm", nil); len(findings) != 0 {
						test.Fatalf("seed %d, %s: the validator rejects the module:\n%s\nsource:\n%s", seed, variant.name, describeDiagnostics(findings), source)
					}
					encoded := wasm.Encode(module, wasm.EncodeOptions{}, nil)
					options.Pool = wide
					parallelModule, _ := Compile([]byte(source), options)
					if parallelModule == nil || !bytes.Equal(encoded, wasm.Encode(parallelModule, wasm.EncodeOptions{}, nil)) {
						test.Fatalf("seed %d, %s: the output depends on the number of workers\nsource:\n%s", seed, variant.name, source)
					}
					isNew := true
					for _, earlier := range distinct {
						isNew = isNew && !bytes.Equal(earlier, encoded)
					}
					if isNew {
						distinct = append(distinct, encoded)
						name := "p" + unsignedText(uint64(index)) + "_" + variant.name + ".wasm"
						files[name] = encoded
						names = append(names, `"`+name+`"`)
					}
				}
			}
			output := verify.Node(test, "const modules = ["+strings.Join(names, ",")+"];\n"+differentialScript, files)
			digests := make(map[string]string)
			for _, line := range strings.Split(output, "\n") {
				name, digest, _ := strings.Cut(line, " ")
				program, _, _ := strings.Cut(name, "_")
				if earlier, exists := digests[program]; exists && earlier != digest {
					index := 0
					for _, digit := range program[1:] {
						index = index*10 + int(digit-'0')
					}
					test.Fatalf("seed %d: %s behaves differently from the plain program\nsource:\n%s", first+index, name, sources[index])
				}
				digests[program] = digest
			}
			if len(digests) != batchSize {
				test.Fatalf("%d of %d programs ran", len(digests), batchSize)
			}
		})
	}
}
