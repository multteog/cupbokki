package wasm

import "strconv"

// describeItem names an item for a message, for example "function 3 ($add)".
func describeItem(kind string, index int, identifier string) string {
	description := kind + " " + strconv.Itoa(index)
	if identifier != "" {
		description += " ($" + identifier + ")"
	}
	return description
}

func describeTypes(types []ValueType) string {
	description := "["
	for position, valueType := range types {
		if position > 0 {
			description += " "
		}
		description += describeType(valueType)
	}
	return description + "]"
}

func describeType(valueType ValueType) string {
	if valueType == unknownType {
		return "unknown"
	}
	if !isValueType(byte(valueType)) {
		return hexadecimalByte(byte(valueType))
	}
	return valueType.Name()
}

func hexadecimalByte(value byte) string {
	const digits = "0123456789ABCDEF"
	return string([]byte{'0', 'x', digits[value>>4], digits[value&0x0F]})
}

func unsignedText(value uint32) string {
	return strconv.FormatUint(uint64(value), 10)
}

// itemOwner names an item of the module. The text is built only when a message needs it,
// so checking a valid item costs no allocation.
type itemOwner struct {
	kind       string
	index      int
	identifier string
}

func (owner itemOwner) text() string {
	return describeItem(owner.kind, owner.index, owner.identifier)
}

func describeExport(position int, export *Export) string {
	return "export " + strconv.Itoa(position) + " (" + strconv.Quote(export.Name) + ")"
}
