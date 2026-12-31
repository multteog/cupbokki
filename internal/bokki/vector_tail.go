package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// A preceding batch loop can leave too few elements to run even one
// vector iteration. Only suppress a speculative fast path. Keep the
// original scalar tail, including all its side effects and traps.
type batchExit struct {
	end            int
	counter, limit uint32
	width          int32
}

func (b batchExit) remainder(counter, limit loopInstruction, lanes int32) bool {
	return b.width > 0 && b.width <= lanes && counter.Index == b.counter &&
		limit.Opcode == wasm.OpLocalGet && limit.Index == b.limit
}

func matchBatchExit(prefix []byte, p []loopInstruction, end int) batchExit {
	n := len(p)
	if n < 13 || p[1].Opcode != wasm.OpLocalGet ||
		!hasOpcodes(p[n-7:], wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32Add, wasm.OpLocalSet, wasm.OpBr, wasm.OpEnd, wasm.OpEnd) ||
		p[n-7].Index != p[1].Index || p[n-4].Index != p[1].Index || p[n-3].Index != 1 {
		return batchExit{}
	}
	width := p[n-6].I32
	if width != 2 && width != 4 && width != 8 && width != 16 {
		return batchExit{}
	}
	b := batchExit{end: end, counter: p[1].Index, width: width}
	body := p[5 : n-7]
	switch {
	case n >= 15 && hasOpcodes(p[2:7], wasm.OpI32Const, wasm.OpI32Add, wasm.OpLocalGet, wasm.OpI32LeU, wasm.OpIf) && p[2].I32 == width:
		// !(i + width <= n) implies n-i < width whenever i < n.
		b.limit = p[4].Index
		body = p[7 : n-7]
	case hasOpcodes(p[2:5], wasm.OpLocalGet, wasm.OpI32LtU, wasm.OpIf):
		// i >= aligned, with aligned = n & -width immediately before the loop.
		limit, ok := alignedLimit(prefix, p[2].Index, width)
		if !ok || limit == b.counter || p[2].Index == b.counter {
			return batchExit{}
		}
		b.limit = limit
	default:
		return batchExit{}
	}
	for _, d := range body {
		switch d.Opcode {
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpBr, wasm.OpBrIf, wasm.OpBrTable:
			return batchExit{}
		case wasm.OpLocalSet, wasm.OpLocalTee:
			if d.Index == b.limit || (p[2].Opcode == wasm.OpLocalGet && d.Index == p[2].Index) {
				return batchExit{}
			}
		}
	}
	return b
}

// Scan a bounded prefix from a known instruction boundary. An immediate
// or a SIMD literal can contain the same bytes as the alignment expression.
func alignedLimit(prefix []byte, aligned uint32, width int32) (uint32, bool) {
	if len(prefix) > 256 {
		return 0, false
	}
	var a, b, c, d localInstruction
	for at := 0; at < len(prefix); {
		op, next, ok := scanLocal(prefix, at)
		if !ok {
			return 0, false
		}
		a, b, c, d = b, c, d, op
		at = next
	}
	return a.Index, a.Opcode == wasm.OpLocalGet && b.Opcode == wasm.OpI32Const && b.I32 == -width &&
		c.Opcode == wasm.OpI32And && d.Opcode == wasm.OpLocalSet && d.Index == aligned
}
