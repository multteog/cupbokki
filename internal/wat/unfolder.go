package wat

import (
	"github.com/multteog/cupbokki/internal/wasm"
)

// This file encodes folded instructions, "(i32.add (local.get 0) (i32.const 1))".
// Nothing is rewritten: the operands are encoded first, straight from their tokens, and the
// instruction's own immediates are then read from where they were skipped.

// folded encodes the folded instruction whose parenthesis is at open and returns the position
// after its closing parenthesis.
func (encoder *bodyEncoder) folded(open int) int {
	text := encoder.text
	limit := text.partnerOf(open)
	head := open + 1
	if text.kindAt(head) != tokenKeyword {
		encoder.failExpected(head, "an instruction")
		return limit + 1
	}
	switch string(text.bytesAt(head)) {
	case "block":
		encoder.foldedBlock(head, limit, wasm.OpBlock)
	case "loop":
		encoder.foldedBlock(head, limit, wasm.OpLoop)
	case "if":
		encoder.foldedIf(head, limit)
	default:
		encoder.foldedPlain(head, limit)
	}
	return limit + 1
}

func (encoder *bodyEncoder) closeBlock() {
	if encoder.failed {
		return
	}
	encoder.labels = encoder.labels[:len(encoder.labels)-1]
	encoder.body.Op(wasm.OpEnd)
}

func (encoder *bodyEncoder) foldedBlock(head int, limit int, opcode wasm.Opcode) {
	header := encoder.readBlockHeader(head, false)
	if encoder.failed {
		return
	}
	encoder.writeBlock(opcode, header)
	encoder.sequence(header.use.next, limit)
	encoder.closeBlock()
}

// foldedIf encodes (if label? blocktype condition* (then ...) (else ...)?).
func (encoder *bodyEncoder) foldedIf(head int, limit int) {
	text := encoder.text
	header := encoder.readBlockHeader(head, true)
	if encoder.failed {
		return
	}
	position := header.use.next
	for text.kindAt(position) == tokenOpen && !text.opens(position, "then") && !encoder.failed {
		position = encoder.folded(position)
	}
	if encoder.failed {
		return
	}
	if !text.opens(position, "then") {
		encoder.failExpected(position, "\"(then\"")
		return
	}
	encoder.writeBlock(wasm.OpIf, header)
	thenLimit := text.partnerOf(position)
	encoder.sequence(position+2, thenLimit)
	position = thenLimit + 1
	if text.opens(position, "else") && !encoder.failed {
		elseLimit := text.partnerOf(position)
		encoder.body.Op(wasm.OpElse)
		encoder.sequence(position+2, elseLimit)
		position = elseLimit + 1
	}
	if !encoder.failed && position != limit {
		encoder.fail(CodeUnexpectedToken, position, "unexpected "+text.describe(position)+" after the branches of the if")
	}
	encoder.closeBlock()
}

// endOfImmediates returns the position after the immediates of the instruction at head.
// Inside a folded instruction everything up to the first operand is an immediate; only
// call_indirect and select have immediates in parentheses.
func (encoder *bodyEncoder) endOfImmediates(head int) int {
	text := encoder.text
	instruction, known := wasm.Lookup(string(text.bytesAt(head)))
	takesClauses := known && (instruction.Opcode == wasm.OpCallIndirect || instruction.Opcode == wasm.OpSelect)
	position := head + 1
	for {
		kind := text.kindAt(position)
		isClause := takesClauses && (text.opens(position, "type") || text.opens(position, "param") || text.opens(position, "result"))
		switch {
		case isClause:
			position = text.partnerOf(position) + 1
		case kind == tokenOpen || kind == tokenClose || kind == tokenEnd:
			return position
		default:
			position++
		}
	}
}

func (encoder *bodyEncoder) foldedPlain(head int, limit int) {
	text := encoder.text
	position := encoder.endOfImmediates(head)
	operandsStart := position
	for position < limit && !encoder.failed {
		if text.kindAt(position) != tokenOpen {
			encoder.failExpected(position, "a folded operand or \")\"")
			return
		}
		position = encoder.folded(position)
	}
	if encoder.failed {
		return
	}
	afterImmediates := encoder.plain(head)
	if !encoder.failed && afterImmediates != operandsStart {
		encoder.fail(CodeUnexpectedToken, afterImmediates, "unexpected "+text.describe(afterImmediates))
	}
}
