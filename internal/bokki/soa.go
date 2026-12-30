package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Transpose a batch of packed records into one vector per requested field.
// The structure of arrays lives only in registers. Linear memory (including
// stack storage visible through raw pointers) keeps its original ABI.
type soaStream struct {
	base    []byte
	stride  uint32
	address uint32 // scratch i32 followed by the loaded v128 chunks
	columns [4]uint32
	halves  [2]uint32
}

// Match the complete expression base + i * recordSize, in either order,
// followed by a constant-offset scalar field load. Accept only one stream
// and full-width fields: no implicit truncation or numeric conversion.
func (v *vectorLoop) soaLoad(p []loopInstruction) int {
	if !v.affine || v.shift < 2 || len(p) < 6 || p[4].Opcode != wasm.OpI32Add || p[5].Opcode != v.load {
		return 0
	}
	base, index := p[3], p[:3]
	if p[0].Opcode != wasm.OpLocalGet || p[0].Index != v.counter.Index {
		base, index = p[0], p[1:4]
	}
	if (!v.fixed(base) && base.Opcode != wasm.OpI32Const) || index[0].Opcode != wasm.OpLocalGet || index[0].Index != v.counter.Index || index[1].Opcode != wasm.OpI32Const {
		return 0
	}
	size := uint32(1) << v.shift
	stride := uint32(index[1].I32)
	switch index[2].Opcode {
	case wasm.OpI32Shl:
		stride = 1 << (stride & 31)
	case wasm.OpI32Mul:
	default:
		return 0
	}
	field := p[5].Offset
	if (stride != 8 && stride != 12 && stride != 16) || stride%size != 0 || stride <= size || field >= stride || field%size != 0 {
		return 0
	}
	if v.soa == nil {
		a := &soaStream{base: base.raw, stride: stride, address: v.nextLocal}
		v.soa = a
		v.nextLocal++
		v.body.Raw(base.raw)
		v.body.Raw(index[0].raw)
		v.body.Raw(index[1].raw)
		v.body.Raw(index[2].raw)
		v.body.Op(wasm.OpI32Add)
		for i := uint32(0); i < stride/size; i++ {
			if i == 0 {
				v.body.OpIndex(wasm.OpLocalTee, a.address)
			} else {
				v.body.OpIndex(wasm.OpLocalGet, a.address)
			}
			v.body.OpMemory(wasm.OpV128Load, 0, i*16)
			v.body.OpIndex(wasm.OpLocalSet, v.nextLocal)
			v.nextLocal++
		}
	} else if stride != v.soa.stride || !bytes.Equal(base.raw, v.soa.base) {
		return 0
	}
	v.soaColumn(field / size)
	return 6
}

// The immediate uses byte numbers, while every transpose here moves
// complete 32-bit words, including the two halves of each 64-bit field.
func (v *vectorLoop) soaShuffle(x, y, z, w byte) {
	var mask [16]byte
	for j, word := range [4]byte{x, y, z, w} {
		for k := byte(0); k < 4; k++ {
			mask[j*4+int(k)] = 4*word + k
		}
	}
	v.body.OpBytes16(wasm.OpI8x16Shuffle, mask)
}

func (v *vectorLoop) soaColumn(field uint32) {
	a := v.soa
	if slot := a.columns[field]; slot != 0 {
		v.body.OpIndex(wasm.OpLocalGet, slot)
		return
	}
	first := a.address + 1
	f := byte(field)
	switch {
	case a.stride == 16 && v.shift == 2:
		// Share the two half-transposes between adjacent fields:
		// [x0 y0 x1 y1] and [x2 y2 x3 y3] yield both x and y.
		pair := field / 2
		for half := uint32(0); half < 2; half++ {
			if slot := a.halves[pair]; slot != 0 {
				v.body.OpIndex(wasm.OpLocalGet, slot+half)
				continue
			}
			v.body.OpIndex(wasm.OpLocalGet, first+2*half)
			v.body.OpIndex(wasm.OpLocalGet, first+2*half+1)
			k := f & 2
			v.soaShuffle(k, k+1, k+4, k+5)
			v.body.OpIndex(wasm.OpLocalTee, v.nextLocal)
			v.nextLocal++
		}
		if a.halves[pair] == 0 {
			a.halves[pair] = v.nextLocal - 2
		}
		k := f & 1
		v.soaShuffle(k, k+2, k+4, k+6)
	default:
		v.body.OpIndex(wasm.OpLocalGet, first)
		v.body.OpIndex(wasm.OpLocalGet, first+1)
		switch {
		case v.shift == 3:
			k := 2 * f
			v.soaShuffle(k, k+1, k+4, k+5)
		case a.stride == 8:
			v.soaShuffle(f, f+2, f+4, f+6)
		default:
			// [x0 y0 z0 x1] [y1 z1 x2 y2] [z2 x3 y3 z3]
			v.soaShuffle(f, f+3, (f+6)&7, 0)
			v.body.OpIndex(wasm.OpLocalGet, first+2)
			if f == 2 {
				v.soaShuffle(0, 1, 4, 7)
			} else {
				v.soaShuffle(0, 1, 2, 5+f)
			}
		}
	}
	a.columns[field] = v.nextLocal
	v.body.OpIndex(wasm.OpLocalTee, v.nextLocal)
	v.nextLocal++
}

