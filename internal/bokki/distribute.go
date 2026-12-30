package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Vectorize a pair of array updates in one or two SIMD loops. The
// ordinary vectorizer has already verified the header, unit stride and
// back edge before returning "expression". Keep its original scalar loop
// for tails, aliases and faults unless all three are ruled out statically.
func (g *generator) distribute(target *loopOutput, p []loopInstruction, budget int) int {
	out := target.body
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
	if bytes.Equal(bases[0], bases[1]) {
		return 0
	}
	// A statement may read the other destination at the same index.
	// Preserve statement order and check each distinct range only once.
	unique := 2
	for _, b := range bases[2:count] {
		if bytes.Equal(bases[0], b) || bytes.Equal(bases[1], b) {
			continue
		}
		bases[unique] = b
		unique++
	}
	// Adjacent 32-bit updates often consume the freshly computed
	// velocity or position. Keep the two stores together in a batch.
	// For other lane widths two tight loops cost less in our kernels.
	tied := count != unique && ops[0].shift == 2
	count = unique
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
	capacity := ops[0].distributionCapacity(g, bases[:count])
	fixed := limit.Opcode == wasm.OpI32Const
	static := capacity >= uint32(4*lanes) && (!fixed || uint32(limit.I32) <= capacity)
	if static {
		start, last = bound, bound+1
	}
	forwarded := false
	if tied {
		forwarded = ops[0].appendUpdate(&ops[1], start)
	}
	zero := target.entry && counter.Index >= g.parameterValueCount
	guard := !(static && fixed && zero)
	if guard {
		switch {
		case static && zero:
			ops[0].zeroGuard(&fast, capacity)
		case static && fixed:
			// The positive limit and minimum trip count were checked above.
			// An unsigned test also sends negative signed starts to the scalar loop.
			fast.Raw(counter.raw)
			fast.OpI32(wasm.OpI32Const, limit.I32-4*lanes)
			fast.Op(wasm.OpI32LeU)
		case static:
			// The upper bound proves both memory coverage and separation.
			// Requiring start < limit prevents the trip count from wrapping.
			fast.Raw(limit.raw)
			fast.OpI32(wasm.OpI32Const, int32(capacity))
			fast.Op(wasm.OpI32LeU)
			fast.Raw(counter.raw)
			fast.Raw(limit.raw)
			fast.Op(wasm.OpI32LtU)
			fast.Op(wasm.OpI32And)
			fast.Raw(limit.raw)
			fast.Raw(counter.raw)
			fast.Op(wasm.OpI32Sub)
			fast.OpI32(wasm.OpI32Const, 4*lanes)
			fast.Op(wasm.OpI32GeU)
			fast.Op(wasm.OpI32And)
		default:
			ops[0].distributionGuards(&fast, bases[:count], bound, start, last, zero, tied)
		}
		fast.OpBlock(wasm.OpIf, wasm.BlockType{})
	}
	if !tied && !zero {
		fast.Raw(counter.raw)
		fast.OpIndex(wasm.OpLocalSet, start)
	}
	if tied {
		last = 0 // One loop needs no saved upper bound.
	} else if !fixed {
		fast.Raw(limit.raw)
		fast.OpI32(wasm.OpI32Const, lanes)
		fast.Op(wasm.OpI32Sub)
		fast.OpIndex(wasm.OpLocalSet, last)
	}
	ops[0].emitBatches(&fast, last)
	if !tied {
		if zero {
			fast.OpI32(wasm.OpI32Const, 0)
		} else {
			fast.OpIndex(wasm.OpLocalGet, start)
		}
		fast.OpIndex(wasm.OpLocalSet, counter.Index)
		ops[1].emitBatches(&fast, last)
	}
	if guard {
		fast.Op(wasm.OpEnd)
	}
	cost := fast.Length()
	if guard {
		cost += 4 // at most two new local declaration groups
	} else if forwarded {
		cost += 2
	}
	if cost > budget {
		return 0
	}
	if !static {
		g.newLocal(wasm.I64, "")
	}
	if forwarded {
		g.newLocal(wasm.V128, "")
	}
	if guard && !tied {
		g.newLocal(wasm.I32, "")
		if !static || !fixed {
			g.newLocal(wasm.I32, "")
		}
	}
	target.complete = !guard && ops[0].wholeBatches(g)
	out.Raw(fast.Bytes())
	if g.compilation.options.ReportLoop != nil {
		g.loopDistributed = !tied
	}
	return cost
}

// Unlike a single SIMD loop, distribution needs disjoint ranges for
// the entire run. The remaining read-only streams may overlap each other.
func (v *vectorLoop) distributionCapacity(g *generator, bases [][]byte) uint32 {
	minimum := g.compilation.minimumMemoryBytes()
	capacity := min(minimum, uint64(0x7fffffff))
	var writes [2]uint64
	for i, raw := range bases {
		base, ok := constantAddress(raw)
		if !ok || base >= minimum {
			return 0
		}
		capacity = min(capacity, minimum-base)
		for _, dst := range writes[:min(i, 2)] {
			capacity = min(capacity, max(dst, base)-min(dst, base))
		}
		if i < 2 {
			writes[i] = base
		}
	}
	return uint32(capacity >> v.shift)
}

