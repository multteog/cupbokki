package bokki

import (
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

const maximumNestingDepth = 1000

// maximumExpressionDepth is the largest number of expressions that lie inside one another,
// counted over the syntax tree: every operator of a chain such as a + b + c + … and every
// link of a chain such as a.b.c… or a[0][0]… holds the chain before it. The limit is what keeps
// every pass over the tree from recursing without end; it leaves room for a chain of 3,000
// links at the deepest nesting of parentheses.
const maximumExpressionDepth = 4000

// parser is a recursive descent parser that follows the grammar.
//
// Error handling: the first error of a statement or declaration is reported and sets failed.
// While failed is set every parsing function returns at once without consuming anything.
// The enclosing block or the module loop then skips to the next statement or declaration
// boundary and clears the flag, so one mistake gives one diagnostic.
type parser struct {
	source   []byte
	tokens   []Token
	position int
	tree     *Tree
	reporter reporter

	failed            bool
	lastFaultPosition int
	depth             int
	constructHelp     string

	expressionScratch []ExpressionIndex
	statementScratch  []StatementIndex
	// expressionDepths gives, for every expression of the tree, how many expressions lie inside
	// one another in it.
	expressionDepths []uint16
}

// Parse builds the syntax tree of one file from its tokens. It reports every syntax error it
// finds and never panics; the tree leaves out the statements and declarations that failed.
func Parse(source []byte, tokens []Token, file string, diagnostics *diagnostic.List) *Tree {
	return parseInto(source, tokens, file, diagnostics, nil)
}
func parseInto(source []byte, tokens []Token, file string, diagnostics *diagnostic.List, scratch *parseScratch) *Tree {
	isClosed := len(tokens) > 0 && tokens[len(tokens)-1].Kind == TokenEnd
	if !isClosed {
		closed := make([]Token, len(tokens), len(tokens)+1)
		copy(closed, tokens)
		tokens = append(closed, Token{Kind: TokenEnd, Offset: uint32(len(source))})
	}
	var tree *Tree
	var depths []uint16
	if scratch != nil {
		tree = scratch.tree
		depths = scratch.depths
	}
	if tree == nil {
		tree = newTree(len(tokens))
	}
	if depths == nil {
		depths = make([]uint16, 1, cap(tree.Expressions))
	}
	state := parser{
		source:            source,
		tokens:            tokens,
		tree:              tree,
		expressionDepths:  depths,
		reporter:          reporter{diagnostics: diagnostics, file: file, source: source},
		lastFaultPosition: -1,
	}
	state.parseModule()
	if scratch != nil {
		scratch.tree = tree
		scratch.depths = state.expressionDepths[:1]
	}
	return state.tree
}

func (parser *parser) kind() TokenKind {
	return parser.tokens[parser.position].Kind
}

func (parser *parser) kindAt(position int) TokenKind {
	if position >= len(parser.tokens) {
		return TokenEnd
	}
	return parser.tokens[position].Kind
}

func (parser *parser) advance() {
	if parser.tokens[parser.position].Kind != TokenEnd {
		parser.position++
	}
}

func (parser *parser) tokenSpan(position int) Span {
	token := parser.tokens[position]
	return Span{Offset: token.Offset, Length: token.Length}
}

// spanFrom covers the tokens from start up to the last consumed one.
func (parser *parser) spanFrom(start int) Span {
	first := parser.tokens[start]
	last := first
	if parser.position > start {
		last = parser.tokens[parser.position-1]
	}
	return Span{Offset: first.Offset, Length: last.Offset + last.Length - first.Offset}
}

func (parser *parser) describeCurrent() string {
	token := parser.tokens[parser.position]
	if token.Kind == TokenEnd {
		return "the end of the file"
	}
	text := token.Text(parser.source)
	const longest = 24
	if len(text) > longest {
		cut := longest
		for cut > 0 && !utf8.RuneStart(text[cut]) {
			cut--
		}
		return "'" + string(text[:cut]) + "...'"
	}
	return "'" + string(text) + "'"
}

// fail reports an error at the current token and starts recovery.
// Nothing is reported for a token the tokenizer already reported, or twice for the same token.
func (parser *parser) fail(code string, message string, help string) {
	if parser.failed {
		return
	}
	parser.failed = true
	token := parser.tokens[parser.position]
	isReported := token.Kind == TokenInvalid || parser.position == parser.lastFaultPosition
	if isReported {
		return
	}
	parser.lastFaultPosition = parser.position
	if parser.constructHelp != "" {
		help = parser.constructHelp
	}
	parser.reporter.report(code, message, help, int(token.Offset), int(token.Length))
}

// startsLine reports whether a line break lies between the token at position and the one before it.
func (parser *parser) startsLine(position int) bool {
	if position == 0 {
		return true
	}
	previous := parser.tokens[position-1]
	current := parser.tokens[position]
	for offset := previous.Offset + previous.Length; offset < current.Offset; offset++ {
		if parser.source[offset] == '\n' {
			return true
		}
	}
	return false
}

// note reports an error at the current token without starting recovery.
func (parser *parser) note(code string, message string, help string) {
	token := parser.tokens[parser.position]
	parser.reporter.report(code, message, help, int(token.Offset), int(token.Length))
}

func (parser *parser) expect(kind TokenKind, spelling string) bool {
	if parser.failed {
		return false
	}
	if parser.kind() == kind {
		parser.advance()
		return true
	}
	parser.fail(CodeExpectedToken, "expected '"+spelling+"', found "+parser.describeCurrent(), "")
	return false
}

func (parser *parser) expectName(role string) Span {
	if parser.failed {
		return Span{}
	}
	if parser.kind() == TokenName {
		span := parser.tokenSpan(parser.position)
		parser.advance()
		return span
	}
	help := ""
	if parser.kind().IsKeyword() {
		help = "a keyword cannot be used as a name"
	}
	parser.fail(CodeExpectedName, "expected "+role+", found "+parser.describeCurrent(), help)
	return Span{}
}

// expectSemicolon reports a missing ";" just after the previous token. When the next token
// starts a new line the statement is taken as finished and parsing goes on without recovery.
func (parser *parser) expectSemicolon() {
	if parser.failed {
		return
	}
	if parser.kind() == TokenSemicolon {
		parser.advance()
		return
	}
	current := parser.tokens[parser.position]
	if current.Kind == TokenInvalid || parser.position == 0 {
		parser.fail(CodeMissingSemicolon, "expected ';', found "+parser.describeCurrent(), "")
		return
	}
	previous := parser.tokens[parser.position-1]
	end := int(previous.Offset + previous.Length)
	startsNewLine := current.Kind == TokenEnd || current.Kind == TokenRightBrace || parser.startsLine(parser.position)
	if parser.kind() == TokenComma {
		startsNewLine = false
	}
	help := parser.constructHelp
	switch {
	case help != "":
	case current.Kind == TokenComma:
		help = "the comma operator does not exist: write one statement for each expression; a function that returns two values returns a structure"
	case current.Kind == TokenString && previous.Kind == TokenString:
		help = "string literals that stand next to each other are not joined; write one literal"
	}
	parser.reporter.report(CodeMissingSemicolon, "expected ';' after '"+string(previous.Text(parser.source))+"'", help, end, 0)
	if !startsNewLine {
		parser.lastFaultPosition = parser.position
		parser.failed = true
	}
}

func (parser *parser) enter() bool {
	parser.depth++
	if parser.depth > maximumNestingDepth {
		parser.fail(CodeNestingTooDeep, "the code is nested too deeply", "split the expression or the function")
		return false
	}
	return !parser.failed
}

func (parser *parser) leave() {
	parser.depth--
}

func absentConstructHelp(name []byte) string {
	switch string(name) {
	case "do":
		return "'do' does not exist; write the loop with while"
	case "goto":
		return "'goto' and labels do not exist; use while, break and continue"
	case "typedef", "union":
		return "'typedef' and 'union' do not exist"

	}
	return ""
}

func (parser *parser) wordHelp() string {
	word := parser.tokens[parser.position].Text(parser.source)
	if help := absentConstructHelp(word); help != "" {
		return help
	}
	return foreignWordHelp(word)
}

// foreignWordHelp explains a word of C that stands in front of a declaration.
func foreignWordHelp(name []byte) string {
	switch string(name) {
	case "static":
		return "'static' does not exist; a declaration is private to its file unless it starts with export, and a variable that keeps its value between calls is a global"
	case "extern":
		return "'extern' does not exist; import the file that declares the name: import name \"file.bokki\";"
	case "unsigned", "signed":
		return "'unsigned' and 'signed' do not exist; the type says it: u8 u16 u32 u64 are unsigned, i8 i16 i32 i64 are signed"
	case inlineWord:
		return "'inline' stands only in front of a function at the top level of a file: inline i32 name(…) { … }"
	case "register", "volatile", "restrict":
		return "'" + string(name) + "' does not exist; remove it"
	}
	return ""
}

// ───────────────────────────── module and declarations ─────────────────────────────

func (parser *parser) parseModule() {
	for parser.kind() != TokenEnd {
		start := parser.position
		parser.constructHelp = ""
		parser.depth = 0
		parser.parseTopLevel()
		if parser.failed {
			parser.synchronize(start, true)
			parser.failed = false
			parser.loseNames(start)
		}
		if parser.position == start {
			parser.advance()
		}
	}
}

// loseNames notes the names of the tokens from start up to the current one, which belong to
// something that is not in the tree.
func (parser *parser) loseNames(start int) {
	for position := start; position < parser.position; position++ {
		token := parser.tokens[position]
		if token.Kind != TokenName {
			continue
		}
		name := token.Text(parser.source)
		if isReservedName(name) {
			continue
		}
		if parser.tree.LostNames == nil {
			parser.tree.LostNames = make(map[string]bool)
		}
		parser.tree.LostNames[string(name)] = true
	}
}

func (parser *parser) parseTopLevel() {
	start := parser.position
	switch parser.kind() {
	case TokenImport:
		parser.parseImport()
	case TokenExport:
		parser.advance()
		if parser.kind() == TokenImport {
			parser.fail(CodeExportMisplaced, "an import cannot be exported", "remove 'export'")
			return
		}
		parser.parseDeclaration(start, true)
	case TokenSemicolon:
		parser.note(CodeStrayToken, "unexpected ';'", "remove it; a struct or a function does not end with ';'")
		parser.advance()
	case TokenRightBrace:
		parser.note(CodeStrayToken, "unexpected '}'", "")
		parser.advance()
	default:
		parser.parseDeclaration(start, false)
	}
}

func (parser *parser) addDeclaration(kind DeclarationKind, index int) {
	parser.tree.Declarations = append(parser.tree.Declarations, Declaration{Kind: kind, Index: uint32(index)})
}

func (parser *parser) parseDeclaration(start int, exported bool) {
	switch parser.kind() {
	case TokenConst:
		parser.parseConstant(start, exported)
	case TokenStruct:
		parser.parseStructure(start, exported)
	case TokenName:
		if parser.atWord("enum") && parser.kindAt(parser.position+1) == TokenName && parser.kindAt(parser.position+2) == TokenLeftBrace {
			parser.parseEnum(start, exported)
			return
		}
		if parser.startsFunctionType() {
			parser.parseFunctionType(start, exported)
			return
		}
		isInline := parser.startsInlineFunction()
		if isInline {
			parser.advance()
			isFunctionResult := parser.kind() == TokenName && !parser.startsFunctionType()
			if !isFunctionResult {
				parser.fail(CodeInlineMisplaced, "'inline' marks a function, but "+parser.describeCurrent()+" follows", inlineMisplacedHelp)
				return
			}
		}
		parser.constructHelp = parser.wordHelp()
		parser.parseFunctionOrGlobal(start, exported, isInline)
	case TokenIf, TokenElse, TokenWhile, TokenBreak, TokenContinue, TokenReturn, TokenLeftBrace:
		parser.fail(CodeExpectedDeclaration, "expected a declaration, found "+parser.describeCurrent(), "statements belong inside a function")
	case TokenExport:
		parser.fail(CodeExportMisplaced, "'export' is written once", "")
	default:
		parser.fail(CodeExpectedDeclaration, "expected a declaration, found "+parser.describeCurrent(), "")
	}
}

func (parser *parser) parseImport() {
	start := parser.position
	parser.advance()
	name := parser.expectName("the name of the import")
	if parser.failed {
		return
	}
	if parser.kind() != TokenString {
		parser.fail(CodeExpectedToken, "expected a string with the file or host module, found "+parser.describeCurrent(), `write import name "file.bokki";`)
		return
	}
	path := parser.tokenSpan(parser.position)
	parser.advance()
	declaration := Import{Name: name, Path: path}
	switch parser.kind() {
	case TokenSemicolon:
		parser.advance()
	case TokenLeftBrace:
		parser.advance()
		declaration.IsHost = true
		first := len(parser.tree.Prototypes)
		for parser.kind() != TokenRightBrace && parser.kind() != TokenEnd {
			before := parser.position
			parser.parsePrototype()
			parser.recoverInsideBraces(before)
		}
		parser.expect(TokenRightBrace, "}")
		declaration.Prototypes = Range{Start: uint32(first), Count: uint32(len(parser.tree.Prototypes) - first)}
	default:
		parser.fail(CodeExpectedToken, "expected ';' or '{', found "+parser.describeCurrent(), "")
	}
	if parser.failed {
		return
	}
	declaration.Span = parser.spanFrom(start)
	parser.tree.Imports = append(parser.tree.Imports, declaration)
	parser.addDeclaration(DeclarationImport, len(parser.tree.Imports)-1)
}

// recoverInsideBraces ends the recovery of a field or a prototype without leaving its braces.
// It tells whether the field or the prototype was lost.
func (parser *parser) recoverInsideBraces(before int) bool {
	wasLost := parser.failed
	if parser.failed {
		parser.synchronize(before, false)
		parser.failed = false
	}
	isStuck := parser.position == before && parser.kind() != TokenRightBrace
	if isStuck {
		parser.advance()
	}
	if wasLost {
		parser.loseNames(before)
	}
	return wasLost
}

func (parser *parser) parsePrototype() {
	start := parser.position
	result := parser.parseType()
	name := parser.expectName("the name of the function")
	parser.expect(TokenLeftParenthesis, "(")
	parameters := parser.parseParameters()
	if parser.failed {
		return
	}
	if parser.kind() == TokenLeftBrace {
		parser.fail(CodePrototypeWithBody, "a host function has no body", "end the prototype with ';'")
		return
	}
	parser.expectSemicolon()
	if parser.failed {
		return
	}
	parser.tree.Prototypes = append(parser.tree.Prototypes, Prototype{Span: parser.spanFrom(start), Result: result, Name: name, Parameters: parameters})
}

// functionTypeWord starts the declaration of a function type. It is no keyword: everywhere else
// it is a name like any other.
const functionTypeWord = "function"

// startsFunctionType tells whether the declaration at the current token is
// "function Result Name ( … ) ;". A type or a variable that is itself called function is
// followed by its name and then by "(", ";" or "=", never by a second name, "*", "[" or ".".
func (parser *parser) startsFunctionType() bool {
	if string(parser.tokens[parser.position].Text(parser.source)) != functionTypeWord || parser.kindAt(parser.position+1) != TokenName {
		return false
	}
	return parser.nameStartsResultType()
}

// After a contextual marker and a name, distinguish a result type from
// the declared name of a function or variable whose type is the marker.
func (parser *parser) nameStartsResultType() bool {
	switch parser.kindAt(parser.position + 2) {
	case TokenLeftParenthesis, TokenSemicolon, TokenAssign, TokenComma:
		return false
	}
	return true
}

// inlineWord marks a function that is inlined at every call of it by name. It is no keyword:
// everywhere else it is a name like any other.
const inlineWord = "inline"

const inlineMisplacedHelp = "write it in front of the result type of a function: inline i32 name(…) { … }"

// startsInlineFunction tells whether the declaration at the current token starts with the
// marker "inline". A type or a variable that is itself called inline is followed by its name
// and then by "(", ";", "=" or ",", or by "*" or "[".
func (parser *parser) startsInlineFunction() bool {
	if string(parser.tokens[parser.position].Text(parser.source)) != inlineWord {
		return false
	}
	switch parser.kindAt(parser.position + 1) {
	case TokenConst, TokenStruct, TokenExport, TokenImport:
		return true
	case TokenName:
		return parser.nameStartsResultType()
	default:
		return false
	}
}

func (parser *parser) parseFunctionType(start int, exported bool) {
	parser.advance()
	result := parser.parseType()
	name := parser.expectName("the name of the function type")
	parser.expect(TokenLeftParenthesis, "(")
	parameters := parser.parseParameters()
	if parser.failed {
		return
	}
	if parser.kind() == TokenLeftBrace {
		parser.fail(CodeFunctionTypeWithBody, "a function type has no body", "end it with ';', or remove 'function' to define a function")
		return
	}
	parser.expectSemicolon()
	if parser.failed {
		return
	}
	parser.tree.FunctionTypes = append(parser.tree.FunctionTypes, FunctionType{Span: parser.spanFrom(start), Result: result, Name: name, Parameters: parameters, Exported: exported})
	parser.addDeclaration(DeclarationFunctionType, len(parser.tree.FunctionTypes)-1)
}

// parseParameters reads the parameters and the closing parenthesis.
func (parser *parser) parseParameters() Range {
	first := len(parser.tree.Parameters)
	if parser.failed {
		return Range{}
	}
	for parser.kind() != TokenRightParenthesis {
		start := parser.position
		isVoidAlone := first == len(parser.tree.Parameters) && parser.kind() == TokenName && parser.kindAt(start+1) == TokenRightParenthesis && string(parser.tokens[start].Text(parser.source)) == "void"
		if isVoidAlone {
			parser.advance()
			parser.fail(CodeExpectedName, "expected the name of the parameter, found ')'", "a function without parameters has empty parentheses: write () instead of (void)")
			return Range{}
		}
		parameterType := parser.parseType()
		name := parser.expectName("the name of the parameter")
		if parser.failed {
			return Range{}
		}
		parser.tree.Parameters = append(parser.tree.Parameters, TypedName{Span: parser.spanFrom(start), Type: parameterType, Name: name})
		if parser.kind() != TokenComma {
			break
		}
		parser.advance()
		if parser.kind() == TokenRightParenthesis {
			parser.fail(CodeExpectedType, "expected a parameter after ',', found ')'", "")
			return Range{}
		}
	}
	if !parser.expect(TokenRightParenthesis, ")") {
		return Range{}
	}
	return Range{Start: uint32(first), Count: uint32(len(parser.tree.Parameters) - first)}
}

func (parser *parser) parseConstant(start int, exported bool) {
	parser.advance()
	constantType := parser.parseType()
	name := parser.expectName("the name of the constant")
	if parser.failed {
		return
	}
	if parser.kind() != TokenAssign {
		parser.fail(CodeExpectedToken, "expected '=', found "+parser.describeCurrent(), "a constant always has a value")
		return
	}
	parser.advance()
	value := parser.parseExpression()
	parser.expectSemicolon()
	if parser.failed {
		return
	}
	parser.tree.Constants = append(parser.tree.Constants, Constant{Span: parser.spanFrom(start), Type: constantType, Name: name, Value: value, Exported: exported})
	parser.addDeclaration(DeclarationConstant, len(parser.tree.Constants)-1)
}

func (parser *parser) parseStructure(start int, exported bool) {
	parser.advance()
	name := parser.expectName("the name of the structure")
	parser.expect(TokenLeftBrace, "{")
	if parser.failed {
		return
	}
	first := len(parser.tree.Fields)
	hasLostField := false
	for parser.kind() != TokenRightBrace && parser.kind() != TokenEnd {
		fieldStart := parser.position
		fieldType := parser.parseType()
		fieldName := parser.expectName("the name of the field")
		if !parser.failed && parser.kind() == TokenComma {
			parser.fail(CodeSeveralDeclarations, "one field is declared at a time", "write the type again for each field")
		}
		if !parser.failed && parser.kind() == TokenAssign {
			parser.fail(CodeExpectedToken, "expected ';', found '='", "a field has no initial value")
		}
		parser.expectSemicolon()
		if !parser.failed {
			parser.tree.Fields = append(parser.tree.Fields, TypedName{Span: parser.spanFrom(fieldStart), Type: fieldType, Name: fieldName})
		}
		hasLostField = parser.recoverInsideBraces(fieldStart) || hasLostField
	}
	if !parser.expect(TokenRightBrace, "}") {
		return
	}
	if hasLostField {
		// A structure without one of its fields would have another size and another make:
		// it is left out as a whole, and its name is one that was lost.
		parser.loseNames(start)
		return
	}
	fields := Range{Start: uint32(first), Count: uint32(len(parser.tree.Fields) - first)}
	parser.tree.Structures = append(parser.tree.Structures, Structure{Span: parser.spanFrom(start), Name: name, Fields: fields, Exported: exported})
	parser.addDeclaration(DeclarationStructure, len(parser.tree.Structures)-1)
}

func (parser *parser) parseFunctionOrGlobal(start int, exported bool, isInline bool) {
	declaredType := parser.parseType()
	name := parser.expectName("a name after the type")
	if parser.failed {
		return
	}
	if parser.kind() != TokenLeftParenthesis && isInline {
		parser.fail(CodeInlineMisplaced, "'inline' marks a function, but this declares a variable", "remove 'inline'")
		return
	}
	if parser.kind() != TokenLeftParenthesis {
		index, succeeded := parser.parseVariableRest(start, declaredType, name)
		if succeeded {
			parser.tree.Variables[index].IsGlobal = true
			parser.tree.Variables[index].Exported = exported
			parser.addDeclaration(DeclarationVariable, int(index))
		}
		return
	}
	parser.advance()
	parameters := parser.parseParameters()
	if parser.failed {
		return
	}
	if parser.kind() == TokenSemicolon {
		parser.fail(CodeFunctionWithoutBody, "a function needs a body", "prototypes appear only inside a host import block; definitions may come in any order")
		return
	}
	firstLocal := len(parser.tree.Variables)
	body := parser.parseBody("a function")
	if parser.failed {
		return
	}
	parser.tree.Functions = append(parser.tree.Functions, Function{Span: parser.spanFrom(start), Result: declaredType, Name: name, Parameters: parameters, Body: body, Exported: exported, Inline: isInline, localCount: uint32(len(parser.tree.Variables) - firstLocal)})
	parser.addDeclaration(DeclarationFunction, len(parser.tree.Functions)-1)
}

// parseVariableRest reads what follows "type name" in a variable declaration.
func (parser *parser) parseVariableRest(start int, declaredType TypeIndex, name Span) (uint32, bool) {
	variable := Variable{Type: declaredType, Name: name}
	switch parser.kind() {
	case TokenAssign:
		parser.advance()
		if parser.kind() == TokenLeftBrace {
			variable.HasList = true
			variable.List = parser.parseList()
		} else {
			variable.Value = parser.parseExpression()
		}
	case TokenSemicolon, TokenComma:
	default:
		if parser.kind().IsAssignment() {
			parser.fail(CodeExpectedToken, "expected '=' or ';', found "+parser.describeCurrent(), "a declaration starts with a type followed by a name; 'a * b' declares the pointer b")
		} else if parser.kind() == TokenLeftParenthesis {
			parser.fail(CodeDeclarationInFunction, "a function cannot be declared inside a function", "")
		}
	}
	if parser.failed {
		return 0, false
	}
	if parser.kind() == TokenComma {
		parser.fail(CodeSeveralDeclarations, "one variable is declared in a statement", "write a separate declaration for each variable")
		return 0, false
	}
	parser.expectSemicolon()
	if parser.failed {
		return 0, false
	}
	variable.Span = parser.spanFrom(start)
	parser.tree.Variables = append(parser.tree.Variables, variable)
	return uint32(len(parser.tree.Variables) - 1), true
}

// parseList reads "{ expression { , expression } }".
func (parser *parser) parseList() Range {
	parser.advance()
	mark := len(parser.expressionScratch)
	for {
		element := parser.parseExpression()
		if parser.failed {
			break
		}
		parser.expressionScratch = append(parser.expressionScratch, element)
		if parser.kind() != TokenComma {
			break
		}
		parser.advance()
	}
	parser.expect(TokenRightBrace, "}")
	return parser.takeExpressions(mark)
}

func (parser *parser) takeExpressions(mark int) Range {
	if parser.failed {
		parser.expressionScratch = parser.expressionScratch[:mark]
		return Range{}
	}
	first := len(parser.tree.ExpressionLists)
	parser.tree.ExpressionLists = append(parser.tree.ExpressionLists, parser.expressionScratch[mark:]...)
	count := len(parser.expressionScratch) - mark
	parser.expressionScratch = parser.expressionScratch[:mark]
	return Range{Start: uint32(first), Count: uint32(count)}
}

// ───────────────────────────── types ─────────────────────────────

func (parser *parser) addType(node TypeNode) TypeIndex {
	parser.tree.Types = append(parser.tree.Types, node)
	return TypeIndex(len(parser.tree.Types) - 1)
}

// parseType reads typename { "*" } [ "[" [ expression ] "]" ].
func (parser *parser) parseType() TypeIndex {
	if parser.failed {
		return 0
	}
	if parser.kind() == TokenConst {
		parser.noteConstQualifier()
	}
	start := parser.position
	if parser.kind() != TokenName {
		help := ""
		if parser.kind() == TokenStruct {
			help = "a structure type is written with its name alone, without 'struct'"
		}
		parser.fail(CodeExpectedType, "expected a type, found "+parser.describeCurrent(), help)
		return 0
	}
	named := TypeNode{Kind: TypeNamed, Name: parser.tokenSpan(parser.position)}
	parser.advance()
	if parser.kind() == TokenDot {
		parser.advance()
		named.Module = named.Name
		named.Name = parser.expectName("a type name after '.'")
		if parser.failed {
			return 0
		}
	}
	named.Span = parser.spanFrom(start)
	result := parser.addType(named)
	for parser.kind() == TokenStar {
		parser.advance()
		result = parser.addType(TypeNode{Span: parser.spanFrom(start), Kind: TypePointer, Element: result})
	}
	if parser.kind() != TokenLeftBracket {
		return result
	}
	parser.advance()
	if parser.kind() == TokenRightBracket {
		parser.advance()
		result = parser.addType(TypeNode{Span: parser.spanFrom(start), Kind: TypeSlice, Element: result})
	} else {
		count := parser.parseExpression()
		if !parser.expect(TokenRightBracket, "]") {
			return 0
		}
		result = parser.addType(TypeNode{Span: parser.spanFrom(start), Kind: TypeArray, Element: result, Count: count})
	}
	switch parser.kind() {
	case TokenLeftBracket:
		parser.fail(CodeExpectedName, "a type has at most one pair of brackets", "arrays of arrays do not exist; use one array and write m[row * 4 + column]")
		return 0
	case TokenStar:
		parser.fail(CodeExpectedName, "'*' cannot follow the brackets of a type", "pointers are written before the brackets, as in u8*[]")
		return 0
	}
	return result
}

// noteConstQualifier reports the "const" of C in front of the type of a parameter, a variable
// or a field and passes it, so that the declaration is read as if the word were not there.
func (parser *parser) noteConstQualifier() {
	parser.note(CodeDeclarationInFunction, "'const' is only for top-level constants; remove it", "'const' does not qualify a type: a parameter, a local variable, a field and what a pointer leads to can always be written")
	parser.advance()
}

// ───────────────────────────── statements ─────────────────────────────

func (parser *parser) addStatement(node StatementNode) StatementIndex {
	if parser.failed {
		return 0
	}
	parser.tree.Statements = append(parser.tree.Statements, node)
	return StatementIndex(len(parser.tree.Statements) - 1)
}

// parseBody reads the block that an if, an else, a while or a function must have.
func (parser *parser) parseBody(owner string) StatementIndex {
	if parser.failed {
		return 0
	}
	if parser.kind() != TokenLeftBrace {
		parser.fail(CodeBodyNeedsBraces, "the body of "+owner+" is a block, but found "+parser.describeCurrent(), "wrap the body in { }, even when it is one statement")
		return 0
	}
	return parser.parseBlock()
}

func (parser *parser) parseBlock() StatementIndex {
	start := parser.position
	parser.advance()
	mark := len(parser.statementScratch)
	for parser.kind() != TokenRightBrace && parser.kind() != TokenEnd {
		before := parser.position
		parser.constructHelp = ""
		statement := parser.parseStatement()
		if parser.failed {
			parser.synchronize(before, false)
			parser.failed = false
		} else if statement != 0 {
			parser.statementScratch = append(parser.statementScratch, statement)
		}
		isStuck := parser.position == before && parser.kind() != TokenRightBrace
		if isStuck {
			parser.advance()
		}
	}
	parser.constructHelp = ""
	if parser.kind() == TokenEnd {
		parser.fail(CodeExpectedToken, "expected '}', found the end of the file", "a block opened with '{' is not closed")
	} else {
		parser.advance()
	}
	first := len(parser.tree.StatementLists)
	count := len(parser.statementScratch) - mark
	if !parser.failed {
		parser.tree.StatementLists = append(parser.tree.StatementLists, parser.statementScratch[mark:]...)
	}
	parser.statementScratch = parser.statementScratch[:mark]
	return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementBlock, Children: Range{Start: uint32(first), Count: uint32(count)}})
}

