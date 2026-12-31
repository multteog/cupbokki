package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// Recognize a unit-stride equality scan. The original loop remains
// authoritative at a mismatch, at a page edge and for the scalar tail.
// All matched instructions have canonical single-byte immediates.
func scanPrefix(p []byte) []byte {
	if len(p) < 9 || !bytes.Equal(p[:2], []byte{byte(wasm.OpLoop), 0x40}) ||
		p[2] != byte(wasm.OpLocalGet) || p[3] >= 128 ||
		p[4] != byte(wasm.OpLocalGet) || p[5] >= 128 || p[3] == p[5] ||
		!bytes.Equal(p[6:9], []byte{byte(wasm.OpI32LtU), byte(wasm.OpIf), 0x40}) {
		return nil
	}
	i := p[3]
	rest := p[9:]
	// base + ((offset + i) << 2), or base + (i << 2).
	address := func() []byte {
		b := rest
		// Local compaction can leave the base on either side of add.
		if len(b) >= 11 && bytes.HasPrefix(b, []byte{byte(wasm.OpLocalGet), i, byte(wasm.OpI32Const), 2, byte(wasm.OpI32Shl)}) &&
			(b[5] == byte(wasm.OpLocalGet) || b[5] == byte(wasm.OpGlobalGet)) && b[6] < 128 &&
			(b[5] != byte(wasm.OpLocalGet) || b[6] != i) && b[7] == byte(wasm.OpI32Add) &&
			b[8] == byte(wasm.OpI32Load) && b[9] <= 2 && b[10] == 0 {
			rest = b[11:]
			return b[:8]
		}
		if len(b) < 11 || (b[0] != byte(wasm.OpLocalGet) && b[0] != byte(wasm.OpGlobalGet)) ||
			b[1] >= 128 || b[0] == byte(wasm.OpLocalGet) && b[1] == i || b[2] != byte(wasm.OpLocalGet) || b[3] >= 128 {
			return nil
		}
		n := 4
		if b[3] != i {
			if len(b) < 14 || !bytes.Equal(b[4:7], []byte{byte(wasm.OpLocalGet), i, byte(wasm.OpI32Add)}) {
				return nil
			}
			n += 3
		}
		if !bytes.Equal(b[n:n+5], []byte{byte(wasm.OpI32Const), 2, byte(wasm.OpI32Shl), byte(wasm.OpI32Add), byte(wasm.OpI32Load)}) || b[n+5] > 2 || b[n+6] != 0 {
			return nil
		}
		rest = b[n+7:]
		return b[:n+4]
	}
	a := address()
	if a == nil {
		return nil
	}
	b := address()
	var scalar []byte
	if b == nil {
		if len(rest) < 2 || rest[0] != byte(wasm.OpLocalGet) || rest[1] >= 128 || rest[1] == i {
			return nil
		}
		scalar, rest = rest[:2], rest[2:]
	}
	if !bytes.HasPrefix(rest, []byte{byte(wasm.OpI32Eq), byte(wasm.OpIf), 0x40,
		byte(wasm.OpLocalGet), i, byte(wasm.OpI32Const), 1, byte(wasm.OpI32Add), byte(wasm.OpLocalSet), i,
		byte(wasm.OpBr), 2, byte(wasm.OpEnd), byte(wasm.OpEnd), byte(wasm.OpEnd)}) {
		return nil
	}
	var out wasm.Body
	out.Raw(p[2:9]) // i < limit, guarding unsigned subtraction below
	out.Raw(p[:2])
	out.Raw(p[4:6])
	out.Raw(p[2:4])
	out.Op(wasm.OpI32Sub)
	out.OpI32(wasm.OpI32Const, 4)
	out.Op(wasm.OpI32LtU)
	out.OpIndex(wasm.OpBrIf, 1)
	load := func(addr []byte) {
		// A scalar access may trap or cause the loop to stop. Never
		// speculate a later word across a 64 KiB page or 32-bit wrap.
		out.Raw(addr)
		out.OpI32(wasm.OpI32Const, 65535)
		out.Op(wasm.OpI32And)
		out.OpI32(wasm.OpI32Const, 65520)
		out.Op(wasm.OpI32GtU)
		out.OpIndex(wasm.OpBrIf, 1)
		out.Raw(addr)
		out.OpMemory(wasm.OpV128Load, 0, 0)
	}
	load(a)
	if b != nil {
		load(b)
	} else {
		out.Raw(scalar)
		out.Op(wasm.OpI32x4Splat)
	}
	out.Op(wasm.OpV128Xor)
	out.Op(wasm.OpV128AnyTrue)
	out.OpIndex(wasm.OpBrIf, 1)
	out.Raw(p[2:4])
	out.OpI32(wasm.OpI32Const, 4)
	out.Op(wasm.OpI32Add)
	out.OpIndex(wasm.OpLocalSet, uint32(i))
	out.OpIndex(wasm.OpBr, 0)
	out.Op(wasm.OpEnd)
	out.Op(wasm.OpEnd)
	return out.Bytes()
}
