package differential

import (
	"math"
	"math/rand/v2"
	"strconv"
)

// generator builds one random program. Every choice comes from its own random source, so a
// seed and an index always give the same program.
type generator struct {
	random       *rand.Rand
	program      *program
	counter      int
	scalars      map[typeKind]*dataType
	registers    []*dataType
	stored       []*dataType
	pointerTypes map[*dataType]*dataType
	sliceTypes   map[*dataType]*dataType
	vectorTypes  []*dataType
	v128         *dataType
	cost         int
	limit        int
	selfCalls    int
	prologue     []*statement
	mix          *function
	bits32       *function
	bits64       *function
	clean32      *function
	clean64      *function
	withVectors  bool
}

// scope is where a statement or an expression is generated: the function, the variables in
// sight and how often the code runs at most for one call of the function.
type scope struct {
	function   *function
	module     int
	variables  []*variable
	loopDepth  int
	multiplier int
	depth      int
}

func newGenerator(seed uint64, index uint64) *generator {
	g := &generator{
		random:       rand.New(rand.NewPCG(seed, index)),
		program:      &program{},
		scalars:      map[typeKind]*dataType{},
		pointerTypes: map[*dataType]*dataType{},
		sliceTypes:   map[*dataType]*dataType{},
	}
	names := []string{"i32", "u32", "i64", "u64", "f32", "f64", "i8", "u8", "i16", "u16"}
	sizes := []uint32{4, 4, 8, 8, 4, 8, 1, 1, 2, 2}
	for index, name := range names {
		item := &dataType{kind: typeKind(index), name: name, size: sizes[index], alignment: sizes[index]}
		g.scalars[item.kind] = item
		g.stored = append(g.stored, item)
		if index < 6 {
			g.registers = append(g.registers, item)
		}
	}
	g.installVectorTypes()
	u64 := g.scalars[kindU64]
	u32 := g.scalars[kindU32]
	f32 := g.scalars[kindF32]
	f64 := g.scalars[kindF64]
	fixed := func(name string, parameter *dataType, result *dataType) *function {
		return &function{name: name, module: runtimeModule, parameters: []*variable{{name: "value", variableType: parameter}}, result: result, cost: 1, isFixed: true}
	}
	g.mix = fixed("mix", u64, nil)
	g.bits32 = fixed("bits32", f32, u32)
	g.bits64 = fixed("bits64", f64, u64)
	g.clean32 = fixed("clean32", f32, f32)
	g.clean64 = fixed("clean64", f64, f64)
	return g
}

func (g *generator) chance(percent int) bool {
	return g.random.IntN(100) < percent
}

func (g *generator) below(limit int) int {
	return g.random.IntN(limit)
}

func (g *generator) between(low int, high int) int {
	return low + g.random.IntN(high-low+1)
}

func (g *generator) fresh(prefix string) string {
	g.counter++
	return prefix + decimal(uint64(g.counter))
}

func (g *generator) scalar(kind typeKind) *dataType {
	return g.scalars[kind]
}

func (g *generator) pointerTo(element *dataType) *dataType {
	found, isKnown := g.pointerTypes[element]
	if !isKnown {
		found = &dataType{kind: kindPointer, size: 4, alignment: 4, element: element}
		g.pointerTypes[element] = found
	}
	return found
}

func (g *generator) sliceOf(element *dataType) *dataType {
	found, isKnown := g.sliceTypes[element]
	if !isKnown {
		found = &dataType{kind: kindSlice, size: 8, alignment: 4, element: element}
		g.sliceTypes[element] = found
	}
	return found
}

// registerType is the type a value of dataType has once it is read: the small integers widen.
func (g *generator) registerType(dataType *dataType) *dataType {
	switch dataType.kind {
	case kindI8, kindI16:
		return g.scalar(kindI32)
	case kindU8, kindU16:
		return g.scalar(kindU32)
	}
	return dataType
}

func (g *generator) randomRegister() *dataType {
	return g.registers[g.below(len(g.registers))]
}

func (g *generator) randomStored() *dataType {
	return g.stored[g.below(len(g.stored))]
}

// canSee reports whether code of one module can name what another module declares. The entry
// module imports every other module and no module imports the entry module.
func canSee(from int, owner int) bool {
	return owner != 0 || from == 0
}

// ---------------------------------------------------------------------------------------
// Declarations

func generateProgram(seed uint64, index uint64) *program {
	g := newGenerator(seed, index)
	g.withVectors = len(g.vectorTypes) > 0 && g.chance(35)
	g.program.usesVectors = g.withVectors
	g.program.moduleCount = 1
	if g.chance(45) {
		g.program.moduleCount = g.between(2, 3)
	}
	g.generateStructures()
	g.generateConstants()
	g.generateGlobals()
	functionCount := g.between(2, 9)
	if g.chance(3) {
		// More functions than one byte of a function index holds.
		for count := 0; count < 135; count++ {
			g.generateSmallFunction()
		}
	}
	for count := 0; count < functionCount; count++ {
		g.generateFunction()
	}
	g.generateRun()
	g.generateExportCalls()
	return g.program
}

func (g *generator) declarationModule() int {
	return g.below(g.program.moduleCount)
}

// libraryModule gives the module of a structure: a module every other module can see.
func (g *generator) libraryModule() int {
	if g.program.moduleCount == 1 {
		return 0
	}
	return g.between(1, g.program.moduleCount-1)
}

func (g *generator) generateStructures() {
	count := g.below(5)
	for index := 0; index < count; index++ {
		item := &structure{name: g.fresh("Structure"), module: g.libraryModule(), isValue: true}
		fieldCount := g.between(1, 5)
		offset := uint32(0)
		alignment := uint32(1)
		for fieldIndex := 0; fieldIndex < fieldCount; fieldIndex++ {
			member := &field{name: g.fresh("field")}
			switch {
			case len(g.program.structures) > 0 && g.chance(20):
				member.fieldType = g.program.structures[g.below(len(g.program.structures))].dataType
			case g.withVectors && g.chance(12):
				member.fieldType = g.randomVectorType()
			case g.chance(35):
				member.fieldType = g.randomStored()
			default:
				member.fieldType = g.randomRegister()
			}
			if g.chance(12) {
				member.arrayLength = uint32(g.between(1, 5))
				item.isValue = false
			}
			if member.fieldType.kind == kindStructure && !member.fieldType.structure.isValue {
				item.isValue = false
			}
			if member.fieldType.kind == kindVector || (member.fieldType.kind == kindStructure && member.fieldType.structure.hasVector) {
				item.hasVector = true
			}
			fieldAlignment := member.fieldType.alignment
			offset = (offset + fieldAlignment - 1) / fieldAlignment * fieldAlignment
			member.offset = offset
			offset += member.fieldType.size * max(1, member.arrayLength)
			alignment = max(alignment, fieldAlignment)
			item.fields = append(item.fields, member)
		}
		size := (offset + alignment - 1) / alignment * alignment
		item.dataType = &dataType{kind: kindStructure, name: item.name, size: size, alignment: alignment, structure: item}
		g.program.structures = append(g.program.structures, item)
	}
}

func (g *generator) valueStructures() []*dataType {
	var found []*dataType
	for _, item := range g.program.structures {
		if item.isValue {
			found = append(found, item.dataType)
		}
	}
	return found
}

func (g *generator) generateConstants() {
	count := g.between(1, 6)
	for index := 0; index < count; index++ {
		constant := &variable{name: g.fresh("CONSTANT"), variableType: g.randomRegister(), isConstant: true, isGlobal: true, module: g.declarationModule()}
		if g.chance(50) {
			constant.initial = g.literal(constant.variableType)
			constant.simple = true
		} else {
			constant.initial = g.constantExpression(constant.module, constant.variableType, 3)
		}
		g.program.constants = append(g.program.constants, constant)
	}
	texts := []string{"hello, wasm", "a", "The quick brown fox", "\x01\x7F\xC3\xA9 \"quoted\" \\", "0123456789abcdef0123456789abcdef"}
	count = g.below(3)
	for index := 0; index < count; index++ {
		text := texts[g.below(len(texts))] + decimal(uint64(index))
		u8 := g.scalar(kindU8)
		constant := &variable{name: g.fresh("TEXT"), variableType: g.sliceOf(u8), isConstant: true, isGlobal: true, module: g.declarationModule(), text: text}
		constant.facts = pointerFacts{bytes: uint32(len(text)), isStatic: true}
		g.program.constants = append(g.program.constants, constant)
	}
}

