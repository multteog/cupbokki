package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Budget per function for extra vector paths, including runtime guards.
const patternBudget = 512

// Build a candidate only. The original loop remains the tail and fallback.
func (g *generator) vectorPattern(p []loopInstruction, before, after []byte) []loopInstruction {
	if len(p) < 18 || len(p) > 96 || p[1].Opcode != wasm.OpLocalGet || p[4].Opcode != wasm.OpIf {
		return nil
	}
	body := p[5 : len(p)-7]
	changed := false
	// A row offset hoisted by LICM plus the inner induction variable.
	if body[2].Opcode == wasm.OpI32Add && (body[3].Opcode == wasm.OpLocalTee || body[3].Opcode == wasm.OpLocalSet) {
		t := body[3].Index
		if t < g.parameterValueCount || len(before)+len(after) > 4096 {
			return nil
		}
		for _, d := range p[:7] {
			if d.Opcode == wasm.OpLocalGet && d.Index == t {
				return nil
			}
		}
		for _, d := range body[:2] {
			if d.Opcode != wasm.OpLocalGet && d.Opcode != wasm.OpGlobalGet && d.Opcode != wasm.OpI32Const {
				return nil
			}
		}
		for _, code := range [][]byte{before, after} {
			for i := 0; i < len(code); {
				d, next, ok := wasm.Decode(code, i)
				if !ok || d.Opcode == wasm.OpLocalGet && d.Index == t {
					return nil
				}
				i = next
			}
		}
		expanded := make([]loopInstruction, 0, len(body)+4)
		if body[3].Opcode == wasm.OpLocalTee {
			expanded = append(expanded, body[:3]...)
		}
		for _, d := range body[4:] {
			if d.Opcode == wasm.OpLocalTee || d.Opcode == wasm.OpLocalSet {
				return nil
			}
			if d.Opcode == wasm.OpLocalGet && d.Index == t {
				expanded = append(expanded, body[:3]...)
			} else {
				expanded = append(expanded, d)
			}
			if len(expanded) > 110 {
				return nil
			}
		}
		body = expanded
		changed = true
	}
	if body[len(body)-1].Opcode == wasm.OpEnd {
		body = conditionalStore(p[1], body)
		if body == nil {
			return nil
		}
		changed = true
	}
	if !changed {
		return nil
	}
	result := append(p[:5:5], body...)
	return append(result, p[len(p)-7:]...)
}

// Only the existing nontrapping lane arithmetic and range-checked loads
// may be speculated. Both arms must store to the very same address.
func conditionalStore(counter loopInstruction, body []loopInstruction) []loopInstruction {
	branch, other := -1, len(body)-1
	for i, d := range body[:len(body)-1] {
		switch d.Opcode {
		case wasm.OpIf:
			if branch != -1 {
				return nil
			}
			branch = i
		case wasm.OpElse:
			if other != len(body)-1 {
				return nil
			}
			other = i
		case wasm.OpEnd, wasm.OpLocalSet, wasm.OpLocalTee:
			return nil
		}
	}
	if branch < 1 || other <= branch+2 {
		return nil
	}
	store := body[other-1]
	shape, ok := laneShapes[store.Opcode]
	if !ok || store.Offset != 0 || laneCompare(shape.load, body[branch-1].Opcode) == 0 {
		return nil
	}
	yes := body[branch+1 : other-1]
	v := vectorLoop{counter: counter, laneShape: shape, affine: true}
	n := v.address(yes)
	if n == 0 || n >= len(yes) {
		return nil
	}
	result := append([]loopInstruction(nil), yes...)
	if other == len(body)-1 {
		// An unselected lane retains its previous bits.
		result = append(result, yes[:n]...)
		result = append(result, loopInstruction{Opcode: shape.load})
	} else {
		no := body[other+1 : len(body)-1]
		if len(no) < n+2 || !bytes.Equal(no[len(no)-1].raw, store.raw) {
			return nil
		}
		for j, d := range yes[:n] {
			if !bytes.Equal(d.raw, no[j].raw) {
				return nil
			}
		}
		result = append(result, no[n:len(no)-1]...)
	}
	result = append(result, body[:branch]...)
	return append(result, loopInstruction{Opcode: wasm.OpSelect}, store)
}

