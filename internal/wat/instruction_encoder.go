package wat

import (
	"math"

	"github.com/multteog/cupbokki/internal/binary"
	"github.com/multteog/cupbokki/internal/wasm"
)

// labelFrame is one open block, loop or if. namePosition is the token of its $label or unnamed.
type labelFrame struct {
	namePosition    int
	keywordPosition int
	isIf            bool
	sawElse         bool
}

// bodyEncoder turns the instructions of one function body or constant expression into bytes.
// Each encoder owns its Body, label stack and pending list; the text and the scope it reads are
// shared and never written while encoders run, so encoders may work on different goroutines.
// An encoder stops at its first error.
type bodyEncoder struct {
	text             *sourceText
	scope            *moduleScope
	body             wasm.Body
	localIndexByName map[string]uint32
	labels           []labelFrame
	pending          []pendingType
	failed           bool
	// deferred is set when the body stopped, without an error, at a type use only the sequential stage can resolve.
	deferred bool
}

func (encoder *bodyEncoder) fail(code string, position int, message string) {
	encoder.failWithHelp(code, position, message, "")
}

func (encoder *bodyEncoder) failWithHelp(code string, position int, message string, help string) {
	if !encoder.failed {
		encoder.text.reportWithHelp(code, position, message, help)
	}
	encoder.failed = true
}

func (encoder *bodyEncoder) failExpected(position int, wanted string) {
	encoder.fail(CodeUnexpectedToken, position, "expected "+wanted+", found "+encoder.text.describe(position))
}

// sequence encodes flat and folded instructions up to the closing parenthesis at limit.
func (encoder *bodyEncoder) sequence(position int, limit int) {
	text := encoder.text
	openAtStart := len(encoder.labels)
	for position < limit && !encoder.failed {
		switch text.kindAt(position) {
		case tokenOpen:
			position = encoder.folded(position)
		case tokenKeyword:
			position = encoder.flat(position, openAtStart)
		default:
			encoder.failExpected(position, "an instruction")
		}
	}
	if encoder.failed {
		return
	}
	if len(encoder.labels) > openAtStart {
		unclosed := encoder.labels[len(encoder.labels)-1]
		encoder.fail(CodeMissingEnd, unclosed.keywordPosition, "this "+string(text.bytesAt(unclosed.keywordPosition))+" has no matching end")
	}
}

// flat encodes the flat instruction at position and returns the position after it.
// openAtStart is the label depth the enclosing sequence began with; "end" cannot go below it.
func (encoder *bodyEncoder) flat(position int, openAtStart int) int {
	text := encoder.text
	switch string(text.bytesAt(position)) {
	case "block":
		return encoder.flatBlock(position, wasm.OpBlock)
	case "loop":
		return encoder.flatBlock(position, wasm.OpLoop)
	case "if":
		return encoder.flatBlock(position, wasm.OpIf)
	case "else":
		hasOpenIf := len(encoder.labels) > openAtStart && encoder.labels[len(encoder.labels)-1].isIf && !encoder.labels[len(encoder.labels)-1].sawElse
		if !hasOpenIf {
			encoder.fail(CodeUnexpectedEnd, position, "this else does not belong to an open if")
			return position
		}
		encoder.labels[len(encoder.labels)-1].sawElse = true
		encoder.body.Op(wasm.OpElse)
		return encoder.closingLabel(position + 1)
	case "end":
		if len(encoder.labels) <= openAtStart {
			encoder.fail(CodeUnexpectedEnd, position, "this end closes no block, loop or if")
			return position
		}
		encoder.body.Op(wasm.OpEnd)
		next := encoder.closingLabel(position + 1)
		encoder.labels = encoder.labels[:len(encoder.labels)-1]
		return next
	}
	return encoder.plain(position)
}

