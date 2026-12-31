package bokki

import (
	"bytes"
	"math"

	"github.com/multteog/cupbokki/internal/binary"

	"github.com/multteog/cupbokki/internal/wasm"
)

// The optimizations of this file only make the module smaller; none changes what a program
// computes. Options.Unoptimized turns all of them off.

// wholeNumber gives the 32 bit integer a real is equal to, when it is one. Negative zero,
// NaN and the infinities are none.
func wholeNumber(real float64) (int32, bool) {
	isInRange := real >= math.MinInt32 && real <= math.MaxInt32
	if !isInRange {
		return 0, false
	}
	whole := int32(real)
	isSame := math.Float64bits(float64(whole)) == math.Float64bits(real)
	return whole, isSame
}

// emitDouble writes an f64 constant in a compact form: a whole number as an integer that is
// converted, a number an f32 holds exactly as an f32 that is promoted. Both conversions are
// exact, so the value has the same bits; NaN is never promoted, because that may change its bits.
//
// Only shrink mode adds conversions inside loops. Engines that don't fold the
// conversion would otherwise repeat it in every iteration.
func (generator *generator) emitDouble(bits uint64) {
	real := math.Float64frombits(bits)
	options := &generator.compilation.options
	if options.Unoptimized || (generator.loopDepth > 0 && !options.Shrink) {
		generator.body.OpF64(wasm.OpF64Const, bits)
		return
	}
	if whole, isWhole := wholeNumber(real); isWhole {
		generator.body.OpI32(wasm.OpI32Const, whole)
		generator.body.Op(wasm.OpF64ConvertI32S)
		return
	}
	narrow := float32(real)
	isExactSingle := real == real && math.Float64bits(float64(narrow)) == bits
	if isExactSingle {
		generator.body.OpF32(wasm.OpF32Const, math.Float32bits(narrow))
		generator.body.Op(wasm.OpF64PromoteF32)
		return
	}
	generator.body.OpF64(wasm.OpF64Const, bits)
}

// storesOnlyZero tells whether the code written since start does nothing but store zero in
// count neighbouring locals beginning at first: constants, the conversions and the cuts to a
// small integer that keep a zero, and one local.set for each of the locals.
func (generator *generator) storesOnlyZero(start int, first uint32, count int) bool {
	code := generator.body.Bytes()
	var isZeroOnStack []bool
	stored := 0
	for offset := start; offset < len(code); {
		decoded, next, isWellFormed := wasm.Decode(code, offset)
		if !isWellFormed {
			return false
		}
		offset = next
		depth := len(isZeroOnStack)
		switch decoded.Opcode {
		case wasm.OpI32Const:
			isZeroOnStack = append(isZeroOnStack, decoded.I32 == 0)
		case wasm.OpI64Const:
			isZeroOnStack = append(isZeroOnStack, decoded.I64 == 0)
		case wasm.OpF32Const:
			isZeroOnStack = append(isZeroOnStack, decoded.F32Bits == 0)
		case wasm.OpF64Const:
			isZeroOnStack = append(isZeroOnStack, decoded.F64Bits == 0)
		case wasm.OpF32ConvertI32S, wasm.OpF64ConvertI32S, wasm.OpF64PromoteF32, wasm.OpI32Extend8S, wasm.OpI32Extend16S:
			if depth < 1 {
				return false
			}
		case wasm.OpI32And:
			if depth < 2 {
				return false
			}
			isZeroOnStack[depth-2] = isZeroOnStack[depth-2] || isZeroOnStack[depth-1]
			isZeroOnStack = isZeroOnStack[:depth-1]
		case wasm.OpLocalSet:
			isOwnLocal := decoded.Index >= first && decoded.Index < first+uint32(count)
			if depth < 1 || !isZeroOnStack[depth-1] || !isOwnLocal {
				return false
			}
			isZeroOnStack = isZeroOnStack[:depth-1]
			stored++
		default:
			return false
		}
	}
	return len(isZeroOnStack) == 0 && stored == count
}

// Keep common shift prefixes available to shareShifts in size builds.
// Combine multiplication with a following shift only after inlining: a
// scaled address may already be folded into the load by the runtime.
type scaleMode uint8

