package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Many structure-of-arrays loops read the same element from several
// fields. Maintain its byte index alongside the element index. For i32
// arithmetic ((i + step) << k) == (i << k) + (step << k) even on wrap.
// No pointer, load, or memory offset is moved across an effect.
func (g *generator) emitInduction(out *wasm.Body, p []loopInstruction) bool {
	if len(p) < 24 || int(g.parameterValueCount)+len(g.wasmLocals) >= 127 {
		return false
	}
	// Bound the number of candidate recurrences per innermost loop.
	type recurrence struct {
		counter uint32
		at      int
		step    int32
	}
	var candidates [4]recurrence
	n := 0
	for j := 3; j < len(p) && n < len(candidates); j++ {
		d := &p[j]
		if d.Opcode != wasm.OpLocalSet && d.Opcode != wasm.OpLocalTee {
			continue
		}
		if p[j-3].Opcode != wasm.OpLocalGet || p[j-3].Index != d.Index || p[j-2].Opcode != wasm.OpI32Const {
			continue
		}
		step := p[j-2].I32
		switch p[j-1].Opcode {
		case wasm.OpI32Add:
		case wasm.OpI32Sub:
			step = -step
		default:
			continue
		}
		candidates[n] = recurrence{d.Index, j, step}
		n++
	}
	for _, c := range candidates[:n] {
		// An arbitrary assignment to the counter invalidates the proof,
		// even if it appears under a branch that looks unreachable.
		var uses [5]int
		unique := true
		for i := range p {
			if p[i].Index != c.counter {
				continue
			}
			switch p[i].Opcode {
			case wasm.OpLocalSet, wasm.OpLocalTee:
				if i != c.at {
					unique = false
				}
			case wasm.OpLocalGet:
				if i+2 < len(p) && p[i+1].Opcode == wasm.OpI32Const && p[i+2].Opcode == wasm.OpI32Shl {
					shift := p[i+1].I32
					if shift > 0 && shift <= 4 {
						uses[shift]++
					}
				}
			}
		}
		if !unique {
			continue
		}
		shift := 1
		for j := 2; j < len(uses); j++ {
			if uses[j] > uses[shift] {
				shift = j
			}
		}
		// Six single-byte shifts save 18 bytes. Setup and increment take
		// seven each, with at most two more for a new local group.
		delta := c.step << shift
		if uses[shift] < 6 || delta < -64 || delta > 63 || delta == 0 {
			continue
		}
		slot := g.newLocal(wasm.I32, "")
		out.OpIndex(wasm.OpLocalGet, c.counter)
		out.OpI32(wasm.OpI32Const, int32(shift))
		out.Op(wasm.OpI32Shl)
		out.OpIndex(wasm.OpLocalSet, slot)
		for i := 0; i < len(p); i++ {
			if i+2 < len(p) && p[i].Opcode == wasm.OpLocalGet && p[i].Index == c.counter &&
				p[i+1].Opcode == wasm.OpI32Const && p[i+1].I32 == int32(shift) && p[i+2].Opcode == wasm.OpI32Shl {
				out.OpIndex(wasm.OpLocalGet, slot)
				i += 2
				continue
			}
			out.Raw(p[i].raw)
			if i == c.at {
				// Update at the actual assignment, not an assumed back edge.
				// Both conditional advances and continue therefore stay exact.
				out.OpIndex(wasm.OpLocalGet, slot)
				out.OpI32(wasm.OpI32Const, delta)
				out.Op(wasm.OpI32Add)
				out.OpIndex(wasm.OpLocalSet, slot)
			}
		}
		return true
	}
	return false
}
