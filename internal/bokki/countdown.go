package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Match while (remaining) { dst[i] = value; i++; remaining--; }.
// Check one complete batch before writing so wrapping addresses and traps
// resume at the first unprocessed element in the original loop.
func (g *generator) countdown(out *wasm.Body, p []loopInstruction) bool {
	const head, tail = 3, 11
	n := len(p) - tail
	if n < head+5 || p[1].Opcode != wasm.OpLocalGet {
		return false
	}
	s := p[n:]
	if !hasOpcodes(s[:4], wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32Add, wasm.OpLocalSet) ||
		!hasOpcodes(s[4:8], wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32Sub, wasm.OpLocalSet) ||
		!hasOpcodes(s[8:], wasm.OpBr, wasm.OpEnd, wasm.OpEnd) || s[1].I32 != 1 || s[5].I32 != 1 || s[8].Index != 1 {
		return false
	}
	i, left := s[0].Index, p[1].Index
	if i == left || s[3].Index != i || s[4].Index != left || s[7].Index != left {
		return false
	}
	shape, ok := laneShapes[p[n-1].Opcode]
	if !ok || p[n-1].Offset != 0 {
		return false
	}
	v := vectorLoop{laneShape: shape, counter: s[0]}
	value := p[n-2]
	for _, op := range p[head : n-1] {
		if op.Opcode == wasm.OpLocalGet && op.Index == left {
			return false
		}
	}
	if !v.fixed(value) && value.Opcode != v.constant {
		return false
	}
	if v.address(p[head:n-2]) != n-2-head {
		return false
	}
	lanes := int32(16) >> shape.shift
	addr := g.newLocal(wasm.I32, "")
	out.OpBlock(wasm.OpLoop, wasm.BlockType{})
	out.Raw(p[1].raw)
	out.OpI32(wasm.OpI32Const, lanes)
	out.Op(wasm.OpI32GeU)
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	out.Raw(v.body.Bytes())
	out.OpIndex(wasm.OpLocalTee, addr)
	out.Op(wasm.OpI64ExtendI32U)
	out.OpI64(wasm.OpI64Const, 16)
	out.Op(wasm.OpI64Add)
	out.OpIndex(wasm.OpMemorySize, 0)
	out.Op(wasm.OpI64ExtendI32U)
	out.OpI64(wasm.OpI64Const, 16)
	out.Op(wasm.OpI64Shl)
	out.Op(wasm.OpI64LeU)
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	out.OpIndex(wasm.OpLocalGet, addr)
	out.Raw(value.raw)
	out.Op(shape.splat)
	out.OpMemory(wasm.OpV128Store, 0, 0)
	out.Raw(s[0].raw)
	out.OpI32(wasm.OpI32Const, lanes)
	out.Op(wasm.OpI32Add)
	out.Raw(s[3].raw)
	out.Raw(s[4].raw)
	out.OpI32(wasm.OpI32Const, lanes)
	out.Op(wasm.OpI32Sub)
	out.Raw(s[7].raw)
	out.OpIndex(wasm.OpBr, 2)
	out.Op(wasm.OpEnd)
	out.Op(wasm.OpEnd)
	out.Op(wasm.OpEnd)
	return true
}