// closingLabel checks the optional $label after "else" or "end" against the innermost block.
func (encoder *bodyEncoder) closingLabel(position int) int {
	text := encoder.text
	if text.kindAt(position) != tokenIdentifier {
		return position
	}
	frame := encoder.labels[len(encoder.labels)-1]
	matches := frame.namePosition != unnamed && string(text.bytesAt(frame.namePosition)) == string(text.bytesAt(position))
	if !matches {
		encoder.failWithHelp(CodeLabelMismatch, position, "the label "+string(text.bytesAt(position))+" does not match the label of the block it closes",
			"write the label the block was opened with, or leave it out")
	}
	return position + 1
}

type blockHeader struct {
	frame labelFrame
	use   typeUse
}

// readBlockHeader reads the optional label and the block type after block, loop or if.
func (encoder *bodyEncoder) readBlockHeader(keywordPosition int, isIf bool) blockHeader {
	text := encoder.text
	header := blockHeader{frame: labelFrame{namePosition: unnamed, keywordPosition: keywordPosition, isIf: isIf}}
	position := keywordPosition + 1
	if text.kindAt(position) == tokenIdentifier {
		header.frame.namePosition = position
		position++
	}
	if !encoder.failed {
		header.use = encoder.scope.typeUse(text, position, nil, false)
		encoder.failed = !header.use.valid
		encoder.deferred = header.use.deferred
	}
	return header
}

// writeBlock writes block, loop or if with its type and opens its label.
func (encoder *bodyEncoder) writeBlock(opcode wasm.Opcode, header blockHeader) {
	signature := header.use.signature
	fitsShortForm := !header.use.hasIndex && len(signature.Parameters) == 0 && len(signature.Results) <= 1
	switch {
	case fitsShortForm && len(signature.Results) == 0:
		encoder.body.OpBlock(opcode, wasm.BlockType{Kind: wasm.BlockEmpty})
	case fitsShortForm:
		encoder.body.OpBlock(opcode, wasm.BlockType{Kind: wasm.BlockValue, Value: signature.Results[0]})
	case header.use.resolved:
		encoder.body.OpBlock(opcode, wasm.BlockType{Kind: wasm.BlockTypeIndex, Index: header.use.index})
	default:
		encoder.body.Op(opcode)
		encoder.pending = append(encoder.pending, pendingType{codeOffset: encoder.body.Length(), signature: signature, signedEncoding: true})
	}
	encoder.labels = append(encoder.labels, header.frame)
}

func (encoder *bodyEncoder) flatBlock(position int, opcode wasm.Opcode) int {
	header := encoder.readBlockHeader(position, opcode == wasm.OpIf)
	if encoder.failed {
		return position
	}
	encoder.writeBlock(opcode, header)
	return header.use.next
}

func (encoder *bodyEncoder) index(position int, names map[string]uint32, what string) uint32 {
	if encoder.failed {
		return 0
	}
	value, valid := encoder.text.index(position, names, what)
	encoder.failed = !valid
	return value
}

// indexOrZero reads an index when one is written and returns the position after it.
func (encoder *bodyEncoder) indexOrZero(position int, names map[string]uint32, what string) (uint32, int) {
	if !encoder.text.isIndex(position) {
		return 0, position
	}
	return encoder.index(position, names, what), position + 1
}

// indexPairOrZeros reads two indices when the first is written.
func (encoder *bodyEncoder) indexPairOrZeros(position int, names map[string]uint32, what string) (uint32, uint32, int) {
	if !encoder.text.isIndex(position) {
		return 0, 0, position
	}
	first := encoder.index(position, names, what)
	second := encoder.index(position+1, names, what)
	return first, second, position + 2
}

// label resolves a label written as a depth or as the $name of an enclosing block.
func (encoder *bodyEncoder) label(position int) uint32 {
	text := encoder.text
	if text.kindAt(position) != tokenIdentifier {
		return encoder.index(position, nil, "label")
	}
	wanted := string(text.bytesAt(position))
	for depth := 0; depth < len(encoder.labels); depth++ {
		frame := encoder.labels[len(encoder.labels)-1-depth]
		if frame.namePosition != unnamed && string(text.bytesAt(frame.namePosition)) == wanted {
			return uint32(depth)
		}
	}
	encoder.fail(CodeUnknownName, position, "unknown label "+wanted)
	return 0
}

