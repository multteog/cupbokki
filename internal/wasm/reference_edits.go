package wasm

import (
	"fmt"
	"slices"

	"github.com/multteog/cupbokki/internal/parallel"
)

// Original items retain references in the input index spaces. Inserted items
// use current indices. Explicit edits to scalar targets override tracking.
type referenceEdit struct {
	indices *MetadataIndices
	failure error
}

func (edit *referenceEdit) index(space MetadataSpace, original uint32) uint32 {
	if space == 0 || uint64(original) >= uint64(len(edit.indices.positions[space])) {
		return original
	}
	current, found := edit.indices.Lookup(space, original)
	if !found && edit.failure == nil {
		names := [10]string{1: "function", 4: "type", 5: "table", 6: "memory", 7: "global", 8: "element segment", 9: "data segment"}
		edit.failure = fmt.Errorf("reference to deleted %s %d", names[space], original)
	}
	return current
}

func (edit *referenceEdit) tracks(origin *metadataOrigin) bool {
	return origin != nil && origin.source == edit.indices.source
}

func (edit *referenceEdit) scalar(origin *metadataOrigin, space MetadataSpace, original uint32) uint32 {
	if !edit.tracks(origin) || origin.reference != original {
		return original
	}
	return edit.index(space, original)
}

func (module *Module) referencesMoved() bool {
	source := module.source
	var counts [10]int
	moved := false
	module.visitMetadataItems(func(space MetadataSpace, slot **metadataOrigin) {
		origin := *slot
		if origin == nil || origin.source != source || origin.space != space || origin.index != counts[space] {
			moved = true
		}
		counts[space]++
	})
	if moved || counts != source.sizes {
		return true
	}
	for index := range module.Functions {
		function := &module.Functions[index]
		before := source.functions[function.origin.index]
		if function.edits != nil || !slices.Equal(before.code, function.Code) || !slices.Equal(before.locals, function.Locals) {
			return true
		}
		if uint64(function.TypeIndex) < uint64(len(module.Types)) && !slices.Equal(before.parameters, module.Types[function.TypeIndex].Parameters) {
			return true
		}
	}
	return false
}

// ResolveReferences returns a read-only view for validation, printing or encoding.
// The view can share storage with the source. An edit that removes a referenced
// item fails instead of binding the reference to its former neighbour.
func (module *Module) ResolveReferences(pool *parallel.Pool) (*Module, error) {
	if module == nil || module.source == nil || !module.referencesMoved() {
		return module, nil
	}
	indices := module.indexPositions(module.source)
	edit := referenceEdit{indices: &indices}
	result := *module
	result.source = nil
	result.Imports = slices.Clone(module.Imports)
	for index := range result.Imports {
		item := &result.Imports[index]
		if item.Kind == ExternalFunction && item.origin != nil && item.origin.space == FunctionNames {
			item.TypeIndex = edit.scalar(item.origin, TypeNames, item.TypeIndex)
		}
	}
	result.Exports = slices.Clone(module.Exports)
	for index := range result.Exports {
		item := &result.Exports[index]
		space := externalSpace(item.Kind)
		if item.origin != nil && item.origin.space == space {
			item.Index = edit.scalar(item.origin, space, item.Index)
		}
	}
	if module.HasStart && module.source.hasStart && module.Start == module.source.start {
		result.Start = edit.index(FunctionNames, module.Start)
	}
	result.Globals = slices.Clone(module.Globals)
	for index := range result.Globals {
		item := &result.Globals[index]
		if edit.tracks(item.origin) {
			item.Initializer = edit.expression(item.Initializer, nil)
		}
	}
	result.Elements = slices.Clone(module.Elements)
	for index := range result.Elements {
		item := &result.Elements[index]
		if !edit.tracks(item.origin) {
			continue
		}
		if item.Mode == SegmentActive {
			item.TableIndex = edit.scalar(item.origin, TableNames, item.TableIndex)
			item.Offset = edit.expression(item.Offset, nil)
		}
		if item.UsesExpressions {
			item.Expressions = slices.Clone(item.Expressions)
			for position, content := range item.Expressions {
				item.Expressions[position] = edit.expression(content, nil)
			}
		} else {
			item.FunctionIndices = slices.Clone(item.FunctionIndices)
			for position, target := range item.FunctionIndices {
				item.FunctionIndices[position] = edit.index(FunctionNames, target)
			}
		}
	}
	result.Data = slices.Clone(module.Data)
	for index := range result.Data {
		item := &result.Data[index]
		if item.Mode == SegmentActive && edit.tracks(item.origin) {
			item.MemoryIndex = edit.scalar(item.origin, MemoryNames, item.MemoryIndex)
			item.Offset = edit.expression(item.Offset, nil)
		}
	}
	if edit.failure != nil {
		return nil, edit.failure
	}
	result.Functions = slices.Clone(module.Functions)
	failures := make([]error, len(result.Functions))
	pool.Each(len(result.Functions), func(index int) {
		function := &result.Functions[index]
		if !edit.tracks(function.origin) {
			return
		}
		current := referenceEdit{indices: &indices}
		function.TypeIndex = current.scalar(function.origin, TypeNames, function.TypeIndex)
		before := module.source.functions[function.origin.index]
		after := functionMetadata{locals: function.Locals, edits: function.edits}
		if uint64(function.TypeIndex) < uint64(len(module.Types)) {
			after.parameters = module.Types[function.TypeIndex].Parameters
		}
		locals := localLookup(before, after)
		if current.failure == nil && (!slices.Equal(before.code, function.Code) || function.edits != nil && function.edits.labels != nil) {
			function.Code, current.failure = function.rewriteBranches(before.code)
		}
		function.Code = current.expression(function.Code, locals)
		if len(function.LocalNames) > 0 {
			names := make([]string, len(after.parameters)+len(after.locals))
			for position, name := range function.LocalNames {
				if target, found := locals(uint32(position)); found && uint64(target) < uint64(len(names)) {
					names[target] = name
				}
			}
			function.LocalNames = names
		}
		failures[index] = current.failure
	})
	for index, failure := range failures {
		if failure != nil {
			return nil, fmt.Errorf("defined function %d: %w", index, failure)
		}
	}
	return &result, nil
}