// synchronize skips the statement or declaration that failed. It scans again from the first token
// of the item so that it can pair parentheses and braces, and it stops past the ";" that ends the
// item or past the block the item ends with. A ";" inside open parentheses ends the item only at
// the end of a line. Inside a block it stops in front of the "}" that closes the block; at the
// top level it also stops in front of a keyword that starts the next declaration.
func (parser *parser) synchronize(start int, isTopLevel bool) {
	if parser.kind() == TokenEnd {
		return
	}
	failedAt := parser.position
	parser.position = start
	braces := 0
	parentheses := 0
	for {
		isPast := parser.position >= failedAt
		switch parser.kind() {
		case TokenEnd:
			return
		case TokenLeftParenthesis:
			parentheses++
			parser.advance()
		case TokenRightParenthesis:
			if parentheses > 0 {
				parentheses--
			}
			parser.advance()
		case TokenSemicolon:
			parser.advance()
			endsItem := parentheses == 0 || parser.startsLine(parser.position)
			if braces == 0 && isPast && endsItem {
				return
			}
		case TokenLeftBrace:
			braces++
			parser.advance()
		case TokenRightBrace:
			closesEnclosingBlock := braces == 0 && isPast && !isTopLevel
			if closesEnclosingBlock {
				return
			}
			if braces > 0 {
				braces--
			}
			parser.advance()
			if braces == 0 && isPast && parser.kind() != TokenElse {
				if parser.kind() == TokenSemicolon {
					parser.advance()
				}
				return
			}
		case TokenImport, TokenExport, TokenConst, TokenStruct:
			startsNextDeclaration := isTopLevel && braces == 0 && isPast && parser.position > start
			if startsNextDeclaration {
				return
			}
			parser.advance()
		default:
			parser.advance()
		}
	}
}

