package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Replacing a scalar temporary with a vector is legal only when no
// enclosing loop, later statement or other path can observe its last value.
func privateTemps(before, after []byte, temps map[uint32]uint32) bool {
	if len(before)+len(after) > 8192 {
		return false
	}
	for _, code := range [][]byte{before, after} {
		for at := 0; at < len(code); {
			d, next, ok := wasm.Decode(code, at)
			if !ok {
				return false
			}
			if d.Opcode == wasm.OpLocalGet {
				if _, used := temps[d.Index]; used {
					return false
				}
			}
			at = next
		}
	}
	return true
}

// The caller has already matched the unsigned loop header with p[1]
// as its counter. A continue, different step or exit is not a batch.
func unitBackEdge(p []loopInstruction) bool {
	step := p[len(p)-7:]
	return hasOpcodes(step, wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32Add, wasm.OpLocalSet, wasm.OpBr, wasm.OpEnd, wasm.OpEnd) &&
		step[0].Index == p[1].Index && step[3].Index == p[1].Index && step[1].I32 == 1 && step[4].Index == 1
}

// Match a straight-line batch of same-precision floating-point operations.
// All reads precede the stores. Distinct stores retain program order.
func (g *generator) vectorStreams(target *loopOutput, p []loopInstruction, before, after []byte) bool {
	if len(p) < 29 || len(p) > 192 || g.patternGrowth >= patternBudget || p[1].Opcode != wasm.OpLocalGet || p[3].Opcode != wasm.OpI32LtU || p[4].Opcode != wasm.OpIf {
		return false
	}
	if !unitBackEdge(p) {
		return false
	}
	v := vectorLoop{counter: p[1], limit: p[2]}
	body := p[5 : len(p)-7]
	end := body[len(body)-1].Opcode
	if end == wasm.OpLocalSet {
		return g.orderedFold(target, &v, body)
	}
	if end != wasm.OpF64Store && end != wasm.OpF32Store {
		return false
	}
	v.laneShape = laneShapes[end]
	if !v.fixed(v.limit) && v.limit.Opcode != wasm.OpI32Const {
		return false
	}
	lanes := int32(16) >> v.shift
	if v.limit.Opcode == wasm.OpI32Const && uint32(v.limit.I32) < uint32(2*lanes) {
		return false
	}
	temps := map[uint32]uint32{}
	next := g.parameterValueCount + uint32(len(g.wasmLocals))
	for _, d := range body {
		if d.Opcode != wasm.OpLocalSet && d.Opcode != wasm.OpLocalTee {
			continue
		}
		if _, seen := temps[d.Index]; seen || len(temps) >= 12 || d.Index < g.parameterValueCount || d.Index >= next || d.Index == v.counter.Index || v.limit.Opcode == wasm.OpLocalGet && v.limit.Index == d.Index {
			return false
		}
		typ := g.wasmLocals[d.Index-g.parameterValueCount]
		if end == wasm.OpF64Store && typ != wasm.F64 || end == wasm.OpF32Store && typ != wasm.F32 {
			return false
		}
		temps[d.Index] = next + uint32(len(temps))
	}
	if len(temps) == 0 {
		return false
	}
	var writes [4]int
	stores, depth, work, defined := 0, 0, 0, 0
	pending := -1
	// Only recognize unmodified pointers and unit-stride offsets. Avoid any
	// instruction that could trap before a preceding scalar lane's write.
	for len(body) > 0 {
		d := body[0]
		if n := v.address(body); n > 0 {
			for _, a := range body[:n] {
				if _, ok := temps[a.Index]; ok && a.Opcode == wasm.OpLocalGet {
					return false
				}
			}
			if len(v.bases) > 9 || len(body) == n {
				return false
			}
			base := body[n-2]
			if body[0].Opcode != wasm.OpLocalGet || body[0].Index != v.counter.Index {
				base = body[0]
			}
			body = body[n:]
			if body[0].Opcode == v.load && body[0].Offset == 0 {
				if stores != 0 {
					return false
				}
				v.body.OpMemory(wasm.OpV128Load, 0, 0)
				depth++
				body = body[1:]
			} else {
				if depth != 0 || pending >= 0 {
					return false
				}
				for i, b := range v.bases {
					if bytes.Equal(b.read, base.raw) {
						pending = i
					}
				}
				if pending < 0 {
					return false
				}
			}
			continue
		}
		switch d.Opcode {
		case wasm.OpLocalSet, wasm.OpLocalTee:
			if depth < 1 || temps[d.Index] != next+uint32(defined) {
				return false
			}
			v.body.OpIndex(d.Opcode, temps[d.Index])
			defined++
			if d.Opcode == wasm.OpLocalSet {
				depth--
			}
		case wasm.OpLocalGet, wasm.OpGlobalGet, v.constant:
			if id, ok := temps[d.Index]; ok && d.Opcode == wasm.OpLocalGet {
				if id >= next+uint32(defined) {
					return false
				}
				v.body.OpIndex(wasm.OpLocalGet, id)
			} else {
				if !v.fixed(d) && d.Opcode != v.constant {
					return false
				}
				v.body.Raw(d.raw)
				v.body.Op(v.splat)
			}
			depth++
		case end:
			if pending < 0 || depth != 1 || d.Offset != 0 || stores == len(writes) {
				return false
			}
			for _, i := range writes[:stores] {
				if i == pending {
					return false
				}
			}
			writes[stores] = pending
			stores++
			pending = -1
			depth = 0
			v.body.OpMemory(wasm.OpV128Store, 0, 0)
		default:
			op, ok := v.operators[d.Opcode]
			if !ok || d.Instruction == nil || depth < len(d.Instruction.Parameters) {
				return false
			}
			depth += 1 - len(d.Instruction.Parameters)
			work++
			v.body.Op(op)
		}
		body = body[1:]
	}
	// With only two batches, pointer checks for a wide stencil cost
	// more than the saved arithmetic (e.g. a four-channel trilinear filter).
	if v.limit.Opcode == wasm.OpI32Const && uint32(v.limit.I32) < uint32(4*lanes) && len(v.bases) > 4 {
		return false
	}
	if stores == 0 || work < 3 || depth != 0 || pending >= 0 || !privateTemps(before, after, temps) {
		return false
	}
	// Check the trip count before testing pointers. Small FFT stages
	// frequently execute only one butterfly per group.
	var fast wasm.Body
	minimum := 2 * lanes
	if stores >= 3 && v.limit.Opcode != wasm.OpI32Const {
		minimum = 8 * lanes
	}
	v.minimumTrips(&fast, minimum, target.entry && v.counter.Index >= g.parameterValueCount)
	fast.OpBlock(wasm.OpIf, wasm.BlockType{})
	emitMemoryBytes(&fast)
	emitByteCount(&fast, v.limit, v.shift)
	v.streamGuards(&fast, next+uint32(len(temps)), writes[:stores], false)
	fast.OpBlock(wasm.OpIf, wasm.BlockType{})
	v.emitBatches(&fast, 0)
	fast.Op(wasm.OpEnd)
	fast.Op(wasm.OpEnd)
	if fast.Length()+g.patternGrowth > patternBudget {
		return false
	}
	for range temps {
		g.newLocal(wasm.V128, "")
	}
	if len(v.bases) > 1 {
		g.newLocal(wasm.I64, "")
	}
	target.body.Raw(fast.Bytes())
	g.patternGrowth += fast.Length()
	return true
}

