package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Keep the host's layout. Descriptor fields may be cached only on a
// guarded path whose writes cannot change any of those fields.
type recordPlan struct {
	vectorLoop
	descriptor loopInstruction
	extent     int64
	fields     map[recordField]loopInstruction
	setup      wasm.Body
	locals     []wasm.ValueType
}

type recordField struct {
	offset uint32
	op     wasm.Opcode
}

func (r *recordPlan) reserve(t wasm.ValueType) uint32 {
	id := r.nextLocal
	r.nextLocal++
	r.locals = append(r.locals, t)
	return id
}

func (r *recordPlan) cache(p []loopInstruction) []loopInstruction {
	if r.fields == nil {
		r.fields = make(map[recordField]loopInstruction)
	}
	result := make([]loopInstruction, 0, len(p))
	for len(p) > 0 {
		d := p[0]
		if len(p) > 1 && d.Opcode == wasm.OpLocalGet && d.Index == r.descriptor.Index && (p[1].Opcode == wasm.OpI32Load || p[1].Opcode == wasm.OpF32Load) {
			load := p[1]
			if load.Offset > 4096 {
				return nil
			}
			key := recordField{load.Offset, load.Opcode}
			get, seen := r.fields[key]
			if !seen {
				if len(r.fields) >= 10 {
					return nil
				}
				typ := wasm.I32
				if load.Opcode == wasm.OpF32Load {
					typ = wasm.F32
				}
				id := r.reserve(typ)
				r.setup.Raw(d.raw)
				r.setup.Raw(load.raw)
				r.setup.OpIndex(wasm.OpLocalSet, id)
				var op wasm.Body
				op.OpIndex(wasm.OpLocalGet, id)
				get = loopInstruction{Opcode: wasm.OpLocalGet, Index: id, raw: op.Bytes()}
				r.fields[key] = get
				r.extent = max(r.extent, int64(load.Offset)+4)
			}
			result = append(result, get)
			p = p[2:]
		} else {
			result = append(result, d)
			p = p[1:]
		}
	}
	return result
}

