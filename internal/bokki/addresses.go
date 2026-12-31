package bokki

import (
	"bytes"
	"github.com/multteog/cupbokki/internal/wasm"
)

// Cache base+(index<<scale) across field accesses in a straight-line
// region. Only reuse arithmetic, never loaded values. Stores and calls
// cannot change Wasm locals, so they do not invalidate this address.
func shareAddresses(code []byte, f *generatedFunction, params int) []byte {
	const width = 8
	n := params + len(f.locals)
	if n >= 127 || len(f.localNames) != n || bytes.Count(code, []byte{byte(wasm.OpI32Shl), byte(wasm.OpI32Add)}) < 3 {
		return code
	}
	var out wasm.Body
	var key []byte
	first, second, start := 0, -1, 0
	emit := func(pos int) {
		out.Raw(code[start:pos])
		out.OpIndex(wasm.OpLocalGet, uint32(n))
		start = pos + width
	}
	for at := 0; at < len(code); {
		op, next, ok := scanLocal(code, at)
		if !ok {
			return code
		}
		switch op.Opcode {
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpEnd, wasm.OpBr, wasm.OpBrIf, wasm.OpBrTable, wasm.OpReturn, wasm.OpUnreachable:
			key = nil
		case wasm.OpLocalSet, wasm.OpLocalTee:
			if key != nil && (op.Index == uint32(key[1]) || op.Index == uint32(key[3])) {
				key = nil
			}
		case wasm.OpLocalGet:
			p := code[at:]
			if len(p) < width || p[1] >= 128 || p[2] != byte(wasm.OpLocalGet) || p[3] >= 128 || p[4] != byte(wasm.OpI32Const) || p[5] >= 32 || p[6] != byte(wasm.OpI32Shl) || p[7] != byte(wasm.OpI32Add) {
				break
			}
			next = at + width
			switch {
			case !bytes.Equal(key, p[:width]):
				key, first, second = p[:width], at, -1
			case second < 0:
				second = at
			default:
				if first >= 0 {
					out.Raw(code[start : first+width])
					out.OpIndex(wasm.OpLocalTee, uint32(n))
					start = first + width
					emit(second)
					first = -1
				}
				emit(at)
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
