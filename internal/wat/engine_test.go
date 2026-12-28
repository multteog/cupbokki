package wat

import (
	"bytes"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
)

func TestProgramsRunInNode(test *testing.T) {
	for _, current := range programs() {
		test.Run(current.name, func(test *testing.T) {
			module := mustAssemble(test, current.source)
			output := verify.Module(test, encode(module), current.imports, current.script)
			if output != current.expected {
				test.Fatalf("node printed %q, expected %q", output, current.expected)
			}
		})
	}
}

func TestPrintedProgramsRunInNode(test *testing.T) {
	for _, current := range programs() {
		test.Run(current.name, func(test *testing.T) {
			printed := Print(mustAssemble(test, current.source), nil)
			module := mustAssemble(test, string(printed))
			output := verify.Module(test, encode(module), current.imports, current.script)
			if output != current.expected {
				test.Fatalf("node printed %q, expected %q\ntext:\n%s", output, current.expected, printed)
			}
		})
	}
}

func TestPrintRoundTripOfPrograms(test *testing.T) {
	pools := []*parallel.Pool{nil, parallel.NewPool(1), parallel.NewPool(8)}
	for _, current := range programs() {
		test.Run(current.name, func(test *testing.T) {
			module := mustAssemble(test, current.source)
			for _, pool := range pools {
				expectRoundTrip(test, module, pool)
			}
			if !bytes.Equal(Print(module, nil), Print(module, pools[2])) {
				test.Fatal("the printed text depends on the number of workers")
			}
			withNames := wasm.Encode(module, wasm.EncodeOptions{Names: true}, nil)
			again := mustAssemble(test, string(Print(module, nil)))
			if !bytes.Equal(withNames, wasm.Encode(again, wasm.EncodeOptions{Names: true}, nil)) {
				test.Fatal("the printed text lost or changed a name")
			}
		})
	}
}

// TestIntegerLiteralsInNode checks that an engine sees the value each integer literal stands for.
func TestIntegerLiteralsInNode(test *testing.T) {
	cases32 := []struct{ literal, expected string }{
		{"0", "0"}, {"-0", "0"}, {"+7", "7"}, {"2147483647", "2147483647"}, {"2147483648", "-2147483648"},
		{"4294967295", "-1"}, {"-2147483648", "-2147483648"}, {"0xffffffff", "-1"}, {"-0x80000000", "-2147483648"},
		{"0x7fff_ffff", "2147483647"}, {"1_000_000", "1000000"}, {"0xDead_Beef", "-559038737"}, {"-1", "-1"},
	}
	cases64 := []struct{ literal, expected string }{
		{"0", "0"}, {"9223372036854775807", "9223372036854775807"}, {"9223372036854775808", "-9223372036854775808"},
		{"18446744073709551615", "-1"}, {"-9223372036854775808", "-9223372036854775808"},
		{"0xffff_ffff_ffff_ffff", "-1"}, {"-0x8000000000000000", "-9223372036854775808"}, {"0x1_0000_0000", "4294967296"},
	}
	var source strings.Builder
	var expected []string
	source.WriteString("(module\n")
	for position, current := range cases32 {
		source.WriteString("(func (export \"a" + decimal(position) + "\") (result i32) i32.const " + current.literal + ")\n")
		expected = append(expected, current.expected)
	}
	for position, current := range cases64 {
		source.WriteString("(func (export \"b" + decimal(position) + "\") (result i64) (i64.const " + current.literal + "))\n")
		expected = append(expected, current.expected)
	}
	source.WriteString(")")
	module := mustAssemble(test, source.String())
	expectRoundTrip(test, module, nil)
	script := `const values = [];
for (let position = 0; position < ` + decimal(len(cases32)) + `; position++) values.push(String(exports['a' + position]()));
for (let position = 0; position < ` + decimal(len(cases64)) + `; position++) values.push(String(exports['b' + position]()));
console.log(values.join(' '));`
	output := verify.Module(test, encode(module), "", script)
	if output != strings.Join(expected, " ") {
		test.Fatalf("node printed\n%s\nexpected\n%s", output, strings.Join(expected, " "))
	}
}

