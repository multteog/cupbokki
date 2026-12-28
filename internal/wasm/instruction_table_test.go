package wasm

import "testing"

func TestInstructionTableIsSortedWithoutDuplicates(test *testing.T) {
	table := Instructions()
	names := map[string]Opcode{}
	for position := range table {
		instruction := &table[position]
		if position > 0 && table[position-1].Opcode >= instruction.Opcode {
			test.Fatalf("%s is not after %s in opcode order", instruction.Name, table[position-1].Name)
		}
		previous, nameTaken := names[instruction.Name]
		isTypedSelect := instruction.Opcode == OpSelectTyped
		if nameTaken && !isTypedSelect {
			test.Fatalf("name %s is used by 0x%X and 0x%X", instruction.Name, previous, instruction.Opcode)
		}
		names[instruction.Name] = instruction.Opcode
	}
}

func TestInstructionTableCounts(test *testing.T) {
	counts := map[string]int{}
	for _, instruction := range Instructions() {
		switch {
		case instruction.Relaxed:
			counts["relaxed"]++
		case instruction.Opcode.Prefix() == 0xFD:
			counts["simd"]++
		case instruction.Opcode.Prefix() == 0xFC:
			counts["0xFC"]++
		default:
			counts["one byte"]++
		}
		relaxedRange := instruction.Opcode >= 0xFD<<16|0x100
		if instruction.Relaxed != relaxedRange {
			test.Errorf("%s: Relaxed is %v", instruction.Name, instruction.Relaxed)
		}
	}
	expected := map[string]int{"relaxed": 20, "simd": 236, "0xFC": 18, "one byte": 183}
	for group, count := range expected {
		if counts[group] != count {
			test.Errorf("%s: %d instructions, expected %d", group, counts[group], count)
		}
	}
}

func TestLookupAndDescribeAgreeWithTable(test *testing.T) {
	table := Instructions()
	for position := range table {
		instruction := &table[position]
		described, found := Describe(instruction.Opcode)
		if !found || described != instruction {
			test.Fatalf("Describe(0x%X) does not return the row of %s", instruction.Opcode, instruction.Name)
		}
		looked, found := Lookup(instruction.Name)
		if !found {
			test.Fatalf("Lookup(%q) found nothing", instruction.Name)
		}
		isTypedSelect := instruction.Opcode == OpSelectTyped
		if looked != instruction && !isTypedSelect {
			test.Fatalf("Lookup(%q) returns the row of 0x%X", instruction.Name, looked.Opcode)
		}
	}
	selectRow, _ := Lookup("select")
	if selectRow.Opcode != OpSelect {
		test.Fatalf("Lookup(select) returns 0x%X", selectRow.Opcode)
	}
	for _, unknown := range []Opcode{0x06, 0x12, 0x27, 0xC5, 0xFF, 0x100, 0xFC<<16 | 18, 0xFD<<16 | 0x9A, 0xFD<<16 | 0x114, 0xFE << 16, 0xFD<<16 | 0xFFFF} {
		if _, found := Describe(unknown); found {
			test.Errorf("Describe(0x%X) found an instruction", unknown)
		}
	}
	if _, found := Lookup("i32.nothing"); found {
		test.Error("Lookup found a name that does not exist")
	}
}

