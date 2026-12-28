package tests

import (
	"strconv"
	"strings"
	"testing"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

// compileProgram compiles a program that imports standard modules. The program must be free of
// errors and the module must pass the validator of this project.
func compileProgram(test testing.TB, source string, options cupbokki.Options) []byte {
	test.Helper()
	options.Validate = true
	result := cupbokki.CompileBokki([]byte(source), options)
	if !result.Ok || len(result.Diagnostics) != 0 {
		var report strings.Builder
		for _, item := range result.Diagnostics {
			report.WriteString(item.File + ":" + strconv.Itoa(item.Line) + ":" + strconv.Itoa(item.Column) + ": " + item.Severity.String() + "[" + item.Code + "]: " + item.Message + "\n")
		}
		test.Fatalf("the program does not compile:\n%s", report.String())
	}
	return result.Wasm
}

// runProgram compiles a program with the default options and runs the script against its
// exports in Node.js. What the script prints is added to the log of the test.
func runProgram(test *testing.T, source string, script string) {
	test.Helper()
	module := compileProgram(test, source, cupbokki.DefaultOptions())
	output := verify.Module(test, module, "", script)
	if output != "" {
		test.Log("\n" + output)
	}
}

// sampling is JavaScript shared by the scripts: a deterministic generator of pseudo-random
// numbers and the distance between two numbers counted in representable values.
const sampling = `
let state = 0x9E3779B97F4A7C15n;
const nextBits = () => { state = (state * 6364136223846793005n + 1442695040888963407n) & 0xFFFFFFFFFFFFFFFFn; return state; };
const below = (limit) => Number((nextBits() >> 33n) % BigInt(limit));
const uniform = () => Number(nextBits() >> 11n) / 2 ** 53;
const between = (low, high) => low + (high - low) * uniform();
const eitherSign = () => (nextBits() >> 63n === 0n ? 1 : -1);
const magnitudeBetween = (low, high) => Math.exp(between(Math.log(low), Math.log(high)));
const wideView = new DataView(new ArrayBuffer(8));
const doubleOfBits = (bits) => { wideView.setBigUint64(0, bits); return wideView.getFloat64(0); };
const bitsOfDouble = (value) => { wideView.setFloat64(0, value); return wideView.getBigUint64(0); };
const singleOfBits = (bits) => { wideView.setUint32(0, bits); return wideView.getFloat32(0); };
const bitsOfSingle = (value) => { wideView.setFloat32(0, value); return wideView.getUint32(0); };
const randomDouble = () => doubleOfBits(nextBits());
const randomSingle = () => singleOfBits(Number(nextBits() >> 32n));
const orderOfDouble = (value) => { const bits = bitsOfDouble(value); return bits >> 63n ? -(bits & 0x7FFFFFFFFFFFFFFFn) : bits; };
const orderOfSingle = (value) => { const bits = bitsOfSingle(value); return bits >= 0x80000000 ? -(bits - 0x80000000) : bits; };
// 0 for the same value (two NaN are the same, +0 and -0 are not), otherwise the number of
// representable values from one to the other; +0 and -0 are half a step apart.
const stepsBetween = (found, wanted, isSingle) => {
  if (Number.isNaN(found) && Number.isNaN(wanted)) return 0;
  if (Number.isNaN(found) || Number.isNaN(wanted)) return Infinity;
  if (Object.is(found, wanted)) return 0;
  const steps = isSingle ? Math.abs(orderOfSingle(found) - orderOfSingle(wanted)) : Number(orderOfDouble(found) - orderOfDouble(wanted));
  return steps === 0 ? 0.5 : Math.abs(steps);
};
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ': found ' + found + ', wanted ' + wanted);
`
