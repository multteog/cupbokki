package bokki

import (
	"bytes"
	"sync"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Build SSA from the typed stack program after loop lowering, before inlining
// costs, local numbering and final emission. This is local SSA: each control
// transfer, join and call starts with fresh live-ins. No value substitution
// crosses a back edge, exception boundary or unknown effect.
const ssaLimit = 256

// Node numbers are definitions. args are immediate operand definitions, id
// names an equivalent value, and version links a local read to its reaching
// definition. A use list links subsequent local reads through first/next.
// The stack consumes a result at most once. Its consumer is recorded separately.
type ssaNode struct {
	Opcode                         wasm.Opcode
	Index, Offset                  uint32
	I32                            int32
	I64                            int64
	F32Bits                        uint32
	F64Bits                        uint64
	Instruction                    *wasm.Instruction
	raw                            []byte
	args                           [3]int
	id, start, uses                int
	version, first, next, consumer int
	typ                            wasm.ValueType
	pure                           bool
}

type ssaBlock struct {
	nodes                 []ssaNode
	loadCount, storeCount int
	slpGrowth             int
	stack                 []int
	// Plus one, so a zero-filled table denotes an empty block.
	locals [512]uint16
	values [256]uint16
	// Rewrites use original node indices. A covered node is unavailable to
	// later passes, including nodes in a deletion with an empty replacement.
	edits   [ssaLimit][]byte
	covered [ssaLimit]bool
	dirty   bool
}

func (b *ssaBlock) changed(first, last int) bool {
	if first < 0 || last < first || last >= len(b.nodes) {
		return true
	}
	if b.dirty {
		for _, flag := range b.covered[first : last+1] {
			if flag {
				return true
			}
		}
	}
	return false
}

func (b *ssaBlock) replace(first, last int, raw []byte) bool {
	if b.changed(first, last) {
		return false
	}
	for i := first; i <= last; i++ {
		b.covered[i] = true
	}
	b.dirty = true
	b.edits[first] = raw
	return true
}

// Reuse scratch arrays across functions, never retaining a reference to the
// input program or a compiler instance in the pool.
var ssaPool = sync.Pool{New: func() any {
	return &ssaBlock{nodes: make([]ssaNode, 0, ssaLimit), stack: make([]int, 0, ssaLimit)}
}}

func (g *generator) optimizeSSA(code []byte) []byte {
	if len(code) < 8 {
		return code
	}
	b := ssaPool.Get().(*ssaBlock)
	b.slpGrowth = 0
	var out wasm.Body
	start, copied, high := 0, 0, 0
	at := 0
	for at < len(code) {
		d, next, ok := wasm.Decode(code, at)
		if !ok {
			break
		}
		if len(b.nodes) < ssaLimit && b.add(g, d, code[at:next]) {
			at = next
			continue
		}
		full := len(b.nodes) == ssaLimit
		high = max(high, len(b.nodes))
		b.finish(g, code, start, at, &out, &copied)
		if !full {
			at = next
		}
		start = at
	}
	high = max(high, len(b.nodes))
	b.finish(g, code, start, at, &out, &copied)
	clear(b.nodes[:high])
	ssaPool.Put(b)
	if copied == 0 {
		return code
	}
	out.Raw(code[copied:])
	return out.Bytes()
}

func (b *ssaBlock) finish(g *generator, code []byte, start, end int, out *wasm.Body, copied *int) {
	if len(b.nodes) == 0 {
		return
	}
	if b.storeCount >= 2 {
		g.optimizeSLP(b)
	}
	if b.loadCount+b.storeCount > 0 {
		g.optimizeSSAAddresses(b)
	}
	if len(b.nodes) >= 3 {
		b.simplify()
		if b.loadCount+b.storeCount >= 2 {
			g.shareAddressParts(b)
		}
	}
	if b.dirty {
		if *copied == 0 {
			out.Grow(len(code))
		}
		out.Raw(code[*copied:start])
		for i := range b.nodes {
			if b.covered[i] {
				out.Raw(b.edits[i])
			} else {
				out.Raw(b.nodes[i].raw)
			}
		}
		*copied = end
		clear(b.edits[:len(b.nodes)])
		clear(b.covered[:len(b.nodes)])
		b.dirty = false
	}
	b.nodes = b.nodes[:0]
	b.stack = b.stack[:0]
	b.loadCount, b.storeCount = 0, 0
	clear(b.locals[:])
	clear(b.values[:])
}

func (b *ssaBlock) add(g *generator, d wasm.Decoded, raw []byte) bool {
	i := len(b.nodes)
	kind := d.Opcode
	local := kind >= wasm.OpLocalGet && kind <= wasm.OpLocalTee
	load := kind >= wasm.OpI32Load && kind <= wasm.OpI64Load32U
	store := kind >= wasm.OpI32Store && kind <= wasm.OpI64Store32
	arity := 0
	var typ wasm.ValueType
	pure := !load && !store
	switch {
	case local:
		if d.Index >= uint32(len(b.locals)) {
			return false
		}
		if d.Index < g.parameterValueCount {
			if g.function == nil || d.Index >= uint32(len(g.function.parameterTypes)) {
				return false
			}
			typ = g.function.parameterTypes[d.Index]
		} else {
			j := d.Index - g.parameterValueCount
			if j >= uint32(len(g.wasmLocals)) {
				return false
			}
			typ = g.wasmLocals[j]
		}
		if kind != wasm.OpLocalGet {
			arity = 1
			pure = false
		}
	case kind == wasm.OpGlobalGet:
		if d.Index == g.compilation.stackPointerGlobal {
			typ = wasm.I32
		} else if d.Index < uint32(len(g.compilation.ssaGlobalTypes)) {
			typ = g.compilation.ssaGlobalTypes[d.Index]
		} else {
			return false
		}
	case kind == wasm.OpSelect:
		arity = 3
	case load || store || isPureInstruction(kind):
		sig := d.Instruction
		if sig == nil || !sig.HasSignature || len(sig.Parameters) > 3 || len(sig.Results) > 1 {
			return false
		}
		arity = len(sig.Parameters)
		if len(sig.Results) == 1 {
			typ = sig.Results[0]
		}
	default:
		return false
	}
	// Operands of a candidate must be a contiguous postfix tree. Multi-value
	// calls, result blocks and stack shuffles can leave an unknown prefix.
	base := len(b.stack) - arity
	if base < 0 {
		return false
	}
	start := i
	args := [3]int{-1, -1, -1}
	for j := arity - 1; j >= 0; j-- {
		a := b.stack[base+j]
		if a+1 != start {
			return false
		}
		args[j] = a
		start = b.nodes[a].start
		pure = pure && b.nodes[a].pure
	}
	if kind == wasm.OpSelect {
		typ = b.nodes[args[0]].typ
	}
	b.stack = b.stack[:base]
	for _, a := range args[:arity] {
		b.nodes[a].consumer = i
		b.nodes[a].uses++
	}
	b.nodes = b.nodes[:i+1]
	n := &b.nodes[i]
	*n = ssaNode{
		Opcode: kind, Index: d.Index, Offset: d.Offset, I32: d.I32, I64: d.I64,
		F32Bits: d.F32Bits, F64Bits: d.F64Bits, Instruction: d.Instruction,
		raw: raw, typ: typ, args: args, start: start, id: i, pure: pure,
		version: -1, first: -1, next: -1, consumer: -1,
	}
	switch {
	case local:
		if kind != wasm.OpLocalGet {
			n.version = int(b.locals[d.Index]) - 1
			n.id = b.nodes[args[0]].id
			b.locals[d.Index] = uint16(i + 1)
		} else if prior := int(b.locals[d.Index]) - 1; prior >= 0 {
			def := &b.nodes[prior]
			n.id, n.version, n.next = def.id, prior, def.first
			def.first = i
		} else {
			b.locals[d.Index] = uint16(i + 1)
		}
	case load:
		b.loadCount++
	case store:
		b.storeCount++
	case pure:
		n.id = b.number(n, arity)
	}

	if !store && kind != wasm.OpLocalSet {
		b.stack = append(b.stack, i)
	}
	return true
}

// Direct-mapped value numbering: collisions can only lose a substitution.
// Compare complete instruction encodings and all operand IDs, never hashes
// alone. Keep floating operations distinct, including their NaN choices.
func (b *ssaBlock) number(n *ssaNode, arity int) int {
	if arity > 0 && n.typ != wasm.I32 && n.typ != wasm.I64 {
		return n.id
	}
	h := uint32(n.Opcode)*17 + n.Index + uint32(n.I32)
	for _, a := range n.args[:arity] {
		h = h*31 + uint32(b.nodes[a].id)
	}
	slot := &b.values[byte(h)]
	prev := int(*slot) - 1
	*slot = uint16(n.id + 1)
	if prev >= 0 {
		p := &b.nodes[prev]
		if p.Opcode == n.Opcode && bytes.Equal(p.raw, n.raw) {
			for j, a := range n.args[:arity] {
				if b.nodes[a].id != b.nodes[p.args[j]].id {
					return n.id
				}
			}
			return p.id
		}
	}
	return n.id
}
