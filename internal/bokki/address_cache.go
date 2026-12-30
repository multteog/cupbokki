package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Cache pure byte offsets, not their loads. An index read from a table can
// feed several interleaved streams, even across stores to unknown pointers.
// Value numbering distinguishes assignments to the index. Never substitute
// a whole tree containing a load, tee or other observable operation.
func (g *generator) shareAddressParts(b *ssaBlock) {
	var head, next [ssaLimit]uint16
	for i := len(b.nodes) - 1; i >= 0; i-- {
		n := &b.nodes[i]
		if !n.pure || (n.Opcode != wasm.OpI32Shl && n.Opcode != wasm.OpI32Mul && n.Opcode != wasm.OpI32Add) || i-n.start > 10 {
			continue
		}
		j := n.consumer
		for j >= 0 && int(j)-i <= 12 && (b.nodes[j].Opcode == wasm.OpI32Add || b.nodes[j].Opcode == wasm.OpI32Shl || b.nodes[j].Opcode == wasm.OpI32Mul) {
			j = b.nodes[j].consumer
		}
		if j < 0 || b.nodes[j].Opcode < wasm.OpI32Load || b.nodes[j].Opcode > wasm.OpI64Store32 || b.nodes[j].args[0] < int16(i) {
			continue
		}
		next[i] = head[n.id]
		head[n.id] = uint16(i + 1)
	}
	// Prefer complete addresses to nested terms. Pay for a tee, a possible
	// new declaration group and every get before introducing a scratch slot.
	for i := len(b.nodes) - 1; i >= 0; i-- {
		n := &b.nodes[i]
		if int(head[n.id]) != i+1 || next[i] == 0 || b.changed(n.start, i) {
			continue
		}
		if int(g.parameterValueCount)+len(g.wasmLocals) >= 127 {
			return
		}
		gain := -4
		for j := int(next[i]) - 1; j >= 0; j = int(next[j]) - 1 {
			m := &b.nodes[j]
			if !b.changed(m.start, j) {
				gain -= 2
				for k := m.start; k <= j; k++ {
					gain += len(b.nodes[k].raw)
				}
			}
		}
		if gain <= 0 {
			continue
		}
		slot := g.newLocal(wasm.I32, "")
		var tee, get wasm.Body
		tee.Raw(n.raw)
		tee.OpIndex(wasm.OpLocalTee, slot)
		get.OpIndex(wasm.OpLocalGet, slot)
		b.replace(i, i, tee.Bytes())
		for j := int(next[i]) - 1; j >= 0; j = int(next[j]) - 1 {
			b.replace(b.nodes[j].start, j, get.Bytes())
		}
	}
}
