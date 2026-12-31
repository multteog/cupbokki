package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Each accepted expression maps lane for lane. For narrow stores only
// operations that commute with truncation modulo 2^width are legal.
type laneShape struct {
	shift                             int32
	load, signedLoad, constant, splat wasm.Opcode
	operators                         map[wasm.Opcode]wasm.Opcode
}

var laneShapes = map[wasm.Opcode]laneShape{
	wasm.OpI32Store: {2, wasm.OpI32Load, wasm.OpI32Load, wasm.OpI32Const, wasm.OpI32x4Splat, map[wasm.Opcode]wasm.Opcode{
		wasm.OpI32Add: wasm.OpI32x4Add,
		wasm.OpI32Sub: wasm.OpI32x4Sub,
		wasm.OpI32Mul: wasm.OpI32x4Mul,
		wasm.OpI32And: wasm.OpV128And,
		wasm.OpI32Or:  wasm.OpV128Or,
		wasm.OpI32Xor: wasm.OpV128Xor,
	}},
	wasm.OpI64Store: {3, wasm.OpI64Load, wasm.OpI64Load, wasm.OpI64Const, wasm.OpI64x2Splat, map[wasm.Opcode]wasm.Opcode{
		wasm.OpI64Add: wasm.OpI64x2Add,
		wasm.OpI64Sub: wasm.OpI64x2Sub,
		wasm.OpI64Mul: wasm.OpI64x2Mul,
		wasm.OpI64And: wasm.OpV128And,
		wasm.OpI64Or:  wasm.OpV128Or,
		wasm.OpI64Xor: wasm.OpV128Xor,
	}},
	wasm.OpF32Store: {2, wasm.OpF32Load, wasm.OpF32Load, wasm.OpF32Const, wasm.OpF32x4Splat, map[wasm.Opcode]wasm.Opcode{
		wasm.OpF32Add:     wasm.OpF32x4Add,
		wasm.OpF32Sub:     wasm.OpF32x4Sub,
		wasm.OpF32Mul:     wasm.OpF32x4Mul,
		wasm.OpF32Div:     wasm.OpF32x4Div,
		wasm.OpF32Abs:     wasm.OpF32x4Abs,
		wasm.OpF32Neg:     wasm.OpF32x4Neg,
		wasm.OpF32Min:     wasm.OpF32x4Min,
		wasm.OpF32Max:     wasm.OpF32x4Max,
		wasm.OpF32Ceil:    wasm.OpF32x4Ceil,
		wasm.OpF32Floor:   wasm.OpF32x4Floor,
		wasm.OpF32Trunc:   wasm.OpF32x4Trunc,
		wasm.OpF32Nearest: wasm.OpF32x4Nearest,
		wasm.OpF32Sqrt:    wasm.OpF32x4Sqrt,
	}},
	wasm.OpF64Store: {3, wasm.OpF64Load, wasm.OpF64Load, wasm.OpF64Const, wasm.OpF64x2Splat, map[wasm.Opcode]wasm.Opcode{
		wasm.OpF64Add:     wasm.OpF64x2Add,
		wasm.OpF64Sub:     wasm.OpF64x2Sub,
		wasm.OpF64Mul:     wasm.OpF64x2Mul,
		wasm.OpF64Div:     wasm.OpF64x2Div,
		wasm.OpF64Abs:     wasm.OpF64x2Abs,
		wasm.OpF64Neg:     wasm.OpF64x2Neg,
		wasm.OpF64Ceil:    wasm.OpF64x2Ceil,
		wasm.OpF64Floor:   wasm.OpF64x2Floor,
		wasm.OpF64Trunc:   wasm.OpF64x2Trunc,
		wasm.OpF64Nearest: wasm.OpF64x2Nearest,
		wasm.OpF64Sqrt:    wasm.OpF64x2Sqrt,
	}},
	wasm.OpI32Store8: {0, wasm.OpI32Load8U, wasm.OpI32Load8S, wasm.OpI32Const, wasm.OpI8x16Splat, map[wasm.Opcode]wasm.Opcode{
		wasm.OpI32Add: wasm.OpI8x16Add,
		wasm.OpI32Sub: wasm.OpI8x16Sub,
		wasm.OpI32And: wasm.OpV128And,
		wasm.OpI32Or:  wasm.OpV128Or,
		wasm.OpI32Xor: wasm.OpV128Xor,
	}},
	wasm.OpI32Store16: {1, wasm.OpI32Load16U, wasm.OpI32Load16S, wasm.OpI32Const, wasm.OpI16x8Splat, map[wasm.Opcode]wasm.Opcode{
		wasm.OpI32Add: wasm.OpI16x8Add,
		wasm.OpI32Sub: wasm.OpI16x8Sub,
		wasm.OpI32Mul: wasm.OpI16x8Mul,
		wasm.OpI32And: wasm.OpV128And,
		wasm.OpI32Or:  wasm.OpV128Or,
		wasm.OpI32Xor: wasm.OpV128Xor,
	}},
}

