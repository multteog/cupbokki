package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// These rewrites target frequent short loops. Requiring long average
// trips would exclude searches terminated by a data-dependent exit.
func optimizeIndirect(code []byte, visits []loopVisit) []byte {
	var peak uint64
	for _, v := range visits {
		peak = max(peak, v.headers)
	}
	if peak < 4096 {
		return code
	}
	if bytes.Count(code, []byte{byte(wasm.OpI32Mul), byte(wasm.OpI32Const), 2, byte(wasm.OpI32Shl)}) >= 3 {
		code, _ = finishBody(code, true, foldScales)
	}
	var out wasm.Body
	start, prev := 0, -1
	sinkBudget := 4
	// A final failed guard counts once per entry. Fewer than two
	// header visits on average implies some entries do no work.
	ordinal := 0
	checkedLayout, matchingLayout := false, false
	short := func() bool {
		if ordinal >= len(visits) || visits[ordinal].headers < 4096 || visits[ordinal].headers/2 >= visits[ordinal].entries {
			return false
		}
		if !checkedLayout {
			checkedLayout = true
			count := 0
			for pos := 0; pos < len(code); {
				d, end, ok := scanLocal(code, pos)
				if !ok {
					return false
				}
				if d.Opcode == wasm.OpLoop {
					count++
				}
				pos = end
			}
			matchingLayout = count == len(visits)
		}
		return matchingLayout
	}
	for at := 0; at < len(code); {
		op, next, ok := scanLocal(code, at)
		if !ok {
			return code
		}
		switch op.Opcode {
		case wasm.OpLocalGet:
			if end := compactLane(&out, code, start, at); end != 0 {
				start, next = end, end
			}
		case wasm.OpI32Const:
			if !short() {
				break
			}
			if end := shortcutExit(&out, code, start, at); end != 0 {
				start, next = end, end
				ordinal++
			}
		case wasm.OpLoop:
			ordinal++
			if prev >= 0 && code[prev] == byte(wasm.OpBlock) && at-prev == 2 && code[prev+1] == 0x40 {
				if end := rotateSearch(&out, code, start, at); end != 0 {
					start, next = end, end
				}
			}
		}
		vector := op.Opcode == wasm.OpV128Const && next-at == 18
		zero := op.Opcode == wasm.OpI32Const && bytes.HasPrefix(code[at:], []byte{byte(wasm.OpI32Const), 0, 0xfd, byte(wasm.OpI32x4Splat & 255)})
		if (vector || zero) && short() && sinkBudget > 0 {
			sinkBudget--
			if end, skipped := sinkVector(&out, code, start, at); end != 0 {
				ordinal += skipped
				start, next = end, end
			}
		}
		prev, at = at, next
	}
	if start == 0 {
		return code
	}
	out.Raw(code[start:])
	return out.Bytes()
}

// Move the empty check before a descending search, preserving every
// early exit and the original order of the dependent stores.
func rotateSearch(out *wasm.Body, code []byte, start, at int) int {
	p := code[at:]
	if len(p) < 20 || p[1] != 0x40 || p[2] != byte(wasm.OpLocalGet) || p[3] >= 128 || !bytes.Equal(p[4:7], []byte{byte(wasm.OpI32Eqz), byte(wasm.OpBrIf), 1}) {
		return 0
	}
	i := p[3]
	stores := 0
	for pos := 7; pos < 128 && pos < len(p); {
		op, next, ok := scanLocal(p, pos)
		if !ok {
			return 0
		}
		switch op.Opcode {
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf, wasm.OpElse, wasm.OpEnd, wasm.OpBrTable, wasm.OpBr:
			return 0
		case wasm.OpBrIf:
			if op.Index == 0 {
				return 0
			}
		case wasm.OpI32Store, wasm.OpF32Store:
			stores++
		case wasm.OpLocalSet:
			if stores >= 2 && bytes.HasPrefix(p[pos:], []byte{byte(wasm.OpLocalSet), i, byte(wasm.OpBr), 0, byte(wasm.OpEnd)}) {
				out.Raw(code[start:at])
				out.Raw(p[2:5])
				out.OpIndex(wasm.OpBrIf, 0)
				out.Raw(p[:2])
				out.Raw(p[7:pos])
				out.OpIndex(wasm.OpLocalTee, uint32(i))
				out.OpIndex(wasm.OpBrIf, 0)
				return at + pos + 4
			}
		}
		pos = next
	}
	return 0
}

