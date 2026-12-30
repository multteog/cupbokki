package bokki

import (
	"encoding/binary"

	"github.com/multteog/cupbokki/internal/wasm"
)

// A pack is rooted in adjacent straight-line stores. Each row in the
// expression tree must admit a lane-wise instruction of the same width.
// Restrict the operation set to full-width, nontrapping arithmetic.
type slpPack struct {
	b *ssaBlock
	laneShape
	lanes      int
	arithmetic int
	vector     wasm.Body
	// Destination, then up to two distinct packed input ranges.
	ranges   [3]slpRange
	count    int
	base     int
	temp     uint32
	cache    bool
	fallback [128]struct{ skip, delta byte }
}

type slpRange struct {
	aliasAddress
	addr      int
	immediate uint32
}

func (g *generator) optimizeSLP(b *ssaBlock) {
	options := g.compilation.options
	if !options.OptimizeLoops || options.Safe || options.Shrink || options.Unoptimized || b.storeCount < 2 {
		return
	}
	for last := range b.nodes {
		end := &b.nodes[last]
		if end.Opcode < wasm.OpI32Store || end.Opcode > wasm.OpF64Store {
			continue
		}
		shape := laneShapes[end.Opcode]
		lanes := 16 >> shape.shift
		if b.storeCount < lanes {
			continue
		}
		var roots [4]int
		cursor := last
		for i := lanes - 1; i >= 0; i-- {
			if cursor < 0 || b.nodes[cursor].Opcode != end.Opcode {
				cursor = -2
				break
			}
			roots[i] = cursor
			cursor = b.nodes[cursor].start - 1
		}
		first := cursor + 1
		if first < 0 || last-first >= 128 || b.changed(first, last) {
			continue
		}
		p := slpPack{b: b, laneShape: shape, lanes: lanes, base: first, temp: g.parameterValueCount + uint32(len(g.wasmLocals))}
		if !p.address(roots) {
			continue
		}
		for i := range lanes {
			roots[i] = int(b.nodes[roots[i]].args[1])
		}
		if !p.expression(roots) {
			continue
		}
		p.vector.OpMemory(wasm.OpV128Store, 0, p.ranges[0].immediate)
		p.commit(g, first, last, g.compilation.minimumMemoryBytes())
	}
}

func (p *slpPack) replay(out *wasm.Body, first, last int) {
	for i := first; i <= last; i++ {
		out.Raw(p.b.nodes[i].raw)
	}
}

// Wasm adds a memory immediate without wrapping, unlike i32.add. Require
// both parts of the address to advance monotonically from lane zero. Once
// its 16-byte range fits, the lane addresses cannot have wrapped.
func (p *slpPack) address(ids [4]int) bool {
	var r slpRange
	for lane, index := range ids[:p.lanes] {
		node := &p.b.nodes[index]
		addr := int(node.args[0])
		a, ok := aliasOf(p.b, addr)
		if !ok {
			return false
		}
		if lane == 0 {
			r = slpRange{a, addr, node.Offset}
			continue
		}
		step := uint32(lane) << p.shift
		if !r.sameBase(a) || node.Offset < r.immediate || node.Offset-r.immediate > step ||
			a.offset-r.offset != step-(node.Offset-r.immediate) {
			return false
		}
	}
	// A repeated in-place input is safe: lane i never reads lane i-1.
	if p.count == 0 {
		p.cache = p.lanes == 4 && (r.base >= 0 || r.index >= 0) && r.addr-p.b.nodes[r.addr].start >= 2 && p.temp < 127
	}
	if p.cache && (p.count == 0 || (p.ranges[0].aliasAddress == r.aliasAddress && p.ranges[0].immediate == r.immediate)) {
		if p.count == 0 {
			p.ranges[0] = r
			p.count++
		}
		p.vector.OpIndex(wasm.OpLocalGet, p.temp)
		// Reconstruct the same wrapping i32 addresses in the scalar
		// fallback; never fold the displacement into a trapping memarg.
		for i, k := range ids[:p.lanes] {
			n := &p.b.nodes[k]
			start := p.b.nodes[n.args[0]].start
			edit := &p.fallback[start-p.base]
			edit.skip = byte(int(n.args[0]) - start + 1)
			edit.delta = byte((uint32(i) << p.shift) - (n.Offset - r.immediate))
		}
		return true
	}
	for _, prev := range p.ranges[:p.count] {
		if prev.aliasAddress == r.aliasAddress && prev.immediate == r.immediate {
			p.replay(&p.vector, p.b.nodes[r.addr].start, r.addr)
			return true
		}
	}
	if p.count == len(p.ranges) {
		return false
	}
	if p.count > 0 {
		d := p.ranges[0]
		if d.sameBase(r.aliasAddress) && !disjointBytes(d.offset+d.immediate, 16, r.offset+r.immediate, 16) {
			return false
		}
	}
	p.ranges[p.count] = r
	p.count++
	p.replay(&p.vector, p.b.nodes[r.addr].start, r.addr)
	return true
}

