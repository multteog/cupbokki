package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Keep the first load exactly where it can trap. A second identical scalar
// read may use its value only in the same straight-line region, with no
// intervening changes to memory or to operands of the address expression.
// This pass is for generated single-threaded bokki code only.
func reuseLoads(code []byte, f *generatedFunction, params int) []byte {
	if !f.containsWhile || params+len(f.locals) >= 127 || len(f.localNames) != params+len(f.locals) {
		return code
	}
	var out wasm.Body
	var slots [4]uint32
	var used [4]bool
	var starts [12]int
	count, previous, end, copied := 0, 0, 0, 0
	for at := 0; at < len(code); {
		op, next, ok := scanLocal(code, at)
		if !ok {
			return code
		}
		switch {
		case op.Opcode >= wasm.OpI32Load && op.Opcode <= wasm.OpF64Load:
			first := at
			// Walk a bounded postfix tree. Raw byte equality is checked only
			// between complete expressions, never inside an immediate.
			need := 1
			for j := count - 1; j >= 0 && j >= count-len(starts); j-- {
				pos := starts[j%len(starts)]
				switch wasm.Opcode(code[pos]) {
				case wasm.OpLocalGet, wasm.OpGlobalGet, wasm.OpI32Const:
					need--
				case wasm.OpI32Add, wasm.OpI32Sub, wasm.OpI32Shl, wasm.OpI32Mul, wasm.OpI32And:
					need++
				default:
					need = -1
				}
				if need <= 0 {
					if need == 0 {
						first = pos
					}
					break
				}
			}
			kind := op.Opcode - wasm.OpI32Load
			if next-first >= 8 && end > 0 && bytes.Equal(code[previous:end], code[first:next]) {
				if !used[kind] {
					index := params + len(f.locals)
					if index >= 127 {
						break
					}
					slots[kind], used[kind] = uint32(index), true
					f.locals = append(f.locals, [...]wasm.ValueType{wasm.I32, wasm.I64, wasm.F32, wasm.F64}[kind])
					f.localNames = append(f.localNames, "")
				}
				if copied == 0 {
					out.Grow(len(code))
				}
				out.Raw(code[copied:end])
				out.OpIndex(wasm.OpLocalTee, slots[kind])
				out.Raw(code[end:first])
				out.OpIndex(wasm.OpLocalGet, slots[kind])
				copied, end = next, 0
			} else {
				previous, end = first, next
			}
			count = 0
		case isPureInstruction(op.Opcode):
			starts[count%len(starts)] = at
			count++
		default:
			count, end = 0, 0
		}
		at = next
	}
	if copied == 0 {
		return code
	}
	out.Raw(code[copied:])
	return out.Bytes()
}