func (encoder *bodyEncoder) integerConstant(position int, bitWidth uint, typeName string) uint64 {
	text := encoder.text
	if text.kindAt(position) != tokenInteger {
		encoder.failExpected(position, "an integer")
		return 0
	}
	value, inRange := parseSignedOrUnsigned(text.bytesAt(position), bitWidth)
	if !inRange {
		encoder.fail(CodeConstantOutOfRange, position, "the constant "+string(text.bytesAt(position))+" is out of range for "+typeName)
	}
	return value
}

func (encoder *bodyEncoder) floatConstant(position int, bitSize int, typeName string) uint64 {
	text := encoder.text
	kind := text.kindAt(position)
	if kind != tokenInteger && kind != tokenFloat {
		encoder.failExpected(position, "a number")
		return 0
	}
	bits, inRange := parseFloatBits(text.bytesAt(position), bitSize)
	if !inRange {
		encoder.fail(CodeConstantOutOfRange, position, "the constant "+string(text.bytesAt(position))+" is out of range for "+typeName)
	}
	return bits
}

func (encoder *bodyEncoder) lane(position int) byte {
	text := encoder.text
	if text.kindAt(position) != tokenInteger {
		encoder.failExpected(position, "a lane index")
		return 0
	}
	value, valid := parseUnsigned(text.bytesAt(position), math.MaxUint8)
	if !valid {
		encoder.fail(CodeConstantOutOfRange, position, "the lane index "+string(text.bytesAt(position))+" is not an unsigned 8-bit number")
	}
	return byte(value)
}

func keywordValue(word []byte, prefix string) ([]byte, bool) {
	hasPrefix := len(word) > len(prefix) && string(word[:len(prefix)]) == prefix
	if !hasPrefix {
		return nil, false
	}
	return word[len(prefix):], true
}

// memoryArgument reads "offset=N"? "align=N"? and returns the alignment exponent and the offset.
func (encoder *bodyEncoder) memoryArgument(position int, instruction *wasm.Instruction) (uint32, uint32, int) {
	text := encoder.text
	alignment := instruction.NaturalAlignment
	offset := uint32(0)
	if text.kindAt(position) == tokenKeyword {
		digits, isOffset := keywordValue(text.bytesAt(position), "offset=")
		if isOffset {
			value, valid := parseUnsigned(digits, math.MaxUint32)
			if !valid {
				encoder.fail(CodeConstantOutOfRange, position, "the offset "+string(digits)+" is not an unsigned 32-bit number")
			}
			offset = uint32(value)
			position++
		}
	}
	if text.kindAt(position) == tokenKeyword {
		digits, isAlignment := keywordValue(text.bytesAt(position), "align=")
		if isAlignment {
			value, valid := parseUnsigned(digits, math.MaxUint32)
			isPowerOfTwo := valid && value != 0 && value&(value-1) == 0
			if !isPowerOfTwo {
				encoder.failWithHelp(CodeInvalidAlignment, position, "the alignment "+string(digits)+" is not a power of two",
					"write the alignment in bytes: 1, 2, 4, 8 or 16")
			}
			alignment = 0
			for value > 1 {
				value >>= 1
				alignment++
			}
			position++
		}
	}
	return alignment, offset, position
}

func (encoder *bodyEncoder) writeUnsigned(value uint32) {
	var scratch [5]byte
	encoder.body.Raw(binary.AppendUnsigned(scratch[:0], uint64(value)))
}