func (parser *parser) parseStatement() StatementIndex {
	if !parser.enter() {
		parser.leave()
		return 0
	}
	defer parser.leave()
	start := parser.position
	switch parser.kind() {
	case TokenLeftBrace:
		return parser.parseBlock()
	case TokenIf:
		return parser.parseIf()
	case TokenWhile:
		parser.advance()
		parser.expect(TokenLeftParenthesis, "(")
		condition := parser.parseExpression()
		parser.expect(TokenRightParenthesis, ")")
		body := parser.parseBody("'while'")
		return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementWhile, Value: condition, Body: body})
	case TokenBreak:
		parser.advance()
		parser.expectSemicolon()
		return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementBreak})
	case TokenContinue:
		parser.advance()
		parser.expectSemicolon()
		return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementContinue})
	case TokenReturn:
		parser.advance()
		var value ExpressionIndex
		if parser.kind() != TokenSemicolon {
			value = parser.parseExpression()
		}
		parser.expectSemicolon()
		return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementReturn, Value: value})
	case TokenElse:
		parser.fail(CodeElseWithoutIf, "'else' does not follow the block of an 'if'", "")
		return 0
	case TokenConst:
		parser.noteConstQualifier()
	case TokenStruct, TokenImport, TokenExport:
		parser.fail(CodeDeclarationInFunction, parser.describeCurrent()+" is allowed only at the top level of a file", "move the declaration out of the function")
		return 0
	case TokenSemicolon:
		parser.note(CodeStrayToken, "unexpected ';'", "remove it; there is no empty statement")
		parser.advance()
		return 0
	case TokenName:
		switch string(parser.tokens[parser.position].Text(parser.source)) {
		case "case", "default":
			if parser.startsArm() {
				parser.fail(CodeConditionalOperator, "'"+string(parser.tokens[parser.position].Text(parser.source))+"' and ':' belong to switch", "place the label inside a switch, or use a chain of if and else")
				return 0
			}
		case "for":
			if parser.startsForLoop() {
				return parser.parseFor()
			}
		case "switch":
			if parser.startsSwitch() {
				return parser.parseSwitch()
			}
		case "do":
			if parser.startsDoLoop() {
				return parser.skipDoLoop()
			}
		}
		parser.constructHelp = parser.wordHelp()
	}
	if parser.startsVariable() {
		declaredType := parser.parseType()
		name := parser.expectName("a name after the type")
		if parser.failed {
			return 0
		}
		index, succeeded := parser.parseVariableRest(start, declaredType, name)
		if !succeeded {
			return 0
		}
		return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementVariable, Variable: index})
	}
	return parser.parseAssignmentOrCall(start, false)
}

