package tests

import (
	"bytes"
	"testing"

	"github.com/multteog/cupbokki"
)

// The digits of 2/pi belong to the reduction of large arguments. A program that never reduces
// an argument does not carry them.
func TestUnusedLibraryTablesAreLeftOut(test *testing.T) {
	test.Parallel()
	secondDigit := []byte{0x29, 0x15, 0x44, 0x4E, 0x6E, 0x83, 0xF9, 0xA2}
	for _, program := range []struct {
		name      string
		source    string
		hasDigits bool
	}{
		{"math64.exp", `import math "math64.bokki"; export f64 run(f64 x) { return math.exp(x); }`, false},
		{"math64.sin", `import math "math64.bokki"; export f64 run(f64 x) { return math.sin(x); }`, true},
		{"math.exp", `import math "math.bokki"; export f32 run(f32 x) { return math.exp(x); }`, false},
		{"math.sin", `import math "math.bokki"; export f32 run(f32 x) { return math.sin(x); }`, true},
	} {
		module := compileProgram(test, program.source, cupbokki.DefaultOptions())
		if bytes.Contains(module, secondDigit) != program.hasDigits {
			test.Errorf("%s: the module contains the digits of 2/pi: %v, wanted %v", program.name, !program.hasDigits, program.hasDigits)
		}
	}
}
