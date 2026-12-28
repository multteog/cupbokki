package bokki

type fieldInformation struct {
	name      string
	fieldType Type
	offset    uint32
	firstLeaf int
	leafCount int
}

type structureInformation struct {
	file        int
	declaration uint32
	name        string
	state       resolutionState
	fields      []fieldInformation
	size        uint32
	alignment   uint32
	// isValue is set when no field is an array, directly or inside a nested structure.
	isValue bool
	leaves  []leaf
	// fieldByName gives the index in fields of every field.
	fieldByName map[string]int
}

func (information *structureInformation) field(name string) *fieldInformation {
	index, exists := information.fieldByName[name]
	if !exists {
		return nil
	}
	return &information.fields[index]
}

func (information *structureInformation) addField(declared fieldInformation) {
	if information.fieldByName == nil {
		information.fieldByName = make(map[string]int)
	}
	information.fieldByName[declared.name] = len(information.fields)
	information.fields = append(information.fields, declared)
}

// structure returns a structure with its layout. During the declaration pass the layout is
// computed on first use; afterwards every structure is resolved and this only reads.
func (compilation *compilation) structure(index int32) *structureInformation {
	information := compilation.structures[index]
	if information.state == stateUnresolved {
		compilation.resolveStructure(index)
	}
	return information
}

// resolveStructure lays the fields out in the order they are declared: every field starts at a
// multiple of its alignment and the size is a multiple of the largest alignment.
func (compilation *compilation) resolveStructure(index int32) {
	information := compilation.structures[index]
	information.state = stateResolving
	file := compilation.files[information.file]
	generator := file.declarations
	declaration := &file.tree.Structures[information.declaration]
	information.alignment = 1
	information.isValue = true
	cursor := uint64(0)
	for _, field := range file.tree.FieldList(declaration.Fields) {
		name := string(field.Name.Text(file.source))
		if information.field(name) != nil {
			generator.report(CodeDuplicateName, "the field '"+name+"' is declared twice in the structure '"+information.name+"'", "", field.Name)
			continue
		}
		fieldType := generator.resolveType(field.Type, usageField)
		size, isKnown := uint32(0), false
		if fieldType.isValid() {
			size, isKnown = generator.checkedSize(fieldType, field.Span)
		}
		if !isKnown {
			// The field keeps its name, so that using it is not reported a second time.
			information.addField(fieldInformation{name: name, firstLeaf: len(information.leaves)})
			continue
		}
		alignment := compilation.alignmentOf(fieldType)
		offset := (cursor + uint64(alignment) - 1) / uint64(alignment) * uint64(alignment)
		cursor = offset + uint64(size)
		if cursor > maximumObjectSize {
			generator.report(CodeTooLarge, "the structure '"+information.name+"' is larger than the memory of a module can be", "", field.Span)
			break
		}
		if alignment > information.alignment {
			information.alignment = alignment
		}
		declared := fieldInformation{name: name, fieldType: fieldType, offset: uint32(offset), firstLeaf: len(information.leaves)}
		if fieldType.isArray() || !compilation.isValueType(fieldType.valueTypeOf()) {
			information.isValue = false
		} else {
			for _, part := range compilation.leavesOf(fieldType) {
				information.leaves = append(information.leaves, leaf{offset: uint32(offset) + part.offset, storage: part.storage})
			}
			declared.leafCount = len(information.leaves) - declared.firstLeaf
		}
		information.addField(declared)
	}
	if !information.isValue {
		information.leaves = nil
	}
	information.size = alignUp(uint32(cursor), information.alignment)
	information.state = stateResolved
}

const maximumObjectSize = 0x7FFFFFF0

// checkedSize returns the size of a type. It reports a structure that is asked for its size
// while its own layout is being computed: it contains itself.
func (generator *generator) checkedSize(valueType Type, span Span) (uint32, bool) {
	compilation := generator.compilation
	if valueType.kind == kindStructure && valueType.pointers == 0 && !valueType.isSlice() {
		information := compilation.structures[valueType.structure]
		if information.state == stateResolving {
			generator.report(CodeRecursiveStructure, "the structure '"+information.name+"' contains itself", "a structure can hold a pointer to itself", span)
			return 0, false
		}
	}
	return compilation.sizeOf(valueType), true
}