type vectorLoop struct {
	fill     bool
	fillByte byte
	laneShape
	counter, limit loopInstruction
	bases          []vectorBase
	nextLocal      uint32
	reduce         wasm.Opcode
	accumulator    uint32
	affine         bool
	pattern        bool
	table          *vectorLookup
	soa            *soaStream
	body           wasm.Body
}

func (v *vectorLoop) fixed(d loopInstruction) bool {
	return d.Opcode == wasm.OpGlobalGet || (d.Opcode == wasm.OpLocalGet && d.Index != v.counter.Index && (v.reduce == 0 || d.Index != v.accumulator))
}

// Normalize both base + ((offset + i) << scale) and the reversed
// operands emitted for local pointers. The effective base wraps in i32
// just like the source. Its exclusive end is checked in i64 below.
func (v *vectorLoop) address(p []loopInstruction) int {
	if len(p) < 3 {
		return 0
	}
	counter := func(x loopInstruction) bool { return x.Opcode == wasm.OpLocalGet && x.Index == v.counter.Index }
	fixed := func(x loopInstruction) bool { return v.fixed(x) || x.Opcode == wasm.OpI32Const }
	// Try the longer form first, then the ordinary unit-stride form.
	for _, offsetIndex := range []bool{true, false} {
		if offsetIndex && !v.affine {
			continue
		}
		length := 3
		if offsetIndex {
			length += 2
		}
		if v.shift != 0 {
			length += 2
		}
		if len(p) < length || p[length-1].Opcode != wasm.OpI32Add {
			continue
		}
		for _, baseFirst := range []bool{false, true} {
			base, index := p[length-2], p[:length-2]
			if baseFirst {
				base, index = p[0], p[1:length-1]
			}
			if !fixed(base) {
				continue
			}
			if v.shift != 0 {
				n := len(index)
				if index[n-2].Opcode != wasm.OpI32Const || index[n-2].I32 != v.shift || index[n-1].Opcode != wasm.OpI32Shl {
					continue
				}
			}
			var offset []byte
			if offsetIndex {
				if index[2].Opcode != wasm.OpI32Add {
					continue
				}
				switch {
				case counter(index[0]) && fixed(index[1]):
					offset = index[1].raw
				case counter(index[1]) && fixed(index[0]):
					offset = index[0].raw
				default:
					continue
				}
			} else if !counter(index[0]) {
				continue
			}
			v.body.Raw(v.counter.raw)
			if v.shift != 0 {
				v.body.OpI32(wasm.OpI32Const, v.shift)
				v.body.Op(wasm.OpI32Shl)
			}
			v.body.Raw(v.registerBase(base.raw, offset))
			v.body.Op(wasm.OpI32Add)
			return length
		}
	}
	return 0
}

type vectorBase struct {
	expression, read []byte
	cached           bool
	local            uint32
}

// Reserve local numbers while matching. Allocate only on acceptance, so
// an unsupported expression or an unprofitable loop adds no scratch locals.
func (v *vectorLoop) registerBase(base, offset []byte) []byte {
	var effective wasm.Body
	if offset != nil {
		effective.Raw(offset)
		if v.shift != 0 {
			effective.OpI32(wasm.OpI32Const, v.shift)
			effective.Op(wasm.OpI32Shl)
		}
		effective.Raw(base)
		effective.Op(wasm.OpI32Add)
		base = effective.Bytes()
	}
	for _, b := range v.bases {
		if bytes.Equal(b.expression, base) {
			return b.read
		}
	}
	read := base
	local := v.nextLocal
	if offset != nil {
		var get wasm.Body
		get.OpIndex(wasm.OpLocalGet, v.nextLocal)
		v.nextLocal++
		read = get.Bytes()
	}
	v.bases = append(v.bases, vectorBase{base, read, offset != nil, local})
	return read
}

