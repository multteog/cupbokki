package wasm

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/binary"
)

type sectionBytes [sectionDataCount + 1][]byte

// Data count precedes code and data despite its higher section identifier.
func sectionOrder() [sectionDataCount + 1]byte {
	return [...]byte{
		sectionCustom, sectionType, sectionImport, sectionFunction, sectionTable,
		sectionMemory, sectionGlobal, sectionExport, sectionStart, sectionElement,
		sectionDataCount, sectionCode, sectionData,
	}
}

type sectionEncoding struct {
	identifier         byte
	standard, original []byte
}

// Only called on the output of encodeStandardSections.
func splitStandardSections(content []byte) sectionBytes {
	var sections sectionBytes
	reader := moduleReader{content: content, position: 8}
	for reader.position < len(content) {
		start := reader.position
		identifier := reader.octet()
		reader.sized()
		if reader.failure != nil {
			panic(reader.failure)
		}
		sections[identifier] = content[start:reader.position]
	}
	return sections
}

// An empty vector, padded LEB, or a different grouping of locals can encode
// the same fields. Remember only sections that the ordinary writer normalizes.
func (module *Module) rememberEncodings(original sectionBytes) {
	standard := splitStandardSections(encodeStandardSections(module, nil))
	for identifier, content := range original {
		if !bytes.Equal(content, standard[identifier]) {
			module.alternateSections = append(module.alternateSections, sectionEncoding{
				identifier: byte(identifier), standard: bytes.Clone(standard[identifier]), original: bytes.Clone(content),
			})
		}
	}
}

func (module *Module) hasNameSection() bool {
	for _, section := range module.CustomSections {
		if section.Name == "name" {
			return true
		}
	}
	return false
}

func (module *Module) restoreLayout(content []byte) []byte {
	sections := splitStandardSections(content)
	for _, alternate := range module.alternateSections {
		if bytes.Equal(sections[alternate.identifier], alternate.standard) {
			sections[alternate.identifier] = alternate.original
		}
	}
	output := binary.Writer{Bytes: make([]byte, 0, len(content))}
	custom := module.updatedSections(sections[sectionCode])
	output.Raw(content[:8])
	for _, identifier := range sectionOrder() {
		output.Raw(sections[identifier])
		for index := range custom {
			section := &custom[index]
			if section.AfterSection == identifier || (identifier == sectionData && section.AfterSection > sectionDataCount) {
				section.write(&output)
			}
		}
	}
	return output.Bytes
}

func (section *CustomSection) write(output *binary.Writer) {
	length := uint64(len(section.Name))
	width := max(binary.UnsignedLength(length), section.nameWidth)
	output.Byte(sectionCustom)
	writePaddedLength(output, uint64(width)+length+uint64(len(section.Payload)), section.sizeWidth)
	writePaddedLength(output, length, width)
	output.Bytes = append(output.Bytes, section.Name...)
	output.Raw(section.Payload)
}

func writePaddedLength(output *binary.Writer, value uint64, width int) {
	start := output.Length()
	output.Unsigned(value)
	for output.Length()-start < width {
		output.Bytes[output.Length()-1] |= 0x80
		output.Byte(0)
	}
}
