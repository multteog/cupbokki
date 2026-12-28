package wasm

import "slices"

// MetadataSpace identifies a module index space by its name subsection ID.
type MetadataSpace byte

const (
	FunctionNames MetadataSpace = 1
	TypeNames     MetadataSpace = 4
	TableNames    MetadataSpace = 5
	MemoryNames   MetadataSpace = 6
	GlobalNames   MetadataSpace = 7
	ElementNames  MetadataSpace = 8
	DataNames     MetadataSpace = 9
)

type metadataLayout struct {
	start     uint32
	hasStart  bool
	sizes     [10]int
	functions []functionMetadata
	hints     bool
}

type metadataOrigin struct {
	source    *metadataLayout
	space     MetadataSpace
	index     int
	reference uint32
}

type functionMetadata struct {
	code               []byte
	edits              *functionEdits
	parameters, locals []ValueType
	labels, branches   []Opcode
	offsets            []uint32
}

// MetadataIndices maps indices in the original input to their current positions.
type MetadataIndices struct {
	source    *metadataLayout
	positions [10][]int
	functions []functionMetadata
}

// Lookup reports the current index and whether the original item survives.
func (indices MetadataIndices) Lookup(space MetadataSpace, original uint32) (uint32, bool) {
	if int(space) >= len(indices.positions) || uint64(original) >= uint64(len(indices.positions[space])) {
		return 0, false
	}
	position := indices.positions[space][original]
	if position < 0 {
		return 0, false
	}
	return uint32(position), true
}

func externalSpace(kind ExternalKind) MetadataSpace {
	kinds := [...]MetadataSpace{FunctionNames, TableNames, MemoryNames, GlobalNames}
	if int(kind) >= len(kinds) {
		return 0
	}
	return kinds[kind]
}

// Visit imports first, independently numbering each kind.
func (module *Module) visitMetadataItems(visit func(MetadataSpace, **metadataOrigin)) {
	for index := range module.Imports {
		item := &module.Imports[index]
		if space := externalSpace(item.Kind); space != 0 {
			visit(space, &item.origin)
		}
	}
	for index := range module.Functions {
		visit(FunctionNames, &module.Functions[index].origin)
	}
	for index := range module.Types {
		visit(TypeNames, &module.Types[index].origin)
	}
	for index := range module.Tables {
		visit(TableNames, &module.Tables[index].origin)
	}
	for index := range module.Memories {
		visit(MemoryNames, &module.Memories[index].origin)
	}
	for index := range module.Globals {
		visit(GlobalNames, &module.Globals[index].origin)
	}
	for index := range module.Elements {
		visit(ElementNames, &module.Elements[index].origin)
	}
	for index := range module.Data {
		visit(DataNames, &module.Data[index].origin)
	}
}

// TrackReferences records the current index spaces before editing a module built
// in memory. The decoder and both front ends do this automatically.
func (module *Module) TrackReferences() {
	if module.source != nil {
		return
	}
	var code []byte
	for _, section := range module.CustomSections {
		if section.Name == branchHintSection {
			code = splitStandardSections(encodeStandardSections(module, nil))[sectionCode]
			break
		}
	}
	module.trackReferences(code)
}

func (module *Module) trackReferences(code []byte) {
	source := &metadataLayout{start: module.Start, hasStart: module.HasStart}
	module.source = source
	for index := range module.CustomSections {
		section := &module.CustomSections[index]
		section.source = source
		if section.Name == branchHintSection {
			source.hints = true
		}
	}
	module.visitMetadataItems(func(space MetadataSpace, origin **metadataOrigin) {
		*origin = &metadataOrigin{source: source, space: space, index: source.sizes[space]}
		source.sizes[space]++
	})
	for index := range module.Imports {
		item := &module.Imports[index]
		if item.Kind == ExternalFunction {
			item.origin.reference = item.TypeIndex
		}
	}
	for index := range module.Functions {
		module.Functions[index].origin.reference = module.Functions[index].TypeIndex
	}
	for index := range module.Exports {
		item := &module.Exports[index]
		item.origin = &metadataOrigin{source: source, space: externalSpace(item.Kind), reference: item.Index}
	}
	for index := range module.Elements {
		module.Elements[index].origin.reference = module.Elements[index].TableIndex
	}
	for index := range module.Data {
		module.Data[index].origin.reference = module.Data[index].MemoryIndex
	}
	source.functions = module.functionMetadata(code, source.hints, true)
}