func (g *generator) vectorRecords(target *loopOutput, p []loopInstruction, before, after []byte) bool {
	if len(p) < 28 || len(p) > 128 || g.patternGrowth >= patternBudget || p[1].Opcode != wasm.OpLocalGet || p[2].Opcode != wasm.OpLocalGet || p[2].Index == p[1].Index {
		return false
	}
	header := 5
	indirect := p[3].Opcode == wasm.OpI32Load
	if indirect {
		header++
	}
	if p[header-2].Opcode != wasm.OpI32LtU || p[header-1].Opcode != wasm.OpIf || p[len(p)-8].Opcode != wasm.OpF32Store {
		return false
	}
	if !unitBackEdge(p) {
		return false
	}
	var r recordPlan
	r.nextLocal = g.parameterValueCount + uint32(len(g.wasmLocals))
	r.counter, r.limit = p[1], p[2]
	r.laneShape = laneShapes[wasm.OpF32Store]
	body := p[header : len(p)-7]
	// A local bound may accompany an indirect array base. The base
	// and the bound need not be loaded from the same descriptor.

	if indirect {
		r.descriptor = p[2]
		bound := r.cache(p[2:4])
		if len(bound) != 1 {
			return false
		}
		r.limit = bound[0]
	} else if body[0].Opcode == wasm.OpLocalGet && body[1].Opcode == wasm.OpI32Load {
		r.descriptor = body[0]
		indirect = true
	}
	if indirect {
		if r.descriptor.Index == r.counter.Index {
			return false
		}
		for _, d := range body {
			if (d.Opcode == wasm.OpLocalSet || d.Opcode == wasm.OpLocalTee) && d.Index == r.descriptor.Index {
				return false
			}
		}
		body = r.cache(body)
	}
	if len(body) < 8 || body[4].Opcode != wasm.OpI32Add {
		return false
	}
	var writes []int
	base, _, stride := r.recordAddress(body)
	packed := stride == 16
	if packed {
		normalized := r.recordFields(g, body, base, before, after)
		if len(normalized) == 0 || !r.packUpdates(normalized, base) {
			return false
		}
		writes = []int{0}
	} else if indirect {
		writes = r.columnUpdates(g, body)
		if len(writes) == 0 {
			return false
		}
	} else {
		return false
	}
	var out wasm.Body
	var last, memory, length uint32
	if indirect {
		// Even speculative field loads must be valid for a zero-trip loop.
		last, memory, length = r.reserve(wasm.I64), r.reserve(wasm.I64), r.reserve(wasm.I64)
		out.Raw(r.descriptor.raw)
		out.Op(wasm.OpI64ExtendI32U)
		out.OpI64(wasm.OpI64Const, r.extent-1)
		out.Op(wasm.OpI64Add)
		out.OpIndex(wasm.OpLocalTee, last)
		emitMemoryBytes(&out)
		out.OpIndex(wasm.OpLocalTee, memory)
		out.Op(wasm.OpI64LtU)
		out.OpBlock(wasm.OpIf, wasm.BlockType{})
		out.Raw(r.setup.Bytes())
	}
	r.minimumTrips(&out, 8, target.entry && r.counter.Index >= g.parameterValueCount)
	if packed {
		r.shift = 4 // 16 bytes per record
	}
	if indirect {
		out.OpIndex(wasm.OpLocalGet, memory)
	} else {
		emitMemoryBytes(&out)
	}
	emitByteCount(&out, r.limit, r.shift)
	if indirect {
		out.OpIndex(wasm.OpLocalTee, length)
	}
	var bound uint32
	if len(r.bases) > 1 {
		bound = r.reserve(wasm.I64)
	}
	r.streamGuards(&out, bound, writes, true)
	out.Op(wasm.OpI32And)
	if indirect {
		r.excludeDescriptor(&out, writes, last, length)
	}
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	if packed {
		r.shift = 3 // two records per batch
	}
	r.emitBatches(&out, 0)
	out.Op(wasm.OpEnd)
	if indirect {
		out.Op(wasm.OpEnd)
	}
	if g.patternGrowth+out.Length() > patternBudget {
		return false
	}
	for _, t := range r.locals {
		g.newLocal(t, "")
	}
	g.patternGrowth += out.Length()
	target.body.Raw(out.Bytes())
	if g.compilation.options.ReportLoop != nil && packed {
		g.loopSoA = true
	}
	return true
}

// A write range [base, base+length) intersects the descriptor iff
// 0 <= last-base < length+extent-1. A negative difference wraps above
// every possible span in i64. This also handles the 4 GiB boundary.
func (r *recordPlan) excludeDescriptor(out *wasm.Body, writes []int, last, length uint32) {
	// The stream length is dead after the bounds test. Reuse its slot
	// for the common span when checking multiple destination columns.
	for i, w := range writes {
		out.OpIndex(wasm.OpLocalGet, last)
		out.Raw(r.bases[w].read)
		out.Op(wasm.OpI64ExtendI32U)
		out.Op(wasm.OpI64Sub)
		out.OpIndex(wasm.OpLocalGet, length)
		if i == 0 {
			out.OpI64(wasm.OpI64Const, r.extent-1)
			out.Op(wasm.OpI64Add)
			if len(writes) > 1 {
				out.OpIndex(wasm.OpLocalTee, length)
			}
		}
		out.Op(wasm.OpI64GeU)
		out.Op(wasm.OpI32And)
	}
}