// Both operands are unsigned i32. Widening gives an exact signed trip
// count, including when the starting index already exceeds the limit.
func (v *vectorLoop) minimumTrips(out *wasm.Body, n int32, zero bool) {
	switch {
	case zero:
		out.Raw(v.limit.raw)
		out.OpI32(wasm.OpI32Const, n)
		out.Op(wasm.OpI32GeU)
	case v.limit.Opcode == wasm.OpI32Const && uint32(v.limit.I32) >= uint32(n):
		out.Raw(v.counter.raw)
		out.OpI32(wasm.OpI32Const, v.limit.I32-n)
		out.Op(wasm.OpI32LeU)
	default:
		out.Raw(v.limit.raw)
		out.Op(wasm.OpI64ExtendI32U)
		out.Raw(v.counter.raw)
		out.Op(wasm.OpI64ExtendI32U)
		out.Op(wasm.OpI64Sub)
		out.OpI64(wasm.OpI64Const, int64(n))
		out.Op(wasm.OpI64GeS)
	}
}

// Consume memory size and stream byte length (both i64) from the stack.
// Interleaved statements may read after a preceding vector store.
// Guard both overlap directions for those streams.
func (v *vectorLoop) streamGuards(out *wasm.Body, bound uint32, writes []int, interleaved bool) {
	out.Op(wasm.OpI64Sub)
	if len(v.bases) > 1 {
		out.OpIndex(wasm.OpLocalTee, bound)
	}
	for j, b := range v.bases {
		if j > 0 {
			out.OpIndex(wasm.OpLocalGet, bound)
		}
		out.Raw(b.read)
		out.Op(wasm.OpI64ExtendI32U)
		out.Op(wasm.OpI64GeS)
		if j > 0 {
			out.Op(wasm.OpI32And)
		}
	}
	// A read may depend on an earlier batch, never on a later lane of
	// this batch. Require separated output ranges within the batch.
	for i, a := range writes {
		for j, b := range v.bases {
			if a == j {
				continue
			}
			other, done := false, false
			for k, c := range writes {
				if c == j {
					other = true
					done = k < i
				}
			}
			if done {
				continue
			}
			out.Raw(v.bases[a].read)
			out.Raw(b.read)
			out.Op(wasm.OpI32Sub)
			if other || interleaved {
				out.OpI32(wasm.OpI32Const, 15)
				out.Op(wasm.OpI32Add)
				out.OpI32(wasm.OpI32Const, 31)
			} else {
				out.OpI32(wasm.OpI32Const, 1)
				out.Op(wasm.OpI32Sub)
				out.OpI32(wasm.OpI32Const, 15)
			}
			out.Op(wasm.OpI32GeU)
			out.Op(wasm.OpI32And)
		}
	}
}

