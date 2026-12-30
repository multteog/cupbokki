package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// selectAssignment converts a short diamond into a stack select. Both arms
// must write the same local. Speculation is restricted to cheap nontrapping
// expressions, and a pure condition cannot invalidate their operands.
func (g *generator) selectAssignment(start, branch, alt int) {
	if g.loopDepth == 0 || !g.compilation.options.OptimizeLoops || g.compilation.options.Unoptimized || len(g.found) > 0 {
		return
	}
	code := g.body.Bytes()
	if len(code)-start > 48 || branch == start {
		return
	}
	pure := func(seq []byte) bool {
		count := 0
		for i := 0; i < len(seq); {
			d, next, ok := scanLocal(seq, i)
			if !ok || !isPureInstruction(d.Opcode) || count >= 5 {
				return false
			}
			count++
			i = next
		}
		return count > 0
	}
	if !pure(code[start:branch]) {
		return
	}
	arm := func(seq []byte) ([]byte, []byte) {
		if len(seq) < 3 || seq[len(seq)-2] != byte(wasm.OpLocalSet) || seq[len(seq)-1] >= 128 || !pure(seq[:len(seq)-2]) {
			return nil, nil
		}
		return seq[:len(seq)-2], seq[len(seq)-2:]
	}
	a, set := arm(code[branch+2 : alt])
	b, target := arm(code[alt+1 : len(code)-1])
	if set == nil || target == nil || target[1] != set[1] {
		return
	}
	var tmp [48]byte
	dst := append(tmp[:0], a...)
	dst = append(dst, b...)
	dst = append(dst, code[start:branch]...)
	dst = append(dst, byte(wasm.OpSelect), byte(wasm.OpLocalSet), set[1])
	copy(code[start:], dst)
	g.body.Truncate(start + len(dst))
}

// selectNext handles "index = i32.select(p.left, p.right, test); continue".
// A branch can shorten the dependency chain for the next iteration's
// address. The higher load always runs, even when not selected. If it
// succeeds, the lower load cannot trap: the base and width are identical
// and Wasm memory offsets do not wrap. Only a local test may move ahead
// of the loads. No calls, intervening writes or computed addresses.
func (g *generator) selectNext(start int) {
	opts := g.compilation.options
	if opts.Safe || opts.Shrink || opts.Unoptimized || len(g.found) > 0 {
		return
	}
	code := g.body.Bytes()[start:]
	n := len(code)
	// Keep the rewrite small and require a single-byte destination.
	if n < 15 || n > 28 || code[n-3] != byte(wasm.OpSelect) || code[n-2] != byte(wasm.OpLocalSet) || code[n-1] >= 128 {
		return
	}
	dst := uint32(code[n-1])
	var buf [28]byte
	seq := buf[:copy(buf[:], code[:n-3])]
	field := func(at int) (base, offset uint32, next int, ok bool) {
		if at >= len(seq) {
			return
		}
		a, end, read := scanLocal(seq, at)
		if !read || a.Opcode != wasm.OpLocalGet || end >= len(seq) {
			return
		}
		load, next, read := scanLocal(seq, end)
		return a.Index, load.Offset, next, read && load.Opcode == wasm.OpI32Load
	}
	x, ax, second, ok := field(0)
	if !ok || x == dst {
		return
	}
	y, ay, cond, ok := field(second)
	if !ok || x != y || ax == ay || cond >= len(seq) {
		return
	}
	// Decode up to the select boundary so an immediate cannot look like
	// the trailing select or assignment.
	p, next, ok := scanLocal(seq, cond)
	if !ok || p.Opcode != wasm.OpLocalGet {
		return
	}
	if next < len(seq) {
		q, end, ok := scanLocal(seq, next)
		if !ok || (q.Opcode != wasm.OpLocalGet && q.Opcode != wasm.OpI32Const) || end != len(seq)-1 {
			return
		}
		cmp := wasm.Opcode(seq[end])
		if cmp < wasm.OpI32Eq || cmp > wasm.OpI32GeU {
			return
		}
	}
	high, low := seq[:second], seq[second:cond]
	if ax < ay {
		high, low = low, high
	}
	g.body.Truncate(start)
	// The predicate may read the old value of the destination.
	g.body.Raw(seq[cond:])
	if ax > ay {
		g.body.Op(wasm.OpI32Eqz)
	}
	g.body.Raw(high)
	g.body.OpIndex(wasm.OpLocalSet, dst)
	g.body.OpBlock(wasm.OpIf, wasm.BlockType{})
	g.body.Raw(low)
	g.body.OpIndex(wasm.OpLocalSet, dst)
	g.body.Op(wasm.OpEnd)
}
