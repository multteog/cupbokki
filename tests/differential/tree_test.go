// Package differential checks the bokki compiler against a second implementation of the
// language: every randomly generated program is printed twice from one tree, as bokki script
// and as JavaScript with the same meaning, and both have to behave alike.
package differential

type typeKind int

const (
	kindI32 typeKind = iota
	kindU32
	kindI64
	kindU64
	kindF32
	kindF64
	kindI8
	kindU8
	kindI16
	kindU16
	kindPointer
	kindSlice
	kindStructure
	kindVector
)

// dataType is one type of the generated language. Types are compared by pointer: the type
// table of a generator hands out one value for each distinct type.
type dataType struct {
	kind      typeKind
	name      string
	size      uint32
	alignment uint32
	element   *dataType
	structure *structure
	lane      *dataType
	laneCount int
}

func (dataType *dataType) isInteger() bool {
	return dataType.kind <= kindU64 || (dataType.kind >= kindI8 && dataType.kind <= kindU16)
}

func (dataType *dataType) isReal() bool {
	return dataType.kind == kindF32 || dataType.kind == kindF64
}

func (dataType *dataType) isScalar() bool {
	return dataType.kind <= kindU16
}

func (dataType *dataType) isSigned() bool {
	switch dataType.kind {
	case kindI32, kindI64, kindI8, kindI16:
		return true
	}
	return false
}

func (dataType *dataType) isWide() bool {
	return dataType.kind == kindI64 || dataType.kind == kindU64
}

// bits is the width of an integer type.
func (dataType *dataType) bits() uint {
	return uint(dataType.size) * 8
}

type field struct {
	name        string
	fieldType   *dataType
	arrayLength uint32
	offset      uint32
}

type structure struct {
	name     string
	module   int
	fields   []*field
	isValue  bool
	dataType *dataType
	// hasVector is true when a vector is among the fields, also of nested structures.
	hasVector bool
}

// pointerFacts is what the generator knows about a pointer or a slice: how many bytes from
// its target on are valid, whether the target lives as long as the program, and whether the
// target holds nothing but integers without padding, so that it may be read as another type.
type pointerFacts struct {
	bytes    uint32
	isStatic bool
	punnable bool
}

type variable struct {
	name         string
	variableType *dataType
	arrayLength  uint32
	inMemory     bool
	isGlobal     bool
	isConstant   bool
	isParameter  bool
	isProtected  bool
	module       int
	facts        pointerFacts
	initial      *node
	list         []*node
	text         string
	// simple is true for a constant that is one literal, whose value the generator knows.
	simple bool
}

type function struct {
	name       string
	module     int
	parameters []*variable
	result     *dataType
	body       []*statement
	cost       int
	isFixed    bool
	isExported bool
	// maximumDepth is greater than zero for a recursive function: its first parameter
	// counts the remaining depth.
	maximumDepth int
}

type operation int

const (
	operationLiteral operation = iota
	operationVariable
	operationUnary
	operationBinary
	operationCompare
	operationLogical
	operationCast
	operationBuiltin
	operationCall
	operationField
	operationIndex
	operationDereference
	operationAddressOf
	operationPointerAdd
	operationMake
	operationSliceMake
	operationSliceAddress
	operationSliceLength
	operationSize
	operationNull
	operationHost
	operationLane
	operationVectorBuiltin
)

// node is one expression. nodeType is the type of its value; for a place that holds a small
// integer, storedType is the type in memory and nodeType the type it widens to.
type node struct {
	operation    operation
	nodeType     *dataType
	storedType   *dataType
	text         string
	operands     []*node
	variable     *variable
	function     *function
	field        *field
	integer      uint64
	real         float64
	typeArgument *dataType
	// isArray marks a variable or a field that is an array: its value is a pointer to the
	// first element.
	isArray bool
	// lanes holds the constant lane numbers a vector built-in function takes last.
	lanes []int
}

type statementKind int

const (
	statementDeclare statementKind = iota
	statementAssign
	statementCall
	statementIf
	statementWhile
	statementBreak
	statementContinue
	statementReturn
	statementBlock
	statementUnreachable
	statementCopy
	statementFill
)

type statement struct {
	kind      statementKind
	variable  *variable
	target    *node
	value     *node
	operator  string
	condition *node
	body      []*statement
	otherwise []*statement
	hasElse   bool
	operands  []*node
}

// exportCall is one call of an exported function from the host after run has returned.
type exportCall struct {
	function  *function
	arguments []*node
}

type program struct {
	calls       []*exportCall
	moduleCount int
	structures  []*structure
	constants   []*variable
	globals     []*variable
	functions   []*function
	run         *function
	usesVectors bool
}

// moduleName is the name a module is imported under, and its file name without the extension.
func moduleName(module int) string {
	if module == 0 {
		return "main"
	}
	if module == runtimeModule {
		return "runtime"
	}
	return "module" + decimal(uint64(module))
}

// runtimeModule is the module with the hand-written helper functions of every program.
const runtimeModule = -1

func decimal(value uint64) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	position := len(digits)
	for value > 0 {
		position--
		digits[position] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[position:])
}
