package bokki

import (
	"bytes"
	"slices"

	"github.com/multteog/cupbokki/internal/wasm"
)

// The local passes only need instruction boundaries, opcodes and local
// indices. Avoid constructing a full Decoded for the common scalar cases.
// Callers start on an instruction boundary with at < len(code).
type localInstruction struct {
	Opcode wasm.Opcode
	Index  uint32
}

func scanLocal(code []byte, at int) (localInstruction, int, bool) {
	op := wasm.Opcode(code[at])
	switch {
	case op >= wasm.OpLocalGet && op <= wasm.OpGlobalSet:
		if at+1 < len(code) && code[at+1] < 128 {
			return localInstruction{op, uint32(code[at+1])}, at + 2, true
		}
	case op >= wasm.OpI32Load && op <= wasm.OpI64Store32:
		// The common scalar memarg is two single-byte unsigned LEBs.
		if at+2 < len(code) && code[at+1]|code[at+2] < 128 {
			return localInstruction{Opcode: op}, at + 3, true
		}
	case op >= wasm.OpI32Eqz && op <= wasm.OpI64Extend32S:
		return localInstruction{Opcode: op}, at + 1, true
	case op == wasm.OpI32Const || op == wasm.OpI64Const:
		if at+1 < len(code) && code[at+1] < 128 {
			return localInstruction{Opcode: op}, at + 2, true
		}
	}
	d, next, ok := wasm.Decode(code, at)
	return localInstruction{d.Opcode, d.Index}, next, ok
}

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
	lastLoad, possibleReuse := 0, false
	for at := 0; at < len(code); {
		op, next, ok := scanLocal(code, at)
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
		case wasm.OpI32Load, wasm.OpI64Load, wasm.OpF32Load, wasm.OpF64Load:
			// A cheap negative filter only. Reuse still requires a complete
			// address tree and a proof that no operand or memory changed.
			if f.containsWhile && !possibleReuse {
				possibleReuse = lastLoad >= 8 && bytes.Equal(code[lastLoad-8:lastLoad], code[next-8:next])
				lastLoad = next
			}
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpEnd,
			wasm.OpBr, wasm.OpBrIf, wasm.OpBrTable, wasm.OpReturn, wasm.OpUnreachable:
			region++
		}
		at = next
	}

	// Pooling cannot save a slot unless at least two live temporaries
	// are eligible. Named and cross-region locals keep their own slots.
	reusable := 0
	hasUnread := false
	for i := range ranges {
		if !ranges[i].read {
			hasUnread = true
		} else if ranges[i].reusable {
			reusable++
		}
	}
	shared := reusable >= 2 && assignTemporarySlots(code, f.locals, params, ranges)
	// Within the one-byte index range grouping never lengthens an operand.
	// Otherwise preserve original order to avoid pushing hot locals over 127.
	groupTypes := params+len(f.locals) <= 128 && !slices.IsSorted(f.locals)
	if !hasUnread && !groupTypes && !shared {
		if possibleReuse {
			return reuseLoads(code, f, params)
		}
		return code
	}
	// Stable counting order over the five numeric types produced by bokki.
	// The final indices fit in the range records after temporary pooling.
	var counts [5]int
	live := 0
	for i, r := range ranges {
		if !r.read || (r.slot >= 0 && r.slot != i) {
			continue
		}
		if groupTypes {
			if f.locals[i] < wasm.V128 || f.locals[i] > wasm.I32 {
				return code
			}
			counts[f.locals[i]-wasm.V128]++
		}
		live++
	}
	pos := 0
	for i, n := range counts {
		counts[i], pos = pos, pos+n
	}
	names := make([]string, params+live)
	copy(names, f.localNames[:params])
	types := make([]wasm.ValueType, live)
	pos = 0
	for i, r := range ranges {
		if !r.read || (r.slot >= 0 && r.slot != i) {
			continue
		}
		j := pos
		if groupTypes {
			k := f.locals[i] - wasm.V128
			j = counts[k]
			counts[k]++
		}
		ranges[i].slot = i
		ranges[i].last = params + j
		types[j] = f.locals[i]
		names[params+j] = f.localNames[params+i]
		pos++
	}
	var out wasm.Body
	out.Grow(len(code))
	for at := 0; at < len(code); {
		op, next, _ := scanLocal(code, at)
		i := int(op.Index) - params
		if (op.Opcode == wasm.OpLocalGet || op.Opcode == wasm.OpLocalSet || op.Opcode == wasm.OpLocalTee) && i >= 0 {
			if r := ranges[i]; r.read {
				out.OpIndex(op.Opcode, uint32(ranges[r.slot].last))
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
	if possibleReuse {
		return reuseLoads(out.Bytes(), f, params)
	}
	return out.Bytes()
}

// assignTemporarySlots reports whether any two temporaries share a slot.
func assignTemporarySlots(code []byte, locals []wasm.ValueType, params int, ranges []localRange) bool {
	// Assign in first-use order. A slot rejoins the pool only after the
	// last instruction of its whole lifetime, including every write.
	free := make(map[wasm.ValueType][]int)
	shared := false
	for at := 0; at < len(code); {
		op, next, _ := scanLocal(code, at)
		switch op.Opcode {
		case wasm.OpLocalGet, wasm.OpLocalSet, wasm.OpLocalTee:
			i := int(op.Index) - params
			if i < 0 || !ranges[i].read || !ranges[i].reusable {
				break
			}
			r := &ranges[i]
			t := locals[i]
			if r.slot < 0 {
				pool := free[t]
				if len(pool) > 0 {
					shared = true
					r.slot = pool[len(pool)-1]
					free[t] = pool[:len(pool)-1]
				} else {
					r.slot = i
				}
			}
			if at == r.last {
				free[t] = append(free[t], r.slot)
			}
		}
		at = next
	}
	return shared
}
