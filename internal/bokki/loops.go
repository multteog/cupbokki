package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Analyze the final typed instruction stream so that inlined code and ordinary
// expressions share the same rules. Only retain one innermost loop, with a
// bounded scratch space independent of the nesting depth.
type loopInstruction struct {
	wasm.Decoded
	raw []byte
}

func (g *generator) optimizeLoops(code []byte) []byte {
	const maxInstructions = 512
	var ops []loopInstruction
	var out wasm.Body
	start, depth, copied := 0, 0, 0
	budget := 128
	for at := 0; at < len(code) && budget > 0; {
		d, next, ok := wasm.Decode(code, at)
		if !ok {
			break
		}
		if d.Opcode == wasm.OpLoop {
			start, depth, ops = at, 1, ops[:0]
		} else if depth > 0 {
			switch d.Opcode {
			case wasm.OpIf, wasm.OpBlock:
				depth++
			case wasm.OpEnd:
				depth--
			}
		} else {
			at = next
			continue
		}
		if len(ops) == maxInstructions {
			depth = 0
			at = next
			continue
		}
		ops = append(ops, loopInstruction{d, code[at:next]})
		if depth == 0 {
			out.Raw(code[copied:start])
			budget -= g.moveInvariants(&out, &ops, budget)
			if vectorize(&out, ops) {
				budget--
			}
			// The original loop handles the tail, failed guards and all scalar traps.
			for _, op := range ops {
				out.Raw(op.raw)
			}
			copied = next
		}
		at = next
	}
	if copied == 0 {
		return code
	}
	out.Raw(code[copied:])
	return out.Bytes()
}

type invariant struct {
	first, last int
	result      wasm.ValueType
	variable    bool
}

// Keep comparisons next to branches and simple constant offsets next to
// their consumers. Hoisting these can cost more in extra locals and
// unconditional work than it saves, especially in sparse traversal loops.
func (t invariant) profitable(ops []loopInstruction) bool {
	if !t.variable {
		return false
	}
	op := ops[t.last].Opcode
	if op >= wasm.OpI32Eqz && op <= wasm.OpF64Ge {
		return false
	}
	switch op {
	case wasm.OpI32Add, wasm.OpI32Sub, wasm.OpI64Add, wasm.OpI64Sub:
		if t.last-t.first == 2 {
			for _, leaf := range ops[t.first:t.last] {
				if leaf.Opcode == wasm.OpI32Const || leaf.Opcode == wasm.OpI64Const {
					return false
				}
			}
		}
	}
	return true
}

// A candidate consumes only complete invariant operand trees. A barrier
// discards the operand stack, but previously completed trees remain valid.
// Hoisting can execute on zero trips, so exclude even invariant loads and
// integer divisions. Calls may change any global, including imported ones.
func (g *generator) moveInvariants(out *wasm.Body, instructions *[]loopInstruction, budget int) int {
	ops := *instructions
	written := map[uint32]bool{}
	globalsStable := true
	for _, d := range ops {
		switch d.Opcode {
		case wasm.OpLocalSet, wasm.OpLocalTee:
			written[d.Index] = true
		case wasm.OpGlobalSet, wasm.OpCall, wasm.OpCallIndirect:
			globalsStable = false
		}
	}
	var stack, trees []invariant
	for i, d := range ops {
		sig := d.Instruction
		switch d.Opcode {
		case wasm.OpLocalGet, wasm.OpGlobalGet, wasm.OpI32Const, wasm.OpI64Const, wasm.OpF32Const, wasm.OpF64Const:
			if (d.Opcode == wasm.OpLocalGet && written[d.Index]) || (d.Opcode == wasm.OpGlobalGet && !globalsStable) {
				stack = stack[:0]
				continue
			}
			stack = append(stack, invariant{first: i, last: i, variable: d.Opcode == wasm.OpLocalGet || d.Opcode == wasm.OpGlobalGet})
			continue
		}
		if !isPureInstruction(d.Opcode) || sig == nil || !sig.HasSignature || len(sig.Results) != 1 || len(sig.Parameters) == 0 || len(sig.Parameters) > len(stack) {
			stack = stack[:0]
			continue
		}
		base := len(stack) - len(sig.Parameters)
		t := invariant{first: stack[base].first, last: i, result: sig.Results[0]}
		for _, child := range stack[base:] {
			t.variable = t.variable || child.variable
		}
		stack = append(stack[:base], t)
		if !t.profitable(ops) {
			continue
		}
		for len(trees) > 0 && trees[len(trees)-1].first >= t.first {
			trees = trees[:len(trees)-1]
		}
		trees = append(trees, t)
	}
	if len(trees) > budget {
		trees = trees[:budget]
	}
	dst := ops[:0]
	from := 0
	for _, t := range trees {
		dst = append(dst, ops[from:t.first]...)
		for _, d := range ops[t.first : t.last+1] {
			out.Raw(d.raw)
		}
		index := g.newLocal(t.result, "")
		out.OpIndex(wasm.OpLocalSet, index)
		var read wasm.Body
		read.OpIndex(wasm.OpLocalGet, index)
		dst = append(dst, loopInstruction{wasm.Decoded{Opcode: wasm.OpLocalGet, Index: index}, read.Bytes()})
		from = t.last + 1
	}
	*instructions = append(dst, ops[from:]...)
	return len(trees)
}
