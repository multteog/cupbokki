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
	halves  [3]uint32 // cached by the lower field of each pair
	partner byte      // XOR distance between fields sharing a half-transpose
}

// recordAddress expects five instructions ending in i32.add.
func (v *vectorLoop) recordAddress(p []loopInstruction) (loopInstruction, []loopInstruction, uint32) {
	base, index := p[3], p[:3]
	if p[0].Opcode != wasm.OpLocalGet || p[0].Index != v.counter.Index {
		base, index = p[0], p[1:4]
	}
	if (!v.fixed(base) && base.Opcode != wasm.OpI32Const) || index[0].Opcode != wasm.OpLocalGet || index[0].Index != v.counter.Index || index[1].Opcode != wasm.OpI32Const {
		return loopInstruction{}, nil, 0
	}

	stride := uint32(index[1].I32)
	switch index[2].Opcode {
	case wasm.OpI32Shl:
		stride = 1 << (stride & 31)
	case wasm.OpI32Mul:
	default:
		return loopInstruction{}, nil, 0
	}
	size := uint32(1) << v.shift
	if (stride != 8 && stride != 12 && stride != 16) || stride%size != 0 || stride <= size {
		stride = 0
	}
	return base, index, stride
}

// Match the complete expression base + i * recordSize, in either order,
// followed by a constant-offset scalar field load. Accept only one stream
// and full-width fields: no implicit truncation or numeric conversion.
func (v *vectorLoop) soaLoad(p []loopInstruction) int {
	if !v.affine || v.shift < 2 || len(p) < 6 || p[4].Opcode != wasm.OpI32Add || p[5].Opcode != v.load {
		return 0
	}
	base, index, stride := v.recordAddress(p)
	size := uint32(1) << v.shift
	field := p[5].Offset
	if field >= stride || field%size != 0 {
		return 0
	}
	firstUse := v.soa == nil
	if firstUse {
		a := &soaStream{base: base.raw, stride: stride, address: v.nextLocal}
		v.soa = a
		if stride == 16 && size == 4 {
			a.partner = v.soaPartner(p)
		}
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
			// Feed the first shuffle directly while retaining the chunks for later columns.
			if i < 2 {
				v.body.OpIndex(wasm.OpLocalTee, v.nextLocal)
			} else {
				v.body.OpIndex(wasm.OpLocalSet, v.nextLocal)
			}
			v.nextLocal++
		}
	} else if stride != v.soa.stride || !bytes.Equal(base.raw, v.soa.base) {
		return 0
	}
	v.soaColumn(field/size, firstUse)
	return 6
}