// Compound stores evaluate their destination once, then tee the resulting
// address for the load. The generator releases this scratch local immediately
// after the store. Never treat a live source variable as scratch, or allow
// another access to this temporary in the same loop.
func (g *generator) compoundAddress(loop []loopInstruction, temp uint32) bool {
	if temp < g.parameterValueCount || int(temp) >= len(g.localNames) || g.localNames[temp] != "" {
		return false
	}
	uses := 0
	for _, d := range loop {
		if d.Index == temp && (d.Opcode == wasm.OpLocalGet || d.Opcode == wasm.OpLocalSet || d.Opcode == wasm.OpLocalTee) {
			uses++
		}
	}
	return uses == 2
}

// SIMD shifts take one i32 amount even for 64-bit lanes. Only full-width
// lanes share the scalar shift mask, so reject narrow stores.
func (v *vectorLoop) shiftOp(op wasm.Opcode) wasm.Opcode {
	switch v.load {
	case wasm.OpI32Load:
		switch op {
		case wasm.OpI32Shl:
			return wasm.OpI32x4Shl
		case wasm.OpI32ShrS:
			return wasm.OpI32x4ShrS
		case wasm.OpI32ShrU:
			return wasm.OpI32x4ShrU
		}
	case wasm.OpI64Load:
		switch op {
		case wasm.OpI64Shl:
			return wasm.OpI64x2Shl
		case wasm.OpI64ShrS:
			return wasm.OpI64x2ShrS
		case wasm.OpI64ShrU:
			return wasm.OpI64x2ShrU
		}
	}
	return 0
}

func (v *vectorLoop) expression(g *generator, loop, p []loopInstruction) bool {
	n := v.address(p)
	if n == 0 {
		return false
	}
	p = p[n:]
	// A constant repeated byte is a bulk fill, including zeroed word
	// arrays. Leave checked access and size-first policy unchanged.
	if v.affine && len(p) == 1 && p[0].Opcode == wasm.OpI32Const {
		x := uint32(p[0].I32)
		mask := uint32(0xffffffff) >> (32 - (8 << v.shift))
		if x&mask == (uint32(byte(x))*0x01010101)&mask {
			v.fill, v.fillByte = true, byte(x)
			return true
		}
	}
	depth := 0
	if len(p) >= 3 && p[0].Opcode == wasm.OpLocalTee && p[1].Opcode == wasm.OpLocalGet && p[0].Index == p[1].Index {
		if !g.compoundAddress(loop, p[0].Index) || p[2].Offset != 0 || (p[2].Opcode != v.load && p[2].Opcode != v.signedLoad) {
			return false
		}
		v.body.Raw(p[0].raw)
		v.body.Raw(p[1].raw)
		v.body.OpMemory(wasm.OpV128Load, 0, 0)
		depth++
		p = p[3:]
	}
	// Avoid duplicating an offset loop just for a copy or splat.
	// The extra base locals and alias checks cost more than the work saved.
	if depth == 0 && v.bases[0].cached && (len(p) == 1 || (len(p) > 0 && p[len(p)-1].Opcode == v.load)) {
		return false
	}
	return v.values(p, depth)
}

// A final 32-bit conversion preserves lane count and address scale.
// Match the expression in its input type and convert only the result.
func (v *vectorLoop) storeConversion(op wasm.Opcode) wasm.Opcode {
	switch {
	case v.load == wasm.OpI32Load && op == wasm.OpI32TruncSatF32U:
		v.laneShape = laneShapes[wasm.OpF32Store]
		return wasm.OpI32x4TruncSatF32x4U
	case v.load == wasm.OpI32Load && op == wasm.OpI32TruncSatF32S:
		v.laneShape = laneShapes[wasm.OpF32Store]
		return wasm.OpI32x4TruncSatF32x4S
	case v.load == wasm.OpF32Load && op == wasm.OpF32ConvertI32U:
		v.laneShape = laneShapes[wasm.OpI32Store]
		return wasm.OpF32x4ConvertI32x4U
	case v.load == wasm.OpF32Load && op == wasm.OpF32ConvertI32S:
		v.laneShape = laneShapes[wasm.OpI32Store]
		return wasm.OpF32x4ConvertI32x4S
	}
	return 0
}

