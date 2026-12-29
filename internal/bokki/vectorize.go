package bokki

import "github.com/multteog/cupbokki/internal/wasm"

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
		wasm.OpF32Add:  wasm.OpF32x4Add,
		wasm.OpF32Sub:  wasm.OpF32x4Sub,
		wasm.OpF32Mul:  wasm.OpF32x4Mul,
		wasm.OpF32Div:  wasm.OpF32x4Div,
		wasm.OpF32Abs:  wasm.OpF32x4Abs,
		wasm.OpF32Neg:  wasm.OpF32x4Neg,
		wasm.OpF32Sqrt: wasm.OpF32x4Sqrt,
	}},
	wasm.OpF64Store: {3, wasm.OpF64Load, wasm.OpF64Load, wasm.OpF64Const, wasm.OpF64x2Splat, map[wasm.Opcode]wasm.Opcode{
		wasm.OpF64Add:  wasm.OpF64x2Add,
		wasm.OpF64Sub:  wasm.OpF64x2Sub,
		wasm.OpF64Mul:  wasm.OpF64x2Mul,
		wasm.OpF64Div:  wasm.OpF64x2Div,
		wasm.OpF64Abs:  wasm.OpF64x2Abs,
		wasm.OpF64Neg:  wasm.OpF64x2Neg,
		wasm.OpF64Sqrt: wasm.OpF64x2Sqrt,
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
	laneShape
	counter, limit loopInstruction
	bases          []loopInstruction
	body           wasm.Body
}

func (v *vectorLoop) fixed(d loopInstruction) bool {
	return d.Opcode == wasm.OpGlobalGet || (d.Opcode == wasm.OpLocalGet && d.Index != v.counter.Index)
}

// Match (index << shift) + base, recording each address for the guards.
func (v *vectorLoop) address(p []loopInstruction) int {
	if len(p) < 3 || p[0].Opcode != wasm.OpLocalGet || p[0].Index != v.counter.Index {
		return 0
	}
	i := 1
	if v.shift != 0 {
		if len(p) < 5 || p[1].Opcode != wasm.OpI32Const || p[1].I32 != v.shift || p[2].Opcode != wasm.OpI32Shl {
			return 0
		}
		i = 3
	}
	if (!v.fixed(p[i]) && p[i].Opcode != wasm.OpI32Const) || p[i+1].Opcode != wasm.OpI32Add {
		return 0
	}
	for _, d := range p[:i+2] {
		v.body.Raw(d.raw)
	}
	for _, b := range v.bases {
		if b.Opcode == p[i].Opcode && b.Index == p[i].Index && b.I32 == p[i].I32 {
			return i + 2
		}
	}
	v.bases = append(v.bases, p[i])
	return i + 2
}

func (v *vectorLoop) expression(p []loopInstruction) bool {
	n := v.address(p)
	if n == 0 {
		return false
	}
	p = p[n:]
	depth := 0
	for len(p) > 0 {
		d := p[0]
		if n = v.address(p); n > 0 {
			p = p[n:]
			if len(p) == 0 || p[0].Offset != 0 || (p[0].Opcode != v.load && p[0].Opcode != v.signedLoad) {
				return false
			}
			v.body.OpMemory(wasm.OpV128Load, 0, 0)
			depth++
		} else if v.fixed(d) || d.Opcode == v.constant {
			v.body.Raw(d.raw)
			v.body.Op(v.splat)
			depth++
		} else if op, ok := v.operators[d.Opcode]; ok && depth >= len(d.Instruction.Parameters) {
			depth += 1 - len(d.Instruction.Parameters)
			v.body.Op(op)
		} else {
			return false
		}
		p = p[1:]
	}
	v.body.OpMemory(wasm.OpV128Store, 0, 0)
	return depth == 1
}

// Widen before computing the exclusive end. A wrapping or trapping scalar
// access must retain all earlier side effects. A write less than 16 bytes
// ahead of an input can affect another lane in the same batch. Dependencies
// between batches are safe because batches execute in increasing order.
func (v *vectorLoop) guards(out *wasm.Body, comparison wasm.Opcode) {
	out.Raw(v.counter.raw)
	out.Raw(v.limit.raw)
	out.Op(comparison)
	if comparison == wasm.OpI32LtS {
		out.Raw(v.counter.raw)
		out.OpI32(wasm.OpI32Const, 0)
		out.Op(wasm.OpI32GeS)
		out.Op(wasm.OpI32And)
	}
	for i, b := range v.bases {
		out.Raw(b.raw)
		out.Op(wasm.OpI64ExtendI32U)
		out.Raw(v.limit.raw)
		out.Op(wasm.OpI64ExtendI32U)
		out.OpI64(wasm.OpI64Const, int64(v.shift))
		out.Op(wasm.OpI64Shl)
		out.Op(wasm.OpI64Add)
		out.OpIndex(wasm.OpMemorySize, 0)
		out.Op(wasm.OpI64ExtendI32U)
		out.OpI64(wasm.OpI64Const, 16)
		out.Op(wasm.OpI64Shl)
		out.Op(wasm.OpI64LeU)
		out.Op(wasm.OpI32And)
		if i > 0 {
			// (dst - src - 1) >=u 15 rejects exactly distances 1..15.
			out.Raw(v.bases[0].raw)
			out.Raw(b.raw)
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
func vectorize(out *wasm.Body, p []loopInstruction) string {
	const header, trailer = 5, 8
	if len(p) <= header+trailer {
		return "short-loop"
	}
	comparison := p[3].Opcode
	if comparison != wasm.OpI32LtU && comparison != wasm.OpI32LtS {
		return "comparison"
	}
	if p[1].Opcode != wasm.OpLocalGet || p[4].Opcode != wasm.OpIf {
		return "condition"
	}
	end := len(p) - trailer
	store, step := p[end], p[end+1:]
	shape, ok := laneShapes[store.Opcode]
	if !ok || store.Offset != 0 {
		return "store"
	}
	if !hasOpcodes(step, wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32Add, wasm.OpLocalSet, wasm.OpBr, wasm.OpEnd, wasm.OpEnd) {
		return "back-edge"
	}
	v := vectorLoop{laneShape: shape, counter: p[1], limit: p[2]}
	if step[0].Index != v.counter.Index || step[1].I32 != 1 || step[3].Index != v.counter.Index || step[4].Index != 1 {
		return "stride"
	}
	if (!v.fixed(v.limit) && v.limit.Opcode != wasm.OpI32Const) || !v.expression(p[header:end]) {
		return "expression"
	}
	v.emit(out, comparison)
	return ""
}

func (v *vectorLoop) emit(out *wasm.Body, comparison wasm.Opcode) {
	lanes := int32(16) >> v.shift
	v.guards(out, comparison)
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	out.OpBlock(wasm.OpLoop, wasm.BlockType{})
	out.Raw(v.limit.raw)
	out.Raw(v.counter.raw)
	out.Op(wasm.OpI32Sub)
	out.OpI32(wasm.OpI32Const, lanes)
	out.Op(wasm.OpI32GeU)
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	out.Raw(v.body.Bytes())
	out.Raw(v.counter.raw)
	out.OpI32(wasm.OpI32Const, lanes)
	out.Op(wasm.OpI32Add)
	out.OpIndex(wasm.OpLocalSet, v.counter.Index)
	out.OpIndex(wasm.OpBr, 1)
	out.Op(wasm.OpEnd)
	out.Op(wasm.OpEnd)
	out.Op(wasm.OpEnd)
}
