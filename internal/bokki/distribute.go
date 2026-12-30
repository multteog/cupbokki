package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Split a pair of independent array updates into two SIMD loops. The
// ordinary vectorizer has already verified the header, unit stride and
// back edge before returning "expression". Keep its original scalar loop
// for tails, aliases and faults. Only emit a bounded amount of extra code.
func (g *generator) distribute(out *wasm.Body, p []loopInstruction, budget int) int {
	counter, limit, cmp := p[1], p[2], p[3].Opcode
	if cmp == wasm.OpI32GtS || cmp == wasm.OpI32GtU {
		counter, limit = limit, counter
	}
	body := p[5 : len(p)-7]
	if len(body) < 16 || body[len(body)-1].Opcode == wasm.OpLocalSet {
		return 0
	}
	var ops [2]vectorLoop
	// Destinations first. Each expression can also read its own destination
	// and at most one other array. A shared input may feed both statements.
	var bases [4][]byte
	count := 2
	first, stores := 0, 0
	for j, d := range body {
		if d.Opcode < wasm.OpI32Store || d.Opcode > wasm.OpI64Store32 {
			continue
		}
		// Skip rejected single-store loops without matching their RHS twice.
		if (j == len(body)-1) != (stores == 1) {
			return 0
		}
		shape, ok := laneShapes[d.Opcode]
		if !ok || d.Offset != 0 || (stores != 0 && shape.shift != ops[0].shift) {
			return 0
		}
		v := &ops[stores]
		v.counter, v.limit, v.laneShape = counter, limit, shape
		// Keep each base a single fixed leaf. No address temporaries may
		// escape a statement, even when both updates reuse the same scratch.
		group := body[first:j]
		if (!v.fixed(limit) && limit.Opcode != wasm.OpI32Const) || !v.expression(g, group, group) || v.soa != nil || len(v.bases) > 2 {
			return 0
		}
		loaded := false
		for _, x := range group {
			if x.Opcode == wasm.OpLocalTee {
				for k, y := range p {
					if y.Opcode == wasm.OpLocalGet && y.Index == x.Index && (k == 0 || p[k-1].Opcode != wasm.OpLocalTee || p[k-1].Index != x.Index) {
						return 0
					}
				}
			}
			if x.Opcode == v.load || x.Opcode == v.signedLoad {
				loaded = true
			}
		}
		// A fill or a plain copy is unlikely to recover the dispatch cost.
		if !loaded || group[len(group)-1].Opcode == v.load || group[len(group)-1].Opcode == v.signedLoad {
			return 0
		}
		bases[stores] = v.bases[0].read
		if len(v.bases) == 2 && (count == 2 || !bytes.Equal(v.bases[1].read, bases[2])) {
			bases[count] = v.bases[1].read
			count++
		}
		stores++
		first = j + 1
	}
	if stores != 2 || first != len(body) {
		return 0
	}
	for i := 0; i < 2; i++ {
		for _, b := range bases[i+1 : count] {
			if bytes.Equal(bases[i], b) {
				return 0
			}
		}
	}
	shift := ops[0].shift
	lanes := int32(16) >> shift
	if limit.Opcode == wasm.OpI32Const && (uint32(limit.I32) < uint32(4*lanes) || uint32(limit.I32) > 0x7fffffff>>shift) {
		return 0
	}
	bound := g.parameterValueCount + uint32(len(g.wasmLocals))
	if bound >= 125 {
		return 0
	}
	// Reserve numbers only. A rejected rewrite must leave no locals behind.
	start, last := bound+1, bound+2
	var fast wasm.Body
	ops[0].distributionGuards(&fast, bases[:count], bound, start, last)
	fast.OpBlock(wasm.OpIf, wasm.BlockType{})
	fast.Raw(counter.raw)
	fast.OpIndex(wasm.OpLocalSet, start)
	fast.Raw(limit.raw)
	fast.OpI32(wasm.OpI32Const, lanes)
	fast.Op(wasm.OpI32Sub)
	fast.OpIndex(wasm.OpLocalSet, last)
	for i := range ops {
		if i > 0 {
			fast.OpIndex(wasm.OpLocalGet, start)
			fast.OpIndex(wasm.OpLocalSet, counter.Index)
		}
		fast.OpBlock(wasm.OpLoop, wasm.BlockType{})
		fast.Raw(ops[i].body.Bytes())
		fast.Raw(counter.raw)
		fast.OpI32(wasm.OpI32Const, lanes)
		fast.Op(wasm.OpI32Add)
		fast.OpIndex(wasm.OpLocalTee, counter.Index)
		fast.OpIndex(wasm.OpLocalGet, last)
		fast.Op(wasm.OpI32LeU)
		fast.OpIndex(wasm.OpBrIf, 0)
		fast.Op(wasm.OpEnd)
	}
	fast.Op(wasm.OpEnd)
	cost := fast.Length() + 4 // at most two extra local declaration groups
	if cost > budget {
		return 0
	}
	g.newLocal(wasm.I64, "")
	g.newLocal(wasm.I32, "")
	g.newLocal(wasm.I32, "")
	out.Raw(fast.Bytes())
	if g.compilation.options.ReportLoop != nil {
		g.loopDistributed = true
	}
	return cost
}