func (v *vectorLoop) values(p []loopInstruction, depth int) bool {
	// Compound assignments already have a destination-typed operand.
	var convert wasm.Opcode
	if v.affine && depth == 0 && v.reduce == 0 && len(p) > 1 {
		convert = v.storeConversion(p[len(p)-1].Opcode)
		if convert != 0 {
			p = p[:len(p)-1]
		}
	}
	for len(p) > 0 {
		d := p[0]
		// Unsigned SIMD saturation maps negatives, both zeros and NaN
		// to zero, even after a final min with an arbitrary upper bound.
		if convert == wasm.OpI32x4TruncSatF32x4U && depth > 0 && d.Opcode == wasm.OpF32Const && d.F32Bits<<1 == 0 &&
			(len(p) == 2 || (len(p) == 4 && (v.fixed(p[2]) || p[2].Opcode == wasm.OpF32Const) && p[3].Opcode == wasm.OpF32Min)) && p[1].Opcode == wasm.OpF32Max {
			p = p[2:]
			continue
		}
		if n := v.address(p); n > 0 {
			p = p[n:]
			if depth == 0 && convert == 0 {
				if consumed := v.lookup(p); consumed > 0 {
					p = p[consumed:]
					depth++
					continue
				}
			}
			if len(p) == 0 || p[0].Offset != 0 || (p[0].Opcode != v.load && p[0].Opcode != v.signedLoad) {
				return false
			}
			v.body.OpMemory(wasm.OpV128Load, 0, 0)
			depth++
		} else if n := v.soaLoad(p); n != 0 {
			p = p[n:]
			depth++
			continue
		} else if v.fixed(d) || d.Opcode == v.constant {
			if depth > 0 && len(p) >= 2 {
				if op := v.shiftOp(p[1].Opcode); op != 0 {
					v.body.Raw(d.raw)
					if v.shift == 3 {
						v.body.Op(wasm.OpI32WrapI64)
					}
					v.body.Op(op)
					p = p[2:]
					continue
				}
			}
			v.body.Raw(d.raw)
			v.body.Op(v.splat)
			depth++
		} else if v.affine && depth >= 4 && len(p) > 1 && p[1].Opcode == wasm.OpSelect && laneCompare(v.load, d.Opcode) != 0 {
			// Scalar comparisons produce 0/1, vector comparisons produce
			// masks. Consume the mask immediately, never as a numeric value.
			v.body.Op(laneCompare(v.load, d.Opcode))
			v.body.Op(wasm.OpV128Bitselect)
			depth -= 3
			p = p[1:]
		} else if v.affine && v.reduce == 0 && depth > 0 && d.Opcode == wasm.OpI32Popcnt && v.load == wasm.OpI32Load {
			// Sum adjacent byte counts twice to recover each 32-bit
			// lane. Keep reductions scalar to avoid a long dependency chain.
			v.body.Op(wasm.OpI8x16Popcnt)
			v.body.Op(wasm.OpI16x8ExtaddPairwiseI8x16U)
			v.body.Op(wasm.OpI32x4ExtaddPairwiseI16x8U)
		} else if op, ok := v.operators[d.Opcode]; ok && depth >= len(d.Instruction.Parameters) {
			depth += 1 - len(d.Instruction.Parameters)
			v.body.Op(op)
		} else {
			return false
		}
		p = p[1:]
	}
	if convert != 0 {
		v.body.Op(convert)
	}
	if v.reduce == 0 {
		v.body.OpMemory(wasm.OpV128Store, 0, 0)
	}
	return depth == 1
}

// Accept a single constant, never a constant prefix of a dynamic address.
func constantAddress(raw []byte) (uint64, bool) {
	if len(raw) == 0 || raw[0] != byte(wasm.OpI32Const) {
		return 0, false
	}
	d, end, ok := wasm.Decode(raw, 0)
	return uint64(uint32(d.I32)), ok && end == len(raw)
}

// Vector batches run in scalar order. Only forward dependencies within
// the same 16-byte batch need the alias fallback. Full-range proofs also
// rule out traps before partially completed scalar writes.
func (v *vectorLoop) staticRanges(g *generator, out *wasm.Body) bool {
	if v.soa != nil {
		return v.soaStatic(g, out)
	}
	if len(v.bases) == 0 {
		return false
	}
	minimum := g.compilation.minimumMemoryBytes()
	capacity := minimum
	var dst uint64
	for i, b := range v.bases {
		base, ok := constantAddress(b.expression)
		if !ok || b.cached || base >= minimum {
			return false
		}
		capacity = min(capacity, minimum-base)
		if i == 0 {
			dst = base
		} else if v.reduce == 0 && dst > base && dst-base < 16 {
			return false
		}
	}
	limit := min(capacity>>v.shift, uint64(^uint32(0)))
	if v.limit.Opcode == wasm.OpI32Const {
		return uint64(uint32(v.limit.I32)) <= limit
	}
	out.Raw(v.limit.raw)
	out.OpI32(wasm.OpI32Const, int32(limit))
	out.Op(wasm.OpI32LeU)
	out.Op(wasm.OpI32And)
	return true
}