// forLoopHeaderEnd gives the position after the ")" that closes the header of a "for" loop of C
// at the current token: the word for, "(", and a ";" inside the parentheses, which no call of
// a function named for can hold. It gives 0 when the statement is no such loop.
func (parser *parser) forLoopHeaderEnd() int {
	isFor := string(parser.tokens[parser.position].Text(parser.source)) == "for" && parser.kindAt(parser.position+1) == TokenLeftParenthesis
	if !isFor {
		return 0
	}
	depth := 0
	hasSemicolon := false
	for position := parser.position + 1; ; position++ {
		switch parser.kindAt(position) {
		case TokenEnd, TokenRightBrace:
			return 0
		case TokenLeftBrace:
			if parser.kindAt(position-1) != TokenAssign {
				return 0
			}
			for parser.kindAt(position) != TokenRightBrace {
				if parser.kindAt(position) == TokenEnd {
					return 0
				}
				position++
			}
		case TokenLeftParenthesis:
			depth++
		case TokenSemicolon:
			hasSemicolon = hasSemicolon || depth == 1
		case TokenRightParenthesis:
			depth--
			if depth == 0 {
				if hasSemicolon {
					return position + 1
				}
				return 0
			}
		}
	}
}

func (parser *parser) startsForLoop() bool {
	return parser.forLoopHeaderEnd() != 0
}

