package bokki

import "github.com/multteog/cupbokki/internal/wasm"

func (g *generator) trapIf(kind int64) {
	if g.compilation.options.Debug != nil {
		g.markSource(0, kind)
	}
	g.body.OpBlock(wasm.OpIf, wasm.BlockType{})
	g.body.Op(wasm.OpUnreachable)
	g.body.Op(wasm.OpEnd)
}

// Check before adding a field offset or an index. Keep the original address
// on the stack, even if evaluating a subsequent operand changes its source.
func (g *generator) checkNonNull() {
	t := g.takeTemporary(wasm.I32)
	g.body.OpIndex(wasm.OpLocalTee, t)
	g.body.Op(wasm.OpI32Eqz)
	g.trapIf(1)
	g.body.OpIndex(wasm.OpLocalGet, t)
	g.releaseTemporary(t, wasm.I32)
}

func (g *generator) checkedPointer(base operand, span Span) {
	if base.isPlace {
		g.loadPlace(base.place, span)
	} else {
		g.materialize(&base.value)
	}
	g.checkNonNull()
}

// Capture both leaves of a slice before evaluating the index. A raw pointer
// carries no length, so only its address arithmetic can be checked.
func (g *generator) checkedIndex(base operand, node *ExpressionNode) operand {
	typ := base.operandType()
	element := typ.element()
	var length uint32
	switch {
	case typ.isArray():
		g.materializeAddress(base.place)
		g.checkNonNull()
	case typ.isSlice():
		if base.isPlace {
			g.loadPlace(base.place, node.Span)
		} else {
			g.materialize(&base.value)
		}
		length = g.takeTemporary(wasm.I32)
		defer g.releaseTemporary(length, wasm.I32)
		g.body.OpIndex(wasm.OpLocalSet, length)
		g.checkNonNull()
	default:
		element = typ.pointee()
		g.checkedPointer(base, node.Span)
	}
	g.body.Op(wasm.OpI64ExtendI32U)
	position := g.generateValue(node.Right, Type{})
	if position.valueType != plainType(kindI32) && position.valueType != plainType(kindU32) {
		if position.valueType.isValid() {
			g.report(CodeIndexType, "an index has type i32 or u32, not "+g.compilation.typeName(position.valueType), "write cast(u32, …)", g.tree.Expressions[node.Right].Span)
		}
		return operand{}
	}
	index := g.takeTemporary(wasm.I32)
	g.body.OpIndex(wasm.OpLocalSet, index)
	if position.valueType.kind == kindI32 {
		g.body.OpIndex(wasm.OpLocalGet, index)
		g.emitInteger(0)
		g.body.Op(wasm.OpI32LtS)
		g.trapIf(2)
	}
	if typ.isArray() || typ.isSlice() {
		g.body.OpIndex(wasm.OpLocalGet, index)
		if typ.isArray() {
			g.emitInteger(typ.count)
		} else {
			g.body.OpIndex(wasm.OpLocalGet, length)
		}
		g.body.Op(wasm.OpI32GeU)
		g.trapIf(3)
	}
	g.body.OpIndex(wasm.OpLocalGet, index)
	g.releaseTemporary(index, wasm.I32)
	size := int64(g.compilation.sizeOf(element))
	g.body.Op(wasm.OpI64ExtendI32U)
	g.body.OpI64(wasm.OpI64Const, size)
	g.body.Op(wasm.OpI64Mul)
	g.body.Op(wasm.OpI64Add)
	addr := g.takeTemporary(wasm.I64)
	g.body.OpIndex(wasm.OpLocalTee, addr)
	g.body.OpI64(wasm.OpI64Const, 1<<32-size)
	g.body.Op(wasm.OpI64GtU)
	g.trapIf(4)
	g.body.OpIndex(wasm.OpLocalGet, addr)
	g.body.Op(wasm.OpI32WrapI64)
	g.releaseTemporary(addr, wasm.I64)
	return placeOperand(place{kind: placeMemory, base: baseStack, placeType: element, local: noLocal})
}