func TestOpcodeValues(test *testing.T) {
	expected := map[string]Opcode{
		"unreachable": 0x00, "end": 0x0B, "br_table": 0x0E, "call_indirect": 0x11, "local.get": 0x20,
		"table.set": 0x26, "i32.load": 0x28, "i64.store32": 0x3E, "memory.grow": 0x40, "f64.const": 0x44,
		"i32.eqz": 0x45, "i64.ge_u": 0x5A, "f64.ge": 0x66, "i32.add": 0x6A, "i32.rotr": 0x78, "i64.rotr": 0x8A,
		"f32.copysign": 0x98, "f64.copysign": 0xA6, "i32.wrap_i64": 0xA7, "f64.reinterpret_i64": 0xBF,
		"i64.extend32_s": 0xC4, "ref.null": 0xD0, "ref.func": 0xD2,
		"i32.trunc_sat_f32_s": 0xFC << 16, "i64.trunc_sat_f64_u": 0xFC<<16 | 7, "memory.init": 0xFC<<16 | 8,
		"memory.copy": 0xFC<<16 | 10, "memory.fill": 0xFC<<16 | 11, "table.init": 0xFC<<16 | 12, "table.fill": 0xFC<<16 | 17,
		"v128.load": 0xFD << 16, "v128.const": 0xFD<<16 | 0x0C, "i8x16.shuffle": 0xFD<<16 | 0x0D,
		"f64x2.replace_lane": 0xFD<<16 | 0x22, "v128.any_true": 0xFD<<16 | 0x53, "v128.load64_zero": 0xFD<<16 | 0x5D,
		"i8x16.popcnt": 0xFD<<16 | 0x62, "f64x2.nearest": 0xFD<<16 | 0x94, "i32x4.add": 0xFD<<16 | 0xAE,
		"i32x4.dot_i16x8_s": 0xFD<<16 | 0xBA, "i64x2.ge_s": 0xFD<<16 | 0xDB, "f32x4.pmax": 0xFD<<16 | 0xEB,
		"f64x2.pmax": 0xFD<<16 | 0xF7, "f64x2.convert_low_i32x4_u": 0xFD<<16 | 0xFF,
		"i8x16.relaxed_swizzle": 0xFD<<16 | 0x100, "i32x4.relaxed_dot_i8x16_i7x16_add_s": 0xFD<<16 | 0x113,
	}
	for name, opcode := range expected {
		instruction, found := Lookup(name)
		if !found || instruction.Opcode != opcode {
			test.Errorf("%s: found %v, opcode 0x%X, expected 0x%X", name, found, instruction.Opcode, opcode)
		}
	}
	constants := map[Opcode]Opcode{
		OpI32Add: 0x6A, OpLocalGet: 0x20, OpBrTable: 0x0E, OpCallIndirect: 0x11, OpRefNull: 0xD0, OpSelectTyped: 0x1C,
		OpI32TruncSatF32S: 0xFC << 16, OpMemoryCopy: 0xFC<<16 | 10, OpV128Load8x8S: 0xFD<<16 | 1,
		OpI8x16Shuffle: 0xFD<<16 | 0x0D, OpF32x4Add: 0xFD<<16 | 0xE4, OpI32x4Add: 0xFD<<16 | 0xAE,
	}
	for constant, opcode := range constants {
		if constant != opcode {
			test.Errorf("constant is 0x%X, expected 0x%X", constant, opcode)
		}
	}
}

func TestRowsAreInternallyConsistent(test *testing.T) {
	for _, instruction := range Instructions() {
		isMemoryAccess := instruction.Immediate == ImmediateMemoryAccess || instruction.Immediate == ImmediateMemoryAccessLane
		needsLaneCount := instruction.Immediate == ImmediateLane || instruction.Immediate == ImmediateMemoryAccessLane || instruction.Immediate == ImmediateShuffle
		if !isMemoryAccess && instruction.NaturalAlignment != 0 {
			test.Errorf("%s: alignment on an instruction that does not access memory", instruction.Name)
		}
		if isMemoryAccess && !instruction.HasSignature {
			test.Errorf("%s: memory access without signature", instruction.Name)
		}
		if needsLaneCount != (instruction.LaneCount != 0) {
			test.Errorf("%s: LaneCount is %d", instruction.Name, instruction.LaneCount)
		}
		if !instruction.HasSignature && (instruction.Parameters != nil || instruction.Results != nil) {
			test.Errorf("%s: types without HasSignature", instruction.Name)
		}
		isVector := instruction.Opcode.Prefix() == 0xFD
		if isVector && !instruction.HasSignature {
			test.Errorf("%s: vector instruction without signature", instruction.Name)
		}
	}
}

func BenchmarkLookup(benchmark *testing.B) {
	for benchmark.Loop() {
		Lookup("i32x4.extmul_high_i16x8_u")
	}
}