func (parser *parser) startsDoLoop() bool {
	return string(parser.tokens[parser.position].Text(parser.source)) == "do" && parser.kindAt(parser.position+1) == TokenLeftBrace
}

// skipDoLoop reports a "do { … } while (…);" loop of C once, reads its body like any block and
// passes the condition that follows it.
func (parser *parser) skipDoLoop() StatementIndex {
	parser.note(CodeAbsentConstruct, "'do' does not exist; write the loop with while", "write while (true) { …; if (!(condition)) { break; } }")
	parser.advance()
	body := parser.parseBlock()
	if parser.failed || parser.kind() != TokenWhile || parser.kindAt(parser.position+1) != TokenLeftParenthesis {
		return body
	}
	depth := 0
	for position := parser.position + 1; ; position++ {
		switch parser.kindAt(position) {
		case TokenEnd, TokenLeftBrace, TokenRightBrace, TokenSemicolon:
			return body
		case TokenLeftParenthesis:
			depth++
		case TokenRightParenthesis:
			depth--
			if depth == 0 {
				parser.position = position + 1
				if parser.kind() == TokenSemicolon {
					parser.advance()
				}
				return body
			}
		}
	}
}

// startsVariable looks ahead for "type name", which is what makes a statement a declaration.
// No valid assignment or call starts that way, so the parser never needs to know which names are types.
func (parser *parser) startsVariable() bool {
	position := parser.position
	if parser.kindAt(position) != TokenName {
		return false
	}
	position++
	if parser.kindAt(position) == TokenDot && parser.kindAt(position+1) == TokenName {
		position += 2
	}
	for parser.kindAt(position) == TokenStar {
		position++
	}
	for parser.kindAt(position) == TokenLeftBracket {
		depth := 0
		for {
			kind := parser.kindAt(position)
			isOutside := kind == TokenEnd || kind == TokenSemicolon || kind == TokenLeftBrace || kind == TokenRightBrace
			if isOutside {
				return false
			}
			position++
			if kind == TokenLeftBracket {
				depth++
			} else if kind == TokenRightBracket {
				depth--
				if depth == 0 {
					break
				}
			}
		}
	}
	following := parser.kindAt(position)
	return following == TokenName || following.IsKeyword()
}

