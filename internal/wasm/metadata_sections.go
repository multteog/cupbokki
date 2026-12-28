package wasm

import (
	"bytes"
	"cmp"
	"slices"

	"github.com/multteog/cupbokki/internal/binary"
)

const (
	nameSubsectionLabels byte = 3
	branchHintSection         = "metadata.code.branch_hint"
)

type metadataEntry struct {
	index   uint32
	content []byte
}

type indexLookup func(uint32) (uint32, bool)

// Keep untouched maps byte-for-byte, including padding. Reorder changed maps
// by destination index and omit entries whose original item was removed.
func rewriteIndexMap(reader *moduleReader, lookup indexLookup, readValue func(uint32, uint32, bool) []byte) []byte {
	start := reader.position
	var entries []metadataEntry
	changed := false
	var previous uint32
	first := true
	reader.vector(func() {
		original := reader.unsigned()
		if !first && original <= previous {
			reader.reject("unordered metadata indices")
			return
		}
		first = false
		previous = original
		current, keep := lookup(original)
		valueStart := reader.position
		content := readValue(original, current, keep)
		if !keep {
			changed = true
			return
		}
		if current != original || !bytes.Equal(content, reader.content[valueStart:reader.position]) {
			changed = true
		}
		entries = append(entries, metadataEntry{current, content})
	})
	if !changed || reader.failure != nil {
		return reader.content[start:reader.position]
	}
	slices.SortFunc(entries, func(left, right metadataEntry) int { return cmp.Compare(left.index, right.index) })
	var output binary.Writer
	output.Unsigned(uint64(len(entries)))
	for _, entry := range entries {
		output.Unsigned(uint64(entry.index))
		output.Raw(entry.content)
	}
	return output.Bytes
}

func positionsLookup(positions []int, offset int) indexLookup {
	return func(original uint32) (uint32, bool) {
		if positions == nil {
			return uint32(offset) + original, true
		}
		if uint64(original) >= uint64(len(positions)) || positions[original] < 0 {
			return 0, false
		}
		return uint32(offset + positions[original]), true
	}
}

func localLookup(before, after functionMetadata) indexLookup {
	parameters := positionsLookup(matchPositions(before.parameters, after.parameters), 0)
	locals := positionsLookup(after.edits.localPositions(before.locals, after.locals), len(after.parameters))
	return func(original uint32) (uint32, bool) {
		if uint64(original) < uint64(len(before.parameters)) {
			return parameters(original)
		}
		return locals(original - uint32(len(before.parameters)))
	}
}

func branchLookup(reader *moduleReader, before, after functionMetadata) indexLookup {
	positions := positionsLookup(after.edits.hintPositions(before.branches, after.branches), 0)
	return func(original uint32) (uint32, bool) {
		index, found := slices.BinarySearch(before.offsets, original)
		if !found {
			reader.reject("invalid hint offset")
			return 0, false
		}
		current, keep := positions(uint32(index))
		if !keep {
			return 0, false
		}
		return after.offsets[current], true
	}
}

func (indices *MetadataIndices) rewriteMap(payload []byte, kind byte, hints bool) []byte {
	reader := moduleReader{content: payload}
	nested := kind == nameSubsectionLocals || kind == nameSubsectionLabels || hints
	space := MetadataSpace(kind)
	if nested {
		space = FunctionNames
	}
	lookup := func(original uint32) (uint32, bool) {
		if uint64(original) >= uint64(len(indices.positions[space])) {
			reader.reject("metadata index out of range")
			return 0, false
		}
		return indices.Lookup(space, original)
	}
	readValue := func(_, _ uint32, _ bool) []byte {
		start := reader.position
		if hints {
			if reader.unsigned() != 1 || reader.unsigned() > 1 {
				reader.reject("invalid branch hint")
			}
		} else {
			reader.name()
		}
		return reader.content[start:reader.position]
	}
	readEntry := readValue
	if nested {
		readEntry = func(original, current uint32, keep bool) []byte {
			if reader.failure != nil {
				return nil
			}
			inner := func(index uint32) (uint32, bool) { return index, true }
			if keep {
				before, after := indices.source.functions[original], indices.functions[current]
				switch {
				case hints:
					inner = branchLookup(&reader, before, after)
				case kind == nameSubsectionLocals:
					inner = localLookup(before, after)
				default:
					inner = positionsLookup(after.edits.labelPositions(before.labels, after.labels), 0)
				}
			}
			return rewriteIndexMap(&reader, inner, readValue)
		}
	}
	content := rewriteIndexMap(&reader, lookup, readEntry)
	if reader.failure != nil || reader.position != len(payload) {
		return payload
	}
	return content
}

func (indices *MetadataIndices) rewriteNames(payload []byte) []byte {
	reader := moduleReader{content: payload}
	var output binary.Writer
	copied := 0
	for reader.position < len(payload) {
		start := reader.position
		kind := reader.octet()
		content := reader.sized()
		if reader.failure != nil {
			return payload
		}
		if kind < 1 || kind > 9 {
			continue
		}
		rewritten := indices.rewriteMap(content, kind, false)
		if !bytes.Equal(rewritten, content) {
			output.Raw(payload[copied:start])
			writeSection(&output, kind, rewritten)
			copied = reader.position
		}
	}
	if copied == 0 {
		return payload
	}
	output.Raw(payload[copied:])
	return output.Bytes
}

func (module *Module) updatedSections(code []byte) []CustomSection {
	sections := slices.Clone(module.CustomSections)
	layouts := make(map[*metadataLayout]*MetadataIndices)
	for index := range sections {
		section := &sections[index]
		if section.source == nil || section.Remap == nil && section.Name != "name" && section.Name != branchHintSection {
			continue
		}
		indices := layouts[section.source]
		if indices == nil {
			mapping := module.metadataIndices(section.source, code)
			indices = &mapping
			layouts[section.source] = indices
		}
		switch {
		case section.Remap != nil:
			section.Payload = section.Remap(section.Payload, *indices)
		case section.Name == "name":
			section.Payload = indices.rewriteNames(section.Payload)
		case section.Name == branchHintSection:
			section.Payload = indices.rewriteMap(section.Payload, 1, true)
		}
	}
	return sections
}