// Sink a pure SIMD lane construction below a counted-loop guard.
// Only a private temporary whose reads are all inside the loop may
// disappear on the zero-trip path.
func sinkVector(out *wasm.Body, code []byte, start, at int) (int, int) {
	p := code[at:]
	n := 18
	if p[0] == byte(wasm.OpI32Const) {
		n = 4
	}
	head := n
	for n-head < 20 && n+5 <= len(p) && p[n] == byte(wasm.OpLocalGet) && p[n+1] < 128 && p[n+2] == 0xfd && p[n+3] == byte(wasm.OpI32x4ReplaceLane&255) && p[n+4] < 4 {
		n += 5
	}
	// The extra loop guard and branch layout cost more than skipping
	// a cheap one- or two-lane initializer in short scans.
	if n-head < 15 || len(p) < n+16 || p[n] != byte(wasm.OpLocalSet) || p[n+1] >= 128 {
		return 0, 0
	}
	tmp := p[n+1]
	h := n + 2
	q := p[h:]
	if q[0] != byte(wasm.OpLoop) || q[1] != 0x40 || q[2] != byte(wasm.OpLocalGet) || q[3] >= 128 || !bytes.Equal(q[4:8], []byte{byte(wasm.OpI32Const), 1, byte(wasm.OpI32Add), byte(wasm.OpLocalGet)}) || q[8] >= 128 || !bytes.Equal(q[9:12], []byte{byte(wasm.OpI32LtU), byte(wasm.OpIf), 0x40}) {
		return 0, 0
	}
	depth, skipped := 0, 1
	for pos := 12; pos < 512 && pos < len(q); {
		op, next, ok := scanLocal(q, pos)
		if !ok {
			return 0, 0
		}
		switch op.Opcode {
		case wasm.OpBlock, wasm.OpLoop, wasm.OpIf:
			depth++
			if op.Opcode == wasm.OpLoop {
				skipped++
			}
		case wasm.OpEnd:
			depth--
			if depth < 0 {
				return 0, 0
			}
		case wasm.OpElse:
			if depth == 0 {
				return 0, 0
			}
		case wasm.OpBr, wasm.OpBrIf:
			if int(op.Index) >= depth {
				return 0, 0
			}
		case wasm.OpBrTable:
			return 0, 0
		case wasm.OpLocalSet:
			if depth == 0 && bytes.HasPrefix(q[pos:], []byte{byte(wasm.OpLocalSet), q[3], byte(wasm.OpBr), 1, byte(wasm.OpEnd), byte(wasm.OpEnd)}) {
				end := at + h + pos + 6
				for j := 0; j < len(code); {
					d, k, ok := scanLocal(code, j)
					if !ok || d.Opcode == wasm.OpLocalGet && d.Index == uint32(tmp) && (j < at+h+12 || j >= end) {
						return 0, 0
					}
					j = k
				}
				out.Raw(code[start:at])
				out.Raw(q[2:12])
				out.Raw(p[:h])
				out.Raw(q[:2])
				emitCandidatePairs(out, q[12:pos], q[3], q[8])
				out.OpIndex(wasm.OpLocalTee, uint32(q[3]))
				out.Raw(q[4:10])
				out.OpIndex(wasm.OpBrIf, 0)
				out.Raw(q[pos+4 : pos+6])
				return end, skipped
			}
		}
		pos = next
	}
	return 0, 0
}

// A flag guarding the back edge of a search can be bypassed when
// the success path always continues the enclosing loop.
func shortcutExit(out *wasm.Body, code []byte, start, at int) int {
	p := code[at:]
	if len(p) < 26 || p[1] != 0 || p[2] != byte(wasm.OpLocalSet) || p[3] >= 128 || !bytes.Equal(p[4:8], []byte{byte(wasm.OpBlock), 0x40, byte(wasm.OpLoop), 0x40}) {
		return 0
	}
	flag := p[3]
	depth := 0
	for j := 8; j < len(p) && j < 120; {
		op, next, ok := scanLocal(p, j)
		if !ok {
			return 0
		}
		if depth == 1 && bytes.HasPrefix(p[j:], []byte{byte(wasm.OpI32Const), 1, byte(wasm.OpLocalSet), flag,
			byte(wasm.OpBr), 2, byte(wasm.OpEnd), byte(wasm.OpBr), 0, byte(wasm.OpEnd), byte(wasm.OpEnd),
			byte(wasm.OpLocalGet), flag, byte(wasm.OpI32Eqz), byte(wasm.OpBrIf), 1, byte(wasm.OpBr), 0}) {
			out.Raw(code[start : at+j+4])
			out.OpIndex(wasm.OpBr, 3)
			out.Raw(p[j+6 : j+11])
			out.OpIndex(wasm.OpBr, 1)
			return at + j + 18
		}
		switch op.Opcode {
		case wasm.OpLoop, wasm.OpBlock, wasm.OpBrTable, wasm.OpElse, wasm.OpBr:
			return 0
		case wasm.OpIf:
			depth++
		case wasm.OpEnd:
			depth--
			if depth < 0 {
				return 0
			}
		case wasm.OpLocalSet, wasm.OpLocalTee:
			if op.Index == uint32(flag) {
				return 0
			}
		}
		j = next
	}
	return 0
}