// Only vectorize independent terms of a floating-point recurrence.
// Finish each batch in lane order so every scalar rounding point survives.
func (g *generator) orderedFold(target *loopOutput, v *vectorLoop, p []loopInstruction) bool {
	last := len(p) - 1
	carry := p[last].Index
	if p[0].Opcode != wasm.OpLocalGet || p[0].Index != carry || carry == v.counter.Index {
		return false
	}
	op := p[last-1].Opcode
	var extract wasm.Opcode
	switch op {
	case wasm.OpF32Add, wasm.OpF32Sub:
		v.laneShape = laneShapes[wasm.OpF32Store]
		extract = wasm.OpF32x4ExtractLane
	case wasm.OpF64Add, wasm.OpF64Sub:
		v.laneShape = laneShapes[wasm.OpF64Store]
		extract = wasm.OpF64x2ExtractLane
	default:
		return false
	}
	// Simple dot products are cheaper without packing and extracting lanes.
	work := 0
	for _, d := range p[1 : last-1] {
		if _, ok := v.operators[d.Opcode]; ok {
			work++
		}
		if d.Opcode == wasm.OpF32Sqrt || d.Opcode == wasm.OpF64Sqrt || d.Opcode == wasm.OpF32Div || d.Opcode == wasm.OpF64Div {
			work += 3
		}
	}
	if work < 6 || v.limit.Opcode == wasm.OpI32Const && uint32(v.limit.I32) < 32 {
		return false
	}
	v.reduce, v.accumulator = op, carry
	if !v.fixed(v.limit) && v.limit.Opcode != wasm.OpI32Const || !v.values(p[1:last-1], 0) || v.soa != nil || len(v.bases) == 0 || len(v.bases) > 4 {
		return false
	}
	if v.body.Length()+150+len(v.bases)*24+g.patternGrowth > patternBudget {
		return false
	}
	tmp := g.newLocal(wasm.V128, "")
	v.body.OpIndex(wasm.OpLocalSet, tmp)
	v.body.OpIndex(wasm.OpLocalGet, carry)
	for i := byte(0); i < byte(16>>v.shift); i++ {
		v.body.OpIndex(wasm.OpLocalGet, tmp)
		v.body.OpLane(extract, i)
		v.body.Op(op)
	}
	v.body.OpIndex(wasm.OpLocalSet, carry)
	// This reduction has already been folded. Use the ordinary batch
	// emitter without its parallel integer accumulator.
	v.reduce = 0
	start := target.body.Length()
	v.emit(g, target.body, wasm.OpI32LtU, target.entry)
	g.patternGrowth += target.body.Length() - start
	return true
}