func (parser *parser) parseIf() StatementIndex {
	start := parser.position
	parser.advance()
	parser.expect(TokenLeftParenthesis, "(")
	condition := parser.parseExpression()
	parser.expect(TokenRightParenthesis, ")")
	body := parser.parseBody("'if'")
	var alternative StatementIndex
	if !parser.failed && parser.kind() == TokenElse {
		parser.advance()
		if parser.kind() == TokenIf {
			if parser.enter() {
				alternative = parser.parseIf()
			}
			parser.leave()
		} else {
			alternative = parser.parseBody("'else'")
		}
	}
	return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementIf, Value: condition, Body: body, Else: alternative})
}

func (parser *parser) parseAssignmentOrCall(start int, step bool) StatementIndex {
	target := parser.parseUnary()
	if parser.failed {
		return 0
	}
	operator := parser.kind()
	if operator.IsAssignment() {
		parser.advance()
		value := parser.parseExpression()
		if !step {
			parser.expectSemicolon()
		}
		return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementAssignment, Operator: operator, Target: target, Value: value})
	}
	isCall := parser.tree.Expressions[target].Kind == ExpressionCall
	if isCall && (operator == TokenSemicolon || binaryLevel(operator) == 0) {
		if !step {
			parser.expectSemicolon()
		}
		return parser.addStatement(StatementNode{Span: parser.spanFrom(start), Kind: StatementCall, Value: target})
	}
	if operator == TokenSemicolon || binaryLevel(operator) != 0 {
		parser.fail(CodeExpectedStatement, "a statement is a declaration, an assignment, a call or control flow; a value alone is not a statement", "")
		return 0
	}
	parser.fail(CodeExpectedStatement, "expected an assignment or a call, found "+parser.describeCurrent(), "")
	return 0
}