func (v *vectorLoop) nonempty(out *wasm.Body, comparison wasm.Opcode) {
	out.Raw(v.counter.raw)
	out.Raw(v.limit.raw)
	out.Op(comparison)
	if comparison == wasm.OpI32LtS {
		out.Raw(v.counter.raw)
		out.OpI32(wasm.OpI32Const, 0)
		out.Op(wasm.OpI32GeS)
		out.Op(wasm.OpI32And)
	}
}

// Use i64 for exclusive ends. A 65536-page memory has 2^32 bytes.
func emitMemoryBytes(out *wasm.Body) {
	out.OpIndex(wasm.OpMemorySize, 0)
	out.Op(wasm.OpI64ExtendI32U)
	out.OpI64(wasm.OpI64Const, 16)
	out.Op(wasm.OpI64Shl)
}

func emitByteCount(out *wasm.Body, count loopInstruction, shift int32) {
	if count.Opcode == wasm.OpI32Const {
		out.OpI64(wasm.OpI64Const, int64(uint32(count.I32))<<shift)
	} else {
		out.Raw(count.raw)
		out.Op(wasm.OpI64ExtendI32U)
		if shift != 0 {
			out.OpI64(wasm.OpI64Const, int64(shift))
			out.Op(wasm.OpI64Shl)
		}
	}
}

// Widen before computing the exclusive end. A wrapping or trapping scalar
// access must retain all earlier side effects. A write less than 16 bytes
// ahead of an input can affect another lane in the same batch. Dependencies
// between batches are safe because batches execute in increasing order.
func (v *vectorLoop) rangeGuards(g *generator, out *wasm.Body) {
	if v.soa != nil {
		if v.soaGuards(g, out) {
			return
		}
	} else if v.staticRanges(g, out) {
		return
	}
	// A read-only reduction over a contiguous i32 stream changes only
	// locals. Each vector load covers exactly four scalar loads, so an
	// out-of-bounds trap has the same observable state. Only prove that
	// no lane address wraps: limit-1 <= (MaxUint32-base)/4.
	if v.soa == nil && v.reduce != 0 && v.shift == 2 && len(v.bases) == 1 && !v.bases[0].cached {
		out.Raw(v.bases[0].read)
		out.OpI32(wasm.OpI32Const, -1)
		out.Op(wasm.OpI32Xor)
		out.OpI32(wasm.OpI32Const, v.shift)
		out.Op(wasm.OpI32ShrU)
		if v.limit.Opcode == wasm.OpI32Const {
			out.OpI32(wasm.OpI32Const, v.limit.I32-1)
		} else {
			out.Raw(v.limit.raw)
			out.OpI32(wasm.OpI32Const, 1)
			out.Op(wasm.OpI32Sub)
		}
		out.Op(wasm.OpI32GeU)
		out.Op(wasm.OpI32And)
		return
	}
	// Compute the largest legal base once for all inputs. A negative
	// result means even base zero would exceed the current memory.
	emitMemoryBytes(out)
	emitByteCount(out, v.limit, v.shift)
	out.Op(wasm.OpI64Sub)
	for _, b := range v.bases {
		if b.cached {
			g.newLocal(wasm.I32, "")
		}
	}
	var bound uint32
	if len(v.bases) > 1 {
		bound = g.newLocal(wasm.I64, "")
		out.OpIndex(wasm.OpLocalTee, bound)
	}
	for i, b := range v.bases {
		if i > 0 {
			out.OpIndex(wasm.OpLocalGet, bound)
		}
		out.Raw(b.expression)
		if b.cached {
			out.OpIndex(wasm.OpLocalTee, b.local)
		}
		out.Op(wasm.OpI64ExtendI32U)
		out.Op(wasm.OpI64GeS)
		out.Op(wasm.OpI32And)
		if i > 0 && v.reduce == 0 {
			// (dst - src - 1) >=u 15 rejects exactly distances 1..15.
			out.Raw(v.bases[0].read)
			out.Raw(b.read)
			out.Op(wasm.OpI32Sub)
			out.OpI32(wasm.OpI32Const, 1)
			out.Op(wasm.OpI32Sub)
			out.OpI32(wasm.OpI32Const, 15)
			out.Op(wasm.OpI32GeU)
			out.Op(wasm.OpI32And)
		}
	}
}

func hasOpcodes(p []loopInstruction, pattern ...wasm.Opcode) bool {
	if len(p) != len(pattern) {
		return false
	}
	for i, op := range pattern {
		if p[i].Opcode != op {
			return false
		}
	}
	return true
}