const (
	deferShifts scaleMode = iota
	foldShifts
	foldScales
)

// finishBody measures the cost for inlining while folding adjacent
// local.set/get pairs, SIMD memory accesses and consecutive constant shifts. A branch cannot enter
// the middle of the pair.
// Copy whole runs between matches so an unchanged body needs no writes.
func finishBody(code []byte, optimize bool, mode scaleMode) ([]byte, int) {
	const simdPrefix = 0xfd
	hasWork := optimize && (bytes.IndexByte(code, byte(wasm.OpLocalSet)) >= 0 ||
		(mode != deferShifts && bytes.IndexByte(code, byte(wasm.OpI32Shl)) >= 0))
	if !hasWork && bytes.IndexByte(code, simdPrefix) < 0 {
		return code, len(code)
	}
	var setIndex, source uint32
	var previous localInstruction
	previousAt := 0
	setAt := -1
	start, written, discount := 0, 0, 0
	for at := 0; at < len(code); {
		op, next, ok := scanLocal(code, at)
		if !ok {
			return code, len(code)
		}
		if op.Opcode == wasm.OpLocalGet && setAt >= 0 && (setIndex == op.Index || source == op.Index) {
			code[setAt] = byte(wasm.OpLocalTee)
			written += copy(code[written:], code[start:at])
			start = next
		}
		setAt = -1
		switch op.Opcode {
		case wasm.OpLocalSet:
			if optimize {
				setAt, setIndex = at, op.Index
				// After get/tee A and set B, both locals hold the same bits.
				// A read of either can consume the value left by tee B.
				source = setIndex
				if previous.Opcode == wasm.OpLocalGet || previous.Opcode == wasm.OpLocalTee {
					source = previous.Index
				}
			}
		case wasm.OpI32Const:
			// Array indexing often scales a pre-scaled index. Fold two
			// scale factors without touching the producing expression.
			// A sum >= 32 would wrap the Wasm shift count, so leave it alone.
			if !optimize || mode == deferShifts || next != at+2 || len(code)-at < 6 ||
				code[at+3] != byte(wasm.OpI32Const) || code[at+5] != byte(wasm.OpI32Shl) {
				break
			}
			switch {
			case code[at+2] == byte(wasm.OpI32Shl) && int(code[at+1])+int(code[at+4]) < 32:
				written += copy(code[written:], code[start:at])
				code[at+4] += code[at+1]
				start, next = at+3, at+3
			case mode == foldScales && code[at+2] == byte(wasm.OpI32Mul) && code[at+4] <= 6:
				// Combine an element stride with the byte scale. Both operations
				// wrap modulo 2^32. A signed 7-bit stride shifted by at most 6
				// still fits a two-byte signed LEB.
				scale := op.I32 << code[at+4]
				written += copy(code[written:], code[start:at+1])
				written = len(binary.AppendSigned(code[:written], int64(scale)))
				code[written] = byte(wasm.OpI32Mul)
				written++
				start, next = at+6, at+6
			}
		case wasm.OpI8x16Splat, wasm.OpI16x8Splat, wasm.OpI32x4Splat, wasm.OpI64x2Splat, wasm.OpF64x2Splat:
			if fused := splatMemory(previous.Opcode, op.Opcode); optimize && fused != 0 {
				written += copy(code[written:], code[start:previousAt])
				// Copy the exact alignment and offset before expanding
				// the one-byte load opcode to a two-byte SIMD opcode.
				size := copy(code[written+2:], code[previousAt+1:at])
				code[written], code[written+1] = simdPrefix, byte(fused)
				written += 2 + size
				start = next
			}
		case wasm.OpI32Store16, wasm.OpI32Store, wasm.OpI64Store, wasm.OpF64Store:
			if fused := laneMemory(previous.Opcode, op.Opcode); optimize && fused != 0 {
				lane := code[at-1]
				written += copy(code[written:], code[start:previousAt])
				code[written], code[written+1] = simdPrefix, byte(fused)
				written += 2
				written += copy(code[written:], code[at+1:next])
				code[written] = lane
				written++
				start = next
			}
		case wasm.OpV128Const, wasm.OpI8x16Shuffle:
			discount += next - at - wideImmediateCost
		}
		previous, previousAt = op, at
		at = next
	}
	if start != 0 {
		written += copy(code[written:], code[start:])
		code = code[:written]
	}
	return code, len(code) - discount
}

