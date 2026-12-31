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

// Only a loop at function entry can assume zero-valued nonparameter
// locals. A complete rewrite needs neither fallback nor scalar remainder.
type loopOutput struct {
	tail                     batchExit
	body                     *wasm.Body
	entry, complete, pattern bool
}

// Analyze the final typed instruction stream so that inlined code and ordinary
// expressions share the same rules. Only retain one innermost loop, with a
// bounded scratch space independent of the nesting depth.
type loopInstruction struct {
	// Only keep the fields used by pattern matching. The original encoding
	// remains authoritative for every instruction emitted unchanged.
	raw           []byte
	Instruction   *wasm.Instruction
	I64           int64
	Opcode        wasm.Opcode
	Index, Offset uint32
	I32           int32
	F32Bits       uint32
}

func loopOp(d *wasm.Decoded, raw []byte) loopInstruction {
	return loopInstruction{
		raw: raw, Instruction: d.Instruction, Opcode: d.Opcode,
		Index: d.Index, Offset: d.Offset, I32: d.I32, I64: d.I64, F32Bits: d.F32Bits,
	}
}

// One bounded buffer per active analysis. Clear the populated prefix
// before pooling so no input bytecode or decoded operands are retained.
const maxLoopInstructions = 512

type loopBuffer struct {
	ops     [maxLoopInstructions]loopInstruction
	rewrite wasm.Body
}

var loopScratch = sync.Pool{New: func() any { return new(loopBuffer) }}