func laneCompare(load, op wasm.Opcode) wasm.Opcode {
	switch {
	case load == wasm.OpI32Load && op >= wasm.OpI32Eq && op <= wasm.OpI32GeU:
		return wasm.OpI32x4Eq + (op - wasm.OpI32Eq)
	case load == wasm.OpF32Load && op >= wasm.OpF32Eq && op <= wasm.OpF32Ge:
		return wasm.OpF32x4Eq + (op - wasm.OpF32Eq)
	case load == wasm.OpF64Load && op >= wasm.OpF64Eq && op <= wasm.OpF64Ge:
		return wasm.OpF64x2Eq + (op - wasm.OpF64Eq)
	}
	return 0
}

type vectorLookup struct {
	base  []byte
	span  int64
	split int
	local uint32
}

// Wasm has no native gather. Vectorize the index arithmetic and the
// consumer, but keep four actual reads. A store needs an upfront proof
// for the entire masked table. Read-only reductions need no such proof.
func (v *vectorLoop) lookup(p []loopInstruction) int {
	if !v.affine || v.pattern || v.table != nil || v.shift != 2 || len(p) < 6 || p[0].Opcode != wasm.OpI32Load || p[0].Offset != 0 {
		return 0
	}
	n := 1
	if p[1].Opcode == wasm.OpI32Const && p[2].Opcode == wasm.OpI32And {
		n = 3
	}
	if len(p) < n+5 ||
		p[n].Opcode != wasm.OpI32Const || p[n].I32 != 2 || p[n+1].Opcode != wasm.OpI32Shl ||
		!v.fixed(p[n+2]) || p[n+3].Opcode != wasm.OpI32Add ||
		p[n+4].Opcode != v.load || p[n+4].Offset != 0 {
		return 0
	}
	if v.reduce == 0 && (n != 3 || uint32(p[1].I32) >= 1<<30) {
		return 0
	}
	work := 0
	for _, d := range p[n+5:] {
		if _, ok := v.operators[d.Opcode]; ok {
			work++
		}
	}
	if work < 2 {
		return 0
	}
	v.body.OpMemory(wasm.OpV128Load, 0, 0)
	if n == 3 {
		v.body.Raw(p[1].raw)
		v.body.Op(wasm.OpI32x4Splat)
		v.body.Op(wasm.OpV128And)
	}
	v.body.Raw(p[n].raw)
	v.body.Op(wasm.OpI32x4Shl)
	v.body.Raw(p[n+2].raw)
	v.body.Op(wasm.OpI32x4Splat)
	v.body.Op(wasm.OpI32x4Add)
	v.table = &vectorLookup{base: p[n+2].raw, split: v.body.Length()}
	if n == 3 {
		v.table.span = (int64(uint32(p[1].I32)) + 1) * 4
	}
	return n + 5
}

func (v *vectorLoop) lookupGuard(out *wasm.Body) {
	t := v.table
	if t == nil || v.reduce != 0 {
		return
	}
	// tableEnd <= memoryBytes && (tableEnd <= dst || dstEnd <= table).
	end := func() {
		out.Raw(t.base)
		out.Op(wasm.OpI64ExtendI32U)
		out.OpI64(wasm.OpI64Const, t.span)
		out.Op(wasm.OpI64Add)
	}
	dst := func() { out.Raw(v.bases[0].read); out.Op(wasm.OpI64ExtendI32U) }
	end()
	emitMemoryBytes(out)
	out.Op(wasm.OpI64LeU)
	out.Op(wasm.OpI32And)
	end()
	dst()
	out.Op(wasm.OpI64LeU)
	dst()
	emitByteCount(out, v.limit, 2)
	out.Op(wasm.OpI64Add)
	out.Raw(t.base)
	out.Op(wasm.OpI64ExtendI32U)
	out.Op(wasm.OpI64LeU)
	out.Op(wasm.OpI32Or)
	out.Op(wasm.OpI32And)
}

func (t *vectorLookup) emit(out *wasm.Body, body []byte) {
	out.Raw(body[:t.split])
	out.OpIndex(wasm.OpLocalSet, t.local)
	// Leave addresses on the stack in reverse order for load32_lane.
	for lane := 3; lane >= 0; lane-- {
		out.OpIndex(wasm.OpLocalGet, t.local)
		out.OpLane(wasm.OpI32x4ExtractLane, byte(lane))
	}
	out.OpMemory(wasm.OpV128Load32Splat, 0, 0)
	for lane := byte(1); lane < 4; lane++ {
		out.OpMemoryLane(wasm.OpV128Load32Lane, 0, 0, lane)
	}
	out.Raw(body[t.split:])
}