func (g *generator) generateGlobals() {
	count := g.between(2, 7)
	for index := 0; index < count; index++ {
		global := &variable{name: g.fresh("global"), variableType: g.randomRegister(), isGlobal: true, module: g.declarationModule()}
		global.inMemory = g.chance(20)
		if g.withVectors && g.chance(15) {
			global.variableType = g.randomVectorType()
		} else if g.chance(70) {
			global.initial = g.constantExpression(global.module, global.variableType, 2)
		}
		g.program.globals = append(g.program.globals, global)
	}
	if g.chance(3) {
		// More globals than one byte of a global index holds.
		for index := 0; index < 135; index++ {
			global := &variable{name: g.fresh("global"), variableType: g.randomRegister(), isGlobal: true, module: g.declarationModule()}
			global.initial = g.literal(global.variableType)
			g.program.globals = append(g.program.globals, global)
		}
	}
	count = g.between(2, 6)
	for index := 0; index < count; index++ {
		if g.chance(4) {
			// A large array pushes what follows to addresses that need more bytes.
			sizes := []uint32{300, 20000, 70000, 300000}
			g.program.globals = append(g.program.globals, &variable{name: g.fresh("array"), variableType: g.scalar(kindU8), arrayLength: sizes[g.below(len(sizes))], isGlobal: true, inMemory: true, module: g.declarationModule()})
		}
		global := &variable{name: g.fresh("array"), isGlobal: true, inMemory: true, module: g.declarationModule()}
		global.arrayLength = uint32(g.between(1, 12))
		if len(g.program.structures) > 0 && g.chance(25) {
			global.variableType = g.program.structures[g.below(len(g.program.structures))].dataType
			global.arrayLength = uint32(g.between(1, 4))
		} else if g.withVectors && g.chance(10) {
			global.variableType = g.randomVectorType()
			global.arrayLength = uint32(g.between(1, 3))
		} else {
			global.variableType = g.randomStored()
			if g.chance(50) {
				listLength := g.between(1, int(global.arrayLength))
				for item := 0; item < listLength; item++ {
					global.list = append(global.list, g.storedLiteral(global.variableType))
				}
			}
		}
		g.program.globals = append(g.program.globals, global)
	}
	for _, item := range g.program.structures {
		if !g.chance(60) {
			continue
		}
		global := &variable{name: g.fresh("record"), variableType: item.dataType, isGlobal: true, module: g.declarationModule()}
		global.inMemory = !item.isValue || g.chance(60)
		if item.hasVector && !global.inMemory {
			// A structure with a vector in WebAssembly globals works as well, but then
			// nothing but the checksum would observe it; keep those in memory.
			global.inMemory = true
		}
		g.program.globals = append(g.program.globals, global)
	}
	// Pointers and slices to static data. They get their value at the start of run.
	root := &scope{module: 0, multiplier: 1}
	count = g.below(4)
	for index := 0; index < count; index++ {
		element := g.pointerElement()
		bytes := element.size * uint32(g.between(1, 3))
		value, facts := g.pointer(root, element, bytes, true, false)
		if value == nil {
			continue
		}
		global := &variable{name: g.fresh("reference"), isGlobal: true, module: g.declarationModule(), facts: facts}
		if g.chance(35) {
			global.variableType = g.sliceOf(element)
			length := facts.bytes / element.size
			global.facts.bytes = length * element.size
			value = &node{operation: operationSliceMake, nodeType: global.variableType, operands: []*node{value, g.integerLiteral(g.scalar(kindU32), uint64(length))}}
		} else {
			global.variableType = g.pointerTo(element)
		}
		g.program.globals = append(g.program.globals, global)
		g.prologue = append(g.prologue, &statement{kind: statementAssign, operator: "=", target: g.variableNode(global), value: value})
	}
}

// pointerElement picks the type a new pointer or slice points to.
func (g *generator) pointerElement() *dataType {
	if len(g.program.structures) > 0 && g.chance(25) {
		return g.program.structures[g.below(len(g.program.structures))].dataType
	}
	return g.randomStored()
}

// generateSmallFunction adds a function of one expression over its parameter.
func (g *generator) generateSmallFunction() {
	item := &function{name: g.fresh("function"), module: g.declarationModule(), result: g.randomRegister()}
	parameter := &variable{name: g.fresh("parameter"), variableType: item.result, isParameter: true}
	item.parameters = []*variable{parameter}
	s := &scope{function: item, module: item.module, multiplier: 1, variables: []*variable{parameter}}
	g.cost = 0
	g.limit = 20
	operator := g.realOperator()
	if item.result.isInteger() {
		operators := []string{"+", "-", "*", "&", "|", "^", "<<", ">>"}
		operator = operators[g.below(len(operators))]
	}
	value := &node{operation: operationBinary, nodeType: item.result, text: operator, operands: []*node{g.variableNode(parameter), g.scalarValue(s, item.result, 1)}}
	item.body = []*statement{{kind: statementReturn, value: value}}
	item.cost = g.cost + 2
	g.program.functions = append(g.program.functions, item)
}

func (g *generator) parameterType() *dataType {
	values := g.valueStructures()
	switch {
	case len(values) > 0 && g.chance(18):
		return values[g.below(len(values))]
	case g.withVectors && g.chance(10):
		return g.randomVectorType()
	}
	return g.randomRegister()
}

func (g *generator) generateFunction() {
	item := &function{name: g.fresh("function"), module: g.declarationModule()}
	s := &scope{function: item, module: item.module, multiplier: 1}
	isRecursive := g.chance(20)
	if isRecursive {
		item.maximumDepth = g.between(1, 5)
		depth := &variable{name: g.fresh("depth"), variableType: g.scalar(kindI32), isParameter: true, isProtected: true}
		item.parameters = append(item.parameters, depth)
	}
	parameterCount := g.below(5)
	for index := 0; index < parameterCount; index++ {
		parameter := &variable{name: g.fresh("parameter"), isParameter: true}
		switch {
		case g.chance(15):
			element := g.pointerElement()
			parameter.variableType = g.pointerTo(element)
			parameter.facts = pointerFacts{bytes: element.size * uint32(g.between(1, 4)), punnable: element.isInteger() && g.chance(50)}
		case g.chance(10):
			element := g.pointerElement()
			parameter.variableType = g.sliceOf(element)
			parameter.facts = pointerFacts{bytes: element.size * uint32(g.between(1, 4)), punnable: element.isInteger() && g.chance(50)}
		default:
			parameter.variableType = g.parameterType()
			parameter.inMemory = g.chance(10)
		}
		item.parameters = append(item.parameters, parameter)
	}
	if !g.chance(15) {
		item.result = g.parameterType()
	}
	if item.module == 0 && g.chance(15) && !g.touchesVector(item) {
		item.isExported = true
	}
	s.variables = append(s.variables, item.parameters...)
	g.cost = 0
	g.limit = 250
	g.selfCalls = 0
	if g.chance(3) {
		// More locals than one byte of a local index holds.
		for count := 0; count < 140; count++ {
			local := &variable{name: g.fresh("local"), variableType: g.randomRegister()}
			declaration := &statement{kind: statementDeclare, variable: local}
			if g.chance(50) {
				declaration.value = g.leaf(s, local.variableType)
			}
			item.body = append(item.body, declaration)
			s.variables = append(s.variables, local)
		}
	}
	if isRecursive {
		g.limit = 40
		// The recursion ends here: nothing in this block calls the function again.
		var base []*statement
		if item.result != nil {
			saved := item.maximumDepth
			item.maximumDepth = 0
			base = append(base, &statement{kind: statementReturn, value: g.value(s, item.result, 2)})
			item.maximumDepth = saved
		} else {
			base = append(base, &statement{kind: statementReturn})
		}
		condition := &node{operation: operationCompare, nodeType: g.scalar(kindI32), text: "<=", operands: []*node{g.variableNode(item.parameters[0]), g.integerLiteral(g.scalar(kindI32), 0)}}
		item.body = append(item.body, &statement{kind: statementIf, condition: condition, body: base})
	}
	if !isRecursive && g.chance(35) {
		// A small function without a loop: what the compiler puts in place of its calls.
		s.depth = 3
		item.body = append(item.body, g.statements(s, g.below(3))...)
		if item.result != nil {
			item.body = append(item.body, &statement{kind: statementReturn, value: g.value(s, item.result, g.between(1, 2))})
		}
	} else {
		item.body = append(item.body, g.statements(s, g.between(1, 8))...)
		if item.result != nil {
			item.body = append(item.body, &statement{kind: statementReturn, value: g.value(s, item.result, 3)})
		}
	}
	item.cost = g.cost + 2
	if isRecursive {
		// At most two calls of itself in the body: the calls form a tree of that degree.
		factor := 1
		switch g.selfCalls {
		case 1:
			factor = item.maximumDepth + 1
		case 2:
			factor = 2 << uint(item.maximumDepth)
		}
		item.cost *= factor
	}
	g.program.functions = append(g.program.functions, item)
}