// ───────────────────────────── expressions ─────────────────────────────

func (parser *parser) addExpression(node ExpressionNode) ExpressionIndex {
	if parser.failed {
		return 0
	}
	depth := uint16(0)
	deepen := func(child ExpressionIndex) {
		if child != 0 && int(child) < len(parser.expressionDepths) && parser.expressionDepths[child] > depth {
			depth = parser.expressionDepths[child]
		}
	}
	deepen(node.Left)
	deepen(node.Right)
	if node.Kind == ExpressionCall {
		for _, argument := range parser.tree.ExpressionList(node.Arguments) {
			deepen(argument)
		}
	}
	depth++
	if depth > maximumExpressionDepth && !parser.failed {
		parser.fail(CodeNestingTooDeep, "the expression is too long a chain: more than "+unsignedText(maximumExpressionDepth)+" expressions lie inside one another", "split the chain: compute a part of it into a variable first")
		depth = 0
	}
	parser.expressionDepths = append(parser.expressionDepths, depth)
	// Children are complete here. Classify once so type inference never walks
	// the same prefix again for every operator in a long expression.
	node.literalOnly, node.usesReal = parser.literalProperties(&node)
	parser.tree.Expressions = append(parser.tree.Expressions, node)
	return ExpressionIndex(len(parser.tree.Expressions) - 1)
}