func (module *Module) indexPositions(source *metadataLayout) MetadataIndices {
	indices := MetadataIndices{source: source}
	for space, size := range source.sizes {
		positions := make([]int, size)
		for index := range positions {
			positions[index] = -1
		}
		indices.positions[space] = positions
	}
	var counts [10]int
	module.visitMetadataItems(func(space MetadataSpace, slot **metadataOrigin) {
		origin := *slot
		if origin != nil && origin.source == source && origin.space == space && indices.positions[space][origin.index] < 0 {
			indices.positions[space][origin.index] = counts[space]
		}
		counts[space]++
	})
	return indices
}

func (module *Module) metadataIndices(source *metadataLayout, code []byte) MetadataIndices {
	indices := module.indexPositions(source)
	indices.functions = module.functionMetadata(code, source.hints, false)
	return indices
}

// Derive offsets from the actual code section, including padded local declarations.
func (module *Module) functionMetadata(code []byte, hints, snapshot bool) []functionMetadata {
	parameters := make([][]ValueType, len(module.Types))
	for index, signature := range module.Types {
		parameters[index] = signature.Parameters
		if snapshot {
			parameters[index] = slices.Clone(signature.Parameters)
		}
	}
	signature := func(index uint32) functionMetadata {
		if uint64(index) >= uint64(len(parameters)) {
			return functionMetadata{}
		}
		return functionMetadata{parameters: parameters[index]}
	}
	result := make([]functionMetadata, 0, len(module.Functions)+module.ImportCount(ExternalFunction))
	for _, item := range module.Imports {
		if item.Kind == ExternalFunction {
			result = append(result, signature(item.TypeIndex))
		}
	}
	bodies := moduleReader{content: code}
	if hints && len(code) > 0 {
		bodies.octet()
		bodies = bodies.nested()
		bodies.unsigned()
	}
	for index := range module.Functions {
		function := &module.Functions[index]
		current := signature(function.TypeIndex)
		current.locals = function.Locals
		current.edits = function.edits
		if snapshot {
			current.locals = slices.Clone(function.Locals)
			current.code = slices.Clone(function.Code)
		}
		base := 0
		if hints {
			base = len(bodies.sized()) - len(function.Code) - 1
		}
		for offset := 0; len(module.CustomSections) > 0 && offset < len(function.Code); {
			instruction, next, valid := Decode(function.Code, offset)
			if !valid {
				break
			}
			switch instruction.Opcode {
			case OpBlock, OpLoop, OpIf:
				current.labels = append(current.labels, instruction.Opcode)
			}
			if hints && (instruction.Opcode == OpBrIf || instruction.Opcode == OpIf) {
				current.branches = append(current.branches, instruction.Opcode)
				current.offsets = append(current.offsets, uint32(base+offset))
			}
			offset = next
		}
		result = append(result, current)
	}
	return result
}

// Keep unchanged ends anchored around an insertion or deletion. Within the
// edited span equal types or opcodes are matched in occurrence order.
func matchPositions[Value comparable](before, after []Value) []int {
	if slices.Equal(before, after) {
		return nil
	}
	result := make([]int, len(before))
	start := 0
	for start < min(len(before), len(after)) && before[start] == after[start] {
		result[start] = start
		start++
	}
	oldEnd, newEnd := len(before), len(after)
	for oldEnd > start && newEnd > start && before[oldEnd-1] == after[newEnd-1] {
		oldEnd--
		newEnd--
		result[oldEnd] = newEnd
	}
	positions := make(map[Value][]int)
	for index := start; index < newEnd; index++ {
		value := after[index]
		positions[value] = append(positions[value], index)
	}
	for index := start; index < oldEnd; index++ {
		value := before[index]
		available := positions[value]
		result[index] = -1
		if len(available) > 0 {
			result[index] = available[0]
			positions[value] = available[1:]
		}
	}
	return result
}
