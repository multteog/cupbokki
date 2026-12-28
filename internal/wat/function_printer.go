package wat

import (
	"strconv"

	"github.com/multteog/cupbokki/internal/wasm"
)

func isStructured(opcode wasm.Opcode) bool {
	switch opcode {
	case wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpEnd:
		return true
	}
	return false
}

// appendExpression writes a constant expression. A single plain instruction is written folded,
// " (i32.const 0)". Anything else is written flat, inside "(wrapper ...)" when wrapper is given.
func (printer *printer) appendExpression(output []byte, code []byte, wrapper string) []byte {
	first, afterFirst, firstIsWellFormed := wasm.Decode(code, 0)
	isSinglePlain := firstIsWellFormed && afterFirst == len(code) && !isStructured(first.Opcode)
	if isSinglePlain {
		output = append(output, " ("...)
		output = printer.appendInstruction(output, &first, nil)
		return append(output, ')')
	}
	if wrapper != "" {
		output = append(output, " ("...)
		output = append(output, wrapper...)
	}
	for offset := 0; offset < len(code); {
		decoded, next, wellFormed := wasm.Decode(code, offset)
		if !wellFormed {
			output = appendMalformedNote(append(output, ' '), offset)
			break
		}
		output = append(output, ' ')
		output = printer.appendInstruction(output, &decoded, nil)
		offset = next
	}
	if wrapper != "" {
		output = append(output, ')')
	}
	return output
}

func appendMalformedNote(output []byte, offset int) []byte {
	output = append(output, "(; malformed instruction bytes at offset "...)
	output = appendUnsigned(output, uint64(offset))
	return append(output, " ;)"...)
}

// function prints one function definition into its own buffer.
func (printer *printer) function(position int) []byte {
	module := printer.module
	function := &module.Functions[position]
	functionIndex := printer.importedFunctionCount + position
	output := make([]byte, 0, 96+8*len(function.Code))
	output = append(output, fieldIndentation+"(func"...)
	output = appendDeclaredName(output, printer.functionNames, functionIndex)
	output = appendTypeUse(output, function.TypeIndex)

	// Local names count parameters first, so they are only usable when the type is known.
	var localNames []string
	typeIsKnown := int64(function.TypeIndex) < int64(len(module.Types))
	parameterCount := 0
	if typeIsKnown {
		signature := &module.Types[function.TypeIndex]
		parameterCount = len(signature.Parameters)
		localCount := parameterCount + len(function.Locals)
		declaredNames := function.LocalNames
		if len(declaredNames) > localCount {
			declaredNames = declaredNames[:localCount]
		}
		localNames = uniqueNames(declaredNames)
		output = appendNamedTypes(output, "param", signature.Parameters, localNames, " ")
		output = appendNamedTypes(output, "result", signature.Results, nil, " ")
	}
	namesOfLocals := localNames
	if len(namesOfLocals) > parameterCount {
		namesOfLocals = namesOfLocals[parameterCount:]
	} else {
		namesOfLocals = nil
	}
	output = appendNamedTypes(output, "local", function.Locals, namesOfLocals, "\n"+bodyIndentation)
	output = append(output, '\n')
	output = printer.appendBody(output, function.Code, localNames)
	return append(output, fieldIndentation+")\n"...)
}

// deepestIndentation is the number of block levels the printer indents by. Blocks nested more
// deeply stay at that column, so that the text of a function grows with its instructions and
// not with the square of its nesting.
const deepestIndentation = 100

func (printer *printer) appendBody(output []byte, code []byte, localNames []string) []byte {
	depth := 0
	appendIndentation := func(levels int) {
		output = append(output, bodyIndentation...)
		for level := 0; level < levels && level < deepestIndentation; level++ {
			output = append(output, blockIndentation...)
		}
	}
	for offset := 0; offset < len(code); {
		decoded, next, wellFormed := wasm.Decode(code, offset)
		if !wellFormed {
			appendIndentation(depth)
			output = appendMalformedNote(output, offset)
			output = append(output, '\n')
			break
		}
		closesBlock := decoded.Opcode == wasm.OpEnd || decoded.Opcode == wasm.OpElse
		if closesBlock && depth > 0 {
			depth--
		}
		appendIndentation(depth)
		output = printer.appendInstruction(output, &decoded, localNames)
		output = append(output, '\n')
		opensBlock := decoded.Opcode == wasm.OpElse || decoded.Instruction.Immediate == wasm.ImmediateBlock
		if opensBlock {
			depth++
		}
		offset = next
	}
	return output
}

func appendHexadecimal(output []byte, value uint64, digits int) []byte {
	output = append(output, " 0x"...)
	for digit := digits - 1; digit >= 0; digit-- {
		output = append(output, hexadecimalDigits[(value>>(4*uint(digit)))&0x0F])
	}
	return output
}

