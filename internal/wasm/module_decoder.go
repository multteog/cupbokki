package wasm

import (
	"bytes"
	"fmt"
	"unicode/utf8"
)

type moduleReader struct {
	content        []byte
	base, position int
	failure        error
	alternate      bool
}

func (reader *moduleReader) reject(reason string) {
	if reader.failure == nil {
		reader.failure = fmt.Errorf("binary offset %d: %s", reader.base+reader.position, reason)
	}
}

func (reader *moduleReader) octet() byte {
	if reader.position >= len(reader.content) {
		reader.reject("unexpected end of input")
		return 0
	}
	value := reader.content[reader.position]
	reader.position++
	return value
}

func (reader *moduleReader) unsigned() uint32 {
	value, next, valid := readUnsigned32(reader.content, reader.position)
	if !valid {
		reader.reject("malformed unsigned integer")
		return 0
	}
	if next-reader.position > 1 && reader.content[next-1] == 0 {
		reader.alternate = true
	}
	reader.position = next
	return value
}

func (reader *moduleReader) sized() []byte {
	size := reader.unsigned()
	start := reader.position
	if uint64(size) > uint64(len(reader.content)-start) {
		reader.reject("length exceeds container")
		return nil
	}
	reader.position += int(size)
	return reader.content[start:reader.position:reader.position]
}

func (reader *moduleReader) nested() moduleReader {
	content := reader.sized()
	return moduleReader{content: content, base: reader.base + reader.position - len(content), failure: reader.failure}
}

func (reader *moduleReader) finish(child *moduleReader) {
	reader.alternate = reader.alternate || child.alternate
	if child.position != len(child.content) {
		child.reject("unconsumed bytes in section or body")
	}
	if reader.failure == nil {
		reader.failure = child.failure
	}
}

func (reader *moduleReader) name() string {
	value := reader.sized()
	if !utf8.Valid(value) {
		reader.reject("invalid UTF-8 name")
	}
	return string(value)
}

func (reader *moduleReader) vector(item func()) {
	count := reader.unsigned()
	if uint64(count) > uint64(len(reader.content)-reader.position) {
		reader.reject("vector exceeds container")
		return
	}
	for range count {
		if reader.failure != nil {
			return
		}
		item()
	}
}

func (reader *moduleReader) valueType() ValueType {
	value := reader.octet()
	if !isValueType(value) {
		reader.reject("invalid value type")
	}
	return ValueType(value)
}

func (reader *moduleReader) referenceType() ValueType {
	value := reader.octet()
	if !isReferenceType(value) {
		reader.reject("invalid reference type")
	}
	return ValueType(value)
}

func (reader *moduleReader) valueTypes() []ValueType {
	var values []ValueType
	reader.vector(func() { values = append(values, reader.valueType()) })
	return values
}

func (reader *moduleReader) flag() bool {
	value := reader.octet()
	if value > 1 {
		reader.reject("invalid flag")
	}
	return value == 1
}

func (reader *moduleReader) limits() Limits {
	limits := Limits{HasMaximum: reader.flag(), Minimum: reader.unsigned()}
	if limits.HasMaximum {
		limits.Maximum = reader.unsigned()
	}
	return limits
}

func (reader *moduleReader) tableType() TableType {
	return TableType{Element: reader.referenceType(), Limits: reader.limits()}
}

func (reader *moduleReader) globalType() GlobalType {
	return GlobalType{Type: reader.valueType(), Mutable: reader.flag()}
}

func (reader *moduleReader) kind() ExternalKind {
	kind := ExternalKind(reader.octet())
	if kind > ExternalGlobal {
		reader.reject("invalid external kind")
	}
	return kind
}

func (reader *moduleReader) readImport() Import {
	item := Import{Module: reader.name(), Name: reader.name(), Kind: reader.kind()}
	switch item.Kind {
	case ExternalFunction:
		item.TypeIndex = reader.unsigned()
	case ExternalTable:
		item.Table = reader.tableType()
	case ExternalMemory:
		item.Memory = reader.limits()
	case ExternalGlobal:
		item.Global = reader.globalType()
	}
	return item
}

func (reader *moduleReader) element() Element {
	flags := reader.unsigned()
	if flags > 7 {
		reader.reject("invalid element flags")
		return Element{}
	}
	item := Element{Type: FunctionReference, UsesExpressions: flags&4 != 0}
	switch flags & 3 {
	case 1:
		item.Mode = SegmentPassive
	case 3:
		item.Mode = SegmentDeclarative
	default:
		if flags&2 != 0 {
			item.TableIndex = reader.unsigned()
		}
		item.Offset = reader.expression(false)
	}
	if item.UsesExpressions {
		if flags != 4 {
			item.Type = reader.referenceType()
		}
		reader.vector(func() { item.Expressions = append(item.Expressions, reader.expression(false)) })
	} else {
		if flags != 0 && reader.octet() != elementKindFunction {
			reader.reject("invalid element kind")
		}
		reader.vector(func() { item.FunctionIndices = append(item.FunctionIndices, reader.unsigned()) })
	}
	if (flags == 2 || flags == 6) && item.TableIndex == 0 && item.Type == FunctionReference {
		reader.alternate = true
	}
	return item
}