// literalValue is a value written with literals only: what the host passes to an export.
func (g *generator) literalValue(dataType *dataType) *node {
	if dataType.kind != kindStructure {
		return g.storedLiteral(dataType)
	}
	item := &node{operation: operationMake, nodeType: dataType}
	for _, member := range dataType.structure.fields {
		item.operands = append(item.operands, g.literalValue(member.fieldType))
	}
	return item
}

// generateExportCalls lets the host call the exported functions of the entry module that
// take no pointer, so that the values crossing the boundary are checked as well.
func (g *generator) generateExportCalls() {
	for _, item := range g.program.functions {
		if !item.isExported || item == g.program.run {
			continue
		}
		takesPointer := false
		for _, parameter := range item.parameters {
			if parameter.variableType.kind == kindPointer || parameter.variableType.kind == kindSlice {
				takesPointer = true
			}
		}
		if takesPointer {
			continue
		}
		for count := g.between(1, 2); count > 0; count-- {
			call := &exportCall{function: item}
			for index, parameter := range item.parameters {
				if index == 0 && item.maximumDepth > 0 {
					call.arguments = append(call.arguments, g.integerLiteral(g.scalar(kindI32), uint64(g.below(item.maximumDepth+1))))
					continue
				}
				call.arguments = append(call.arguments, g.literalValue(parameter.variableType))
			}
			g.program.calls = append(g.program.calls, call)
		}
	}
}

// touchesVector reports whether a vector crosses the signature, which an export may not do.
func (g *generator) touchesVector(item *function) bool {
	isVector := func(dataType *dataType) bool {
		return dataType != nil && (dataType.kind == kindVector || (dataType.kind == kindStructure && dataType.structure.hasVector))
	}
	for _, parameter := range item.parameters {
		if isVector(parameter.variableType) {
			return true
		}
	}
	return isVector(item.result)
}

func (g *generator) generateRun() {
	u64 := g.scalar(kindU64)
	item := &function{name: "run", module: 0, result: u64, isExported: true}
	s := &scope{function: item, module: 0, multiplier: 1}
	g.cost = 0
	g.limit = 6000
	g.selfCalls = 0
	item.body = append(item.body, g.prologue...)
	item.body = append(item.body, g.statements(s, g.between(4, 14))...)
	for _, global := range g.program.globals {
		if global.arrayLength != 0 {
			continue
		}
		item.body = append(item.body, g.observe(s, g.variableNode(global))...)
	}
	checksum := &variable{name: "checksum", variableType: u64, isGlobal: true, module: runtimeModule}
	item.body = append(item.body, &statement{kind: statementReturn, value: g.variableNode(checksum)})
	g.program.functions = append(g.program.functions, item)
	g.program.run = item
}

// ---------------------------------------------------------------------------------------
// Literals and constant expressions

func (g *generator) integerLiteral(dataType *dataType, value uint64) *node {
	if !dataType.isWide() {
		value &= 0xFFFFFFFF
	}
	return &node{operation: operationLiteral, nodeType: dataType, integer: value}
}

func (g *generator) literal(dataType *dataType) *node {
	if dataType.isReal() {
		return g.realLiteral(dataType)
	}
	bits := dataType.bits()
	var value uint64
	switch g.below(10) {
	case 0:
		value = 0
	case 1:
		value = 1
	case 2:
		value = math.MaxUint64
	case 3:
		value = uint64(1) << (bits - 1)
	case 4:
		value = uint64(1)<<(bits-1) - 1
	case 5:
		value = uint64(1)<<uint(g.below(int(bits))) + uint64(g.below(3)) - 1
	case 6, 7:
		value = uint64(g.below(40))
	case 8:
		value = uint64(int64(-g.below(40)))
	default:
		value = g.random.Uint64()
	}
	if !dataType.isSigned() && g.chance(50) {
		value &= 0xFFFF
	}
	item := g.integerLiteral(dataType, value)
	// The other spellings of an integer literal.
	switch value = item.integer; {
	case dataType.kind == kindI32 && value <= 1 && g.chance(25):
		item.text = "false"
		if value == 1 {
			item.text = "true"
		}
	case value >= 32 && value < 127 && value != '\'' && value != '\\' && g.chance(20):
		item.text = "'" + string(rune(value)) + "'"
	case value < 1<<20 && g.chance(8):
		item.text = "0b" + strconv.FormatUint(value, 2)
	case value < 1<<31 && value > 9 && g.chance(8):
		item.text = "0x" + strconv.FormatUint(value, 16)
	}
	return item
}

// storedLiteral is a literal for a list of a global array: inside the range of the element.
func (g *generator) storedLiteral(dataType *dataType) *node {
	register := g.registerType(dataType)
	if register == dataType {
		return g.literal(dataType)
	}
	value := g.random.Uint64()
	switch dataType.kind {
	case kindI8:
		value = uint64(int64(int8(value)))
	case kindU8:
		value &= 0xFF
	case kindI16:
		value = uint64(int64(int16(value)))
	case kindU16:
		value &= 0xFFFF
	}
	return g.integerLiteral(register, value)
}

func (g *generator) realLiteral(dataType *dataType) *node {
	edges := []float64{0, 1, -1, 0.5, 1.5, -2.5, 2147483647, 2147483648, -2147483648, -2147483649, 4294967295, 4294967296,
		9223372036854775807, -9223372036854775808, 18446744073709551615, 1e-3, 1e30, -1e30, 0.1, 3.5, 255.5, 65536, 16777217, 1e-40, 123456.789}
	var value float64
	switch g.below(6) {
	case 0, 1, 2:
		value = edges[g.below(len(edges))]
	case 3:
		value = float64(g.below(200)-100) / 4
	case 4:
		value = float64(g.below(20) - 10)
	default:
		value = (g.random.Float64() - 0.5) * math.Pow(2, float64(g.below(80)-20))
	}
	if g.chance(4) {
		value = math.Copysign(0, -1)
	}
	item := &node{operation: operationLiteral, nodeType: dataType}
	if dataType.kind == kindF32 {
		value = float64(float32(value))
		if math.IsInf(value, 0) {
			value = 1
		}
	}
	item.real = value
	if value == math.Trunc(value) && g.chance(25) {
		item.integer = 1
	}
	return item
}

// isConstantExpression reports whether the expression is a constant expression of the
// language: literals, constants, size, and operators and casts between them. A call of a
// built-in function is never one, and neither is a comparison of addresses.
func isConstantExpression(item *node) bool {
	switch item.operation {
	case operationLiteral, operationSize:
		return true
	case operationVariable:
		return item.variable.isConstant
	case operationUnary, operationBinary, operationCompare, operationLogical, operationCast, operationSliceLength, operationSliceAddress, operationIndex:
		// The length of a constant text is a constant for the compiler; its bytes are
		// taken as constants here as well, which only makes the generator more careful.
		for _, operand := range item.operands {
			if !isConstantExpression(operand) {
				return false
			}
		}
		return true
	}
	return false
}