func appendMemoryArgument(output []byte, decoded *wasm.Decoded) []byte {
	if decoded.Offset != 0 {
		output = append(output, " offset="...)
		output = appendUnsigned(output, uint64(decoded.Offset))
	}
	if decoded.Alignment == decoded.Instruction.NaturalAlignment {
		return output
	}
	const largestWritableExponent = 31
	if decoded.Alignment > largestWritableExponent {
		output = append(output, " (; alignment exponent "...)
		output = appendUnsigned(output, uint64(decoded.Alignment))
		return append(output, " cannot be written ;)"...)
	}
	output = append(output, " align="...)
	return appendUnsigned(output, uint64(1)<<decoded.Alignment)
}

// appendInstruction writes one instruction with its immediates in the flat form.
func (printer *printer) appendInstruction(output []byte, decoded *wasm.Decoded, localNames []string) []byte {
	output = append(output, decoded.Instruction.Name...)
	switch decoded.Instruction.Immediate {
	case wasm.ImmediateBlock:
		switch decoded.Block.Kind {
		case wasm.BlockValue:
			output = append(output, " (result"...)
			output = appendValueTypes(output, []wasm.ValueType{decoded.Block.Value})
			output = append(output, ')')
		case wasm.BlockTypeIndex:
			output = appendTypeUse(output, decoded.Block.Index)
		}
	case wasm.ImmediateLabel:
		output = appendReference(output, nil, decoded.Index)
	case wasm.ImmediateBranchTable:
		for _, label := range decoded.Labels {
			output = appendReference(output, nil, label)
		}
		output = appendReference(output, nil, decoded.Index)
	case wasm.ImmediateFunction:
		output = appendReference(output, printer.functionNames, decoded.Index)
	case wasm.ImmediateCallIndirect:
		if decoded.SecondIndex != 0 {
			output = appendReference(output, printer.tableNames, decoded.SecondIndex)
		}
		output = appendTypeUse(output, decoded.Index)
	case wasm.ImmediateLocal:
		output = appendReference(output, localNames, decoded.Index)
	case wasm.ImmediateGlobal:
		output = appendReference(output, printer.globalNames, decoded.Index)
	case wasm.ImmediateTable:
		output = appendReference(output, printer.tableNames, decoded.Index)
	case wasm.ImmediateTablePair:
		output = appendReference(output, printer.tableNames, decoded.Index)
		output = appendReference(output, printer.tableNames, decoded.SecondIndex)
	case wasm.ImmediateElementTable:
		output = appendReference(output, printer.tableNames, decoded.SecondIndex)
		output = appendReference(output, printer.elementNames, decoded.Index)
	case wasm.ImmediateElement:
		output = appendReference(output, printer.elementNames, decoded.Index)
	case wasm.ImmediateMemory:
		if decoded.Index != 0 {
			output = appendReference(output, printer.memoryNames, decoded.Index)
		}
	case wasm.ImmediateMemoryPair:
		if decoded.Index != 0 || decoded.SecondIndex != 0 {
			output = appendReference(output, printer.memoryNames, decoded.Index)
			output = appendReference(output, printer.memoryNames, decoded.SecondIndex)
		}
	case wasm.ImmediateDataMemory:
		if decoded.SecondIndex != 0 {
			output = appendReference(output, printer.memoryNames, decoded.SecondIndex)
		}
		output = appendReference(output, printer.dataNames, decoded.Index)
	case wasm.ImmediateData:
		output = appendReference(output, printer.dataNames, decoded.Index)
	case wasm.ImmediateMemoryAccess:
		output = appendMemoryArgument(output, decoded)
	case wasm.ImmediateMemoryAccessLane:
		output = appendMemoryArgument(output, decoded)
		output = appendReference(output, nil, uint32(decoded.Lane))
	case wasm.ImmediateLane:
		output = appendReference(output, nil, uint32(decoded.Lane))
	case wasm.ImmediateI32:
		output = append(output, ' ')
		output = strconv.AppendInt(output, int64(decoded.I32), 10)
	case wasm.ImmediateI64:
		output = append(output, ' ')
		output = strconv.AppendInt(output, decoded.I64, 10)
	case wasm.ImmediateF32:
		output = append(output, ' ')
		output = appendFloat32(output, decoded.F32Bits)
	case wasm.ImmediateF64:
		output = append(output, ' ')
		output = appendFloat64(output, decoded.F64Bits)
	case wasm.ImmediateBytes16:
		output = append(output, " i32x4"...)
		for lane := 0; lane < 4; lane++ {
			bytes := decoded.Bytes16[4*lane : 4*lane+4]
			value := uint64(bytes[0]) | uint64(bytes[1])<<8 | uint64(bytes[2])<<16 | uint64(bytes[3])<<24
			output = appendHexadecimal(output, value, 8)
		}
	case wasm.ImmediateShuffle:
		for _, lane := range decoded.Bytes16 {
			output = appendReference(output, nil, uint32(lane))
		}
	case wasm.ImmediateSelectTypes:
		output = append(output, " (result"...)
		output = appendValueTypes(output, decoded.Types)
		output = append(output, ')')
	case wasm.ImmediateReferenceType:
		if decoded.ReferenceType == wasm.ExternalReference {
			output = append(output, " extern"...)
		} else {
			output = append(output, " func"...)
		}
	}
	return output
}