// binaryLevel gives the grammar level of a binary operator, 1 for "||" up to 10 for "* / %".
// A higher level binds first. 0 means the token is not a binary operator.
func binaryLevel(kind TokenKind) int {
	switch kind {
	case TokenPipePipe:
		return 1
	case TokenAmpersandAmpersand:
		return 2
	case TokenPipe:
		return 3
	case TokenCaret:
		return 4
	case TokenAmpersand:
		return 5
	case TokenEqual, TokenNotEqual:
		return 6
	case TokenLess, TokenLessEqual, TokenGreater, TokenGreaterEqual:
		return 7
	case TokenShiftLeft, TokenShiftRight:
		return 8
	case TokenPlus, TokenMinus:
		return 9
	case TokenStar, TokenSlash, TokenPercent:
		return 10
	}
	return 0
}

func (parser *parser) parseExpression() ExpressionIndex {
	if parser.failed {
		return 0
	}
	result := parser.parseBinary(1)
	if !parser.failed && parser.kind().IsAssignment() {
		help := "an assignment is a statement of its own"
		if parser.kind() == TokenAssign {
			help = "to compare write ==; an assignment is a statement of its own"
		}
		parser.fail(CodeAssignmentInside, "an assignment is not an expression", help)
		return 0
	}
	return result
}

// parseBinary reads the operators of the given level and above. All of them group from the left.
func (parser *parser) parseBinary(lowestLevel int) ExpressionIndex {
	start := parser.position
	left := parser.parseUnary()
	for !parser.failed {
		operator := parser.kind()
		level := binaryLevel(operator)
		if level == 0 || level < lowestLevel {
			break
		}
		parser.advance()
		right := parser.parseBinary(level + 1)
		left = parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionBinary, Operator: operator, Left: left, Right: right})
	}
	return left
}

func (parser *parser) parseUnary() ExpressionIndex {
	if !parser.enter() {
		parser.leave()
		return 0
	}
	defer parser.leave()
	operator := parser.kind()
	switch operator {
	case TokenMinus, TokenBang, TokenTilde, TokenStar, TokenAmpersand:
		start := parser.position
		parser.advance()
		operand := parser.parseUnary()
		return parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionUnary, Operator: operator, Left: operand})
	}
	return parser.parsePostfix()
}

func (parser *parser) parsePostfix() ExpressionIndex {
	start := parser.position
	result := parser.parsePrimary()
	for !parser.failed {
		switch parser.kind() {
		case TokenLeftParenthesis:
			parser.advance()
			arguments := parser.parseArguments()
			result = parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionCall, Left: result, Arguments: arguments})
		case TokenLeftBracket:
			parser.advance()
			index := parser.parseExpression()
			parser.expect(TokenRightBracket, "]")
			result = parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionIndexed, Left: result, Right: index})
		case TokenDot:
			parser.advance()
			name := parser.expectName("a member name after '.'")
			result = parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionMember, Left: result, Name: name})
		default:
			return result
		}
	}
	return 0
}

// parseArguments reads the arguments and the closing parenthesis of a call.
func (parser *parser) parseArguments() Range {
	mark := len(parser.expressionScratch)
	if parser.kind() != TokenRightParenthesis {
		for {
			argument := parser.parseExpression()
			if parser.failed {
				break
			}
			parser.expressionScratch = append(parser.expressionScratch, argument)
			if parser.kind() != TokenComma {
				break
			}
			parser.advance()
		}
	}
	parser.expect(TokenRightParenthesis, ")")
	return parser.takeExpressions(mark)
}

func (parser *parser) parsePrimary() ExpressionIndex {
	if parser.failed {
		return 0
	}
	start := parser.position
	literal := ExpressionInvalid
	switch parser.kind() {
	case TokenInteger:
		literal = ExpressionInteger
	case TokenReal:
		literal = ExpressionReal
	case TokenCharacter:
		literal = ExpressionCharacter
	case TokenString:
		literal = ExpressionString
	case TokenName:
		return parser.parseNamePrimary()
	case TokenLeftParenthesis:
		parser.advance()
		inner := parser.parseExpression()
		parser.expect(TokenRightParenthesis, ")")
		if parser.failed {
			return 0
		}
		isName := parser.tree.Expressions[inner].Kind == ExpressionName
		next := parser.kind()
		startsOperand := next == TokenName || next == TokenInteger || next == TokenReal || next == TokenCharacter || next == TokenString
		if isName && startsOperand {
			typeName := string(parser.tree.Expressions[inner].Text(parser.source))
			parser.fail(CodeParenthesizedType, "expected an operator after ')', found "+parser.describeCurrent(), "a conversion is written cast("+typeName+", value)")
			return 0
		}
		return parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionParenthesized, Left: inner})
	case TokenDot:
		help := ""
		if parser.kindAt(parser.position+1) == TokenInteger {
			help = "a real literal needs a digit on both sides of the point; write 0.5, not .5"
		}
		parser.fail(CodeExpectedExpression, "expected an expression, found '.'", help)
		return 0
	default:
		parser.fail(CodeExpectedExpression, "expected an expression, found "+parser.describeCurrent(), "")
		return 0
	}
	parser.advance()
	return parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: literal})
}

// parseNamePrimary reads a name, or size(type) and cast(type, expression), the two places where
// a type appears inside an expression.
func (parser *parser) parseNamePrimary() ExpressionIndex {
	start := parser.position
	name := parser.tokenSpan(start)
	parser.advance()
	if parser.kind() != TokenLeftParenthesis {
		return parser.addExpression(ExpressionNode{Span: name, Kind: ExpressionName, Name: name})
	}
	switch string(name.Text(parser.source)) {
	case "size":
		parser.advance()
		measured := parser.parseType()
		parser.expect(TokenRightParenthesis, ")")
		return parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionSize, Type: measured})
	case "cast":
		parser.advance()
		target := parser.parseType()
		parser.expect(TokenComma, ",")
		value := parser.parseExpression()
		parser.expect(TokenRightParenthesis, ")")
		return parser.addExpression(ExpressionNode{Span: parser.spanFrom(start), Kind: ExpressionCast, Type: target, Left: value})
	}
	return parser.addExpression(ExpressionNode{Span: name, Kind: ExpressionName, Name: name})
}
