package bokki

import (
	"slices"

	"github.com/multteog/cupbokki/internal/wasm"
)

// A temporary confined to one straight-line region, written before its
// first read, does not carry a value across a branch or loop back edge.
type localRange struct {
	region, last   int
	read, reusable bool
	slot           int
}

// compactLocals runs only on finished bokki functions. Preserve argument
// numbers and keep distinct names for debugging. Never apply this to decoded
// modules, which can carry custom sections with references to local indices.
func compactLocals(code []byte, f *generatedFunction, params int) []byte {
	if len(f.localNames) != params+len(f.locals) {
		return code
	}
	ranges := make([]localRange, len(f.locals))
	region := 1
	for at := 0; at < len(code); {
		op, next, ok := wasm.Decode(code, at)
		if !ok {
			return code
		}
		switch op.Opcode {
		case wasm.OpLocalGet, wasm.OpLocalSet, wasm.OpLocalTee:
			i := int(op.Index) - params
			if i >= len(ranges) {
				return code
			}
			if i >= 0 {
				r := &ranges[i]
				if r.region == 0 {
					r.region = region
					r.reusable = op.Opcode != wasm.OpLocalGet && f.localNames[params+i] == ""
					r.slot = -1
				}
				r.read = r.read || op.Opcode == wasm.OpLocalGet
				r.reusable = r.reusable && r.region == region
				r.last = at
			}
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpEnd,
			wasm.OpBr, wasm.OpBrIf, wasm.OpBrTable, wasm.OpReturn, wasm.OpUnreachable:
			region++
		}
		at = next
	}

	// Assign in first-use order. A slot rejoins the pool only after the
	// last instruction of its whole lifetime, including every write.
	free := make(map[wasm.ValueType][]int)
	owners := make([]int, 0, len(ranges))
	for at := 0; at < len(code); {
		op, next, _ := wasm.Decode(code, at)
		switch op.Opcode {
		case wasm.OpLocalGet, wasm.OpLocalSet, wasm.OpLocalTee:
			i := int(op.Index) - params
			if i < 0 || !ranges[i].read {
				break
			}
			r := &ranges[i]
			t := f.locals[i]
			if r.slot < 0 {
				pool := free[t]
				if r.reusable && len(pool) > 0 {
					r.slot = pool[len(pool)-1]
					free[t] = pool[:len(pool)-1]
				} else {
					r.slot = i
					owners = append(owners, i)
				}
			}
			if at == r.last && r.reusable {
				free[t] = append(free[t], r.slot)
			}
		}
		at = next
	}
	// Within the one-byte index range grouping never lengthens an operand.
	// Otherwise preserve original order to avoid pushing hot locals over 127.
	slices.SortFunc(owners, func(a, b int) int {
		if params+len(f.locals) <= 128 && f.locals[a] != f.locals[b] {
			return int(f.locals[a]) - int(f.locals[b])
		}
		return a - b
	})
	ids := make([]uint32, len(ranges))
	names := slices.Clone(f.localNames[:params])
	types := make([]wasm.ValueType, 0, len(owners))
	for j, i := range owners {
		ids[i] = uint32(params + j)
		types = append(types, f.locals[i])
		names = append(names, f.localNames[params+i])
	}
	var out wasm.Body
	out.Grow(len(code))
	for at := 0; at < len(code); {
		op, next, _ := wasm.Decode(code, at)
		i := int(op.Index) - params
		if (op.Opcode == wasm.OpLocalGet || op.Opcode == wasm.OpLocalSet || op.Opcode == wasm.OpLocalTee) && i >= 0 {
			if r := ranges[i]; r.read {
				out.OpIndex(op.Opcode, ids[r.slot])
			} else if op.Opcode == wasm.OpLocalSet {
				// Even an unread value may have side effects or trap.
				out.Op(wasm.OpDrop)
			}
			// An unread tee already has its result on the operand stack.
		} else {
			out.Raw(code[at:next])
		}
		at = next
	}
	f.locals, f.localNames = types, names
	return out.Bytes()
}
