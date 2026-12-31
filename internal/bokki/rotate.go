package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// Keep the initial test (including the zero-trip path), but test the
// updated counter directly on the back edge. With one-byte local indices
// the tee and conditional back edge cost three extra bytes per loop.
// Only match generated statement loops. A continue or break could target
// either of the swapped labels, so reject any other branch in the body.
func rotateProfiled(code []byte, visits []loopVisit) []byte {
	// A high average trip count can still describe a rarely entered
	// setup loop. Compare its total traffic with the busiest sibling.
	// If inlining or vectorization changes the loop count, discard
	// positional feedback for the whole function.
	var peak uint64
	for _, v := range visits {
		peak = max(peak, v.headers)
	}
	ordinal := 0
	scans := 2
	var out wasm.Body
	start, head, depth, left := 0, -1, 0, 4
	for at := 0; at < len(code) && (left > 0 || len(visits) > 0); {
		op, next, ok := scanLocal(code, at)
		if !ok {
			return code
		}
		if head >= 0 && len(visits) != 0 && (op.Opcode>>16 == 0xfd || op.Opcode == wasm.OpF32Load || op.Opcode == wasm.OpF64Load) {
			head = -1
		}
		switch op.Opcode {
		case wasm.OpLoop:
			head = -1
			if len(visits) != 0 {
				if ordinal >= len(visits) {
					return code
				}
				v := visits[ordinal]
				ordinal++
				if v.headers < peak/100 || v.headers < 256 || v.entries == 0 || v.headers/8 < v.entries {
					break
				}
				if scans > 0 && v.headers/16 >= v.entries && v.headers >= 4096 {
					if prefix := scanPrefix(code[at:]); prefix != nil {
						out.Raw(code[start:at])
						out.Raw(prefix)
						start = at
						scans--
						break
					}
				}
			}
			if left > 0 && len(code)-at >= 15 && next == at+2 && code[at+1] == 0x40 &&
				code[at+2] == byte(wasm.OpLocalGet) && code[at+3] < 128 &&
				(code[at+4] == byte(wasm.OpLocalGet) || code[at+4] == byte(wasm.OpI32Const)) && code[at+5] < 128 &&
				code[at+6] >= byte(wasm.OpI32Eq) && code[at+6] <= byte(wasm.OpI32GeU) &&
				code[at+7] == byte(wasm.OpIf) && code[at+8] == 0x40 {
				head, depth = at, 0
			}
		case wasm.OpBlock, wasm.OpIf:
			depth++
		case wasm.OpElse:
			if depth == 1 {
				head = -1
			}
		case wasm.OpEnd:
			depth--
			if depth <= 0 {
				head = -1
			}
		case wasm.OpBrIf, wasm.OpBrTable:
			head = -1
		case wasm.OpLocalSet:
			// A duplicated test saves little in large bodies and can disrupt
			// register allocation in long vector kernels.
			if head < 0 || at-head > 192 || depth != 1 || op.Index != uint32(code[head+3]) || len(code)-next < 4 ||
				code[next] != byte(wasm.OpBr) || code[next+1] != 1 || code[next+2] != byte(wasm.OpEnd) || code[next+3] != byte(wasm.OpEnd) {
				break
			}
			out.Raw(code[start:head])
			out.Raw(code[head+2 : head+9])
			out.Raw(code[head : head+2])
			out.Raw(code[head+9 : at])
			out.OpIndex(wasm.OpLocalTee, op.Index)
			out.Raw(code[head+4 : head+7])
			out.OpIndex(wasm.OpBrIf, 0)
			start = next + 2
			next = start
			head = -1
			left--
		case wasm.OpBr:
			head = -1
		}
		at = next
	}
	if out.Length() == 0 || ordinal != len(visits) {
		return code
	}
	out.Raw(code[start:])
	return out.Bytes()
}