func (g *generator) optimizeLoops(code []byte) []byte {
	buf := loopScratch.Get().(*loopBuffer)
	rewrite := &buf.rewrite
	ops := buf.ops[:0]
	high := 0
	defer func() {
		clear(buf.ops[:high])
		if cap(rewrite.Bytes()) > 8192 {
			*rewrite = wasm.Body{}
		} else {
			clear(rewrite.Bytes()[:cap(rewrite.Bytes())])
			rewrite.Reset()
		}
		loopScratch.Put(buf)
	}()
	var out wasm.Body
	start, depth, copied := 0, 0, 0
	budget := 128
	distributionBudget := 288
	var prior batchExit
	hasSelect := false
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
			hasSelect = false
		} else if depth > 0 {
			switch d.Opcode {
			case wasm.OpV128Bitselect:
				hasSelect = true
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
		ops = append(ops, loopOp(&d, code[at:next]))
		high = max(high, len(ops))
		if depth == 0 {
			// Stage only new instructions. Most loops stay scalar, so wait
			// for an actual change before allocating a second function body.
			rewrite.Reset()
			target := loopOutput{body: rewrite}
			if prior.end == start {
				target.tail = prior
			}
			prior = matchBatchExit(code[:start], ops, next)
			moved := 0
			reordered := false
			opts := g.compilation.options
			switch {
			case opts.Unoptimized || !opts.OptimizeLoops:
				g.recordLoop(start, 0, "level-disabled")
			case budget <= 0:
				g.recordLoop(start, 0, "budget")
			default:
				moved = g.moveInvariants(rewrite, &ops, budget)
				budget -= moved
				reordered = hasSelect && delayMaskDependency(ops)
				var reason string
				if opts.Safe {
					reason = g.vectorizeChecked(rewrite, ops)
				} else {
					target.entry = start == 0 && moved == 0
					reason = g.vectorize(&target, ops)
					if (reason == "expression" || reason == "store") && !opts.Shrink && g.patternGrowth < patternBudget {
						if candidate := g.vectorPattern(ops, code[:start], code[next:]); candidate != nil {
							target.pattern = true
							reason = g.vectorize(&target, candidate)
							target.pattern = false
						}
					}
					if reason == "expression" && !opts.Shrink && moved == 0 {
						if plain := g.recordTemps(ops, code[:start], code[next:]); plain != nil {
							reason = g.vectorize(&target, plain)
						}
					}
					if (reason == "expression" || reason == "reduction") && !opts.Shrink && g.vectorStreams(&target, ops, code[:start], code[next:]) {
						reason = ""
					}
					if (reason == "expression" || reason == "comparison" || reason == "store") && !opts.Shrink && g.vectorRecords(&target, ops, code[:start], code[next:]) {
						reason = ""
					}
					if reason == "expression" && !opts.Shrink && distributionBudget > 0 {
						if cost := g.distribute(&target, ops, distributionBudget); cost > 0 {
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
			induced := !target.complete && opts.OptimizeLoops && !opts.Unoptimized && !opts.Safe && !opts.Shrink && budget > 0 && g.emitInduction(rewrite, ops)
			if induced {
				budget--
			}
			minimum := -1
			if hasSelect && !target.complete && !induced && opts.OptimizeLoops && !opts.Unoptimized && !opts.Shrink && budget > 0 {
				minimum = maskedMinAt(ops)
				if minimum >= 0 {
					budget--
				}
			}
			if rewrite.Length() != 0 || reordered || minimum >= 0 {
				if copied == 0 {
					size := len(code) + rewrite.Length()
					if target.complete || induced {
						size -= next - start
					}
					out.Grow(size)
				}
				out.Raw(code[copied:start])
				out.Raw(rewrite.Bytes())
				// Scalar tails and failed guards still need the original loop,
				// with hoisted expressions replaced by local reads.
				if !target.complete && !induced {
					if moved == 0 && !reordered && minimum < 0 {
						out.Raw(code[start:next])
					} else {
						emitLoopOps(&out, ops, minimum)
					}
				}
				copied = next
			}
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

func (t invariant) addressScale(ops []loopInstruction) bool {
	return t.last-t.first >= 2 && ops[t.last].Opcode == wasm.OpI32Shl &&
		ops[t.last-1].Opcode == wasm.OpI32Const && ops[t.first].Opcode == wasm.OpLocalGet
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
	// Many fields of the same strided array can keep a bank of
	// temporaries live across the entire loop, even on paths that never
	// visit the array. Keep such scales at their consumers. Count distinct
	// encodings so repeated uses of one scale can still share a local.
	if len(trees) >= 4 {
		var scales [4][]byte
		n := 0
		for _, t := range trees {
			if !t.addressScale(ops) {
				continue
			}
			size := 0
			for _, op := range ops[t.first : t.last+1] {
				size += len(op.raw)
			}
			key := ops[t.first].raw[:size]
			seen := false
			for _, prev := range scales[:n] {
				if bytes.Equal(prev, key) {
					seen = true
					break
				}
			}
			if !seen {
				scales[n] = key
				n++
			}
			if n == len(scales) {
				keep := trees[:0]
				for _, tree := range trees {
					if !tree.addressScale(ops) {
						keep = append(keep, tree)
					}
				}
				trees = keep
				break
			}
		}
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
		dst = append(dst, loopInstruction{Opcode: wasm.OpLocalGet, Index: index, raw: get})
		from = t.last + 1
	}
	*instructions = append(dst, ops[from:]...)
	return len(trees)
}

// Describe structural blockers before reporting a failed pattern match.
// A loop with hand-written vector instructions already does SIMD work.
func loopReason(ops []loopInstruction, fallback string) string {
	switch fallback {
	case "", "memory.fill", "cost", "scalar-tail":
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

// A vector select that updates one of its own operands can depend on
// the previous iteration through its mask. Combine independent tests
// first, leaving only the last bitwise operation on that dependency path.
// Move only comparisons of two local reads. Each group is stack neutral
// after combining with the preceding mask. No memory accesses, traps or
// floating-point arithmetic change order.
func delayMaskDependency(p []loopInstruction) bool {
	changed := false
	// One initial mask, two four-instruction comparisons with their
	// combining operators, then the mask assignment and three reads.
	for i := 1 + 2*4 + 4; i+1 < len(p); i++ {
		if p[i].Opcode != wasm.OpV128Bitselect {
			continue
		}
		// mask = ...; dst = bitselect(a, dst, mask) or its reverse.
		s := p[i-4 : i+2]
		if !hasOpcodes(s, wasm.OpLocalSet, wasm.OpLocalGet, wasm.OpLocalGet, wasm.OpLocalGet, wasm.OpV128Bitselect, wasm.OpLocalSet) ||
			s[0].Index != s[3].Index || s[0].Index == s[5].Index || (s[1].Index != s[5].Index && s[2].Index != s[5].Index) {
			continue
		}
		end := i - 4
		combine := p[end-1].Opcode
		if combine != wasm.OpV128And && combine != wasm.OpV128Or && combine != wasm.OpV128Xor {
			continue
		}
		carried := s[5].Index
		for j := end - 4; j >= 0 && p[j+3].Opcode == combine; j -= 4 {
			cmp := p[j+2].Opcode
			// SIMD 1.0 groups the 8/16/32-bit integer and float comparisons
			// together, with a separate opcode range for i64x2.
			if p[j].Opcode != wasm.OpLocalGet || p[j+1].Opcode != wasm.OpLocalGet ||
				!(cmp >= wasm.OpI8x16Eq && cmp <= wasm.OpF64x2Ge || cmp >= wasm.OpI64x2Eq && cmp <= wasm.OpI64x2GeS) {
				break
			}
			if p[j].Index != carried && p[j+1].Index != carried {
				continue
			}
			if j < end-4 {
				group := [4]loopInstruction(p[j : j+4])
				copy(p[j:end-4], p[j+4:end])
				copy(p[end-4:end], group[:])
				changed = true
			}
			break
		}
	}
	return changed
}

// Match a strict masked minimum whose mask is saved in a separate local:
// hit = valid & (value < best); best = bitselect(value, best, hit).
// Require whole 32-bit lane masks. A partial mask could splice two floats.
func maskedMinAt(p []loopInstruction) int {
	for i := 3; i+10 <= len(p); i++ {
		if p[i+8].Opcode != wasm.OpV128Bitselect {
			continue
		}
		t := p[i : i+10]
		if !hasOpcodes(t, wasm.OpLocalGet, wasm.OpLocalGet, wasm.OpF32x4Lt, wasm.OpV128And,
			wasm.OpLocalSet, wasm.OpLocalGet, wasm.OpLocalGet, wasm.OpLocalGet, wasm.OpV128Bitselect, wasm.OpLocalSet) {
			continue
		}
		value, best, hit := t[0].Index, t[1].Index, t[4].Index
		if value != t[5].Index || best != t[6].Index || hit != t[7].Index || best != t[9].Index ||
			hit == value || hit == best || best == value {
			continue
		}
		for j := i; j >= 3; j -= 4 {
			and := p[j-1].Opcode == wasm.OpV128And
			end := j
			if and {
				end--
			}
			if end < 3 || p[end-3].Opcode != wasm.OpLocalGet || p[end-2].Opcode != wasm.OpLocalGet {
				break
			}
			op := p[end-1].Opcode
			if op < wasm.OpI32x4Eq || op > wasm.OpF32x4Ge {
				break
			}
			if !and {
				return i
			}
		}
	}
	return -1
}

func emitLoopOps(out *wasm.Body, ops []loopInstruction, minimum int) {
	if minimum >= 0 {
		for _, op := range ops[:minimum] {
			out.Raw(op.raw)
		}
		emitMaskedMin(out, ops[minimum:minimum+10])
		ops = ops[minimum+10:]
	}
	for _, op := range ops {
		out.Raw(op.raw)
	}
}

// The valid mask is on the stack. Ineligible candidates become all-ones
// NaNs, so the comparison is false and pmin keeps its first argument.
// Save the comparison under the new minimum to preserve both outputs.
func emitMaskedMin(out *wasm.Body, t []loopInstruction) {
	out.Raw(t[0].raw)
	out.Op(wasm.OpV128Andnot)
	out.Op(wasm.OpV128Not)
	out.OpIndex(wasm.OpLocalTee, t[4].Index)
	out.Raw(t[1].raw)
	out.Op(wasm.OpF32x4Lt)
	out.Raw(t[1].raw)
	out.Raw(t[7].raw)
	out.Op(wasm.OpF32x4Pmin)
	out.Raw(t[9].raw)
	out.Raw(t[4].raw)
}