// A lane in [0,3] multiplied by 0x04040404 broadcasts its byte
// displacement. Adding 0x03020100 cannot carry between bytes.
func compactLane(out *wasm.Body, code []byte, start, at int) int {
	p := code[at:]
	if len(p) < 35 || p[1] >= 128 || !bytes.Equal(p[2:11], []byte{byte(wasm.OpI32Const), 3, byte(wasm.OpI32And), byte(wasm.OpI32Const), 2, byte(wasm.OpI32Shl), 0xfd, 0xf, 0xfd}) || p[11] != 12 ||
		!bytes.Equal(p[12:28], []byte{0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3}) ||
		!bytes.Equal(p[28:32], []byte{0xfd, 0x6e, 0xfd, 14}) || p[32] != 0xfd || p[33] != byte(wasm.OpF32x4ExtractLane&255) || p[34] != 0 {
		return 0
	}
	out.Raw(code[start : at+5])
	out.OpI32(wasm.OpI32Const, 0x04040404)
	out.Op(wasm.OpI32Mul)
	out.OpI32(wasm.OpI32Const, 0x03020100)
	out.Op(wasm.OpI32Add)
	out.Op(wasm.OpI32x4Splat)
	return at + 30
}

// The outer guard proves i+1 < limit. When a nested scan starts at
// j=i+1, enter it directly. Continue edges target a block ending just
// before the next test, keeping all candidate loads in source order.
func emitCandidatePairs(out *wasm.Body, body []byte, i, limit byte) {
	for pos := 0; pos+16 < len(body); {
		op, next, ok := scanLocal(body, pos)
		if !ok || op.Opcode == wasm.OpLoop || op.Opcode == wasm.OpIf || op.Opcode == wasm.OpBlock || (op.Opcode == wasm.OpLocalSet || op.Opcode == wasm.OpLocalTee) && (op.Index == uint32(i) || op.Index == uint32(limit)) {
			break
		}
		p := body[pos:]
		j := p[6]
		if j < 128 && j != limit && bytes.Equal(p[:16], []byte{byte(wasm.OpLocalGet), i, byte(wasm.OpI32Const), 1, byte(wasm.OpI32Add), byte(wasm.OpLocalSet), j, byte(wasm.OpLoop), 0x40, byte(wasm.OpLocalGet), j, byte(wasm.OpLocalGet), limit, byte(wasm.OpI32LtU), byte(wasm.OpIf), 0x40}) {
			if end := emitInnerScan(out, body[:pos], p); end != 0 {
				out.Raw(p[end:])
				return
			}
			break
		}
		pos = next
	}
	out.Raw(body)
}

func emitInnerScan(out *wasm.Body, prefix, p []byte) int {
	var edges []int
	for at := 16; at < len(p); {
		op, next, ok := scanLocal(p, at)
		if !ok {
			return 0
		}
		switch op.Opcode {
		case wasm.OpLoop, wasm.OpBlock, wasm.OpIf, wasm.OpElse, wasm.OpEnd, wasm.OpBrTable:
			return 0
		case wasm.OpBrIf:
			if op.Index != 1 || next != at+2 {
				return 0
			}
			edges = append(edges, at)
		case wasm.OpBr:
			if !bytes.HasPrefix(p[at:], []byte{byte(wasm.OpBr), 1, byte(wasm.OpEnd), byte(wasm.OpEnd)}) {
				return 0
			}
			out.Raw(prefix)
			out.Raw(p[:9])
			start := 16
			if len(edges) > 0 {
				out.Raw([]byte{byte(wasm.OpBlock), 0x40})
				for _, edge := range edges {
					out.Raw(p[start:edge])
					out.OpIndex(wasm.OpBrIf, 0)
					start = edge + 2
				}
			}
			out.Raw(p[start:at])
			if len(edges) > 0 {
				out.Op(wasm.OpEnd)
			}
			out.Raw(p[9:14])
			out.OpIndex(wasm.OpBrIf, 0)
			out.Op(wasm.OpEnd)
			return at + 4
		}
		at = next
	}
	return 0
}