// safeDivisorLiteral is a divisor that can neither trap nor be refused in a constant expression.
func (g *generator) safeDivisorLiteral(dataType *dataType) *node {
	values := []uint64{1, 2, 3, 5, 7, 10, 16, 255, 1000, 65537}
	value := values[g.below(len(values))]
	if dataType.isSigned() && g.chance(30) {
		value = uint64(-int64(value) - 1)
	}
	return g.integerLiteral(dataType, value)
}

func (g *generator) constantOf(module int, dataType *dataType) *node {
	var candidates []*variable
	for _, constant := range g.program.constants {
		if constant.variableType == dataType && canSee(module, constant.module) {
			candidates = append(candidates, constant)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return g.variableNode(candidates[g.below(len(candidates))])
}

func (g *generator) integerOperator() string {
	operators := []string{"+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>"}
	return operators[g.below(len(operators))]
}

func (g *generator) realOperator() string {
	operators := []string{"+", "-", "*", "/"}
	return operators[g.below(len(operators))]
}

func (g *generator) compareOperator() string {
	operators := []string{"==", "!=", "<", "<=", ">", ">="}
	return operators[g.below(len(operators))]
}

func (g *generator) constantExpression(module int, dataType *dataType, depth int) *node {
	i32 := g.scalar(kindI32)
	choice := g.below(10)
	if depth <= 0 {
		choice = g.below(3)
	}
	switch {
	case choice < 2:
		return g.literal(dataType)
	case choice < 3:
		if found := g.constantOf(module, dataType); found != nil {
			return found
		}
		return g.literal(dataType)
	case choice < 6:
		left := g.constantExpression(module, dataType, depth-1)
		if dataType.isReal() {
			return &node{operation: operationBinary, nodeType: dataType, text: g.realOperator(), operands: []*node{left, g.constantExpression(module, dataType, depth-1)}}
		}
		operator := g.integerOperator()
		var right *node
		if operator == "/" || operator == "%" {
			right = g.safeDivisorLiteral(dataType)
		} else {
			right = g.constantExpression(module, dataType, depth-1)
		}
		return &node{operation: operationBinary, nodeType: dataType, text: operator, operands: []*node{left, right}}
	case choice < 7:
		if dataType.isReal() || dataType.isSigned() {
			return &node{operation: operationUnary, nodeType: dataType, text: "-", operands: []*node{g.constantExpression(module, dataType, depth-1)}}
		}
		return &node{operation: operationUnary, nodeType: dataType, text: "~", operands: []*node{g.constantExpression(module, dataType, depth-1)}}
	case choice < 9:
		source := g.randomRegister()
		return &node{operation: operationCast, nodeType: dataType, operands: []*node{g.constantExpression(module, source, depth-1)}}
	}
	if dataType == i32 {
		operand := g.randomRegister()
		if g.chance(30) {
			operator := "&&"
			if g.chance(50) {
				operator = "||"
			}
			return &node{operation: operationLogical, nodeType: i32, text: operator, operands: []*node{g.constantExpression(module, i32, depth-1), g.constantExpression(module, i32, depth-1)}}
		}
		return &node{operation: operationCompare, nodeType: i32, text: g.compareOperator(), operands: []*node{g.constantExpression(module, operand, depth-1), g.constantExpression(module, operand, depth-1)}}
	}
	if dataType.kind == kindU32 && len(g.program.structures) > 0 {
		return &node{operation: operationSize, nodeType: dataType, typeArgument: g.program.structures[g.below(len(g.program.structures))].dataType}
	}
	return g.literal(dataType)
}

// ---------------------------------------------------------------------------------------
// Expressions

func (g *generator) variableNode(item *variable) *node {
	if item.arrayLength != 0 {
		return &node{operation: operationVariable, nodeType: g.pointerTo(item.variableType), variable: item, isArray: true}
	}
	return &node{operation: operationVariable, nodeType: item.variableType, variable: item}
}

// visible lists the variables code in the scope can name: locals, parameters and globals.
func (g *generator) visible(s *scope) []*variable {
	found := append([]*variable(nil), s.variables...)
	for _, global := range g.program.globals {
		if canSee(s.module, global.module) {
			found = append(found, global)
		}
	}
	return found
}

func (g *generator) readable(s *scope, dataType *dataType) *node {
	var candidates []*variable
	for _, item := range g.visible(s) {
		if item.variableType == dataType && item.arrayLength == 0 {
			candidates = append(candidates, item)
		}
	}
	for _, constant := range g.program.constants {
		if constant.variableType == dataType && constant.text == "" && canSee(s.module, constant.module) {
			candidates = append(candidates, constant)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return g.variableNode(candidates[g.below(len(candidates))])
}

func (g *generator) spend(s *scope, amount int) bool {
	total := g.cost + s.multiplier*amount
	if total > g.limit {
		return false
	}
	g.cost = total
	return true
}

// value generates an expression of any value type but a pointer or a slice.
func (g *generator) value(s *scope, dataType *dataType, depth int) *node {
	switch dataType.kind {
	case kindStructure:
		return g.structureValue(s, dataType, depth)
	case kindVector:
		return g.vectorValue(s, dataType, depth)
	}
	return g.scalarValue(s, dataType, depth)
}

// storedValue generates the value for a place of the given type in memory. The compiler
// checks a constant against the range of a small integer, so such a constant is a literal
// inside the range; every other value is cut down when it is stored.
func (g *generator) storedValue(s *scope, stored *dataType, depth int) *node {
	register := g.registerType(stored)
	found := g.value(s, register, depth)
	if register != stored && isConstantExpression(found) {
		return g.storedLiteral(stored)
	}
	return found
}

func (g *generator) leaf(s *scope, dataType *dataType) *node {
	if dataType.isReal() && g.chance(7) {
		// The values no literal can spell: a NaN, an infinity and the negative zero.
		zero := &node{operation: operationLiteral, nodeType: dataType}
		one := &node{operation: operationLiteral, nodeType: dataType, real: 1}
		switch g.below(4) {
		case 0:
			return &node{operation: operationBinary, nodeType: dataType, text: "/", operands: []*node{zero, zero}}
		case 1:
			return &node{operation: operationBinary, nodeType: dataType, text: "/", operands: []*node{one, zero}}
		case 2:
			return &node{operation: operationUnary, nodeType: dataType, text: "-", operands: []*node{{operation: operationBinary, nodeType: dataType, text: "/", operands: []*node{one, zero}}}}
		}
		return &node{operation: operationUnary, nodeType: dataType, text: "-", operands: []*node{zero}}
	}
	if g.chance(60) {
		if found := g.readable(s, dataType); found != nil {
			return found
		}
	}
	return g.literal(dataType)
}

func (g *generator) scalarValue(s *scope, dataType *dataType, depth int) *node {
	if depth <= 0 {
		return g.leaf(s, dataType)
	}
	for attempt := 0; attempt < 4; attempt++ {
		if found := g.scalarChoice(s, dataType, depth); found != nil {
			return found
		}
	}
	return g.leaf(s, dataType)
}

func (g *generator) scalarChoice(s *scope, dataType *dataType, depth int) *node {
	i32 := g.scalar(kindI32)
	u32 := g.scalar(kindU32)
	choice := g.below(100)
	switch {
	case choice < 14:
		return g.leaf(s, dataType)
	case choice < 38:
		return g.binary(s, dataType, depth)
	case choice < 43:
		if dataType.isReal() || dataType.isSigned() {
			return &node{operation: operationUnary, nodeType: dataType, text: "-", operands: []*node{g.scalarValue(s, dataType, depth-1)}}
		}
		return &node{operation: operationUnary, nodeType: dataType, text: "~", operands: []*node{g.scalarValue(s, dataType, depth-1)}}
	case choice < 46:
		if dataType.isReal() {
			return nil
		}
		return &node{operation: operationUnary, nodeType: dataType, text: "~", operands: []*node{g.scalarValue(s, dataType, depth-1)}}
	case choice < 56:
		source := g.randomRegister()
		return &node{operation: operationCast, nodeType: dataType, operands: []*node{g.scalarValue(s, source, depth-1)}}
	case choice < 64:
		return g.builtin(s, dataType, depth)
	case choice < 74:
		return g.callOf(s, dataType, depth)
	case choice < 86:
		found, _ := g.place(s, dataType, false, false, depth-1)
		return found
	case choice < 89:
		return g.fieldOfCall(s, dataType, depth)
	case choice < 91:
		if g.withVectors {
			return g.laneRead(s, dataType, depth)
		}
		return nil
	}
	if dataType == i32 {
		return g.condition(s, depth)
	}
	if dataType == u32 {
		switch g.below(4) {
		case 0:
			if len(g.program.structures) > 0 {
				return &node{operation: operationSize, nodeType: u32, typeArgument: g.program.structures[g.below(len(g.program.structures))].dataType}
			}
			return &node{operation: operationSize, nodeType: u32, typeArgument: g.randomStored()}
		case 1:
			return g.textRead(s, depth)
		case 2:
			if found := g.sliceVariable(s, nil, 0, false); found != nil {
				return &node{operation: operationSliceLength, nodeType: u32, operands: []*node{found}}
			}
		}
	}
	return nil
}

// condition generates an i32 that is a comparison, a logical operator or a host call.
func (g *generator) condition(s *scope, depth int) *node {
	i32 := g.scalar(kindI32)
	if depth <= 0 {
		return g.leaf(s, i32)
	}
	choice := g.below(100)
	switch {
	case choice < 50:
		operand := g.randomRegister()
		return &node{operation: operationCompare, nodeType: i32, text: g.compareOperator(), operands: []*node{g.scalarValue(s, operand, depth-1), g.scalarValue(s, operand, depth-1)}}
	case choice < 75:
		operator := "&&"
		if g.chance(50) {
			operator = "||"
		}
		return &node{operation: operationLogical, nodeType: i32, text: operator, operands: []*node{g.scalarValue(s, i32, depth-1), g.scalarValue(s, i32, depth-1)}}
	case choice < 82:
		return &node{operation: operationUnary, nodeType: i32, text: "!", operands: []*node{g.scalarValue(s, i32, depth-1)}}
	case choice < 90:
		return &node{operation: operationHost, nodeType: i32, text: "tick", operands: []*node{g.scalarValue(s, i32, depth-1)}}
	case choice < 95:
		if g.withVectors {
			return g.vectorTest(s, depth)
		}
		return nil
	}
	return g.pointerCompare(s)
}

func (g *generator) pointerCompare(s *scope) *node {
	i32 := g.scalar(kindI32)
	element := g.pointerElement()
	left, facts := g.pointer(s, element, element.size, false, false)
	if left == nil {
		return nil
	}
	if g.chance(40) {
		operator := "=="
		if g.chance(50) {
			operator = "!="
		}
		return &node{operation: operationCompare, nodeType: i32, text: operator, operands: []*node{left, {operation: operationNull, nodeType: left.nodeType}}}
	}
	if g.chance(50) {
		right, _ := g.pointer(s, element, element.size, false, false)
		if right == nil {
			return nil
		}
		operator := "=="
		if g.chance(50) {
			operator = "!="
		}
		return &node{operation: operationCompare, nodeType: i32, text: operator, operands: []*node{left, right}}
	}
	// An ordering is only compared between two pointers into the same object.
	if left.operation != operationVariable {
		return nil
	}
	steps := uint64(g.below(int(facts.bytes/element.size) + 1))
	moved := &node{operation: operationPointerAdd, nodeType: left.nodeType, text: "+", operands: []*node{left, g.integerLiteral(i32, steps)}}
	operands := []*node{left, moved}
	if g.chance(50) {
		operands = []*node{moved, left}
	}
	return &node{operation: operationCompare, nodeType: i32, text: g.compareOperator(), operands: operands}
}

func (g *generator) binary(s *scope, dataType *dataType, depth int) *node {
	left := g.scalarValue(s, dataType, depth-1)
	if dataType.isReal() {
		return &node{operation: operationBinary, nodeType: dataType, text: g.realOperator(), operands: []*node{left, g.scalarValue(s, dataType, depth-1)}}
	}
	operator := g.integerOperator()
	var right *node
	if operator == "/" || operator == "%" {
		right = g.divisor(s, dataType, depth-1)
	} else {
		right = g.scalarValue(s, dataType, depth-1)
	}
	return &node{operation: operationBinary, nodeType: dataType, text: operator, operands: []*node{left, right}}
}

// divisor generates the right operand of a division. Most divisors cannot be zero, so that
// most programs run to their end; a constant divisor is never zero or minus one, because the
// compiler refuses such a division between constants.
func (g *generator) divisor(s *scope, dataType *dataType, depth int) *node {
	right := g.scalarValue(s, dataType, depth)
	if dataType.isReal() {
		return right
	}
	if isConstantExpression(right) {
		return g.safeDivisorLiteral(dataType)
	}
	if g.chance(90) {
		return &node{operation: operationBinary, nodeType: dataType, text: "|", operands: []*node{right, g.integerLiteral(dataType, 1)}}
	}
	return right
}

func (g *generator) call(item *function, operands ...*node) *node {
	return &node{operation: operationCall, nodeType: item.result, function: item, operands: operands}
}

func (g *generator) builtin(s *scope, dataType *dataType, depth int) *node {
	one := func(name string) *node {
		return &node{operation: operationBuiltin, nodeType: dataType, typeArgument: dataType, text: name, operands: []*node{g.scalarValue(s, dataType, depth-1)}}
	}
	two := func(name string, second *node) *node {
		return &node{operation: operationBuiltin, nodeType: dataType, typeArgument: dataType, text: name, operands: []*node{g.scalarValue(s, dataType, depth-1), second}}
	}
	if g.chance(12) {
		// select evaluates its three arguments in the order written and branches on nothing.
		operands := []*node{g.scalarValue(s, dataType, depth-1), g.scalarValue(s, dataType, depth-1), g.scalarValue(s, g.scalar(kindI32), depth-1)}
		return &node{operation: operationBuiltin, nodeType: dataType, typeArgument: dataType, text: "select", operands: operands}
	}
	if dataType.isReal() {
		clean := g.clean32
		source := g.scalar(kindI32)
		if g.chance(50) {
			source = g.scalar(kindU32)
		}
		if dataType.kind == kindF64 {
			clean = g.clean64
			source = g.scalar(kindI64)
			if g.chance(50) {
				source = g.scalar(kindU64)
			}
		}
		names := []string{"abs", "neg", "sqrt", "ceil", "floor", "trunc", "nearest"}
		choice := g.below(11)
		switch {
		case choice < 7:
			return one(names[choice])
		case choice == 7:
			return two("min", g.scalarValue(s, dataType, depth-1))
		case choice == 8:
			return two("max", g.scalarValue(s, dataType, depth-1))
		case choice == 9:
			// The sign of a NaN is up to the engine; copysign must not read it.
			return two("copysign", g.call(clean, g.scalarValue(s, dataType, depth-1)))
		}
		return &node{operation: operationBuiltin, nodeType: dataType, typeArgument: dataType, text: "reinterpret", operands: []*node{g.scalarValue(s, source, depth-1)}}
	}
	names := []string{"clz", "ctz", "popcnt"}
	choice := g.below(9)
	switch {
	case choice < 3:
		return one(names[choice])
	case choice == 3:
		return two("rotl", g.scalarValue(s, dataType, depth-1))
	case choice == 4:
		return two("rotr", g.scalarValue(s, dataType, depth-1))
	case choice == 5:
		return two("min", g.scalarValue(s, dataType, depth-1))
	case choice == 6:
		return two("max", g.scalarValue(s, dataType, depth-1))
	}
	// The bits of a real: through the helper that hides the bits of a NaN, or directly from
	// a value that is not a NaN.
	real := g.scalar(kindF32)
	bits := g.bits32
	clean := g.clean32
	unsigned := g.scalar(kindU32)
	if dataType.isWide() {
		real = g.scalar(kindF64)
		bits = g.bits64
		clean = g.clean64
		unsigned = g.scalar(kindU64)
	}
	operand := g.scalarValue(s, real, depth-1)
	if g.chance(50) {
		return &node{operation: operationBuiltin, nodeType: dataType, typeArgument: dataType, text: "reinterpret", operands: []*node{g.call(clean, operand)}}
	}
	if dataType == unsigned {
		return g.call(bits, operand)
	}
	return &node{operation: operationCast, nodeType: dataType, operands: []*node{g.call(bits, operand)}}
}

// callOf generates a call of a function with the given result, or nil when none can be
// called from here.
func (g *generator) callOf(s *scope, result *dataType, depth int) *node {
	var candidates []*function
	for _, item := range g.program.functions {
		if item.result == result && canSee(s.module, item.module) {
			candidates = append(candidates, item)
		}
	}
	current := s.function
	if current != nil && current.maximumDepth > 0 && current.result == result && s.loopDepth == 0 && g.selfCalls < 2 && g.chance(60) {
		if current.maximumDepth <= 3 || g.selfCalls == 0 {
			i32 := g.scalar(kindI32)
			less := &node{operation: operationBinary, nodeType: i32, text: "-", operands: []*node{g.variableNode(current.parameters[0]), g.integerLiteral(i32, 1)}}
			operands, isComplete := g.callArguments(s, current, depth, 1)
			if isComplete {
				g.selfCalls++
				return g.call(current, append([]*node{less}, operands...)...)
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return g.callFunction(s, candidates[g.below(len(candidates))], depth)
}

func (g *generator) callFunction(s *scope, item *function, depth int) *node {
	if !g.spend(s, item.cost+1) {
		return nil
	}
	first := 0
	var operands []*node
	if item.maximumDepth > 0 {
		operands = append(operands, g.integerLiteral(g.scalar(kindI32), uint64(g.below(item.maximumDepth+1))))
		first = 1
	}
	rest, isComplete := g.callArguments(s, item, depth, first)
	if !isComplete {
		return nil
	}
	return g.call(item, append(operands, rest...)...)
}

func (g *generator) callArguments(s *scope, item *function, depth int, first int) ([]*node, bool) {
	var operands []*node
	for _, parameter := range item.parameters[first:] {
		var operand *node
		switch parameter.variableType.kind {
		case kindPointer:
			operand, _ = g.pointer(s, parameter.variableType.element, parameter.facts.bytes, false, parameter.facts.punnable)
		case kindSlice:
			operand = g.sliceValue(s, parameter.variableType.element, parameter.facts.bytes, false, parameter.facts.punnable)
		default:
			operand = g.value(s, parameter.variableType, depth-1)
		}
		if operand == nil {
			return nil, false
		}
		operands = append(operands, operand)
	}
	return operands, true
}

// fieldOfCall reads a field of the structure a function returns.
func (g *generator) fieldOfCall(s *scope, dataType *dataType, depth int) *node {
	for _, structureType := range g.valueStructures() {
		for _, member := range structureType.structure.fields {
			if g.registerType(member.fieldType) != dataType || !g.chance(50) {
				continue
			}
			base := g.callOf(s, structureType, depth)
			if base == nil {
				return nil
			}
			return g.fieldNode(base, member)
		}
	}
	return nil
}

func (g *generator) fieldNode(base *node, member *field) *node {
	if member.arrayLength != 0 {
		return &node{operation: operationField, nodeType: g.pointerTo(member.fieldType), operands: []*node{base}, field: member, isArray: true}
	}
	item := &node{operation: operationField, nodeType: g.registerType(member.fieldType), operands: []*node{base}, field: member}
	if item.nodeType != member.fieldType {
		item.storedType = member.fieldType
	}
	return item
}

func (g *generator) textRead(s *scope, depth int) *node {
	var candidates []*variable
	for _, constant := range g.program.constants {
		if constant.text != "" && canSee(s.module, constant.module) {
			candidates = append(candidates, constant)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	u32 := g.scalar(kindU32)
	text := candidates[g.below(len(candidates))]
	base := g.variableNode(text)
	if g.chance(20) {
		return &node{operation: operationSliceLength, nodeType: u32, operands: []*node{base}}
	}
	length := uint32(len(text.text))
	if g.chance(30) {
		base = &node{operation: operationSliceAddress, nodeType: g.pointerTo(g.scalar(kindU8)), operands: []*node{base}}
	}
	return &node{operation: operationIndex, nodeType: u32, storedType: g.scalar(kindU8), operands: []*node{base, g.index(s, length, depth)}}
}

// index generates an index below limit: a literal, or any value brought into the range.
func (g *generator) index(s *scope, limit uint32, depth int) *node {
	i32 := g.scalar(kindI32)
	u32 := g.scalar(kindU32)
	if limit == 1 || depth <= 0 || g.chance(55) {
		dataType := i32
		if g.chance(25) {
			dataType = u32
		}
		return g.integerLiteral(dataType, uint64(g.below(int(limit))))
	}
	reduced := &node{operation: operationBinary, nodeType: u32, text: "%", operands: []*node{g.scalarValue(s, u32, depth-1), g.integerLiteral(u32, uint64(limit))}}
	if g.chance(40) {
		return &node{operation: operationCast, nodeType: i32, operands: []*node{reduced}}
	}
	return reduced
}

func (g *generator) structureValue(s *scope, dataType *dataType, depth int) *node {
	choice := g.below(100)
	if depth <= 0 {
		choice = g.below(40)
	}
	switch {
	case choice < 30:
		if found, _ := g.place(s, dataType, true, false, depth-1); found != nil {
			return found
		}
	case choice < 40:
		if found := g.readable(s, dataType); found != nil {
			return found
		}
	case choice < 60:
		if found := g.callOf(s, dataType, depth); found != nil {
			return found
		}
	}
	item := &node{operation: operationMake, nodeType: dataType}
	for _, member := range dataType.structure.fields {
		item.operands = append(item.operands, g.storedValue(s, member.fieldType, depth-1))
	}
	return item
}

// ---------------------------------------------------------------------------------------
// Places, pointers and slices

func isPunnable(dataType *dataType) bool {
	return dataType.isInteger()
}

// place walks from a variable in sight down to a scalar or a structure and returns the
// expression for that place together with the variable the walk started from. want is the
// type the place must have: its type as a value, or with isExact its type in memory; nil
// takes any scalar or value structure. A place for a write never is a protected variable.
// depth bounds the expressions of the indexes on the way.
func (g *generator) place(s *scope, want *dataType, isExact bool, forWrite bool, depth int) (*node, *variable) {
	candidates := g.visible(s)
	if len(candidates) == 0 {
		return nil, nil
	}
	for attempt := 0; attempt < 8; attempt++ {
		root := candidates[g.below(len(candidates))]
		if forWrite && root.isProtected {
			continue
		}
		found := g.walk(s, root, want, depth)
		if found == nil {
			continue
		}
		stored := storedTypeOf(found)
		switch {
		case stored.kind == kindPointer || stored.kind == kindSlice:
			continue
		case want == nil:
			if stored.kind == kindStructure && !stored.structure.isValue {
				continue
			}
		case isExact:
			if stored != want {
				continue
			}
		default:
			if found.nodeType != want {
				continue
			}
		}
		return found, root
	}
	return nil, nil
}

func (g *generator) walk(s *scope, root *variable, want *dataType, depth int) *node {
	current := g.variableNode(root)
	for step := 0; step < 8; step++ {
		currentType := current.nodeType
		switch {
		case current.isArray || currentType.kind == kindPointer || currentType.kind == kindSlice:
			var count uint32
			element := currentType.element
			switch {
			case current.operation == operationVariable && current.isArray:
				count = root.arrayLength
			case current.isArray:
				count = current.field.arrayLength
			default:
				count = root.facts.bytes / element.size
			}
			if count == 0 {
				return nil
			}
			var next *node
			if currentType.kind == kindPointer && g.chance(25) {
				next = &node{operation: operationDereference, operands: []*node{current}}
			} else {
				next = &node{operation: operationIndex, operands: []*node{current, g.index(s, count, min(depth, 2))}}
			}
			next.nodeType = g.registerType(element)
			if next.nodeType != element {
				next.storedType = element
			}
			current = next
		case currentType.kind == kindStructure && storedTypeOf(current) == currentType:
			stopChance := 15
			if want == currentType {
				stopChance = 70
			}
			if g.chance(stopChance) {
				return current
			}
			members := currentType.structure.fields
			current = g.fieldNode(current, members[g.below(len(members))])
		default:
			return current
		}
	}
	return nil
}

// pointer generates a pointer to element with at least the given number of valid bytes.
func (g *generator) pointer(s *scope, element *dataType, bytes uint32, needStatic bool, needPunnable bool) (*node, pointerFacts) {
	type candidate struct {
		value *node
		facts pointerFacts
	}
	var candidates []candidate
	pointerType := g.pointerTo(element)
	consider := func(value *node, sourceElement *dataType, facts pointerFacts) {
		if facts.bytes < bytes || (needStatic && !facts.isStatic) || (needPunnable && !facts.punnable) {
			return
		}
		if sourceElement != element {
			if !facts.punnable || !isPunnable(element) {
				return
			}
			value = &node{operation: operationCast, nodeType: pointerType, operands: []*node{value}}
		}
		candidates = append(candidates, candidate{value: value, facts: facts})
	}
	for _, item := range g.visible(s) {
		variableType := item.variableType
		switch {
		case item.arrayLength != 0:
			consider(g.variableNode(item), variableType, pointerFacts{bytes: item.arrayLength * variableType.size, isStatic: item.isGlobal, punnable: isPunnable(variableType)})
		case variableType.kind == kindPointer:
			consider(g.variableNode(item), variableType.element, item.facts)
		case variableType.kind == kindSlice:
			address := &node{operation: operationSliceAddress, nodeType: g.pointerTo(variableType.element), operands: []*node{g.variableNode(item)}}
			consider(address, variableType.element, item.facts)
		case item.inMemory && variableType == element:
			address := &node{operation: operationAddressOf, nodeType: pointerType, operands: []*node{g.variableNode(item)}}
			consider(address, variableType, pointerFacts{bytes: variableType.size, isStatic: item.isGlobal, punnable: isPunnable(variableType) && variableType.kind <= kindU64})
		}
	}
	canTakeAddress := !needPunnable && bytes <= element.size && element.kind != kindVector
	if canTakeAddress && (len(candidates) == 0 || g.chance(15)) {
		for attempt := 0; attempt < 3; attempt++ {
			found, root := g.place(s, element, true, false, 1)
			if found == nil || !isMemoryPlace(found) {
				continue
			}
			isStatic := root.isGlobal || ((root.variableType.kind == kindPointer || root.variableType.kind == kindSlice) && root.facts.isStatic)
			if needStatic && !isStatic {
				continue
			}
			address := &node{operation: operationAddressOf, nodeType: pointerType, operands: []*node{found}}
			return address, pointerFacts{bytes: element.size, isStatic: isStatic}
		}
	}
	if len(candidates) == 0 {
		return nil, pointerFacts{}
	}
	chosen := candidates[g.below(len(candidates))]
	value := chosen.value
	facts := chosen.facts
	i32 := g.scalar(kindI32)
	spare := (facts.bytes - bytes) / element.size
	if spare > 0 && g.chance(40) {
		steps := uint64(g.between(1, int(spare)))
		value = &node{operation: operationPointerAdd, nodeType: pointerType, text: "+", operands: []*node{value, g.integerLiteral(i32, steps)}}
		facts.bytes -= uint32(steps) * element.size
		if g.chance(25) {
			back := uint64(g.between(1, int(steps)))
			value = &node{operation: operationPointerAdd, nodeType: pointerType, text: "-", operands: []*node{value, g.integerLiteral(i32, back)}}
			facts.bytes += uint32(back) * element.size
		}
	}
	if g.chance(6) {
		address := &node{operation: operationCast, nodeType: g.scalar(kindU32), operands: []*node{value}}
		value = &node{operation: operationCast, nodeType: pointerType, operands: []*node{address}}
	}
	return value, facts
}

// sliceVariable finds a slice variable in sight; element nil takes any.
func (g *generator) sliceVariable(s *scope, element *dataType, bytes uint32, needPunnable bool) *node {
	var candidates []*variable
	for _, item := range g.visible(s) {
		if item.variableType.kind != kindSlice || item.facts.bytes < bytes || (needPunnable && !item.facts.punnable) {
			continue
		}
		if element == nil || item.variableType.element == element {
			candidates = append(candidates, item)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return g.variableNode(candidates[g.below(len(candidates))])
}

func (g *generator) sliceValue(s *scope, element *dataType, bytes uint32, needStatic bool, needPunnable bool) *node {
	if !needStatic && g.chance(40) {
		if found := g.sliceVariable(s, element, bytes, needPunnable); found != nil {
			return found
		}
	}
	address, facts := g.pointer(s, element, bytes, needStatic, needPunnable)
	if address == nil {
		return nil
	}
	length := g.between(int(bytes/element.size), int(facts.bytes/element.size))
	return &node{operation: operationSliceMake, nodeType: g.sliceOf(element), operands: []*node{address, g.integerLiteral(g.scalar(kindU32), uint64(length))}}
}

// ---------------------------------------------------------------------------------------
// Statements

func (g *generator) statements(s *scope, count int) []*statement {
	visibleBefore := len(s.variables)
	var found []*statement
	for index := 0; index < count; index++ {
		g.spend(s, 1)
		found = append(found, g.statement(s)...)
	}
	s.variables = s.variables[:visibleBefore]
	return found
}

func (g *generator) nested(s *scope, count int) []*statement {
	s.depth++
	found := g.statements(s, count)
	s.depth--
	return found
}

func (g *generator) statement(s *scope) []*statement {
	for attempt := 0; attempt < 6; attempt++ {
		if found := g.statementChoice(s); found != nil {
			return found
		}
	}
	return g.observeSomething(s)
}

func (g *generator) statementChoice(s *scope) []*statement {
	i32 := g.scalar(kindI32)
	choice := g.below(100)
	canNest := s.depth < 3
	switch {
	case choice < 16:
		return g.declaration(s)
	case choice < 40:
		return g.assignment(s)
	case choice < 52:
		return g.observeSomething(s)
	case choice < 56:
		i64 := g.scalar(kindI64)
		source := g.randomRegister()
		value := g.scalarValue(s, source, 3)
		if source != i64 {
			if source.isReal() && g.chance(50) {
				bits := g.call(g.bits64, &node{operation: operationCast, nodeType: g.scalar(kindF64), operands: []*node{value}})
				value = &node{operation: operationCast, nodeType: i64, operands: []*node{bits}}
			} else {
				value = &node{operation: operationCast, nodeType: i64, operands: []*node{value}}
			}
		}
		tag := g.integerLiteral(i32, uint64(g.below(1000)))
		return []*statement{{kind: statementCall, value: &node{operation: operationHost, text: "log", operands: []*node{tag, value}}}}
	case choice < 66:
		if !canNest {
			return nil
		}
		return []*statement{g.branch(s, 0)}
	case choice < 74:
		if !canNest || s.multiplier > 60 {
			return nil
		}
		return g.loop(s)
	case choice < 78:
		if s.loopDepth == 0 {
			return nil
		}
		kind := statementBreak
		if g.chance(50) {
			kind = statementContinue
		}
		body := g.nested(s, g.below(2))
		body = append(body, &statement{kind: kind})
		return []*statement{{kind: statementIf, condition: g.scalarValue(s, i32, 2), body: body}}
	case choice < 86:
		if len(g.program.functions) == 0 {
			return nil
		}
		item := g.program.functions[g.below(len(g.program.functions))]
		if !canSee(s.module, item.module) {
			return nil
		}
		value := g.callFunction(s, item, 3)
		if value == nil {
			return nil
		}
		return []*statement{{kind: statementCall, value: value}}
	case choice < 89:
		if s.function == nil || !canNest {
			return nil
		}
		body := g.nested(s, g.below(2))
		result := &statement{kind: statementReturn}
		if s.function.result != nil {
			if s.function.name == "run" {
				checksum := &variable{name: "checksum", variableType: g.scalar(kindU64), isGlobal: true, module: runtimeModule}
				result.value = g.variableNode(checksum)
			} else {
				result.value = g.value(s, s.function.result, 2)
			}
		}
		body = append(body, result)
		return []*statement{{kind: statementIf, condition: g.scalarValue(s, i32, 2), body: body}}
	case choice < 92:
		if !canNest {
			return nil
		}
		return []*statement{{kind: statementBlock, body: g.nested(s, g.between(1, 4))}}
	case choice < 96:
		return g.bulk(s)
	case choice < 98:
		return g.structureCopy(s)
	case choice < 99:
		if !g.chance(15) {
			return nil
		}
		return []*statement{{kind: statementIf, condition: g.scalarValue(s, i32, 3), body: []*statement{{kind: statementUnreachable}}}}
	}
	if g.withVectors {
		return g.vectorStatement(s)
	}
	return nil
}

func (g *generator) branch(s *scope, chain int) *statement {
	item := &statement{kind: statementIf, condition: g.scalarValue(s, g.scalar(kindI32), 3)}
	item.body = g.nested(s, g.below(4))
	switch {
	case chain < 3 && g.chance(30):
		item.hasElse = true
		item.otherwise = []*statement{g.branch(s, chain+1)}
	case g.chance(50):
		item.hasElse = true
		item.otherwise = g.nested(s, g.below(4))
	}
	return item
}

func (g *generator) loop(s *scope) []*statement {
	i32 := g.scalar(kindI32)
	counterType := g.scalar(kindU32)
	if g.chance(40) {
		counterType = i32
	}
	limit := g.between(1, 7)
	counter := &variable{name: g.fresh("counter"), variableType: counterType, isProtected: true}
	declaration := &statement{kind: statementDeclare, variable: counter, value: g.integerLiteral(counterType, 0)}
	s.variables = append(s.variables, counter)
	condition := &node{operation: operationCompare, nodeType: i32, text: "<", operands: []*node{g.variableNode(counter), g.integerLiteral(counterType, uint64(limit))}}
	if g.chance(35) {
		extra := g.scalarValue(s, i32, 2)
		operands := []*node{condition, extra}
		if g.chance(50) {
			operands = []*node{extra, condition}
		}
		condition = &node{operation: operationLogical, nodeType: i32, text: "&&", operands: operands}
	}
	step := &statement{kind: statementAssign, operator: "+=", target: g.variableNode(counter), value: g.integerLiteral(counterType, 1)}
	s.loopDepth++
	s.multiplier *= limit
	body := append([]*statement{step}, g.nested(s, g.between(1, 5))...)
	s.multiplier /= limit
	s.loopDepth--
	return []*statement{declaration, {kind: statementWhile, condition: condition, body: body}}
}

func (g *generator) declaration(s *scope) []*statement {
	choice := g.below(100)
	item := &variable{name: g.fresh("local")}
	declaration := &statement{kind: statementDeclare, variable: item}
	found := []*statement{declaration}
	values := g.valueStructures()
	switch {
	case choice < 45:
		item.variableType = g.randomRegister()
		if g.withVectors && g.chance(25) {
			item.variableType = g.randomVectorType()
		}
		item.inMemory = g.chance(15)
		if g.chance(80) {
			declaration.value = g.value(s, item.variableType, 3)
		}
	case choice < 58:
		if len(values) == 0 {
			return nil
		}
		item.variableType = values[g.below(len(values))]
		item.inMemory = g.chance(25)
		if g.chance(70) {
			declaration.value = g.value(s, item.variableType, 2)
		}
	case choice < 72:
		item.arrayLength = uint32(g.between(1, 8))
		item.inMemory = true
		item.variableType = g.pointerElement()
		if item.variableType.kind == kindStructure {
			item.arrayLength = uint32(g.between(1, 3))
		}
	case choice < 78:
		if len(g.program.structures) == 0 {
			return nil
		}
		item.variableType = g.program.structures[g.below(len(g.program.structures))].dataType
		item.inMemory = true
	case choice < 92:
		element := g.pointerElement()
		value, facts := g.pointer(s, element, element.size, false, false)
		if value == nil {
			return nil
		}
		item.variableType = g.pointerTo(element)
		item.facts = facts
		declaration.value = value
	default:
		element := g.pointerElement()
		value := g.sliceValue(s, element, element.size, false, false)
		if value == nil || value.operation != operationSliceMake {
			return nil
		}
		item.variableType = g.sliceOf(element)
		item.facts = pointerFacts{bytes: uint32(value.operands[1].integer) * element.size}
		declaration.value = value
	}
	s.variables = append(s.variables, item)
	return found
}

func (g *generator) assignment(s *scope) []*statement {
	target, _ := g.place(s, nil, false, true, 2)
	if target == nil {
		return nil
	}
	if target.operation == operationVariable && target.variable.isProtected {
		return nil
	}
	dataType := target.nodeType
	item := &statement{kind: statementAssign, operator: "=", target: target}
	if dataType.kind == kindVector {
		return g.vectorAssignment(s, item)
	}
	if dataType.kind == kindStructure || g.chance(45) {
		depth := 3
		if g.chance(4) {
			depth = 6
		}
		item.value = g.storedValue(s, storedTypeOf(target), depth)
		return []*statement{item}
	}
	operator := g.realOperator()
	if dataType.isInteger() {
		operator = g.integerOperator()
	}
	item.operator = operator + "="
	if operator == "/" || operator == "%" {
		item.value = g.divisor(s, dataType, 2)
		if storedTypeOf(target) != dataType && isConstantExpression(item.value) {
			item.value = g.integerLiteral(dataType, uint64(g.between(1, 100)))
		}
	} else {
		item.value = g.storedValue(s, storedTypeOf(target), 3)
	}
	return []*statement{item}
}

// structureCopy assigns one structure with array fields to another: a copy of its bytes.
func (g *generator) structureCopy(s *scope) []*statement {
	for _, item := range g.program.structures {
		if item.isValue || !g.chance(50) {
			continue
		}
		target, _ := g.place(s, item.dataType, true, true, 2)
		source, _ := g.place(s, item.dataType, true, false, 2)
		if target == nil || source == nil {
			return nil
		}
		return []*statement{{kind: statementAssign, operator: "=", target: target, value: source}}
	}
	return nil
}

// bulk generates memory.copy or memory.fill over integers.
func (g *generator) bulk(s *scope) []*statement {
	u32 := g.scalar(kindU32)
	element := g.stored[6+g.below(4)]
	if g.chance(50) {
		element = g.stored[g.below(4)]
	}
	bytes := element.size * uint32(g.between(1, 3))
	target, _ := g.pointer(s, element, bytes, false, true)
	if target == nil {
		return nil
	}
	count := g.integerLiteral(u32, uint64(g.between(0, int(bytes))))
	if g.chance(50) {
		return []*statement{{kind: statementFill, operands: []*node{target, g.scalarValue(s, u32, 2), count}}}
	}
	source, _ := g.pointer(s, element, bytes, false, true)
	if source == nil {
		return nil
	}
	return []*statement{{kind: statementCopy, operands: []*node{target, source, count}}}
}

func (g *generator) observeSomething(s *scope) []*statement {
	if g.chance(50) {
		if found, _ := g.place(s, nil, false, false, 2); found != nil {
			return g.observe(s, found)
		}
	}
	dataType := g.randomRegister()
	return g.observe(s, g.scalarValue(s, dataType, 4))
}

// observe folds a value into the checksum; a structure is folded field by field.
func (g *generator) observe(s *scope, value *node) []*statement {
	u64 := g.scalar(kindU64)
	dataType := value.nodeType
	switch dataType.kind {
	case kindPointer, kindSlice:
		return nil
	case kindVector:
		return g.observeVector(s, value)
	case kindStructure:
		if !isPlace(value) {
			return nil
		}
		var found []*statement
		for _, member := range dataType.structure.fields {
			found = append(found, g.observe(s, g.fieldNode(value, member))...)
		}
		return found
	case kindF32:
		value = &node{operation: operationCast, nodeType: u64, operands: []*node{g.call(g.bits32, value)}}
	case kindF64:
		value = g.call(g.bits64, value)
	case kindU64:
	default:
		value = &node{operation: operationCast, nodeType: u64, operands: []*node{value}}
	}
	return []*statement{{kind: statementCall, value: g.call(g.mix, value)}}
}