// Match the generator's unit-stride loop, including the exact back edge.
// Any additional assignment, early exit or unsupported operation rejects it.
func (g *generator) vectorize(target *loopOutput, p []loopInstruction) string {
	out := target.body
	const header, trailer = 5, 8
	if len(p) <= header+trailer {
		return "short-loop"
	}
	if p[2].Opcode == wasm.OpIf && !g.compilation.options.Shrink && !g.compilation.options.Safe && g.countdown(out, p) {
		return ""
	}
	counter, limit, comparison := p[1], p[2], p[3].Opcode
	// Both operands must be leaf reads, so reversing the comparison cannot
	// reorder effects or traps.
	if comparison == wasm.OpI32GtU || comparison == wasm.OpI32GtS {
		counter, limit = limit, counter
		if comparison == wasm.OpI32GtU {
			comparison = wasm.OpI32LtU
		} else {
			comparison = wasm.OpI32LtS
		}
	}
	if comparison != wasm.OpI32LtU && comparison != wasm.OpI32LtS {
		return "comparison"
	}
	if counter.Opcode != wasm.OpLocalGet || p[4].Opcode != wasm.OpIf {
		return "condition"
	}
	end := len(p) - trailer
	store, step := p[end], p[end+1:]
	shape, ok := laneShapes[store.Opcode]
	reduce := store.Opcode == wasm.OpLocalSet && !g.compilation.options.Shrink && !g.compilation.options.Safe
	if reduce {
		shape, ok = laneShapes[wasm.OpI32Store]
	}
	if !ok || store.Offset != 0 {
		return "store"
	}
	if !hasOpcodes(step, wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32Add, wasm.OpLocalSet, wasm.OpBr, wasm.OpEnd, wasm.OpEnd) {
		return "back-edge"
	}
	v := vectorLoop{
		pattern: target.pattern, nextLocal: g.parameterValueCount + uint32(len(g.wasmLocals)),
		laneShape: shape, counter: counter, limit: limit,
		affine: !g.compilation.options.Shrink && !g.compilation.options.Safe,
	}
	if step[0].Index != v.counter.Index || step[1].I32 != 1 || step[3].Index != v.counter.Index || step[4].Index != 1 {
		return "stride"
	}
	if reduce {
		if !v.reduction(p[header:end], store.Index) {
			return "reduction"
		}
	} else if !v.expression(g, p, p[header:end]) {
		return "expression"
	}
	if !v.fixed(v.limit) && v.limit.Opcode != wasm.OpI32Const {
		return "expression"
	}
	if comparison == wasm.OpI32LtU && v.soa == nil && target.tail.remainder(counter, limit, 16>>v.shift) {
		return "scalar-tail"
	}
	// Products add an identity splat and a horizontal fold. Estimate
	// setup before allocating locals and charge actual bytes thereafter.
	// Record streams already have their own shuffle and growth budget.
	product := v.reduce == wasm.OpI32Mul && v.soa == nil
	advanced := v.pattern || v.table != nil
	if advanced && (v.soa != nil || g.patternGrowth+v.body.Length()+156+24*len(v.bases) > patternBudget) {
		return "cost"
	}
	if product && g.productGrowth+v.body.Length()+112+16*len(v.bases) > 400 {
		return "cost"
	}
	if v.soa != nil && !v.soaProfitable(g.soaGrowth) {
		return "cost"
	}
	if v.limit.Opcode == wasm.OpI32Const {
		// The guarded path accepts only nonnegative counters. Even at
		// counter zero, do not generate a vector loop if it cannot pay
		// for the guards and a complete SIMD batch.
		trips := uint32(v.limit.I32)
		lanes := uint32(16) >> v.shift
		if (advanced || v.reduce == wasm.OpI32Mul) && trips < 2*lanes {
			return "cost"
		}
		work := uint64(trips/lanes) * uint64(lanes-1) * uint64(end-header+trailer)
		setup := 12 + 12*len(v.bases) + 8*(len(v.bases)-1)
		if reduce {
			setup += 24
		}
		if (comparison == wasm.OpI32LtS && v.limit.I32 < 0) || work < uint64(setup) {
			return "cost"
		}
	}
	if v.fill {
		// Keep small constant fills scalar. Duplicating a simple fixed
		// global loop can also push the caller past a JIT inlining limit.
		if v.limit.Opcode == wasm.OpI32Const && (uint64(uint32(v.limit.I32))<<v.shift < 4096 || (!v.bases[0].cached && wasm.Opcode(v.bases[0].read[0]) == wasm.OpGlobalGet)) {
			return "cost"
		}
		v.emitFill(g, out, comparison)
		return "memory.fill"
	}
	start := out.Length()
	if v.table == nil && target.entry && v.wholeBatches(g) && v.staticRanges(g, out) {
		if v.soa != nil {
			v.soaLocals(g)
		}
		v.emitRun(g, out, true, true)
		target.complete = true
	} else {
		v.emit(g, out, comparison, target.entry)
	}
	if advanced {
		g.patternGrowth += out.Length() - start
	}
	if product {
		g.productGrowth += out.Length() - start
	}
	if v.soa != nil {
		g.soaGrowth += out.Length() - start
		if g.compilation.options.ReportLoop != nil {
			g.loopSoA = true
		}
	}
	return ""
}

