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
	if !opts.OptimizeLoops || opts.Unoptimized || opts.Safe || opts.Shrink ||
		len(code) < 50 || int(g.parameterValueCount)+len(g.wasmLocals) >= 127 || !hasRowReset(code) {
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

// Only scan a function if it can contain "row = 0; while (row < ...)".
// The local budget above guarantees single-byte indices in generated code.
// Matches inside immediates are harmless: exchangeColumns still requires
// the complete pair of loops at a decoded instruction boundary.
func hasRowReset(code []byte) bool {
	prefix := []byte{byte(wasm.OpIf), 0x40, byte(wasm.OpI32Const), 0, byte(wasm.OpLocalSet)}
	for len(code) >= len(prefix)+5 {
		at := bytes.Index(code, prefix)
		if at < 0 {
			return false
		}
		code = code[at+len(prefix):]
		if len(code) >= 5 && code[1] == byte(wasm.OpLoop) && code[2] == 0x40 && code[3] == byte(wasm.OpLocalGet) && code[0] == code[4] {
			return true
		}
	}
	return false
}

type matrixLoop struct {
	column, row   uint32
	width, height loopInstruction
	whole         bool
	linear        uint64 // starts of row*width+column terms in a collapsible nest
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
		ops[count] = loopOp(&d, code[end:next])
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
	m := matrixLoop{column: outer[1].Index, row: inner[1].Index, width: outer[2], height: inner[2]}
	if m.row == m.column || !m.invariant(m.width) || !m.invariant(m.height) || p[5].I32 != 0 || p[6].Index != m.row {
		return 0
	}
	// Known short, narrow or empty matrices cannot justify the setup.
	if (m.width.Opcode == wasm.OpI32Const && m.width.I32 < 8) || (m.height.Opcode == wasm.OpI32Const && m.height.I32 < 4) {
		return 0
	}
	body := p[12:tail]
	// A signed start can be negative. Only a fresh column counter
	// or an unsigned comparison guarantees a nonnegative write index.
	zero := at == 0 && m.column >= g.parameterValueCount
	if !m.reduction(body) {
		if (!zero && outer[3].Opcode != wasm.OpI32LtU) || !m.staticStore(body, g) {
			return 0
		}
	}

	put := func(seq []loopInstruction) {
		for _, op := range seq {
			out.Raw(op.raw)
		}
	}
	out.Raw(code[copied:at])
	if zero && m.linear != 0 {
		g.markInterchanged(out.Length())
		m.emitLinear(out, outer, body, p[tail+7:])
		return end
	}
	// Preserve both counters on zero columns. Save any nonzero first
	// column and reuse the guard for a compact bottom test.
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
	g.markInterchanged(out.Length())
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

func (m *matrixLoop) emitLinear(out *wasm.Body, outer, body, step []loopInstruction) {
	// A full static traversal needs no row boundary. Expose a
	// single counted loop to the ordinary SIMD and bulk passes.
	total := m.width.I32 * m.height.I32
	out.Raw(outer[0].raw)
	if m.whole {
		out.Raw(outer[1].raw)
		out.OpI32(wasm.OpI32Const, total)
		// The full cell count can exceed MaxInt32 even for signed dimensions.
		out.Op(wasm.OpI32LtU)
		out.Raw(outer[4].raw)
	}
	for i := 0; i < len(body); {
		if m.linear&(uint64(1)<<i) != 0 {
			out.Raw(outer[1].raw)
			i += 5 // row, width, mul or shift, column, add (or commuted)
		} else {
			out.Raw(body[i].raw)
			i++
		}
	}
	if m.whole {
		for _, op := range step {
			out.Raw(op.raw)
		}
	} else {
		// The static range is nonempty. Keep a single scalar loop
		// for partial batches and streams without a static base.
		for _, op := range step[:3] {
			out.Raw(op.raw)
		}
		out.OpIndex(wasm.OpLocalTee, m.column)
		out.OpI32(wasm.OpI32Const, total)
		out.Op(wasm.OpI32LtU)
		out.OpIndex(wasm.OpBrIf, 0)
		out.Op(wasm.OpEnd)
	}
	// The original final values can be used after the nest.
	out.Raw(m.width.raw)
	out.OpIndex(wasm.OpLocalSet, m.column)
	out.Raw(m.height.raw)
	out.OpIndex(wasm.OpLocalSet, m.row)
}

func (g *generator) markInterchanged(at int) {
	if g.compilation.options.ReportLoop != nil {
		if g.interchangedLoops == nil {
			g.interchangedLoops = make(map[int]bool)
		}
		g.interchangedLoops[at] = true
	}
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
	// Record the start of each complete address without the accumulator.
	end := len(p) - 2
	var indices uint64
	wide := true
	p = p[1:end]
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
		wide = wide && p[n-2].Opcode == wasm.OpI32Const && shift == 2
		indices |= uint64(1) << (end - len(p))
		p = p[n+1:]
		if i == 0 && len(p) == 0 {
			break
		}
		// Two streams must leave exactly one nontrapping binary operation.
		if i == 1 && (len(p) != 1 || p[0].Opcode < wasm.OpI32Add || p[0].Opcode > wasm.OpI32Rotr || !isPureInstruction(p[0].Opcode)) {
			return false
		}
	}
	// The address may wrap but the iteration count must not. Static
	// i32 streams can use the normal SIMD range proof. Keep pointer
	// and narrow loads scalar to avoid duplicating the loop for guards.
	if m.width.Opcode != wasm.OpI32Const || m.height.Opcode != wasm.OpI32Const {
		return true
	}
	cells := uint64(m.width.I32) * uint64(m.height.I32)
	if cells <= uint64(^uint32(0)) {
		m.linear = indices
		m.whole = wide && cells%4 == 0
	}
	return true
}

// A write requires a stronger proof: a unique cell per iteration and no
// possible trap, including in the value expression. heapStart is covered
// by the minimum memory, even before the host grows it.
func (m *matrixLoop) staticStore(p []loopInstruction, g *generator) bool {
	heapStart := g.compilation.heapStart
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
	cells := uint64(m.width.I32) * uint64(m.height.I32)
	if base > heapStart || cells > uint64(heapStart-base)>>shift {
		return false
	}
	// The pure expression must supply just the value, not consume and
	// modify a prefix that happened to look like a matrix address.
	depth := 0
	size := uint32(cells) << shift
	// The nest is limited to 64 instructions. Track each proven index
	// and retain the two counters if the value uses either separately.
	indices := uint64(1)
	flat := true
	value := p[n : len(p)-1]
	// Compound assignments use an unnamed temporary to read the
	// destination cell. Neither the counters nor live locals may change.
	if len(value) >= 3 && value[0].Opcode == wasm.OpLocalTee {
		temp := value[0].Index
		if value[1].Opcode != wasm.OpLocalGet || value[1].Index != temp ||
			!g.compoundAddress(p, temp) || !cellLoad(value[2], shift) {
			return false
		}
		depth++
		value = value[3:]
	}
	for len(value) > 0 {
		// An input must visit exactly the same cell or a disjoint
		// static range. Both spans must fit even before memory grows.
		if len(value) > n && cellLoad(value[n], shift) && m.address(value, shift) == n {
			src := value[n-2]
			if src.Opcode != wasm.OpI32Const {
				return false
			}
			start := uint32(src.I32)
			if start > heapStart-size || (start != base && start < base+size && base < start+size) {
				return false
			}
			depth++
			indices |= uint64(1) << (len(p) - 1 - len(value))
			value = value[n+1:]
			continue
		}
		op := value[0]
		value = value[1:]
		if op.Opcode == wasm.OpLocalGet && (op.Index == m.column || op.Index == m.row) {
			flat = false
		}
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
	if flat && depth == 1 {
		m.linear = indices
		m.whole = size%16 == 0
	}
	return depth == 1
}

// The width must match the byte scale proved by matrixLoop.address.
func cellLoad(op loopInstruction, shift int32) bool {
	if op.Offset != 0 {
		return false
	}
	switch op.Opcode {
	case wasm.OpI32Load8U, wasm.OpI32Load8S:
		return shift == 0
	case wasm.OpI32Load16U, wasm.OpI32Load16S:
		return shift == 1
	case wasm.OpI32Load, wasm.OpF32Load:
		return shift == 2
	case wasm.OpI64Load, wasm.OpF64Load:
		return shift == 3
	}
	return false
}