// Avoid wasting bandwidth on sparse gathers or emitting excessive shuffle
// immediates. The sole other memory stream must be the plain destination.
func (v *vectorLoop) soaProfitable(growth int) bool {
	if v.reduce != 0 {
		if len(v.bases) != 0 {
			return false
		}
	} else if len(v.bases) != 1 || v.bases[0].cached {
		return false
	}
	columns := 0
	for _, slot := range v.soa.columns {
		if slot != 0 {
			columns++
		}
	}
	// Account for the guard and vector loop header before reserving any
	// temporaries. Charge the actual emitted bytes against the next loop.
	const overhead, budget = 112, 400
	return columns >= 2 && v.body.Length() <= 256 && v.nextLocal < 127 &&
		growth+v.body.Length()+overhead <= budget &&
		(v.limit.Opcode != wasm.OpI32Const || uint32(v.limit.I32) >= 16)
}

// A fixed array loop may need no dynamic range or alias checks. Use the
// actual guaranteed memory size. Do not infer an allocation from a pointer.
func (v *vectorLoop) soaStatic(g *generator) bool {
	if v.limit.Opcode != wasm.OpI32Const {
		return false
	}
	address := func(raw []byte) (uint64, bool) {
		d, end, ok := wasm.Decode(raw, 0)
		return uint64(uint32(d.I32)), ok && end == len(raw) && d.Opcode == wasm.OpI32Const
	}
	src, ok := address(v.soa.base)
	n := uint64(uint32(v.limit.I32))
	end := src + n*uint64(v.soa.stride)
	minimum := max(uint64(g.compilation.heapStart), max(1, uint64(g.compilation.options.MemoryPages))*pageSize)
	if !ok || end > minimum {
		return false
	}
	if v.reduce != 0 {
		return true
	}
	dst, ok := address(v.bases[0].read)
	return ok && (dst <= src || dst >= end && dst+(n<<v.shift) <= minimum)
}

// Prove the entire source span before reading even the first batch.
// Including unused bytes in the proof protects against out-of-range final
// records. On failure the original scalar loop preserves partial writes.
// Return true if there is no further destination range check to emit.
func (v *vectorLoop) soaGuards(g *generator, out *wasm.Body) bool {
	a := v.soa
	g.newLocal(wasm.I32, "")
	for i := a.address + 1; i < v.nextLocal; i++ {
		g.newLocal(wasm.V128, "")
	}
	if v.soaStatic(g) {
		return true
	}
	// In-place compaction consumes records faster than it writes output,
	// so the source proof also covers all writes through the same base.
	covered := v.reduce != 0 || bytes.Equal(a.base, v.bases[0].read)
	out.Raw(a.base)
	out.Op(wasm.OpI64ExtendI32U)
	if v.limit.Opcode == wasm.OpI32Const {
		out.OpI64(wasm.OpI64Const, int64(uint32(v.limit.I32))*int64(a.stride))
	} else {
		out.Raw(v.limit.raw)
		out.Op(wasm.OpI64ExtendI32U)
		out.OpI64(wasm.OpI64Const, int64(a.stride))
		out.Op(wasm.OpI64Mul)
	}
	out.Op(wasm.OpI64Add)
	var end uint32
	if !covered {
		end = g.newLocal(wasm.I64, "")
		out.OpIndex(wasm.OpLocalTee, end)
	}
	out.OpIndex(wasm.OpMemorySize, 0)
	out.Op(wasm.OpI64ExtendI32U)
	out.OpI64(wasm.OpI64Const, 16)
	out.Op(wasm.OpI64Shl)
	out.Op(wasm.OpI64LeU)
	out.Op(wasm.OpI32And)
	if !covered {
		// A destination at or below the source cannot overwrite later
		// input records, because the output stride is strictly smaller.
		dst := v.bases[0].read
		out.Raw(dst)
		out.Raw(a.base)
		out.Op(wasm.OpI32LeU)
		out.Raw(dst)
		out.Op(wasm.OpI64ExtendI32U)
		out.OpIndex(wasm.OpLocalGet, end)
		out.Op(wasm.OpI64GeU)
		out.Op(wasm.OpI32Or)
		out.Op(wasm.OpI32And)
	}
	return covered
}