// Column pointers are independent only after checking the actual ranges.
// Compound assignments may reuse a compiler scratch address between stores.
func (r *recordPlan) columnUpdates(g *generator, p []loopInstruction) []int {
	var writes []int
	for i, d := range p {
		if d.Opcode == wasm.OpLocalTee {
			if i+1 >= len(p) || p[i+1].Opcode != wasm.OpLocalGet || p[i+1].Index != d.Index {
				return nil
			}
			for k, x := range p {
				if x.Opcode == wasm.OpLocalGet && x.Index == d.Index && (k == 0 || p[k-1].Opcode != wasm.OpLocalTee || p[k-1].Index != d.Index) {
					return nil
				}
			}
		}
	}
	for len(p) > 0 {
		end := 0
		for end < len(p) && p[end].Opcode != wasm.OpF32Store {
			end++
		}
		if end < 6 || end == len(p) || p[end].Offset != 0 || len(writes) >= 4 {
			return nil
		}
		group := p[:end]
		if !r.expression(g, group, group) || len(r.bases) > 6 {
			return nil
		}
		base := p[0]
		if base.Opcode == wasm.OpLocalGet && base.Index == r.counter.Index {
			base = p[3]
		}
		found := -1
		for j, b := range r.bases {
			if bytes.Equal(b.read, base.raw) {
				found = j
			}
		}
		if found < 0 {
			return nil
		}
		for _, w := range writes {
			if w == found {
				return nil
			}
		}
		writes = append(writes, found)
		p = p[end+1:]
	}
	return writes
}

// Each pair of four-word records becomes two vectors of adjacent fields.
// Expressions for adjacent fields can share a vector instruction. A single
// field update must preserve its neighbor bit for bit, including signed zero.
type fieldUpdate struct {
	field byte
	expr  []loopInstruction
}

// Normalize a named pointer and repeated a[i].field accesses to the
// same symbolic address. Never substitute a pointer that escapes the loop.
const recordPointer = ^uint32(0)

func (r *recordPlan) recordFields(g *generator, body []loopInstruction, base loopInstruction, before, after []byte) []loopInstruction {
	var result []loopInstruction
	var tmp uint32
	bound := false
	for len(body) > 0 {
		if len(body) >= 5 && body[4].Opcode == wasm.OpI32Add {
			b, _, stride := r.recordAddress(body)
			if stride == 16 && bytes.Equal(b.raw, base.raw) {
				body = body[5:]
				if len(body) > 0 && (body[0].Opcode == wasm.OpLocalTee || body[0].Opcode == wasm.OpLocalSet) {
					d := body[0]
					if d.Index < g.parameterValueCount || d.Index >= g.parameterValueCount+uint32(len(g.wasmLocals)) {
						return nil
					}
					if (bound && tmp != d.Index) || d.Index == r.counter.Index || d.Index == r.limit.Index ||
						(base.Opcode == wasm.OpLocalGet && d.Index == base.Index) {
						return nil
					}
					tmp, bound = d.Index, true
					body = body[1:]
					if d.Opcode == wasm.OpLocalSet {
						continue
					}
				}
				result = append(result, loopInstruction{Opcode: wasm.OpLocalGet, Index: recordPointer})
				continue
			}
		}
		d := body[0]
		if d.Opcode == wasm.OpLocalGet && bound && d.Index == tmp {
			d.Index = recordPointer
			d.raw = nil
		}
		result = append(result, d)
		body = body[1:]
	}
	if bound {
		for _, d := range result {
			if d.Opcode == wasm.OpLocalGet && d.Index == tmp {
				return nil
			}
		}
		if !privateTemps(before, after, map[uint32]uint32{tmp: 0}) {
			return nil
		}
	}
	return result
}

