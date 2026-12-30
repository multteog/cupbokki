package bokki

import (
	"bytes"

	"github.com/multteog/cupbokki/internal/wasm"
)

// orderForLocality interchanges perfect column/row loops to give the inner
// loop unit-stride accesses. Before LICM the complete row * width + column
// tree is still visible. Do not speculate through calls, branches, trapping
// arithmetic, unknown writes or floating-point reductions.
func (g *generator) orderForLocality(code []byte) []byte {
	opts := g.compilation.options
	// Cheap prefilter only. Real matches start on instruction boundaries.
	reset := []byte{byte(wasm.OpIf), 0x40, byte(wasm.OpI32Const), 0, byte(wasm.OpLocalSet)}
	if !opts.OptimizeLoops || opts.Unoptimized || opts.Safe || opts.Shrink ||
		len(code) < 50 || !bytes.Contains(code, reset) {
		return code
	}
	var out wasm.Body
	copied, budget := 0, 4
	for at := 0; at < len(code) && budget > 0; {
		op, next, ok := scanLocal(code, at)
		if !ok {
			break
		}
		if op.Opcode == wasm.OpLoop && next < len(code) && code[next] == byte(wasm.OpLocalGet) {
			if int(g.parameterValueCount)+len(g.wasmLocals) >= 127 {
				break
			}
			if end := g.exchangeColumns(&out, code, at, copied); end > 0 {
				copied, next = end, end
				budget--
			}
		}
		at = next
	}
	if copied == 0 {
		return code
	}
	out.Raw(code[copied:])
	return out.Bytes()
}

type matrixLoop struct {
	column, row   uint32
	width, height loopInstruction
}

func (m *matrixLoop) invariant(op loopInstruction) bool {
	return op.Opcode == wasm.OpI32Const || (op.Opcode == wasm.OpLocalGet && op.Index != m.column && op.Index != m.row)
}