// largestUnconditionalOperand is the most code, in bytes, that is evaluated although a
// logical operator would have skipped it.
const largestUnconditionalOperand = 24

// isPureInstruction tells whether an instruction only computes with values of the stack,
// locals and globals: it cannot trap, writes nothing and reads no memory. Evaluating such an
// instruction where the program would not have evaluated it cannot be observed.
func isPureInstruction(opcode wasm.Opcode) bool {
	isBetween := func(first wasm.Opcode, last wasm.Opcode) bool {
		return opcode >= first && opcode <= last
	}
	switch {
	case opcode == wasm.OpLocalGet || opcode == wasm.OpGlobalGet || opcode == wasm.OpSelect:
		return true
	case opcode == wasm.OpI32Const || opcode == wasm.OpI64Const || opcode == wasm.OpF32Const || opcode == wasm.OpF64Const:
		return true
	case isBetween(wasm.OpI32Eqz, wasm.OpF64Ge):
		return true
	case isBetween(wasm.OpI32DivS, wasm.OpI32RemU) || isBetween(wasm.OpI64DivS, wasm.OpI64RemU):
		return false
	case isBetween(wasm.OpI32Clz, wasm.OpF64Copysign):
		return true
	case isBetween(wasm.OpI32TruncF32S, wasm.OpI32TruncF64U) || isBetween(wasm.OpI64TruncF32S, wasm.OpI64TruncF64U):
		return false
	case isBetween(wasm.OpI32WrapI64, wasm.OpI64Extend32S):
		return true
	case isBetween(wasm.OpI32TruncSatF32S, wasm.OpI64TruncSatF64U):
		return true
	}
	return false
}

// isCheapPureCode tells whether the code written since start is short and made of pure
// instructions only.
func (generator *generator) isCheapPureCode(start int) bool {
	code := generator.body.Bytes()
	if len(code)-start > largestUnconditionalOperand {
		return false
	}
	for offset := start; offset < len(code); {
		decoded, next, isWellFormed := wasm.Decode(code, offset)
		if !isWellFormed || !isPureInstruction(decoded.Opcode) {
			return false
		}
		offset = next
	}
	return true
}

// combineLogical generates && or || without a branch: the left operand is on the stack, and
// operand is the code of the right one, which is pure. needsBoolean asks for exactly 0 or 1.
//
// Two truth values that are 0 or 1 combine with "and" and "or". Otherwise any two integers
// combine to a truth with "or", and to the truth of && with a product one factor of which is
// 0 or 1: the product of two arbitrary integers could wrap around to zero.
func (generator *generator) combineLogical(isAnd bool, needsBoolean bool, leftIsBoolean bool, rightIsBoolean bool, operand []byte) value {
	logicalType := plainType(kindI32)
	bothAreBoolean := leftIsBoolean && rightIsBoolean
	switch {
	case needsBoolean || (isAnd && bothAreBoolean):
		if !leftIsBoolean {
			generator.emitZeroTest(kindI32, true)
		}
		generator.body.Raw(operand)
		if !rightIsBoolean {
			generator.emitZeroTest(kindI32, true)
		}
		opcode := wasm.OpI32Or
		if isAnd {
			opcode = wasm.OpI32And
		}
		generator.body.Op(opcode)
		return value{valueType: logicalType, isBoolean: true}
	case isAnd:
		if !leftIsBoolean && !rightIsBoolean {
			generator.emitZeroTest(kindI32, true)
		}
		generator.body.Raw(operand)
		generator.body.Op(wasm.OpI32Mul)
		return value{valueType: logicalType}
	}
	generator.body.Raw(operand)
	generator.body.Op(wasm.OpI32Or)
	return value{valueType: logicalType, isBoolean: bothAreBoolean}
}

// ───────────────────────────── conditions that branch ─────────────────────────────