// Used only at function entry with proven, nonwrapping array ranges.
func (v *vectorLoop) wholeBatches(g *generator) bool {
	lanes := int32(16) >> v.shift
	return v.counter.Index >= g.parameterValueCount && v.limit.Opcode == wasm.OpI32Const && v.limit.I32 > 0 && v.limit.I32%lanes == 0
}

// For guarded reductions over constant ranges some engines prefer a
// top test. Proven complete static batches need no fallback at all.
func (v *vectorLoop) bottomTest() bool {
	return v.limit.Opcode != wasm.OpI32Const || v.reduce == 0 || v.reduce == wasm.OpI32Mul
}

func (v *vectorLoop) emit(g *generator, out *wasm.Body, comparison wasm.Opcode, entry bool) {
	minimum := int32(16) >> v.shift
	// The product's identity splat and horizontal multiplies need
	// two batches to amortize setup. Keep the batch stride unchanged.
	if v.reduce == wasm.OpI32Mul {
		minimum *= 2
	}
	// Fold the first batch check into the existing entry test when
	// either operand is known. Only subtract the minimum after ruling out
	// underflow. A signed negative start fails the unsigned upper bound
	// for a positive signed constant limit.
	fixed := v.limit.Opcode == wasm.OpI32Const && uint32(v.limit.I32) >= uint32(minimum)
	zero := entry && v.counter.Index >= g.parameterValueCount
	bottom := (fixed || zero) && v.bottomTest()
	switch {
	case !bottom:
		v.nonempty(out, comparison)
		if v.reduce == wasm.OpI32Mul {
			out.Raw(v.limit.raw)
			out.Raw(v.counter.raw)
			out.Op(wasm.OpI32Sub)
			out.OpI32(wasm.OpI32Const, minimum)
			out.Op(wasm.OpI32GeU)
			out.Op(wasm.OpI32And)
			bottom = true
		}
	case fixed:
		out.Raw(v.counter.raw)
		out.OpI32(wasm.OpI32Const, v.limit.I32-minimum)
		out.Op(wasm.OpI32LeU)
	default:
		out.Raw(v.limit.raw)
		out.OpI32(wasm.OpI32Const, minimum)
		if comparison == wasm.OpI32LtS {
			out.Op(wasm.OpI32GeS)
		} else {
			out.Op(wasm.OpI32GeU)
		}
	}
	v.rangeGuards(g, out)
	v.lookupGuard(out)
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	v.emitRun(g, out, bottom, entry && bottom)
	out.Op(wasm.OpEnd)
}

// Use the same entry and range proofs for stores and integer reductions.
// At function entry a fresh v128 local already contains four zero lanes.
func (v *vectorLoop) emitRun(g *generator, out *wasm.Body, bottom, entry bool) {
	if v.table != nil {
		v.table.local = g.newLocal(wasm.V128, "")
	}
	var partial uint32
	if v.reduce != 0 {
		partial = g.newLocal(wasm.V128, "")
		identity := int32(0)
		switch v.reduce {
		case wasm.OpI32And:
			identity = -1
		case wasm.OpI32Mul:
			identity = 1
		}
		if identity != 0 || !entry {
			out.OpI32(wasm.OpI32Const, identity)
			out.Op(wasm.OpI32x4Splat)
			out.OpIndex(wasm.OpLocalSet, partial)
		}
	}
	v.batchLoop(out, bottom, 0, partial)
	if v.reduce != 0 {
		out.OpIndex(wasm.OpLocalGet, v.accumulator)
		for lane := byte(0); lane < 4; lane++ {
			out.OpIndex(wasm.OpLocalGet, partial)
			out.OpLane(wasm.OpI32x4ExtractLane, lane)
			out.Op(v.reduce)
		}
		out.OpIndex(wasm.OpLocalSet, v.accumulator)
	}
}