// TestDecimalFloatLiteralsAgainstNode compares f64 constants with JavaScript's own, correctly
// rounded, reading of the same decimal text.
func TestDecimalFloatLiteralsAgainstNode(test *testing.T) {
	literals := []string{
		"0", "-0", "1", "0.1", "3.141592653589793", "1e308", "1.7976931348623157e308", "4.9e-324", "5e-324", "2.4703282292062328e-324",
		"2.2250738585072014e-308", "2.2250738585072011e-308", "1e-400", "123456789012345678901234567890", "0.30000000000000004",
		"9007199254740993", "9007199254740992.5", "1.00000000000000011102230246251565404236316680908203125", "1.00000000000000011102230246251565404236316680908203124",
		"1.00000000000000011102230246251565404236316680908203126", "8.98846567431158e307", "-6.02214076e23", "1E+3", "1.5e+0", "100.", "1.e2",
		"17976931348623157081452742373170435679807056752584499659891747680315726078002853876058955863276687817154045895351438246423432132688946418276846754670353751698604991057655128207624549009038932894407586850845513394230458323690322294816580855933212334827479782620414472316873817718091929988125040402618464",
	}
	var source strings.Builder
	source.WriteString("(module\n")
	for position, literal := range literals {
		source.WriteString("(func (export \"c" + decimal(position) + "\") (result f64) (f64.const " + literal + "))\n")
	}
	source.WriteString(")")
	module := mustAssemble(test, source.String())
	expectRoundTrip(test, module, nil)
	script := `const literals = ` + "`" + strings.Join(literals, " ") + "`" + `.split(' ');
const wrong = [];
literals.forEach((literal, position) => {
  const actual = exports['c' + position]();
  if (!Object.is(actual, Number(literal))) wrong.push(literal + ' gave ' + actual);
});
console.log(wrong.length === 0 ? 'ok' : wrong.join('; '));`
	output := verify.Module(test, encode(module), "", script)
	if output != "ok" {
		test.Fatal(output)
	}
}

// TestFloatBitsInNode checks hand-computed bit patterns end to end: the engine reinterprets
// each constant, so NaN payloads and signs are visible.
func TestFloatBitsInNode(test *testing.T) {
	cases32 := []struct{ literal, bits string }{
		{"nan", "7fc00000"}, {"-nan", "ffc00000"}, {"nan:0x1", "7f800001"}, {"-nan:0x7fffff", "ffffffff"}, {"nan:0x20_0000", "7fa00000"},
		{"inf", "7f800000"}, {"-inf", "ff800000"}, {"-0", "80000000"}, {"0x1p-149", "1"}, {"1e-45", "1"},
		{"0x1.fffffep127", "7f7fffff"}, {"3.4028234e38", "7f7fffff"}, {"0x1.8p1", "40400000"}, {"0x10", "41800000"},
		{"+0x1.00000100000000000p-50", "26800000"}, {"+0x1.00000100000000001p-50", "26800001"}, {"+0x1.000003p-50", "26800002"},
		{"1.000000059604644775390625", "3f800000"}, {"1.0000000596046447753906250000001", "3f800001"}, {"1.00000017881393432617187500", "3f800002"},
		{"0x0.000001p-126", "0"}, {"0x1p-150", "0"}, {"0x1.000001p-150", "1"}, {"0xAB.CDp+2", "442bcd00"},
	}
	cases64 := []struct{ literal, bits string }{
		{"nan", "7ff8000000000000"}, {"-nan", "fff8000000000000"}, {"nan:0x1", "7ff0000000000001"}, {"nan:0xf_ffff_ffff_ffff", "7fffffffffffffff"},
		{"inf", "7ff0000000000000"}, {"-inf", "fff0000000000000"}, {"-0.0", "8000000000000000"}, {"0x1p-1074", "1"},
		{"0x1.fffffffffffffp1023", "7fefffffffffffff"}, {"+0x1.000000000000080000000000p-600", "1a70000000000000"},
		{"+0x1.000000000000080000000001p-600", "1a70000000000001"}, {"+0x1.000000000000180000000000p-600", "1a70000000000002"},
		{"0x1.8p+1", "4008000000000000"},
	}
	var source strings.Builder
	var expected []string
	source.WriteString("(module\n")
	for position, current := range cases32 {
		source.WriteString("(func (export \"a" + decimal(position) + "\") (result i32) (i32.reinterpret_f32 (f32.const " + current.literal + ")))\n")
		expected = append(expected, current.bits)
	}
	for position, current := range cases64 {
		source.WriteString("(func (export \"b" + decimal(position) + "\") (result i64) (i64.reinterpret_f64 (f64.const " + current.literal + ")))\n")
		expected = append(expected, current.bits)
	}
	source.WriteString(")")
	module := mustAssemble(test, source.String())
	expectRoundTrip(test, module, nil)
	script := `const values = [];
for (let position = 0; position < ` + decimal(len(cases32)) + `; position++) values.push((exports['a' + position]() >>> 0).toString(16));
for (let position = 0; position < ` + decimal(len(cases64)) + `; position++) values.push(BigInt.asUintN(64, exports['b' + position]()).toString(16));
console.log(values.join(' '));`
	output := verify.Module(test, encode(module), "", script)
	if output != strings.Join(expected, " ") {
		test.Fatalf("node printed\n%s\nexpected\n%s", output, strings.Join(expected, " "))
	}
}