// attempt runs a way of generating code that may give up. When it gives up, or reports
// anything, all it wrote and reported is taken back and the result is false: the caller then
// generates the plain form, which reports what there is to report.
func (generator *generator) attempt(generate func() bool) bool {
	if generator.compilation.options.Unoptimized {
		return false
	}
	length := generator.body.Length()
	foundCount := len(generator.found)
	blockDepth := generator.blockDepth
	if generate() && len(generator.found) == foundCount {
		return true
	}
	generator.truncate(length)
	generator.found = generator.found[:foundCount]
	generator.blockDepth = blockDepth
	return false
}

// withoutParentheses gives the expression inside any parentheses.
func (generator *generator) withoutParentheses(index ExpressionIndex) (ExpressionIndex, *ExpressionNode) {
	node := &generator.tree.Expressions[index]
	for node.Kind == ExpressionParenthesized {
		index = node.Left
		node = &generator.tree.Expressions[index]
	}
	return index, node
}

func isLogicalNode(node *ExpressionNode) bool {
	return node.Kind == ExpressionBinary && isLogical(node.Operator)
}

// flatLogical generates a && or || when it needs no branch, and writes nothing otherwise.
func (generator *generator) flatLogical(node *ExpressionNode) bool {
	length := generator.body.Length()
	blockDepth := generator.blockDepth
	result, isFlat := generator.generateLogicalForm(node, false)
	if isFlat && result.valueType.isValid() {
		return true
	}
	generator.truncate(length)
	generator.blockDepth = blockDepth
	return false
}

// branchOut generates a condition as branches: control leaves through the label when the
// condition is true (whenTrue) or when it is false, and goes on otherwise. label is the number
// of blocks that are open outside the block the branch leaves. An operand of && and || is
// evaluated exactly when the plain form evaluates it. The result is false when this form
// cannot be generated, because a part of the condition is a constant or has an error.
func (generator *generator) branchOut(index ExpressionIndex, whenTrue bool, label int) bool {
	index, node := generator.withoutParentheses(index)
	if node.Kind == ExpressionUnary && node.Operator == TokenBang {
		return generator.branchOut(node.Left, !whenTrue, label)
	}
	if !isLogicalNode(node) {
		if isConstant, _ := generator.generateCondition(index, !whenTrue); isConstant {
			return false
		}
		generator.body.OpIndex(wasm.OpBrIf, uint32(generator.blockDepth-label-1))
		return true
	}
	// A false operand decides &&, a true one ||: then each operand can leave on its own.
	eachOperandDecides := (node.Operator == TokenAmpersandAmpersand) != whenTrue
	if eachOperandDecides {
		return generator.branchOut(node.Left, whenTrue, label) && generator.branchOut(node.Right, whenTrue, label)
	}
	if generator.flatLogical(node) {
		if !whenTrue {
			generator.body.Op(wasm.OpI32Eqz)
		}
		generator.body.OpIndex(wasm.OpBrIf, uint32(generator.blockDepth-label-1))
		return true
	}
	// Otherwise the right operand is asked only when the left one leaves the question open.
	if isConstant, _ := generator.generateCondition(node.Left, !whenTrue); isConstant {
		return false
	}
	generator.body.OpBlock(wasm.OpIf, wasm.BlockType{})
	generator.blockDepth++
	isGenerated := generator.branchOut(node.Right, whenTrue, label)
	generator.body.Op(wasm.OpEnd)
	generator.blockDepth--
	return isGenerated
}

// appendConjunctionOperands lists the operands of a chain of &&, from left to right. The
// operator is associative, so "(a && b) && c" and "a && (b && c)" are the same chain.
func (generator *generator) appendConjunctionOperands(operands []ExpressionIndex, index ExpressionIndex) []ExpressionIndex {
	index, node := generator.withoutParentheses(index)
	if isLogicalNode(node) && node.Operator == TokenAmpersandAmpersand {
		operands = generator.appendConjunctionOperands(operands, node.Left)
		return generator.appendConjunctionOperands(operands, node.Right)
	}
	return append(operands, index)
}

