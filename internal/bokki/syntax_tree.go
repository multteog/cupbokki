package bokki

// The syntax tree of one file is a set of flat arrays. Nodes hold no pointers; they refer to each
// other by number. Number 0 of Types, Expressions and Statements is never a real node and means
// "none". Every node carries the offset and length of its source text, and every name is a Span
// into the source of its file.
//
// A tree parsed from a file with syntax errors is still well formed, but the declarations and
// statements that failed are left out and unreferenced nodes may remain in the arrays.

// Span is a piece of the source: source[Offset : Offset+Length].
type Span struct {
	Offset uint32
	Length uint32
}

// End returns the offset just past the span.
func (span Span) End() uint32 {
	return span.Offset + span.Length
}

// Text returns the bytes of the span inside source.
func (span Span) Text(source []byte) []byte {
	return source[span.Offset : span.Offset+span.Length]
}

// IsEmpty reports whether the span is absent, as for the module part of a plain type name.
func (span Span) IsEmpty() bool {
	return span.Length == 0
}

// Range selects Count neighbouring elements of one of the tree's arrays, starting at Start.
type Range struct {
	Start uint32
	Count uint32
}

type (
	TypeIndex       int32
	ExpressionIndex int32
	StatementIndex  int32
)

type TypeKind uint8

const (
	TypeInvalid TypeKind = iota
	// TypeNamed is "name" or "module.name". Name is the type name, Module the part before the dot.
	TypeNamed
	// TypePointer is "Element*".
	TypePointer
	// TypeSlice is "Element[]".
	TypeSlice
	// TypeArray is "Element[Count]".
	TypeArray
)

// TypeNode is a type as it is written in the source.
type TypeNode struct {
	Span
	Kind    TypeKind
	Module  Span
	Name    Span
	Element TypeIndex
	Count   ExpressionIndex
}

type ExpressionKind uint8

const (
	ExpressionInvalid ExpressionKind = iota
	// ExpressionInteger, ExpressionReal, ExpressionCharacter and ExpressionString are literals;
	// the span is the literal. See DecodeIntegerLiteral, DecodeRealLiteral,
	// DecodeCharacterLiteral and DecodeStringLiteral.
	ExpressionInteger
	ExpressionReal
	ExpressionCharacter
	ExpressionString
	// ExpressionName is a single name, including true, false, null and the other reserved names.
	ExpressionName
	// ExpressionParenthesized is "( Left )".
	ExpressionParenthesized
	// ExpressionUnary is "Operator Left" with TokenMinus, TokenBang, TokenTilde, TokenStar or TokenAmpersand.
	ExpressionUnary
	// ExpressionBinary is "Left Operator Right".
	ExpressionBinary
	// ExpressionCall is "Left ( Arguments )". Left is the callee, for example a name or a member.
	ExpressionCall
	// ExpressionIndexed is "Left [ Right ]".
	ExpressionIndexed
	// ExpressionMember is "Left . Name".
	ExpressionMember
	// ExpressionSize is "size ( Type )".
	ExpressionSize
	// ExpressionCast is "cast ( Type , Left )".
	ExpressionCast
)

// ExpressionNode is one expression. Which fields are used depends on Kind.
type ExpressionNode struct {
	Span
	Kind        ExpressionKind
	Operator    TokenKind
	literalOnly bool
	usesReal    bool
	Left        ExpressionIndex
	Right       ExpressionIndex
	Type        TypeIndex
	Name        Span
	Arguments   Range
}

type StatementKind uint8

const (
	StatementInvalid StatementKind = iota
	// StatementVariable declares the local variable Tree.Variables[Variable].
	StatementVariable
	// StatementAssignment is "Target Operator Value ;" with one of the assignment tokens.
	StatementAssignment
	// StatementCall is "Value ;" where Value is an ExpressionCall.
	StatementCall
	// StatementIf is "if ( Value ) Body [ else Else ]". Body is a block; Else is a block, another if, or none.
	StatementIf
	// StatementWhile is "while ( Value ) Body". Body is a block. For a for-loop Else holds its step.
	StatementWhile
	// StatementBlock is "{ Children }".
	StatementBlock
	StatementBreak
	StatementContinue
	// StatementReturn is "return [ Value ] ;".
	StatementReturn
	// A switch owns a list of arms shaped like ifs. A zero label denotes default.
	StatementSwitch
)

// StatementNode is one statement. Which fields are used depends on Kind.
type StatementNode struct {
	Span
	Kind     StatementKind
	Operator TokenKind
	Target   ExpressionIndex
	Value    ExpressionIndex
	Body     StatementIndex
	Else     StatementIndex
	Variable uint32
	Children Range
}

type DeclarationKind uint8

const (
	DeclarationImport DeclarationKind = iota
	DeclarationConstant
	DeclarationStructure
	DeclarationFunction
	DeclarationVariable
	DeclarationFunctionType
	DeclarationEnum
)

