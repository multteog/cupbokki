package bokki

import (
	"math/bits"
	"sync"
)

// Compile owns its syntax trees until all generator workers have joined.
// Load and Parse instead hand those trees to their callers and never pool
// them. Pool only numeric nodes (source offsets, indices, flags), never a
// source, filename, diagnostic or lost-name map.
const maxScratchSource = 64 << 10

var syntaxBuckets [9]sync.Pool

type parseScratch struct {
	tree   *Tree
	tokens []Token
	depths []uint16
}

func syntaxBucket(n int) *sync.Pool {
	return &syntaxBuckets[max(0, bits.Len(uint(max(0, n-1)))-8)]
}

func acquireSyntax(n int) *parseScratch {
	if x, ok := syntaxBucket(n).Get().(*parseScratch); ok {
		return x
	}
	return &parseScratch{}
}

func (p *Program) releaseSyntax() {
	for _, file := range p.Files {
		s := file.syntax
		if s == nil {
			continue
		}
		t := s.tree
		if cap(s.tokens) > 32768 || cap(t.Expressions) > 16384 || cap(t.Statements) > 8192 || cap(t.Types) > 8192 {
			continue
		}
		*t = Tree{
			Types: t.Types[:1], Expressions: t.Expressions[:1], Statements: t.Statements[:1],
			ExpressionLists: t.ExpressionLists[:0], StatementLists: t.StatementLists[:0],
			Declarations: t.Declarations[:0], Imports: t.Imports[:0], Prototypes: t.Prototypes[:0],
			Constants: t.Constants[:0], Structures: t.Structures[:0], Fields: t.Fields[:0],
			Functions: t.Functions[:0], Parameters: t.Parameters[:0], Variables: t.Variables[:0],
			FunctionTypes: t.FunctionTypes[:0],
		}
		t.Types[0] = TypeNode{}
		t.Expressions[0] = ExpressionNode{}
		t.Statements[0] = StatementNode{}
		file.syntax, file.Tree = nil, nil
		syntaxBucket(len(file.Source)).Put(s)
	}
}
