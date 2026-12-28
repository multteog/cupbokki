package wat

import (
	"strconv"
	"strings"
	"testing"
)

// benchmarkSource is a module of many small functions that use locals, memory, calls and blocks.
func benchmarkSource(functionCount int) []byte {
	var source strings.Builder
	source.WriteString("(module\n  (memory 1)\n")
	for index := 0; index < functionCount; index++ {
		name := "$function" + strconv.Itoa(index)
		callee := "$function" + strconv.Itoa((index*31+7)%functionCount)
		source.WriteString("  (func " + name + " (param $left i32) (param $right i32) (result i32)\n")
		source.WriteString("    (local $sum i32)\n")
		source.WriteString("    (block $done\n")
		source.WriteString("      (loop $again\n")
		source.WriteString("        (local.set $sum (i32.add (local.get $sum) (i32.mul (local.get $left) (i32.const 3))))\n")
		source.WriteString("        (i32.store offset=16 (local.get $right) (local.get $sum))\n")
		source.WriteString("        (br_if $done (i32.ge_u (local.get $sum) (i32.const 1000)))\n")
		source.WriteString("        (local.set $left (i32.sub (local.get $left) (i32.const 1)))\n")
		source.WriteString("        (br_if $again (local.get $left))))\n")
		source.WriteString("    (f64.store (i32.const 8) (f64.mul (f64.const 1.5) (f64.convert_i32_s (local.get $sum))))\n")
		source.WriteString("    local.get $sum\n")
		source.WriteString("    i32.const " + strconv.Itoa(index) + "\n")
		source.WriteString("    call " + callee + "\n")
		source.WriteString("    i32.xor)\n")
	}
	source.WriteString(")\n")
	return []byte(source.String())
}

func BenchmarkAssemble(benchmark *testing.B) {
	source := benchmarkSource(2000)
	benchmark.SetBytes(int64(len(source)))
	benchmark.ReportAllocs()
	for benchmark.Loop() {
		module, _ := Assemble(source, "benchmark.wat", nil)
		if module == nil {
			benchmark.Fatal("the benchmark source does not assemble")
		}
	}
}

func BenchmarkPrint(benchmark *testing.B) {
	module, _ := Assemble(benchmarkSource(2000), "benchmark.wat", nil)
	if module == nil {
		benchmark.Fatal("the benchmark source does not assemble")
	}
	benchmark.SetBytes(int64(len(Print(module, nil))))
	benchmark.ReportAllocs()
	for benchmark.Loop() {
		Print(module, nil)
	}
}
