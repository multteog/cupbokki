package wasm

const (
	prefixMiscellaneous byte = 0xFC
	prefixVector        byte = 0xFD
)

// instructionIndex finds a row of the instruction table by name or by opcode.
type instructionIndex struct {
	byName        map[string]*Instruction
	oneByte       [256]*Instruction
	miscellaneous []*Instruction
	vector        []*Instruction
}

// instructionLookup is never changed after initialization.
var instructionLookup = buildInstructionIndex(instructionTable)

func buildInstructionIndex(table []Instruction) *instructionIndex {
	index := &instructionIndex{byName: make(map[string]*Instruction, len(table))}
	for position := range table {
		instruction := &table[position]
		_, nameTaken := index.byName[instruction.Name]
		if !nameTaken {
			index.byName[instruction.Name] = instruction
		}
		number := int(instruction.Opcode.Number())
		switch instruction.Opcode.Prefix() {
		case 0:
			index.oneByte[number] = instruction
		case prefixMiscellaneous:
			index.miscellaneous = placeInstruction(index.miscellaneous, number, instruction)
		case prefixVector:
			index.vector = placeInstruction(index.vector, number, instruction)
		}
	}
	return index
}

func placeInstruction(slots []*Instruction, number int, instruction *Instruction) []*Instruction {
	for len(slots) <= number {
		slots = append(slots, nil)
	}
	slots[number] = instruction
	return slots
}

// Lookup finds an instruction by its text-format name, such as "i32.add".
// "select" finds the untyped select (OpSelect); the typed form is OpSelectTyped.
func Lookup(name string) (*Instruction, bool) {
	instruction, found := instructionLookup.byName[name]
	return instruction, found
}

// Describe returns the table row of an opcode.
func Describe(opcode Opcode) (*Instruction, bool) {
	number := opcode.Number()
	var slots []*Instruction
	switch opcode >> 16 {
	case 0:
		slots = instructionLookup.oneByte[:]
	case Opcode(prefixMiscellaneous):
		slots = instructionLookup.miscellaneous
	case Opcode(prefixVector):
		slots = instructionLookup.vector
	}
	if number >= uint32(len(slots)) {
		return nil, false
	}
	instruction := slots[number]
	return instruction, instruction != nil
}

// Instructions returns every row of the table in opcode order. The slice must not be changed.
func Instructions() []Instruction {
	return instructionTable
}
