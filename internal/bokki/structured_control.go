package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// A for step must execute on continue. Only add a branch target around
// the body when needed: an ordinary counted loop stays identical to while.
func (g *generator) generateLoopBody(loop *StatementNode) {
	if loop.Else == 0 {
		g.generateBlock(loop.Body, false)
		return
	}
	needsLabel := g.containsContinue(loop.Body)
	if needsLabel {
		g.loops[len(g.loops)-1].continueLabel = g.blockDepth
		g.body.OpBlock(wasm.OpBlock, wasm.BlockType{})
		g.blockDepth++
	}
	g.generateBlock(loop.Body, false)
	if needsLabel {
		g.blockDepth--
		g.body.Op(wasm.OpEnd)
	}
	g.generateStatement(loop.Else, false)
}

func (g *generator) containsContinue(index StatementIndex) bool {
	n := g.tree.Statements[index]
	switch n.Kind {
	case StatementContinue:
		return true
	case StatementIf:
		return g.containsContinue(n.Body) || (n.Else != 0 && g.containsContinue(n.Else))
	case StatementBlock, StatementSwitch:
		for _, s := range g.tree.StatementList(n.Children) {
			if g.containsContinue(s) {
				return true
			}
		}
	}
	return false
}

// A switch is a block, not a loop. break exits it; continue retains
// the nearest enclosing loop target. The selector runs once, even when
// only default is present. Non-matching arms do not run any user code.
func (g *generator) generateSwitch(n *StatementNode) bool {
	v := g.generateValue(n.Value, Type{})
	t := v.valueType
	if !t.isInteger() {
		if t.isValid() {
			g.report(CodeTypeMisuse, "a switch needs an integer selector", "", g.tree.Expressions[n.Value].Span)
		}
		return false
	}
	storage := kindTable[t.kind].wasmType
	temp := g.takeTemporary(storage)
	defer g.releaseTemporary(temp, storage)
	g.body.OpIndex(wasm.OpLocalSet, temp)
	next := -1
	if len(g.loops) > 0 {
		next = g.loops[len(g.loops)-1].continueLabel
	}
	g.loops = append(g.loops, loopLabels{blockDepth: g.blockDepth, continueLabel: next})
	g.body.OpBlock(wasm.OpBlock, wasm.BlockType{})
	g.blockDepth++
	var fallback StatementIndex
	seen := make(map[uint64]bool)
	ends := true
	for _, index := range g.tree.StatementList(n.Children) {
		arm := g.tree.Statements[index]
		if arm.Value == 0 {
			fallback = arm.Body
			continue
		}
		label := g.constantExpression(arm.Value, t, "a switch case")
		if !label.isConstant {
			continue
		}
		bits := label.bits
		if storage == wasm.I32 {
			bits = uint64(uint32(bits))
		}
		if seen[bits] {
			g.report(CodeDuplicateName, "a switch has duplicate case values", "", g.tree.Expressions[arm.Value].Span)
		}
		seen[bits] = true
		g.body.OpIndex(wasm.OpLocalGet, temp)
		g.emitConstant(t.kind, bits)
		if storage == wasm.I32 {
			g.body.Op(wasm.OpI32Eq)
		} else {
			g.body.Op(wasm.OpI64Eq)
		}
		g.body.OpBlock(wasm.OpIf, wasm.BlockType{})
		g.blockDepth++
		if !g.generateBlock(arm.Body, false) {
			ends = false
			g.body.OpIndex(wasm.OpBr, 1)
		}
		g.blockDepth--
		g.body.Op(wasm.OpEnd)
	}
	if fallback == 0 || !g.generateBlock(fallback, false) {
		ends = false
	}
	g.blockDepth--
	g.body.Op(wasm.OpEnd)
	labels := g.loops[len(g.loops)-1]
	g.loops = g.loops[:len(g.loops)-1]
	return ends && !labels.hasBreak
}