// plain encodes one instruction that is not block, loop, if, else or end, with its immediates.
func (encoder *bodyEncoder) plain(position int) int {
	text := encoder.text
	scope := encoder.scope
	body := &encoder.body
	instruction, known := wasm.Lookup(string(text.bytesAt(position)))
	if !known {
		encoder.unknownInstruction(position)
		return position
	}
	opcode := instruction.Opcode
	next := position + 1
	switch instruction.Immediate {
	case wasm.ImmediateNone:
		if opcode == wasm.OpSelect && text.opens(next, "result") {
			return encoder.typedSelect(next)
		}
		body.Op(opcode)
	case wasm.ImmediateBlock:
		encoder.failExpected(position, "an instruction")
	case wasm.ImmediateLabel:
		body.OpIndex(opcode, encoder.label(next))
		next++
	case wasm.ImmediateBranchTable:
		var labels []uint32
		for text.isIndex(next) && !encoder.failed {
			labels = append(labels, encoder.label(next))
			next++
		}
		if len(labels) == 0 {
			encoder.failExpected(next, "a label")
			return next
		}
		body.OpBranchTable(opcode, labels[:len(labels)-1], labels[len(labels)-1])
	case wasm.ImmediateFunction:
		body.OpIndex(opcode, encoder.index(next, scope.functionNames, "function"))
		next++
	case wasm.ImmediateLocal:
		body.OpIndex(opcode, encoder.index(next, encoder.localIndexByName, "local"))
		next++
	case wasm.ImmediateGlobal:
		body.OpIndex(opcode, encoder.index(next, scope.globalNames, "global"))
		next++
	case wasm.ImmediateElement:
		body.OpIndex(opcode, encoder.index(next, scope.elementNames, "element segment"))
		next++
	case wasm.ImmediateData:
		body.OpIndex(opcode, encoder.index(next, scope.dataNames, "data segment"))
		next++
	case wasm.ImmediateTable:
		var table uint32
		table, next = encoder.indexOrZero(next, scope.tableNames, "table")
		body.OpIndex(opcode, table)
	case wasm.ImmediateMemory:
		var memory uint32
		memory, next = encoder.indexOrZero(next, scope.memoryNames, "memory")
		body.OpIndex(opcode, memory)
	case wasm.ImmediateTablePair:
		var destination, origin uint32
		destination, origin, next = encoder.indexPairOrZeros(next, scope.tableNames, "table")
		body.OpIndexPair(opcode, destination, origin)
	case wasm.ImmediateMemoryPair:
		var destination, origin uint32
		destination, origin, next = encoder.indexPairOrZeros(next, scope.memoryNames, "memory")
		body.OpIndexPair(opcode, destination, origin)
	case wasm.ImmediateElementTable:
		var table uint32
		if text.isIndex(next + 1) {
			table = encoder.index(next, scope.tableNames, "table")
			next++
		}
		body.OpIndexPair(opcode, encoder.index(next, scope.elementNames, "element segment"), table)
		next++
	case wasm.ImmediateDataMemory:
		var memory uint32
		if text.isIndex(next + 1) {
			memory = encoder.index(next, scope.memoryNames, "memory")
			next++
		}
		body.OpIndexPair(opcode, encoder.index(next, scope.dataNames, "data segment"), memory)
		next++
	case wasm.ImmediateCallIndirect:
		return encoder.callIndirect(next)
	case wasm.ImmediateMemoryAccess:
		var alignment, offset uint32
		alignment, offset, next = encoder.memoryArgument(next, instruction)
		body.OpMemory(opcode, alignment, offset)
	case wasm.ImmediateMemoryAccessLane:
		var alignment, offset uint32
		alignment, offset, next = encoder.memoryArgument(next, instruction)
		body.OpMemoryLane(opcode, alignment, offset, encoder.lane(next))
		next++
	case wasm.ImmediateLane:
		body.OpLane(opcode, encoder.lane(next))
		next++
	case wasm.ImmediateI32:
		body.OpI32(opcode, int32(uint32(encoder.integerConstant(next, 32, "i32"))))
		next++
	case wasm.ImmediateI64:
		body.OpI64(opcode, int64(encoder.integerConstant(next, 64, "i64")))
		next++
	case wasm.ImmediateF32:
		body.OpF32(opcode, uint32(encoder.floatConstant(next, 32, "f32")))
		next++
	case wasm.ImmediateF64:
		body.OpF64(opcode, encoder.floatConstant(next, 64, "f64"))
		next++
	case wasm.ImmediateBytes16:
		return encoder.vectorConstant(next)
	case wasm.ImmediateShuffle:
		var lanes [16]byte
		for lane := 0; lane < len(lanes) && !encoder.failed; lane++ {
			lanes[lane] = encoder.lane(next)
			next++
		}
		body.OpBytes16(opcode, lanes)
	case wasm.ImmediateReferenceType:
		switch {
		case text.isKeyword(next, "func"):
			body.OpReferenceType(opcode, wasm.FunctionReference)
		case text.isKeyword(next, "extern"):
			body.OpReferenceType(opcode, wasm.ExternalReference)
		default:
			encoder.failExpected(next, "func or extern")
		}
		next++
	default:
		encoder.failExpected(position, "an instruction")
	}
	if encoder.failed {
		return position
	}
	return next
}