// Fission can move a write over all remaining iterations of the other
// statement. A one-vector distance check is not enough. Require full
// non-wrapping ranges within memory and non-overlap for every write pair
// and every write/read pair other than a stream's own in-place update.
func (v *vectorLoop) distributionGuards(out *wasm.Body, bases [][]byte, bound, allowed, span uint32) {
	out.Raw(v.counter.raw)
	out.Raw(v.limit.raw)
	out.Op(wasm.OpI32LtU)
	// Keep the span below 2^31 bytes for the distance test below. With
	// the unsigned comparison above this excludes signed negative starts
	// and limits as well.
	out.Raw(v.limit.raw)
	out.OpI32(wasm.OpI32Const, 0x7fffffff>>v.shift)
	out.Op(wasm.OpI32LeU)
	out.Op(wasm.OpI32And)
	// Compute the largest legal base in i64 so 65536 pages is representable.
	out.OpIndex(wasm.OpMemorySize, 0)
	out.Op(wasm.OpI64ExtendI32U)
	out.OpI64(wasm.OpI64Const, 16)
	out.Op(wasm.OpI64Shl)
	out.Raw(v.limit.raw)
	if v.shift != 0 {
		out.OpI32(wasm.OpI32Const, v.shift)
		out.Op(wasm.OpI32Shl)
	}
	out.Op(wasm.OpI64ExtendI32U)
	out.Op(wasm.OpI64Sub)
	out.OpIndex(wasm.OpLocalTee, bound)
	for i, b := range bases {
		if i > 0 {
			out.OpIndex(wasm.OpLocalGet, bound)
		}
		out.Raw(b)
		out.Op(wasm.OpI64ExtendI32U)
		out.Op(wasm.OpI64GeS)
		out.Op(wasm.OpI32And)
	}
	out.Raw(v.limit.raw)
	out.Raw(v.counter.raw)
	out.Op(wasm.OpI32Sub)
	if v.shift != 0 {
		out.OpI32(wasm.OpI32Const, v.shift)
		out.Op(wasm.OpI32Shl)
	}
	out.OpIndex(wasm.OpLocalTee, span)
	out.OpI32(wasm.OpI32Const, 64)
	out.Op(wasm.OpI32GeU)
	out.Op(wasm.OpI32And)
	// For d = (x - y) mod 2^32, two intervals are disjoint exactly when
	// span <= d <= 2^32 - span. Biasing by span gives one unsigned check.
	out.OpIndex(wasm.OpLocalGet, span)
	out.OpI32(wasm.OpI32Const, -2)
	out.Op(wasm.OpI32Mul)
	out.OpIndex(wasm.OpLocalSet, allowed)
	for i := 0; i < 2; i++ {
		for _, b := range bases[i+1:] {
			out.Raw(bases[i])
			out.Raw(b)
			out.Op(wasm.OpI32Sub)
			out.OpIndex(wasm.OpLocalGet, span)
			out.Op(wasm.OpI32Sub)
			out.OpIndex(wasm.OpLocalGet, allowed)
			out.Op(wasm.OpI32LeU)
			out.Op(wasm.OpI32And)
		}
	}
}
