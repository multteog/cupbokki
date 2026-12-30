package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Remove dead local writes and reuse values already materialized in locals.
// A final definition is live-out unless proven otherwise by a later pass.
// Existing SSA rewrites may have introduced local references in replacement
// code, so only eliminate writes in an unmodified block.
func (b *ssaBlock) simplify() {
	allowDead := !b.dirty
	var available [ssaLimit]uint16
	for i := range b.nodes {
		n := &b.nodes[i]
		switch n.Opcode {
		case wasm.OpLocalSet, wasm.OpLocalTee:
			if allowDead && n.version >= 0 {
				d := &b.nodes[n.version]
				if d.first < 0 && d.Opcode == wasm.OpLocalSet && b.nodes[d.args[0]].pure {
					b.replace(d.start, n.version, nil)
				}
			}
			// Only cache the final assignment to each slot, so its lifetime
			// extends through the remaining instructions in this block.
			if int(b.locals[n.Index]) == i+1 && !b.changed(i, i) {
				available[n.id] = uint16(i + 1)
			}
		default:
			if !n.pure || n.start == i || b.changed(n.start, i) {
				continue
			}
			if slot := int(available[n.id]) - 1; slot >= 0 {
				var get wasm.Body
				get.OpIndex(wasm.OpLocalGet, b.nodes[slot].Index)
				b.replace(n.start, i, get.Bytes())
				continue
			}
			if n.args[1] < 0 || b.nodes[n.args[0]].id != b.nodes[n.args[1]].id {
				continue
			}
			switch n.Opcode {
			case wasm.OpI32Sub, wasm.OpI32Xor, wasm.OpI32Ne, wasm.OpI64Ne:
				b.replace(n.start, i, []byte{byte(wasm.OpI32Const), 0})
			case wasm.OpI64Sub, wasm.OpI64Xor:
				b.replace(n.start, i, []byte{byte(wasm.OpI64Const), 0})
			case wasm.OpI32Eq, wasm.OpI64Eq:
				b.replace(n.start, i, []byte{byte(wasm.OpI32Const), 1})
			case wasm.OpI32And, wasm.OpI32Or, wasm.OpI64And, wasm.OpI64Or:
				b.replace(b.nodes[n.args[1]].start, i, nil)
			}
		}
	}
}