// Declaration is one top level item in source order. Index selects the element of the array
// that belongs to Kind: Imports, Constants, Structures, Functions, Variables, Enums or FunctionTypes.
type Declaration struct {
	Kind  DeclarationKind
	Index uint32
}

// Import is either a module import, `import name "file.bokki";`, or a host import block,
// `import name "module" { prototypes }`. Path is the string literal with its quotes.
type Import struct {
	Span
	Name       Span
	Path       Span
	IsHost     bool
	Prototypes Range
}

// Prototype is one function of a host import block. Parameters selects Tree.Parameters.
type Prototype struct {
	Span
	Result     TypeIndex
	Name       Span
	Parameters Range
}

// Constant is "const Type Name = Value ;".
type Constant struct {
	Span
	Type     TypeIndex
	Name     Span
	Value    ExpressionIndex
	Exported bool
}

// Structure is "struct Name { fields }". Fields selects Tree.Fields.
type Structure struct {
	Span
	Name     Span
	Fields   Range
	Exported bool
}

// Enum groups named i32 constants without changing their storage or ABI.
type Enum struct {
	Span
	Name     Span
	Values   map[string]int32
	Exported bool
}

// FunctionType is "function Result Name ( parameters ) ;": the type of the values that stand
// for a function with these parameters and this result. Parameters selects Tree.Parameters.
type FunctionType struct {
	Span
	Result     TypeIndex
	Name       Span
	Parameters Range
	Exported   bool
}

// TypedName is a field of a structure or a parameter of a function or prototype.
type TypedName struct {
	Span
	Type TypeIndex
	Name Span
}

// Function is "Result Name ( parameters ) Body". Parameters selects Tree.Parameters; Body is a block.
// Inline is set for a function that starts with the marker "inline".
type Function struct {
	Span
	Result     TypeIndex
	Name       Span
	Parameters Range
	Body       StatementIndex
	Exported   bool
	Inline     bool
	// Capacity hint for generation, including declarations in nested scopes.
	localCount uint32
	// IsIncomplete is set for a function inside which a lexical or a syntax error was
	// reported: statements of its body are missing, so it is not checked any further.
	IsIncomplete bool
}

// Variable is a global or a local variable. Value is the initial value or none.
// When HasList is set the initial value is the list "{ a, b, … }" whose elements List selects
// in Tree.ExpressionLists, and Value is none.
type Variable struct {
	Span
	Type     TypeIndex
	Name     Span
	Value    ExpressionIndex
	List     Range
	HasList  bool
	IsGlobal bool
	Exported bool
}

// Tree is the syntax tree of one file.
type Tree struct {
	Types           []TypeNode
	Expressions     []ExpressionNode
	Statements      []StatementNode
	ExpressionLists []ExpressionIndex
	StatementLists  []StatementIndex

	// Declarations lists the top level items in source order.
	Declarations []Declaration
	Imports      []Import
	Prototypes   []Prototype
	Constants    []Constant
	Enums        []Enum
	Structures   []Structure
	Fields       []TypedName
	Functions    []Function
	Parameters   []TypedName
	// Variables holds the globals and the locals; a local is reached through its StatementVariable.
	Variables     []Variable
	FunctionTypes []FunctionType
	// LostNames holds the names in the text of every declaration, field and prototype that a
	// syntax error took out of the tree: one of them may be the name it would have declared,
	// so that a use of such a name is not reported as a name that is not defined. nil in a
	// file without such an error.
	LostNames map[string]bool
}

func newTree(tokenCount int) *Tree {
	expressions := tokenCount/2 + 4
	// Arithmetic-heavy modules often need just over one expression
	// per two tokens. Bound the extra reservation for large inputs.
	expressions += min(tokenCount, 32768) / 16
	tree := &Tree{
		Types:       make([]TypeNode, 1, tokenCount/8+4),
		Expressions: make([]ExpressionNode, 1, expressions),
		Statements:  make([]StatementNode, 1, tokenCount/8+4),
	}
	return tree
}

// ExpressionList returns the expressions a Range of ExpressionLists selects:
// the arguments of a call or the elements of an initial value list.
func (tree *Tree) ExpressionList(selection Range) []ExpressionIndex {
	return tree.ExpressionLists[selection.Start : selection.Start+selection.Count]
}

// StatementList returns the statements a Range of StatementLists selects: the children of a block.
func (tree *Tree) StatementList(selection Range) []StatementIndex {
	return tree.StatementLists[selection.Start : selection.Start+selection.Count]
}

// FieldList returns the fields of a structure.
func (tree *Tree) FieldList(selection Range) []TypedName {
	return tree.Fields[selection.Start : selection.Start+selection.Count]
}

// ParameterList returns the parameters of a function or a prototype.
func (tree *Tree) ParameterList(selection Range) []TypedName {
	return tree.Parameters[selection.Start : selection.Start+selection.Count]
}

// PrototypeList returns the prototypes of a host import block.
func (tree *Tree) PrototypeList(selection Range) []Prototype {
	return tree.Prototypes[selection.Start : selection.Start+selection.Count]
}
