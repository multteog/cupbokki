package tests

import (
	"strconv"
	"testing"

	"github.com/multteog/cupbokki"
)

// A program that uses one function of a standard module carries only what that function needs.
func TestLibraryProgramsStaySmall(test *testing.T) {
	test.Parallel()
	for _, program := range []struct {
		name      string
		source    string
		mostBytes int
	}{
		{"heap.allocate", `import heap "heap.bokki"; export u8* run(u32 count) { return heap.allocate(count, 16); }`, 410},
		{"text.equal", `import text "text.bokki"; export i32 run(u8[] left, u8[] right) { return text.equal(left, right); }`, 320},
		{"text.find", `import text "text.bokki"; export i32 run(u8[] source, u8[] pattern) { return text.find(source, pattern); }`, 420},
		{"text.formatInteger", `import text "text.bokki"; export u8[] run(i64 value, u8[] buffer) { return text.formatInteger(value, buffer); }`, 480},
		{"text.parseInteger", `import text "text.bokki"; export text.ParsedInteger run(u8[] source) { return text.parseInteger(source); }`, 480},
		{"text.formatReal", `import text "text.bokki"; export u8[] run(f64 value, u8[] buffer) { return text.formatReal(value, buffer); }`, 4200},
		{"text.parseReal", `import text "text.bokki"; export text.ParsedReal run(u8[] source) { return text.parseReal(source); }`, 4200},
		{"math.sin", `import math "math.bokki"; export f32 run(f32 x) { return math.sin(x); }`, 1300},
		{"math.atan2", `import math "math.bokki"; export f32 run(f32 y, f32 x) { return math.atan2(y, x); }`, 600},
		{"math.exp", `import math "math.bokki"; export f32 run(f32 x) { return math.exp(x); }`, 375},
		{"math.pow", `import math "math.bokki"; export f32 run(f32 x, f32 y) { return math.pow(x, y); }`, 1250},
		{"math64.sin", `import math "math64.bokki"; export f64 run(f64 x) { return math.sin(x); }`, 2800},
		{"math64.atan2", `import math "math64.bokki"; export f64 run(f64 y, f64 x) { return math.atan2(y, x); }`, 1320},
		{"math64.exp", `import math "math64.bokki"; export f64 run(f64 x) { return math.exp(x); }`, 710},
		{"math64.log", `import math "math64.bokki"; export f64 run(f64 x) { return math.log(x); }`, 630},
		{"math64.pow", `import math "math64.bokki"; export f64 run(f64 x, f64 y) { return math.pow(x, y); }`, 2500},
		{"allocator.allocate", `import allocator "allocator.bokki"; export u8* run(u32 count) { return allocator.allocate(count); }`, 1710},
		{"allocator.allocate and release", `import allocator "allocator.bokki"; export u8* take(u32 count) { return allocator.allocate(count); } export void give(u8* block) { allocator.release(block); }`, 1890},
		{"allocator.resize", `import allocator "allocator.bokki"; export u8* run(u8* block, u32 count) { return allocator.resize(block, count); }`, 2090},
		{"allocator.allocateAligned", `import allocator "allocator.bokki"; export u8* run(u32 count, u32 alignment) { return allocator.allocateAligned(count, alignment); }`, 2010},
		{"bytes.compare", `import bytes "bytes.bokki"; export i32 run(u8* left, u8* right, u32 count) { return bytes.compare(left, right, count); }`, 290},
		{"bytes.compareVector", `import bytes "bytes.bokki"; export i32 run(u8* left, u8* right, u32 count) { return bytes.compareVector(left, right, count); }`, 410},
		{"bytes.equal", `import bytes "bytes.bokki"; export i32 run(u8* left, u8* right, u32 count) { return bytes.equal(left, right, count); }`, 230},
		{"bytes.find", `import bytes "bytes.bokki"; export i32 run(u8* start, u32 value, u32 count) { return bytes.find(start, value, count); }`, 290},
		{"bytes.findVector", `import bytes "bytes.bokki"; export i32 run(u8* start, u32 value, u32 count) { return bytes.findVector(start, value, count); }`, 420},
		{"bytes.reverse", `import bytes "bytes.bokki"; export void run(u8* start, u32 count) { bytes.reverse(start, count); }`, 380},
		{"bytes.fillF32", `import bytes "bytes.bokki"; export void run(f32* target, f32 value, u32 count) { bytes.fillF32(target, value, count); }`, 240},
		{"sort.sortI32", `import sort "sort.bokki"; export void run(i32* values, u32 count) { sort.sortI32(values, count); }`, 1540},
		{"sort.sortF32", `import sort "sort.bokki"; export void run(f32* values, u32 count) { sort.sortF32(values, count); }`, 1790},
		{"sort.sortF64", `import sort "sort.bokki"; export void run(f64* values, u32 count) { sort.sortF64(values, count); }`, 1840},
		{"sort.sortByKeyF32", `import sort "sort.bokki"; export void run(f32* keys, u32* payload, u32 count) { sort.sortByKeyF32(keys, payload, count); }`, 2020},
		{"sort.radixSortU32", `import sort "sort.bokki"; export void run(u32* values, u32* scratch, u32 count) { sort.radixSortU32(values, scratch, count); }`, 730},
		{"sort.radixSortByKeyF32", `import sort "sort.bokki"; export void run(f32* keys, u32* payload, f32* scratchKeys, u32* scratchPayload, u32 count) { sort.radixSortByKeyF32(keys, payload, scratchKeys, scratchPayload, count); }`, 1170},
		{"sort.binarySearchF32", `import sort "sort.bokki"; export u32 run(f32* values, u32 count, f32 target) { return sort.binarySearchF32(values, count, target); }`, 320},
		{"random.nextU32", `import random "random.bokki"; random.Generator generator; export void start(u64 state) { random.seed(&generator, state, 1); } export u32 run() { return random.nextU32(&generator); }`, 240},
		{"random.nextBelow", `import random "random.bokki"; random.Generator generator; export u32 run(u32 bound) { return random.nextBelow(&generator, bound); }`, 260},
		{"random.nextGaussian", `import random "random.bokki"; random.Generator generator; export f64 run() { return random.nextGaussian(&generator); }`, 900},
		{"random.nextGaussianFloat", `import random "random.bokki"; random.Generator generator; export f32 run() { return random.nextGaussianFloat(&generator); }`, 710},
		{"random.randomFloat", `import random "random.bokki"; export f32 run() { return random.randomFloat(); }`, 220},
		{"text.copy", `import text "text.bokki"; export u8[] run(u8[] source, u8[] buffer) { return text.copy(source, buffer); }`, 140},
		{"text.toZeroTerminated", `import text "text.bokki"; export u8* run(u8[] source, u8[] buffer) { return text.toZeroTerminated(source, buffer); }`, 130},
		{"text.fromZeroTerminated", `import text "text.bokki"; export u8[] run(u8* pointer) { return text.fromZeroTerminated(pointer); }`, 260},
		{"text.toLowerCase", `import text "text.bokki"; export u8[] run(u8[] source, u8[] buffer) { return text.toLowerCase(source, buffer); }`, 210},
		{"text.trim", `import text "text.bokki"; export u8[] run(u8[] source) { return text.trim(source); }`, 240},
		{"text.nextToken", `import text "text.bokki"; export text.Token run(u8[] source, u32 start, u32 separator) { return text.nextToken(source, start, separator); }`, 260},
		{"text.decodeCodePoint", `import text "text.bokki"; export text.CodePoint run(u8[] source, u32 position) { return text.decodeCodePoint(source, position); }`, 410},
		{"text.encodeCodePoint", `import text "text.bokki"; export u8[] run(u32 codePoint, u8[] buffer) { return text.encodeCodePoint(codePoint, buffer); }`, 320},
		{"text.isValidUtf8", `import text "text.bokki"; export i32 run(u8[] source) { return text.isValidUtf8(source); }`, 510},
		{"text.formatHexadecimal", `import text "text.bokki"; export u8[] run(u64 value, u8[] buffer) { return text.formatHexadecimal(value, buffer); }`, 230},
		{"text.parseHexadecimal", `import text "text.bokki"; export text.ParsedUnsigned run(u8[] source) { return text.parseHexadecimal(source); }`, 210},
		{"text.parseReal32", `import text "text.bokki"; export text.ParsedReal32 run(u8[] source) { return text.parseReal32(source); }`, 3470},
		{"math.fmod", `import math "math.bokki"; export f32 run(f32 x, f32 y) { return math.fmod(x, y); }`, 460},
		{"math.remainder", `import math "math.bokki"; export f32 run(f32 x, f32 y) { return math.remainder(x, y); }`, 640},
		{"math.hypot", `import math "math.bokki"; export f32 run(f32 x, f32 y) { return math.hypot(x, y); }`, 140},
		{"math.cbrt", `import math "math.bokki"; export f32 run(f32 x) { return math.cbrt(x); }`, 270},
		{"math.exp2", `import math "math.bokki"; export f32 run(f32 x) { return math.exp2(x); }`, 340},
		{"math.expm1", `import math "math.bokki"; export f32 run(f32 x) { return math.expm1(x); }`, 370},
		{"math.log2", `import math "math.bokki"; export f32 run(f32 x) { return math.log2(x); }`, 490},
		{"math.log10", `import math "math.bokki"; export f32 run(f32 x) { return math.log10(x); }`, 490},
		{"math.log1p", `import math "math.bokki"; export f32 run(f32 x) { return math.log1p(x); }`, 560},
		{"math.sinh", `import math "math.bokki"; export f32 run(f32 x) { return math.sinh(x); }`, 420},
		{"math.cosh", `import math "math.bokki"; export f32 run(f32 x) { return math.cosh(x); }`, 380},
		{"math.tanh", `import math "math.bokki"; export f32 run(f32 x) { return math.tanh(x); }`, 410},
		{"math.asinh", `import math "math.bokki"; export f32 run(f32 x) { return math.asinh(x); }`, 530},
		{"math.acosh", `import math "math.bokki"; export f32 run(f32 x) { return math.acosh(x); }`, 540},
		{"math.atanh", `import math "math.bokki"; export f32 run(f32 x) { return math.atanh(x); }`, 560},
		{"math.powi", `import math "math.bokki"; export f32 run(f32 x, i32 n) { return math.powi(x, n); }`, 850},
		{"math64.fmod", `import math "math64.bokki"; export f64 run(f64 x, f64 y) { return math.fmod(x, y); }`, 510},
		{"math64.remainder", `import math "math64.bokki"; export f64 run(f64 x, f64 y) { return math.remainder(x, y); }`, 750},
		{"math64.hypot", `import math "math64.bokki"; export f64 run(f64 x, f64 y) { return math.hypot(x, y); }`, 580},
		{"math64.cbrt", `import math "math64.bokki"; export f64 run(f64 x) { return math.cbrt(x); }`, 430},
		{"math64.exp2", `import math "math64.bokki"; export f64 run(f64 x) { return math.exp2(x); }`, 750},
		{"math64.expm1", `import math "math64.bokki"; export f64 run(f64 x) { return math.expm1(x); }`, 920},
		{"math64.log2", `import math "math64.bokki"; export f64 run(f64 x) { return math.log2(x); }`, 630},
		{"math64.log10", `import math "math64.bokki"; export f64 run(f64 x) { return math.log10(x); }`, 670},
		{"math64.log1p", `import math "math64.bokki"; export f64 run(f64 x) { return math.log1p(x); }`, 640},
		{"math64.sinh", `import math "math64.bokki"; export f64 run(f64 x) { return math.sinh(x); }`, 1150},
		{"math64.cosh", `import math "math64.bokki"; export f64 run(f64 x) { return math.cosh(x); }`, 1010},
		{"math64.tanh", `import math "math64.bokki"; export f64 run(f64 x) { return math.tanh(x); }`, 1060},
		{"math64.asinh", `import math "math64.bokki"; export f64 run(f64 x) { return math.asinh(x); }`, 1430},
		{"math64.acosh", `import math "math64.bokki"; export f64 run(f64 x) { return math.acosh(x); }`, 1450},
		{"math64.atanh", `import math "math64.bokki"; export f64 run(f64 x) { return math.atanh(x); }`, 940},
		{"math64.powi", `import math "math64.bokki"; export f64 run(f64 x, i32 n) { return math.powi(x, n); }`, 1030},
	} {
		module := compileProgram(test, program.source, cupbokki.DefaultOptions())
		test.Log(program.name + ": " + strconv.Itoa(len(module)) + " bytes")
		if len(module) > program.mostBytes {
			test.Errorf("a program that uses only %s has %d bytes, more than %d", program.name, len(module), program.mostBytes)
		}
	}
}

