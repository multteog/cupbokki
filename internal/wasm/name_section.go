package wasm

import "github.com/multteog/cupbokki/internal/binary"

const (
	nameSubsectionModule    byte = 0
	nameSubsectionFunctions byte = 1
	nameSubsectionLocals    byte = 2
)

// writeNameSection appends the custom section "name" built from the Identifier and LocalNames fields.
// Empty identifiers are skipped, and nothing is written when no item has a name.
func writeNameSection(output *binary.Writer, scratch *binary.Writer, module *Module) {
	content := &binary.Writer{}
	content.Name("name")
	lengthWithoutNames := content.Length()

	if module.Identifier != "" {
		scratch.Reset()
		scratch.Name(module.Identifier)
		writeSection(content, nameSubsectionModule, scratch.Bytes)
	}
	writeFunctionNames(content, scratch, module)
	writeLocalNames(content, scratch, module)

	hasNames := content.Length() > lengthWithoutNames
	if hasNames {
		writeSection(output, sectionCustom, content.Bytes)
	}
}

func countNamed(names []string) int {
	count := 0
	for _, name := range names {
		if name != "" {
			count++
		}
	}
	return count
}

func writeFunctionNames(content *binary.Writer, scratch *binary.Writer, module *Module) {
	identifiers := make([]string, 0, len(module.Imports)+len(module.Functions))
	for position := range module.Imports {
		if module.Imports[position].Kind == ExternalFunction {
			identifiers = append(identifiers, module.Imports[position].Identifier)
		}
	}
	for position := range module.Functions {
		identifiers = append(identifiers, module.Functions[position].Identifier)
	}
	namedCount := countNamed(identifiers)
	if namedCount == 0 {
		return
	}
	scratch.Reset()
	scratch.Unsigned(uint64(namedCount))
	for functionIndex, identifier := range identifiers {
		if identifier != "" {
			scratch.Unsigned(uint64(functionIndex))
			scratch.Name(identifier)
		}
	}
	writeSection(content, nameSubsectionFunctions, scratch.Bytes)
}

func writeLocalNames(content *binary.Writer, scratch *binary.Writer, module *Module) {
	functionsWithNames := 0
	for position := range module.Functions {
		if countNamed(module.Functions[position].LocalNames) > 0 {
			functionsWithNames++
		}
	}
	if functionsWithNames == 0 {
		return
	}
	importedFunctionCount := module.ImportCount(ExternalFunction)
	scratch.Reset()
	scratch.Unsigned(uint64(functionsWithNames))
	for position := range module.Functions {
		localNames := module.Functions[position].LocalNames
		namedCount := countNamed(localNames)
		if namedCount == 0 {
			continue
		}
		scratch.Unsigned(uint64(importedFunctionCount + position))
		scratch.Unsigned(uint64(namedCount))
		for localIndex, name := range localNames {
			if name != "" {
				scratch.Unsigned(uint64(localIndex))
				scratch.Name(name)
			}
		}
	}
	writeSection(content, nameSubsectionLocals, scratch.Bytes)
}