// Distributed stores always have a complete batch and no accumulator.
func (v *vectorLoop) emitBatches(out *wasm.Body, last uint32) {
	v.batchLoop(out, true, last, 0)
}

func (v *vectorLoop) batchLoop(out *wasm.Body, bottom bool, last, partial uint32) {
	lanes := int32(16) >> v.shift
	out.OpBlock(wasm.OpLoop, wasm.BlockType{})
	if !bottom {
		out.Raw(v.limit.raw)
		out.Raw(v.counter.raw)
		out.Op(wasm.OpI32Sub)
		out.OpI32(wasm.OpI32Const, lanes)
		out.Op(wasm.OpI32GeU)
		out.OpBlock(wasm.OpIf, wasm.BlockType{})
	}
	if v.reduce != 0 {
		out.OpIndex(wasm.OpLocalGet, partial)
	}
	if v.table != nil {
		v.table.emit(out, v.body.Bytes())
	} else {
		out.Raw(v.body.Bytes())
	}
	if v.reduce != 0 {
		out.Op(v.operators[v.reduce])
		out.OpIndex(wasm.OpLocalSet, partial)
	}
	out.Raw(v.counter.raw)
	out.OpI32(wasm.OpI32Const, lanes)
	out.Op(wasm.OpI32Add)
	if !bottom {
		out.OpIndex(wasm.OpLocalSet, v.counter.Index)
		out.OpIndex(wasm.OpBr, 1)
		out.Op(wasm.OpEnd)
		out.Op(wasm.OpEnd)
		return
	}
	// The caller proved at least one complete batch. A distributed loop
	// reuses its saved last start instead of repeating the subtraction.
	out.OpIndex(wasm.OpLocalTee, v.counter.Index)
	if v.limit.Opcode == wasm.OpI32Const {
		out.OpI32(wasm.OpI32Const, v.limit.I32-lanes)
	} else if last != 0 {
		out.OpIndex(wasm.OpLocalGet, last)
	} else {
		out.Raw(v.limit.raw)
		out.OpI32(wasm.OpI32Const, lanes)
		out.Op(wasm.OpI32Sub)
	}
	out.Op(wasm.OpI32LeU)
	out.OpIndex(wasm.OpBrIf, 0)
	out.Op(wasm.OpEnd)
}

// Only associative wrapping integer operations may reorder lanes. The
// accumulator must occur exactly once, outside the independent input tree.
func (v *vectorLoop) reduction(p []loopInstruction, local uint32) bool {
	if len(p) < 3 || local == v.counter.Index || p[0].Opcode != wasm.OpLocalGet || p[0].Index != local {
		return false
	}
	v.accumulator, v.reduce = local, p[len(p)-1].Opcode
	switch v.reduce {
	case wasm.OpI32Add, wasm.OpI32Mul, wasm.OpI32And, wasm.OpI32Or, wasm.OpI32Xor:
		return v.values(p[1:len(p)-1], 0) && (len(v.bases) > 0 || v.soa != nil)
	}
	return false
}

// memory.fill checks the entire destination before writing. Enter it only
// for a proven range and a representable byte count; otherwise the scalar
// loop must perform every write preceding the first failing access.
func (v *vectorLoop) emitFill(g *generator, out *wasm.Body, comparison wasm.Opcode) {
	v.nonempty(out, comparison)
	v.rangeGuards(g, out)
	if v.shift > 0 && (v.limit.Opcode != wasm.OpI32Const || uint32(v.limit.I32) > ^uint32(0)>>v.shift) {
		out.Raw(v.limit.raw)
		out.OpI32(wasm.OpI32Const, int32(^uint32(0)>>v.shift))
		out.Op(wasm.OpI32LeU)
		out.Op(wasm.OpI32And)
	}
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	out.Raw(v.body.Bytes())
	out.OpI32(wasm.OpI32Const, int32(int8(v.fillByte)))
	out.Raw(v.limit.raw)
	out.Raw(v.counter.raw)
	out.Op(wasm.OpI32Sub)
	if v.shift != 0 {
		out.OpI32(wasm.OpI32Const, v.shift)
		out.Op(wasm.OpI32Shl)
	}
	out.OpIndex(wasm.OpMemoryFill, 0)
	out.Raw(v.limit.raw)
	out.OpIndex(wasm.OpLocalSet, v.counter.Index)
	out.Op(wasm.OpEnd)
}