func (r *recordPlan) packUpdates(p []loopInstruction, base loopInstruction) bool {
	const ptr = recordPointer
	var updates []fieldUpdate
	for len(p) > 0 {
		if len(p) < 5 || p[0].Index != ptr || len(updates) >= 8 || p[0].Opcode != wasm.OpLocalGet {
			return false
		}
		i := 1
		for i < len(p) && p[i].Opcode != wasm.OpF32Store {
			i++
		}
		if i == len(p) || p[i].Offset >= 16 || p[i].Offset%4 != 0 {
			return false
		}
		updates = append(updates, fieldUpdate{byte(p[i].Offset / 4), p[1:i]})
		p = p[i+1:]
	}
	if len(updates) < 2 {
		return false
	}
	addr := r.reserve(wasm.I32)
	lo, hi := r.reserve(wasm.V128), r.reserve(wasm.V128)
	fields := r.reserve(wasm.V128)
	r.reserve(wasm.V128)
	r.registerBase(base.raw, nil)
	b := &r.body
	b.Raw(base.raw)
	b.Raw(r.counter.raw)
	b.OpI32(wasm.OpI32Const, 4)
	b.Op(wasm.OpI32Shl)
	b.Op(wasm.OpI32Add)
	b.OpIndex(wasm.OpLocalTee, addr)
	b.OpMemory(wasm.OpV128Load, 0, 0)
	b.OpIndex(wasm.OpLocalSet, lo)
	b.OpIndex(wasm.OpLocalGet, addr)
	b.OpMemory(wasm.OpV128Load, 0, 16)
	b.OpIndex(wasm.OpLocalSet, hi)
	for j := byte(0); j < 4; j += 2 {
		b.OpIndex(wasm.OpLocalGet, lo)
		b.OpIndex(wasm.OpLocalGet, hi)
		r.soaShuffle(j, j+1, j+4, j+5)
		b.OpIndex(wasm.OpLocalSet, fields+uint32(j/2))
	}
	paired := false
	for len(updates) > 0 {
		u := updates[0]
		updates = updates[1:]
		both := len(updates) > 0 && u.pairs(updates[0])
		dst := fields + uint32(u.field/2)
		if both {
			paired = true
			updates = updates[1:]
		} else {
			b.OpIndex(wasm.OpLocalGet, dst)
		}
		for i := 0; i < len(u.expr); i++ {
			d := u.expr[i]
			switch {
			case d.Opcode == wasm.OpLocalGet && d.Index == ptr:
				i++
				if i >= len(u.expr) {
					return false
				}
				x := u.expr[i]
				if x.Opcode != wasm.OpF32Load || x.Offset >= 16 || x.Offset%4 != 0 || x.Offset/4%2 != uint32(u.field%2) {
					return false
				}
				b.OpIndex(wasm.OpLocalGet, fields+x.Offset/8)
			case r.fixed(d) || d.Opcode == wasm.OpF32Const:
				b.Raw(d.raw)
				b.Op(wasm.OpF32x4Splat)
			default:
				op, ok := r.operators[d.Opcode]
				if !ok {
					return false
				}
				b.Op(op)
			}
		}
		if !both {
			if u.field%2 == 0 {
				r.soaShuffle(4, 1, 6, 3)
			} else {
				r.soaShuffle(0, 5, 2, 7)
			}
		}
		b.OpIndex(wasm.OpLocalSet, dst)
	}
	if !paired {
		return false
	}
	for j := byte(0); j < 4; j += 2 {
		b.OpIndex(wasm.OpLocalGet, addr)
		b.OpIndex(wasm.OpLocalGet, fields)
		b.OpIndex(wasm.OpLocalGet, fields+1)
		r.soaShuffle(j, j+1, j+4, j+5)
		b.OpMemory(wasm.OpV128Store, 0, uint32(j)*8)
	}
	return true
}

func (u fieldUpdate) pairs(v fieldUpdate) bool {
	if u.field%2 != 0 || v.field != u.field+1 || len(u.expr) != len(v.expr) {
		return false
	}
	for i, x := range u.expr {
		y := v.expr[i]
		if x.Opcode == wasm.OpF32Load {
			if y.Opcode != x.Opcode || y.Offset != x.Offset+4 || x.Offset%8 != 0 {
				return false
			}
		} else if !bytes.Equal(x.raw, y.raw) {
			return false
		}
	}
	return true
}