// Decode from a real instruction boundary. The two exact headers and
// back edges delimit a single statement with no unexamined side exits.
func (g *generator) exchangeColumns(out *wasm.Body, code []byte, at, copied int) int {
	var ops [64]loopInstruction
	end := at
	count := 0
	want := len(ops)
	for count < want && end < len(code) {
		d, next, ok := wasm.Decode(code, end)
		if !ok {
			return 0
		}
		ops[count] = loopInstruction{d, code[end:next]}
		end = next
		count++
		if count == 8 && !hasOpcodes(ops[4:8], wasm.OpIf, wasm.OpI32Const, wasm.OpLocalSet, wasm.OpLoop) {
			return 0
		}
		if d.Opcode == wasm.OpBr && want == len(ops) {
			want = count + 9
			if want > len(ops) {
				return 0
			}
		}
	}
	if count != want || count < 30 {
		return 0
	}
	p := ops[:count]
	outer, inner := p[:5], p[7:12]
	tail := count - 14
	valid := func(h, step []loopInstruction) bool {
		return h[0].Opcode == wasm.OpLoop && h[1].Opcode == wasm.OpLocalGet &&
			(h[3].Opcode == wasm.OpI32LtU || h[3].Opcode == wasm.OpI32LtS) && h[4].Opcode == wasm.OpIf &&
			hasOpcodes(step, wasm.OpLocalGet, wasm.OpI32Const, wasm.OpI32Add, wasm.OpLocalSet, wasm.OpBr, wasm.OpEnd, wasm.OpEnd) &&
			step[0].Index == h[1].Index && step[1].I32 == 1 && step[3].Index == h[1].Index && step[4].Index == 1
	}
	if !valid(outer, p[tail+7:]) || !valid(inner, p[tail:tail+7]) {
		return 0
	}
	m := matrixLoop{outer[1].Index, inner[1].Index, outer[2], inner[2]}
	if m.row == m.column || !m.invariant(m.width) || !m.invariant(m.height) || p[5].I32 != 0 || p[6].Index != m.row {
		return 0
	}
	// Known short, narrow or empty matrices cannot justify the setup.
	if (m.width.Opcode == wasm.OpI32Const && m.width.I32 < 8) || (m.height.Opcode == wasm.OpI32Const && m.height.I32 < 4) {
		return 0
	}
	body := p[12:tail]
	if !m.reduction(body) && !(outer[3].Opcode == wasm.OpI32LtU && m.staticStore(body, g.compilation.heapStart)) {
		return 0
	}

	// The outer guard leaves both counters untouched on zero columns.
	// Save even a nonzero first column, reset it once per row, and reuse
	// the guard's proof of a nonempty row for a compact bottom test.
	put := func(seq []loopInstruction) {
		for _, op := range seq {
			out.Raw(op.raw)
		}
	}
	out.Raw(code[copied:at])
	// At function entry all non-parameter locals are known zero. Fixed
	// bounds surviving the cost check are positive for both comparisons.
	zero := at == 0 && m.column >= g.parameterValueCount
	guard := !zero || m.width.Opcode != wasm.OpI32Const
	var first uint32
	switch {
	case !zero:
		first = g.newLocal(wasm.I32, "")
		out.Raw(outer[1].raw)
		out.OpIndex(wasm.OpLocalTee, first)
		put(outer[2:])
	case guard && outer[3].Opcode == wasm.OpI32LtU:
		out.Raw(m.width.raw)
		out.Raw(outer[4].raw)
	case guard:
		put(outer[1:])
	}
	if at != 0 || m.row < g.parameterValueCount {
		put(p[5:7])
	}
	put(inner)
	if zero {
		out.OpI32(wasm.OpI32Const, 0)
	} else {
		out.OpIndex(wasm.OpLocalGet, first)
	}
	out.OpIndex(wasm.OpLocalSet, m.column)
	if g.compilation.options.ReportLoop != nil {
		if g.interchangedLoops == nil {
			g.interchangedLoops = make(map[int]bool)
		}
		g.interchangedLoops[out.Length()] = true
	}
	out.Raw(outer[0].raw)
	put(body)
	put(p[tail+7 : tail+10])
	out.OpIndex(wasm.OpLocalTee, m.column)
	put(outer[2:4])
	out.OpIndex(wasm.OpBrIf, 0)
	out.Op(wasm.OpEnd)
	put(p[tail : tail+7])
	// When there are zero rows the original still finishes the columns.
	if m.height.Opcode != wasm.OpI32Const {
		out.Raw(m.width.raw)
		out.OpIndex(wasm.OpLocalSet, m.column)
	}
	if guard {
		out.Op(wasm.OpEnd)
	}
	return end
}

// Match the complete element address, including the byte scale. Permit
// the common commutations of multiplication and addition and the shift
// used for a power-of-two row width.
func (m *matrixLoop) address(p []loopInstruction, shift int32) int {
	n := 7
	if shift != 0 {
		n = 9
	}
	if len(p) < n || p[4].Opcode != wasm.OpI32Add || p[n-1].Opcode != wasm.OpI32Add {
		return 0
	}
	if shift != 0 && (p[5].Opcode != wasm.OpI32Const || p[5].I32 != shift || p[6].Opcode != wasm.OpI32Shl) {
		return 0
	}
	column, term := p[3], p[:3]
	if p[0].Opcode == wasm.OpLocalGet && p[0].Index == m.column {
		column, term = p[0], p[1:4]
	}
	if column.Opcode != wasm.OpLocalGet || column.Index != m.column {
		return 0
	}
	row, width := term[0], term[1]
	if term[2].Opcode == wasm.OpI32Mul && term[1].Opcode == wasm.OpLocalGet && term[1].Index == m.row {
		row, width = width, row
	}
	if row.Opcode != wasm.OpLocalGet || row.Index != m.row {
		return 0
	}
	switch term[2].Opcode {
	case wasm.OpI32Mul:
		if !bytes.Equal(width.raw, m.width.raw) {
			return 0
		}
	case wasm.OpI32Shl:
		if width.Opcode != wasm.OpI32Const || m.width.Opcode != wasm.OpI32Const || uint32(1)<<(uint32(width.I32)&31) != uint32(m.width.I32) {
			return 0
		}
	default:
		return 0
	}
	base := p[n-2]
	if !m.invariant(base) && base.Opcode != wasm.OpGlobalGet {
		return 0
	}
	return n
}