func (reader *moduleReader) dataSegment() DataSegment {
	var item DataSegment
	switch reader.unsigned() {
	case 0:
		item.Offset = reader.expression(false)
	case 1:
		item.Mode = SegmentPassive
	case 2:
		item.MemoryIndex = reader.unsigned()
		if item.MemoryIndex == 0 {
			reader.alternate = true
		}
		item.Offset = reader.expression(false)
	default:
		reader.reject("invalid data flags")
	}
	item.Bytes = bytes.Clone(reader.sized())
	return item
}

type moduleDecoder struct {
	module                Module
	hasDataCount, hasCode bool
	dataCount             uint32
	remainingLocals       uint32
}

// DecodeModule reads a WebAssembly 2.0 module, including SIMD and relaxed SIMD.
// Custom sections retain their names, payloads and placement. The returned
// module owns its bytes. Call Validate separately to check types and indices.
// At most 16 Mi expanded local entries are supported across all functions.
func DecodeModule(content []byte) (*Module, error) {
	if len(content) < 8 || string(content[:8]) != "\x00asm\x01\x00\x00\x00" {
		return nil, fmt.Errorf("invalid WebAssembly magic or version")
	}
	reader := moduleReader{content: content, position: 8}
	decoder := moduleDecoder{remainingLocals: 16 << 20}
	var order [sectionDataCount + 1]byte
	for position, identifier := range sectionOrder() {
		order[identifier] = byte(position)
	}
	var previous byte
	var preceding byte
	var original sectionBytes
	for reader.position < len(content) && reader.failure == nil {
		start := reader.position
		identifier := reader.octet()
		if int(identifier) >= len(order) {
			reader.reject("unknown section")
			break
		}
		if identifier != sectionCustom {
			if order[identifier] <= previous {
				reader.reject("duplicate or out-of-order section")
				break
			}
			previous = order[identifier]
		}
		section := reader.nested()
		if identifier == sectionCustom {
			name := section.name()
			if section.failure == nil {
				decoder.module.CustomSections = append(decoder.module.CustomSections, CustomSection{
					Name: name, Payload: bytes.Clone(section.content[section.position:]), AfterSection: preceding,
					sizeWidth: section.base - start - 1, nameWidth: section.position - len(name),
				})
			}
			section.position = len(section.content)
		} else {
			// The standard writer omits empty vector sections.
			if identifier != sectionStart && identifier != sectionDataCount && len(section.content) > 0 && section.content[0] == 0 {
				section.alternate = true
			}
			decoder.section(identifier, &section)
			original[identifier] = content[start:reader.position]
			preceding = identifier
		}
		reader.finish(&section)
	}
	if !decoder.hasCode && len(decoder.module.Functions) != 0 {
		reader.reject("missing code section")
	}
	if decoder.hasDataCount && uint64(decoder.dataCount) != uint64(len(decoder.module.Data)) {
		reader.reject("inconsistent data count")
	}
	if reader.failure != nil {
		return nil, reader.failure
	}
	decoder.module.explicitDataCount = decoder.hasDataCount
	decoder.module.trackReferences(original[sectionCode])
	if reader.alternate {
		decoder.module.rememberEncodings(original)
	}
	return &decoder.module, nil
}

func (decoder *moduleDecoder) section(identifier byte, reader *moduleReader) {
	module := &decoder.module
	switch identifier {
	case sectionType:
		reader.vector(func() {
			if reader.octet() != functionTypeMarker {
				reader.reject("expected function type")
				return
			}
			module.Types = append(module.Types, FunctionType{Parameters: reader.valueTypes(), Results: reader.valueTypes()})
		})
	case sectionImport:
		reader.vector(func() { module.Imports = append(module.Imports, reader.readImport()) })
	case sectionFunction:
		reader.vector(func() { module.Functions = append(module.Functions, Function{TypeIndex: reader.unsigned()}) })
	case sectionTable:
		reader.vector(func() { module.Tables = append(module.Tables, Table{Type: reader.tableType()}) })
	case sectionMemory:
		reader.vector(func() { module.Memories = append(module.Memories, Memory{Limits: reader.limits()}) })
	case sectionGlobal:
		reader.vector(func() {
			module.Globals = append(module.Globals, Global{Type: reader.globalType(), Initializer: reader.expression(false)})
		})
	case sectionExport:
		reader.vector(func() {
			module.Exports = append(module.Exports, Export{Name: reader.name(), Kind: reader.kind(), Index: reader.unsigned()})
		})
	case sectionStart:
		module.Start = reader.unsigned()
		module.HasStart = true
	case sectionElement:
		reader.vector(func() { module.Elements = append(module.Elements, reader.element()) })
	case sectionDataCount:
		decoder.hasDataCount = true
		decoder.dataCount = reader.unsigned()
	case sectionCode:
		decoder.hasCode = true
		if uint64(reader.unsigned()) != uint64(len(module.Functions)) {
			reader.reject("inconsistent function and code counts")
			return
		}
		for index := range module.Functions {
			body := reader.nested()
			decoder.function(&body, &module.Functions[index])
			reader.finish(&body)
			if reader.failure != nil {
				return
			}
		}
	case sectionData:
		reader.vector(func() { module.Data = append(module.Data, reader.dataSegment()) })
	}
}
