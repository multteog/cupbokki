package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Byte addresses are affine over i32 arithmetic. Missing terms have value
// ID -1. Different IDs do not imply disjointness: two unrelated pointers
// may refer to the same storage.
type aliasAddress struct {
	base, index   int
	scale, offset uint32
}

func (a aliasAddress) sameBase(b aliasAddress) bool {
	return a.base == b.base && a.index == b.index && a.scale == b.scale
}

// For two nonempty byte intervals on the i32 ring, neither start may
// belong to the other interval. Unlike an end comparison this also works
// for negative displacements and addresses wrapping at 4 GiB.
func disjointBytes(a, aSize, b, bSize uint32) bool {
	return aSize == 0 || bSize == 0 || (b-a >= aSize && a-b >= bSize)
}

// aliasOf only accepts complete, pure, nontrapping address expressions.
// This also lets callers replay the original tree at a guard. The Wasm
// memory immediate, if any, is applied separately without wrapping.
func aliasOf(b *ssaBlock, addr int) (aliasAddress, bool) {
	a := aliasAddress{base: -1, index: -1}
	if addr < 0 || b.nodes[addr].start < 0 || addr-b.nodes[addr].start > 15 || !a.add(b, addr, 1) {
		return aliasAddress{}, false
	}
	if a.scale == 1 && a.base > a.index {
		a.base, a.index = a.index, a.base
	}
	return a, true
}

func (a *aliasAddress) add(b *ssaBlock, at int, scale uint32) bool {
	if at < 0 {
		return false
	}
	n := &b.nodes[at]
	switch n.Opcode {
	case wasm.OpLocalGet, wasm.OpGlobalGet:
		if scale == 1 && a.base < 0 {
			a.base = n.id
		} else if a.index < 0 {
			a.index, a.scale = n.id, scale
		} else {
			return false
		}
	case wasm.OpI32Const:
		a.offset += uint32(n.I32) * scale
	case wasm.OpI32Add, wasm.OpI32Sub:
		if !a.add(b, int(n.args[0]), scale) {
			return false
		}
		if n.Opcode == wasm.OpI32Sub {
			scale = -scale
		}
		return a.add(b, int(n.args[1]), scale)
	case wasm.OpI32Shl, wasm.OpI32Mul:
		x, y := int(n.args[0]), int(n.args[1])
		if x < 0 || y < 0 {
			return false
		}
		if n.Opcode == wasm.OpI32Mul && b.nodes[x].Opcode == wasm.OpI32Const {
			x, y = y, x
		}
		if b.nodes[y].Opcode != wasm.OpI32Const {
			return false
		}
		k := uint32(b.nodes[y].I32)
		if n.Opcode == wasm.OpI32Shl {
			scale <<= k & 31
		} else {
			scale *= k
		}
		return a.add(b, x, scale)
	default:
		return false
	}
	return true
}

// Widths follow the contiguous scalar load and store opcode ranges.
var aliasWidth = [...]uint32{
	4, 8, 4, 8, 1, 1, 2, 2, 1, 1, 2, 2, 4, 4,
	4, 8, 4, 8, 1, 2, 1, 2, 4,
}

type availableRead struct {
	address aliasAddress
	at      int
	load    wasm.Opcode
	cached  bool
	slot    uint32
}

// Forward a scalar load from an earlier read or a full-width store.
// Calls and other memory effects are SSA block boundaries. Keep a small
// fixed window: code that streams through distinct inputs remains linear.
func (g *generator) optimizeSSAAddresses(b *ssaBlock) {
	if b.loadCount == 0 || b.storeCount+b.loadCount < 2 {
		return
	}
	var entries [8]availableRead
	reads := entries[:0]
	for i := range b.nodes {
		n := &b.nodes[i]
		op := n.Opcode
		if op < wasm.OpI32Load || op > wasm.OpI64Store32 {
			continue
		}
		store := op >= wasm.OpI32Store
		if !store && op > wasm.OpF64Load {
			continue
		}
		addr, ok := aliasOf(b, int(n.args[0]))
		if !ok || b.changed(i, i) {
			if store {
				reads = reads[:0]
			}
			continue
		}
		if store {
			// Project the immediate onto the ring only for disjointness.
			// Projection can introduce a false overlap, never hide one.
			keep := reads[:0]
			for _, r := range reads {
				if addr.sameBase(r.address) && disjointBytes(
					addr.offset+n.Offset, aliasWidth[op-wasm.OpI32Load],
					r.address.offset+b.nodes[r.at].Offset, aliasWidth[r.load-wasm.OpI32Load]) {
					keep = append(keep, r)
				}
			}
			reads = keep
			if op > wasm.OpF64Store {
				continue
			}
			op = wasm.OpI32Load + (op - wasm.OpI32Store)
		} else {
			// Equality also requires identical nonwrapping memargs. A
			// wrapping i32.add and a trapping address offset differ.
			reused := false
			for j := len(reads) - 1; j >= 0; j-- {
				r := &reads[j]
				if r.load == op && addr == r.address && n.Offset == b.nodes[r.at].Offset {
					reused = g.forwardRead(b, r, i)
					break
				}
			}
			if reused {
				continue
			}
		}
		if len(reads) == cap(reads) {
			reads = reads[:copy(reads, reads[1:])]
		}
		reads = append(reads, availableRead{at: i, load: op, address: addr})
	}
}

func (g *generator) forwardRead(b *ssaBlock, r *availableRead, at int) bool {
	first := b.nodes[at].start
	if first <= r.at || b.changed(first, at) {
		return false
	}
	if !r.cached {
		if b.changed(r.at, r.at) {
			return false
		}
		saved := 0
		for i := first; i <= at; i++ {
			saved += len(b.nodes[i].raw)
		}
		producer := &b.nodes[r.at]
		// Reuse a materialized result only when the block's final
		// reaching definition proves the local cannot be overwritten.
		if producer.Opcode >= wasm.OpI32Store {
			value := &b.nodes[producer.args[1]]
			if len(value.raw) < saved && ((value.Opcode >= wasm.OpI32Const && value.Opcode <= wasm.OpF64Const) ||
				(value.Opcode == wasm.OpLocalGet && int(b.locals[value.Index])-1 <= int(producer.args[1]))) {
				return b.replace(first, at, value.raw)
			}
		} else if j := int(producer.consumer); j >= 0 && j < first && !b.changed(j, j) {
			dst := &b.nodes[j]
			if (dst.Opcode == wasm.OpLocalSet || dst.Opcode == wasm.OpLocalTee) && int(b.locals[dst.Index]) == j+1 {
				var get wasm.Body
				get.OpIndex(wasm.OpLocalGet, dst.Index)
				return b.replace(first, at, get.Bytes())
			}
		}
		// Otherwise pay for a new tee, read and declaration only if
		// the load and its address have a larger encoding.
		if saved < 8 || int(g.parameterValueCount)+len(g.wasmLocals) >= 127 {
			return false
		}
		slot := g.newLocal(b.nodes[at].typ, "")
		var capture wasm.Body
		if producer.Opcode >= wasm.OpI32Store {
			capture.OpIndex(wasm.OpLocalTee, slot)
			capture.Raw(producer.raw)
		} else {
			capture.Raw(producer.raw)
			capture.OpIndex(wasm.OpLocalTee, slot)
		}
		if !b.replace(r.at, r.at, capture.Bytes()) {
			return false
		}
		r.slot, r.cached = slot, true
	}
	var get wasm.Body
	get.OpIndex(wasm.OpLocalGet, r.slot)
	return b.replace(first, at, get.Bytes())
}
