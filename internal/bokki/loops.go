package bokki

import (
	"bytes"
	"sync"

	"github.com/multteog/cupbokki/internal/wasm"
)

// LoopDecision identifies the loop by its byte offset before optimization.
type LoopDecision struct {
	SoA          bool   `json:"soa,omitempty"`
	Distributed  bool   `json:"distributed,omitempty"`
	Interchanged bool   `json:"interchanged,omitempty"`
	Function     string `json:"function"`
	Offset       int    `json:"offset"`
	Hoisted      int    `json:"hoisted"`
	Vectorized   bool   `json:"vectorized"`
	Reason       string `json:"reason,omitempty"`
}

func (g *generator) recordLoop(start, moved int, reason string) {
	if g.compilation.options.ReportLoop != nil {
		g.decisions = append(g.decisions, LoopDecision{Offset: start, Hoisted: moved, Vectorized: reason == "", Reason: reason, SoA: g.loopSoA, Distributed: g.loopDistributed, Interchanged: g.interchangedLoops[start]})
		g.loopSoA, g.loopDistributed = false, false
	}
}

// Analyze the final typed instruction stream so that inlined code and ordinary
// expressions share the same rules. Only retain one innermost loop, with a
// bounded scratch space independent of the nesting depth.
type loopInstruction struct {
	wasm.Decoded
	raw []byte
}

// One bounded buffer per active analysis. Clear the populated prefix
// before pooling so no input bytecode or decoded operands are retained.
const maxLoopInstructions = 512

var loopScratch = sync.Pool{New: func() any { return new([maxLoopInstructions]loopInstruction) }}

func (g *generator) optimizeLoops(code []byte) []byte {
	buf := loopScratch.Get().(*[maxLoopInstructions]loopInstruction)
	ops := buf[:0]
	high := 0
	defer func() { clear(buf[:high]); loopScratch.Put(buf) }()
	var out wasm.Body
	start, depth, copied := 0, 0, 0
	budget := 128
	distributionBudget := 288
	for at := 0; at < len(code); {
		d, next, ok := wasm.Decode(code, at)
		if !ok {
			break
		}
		if d.Opcode == wasm.OpLoop {
			if depth > 0 {
				g.recordLoop(start, 0, "nested-loop")
			}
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
		if len(ops) == maxLoopInstructions {
			g.recordLoop(start, 0, "instruction-limit")
			depth = 0
			at = next
			continue
		}
		ops = append(ops, loopInstruction{d, code[at:next]})
		high = max(high, len(ops))
		if depth == 0 {
			if copied == 0 {
				out.Grow(len(code))
			}
			out.Raw(code[copied:start])
			opts := g.compilation.options
			switch {
			case opts.Unoptimized || !opts.OptimizeLoops:
				g.recordLoop(start, 0, "level-disabled")
			case budget <= 0:
				g.recordLoop(start, 0, "budget")
			default:
				moved := g.moveInvariants(&out, &ops, budget)
				budget -= moved
				var reason string
				if opts.Safe {
					reason = g.vectorizeChecked(&out, ops)
				} else {
					reason = g.vectorize(&out, ops)
					if reason == "expression" && !opts.Shrink && distributionBudget > 0 {
						if cost := g.distribute(&out, ops, distributionBudget); cost > 0 {
							distributionBudget -= cost
							reason = ""
						}
					}
				}
				if reason == "" || reason == "memory.fill" {
					budget--
				}
				if opts.ReportLoop != nil && !opts.Safe {
					reason = loopReason(ops, reason)
				}
				g.recordLoop(start, moved, reason)
			}
			// The original loop handles the tail, failed guards and all scalar traps.
			if opts.OptimizeLoops && !opts.Unoptimized && !opts.Safe && !opts.Shrink && budget > 0 && g.emitInduction(&out, ops) {
				budget--
			} else {
				for _, op := range ops {
					out.Raw(op.raw)
				}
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
	var operands, candidates [8]invariant
	stack, trees := operands[:0], candidates[:0]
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
	// Match complete encodings, before rewriting ops in place. Only
	// invariant trees qualify, so no input changes between occurrences.
	type cachedInvariant struct {
		key, read []byte
		index     uint32
	}
	var recent [8]cachedInvariant
	used := 0
	dst := ops[:0]
	from := 0
	for _, t := range trees {
		dst = append(dst, ops[from:t.first]...)
		tree := ops[t.first : t.last+1]
		size := 0
		for _, d := range tree {
			size += len(d.raw)
		}
		// optimizeLoops slices all instructions from one contiguous body.
		key := tree[0].raw[:size]
		var get []byte
		var index uint32
		for _, prev := range recent[:min(used, len(recent))] {
			if bytes.Equal(prev.key, key) {
				get = prev.read
				index = prev.index
				break
			}
		}
		if get == nil {
			out.Raw(key)
			index = g.newLocal(t.result, "")
			out.OpIndex(wasm.OpLocalSet, index)
			var read wasm.Body
			read.OpIndex(wasm.OpLocalGet, index)
			get = read.Bytes()
			recent[used%len(recent)] = cachedInvariant{key, get, index}
			used++
		}
		dst = append(dst, loopInstruction{wasm.Decoded{Opcode: wasm.OpLocalGet, Index: index}, get})
		from = t.last + 1
	}
	*instructions = append(dst, ops[from:]...)
	return len(trees)
}

// Describe structural blockers before reporting a failed pattern match.
// A loop with hand-written vector instructions already does SIMD work.
func loopReason(ops []loopInstruction, fallback string) string {
	switch fallback {
	case "", "memory.fill", "cost":
		return fallback
	}
	stores, branches := 0, 0
	call := false
	for _, d := range ops {
		switch {
		case d.Opcode>>16 == 0xfd:
			return "explicit-simd"
		case d.Opcode == wasm.OpCall || d.Opcode == wasm.OpCallIndirect:
			call = true
		case d.Opcode >= wasm.OpI32Store && d.Opcode <= wasm.OpI64Store32:
			stores++
		case d.Opcode == wasm.OpIf || d.Opcode == wasm.OpBrIf || d.Opcode == wasm.OpBr || d.Opcode == wasm.OpReturn:
			branches++
		}
	}
	switch {
	case call:
		return "call"
	case branches > 2:
		return "control-flow"
	case stores > 1:
		return "multiple-stores"
	}
	return fallback
}
