package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Facts about a single checkedIndex emitted by checked_memory.go. Only accept
// leaves that may be read again without re-evaluating an expression. In
// particular a pointer or slice fetched from memory may change after a store.
type checkedAddress struct {
	base, index, length loopInstruction
	size                int64
	signed              bool
}

func checkLeaf(op wasm.Opcode) bool {
	return op == wasm.OpLocalGet || op == wasm.OpGlobalGet || op == wasm.OpI32Const
}

// Match the exact pre-fusion sequence. checkedIndex releases all scratch
// locals before returning the address on the stack. Its stores cannot be
// observed outside this sequence. Still reject any overlap with parameters,
// source variables or the leaves used to recompute the address.
func (g *generator) matchCheckedAddress(p []loopInstruction) (checkedAddress, int) {
	var a checkedAddress
	if len(p) < 23 || !checkLeaf(p[0].Opcode) {
		return a, 0
	}
	a.base = p[0]
	i := 1
	slice := checkLeaf(p[i].Opcode) && p[i+1].Opcode == wasm.OpLocalSet
	if slice {
		a.length = p[i]
		i += 2
	}
	if !hasOpcodes(p[i:i+7], wasm.OpLocalTee, wasm.OpI32Eqz, wasm.OpIf, wasm.OpUnreachable, wasm.OpEnd, wasm.OpLocalGet, wasm.OpI64ExtendI32U) || p[i].Index != p[i+5].Index {
		return a, 0
	}
	i += 7
	if !checkLeaf(p[i].Opcode) || p[i+1].Opcode != wasm.OpLocalSet {
		return a, 0
	}
	a.index = p[i]
	tmp := p[i+1].Index
	i += 2
	if hasOpcodes(p[i:i+6], wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32LtS, wasm.OpIf, wasm.OpUnreachable, wasm.OpEnd) {
		if p[i].Index != tmp || p[i+1].I32 != 0 {
			return a, 0
		}
		a.signed = true
		i += 6
	}
	if len(p) < i+13 {
		return a, 0
	}
	if slice || p[i+2].Opcode == wasm.OpI32GeU {
		expected := wasm.OpI32Const
		if slice {
			expected = wasm.OpLocalGet
		}
		if !hasOpcodes(p[i:i+6], wasm.OpLocalGet, expected, wasm.OpI32GeU, wasm.OpIf, wasm.OpUnreachable, wasm.OpEnd) || p[i].Index != tmp {
			return a, 0
		}
		if slice {
			if p[2].Index != p[i+1].Index {
				return a, 0
			}
		} else {
			a.length = p[i+1]
		}
		i += 6
	}
	if len(p) < i+13 || !hasOpcodes(p[i:i+13], wasm.OpLocalGet, wasm.OpI64ExtendI32U, wasm.OpI64Const, wasm.OpI64Mul, wasm.OpI64Add, wasm.OpLocalTee, wasm.OpI64Const, wasm.OpI64GtU, wasm.OpIf, wasm.OpUnreachable, wasm.OpEnd, wasm.OpLocalGet, wasm.OpI32WrapI64) {
		return a, 0
	}
	a.size = p[i+2].I64
	if p[i].Index != tmp || p[i+5].Index != p[i+11].Index || a.size <= 0 || a.size > 1<<32-1 || p[i+6].I64 != 1<<32-a.size {
		return a, 0
	}
	for _, d := range p[:i+13] {
		if d.Opcode != wasm.OpLocalSet && d.Opcode != wasm.OpLocalTee {
			continue
		}
		if d.Index < g.parameterValueCount || int(d.Index) >= len(g.localNames) || g.localNames[d.Index] != "" {
			return a, 0
		}
		for _, input := range [...]loopInstruction{a.base, a.index, a.length} {
			if input.Opcode == wasm.OpLocalGet && input.Index == d.Index {
				return a, 0
			}
		}
	}
	return a, i + 13
}

func (a checkedAddress) address() []byte {
	var g generator
	g.body.Raw(a.index.raw)
	g.scaleIndex(uint32(a.size))
	g.body.Raw(a.base.raw)
	g.body.Op(wasm.OpI32Add)
	return g.body.Bytes()
}

// Look ahead no further than the longest form (signed slice index). An
// unrelated expression will usually fail on its second instruction.
func (g *generator) checkedAccessAt(code []byte, first loopInstruction, buf []loopInstruction) (checkedAddress, int) {
	buf[0] = first
	end := len(first.raw)
	for i := 1; i < len(buf) && end < len(code); i++ {
		d, next, ok := wasm.Decode(code, end)
		if !ok {
			break
		}
		buf[i] = loopInstruction{d, code[end:next]}
		if buf[1].Opcode != wasm.OpLocalTee {
			if !checkLeaf(buf[1].Opcode) || (i == 2 && d.Opcode != wasm.OpLocalSet) || (i == 3 && d.Opcode != wasm.OpLocalTee) {
				break
			}
		}
		end = next
		if d.Opcode == wasm.OpI32WrapI64 {
			if a, n := g.matchCheckedAddress(buf[:i+1]); n == i+1 {
				return a, end
			}
			break
		}
	}
	return checkedAddress{}, 0
}

// Simplify repeated checks in straight-line code. Remember only the last
// complete sequence, never across control flow, a call or a variable write.
// Stores don't invalidate these checks: all inputs are register values and
// the load or store itself still performs Wasm's memory bounds check.
func (g *generator) simplifyCheckedAccesses(code []byte) []byte {
	var out wasm.Body
	var buf [37]loopInstruction
	var last []byte
	var previous checkedAddress
	copied := 0
	for at := 0; at < len(code); {
		op, next, ok := wasm.Decode(code, at)
		if !ok {
			return code
		}
		if len(last) != 0 && bytes.HasPrefix(code[at:], last) {
			out.Raw(code[copied:at])
			out.Raw(previous.address())
			at += len(last)
			copied = at
			continue
		}
		if checkLeaf(op.Opcode) && next < len(code) && (code[next] == byte(wasm.OpLocalTee) || checkLeaf(wasm.Opcode(code[next]))) {
			if a, size := g.checkedAccessAt(code[at:], loopInstruction{op, code[at:next]}, buf[:]); size > 0 {
				previous = a
				next = at + size
				last = code[at:next]
			}
		} else if !isPureInstruction(op.Opcode) && !(op.Opcode >= wasm.OpI32Load && op.Opcode <= wasm.OpI64Store32) {
			last = nil
		}
		at = next
	}
	if copied == 0 {
		return code
	}
	out.Raw(code[copied:])
	return out.Bytes()
}
