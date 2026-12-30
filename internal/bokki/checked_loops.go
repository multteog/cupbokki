package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Peel off only non-trapping proofs, leaving the checked loop untouched as
// both the remainder and the fallback. A failed proof must not raise a trap
// before the stores of earlier iterations, including when the trip count is 0.
func (g *generator) vectorizeChecked(out *wasm.Body, p []loopInstruction) string {
	if len(p) < 14 {
		return "short-loop"
	}
	shape, ok := laneShapes[p[len(p)-8].Opcode]
	if !ok {
		return "store"
	}
	counter, limit := p[1], p[2]
	if p[3].Opcode == wasm.OpI32GtS || p[3].Opcode == wasm.OpI32GtU {
		counter, limit = limit, counter
	}
	signed := p[3].Opcode == wasm.OpI32LtS || p[3].Opcode == wasm.OpI32GtS
	written := map[uint32]bool{}
	for _, d := range p {
		if d.Opcode == wasm.OpLocalSet || d.Opcode == wasm.OpLocalTee {
			written[d.Index] = true
		}
	}
	stable := func(d loopInstruction) bool { return d.Opcode != wasm.OpLocalGet || !written[d.Index] }
	if !stable(limit) {
		return "checked-limit"
	}
	var plain []loopInstruction
	var guards, vector wasm.Body
	seen := map[string]bool{}
	lengths := map[string]bool{}
	for i := 0; i < len(p); {
		a, n := g.matchCheckedAddress(p[i:])
		if n == 0 {
			plain = append(plain, p[i])
			i++
			continue
		}
		if a.index.Opcode != wasm.OpLocalGet || a.index.Index != counter.Index || !stable(a.base) || !stable(a.length) || (a.signed && !signed) || a.size != 1<<shape.shift {
			return "checked-range"
		}
		// vectorize separately proves a nonnegative counter for signed loops,
		// a non-wrapping exclusive end within memory, and safe alias distances.
		// Also require a non-null base and enough elements in every view.
		if !seen[string(a.base.raw)] {
			guards.Raw(a.base.raw)
			guards.Op(wasm.OpI32Eqz)
			guards.Op(wasm.OpI32Eqz)
			if len(seen) > 0 {
				guards.Op(wasm.OpI32And)
			}
			seen[string(a.base.raw)] = true
		}
		if a.length.raw != nil && !lengths[string(a.length.raw)] {
			lengths[string(a.length.raw)] = true
			guards.Raw(limit.raw)
			guards.Raw(a.length.raw)
			guards.Op(wasm.OpI32LeU)
			guards.Op(wasm.OpI32And)
		}
		for code := a.address(); len(code) > 0; {
			d, next, ok := wasm.Decode(code, 0)
			if !ok {
				return "checked-address"
			}
			plain = append(plain, loopOp(&d, code[:next]))
			code = code[next:]
		}
		i += n
	}
	if len(seen) == 0 {
		return g.vectorize(&loopOutput{body: out}, p)
	}
	if reason := g.vectorize(&loopOutput{body: &vector}, plain); reason != "" {
		return reason
	}
	out.Raw(guards.Bytes())
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	out.Raw(vector.Bytes())
	out.Op(wasm.OpEnd)
	return ""
}