// A fresh counter is zero. Bias the limit to check the minimum trip
// count and maximum supported range with one unsigned comparison.
func (v *vectorLoop) zeroGuard(out *wasm.Body, maxCount uint32) {
	minCount := int32(64) >> v.shift
	out.Raw(v.limit.raw)
	out.OpI32(wasm.OpI32Const, minCount)
	out.Op(wasm.OpI32Sub)
	out.OpI32(wasm.OpI32Const, int32(maxCount)-minCount)
	out.Op(wasm.OpI32LeU)
}

// Fission can move a write over all remaining iterations of the other
// statement. A one-vector distance check is not enough. Require full
// non-wrapping ranges within memory and non-overlap for every write pair
// and every write/read pair other than a stream's own in-place update.
// When both statements stay together only one batch must be disjoint.
func (v *vectorLoop) distributionGuards(out *wasm.Body, bases [][]byte, bound, allowed, span uint32, zero, tied bool) {
	if zero {
		v.zeroGuard(out, 0x7fffffff>>v.shift)
	} else {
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
	}
	// Compute the largest legal base in i64 so 65536 pages is representable.
	emitMemoryBytes(out)
	out.Raw(v.limit.raw)
	if v.shift != 0 {
		out.OpI32(wasm.OpI32Const, v.shift)
		out.Op(wasm.OpI32Shl)
	}
	if zero && !tied {
		out.OpIndex(wasm.OpLocalTee, span)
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
	if !zero {
		out.Raw(v.limit.raw)
		out.Raw(v.counter.raw)
		out.Op(wasm.OpI32Sub)
		if v.shift != 0 {
			out.OpI32(wasm.OpI32Const, v.shift)
			out.Op(wasm.OpI32Shl)
		}
		if !tied {
			out.OpIndex(wasm.OpLocalTee, span)
		}
		out.OpI32(wasm.OpI32Const, 64)
		out.Op(wasm.OpI32GeU)
		out.Op(wasm.OpI32And)
	}
	if !tied {
		// For d = (x - y) mod 2^32, two intervals are disjoint exactly when
		// span <= d <= 2^32 - span. Biasing by span gives one unsigned check.
		out.OpIndex(wasm.OpLocalGet, span)
		out.OpI32(wasm.OpI32Const, -2)
		out.Op(wasm.OpI32Mul)
		out.OpIndex(wasm.OpLocalSet, allowed)
	}
	for i := 0; i < 2; i++ {
		for _, b := range bases[i+1:] {
			out.Raw(bases[i])
			out.Raw(b)
			out.Op(wasm.OpI32Sub)
			if tied {
				// Batches execute in order. Only overlapping writes
				// within this 16-byte batch could change a later read.
				out.OpI32(wasm.OpI32Const, 16)
				out.Op(wasm.OpI32Sub)
				out.OpI32(wasm.OpI32Const, -32)
			} else {
				out.OpIndex(wasm.OpLocalGet, span)
				out.Op(wasm.OpI32Sub)
				out.OpIndex(wasm.OpLocalGet, allowed)
			}
			out.Op(wasm.OpI32LeU)
			out.Op(wasm.OpI32And)
		}
	}
}

// The second statement reads the just-written vector at the same
// address. Forward it without a reload, preserving the first store.
func (v *vectorLoop) appendUpdate(next *vectorLoop, temp uint32) bool {
	code := next.body.Bytes()
	if len(next.bases) < 2 || !bytes.Equal(next.bases[1].read, v.bases[0].read) {
		v.body.Raw(code)
		return false
	}
	var store, load wasm.Body
	store.OpMemory(wasm.OpV128Store, 0, 0)
	load.Raw(v.counter.raw)
	load.OpI32(wasm.OpI32Const, v.shift)
	load.Op(wasm.OpI32Shl)
	load.Raw(v.bases[0].read)
	load.Op(wasm.OpI32Add)
	load.OpMemory(wasm.OpV128Load, 0, 0)
	if !bytes.HasSuffix(v.body.Bytes(), store.Bytes()) {
		v.body.Raw(code)
		return false
	}
	v.body.Truncate(v.body.Length() - store.Length())
	v.body.OpIndex(wasm.OpLocalTee, temp)
	v.body.Raw(store.Bytes())
	for at := 0; at < len(code); {
		if bytes.HasPrefix(code[at:], load.Bytes()) {
			v.body.OpIndex(wasm.OpLocalGet, temp)
			at += load.Length()
			continue
		}
		_, end, ok := scanLocal(code, at)
		if !ok {
			v.body.Raw(code[at:])
			break
		}
		v.body.Raw(code[at:end])
		at = end
	}
	return true
}