func (p *slpPack) expression(ids [4]int) bool {
	b := p.b
	first := &b.nodes[ids[0]]
	same := true
	for _, index := range ids[1:p.lanes] {
		n := &b.nodes[index]
		if n.Opcode != first.Opcode {
			return false
		}
		same = same && n.id == first.id
	}
	switch first.Opcode {
	case p.load:
		if !p.address(ids) {
			return false
		}
		p.vector.OpMemory(wasm.OpV128Load, 0, first.Offset)
	case wasm.OpLocalGet, wasm.OpGlobalGet, p.constant:
		if same {
			p.vector.Raw(first.raw)
			p.vector.Op(p.splat)
		} else if first.Opcode == p.constant {
			var data [16]byte
			for i, index := range ids[:p.lanes] {
				n := &b.nodes[index]
				switch n.Opcode {
				case wasm.OpI32Const:
					binary.LittleEndian.PutUint32(data[4*i:], uint32(n.I32))
				case wasm.OpF32Const:
					// The encoded float already has the required little-endian bits.
					copy(data[4*i:], n.raw[1:])
				case wasm.OpI64Const:
					// Only a nonuniform i64 pack needs the decoded value.
					d, _, _ := wasm.Decode(n.raw, 0)
					binary.LittleEndian.PutUint64(data[8*i:], uint64(d.I64))
				case wasm.OpF64Const:
					copy(data[8*i:], n.raw[1:])
				}
			}
			p.vector.OpBytes16(wasm.OpV128Const, data)
		} else {
			return false
		}
	default:
		op, ok := p.operators[first.Opcode]
		if !ok {
			return false
		}
		for child := range first.arity {
			var args [4]int
			for i, index := range ids[:p.lanes] {
				args[i] = int(b.nodes[index].args[child])
			}
			if !p.expression(args) {
				return false
			}
		}
		p.vector.Op(op)
		p.arithmetic++
	}
	return true
}

func (p *slpPack) effective(out *wasm.Body, r slpRange) {
	p.replay(out, p.b.nodes[r.addr].start, r.addr)
	if r.immediate != 0 {
		out.OpI32(wasm.OpI32Const, int32(r.immediate))
		out.Op(wasm.OpI32Add)
	}
}

func (p *slpPack) commit(g *generator, first, last int, minimum uint64) {
	var out wasm.Body
	checked := false
	combine := func() {
		if checked {
			out.Op(wasm.OpI32And)
		}
		checked = true
	}
	dst := p.ranges[0]
	for i, r := range p.ranges[:p.count] {
		if r.base >= 0 || r.index >= 0 || uint64(r.offset)+uint64(r.immediate)+16 > minimum {
			p.replay(&out, p.b.nodes[r.addr].start, r.addr)
			if i == 0 && p.cache {
				out.OpIndex(wasm.OpLocalTee, p.temp)
			}
			span := uint64(r.immediate) + 16
			if span <= minimum {
				// The last valid start fits in u32, even at 65536 pages.
				out.OpIndex(wasm.OpMemorySize, 0)
				out.OpI32(wasm.OpI32Const, 16)
				out.Op(wasm.OpI32Shl)
				out.OpI32(wasm.OpI32Const, int32(span))
				out.Op(wasm.OpI32Sub)
				out.Op(wasm.OpI32LeU)
			} else {
				out.Op(wasm.OpI64ExtendI32U)
				out.OpI64(wasm.OpI64Const, int64(span))
				out.Op(wasm.OpI64Add)
				emitMemoryBytes(&out)
				out.Op(wasm.OpI64LeU)
			}
			combine()
		}
		if i != 0 && !dst.sameBase(r.aliasAddress) {
			// A store 1..15 bytes ahead of a source could feed a later
			// lane. Keep those cases on the original scalar path.
			p.effective(&out, dst)
			p.effective(&out, r)
			out.Op(wasm.OpI32Sub)
			out.OpI32(wasm.OpI32Const, 1)
			out.Op(wasm.OpI32Sub)
			out.OpI32(wasm.OpI32Const, 15)
			out.Op(wasm.OpI32GeU)
			combine()
		}
	}
	size := 0
	for i := first; i <= last; i++ {
		size += len(p.b.nodes[i].raw)
	}
	if !checked {
		if p.vector.Length() < size {
			p.b.replace(first, last, p.vector.Bytes())
		}
		return
	}
	// The scalar fallback preserves all writes preceding a trap. Pay
	// for guards only on arithmetic-rich packs, with a per-function cap.
	if p.lanes < 4 || p.arithmetic == 0 {
		return
	}
	out.OpBlock(wasm.OpIf, wasm.BlockType{})
	out.Raw(p.vector.Bytes())
	out.Op(wasm.OpElse)
	for i := first; i <= last; {
		patch := p.fallback[i-first]
		if patch.skip == 0 {
			out.Raw(p.b.nodes[i].raw)
			i++
			continue
		}
		out.OpIndex(wasm.OpLocalGet, p.temp)
		if patch.delta != 0 {
			out.OpI32(wasm.OpI32Const, int32(patch.delta))
			out.Op(wasm.OpI32Add)
		}
		i += int(patch.skip)
	}
	out.Op(wasm.OpEnd)
	growth := out.Length() - size
	if p.cache {
		growth += 3
	}
	if growth <= min(size, 80-p.b.slpGrowth) && p.b.replace(first, last, out.Bytes()) {
		if p.cache {
			g.newLocal(wasm.I32, "")
		}
		p.b.slpGrowth += max(growth, 0)
	}
}
