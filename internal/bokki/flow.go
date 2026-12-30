package bokki

import (
	"bytes"
	"sync"

	"github.com/multteog/cupbokki/internal/wasm"
)

// The stack SSA is local to a straight-line block. Track local definitions
// across the entire structured function as well, after inlining and before
// assigning final slots. Reads mark their reaching definitions. Joins merge
// versions with phi nodes, including the loop-carried versions on back edges.
// Retaining an unreachable fallthrough can only keep too many definitions.
const flowLocals = 128

type flowRow [flowLocals]uint16
type flowFrame struct {
	kind         wasm.Opcode
	entry, edges flowRow
}

// The pass accepts at most 32768 bytes of code and stops creating
// definitions well before a 16-bit ID can overflow. Phi nodes have
// no instruction range and therefore use end == 0.
type flowDef struct {
	left, right uint16
	start, end  uint16
	live, drop  bool
}
type flowGraph struct {
	defs   []flowDef
	frames []flowFrame
	work   []uint16
}

var flowPool = sync.Pool{New: func() any { return new(flowGraph) }}

func (f *flowGraph) add(d flowDef) uint16 {
	f.defs = append(f.defs, d)
	return uint16(len(f.defs) - 1)
}

// A concrete definition has no dependencies. Enqueue only phi nodes,
// once per node, and defer following them until all back edges are known.
func (f *flowGraph) mark(id uint16) {
	if id == 0 || f.defs[id].live {
		return
	}
	f.defs[id].live = true
	if f.defs[id].end == 0 {
		f.work = append(f.work, id)
	}
}

func (f *flowGraph) merge(dst, src []uint16) {
	for i, b := range src {
		a := dst[i]
		if a == 0 {
			dst[i] = b
		} else if b != 0 && a != b {
			dst[i] = f.add(flowDef{left: a, right: b})
		}
	}
}

func eliminateDeadDefinitions(code []byte, locals int) []byte {
	// Bound analysis for extremely large functions. Local numbering and
	// diagnostics are unchanged if this optional pass declines a function.
	if locals == 0 || locals > flowLocals || len(code) < 20 || len(code) > 32768 ||
		bytes.IndexByte(code, byte(wasm.OpLocalSet)) < 0 || bytes.IndexByte(code, byte(wasm.OpIf)) < 0 {
		return code
	}
	f := flowPool.Get().(*flowGraph)
	defer flowPool.Put(f)
	f.defs = append(f.defs[:0], flowDef{})
	f.work = f.work[:0]
	f.frames = f.frames[:0]
	var current flowRow
	prev := -1
	for at := 0; at < len(code); {
		if len(f.defs) > 16000 || len(f.frames) > 48 {
			return code
		}
		op, next, ok := scanLocal(code, at)
		if !ok {
			return code
		}
		switch op.Opcode {
		case wasm.OpLocalGet:
			f.mark(current[op.Index])
		case wasm.OpLocalSet, wasm.OpLocalTee:
			d := flowDef{start: uint16(at), end: uint16(next), drop: op.Opcode == wasm.OpLocalSet}
			if d.drop && prev >= 0 {
				switch wasm.Opcode(code[prev]) {
				case wasm.OpLocalGet, wasm.OpGlobalGet, wasm.OpI32Const, wasm.OpF32Const, wasm.OpI64Const, wasm.OpF64Const:
					d.start = uint16(prev)
					d.drop = false
				}
			}
			current[op.Index] = f.add(d)
		case wasm.OpBlock, wasm.OpIf, wasm.OpLoop:
			f.frames = append(f.frames, flowFrame{kind: op.Opcode})
			frame := &f.frames[len(f.frames)-1]
			if op.Opcode == wasm.OpLoop {
				for j, v := range current[:locals] {
					current[j] = f.add(flowDef{left: v})
				}
			}
			frame.entry = current
		case wasm.OpElse:
			if len(f.frames) == 0 {
				return code
			}
			frame := &f.frames[len(f.frames)-1]
			f.merge(frame.edges[:locals], current[:locals])
			current = frame.entry
			frame.kind = wasm.OpElse
		case wasm.OpBr, wasm.OpBrIf:
			i := len(f.frames) - 1 - int(op.Index)
			if i >= 0 {
				f.merge(f.frames[i].edges[:locals], current[:locals])
			}
		case wasm.OpBrTable:
			return code
		case wasm.OpEnd:
			i := len(f.frames) - 1
			if i < 0 {
				return code
			}
			frame := &f.frames[i]
			if frame.kind == wasm.OpLoop {
				for j, id := range frame.entry[:locals] {
					f.defs[id].right = frame.edges[j]
				}
			} else {
				if frame.kind == wasm.OpIf {
					f.merge(current[:locals], frame.entry[:locals])
				}
				f.merge(current[:locals], frame.edges[:locals])
			}
			f.frames = f.frames[:i]
		}
		prev, at = at, next
	}
	if len(f.frames) != 0 {
		return code
	}
	for len(f.work) > 0 {
		last := len(f.work) - 1
		id := f.work[last]
		f.work = f.work[:last]
		f.mark(f.defs[id].left)
		f.mark(f.defs[id].right)
	}
	// A dead set still has to evaluate a potentially trapping or effectful
	// operand. A tee leaves its operand on the stack.
	copied, written := 0, 0
	for _, d := range f.defs {
		if d.live || d.end == 0 {
			continue
		}
		written += copy(code[written:], code[copied:d.start])
		if d.drop {
			code[written] = byte(wasm.OpDrop)
			written++
		}
		copied = int(d.end)
	}
	if copied == 0 {
		return code
	}
	written += copy(code[written:], code[copied:])
	return code[:written]
}