// One or two integer streams are read-only. They may overlap and their
// addresses may wrap. Each load sees the same bytes for the same (x,y).
// A failing access can only trap before leaving the nest, with no stores,
// calls or other observable changes in the intervening iterations.
func (m *matrixLoop) reduction(p []loopInstruction) bool {
	if len(p) < 11 || p[0].Opcode != wasm.OpLocalGet || p[len(p)-1].Opcode != wasm.OpLocalSet || p[0].Index != p[len(p)-1].Index {
		return false
	}
	acc := p[0].Index
	if !m.invariant(p[0]) || (m.width.Opcode == wasm.OpLocalGet && m.width.Index == acc) || (m.height.Opcode == wasm.OpLocalGet && m.height.Index == acc) {
		return false
	}
	switch p[len(p)-2].Opcode {
	case wasm.OpI32Add, wasm.OpI32Mul, wasm.OpI32And, wasm.OpI32Or, wasm.OpI32Xor:
	default:
		return false
	}
	p = p[1 : len(p)-2]
	for i := 0; i < 2; i++ {
		if len(p) < 8 {
			return false
		}
		n, shift := 7, int32(0)
		if p[7].Opcode != wasm.OpI32Load8U && p[7].Opcode != wasm.OpI32Load8S {
			if len(p) < 10 {
				return false
			}
			n = 9
			switch p[n].Opcode {
			case wasm.OpI32Load:
				shift = 2
			case wasm.OpI32Load16S, wasm.OpI32Load16U:
				shift = 1
			default:
				return false
			}
		}
		if m.address(p, shift) != n || (p[n-2].Opcode == wasm.OpLocalGet && p[n-2].Index == acc) {
			return false
		}
		p = p[n+1:]
		if i == 0 && len(p) == 0 {
			return true
		}
	}
	return len(p) == 1 && p[0].Opcode >= wasm.OpI32Add && p[0].Opcode <= wasm.OpI32Rotr && isPureInstruction(p[0].Opcode)
}

// A write requires a stronger proof: a unique cell per iteration and no
// possible trap, including in the value expression. heapStart is covered
// by the minimum memory, even before the host grows it.
func (m *matrixLoop) staticStore(p []loopInstruction, heapStart uint32) bool {
	if len(p) < 9 || m.width.Opcode != wasm.OpI32Const || m.height.Opcode != wasm.OpI32Const {
		return false
	}
	store := p[len(p)-1]
	var shift int32
	switch store.Opcode {
	case wasm.OpI32Store8:
		shift = 0
	case wasm.OpI32Store16:
		shift = 1
	case wasm.OpI32Store, wasm.OpF32Store:
		shift = 2
	case wasm.OpI64Store, wasm.OpF64Store:
		shift = 3
	default:
		return false
	}
	n := m.address(p, shift)
	if n == 0 || n+1 >= len(p) || p[n-2].Opcode != wasm.OpI32Const || store.Offset != 0 {
		return false
	}
	base := uint32(p[n-2].I32)
	if base > heapStart || uint64(m.width.I32)*uint64(m.height.I32) > uint64(heapStart-base)>>shift {
		return false
	}
	// The pure expression must supply just the value, not consume and
	// modify a prefix that happened to look like a matrix address.
	depth := 0
	for _, op := range p[n : len(p)-1] {
		if !isPureInstruction(op.Opcode) {
			return false
		}
		switch op.Opcode {
		case wasm.OpLocalGet, wasm.OpGlobalGet, wasm.OpI32Const, wasm.OpI64Const, wasm.OpF32Const, wasm.OpF64Const:
			depth++
		default:
			sig := op.Instruction
			if sig == nil || !sig.HasSignature || len(sig.Parameters) > depth || len(sig.Results) != 1 {
				return false
			}
			depth += 1 - len(sig.Parameters)
		}
	}
	return depth == 1
}
