package bokki

func (p *parser) atWord(s string) bool {
	return p.kind() == TokenName && string(p.tokens[p.position].Text(p.source)) == s
}

func (p *parser) parseEnum(start int, exported bool) {
	p.advance()
	name := p.expectName("an enum name")
	if !p.expect(TokenLeftBrace, "{") {
		return
	}
	values := make(map[string]int32)
	var next int64
	for !p.failed {
		if p.kind() != TokenName {
			p.fail(CodeExpectedName, "expected an enum member name", "")
			return
		}
		item := string(p.tokens[p.position].Text(p.source))
		if _, duplicate := values[item]; duplicate {
			p.fail(CodeDuplicateName, "the enum member '"+item+"' is defined twice", "")
			return
		}
		p.advance()
		if p.kind() == TokenAssign {
			p.advance()
			negative := p.kind() == TokenMinus
			if negative {
				p.advance()
			}
			if p.kind() != TokenInteger {
				p.fail(CodeExpectedToken, "expected an integer literal for the enum member", "")
				return
			}
			n, ok := DecodeIntegerLiteral(p.tokens[p.position].Text(p.source))
			if !ok || n > 1<<31 || n == 1<<31 && !negative {
				p.fail(CodeLiteralRange, "the enum value does not fit in i32", "")
				return
			}
			next = int64(n)
			if negative {
				next = -next
			}
			p.advance()
		}
		if next > 1<<31-1 {
			p.fail(CodeLiteralRange, "the next enum value does not fit in i32", "assign an explicit value")
			return
		}
		values[item] = int32(next)
		next++
		if p.kind() != TokenComma {
			break
		}
		p.advance()
		if p.kind() == TokenRightBrace {
			break
		}
	}
	if !p.expect(TokenRightBrace, "}") {
		return
	}
	p.addDeclaration(DeclarationEnum, len(p.tree.Enums))
	p.tree.Enums = append(p.tree.Enums, Enum{Span: p.spanFrom(start), Name: name, Values: values, Exported: exported})
}

func (p *parser) statements(items []StatementIndex) Range {
	first := len(p.tree.StatementLists)
	p.tree.StatementLists = append(p.tree.StatementLists, items...)
	return Range{Start: uint32(first), Count: uint32(len(items))}
}

// Lower the initializer into its own block. Keep the step outside the
// body's scope, so continue cannot skip it or capture a local of the body.
func (p *parser) parseFor() StatementIndex {
	start := p.position
	p.advance()
	p.advance()
	var init, step StatementIndex
	before := p.position
	switch {
	case p.kind() == TokenSemicolon:
		p.advance()
	case p.startsVariable():
		typ := p.parseType()
		name := p.expectName("a name after the type")
		if p.failed {
			return 0
		}
		index, ok := p.parseVariableRest(before, typ, name)
		if !ok {
			return 0
		}
		init = p.addStatement(StatementNode{Span: p.spanFrom(before), Kind: StatementVariable, Variable: index})
	default:
		init = p.parseAssignmentOrCall(before, false)
	}
	if p.failed {
		return 0
	}
	var condition ExpressionIndex
	if p.kind() != TokenSemicolon {
		condition = p.parseExpression()
	}
	if !p.expect(TokenSemicolon, ";") {
		return 0
	}
	if p.kind() != TokenRightParenthesis {
		step = p.parseAssignmentOrCall(p.position, true)
	}
	if !p.expect(TokenRightParenthesis, ")") {
		return 0
	}
	body := p.parseBody("'for'")
	if p.failed {
		return 0
	}
	span := p.spanFrom(start)
	loop := p.addStatement(StatementNode{Span: span, Kind: StatementWhile, Value: condition, Body: body, Else: step})
	if init == 0 {
		return loop
	}
	return p.addStatement(StatementNode{Span: span, Kind: StatementBlock, Children: p.statements([]StatementIndex{init, loop})})
}

// Keep calls to user-defined functions named switch valid.
func (p *parser) startsSwitch() bool {
	if !p.atWord("switch") || p.kindAt(p.position+1) != TokenLeftParenthesis {
		return false
	}
	depth := 0
	for i := p.position + 1; ; i++ {
		switch p.kindAt(i) {
		case TokenLeftParenthesis:
			depth++
		case TokenRightParenthesis:
			depth--
			if depth == 0 {
				return p.kindAt(i+1) == TokenLeftBrace
			}
		case TokenEnd, TokenLeftBrace, TokenRightBrace, TokenSemicolon:
			return false
		}
	}
}

func (p *parser) startsArm() bool {
	if p.atWord("default") {
		return p.kindAt(p.position+1) == TokenColon
	}
	if !p.atWord("case") {
		return false
	}
	// Distinguish labels from statements like case(x); and case.field = x;.
	for i := p.position + 1; ; i++ {
		switch p.kindAt(i) {
		case TokenColon:
			return true
		case TokenEnd, TokenLeftBrace, TokenRightBrace, TokenSemicolon:
			return false
		}
	}
}

func (p *parser) parseSwitch() StatementIndex {
	start := p.position
	p.advance()
	p.advance()
	selector := p.parseExpression()
	if !p.expect(TokenRightParenthesis, ")") || !p.expect(TokenLeftBrace, "{") {
		return 0
	}
	var arms []StatementIndex
	var fallback StatementIndex
	for !p.failed && p.kind() != TokenRightBrace {
		arm := p.position
		if !p.startsArm() {
			p.fail(CodeExpectedToken, "expected 'case' or 'default' in switch", "")
			return 0
		}
		var label ExpressionIndex
		if p.atWord("case") {
			p.advance()
			label = p.parseExpression()
		} else {
			if fallback != 0 {
				p.fail(CodeDuplicateName, "a switch has more than one default", "")
				return 0
			}

			p.advance()
		}
		colon := p.position
		if !p.expect(TokenColon, ":") {
			return 0
		}
		var body []StatementIndex
		for p.kind() != TokenRightBrace && p.kind() != TokenEnd && !p.startsArm() {
			p.constructHelp = ""
			child := p.parseStatement()
			if p.failed {
				return 0
			}
			if child != 0 {
				body = append(body, child)
			}
		}
		span := p.spanFrom(colon)
		block := p.addStatement(StatementNode{Span: span, Kind: StatementBlock, Children: p.statements(body)})
		item := p.addStatement(StatementNode{Span: p.spanFrom(arm), Kind: StatementIf, Value: label, Body: block})
		if label == 0 {
			fallback = item
		} else {
			arms = append(arms, item)
		}
	}
	if !p.expect(TokenRightBrace, "}") {
		return 0
	}
	// Keep declaration and warning scans in the same order as generation.
	if fallback != 0 {
		arms = append(arms, fallback)
	}
	return p.addStatement(StatementNode{Span: p.spanFrom(start), Kind: StatementSwitch, Value: selector, Children: p.statements(arms)})
}