// openNestedIfs generates "if" for a condition. The operands of a chain of && are combined
// without a branch where the later one is pure, and otherwise the later one is evaluated
// inside the "if" of the earlier ones. count is the number of ifs that are open afterwards.
func (generator *generator) openNestedIfs(index ExpressionIndex) (count int, isGenerated bool) {
	operands := generator.appendConjunctionOperands(nil, index)
	current, isConstant, _ := generator.generateConditionValue(operands[0], false)
	if isConstant {
		return 0, false
	}
	for _, operand := range operands[1:] {
		start := generator.body.Length()
		next, isConstant, _ := generator.generateConditionValue(operand, false)
		if isConstant {
			return 0, false
		}
		// The code of an expression never branches out of itself, so it can be put anywhere.
		isPure := generator.isCheapPureCode(start)
		code := append([]byte(nil), generator.body.Bytes()[start:]...)
		generator.truncate(start)
		if isPure {
			current = generator.combineLogical(true, false, current.isBoolean, next.isBoolean, code)
			continue
		}
		generator.body.OpBlock(wasm.OpIf, wasm.BlockType{})
		generator.blockDepth++
		count++
		generator.body.Raw(code)
		current = next
	}
	generator.body.OpBlock(wasm.OpIf, wasm.BlockType{})
	generator.blockDepth++
	return count + 1, true
}

// jumpLabel gives the label a statement that is nothing but one jump leads to: break,
// continue, or return in a function without a result and without a frame.
func (generator *generator) jumpLabel(body StatementIndex) (label int, isJump bool) {
	block := &generator.tree.Statements[body]
	if block.Kind != StatementBlock {
		return 0, false
	}
	children := generator.tree.StatementList(block.Children)
	if len(children) != 1 {
		return 0, false
	}
	jump := &generator.tree.Statements[children[0]]
	switch jump.Kind {
	case StatementBreak, StatementContinue:
		if len(generator.loops) == 0 {
			return 0, false
		}
		labels := &generator.loops[len(generator.loops)-1]
		if jump.Kind == StatementBreak {
			return labels.blockDepth, !labels.hasNoExit
		}
		return labels.continueLabel, labels.continueLabel >= 0
	case StatementReturn:
		isPlain := jump.Value == 0 && generator.function.result.isVoid() && !generator.hasFrame
		switch {
		case !isPlain:
		case generator.inline == nil:
			return -1, true
		case generator.inline.hasBlock:
			return generator.inline.blockDepth, true
		}
	}
	return 0, false
}

// generateConditionalJump generates "if (condition) { jump; }" as branches, without an if.
func (generator *generator) generateConditionalJump(node *StatementNode) bool {
	label, isJump := generator.jumpLabel(node.Body)
	if !isJump || node.Else != 0 {
		return false
	}
	isGenerated := generator.attempt(func() bool {
		return generator.branchOut(node.Value, true, label)
	})
	if !isGenerated {
		return false
	}
	block := &generator.tree.Statements[node.Body]
	jump := &generator.tree.Statements[generator.tree.StatementList(block.Children)[0]]
	switch jump.Kind {
	case StatementBreak:
		generator.loops[len(generator.loops)-1].hasBreak = true
	case StatementReturn:
		generator.returnsEarly = generator.returnsEarly || generator.inline == nil
	}
	return true
}

// containsBreak tells whether a statement contains a break of the loop around it.
func (generator *generator) containsBreak(index StatementIndex) bool {
	node := &generator.tree.Statements[index]
	switch node.Kind {
	case StatementBreak:
		return true
	case StatementBlock:
		for _, child := range generator.tree.StatementList(node.Children) {
			if generator.containsBreak(child) {
				return true
			}
		}
	case StatementIf:
		return generator.containsBreak(node.Body) || (node.Else != 0 && generator.containsBreak(node.Else))
	}
	return false
}