// typedSelect encodes select followed by one or more (result ...) clauses.
func (encoder *bodyEncoder) typedSelect(position int) int {
	text := encoder.text
	var types []wasm.ValueType
	for text.opens(position, "result") {
		limit := text.partnerOf(position)
		var valid bool
		types, valid = text.valueTypes(position+2, limit, types)
		if !valid {
			encoder.failed = true
			return position
		}
		position = limit + 1
	}
	encoder.body.OpTypes(wasm.OpSelectTyped, types)
	return position
}

func (encoder *bodyEncoder) callIndirect(position int) int {
	table, position := encoder.indexOrZero(position, encoder.scope.tableNames, "table")
	if encoder.failed {
		return position
	}
	use := encoder.scope.typeUse(encoder.text, position, nil, false)
	if !use.valid {
		encoder.failed = true
		encoder.deferred = use.deferred
		return position
	}
	if use.resolved {
		encoder.body.OpIndexPair(wasm.OpCallIndirect, use.index, table)
		return use.next
	}
	encoder.body.Op(wasm.OpCallIndirect)
	encoder.pending = append(encoder.pending, pendingType{codeOffset: encoder.body.Length(), signature: use.signature})
	encoder.writeUnsigned(table)
	return use.next
}

type vectorShape struct {
	laneCount int
	laneBits  uint
	isFloat   bool
}

func vectorShapeNamed(word []byte) (vectorShape, bool) {
	switch string(word) {
	case "i8x16":
		return vectorShape{laneCount: 16, laneBits: 8}, true
	case "i16x8":
		return vectorShape{laneCount: 8, laneBits: 16}, true
	case "i32x4":
		return vectorShape{laneCount: 4, laneBits: 32}, true
	case "i64x2":
		return vectorShape{laneCount: 2, laneBits: 64}, true
	case "f32x4":
		return vectorShape{laneCount: 4, laneBits: 32, isFloat: true}, true
	case "f64x2":
		return vectorShape{laneCount: 2, laneBits: 64, isFloat: true}, true
	}
	return vectorShape{}, false
}

// vectorConstant encodes the immediates of v128.const: a shape and one number per lane.
func (encoder *bodyEncoder) vectorConstant(position int) int {
	text := encoder.text
	shape, known := vectorShape{}, false
	if text.kindAt(position) == tokenKeyword {
		shape, known = vectorShapeNamed(text.bytesAt(position))
	}
	if !known {
		encoder.failExpected(position, "a vector shape (i8x16, i16x8, i32x4, i64x2, f32x4 or f64x2)")
		return position
	}
	position++
	var bytes [16]byte
	laneBytes := int(shape.laneBits / 8)
	for lane := 0; lane < shape.laneCount && !encoder.failed; lane++ {
		var value uint64
		if shape.isFloat {
			value = encoder.floatConstant(position, int(shape.laneBits), string(text.bytesAt(position-1-lane)))
		} else {
			value = encoder.integerConstant(position, shape.laneBits, "a lane of "+string(text.bytesAt(position-1-lane)))
		}
		for offset := 0; offset < laneBytes; offset++ {
			bytes[lane*laneBytes+offset] = byte(value >> (8 * uint(offset)))
		}
		position++
	}
	encoder.body.OpBytes16(wasm.OpV128Const, bytes)
	return position
}