// Pair the two requested fields even when they lie in different halves
// of a four-word record. With three or four fields prefer adjacent lanes.
// This is only a shuffle cost hint. soaLoad still validates every access.
func (v *vectorLoop) soaPartner(p []loopInstruction) byte {
	var used uint32
	for _, d := range p {
		if d.Opcode == v.load && d.Offset < 16 {
			used |= 1 << (d.Offset / 4)
		}
	}
	switch used {
	case 0b0101, 0b1010:
		return 2
	case 0b1001, 0b0110:
		return 3
	}
	return 1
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

func (v *vectorLoop) soaColumn(field uint32, firstUse bool) {
	a := v.soa
	if slot := a.columns[field]; slot != 0 {
		v.body.OpIndex(wasm.OpLocalGet, slot)
		return
	}
	first := a.address + 1
	f := byte(field)
	switch {
	case a.stride == 16 && v.shift == 2:
		// Each pair produces [a0 b0 a1 b1] and [a2 b2 a3 b3].
		lo, hi, lane := f, f^a.partner, byte(0)
		if lo > hi {
			lo, hi, lane = hi, lo, 1
		}
		for half := uint32(0); half < 2; half++ {
			if slot := a.halves[lo]; slot != 0 {
				v.body.OpIndex(wasm.OpLocalGet, slot+half)
				continue
			}
			if !firstUse || half != 0 {
				v.body.OpIndex(wasm.OpLocalGet, first+2*half)
				v.body.OpIndex(wasm.OpLocalGet, first+2*half+1)
			}
			v.soaShuffle(lo, hi, lo+4, hi+4)
			v.body.OpIndex(wasm.OpLocalTee, v.nextLocal)
			v.nextLocal++
		}
		if a.halves[lo] == 0 {
			a.halves[lo] = v.nextLocal - 2
		}
		v.soaShuffle(lane, lane+2, lane+4, lane+6)
	default:
		if !firstUse {
			v.body.OpIndex(wasm.OpLocalGet, first)
			v.body.OpIndex(wasm.OpLocalGet, first+1)
		}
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

// Fixed addresses bound the number of complete records even when the
// active particle count varies each frame. A destination at or below
// the source is covered because each output is smaller than one record.
// Otherwise the source must end before the first destination byte.
func (v *vectorLoop) soaStatic(g *generator, out *wasm.Body) bool {
	src, ok := constantAddress(v.soa.base)
	minimum := g.compilation.minimumMemoryBytes()
	if !ok || src >= minimum {
		return false
	}
	stride := uint64(v.soa.stride)
	capacity := (minimum - src) / stride
	if v.reduce == 0 {
		dst, ok := constantAddress(v.bases[0].read)
		if !ok || dst >= minimum {
			return false
		}
		if dst > src {
			capacity = min((dst-src)/stride, (minimum-dst)>>v.shift)
		}
	}
	if v.limit.Opcode == wasm.OpI32Const {
		return uint64(uint32(v.limit.I32)) <= capacity
	}
	if capacity < 16 {
		return false
	}
	out.Raw(v.limit.raw)
	out.OpI32(wasm.OpI32Const, int32(capacity))
	out.Op(wasm.OpI32LeU)
	out.Op(wasm.OpI32And)
	return true
}

func (v *vectorLoop) soaLocals(g *generator) {
	g.newLocal(wasm.I32, "")
	for i := v.soa.address + 1; i < v.nextLocal; i++ {
		g.newLocal(wasm.V128, "")
	}
}

// Prove the entire source span before reading even the first batch.
// Including unused bytes in the proof protects against out-of-range final
// records. On failure the original scalar loop preserves partial writes.
// Return true if there is no further destination range check to emit.
func (v *vectorLoop) soaGuards(g *generator, out *wasm.Body) bool {
	a := v.soa
	v.soaLocals(g)
	if v.soaStatic(g, out) {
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
	emitMemoryBytes(out)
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

// Expose record fields held in loop-private locals to the same guarded
// transpose as inline reads. Only expand a straight-line prefix of record
// addresses and full-width loads. Keep the original loop for traps and tails.
func (g *generator) recordTemps(p []loopInstruction, before, after []byte) []loopInstruction {
	const header, trailer = 5, 8
	if len(p) < header+trailer+12 || len(p) > 96 || len(before)+len(after) > 4096 || p[header+4].Opcode != wasm.OpI32Add ||
		(p[header+5].Opcode != wasm.OpLocalSet && p[header+6].Opcode != wasm.OpLocalSet) {
		return nil
	}
	end := len(p) - trailer
	shape, ok := laneShapes[p[end].Opcode]
	if !ok || shape.shift < 2 {
		return nil
	}
	// Require an actual record stride, never a unit-stride destination.
	addr := p[header : header+5]
	v := vectorLoop{counter: p[1], laneShape: shape}
	if _, _, stride := v.recordAddress(addr); stride == 0 {
		return nil
	}

	type binding struct {
		local uint32
		value []loopInstruction
		used  bool
	}
	var temps [5]binding
	count, at := 0, header
	for count < len(temps) && at+3 <= end {
		var value []loopInstruction
		if count > 0 && len(temps[0].value) == 5 && p[at].Opcode == wasm.OpLocalGet && p[at].Index == temps[0].local &&
			p[at+1].Opcode == shape.load && p[at+2].Opcode == wasm.OpLocalSet {
			temps[0].used = true
			value = append(addr[:5:5], p[at+1])
			at += 2
		} else if at+7 <= end && p[at+5].Opcode == shape.load && p[at+6].Opcode == wasm.OpLocalSet {
			for j, d := range addr {
				if !bytes.Equal(d.raw, p[at+j].raw) {
					return nil
				}
			}
			value = p[at : at+6]
			at += 6
		} else if count == 0 && p[at+5].Opcode == wasm.OpLocalSet {
			value = addr
			at += 5
		} else {
			break
		}
		idx := p[at].Index
		if idx < g.parameterValueCount {
			return nil
		}
		// A read before definition (including in the loop header) carries
		// state between iterations. Reassignments are not substitutions.
		for _, d := range p[:at] {
			if d.Index == idx && (d.Opcode == wasm.OpLocalGet || d.Opcode == wasm.OpLocalSet || d.Opcode == wasm.OpLocalTee) {
				return nil
			}
		}
		temps[count] = binding{local: idx, value: value}
		count++
		at++
	}
	if count == 0 {
		return nil
	}
	// A use anywhere outside the loop could observe the last scalar value,
	// including a use before the loop via an enclosing back edge.
	for _, code := range [][]byte{before, after} {
		for i := 0; i < len(code); {
			d, next, ok := wasm.Decode(code, i)
			if !ok {
				return nil
			}
			if d.Opcode == wasm.OpLocalGet {
				for _, t := range temps[:count] {
					if t.local == d.Index {
						return nil
					}
				}
			}
			i = next
		}
	}
	out := make([]loopInstruction, 0, len(p)+32)
	out = append(out, p[:header]...)
body:
	for _, d := range p[at:end] {
		if d.Opcode == wasm.OpLocalSet || d.Opcode == wasm.OpLocalTee {
			return nil
		}
		if d.Opcode == wasm.OpLocalGet {
			for j := range temps[:count] {
				t := &temps[j]
				if d.Index == t.local {
					if len(out)+len(t.value) > 128 {
						return nil
					}
					out = append(out, t.value...)
					t.used = true
					continue body
				}
			}
		}
		out = append(out, d)
	}
	// Even an unused field can trap.
	for _, t := range temps[:count] {
		if !t.used {
			return nil
		}
	}
	return append(out, p[end:]...)
}
