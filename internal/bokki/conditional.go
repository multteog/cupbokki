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