// generateLoopWithoutExit generates a while that no break leaves in the shorter form
//
//	loop  condition  if  body  br loop  end  end
//
// where an && whose right operand needs a branch opens one if inside the other. A condition
// with an || in it is shorter as branches to an exit, so such a loop keeps the plain form.
func (generator *generator) generateLoopWithoutExit(node *StatementNode) bool {
	if generator.containsBreak(node.Body) {
		return false
	}
	for _, operand := range generator.appendConjunctionOperands(nil, node.Value) {
		_, inner := generator.withoutParentheses(operand)
		for inner.Kind == ExpressionUnary && inner.Operator == TokenBang {
			_, inner = generator.withoutParentheses(inner.Left)
		}
		if isLogicalNode(inner) {
			return false
		}
	}
	loopLabel := generator.blockDepth
	openIfs := 0
	generator.loopDepth++
	isGenerated := generator.attempt(func() bool {
		generator.body.OpBlock(wasm.OpLoop, wasm.BlockType{})
		generator.blockDepth++
		count, isOpen := generator.openNestedIfs(node.Value)
		openIfs = count
		return isOpen
	})
	if !isGenerated {
		generator.loopDepth--
		return false
	}
	generator.loops = append(generator.loops, loopLabels{blockDepth: loopLabel, continueLabel: loopLabel, hasNoExit: true})
	generator.generateLoopBody(node)
	generator.body.OpIndex(wasm.OpBr, uint32(openIfs))
	for ; openIfs > 0; openIfs-- {
		generator.body.Op(wasm.OpEnd)
		generator.blockDepth--
	}
	generator.body.Op(wasm.OpEnd)
	generator.blockDepth--
	generator.loopDepth--
	generator.loops = generator.loops[:len(generator.loops)-1]
	return true
}

// foldAddressOffset takes a constant that is added last to the address written from start to
// end out of the code, and returns it, so that it becomes the offset of the load or store that
// uses the address: "address; i32.const 16; i32.add" becomes "address" and 16. The code after
// end, the other operands of the instruction, stays. A memarg uses a 33-bit sum,
// so retain the wrapping i32.add unless the base has a sufficient upper bound.
func (generator *generator) foldAddressOffset(start int, end int) uint32 {
	if generator.compilation.options.Unoptimized {
		return 0
	}
	code := generator.body.Bytes()
	constantStart, additionStart := -1, -1
	offset := uint32(0)
	for position := start; position < end; {
		decoded, next, isWellFormed := wasm.Decode(code, position)
		if !isWellFormed {
			return 0
		}
		constantStart, additionStart = additionStart, position
		isAdditionOfConstant := decoded.Opcode == wasm.OpI32Add && constantStart >= 0 && next == end
		if isAdditionOfConstant {
			constant, _, _ := wasm.Decode(code, constantStart)
			if constant.Opcode != wasm.OpI32Const || constant.I32 <= 0 {
				return 0
			}
			offset = uint32(constant.I32)
		}
		position = next
	}
	if offset == 0 || unsignedUpperBound(code[start:constantStart]) > math.MaxUint32-offset {
		return 0
	}
	rest := append([]byte(nil), code[end:]...)
	generator.truncate(constantStart)
	generator.body.Raw(rest)
	return offset
}

// Keep f32 accesses and byte stores scalar: their fused forms can be
// slower on WebKit. The scalar access and the lane must have the same width.
// A wider load could trap, and a narrower one needs scalar extension.
func splatMemory(load, splat wasm.Opcode) wasm.Opcode {
	switch {
	case (load == wasm.OpI32Load8S || load == wasm.OpI32Load8U) && splat == wasm.OpI8x16Splat:
		return wasm.OpV128Load8Splat
	case (load == wasm.OpI32Load16S || load == wasm.OpI32Load16U) && splat == wasm.OpI16x8Splat:
		return wasm.OpV128Load16Splat
	case load == wasm.OpI32Load && splat == wasm.OpI32x4Splat:
		return wasm.OpV128Load32Splat
	case load == wasm.OpI64Load && splat == wasm.OpI64x2Splat, load == wasm.OpF64Load && splat == wasm.OpF64x2Splat:
		return wasm.OpV128Load64Splat
	}
	return 0
}

func laneMemory(extract, store wasm.Opcode) wasm.Opcode {
	switch {
	case (extract == wasm.OpI16x8ExtractLaneS || extract == wasm.OpI16x8ExtractLaneU) && store == wasm.OpI32Store16:
		return wasm.OpV128Store16Lane
	case extract == wasm.OpI32x4ExtractLane && store == wasm.OpI32Store:
		return wasm.OpV128Store32Lane
	case extract == wasm.OpI64x2ExtractLane && store == wasm.OpI64Store, extract == wasm.OpF64x2ExtractLane && store == wasm.OpF64Store:
		return wasm.OpV128Store64Lane
	}
	return 0
}
