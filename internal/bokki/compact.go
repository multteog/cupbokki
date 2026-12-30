package bokki

import (
	"bytes"
	"slices"
	"sync"

	"github.com/multteog/cupbokki/internal/binary"
	"github.com/multteog/cupbokki/internal/wasm"
)

// Local rewriting and stack SSA need instruction boundaries and only these
// scalar fields. Keep uncommon immediates in the original byte stream.
// Callers start on an instruction boundary with at < len(code).
type localInstruction struct {
	Opcode        wasm.Opcode
	Index, Offset uint32
	I32           int32
}

func scanLocal(code []byte, at int) (localInstruction, int, bool) {
	op := wasm.Opcode(code[at])
	switch {
	case op >= wasm.OpLocalGet && op <= wasm.OpGlobalSet:
		if at+1 < len(code) && code[at+1] < 128 {
			return localInstruction{Opcode: op, Index: uint32(code[at+1])}, at + 2, true
		}
	case op >= wasm.OpI32Load && op <= wasm.OpI64Store32:
		// The common scalar memarg is two single-byte unsigned LEBs.
		if at+2 < len(code) && code[at+1]|code[at+2] < 128 {
			return localInstruction{Opcode: op, Offset: uint32(code[at+2])}, at + 3, true
		}
	case op >= wasm.OpI32Eqz && op <= wasm.OpI64Extend32S:
		return localInstruction{Opcode: op}, at + 1, true
	case op == wasm.OpI32Const || op == wasm.OpI64Const:
		if at+1 < len(code) && code[at+1] < 128 {
			var n int32
			if op == wasm.OpI32Const {
				// A one-byte signed LEB has its sign at bit 6.
				n = int32(int8(code[at+1]<<1) >> 1)
			}
			return localInstruction{Opcode: op, I32: n}, at + 2, true
		}
	}
	d, next, ok := wasm.Decode(code, at)
	return localInstruction{Opcode: d.Opcode, Index: d.Index, Offset: d.Offset, I32: d.I32}, next, ok
}

// A temporary confined to one straight-line region, written before its
// first read, does not carry a value across a branch or loop back edge.
type localRange struct {
	region, last   int
	read, reusable bool
	slot           int
}

// Record only instruction boundaries for non-parameter locals. The common
// case needs a single decoding pass. Large functions resume scanning at
// the first uncached reference rather than growing the cache with the input.
type compactScratch struct {
	ranges  [128]localRange
	offsets [4096]uint16
}

var compactPool = sync.Pool{New: func() any { return new(compactScratch) }}

type localRefs struct {
	offsets []uint16
	rest    int
}

func (refs *localRefs) next(code []byte, params int) (at, end, i int, ok bool) {
	if len(refs.offsets) > 0 {
		at = int(refs.offsets[0])
		refs.offsets = refs.offsets[1:]
		if code[at+1] < 128 {
			return at, at + 2, int(code[at+1]) - params, true
		}
		op, next, _ := scanLocal(code, at)
		return at, next, int(op.Index) - params, true
	}
	for refs.rest < len(code) {
		at = refs.rest
		op, next, _ := scanLocal(code, at)
		refs.rest = next
		if op.Opcode >= wasm.OpLocalGet && op.Opcode <= wasm.OpLocalTee && int(op.Index) >= params {
			return at, next, int(op.Index) - params, true
		}
	}
	return 0, 0, 0, false
}

// compactLocals runs only on finished bokki functions. Preserve argument
// numbers and keep distinct names for debugging. The body is exclusively
// owned by the builder and may be rewritten in place. Never apply this to decoded
// modules, which can carry custom sections with references to local indices.
func compactLocals(code []byte, f *generatedFunction, params int) []byte {
	if len(f.localNames) != params+len(f.locals) {
		return code
	}
	scratch := compactPool.Get().(*compactScratch)
	defer compactPool.Put(scratch)
	refs := localRefs{offsets: scratch.offsets[:0], rest: len(code)}
	var ranges []localRange
	if len(f.locals) <= len(scratch.ranges) {
		ranges = scratch.ranges[:len(f.locals)]
		clear(ranges)
	} else {
		ranges = make([]localRange, len(f.locals))
	}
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
				if len(refs.offsets) < cap(refs.offsets) && at <= 65535 {
					refs.offsets = append(refs.offsets, uint16(at))
				} else if refs.rest == len(code) {
					refs.rest = at
				}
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
	shared := reusable >= 2 && assignTemporarySlots(code, f.locals, params, ranges, refs)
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
	// With only one-byte indices every edit is length-preserving or
	// shrinking. For larger functions a shared slot might need a wider LEB.
	out := code[:0]
	if params+len(f.locals) > 128 {
		out = make([]byte, 0, len(code))
	}
	copied := 0
	for {
		at, end, i, ok := refs.next(code, params)
		if !ok {
			break
		}
		r := ranges[i]
		if r.read && ranges[r.slot].last == params+i {
			continue
		}
		out = append(out, code[copied:at]...)
		if r.read {
			out = binary.AppendUnsigned(append(out, code[at]), uint64(ranges[r.slot].last))
		} else if wasm.Opcode(code[at]) == wasm.OpLocalSet {
			// Even an unread value may have side effects or trap.
			out = append(out, byte(wasm.OpDrop))
		}
		// An unread tee already has its result on the operand stack.
		copied = end
	}
	out = append(out, code[copied:]...)
	f.locals, f.localNames = types, names
	if possibleReuse {
		return reuseLoads(out, f, params)
	}
	return out
}

// assignTemporarySlots reports whether any two temporaries share a slot.
func assignTemporarySlots(code []byte, locals []wasm.ValueType, params int, ranges []localRange, refs localRefs) bool {
	// Each type has a stack of released slots, encoded as slot+1 so zero
	// means empty. Region numbers are dead after the initial scan.
	var free [256]int
	shared := false
	for {
		at, _, i, ok := refs.next(code, params)
		if !ok {
			return shared
		}
		r := &ranges[i]
		if !r.read || !r.reusable {
			continue
		}
		t := locals[i]
		if r.slot < 0 {
			if free[t] != 0 {
				shared = true
				r.slot = free[t] - 1
				free[t] = ranges[r.slot].region
			} else {
				r.slot = i
			}
		}
		if at == r.last {
			ranges[r.slot].region = free[t]
			free[t] = r.slot + 1
		}
	}
}
