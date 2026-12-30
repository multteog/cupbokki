package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// shareShifts caches scaled indices after local compaction. Reuse just one
// scratch slot per function. The run ends at control flow, at any assignment
// to the index, or when another shift competes for the scratch slot.
func shareShifts(code []byte, f *generatedFunction, params int, shrink bool) []byte {
	// With one-byte indices two replacements save six bytes. That pays
	// for local.tee and even a new local declaration group.
	// In speed builds a short run can extend the lifetime of a scratch
	// local just to replace shifts that the runtime folds into addresses.
	// Require at least four replacements before accepting that trade.
	const speedUses = 5
	minUses := speedUses
	if shrink {
		minUses = 3
	}
	n := params + len(f.locals)
	if n == 0 || n >= 127 || len(code) < 5*minUses || len(f.localNames) != n || bytes.IndexByte(code, byte(wasm.OpI32Shl)) < 0 {
		return code
	}
	var out wasm.Body
	var source uint32
	var shift byte
	var offsets [speedUses]int
	count, start := 0, 0
	replace := func(at int) {
		out.Raw(code[start:at])
		out.OpIndex(wasm.OpLocalGet, uint32(n))
		start = at + 5
	}
	for at := 0; at < len(code); {
		op, next, ok := scanLocal(code, at)
		if !ok {
			return code
		}
		switch op.Opcode {
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpEnd,
			wasm.OpBr, wasm.OpBrIf, wasm.OpBrTable, wasm.OpReturn, wasm.OpUnreachable:
			count = 0
		case wasm.OpLocalSet, wasm.OpLocalTee:
			if source == op.Index {
				count = 0
			}
		case wasm.OpLocalGet:
			// Recognize canonical local.get / i32.const / i32.shl only
			// at instruction boundaries. Never move a load or a trap.
			if next != at+2 || len(code)-at < 5 || code[at+2] != byte(wasm.OpI32Const) ||
				code[at+3] >= 32 || code[at+4] != byte(wasm.OpI32Shl) {
				break
			}
			if source != op.Index || shift != code[at+3] {
				source, shift, count = op.Index, code[at+3], 0
			}
			next = at + 5
			if count == minUses {
				replace(at)
				break
			}
			offsets[count] = at
			count++
			if count == minUses {
				if start == 0 {
					out.Grow(len(code))
				}
				out.Raw(code[start : offsets[0]+5])
				out.OpIndex(wasm.OpLocalTee, uint32(n))
				start = offsets[0] + 5
				for _, pos := range offsets[1:minUses] {
					replace(pos)
				}
			}
		}
		at = next
	}
	if start == 0 {
		return code
	}
	out.Raw(code[start:])
	f.locals = append(f.locals, wasm.I32)
	f.localNames = append(f.localNames, "")
	return out.Bytes()
}