// Every function of every module compiled into one program.
func TestLibraryWholeModulesStaySmall(test *testing.T) {
	test.Parallel()
	for _, program := range []struct {
		name      string
		source    string
		mostBytes int
	}{
		{"heap.bokki", heapProgram, 450},
		{"text.bokki", textProgram, 9000},
		{"math.bokki", mathProgram("math.bokki", "f32"), 4500},
		{"math64.bokki", mathProgram("math64.bokki", "f64"), 10500},
		{"allocator.bokki with heap.bokki", allocatorProgram, 3640},
		{"bytes.bokki", bytesProgram, 2820},
		{"sort.bokki", sortProgram, 8690},
		{"random.bokki", randomProgram, 3370},
		{"text.bokki, the later functions", textMoreProgram, 10290},
		{"math.bokki, the later functions", mathMoreProgram("math.bokki", "f32"), 3050},
		{"math64.bokki, the later functions", mathMoreProgram("math64.bokki", "f64"), 7310},
	} {
		module := compileProgram(test, program.source, cupbokki.DefaultOptions())
		test.Log(program.name + ": " + strconv.Itoa(len(module)) + " bytes")
		if len(module) > program.mostBytes {
			test.Errorf("a program that uses all of %s has %d bytes, more than %d", program.name, len(module), program.mostBytes)
		}
	}
}
