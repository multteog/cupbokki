package wasm

func twoConstants() []byte {
	var body Body
	body.OpI32(OpI32Const, 1)
	body.OpI32(OpI32Const, 2)
	return body.Bytes()
}

func constantThenNop() []byte {
	var body Body
	body.OpI32(OpI32Const, 1)
	body.Op(OpNop)
	return body.Bytes()
}

func localRead() []byte {
	var body Body
	body.OpIndex(OpLocalGet, 0)
	return body.Bytes()
}

func typeAndLimitCases(collection *oracleCases) {
	collection.valid("empty module", &Module{})
	collection.valid("playground", playgroundModule())

	missingType := playgroundModule()
	missingType.Functions[1].TypeIndex = 7
	collection.invalid("function with a type that does not exist", missingType)
	missingImportType := playgroundModule()
	missingImportType.Imports[0].TypeIndex = 7
	collection.invalid("imported function with a type that does not exist", missingImportType)
	unknownValueType := playgroundModule()
	unknownValueType.Types = append(unknownValueType.Types, FunctionType{Parameters: []ValueType{0x12}})
	collection.invalid("type with an unknown value type", unknownValueType)
	unknownResultType := playgroundModule()
	unknownResultType.Types = append(unknownResultType.Types, FunctionType{Results: []ValueType{I32, 0x40}})
	collection.invalid("type with an unknown result type", unknownResultType)
	unknownImportKind := playgroundModule()
	unknownImportKind.Imports = append(unknownImportKind.Imports, Import{Module: "env", Name: "odd", Kind: 7})
	collection.invalid("import of an unknown kind", unknownImportKind)

	table := func(tableType TableType) *Module {
		return &Module{Tables: []Table{{Type: tableType}}}
	}
	collection.valid("table with equal minimum and maximum", table(TableType{Element: ExternalReference, Limits: Limits{Minimum: 3, Maximum: 3, HasMaximum: true}}))
	collection.invalid("table with a minimum above its maximum", table(TableType{Element: FunctionReference, Limits: Limits{Minimum: 4, Maximum: 3, HasMaximum: true}}))
	collection.invalid("table of numbers", table(TableType{Element: I32, Limits: Limits{Minimum: 1}}))
	collection.valid("two tables", &Module{Tables: []Table{{Type: TableType{Element: FunctionReference}}, {Type: TableType{Element: FunctionReference}}}})
	importedTable := func(tableType TableType) *Module {
		return &Module{Imports: []Import{{Module: "env", Name: "table", Kind: ExternalTable, Table: tableType}}}
	}
	collection.valid("imported table", importedTable(TableType{Element: FunctionReference, Limits: Limits{Minimum: 1, Maximum: 2, HasMaximum: true}}))
	collection.invalid("imported table with a minimum above its maximum", importedTable(TableType{Element: FunctionReference, Limits: Limits{Minimum: 3, Maximum: 2, HasMaximum: true}}))

	memory := func(limits Limits) *Module {
		return &Module{Memories: []Memory{{Limits: limits}}}
	}
	collection.valid("memory of the largest size", memory(Limits{Minimum: 65536, Maximum: 65536, HasMaximum: true}))
	collection.valid("memory without pages", memory(Limits{}))
	collection.invalid("memory with a minimum above its maximum", memory(Limits{Minimum: 2, Maximum: 1, HasMaximum: true}))
	collection.invalid("memory with a minimum above the limit", memory(Limits{Minimum: 65537}))
	collection.invalid("memory with a maximum above the limit", memory(Limits{Minimum: 1, Maximum: 65537, HasMaximum: true}))
	collection.invalid("memory with both sizes above the limit", memory(Limits{Minimum: 70000, Maximum: 70001, HasMaximum: true}))
	importedMemory := func(limits Limits) *Module {
		return &Module{Imports: []Import{{Module: "env", Name: "memory", Kind: ExternalMemory, Memory: limits}}}
	}
	collection.valid("imported memory", importedMemory(Limits{Minimum: 1, Maximum: 2, HasMaximum: true}))
	collection.invalid("imported memory with a minimum above its maximum", importedMemory(Limits{Minimum: 3, Maximum: 2, HasMaximum: true}))
	collection.invalid("imported memory above the limit", importedMemory(Limits{Minimum: 65537}))
}

func globalCases(collection *oracleCases) {
	global := func(globalType GlobalType, initializer []byte) *Module {
		module := playgroundModule()
		module.Globals = append(module.Globals, Global{Type: globalType, Initializer: initializer})
		return module
	}
	var vector Body
	vector.OpBytes16(OpV128Const, [16]byte{1, 2, 3})
	var real Body
	real.OpF32(OpF32Const, 0x3F800000)
	collection.valid("vector global", global(GlobalType{Type: V128, Mutable: true}, vector.Bytes()))
	collection.valid("f32 global", global(GlobalType{Type: F32}, real.Bytes()))
	collection.valid("global copied from an imported immutable global", global(GlobalType{Type: I32, Mutable: true}, globalRead(playgroundBase)))
	collection.valid("funcref global", global(GlobalType{Type: FunctionReference}, referenceFunction(playgroundHidden)))
	collection.valid("funcref global naming an import", global(GlobalType{Type: FunctionReference}, referenceFunction(playgroundLog)))
	collection.valid("null externref global", global(GlobalType{Type: ExternalReference}, referenceNull(ExternalReference)))
	collection.invalid("global with an initializer of the wrong type", global(GlobalType{Type: I64}, constantI32(1)))
	collection.invalid("f32 global with an i32 initializer", global(GlobalType{Type: F32}, constantI32(1)))
	collection.invalid("global without an initializer", global(GlobalType{Type: I32}, nil))
	collection.invalid("global with two constants", global(GlobalType{Type: I32}, twoConstants()))
	collection.invalid("global with a constant and a nop", global(GlobalType{Type: I32}, constantThenNop()))
	collection.invalid("global reading a local", global(GlobalType{Type: I32}, localRead()))
	collection.invalid("global copied from a mutable imported global", global(GlobalType{Type: I32}, globalRead(playgroundLimit)))
	collection.invalid("global copied from a global that does not exist", global(GlobalType{Type: I32}, globalRead(30)))
	collection.invalid("global copied from a global of another type", global(GlobalType{Type: I64}, globalRead(playgroundBase)))
	collection.invalid("funcref global with a null externref", global(GlobalType{Type: FunctionReference}, referenceNull(ExternalReference)))
	collection.invalid("externref global with a function reference", global(GlobalType{Type: ExternalReference}, referenceFunction(playgroundHelper)))
	collection.invalid("funcref global naming a function that does not exist", global(GlobalType{Type: FunctionReference}, referenceFunction(30)))
	collection.invalid("global with a malformed initializer", global(GlobalType{Type: I32}, []byte{0x41}))
	collection.invalid("global of an unknown type", global(GlobalType{Type: 0x33}, constantI32(1)))
	importedUnknown := playgroundModule()
	importedUnknown.Imports = append(importedUnknown.Imports, Import{Module: "env", Name: "odd", Kind: ExternalGlobal, Global: GlobalType{Type: 0x33}})
	collection.invalid("imported global of an unknown type", importedUnknown)
}

func exportAndStartCases(collection *oracleCases) {
	export := func(kind ExternalKind, index uint32) *Module {
		module := playgroundModule()
		module.Exports = append(module.Exports, Export{Name: "extra", Kind: kind, Index: index})
		return module
	}
	collection.valid("export the last function", export(ExternalFunction, 2))
	collection.invalid("export a function that does not exist", export(ExternalFunction, 3))
	collection.valid("export the last table", export(ExternalTable, 2))
	collection.invalid("export a table that does not exist", export(ExternalTable, 3))
	collection.valid("export the memory", export(ExternalMemory, 0))
	collection.invalid("export a memory that does not exist", export(ExternalMemory, 1))
	collection.valid("export the last global", export(ExternalGlobal, 5))
	collection.invalid("export a global that does not exist", export(ExternalGlobal, 6))
	collection.valid("export a mutable imported global", export(ExternalGlobal, playgroundLimit))
	collection.invalid("export of an unknown kind", export(9, 0))
	collection.invalid("two exports with one name", withExport(export(ExternalTable, 0), Export{Name: "extra", Kind: ExternalMemory, Index: 0}))
	collection.invalid("two exports of one item with one name", withExport(export(ExternalFunction, 1), Export{Name: "extra", Kind: ExternalFunction, Index: 1}))
	collection.valid("two exports of one item with two names", withExport(export(ExternalFunction, 1), Export{Name: "", Kind: ExternalFunction, Index: 1}))

	start := func(functionIndex uint32) *Module {
		module := playgroundModule()
		module.Start = functionIndex
		module.HasStart = true
		return module
	}
	collection.valid("start function", start(playgroundHidden))
	collection.invalid("start function with parameters", start(playgroundLog))
	collection.invalid("start function with parameters and a result", start(playgroundHelper))
	collection.invalid("start function that does not exist", start(3))
	withResult := start(3)
	withResult.Functions = append(withResult.Functions, Function{TypeIndex: withResult.TypeIndex(producesI32), Code: constantI32(1)})
	collection.invalid("start function with a result", withResult)
	importedStart := &Module{
		Types:    []FunctionType{{}},
		Imports:  []Import{{Module: "env", Name: "boot", Kind: ExternalFunction, TypeIndex: 0}},
		Start:    0,
		HasStart: true,
	}
	collection.valid("imported start function", importedStart)
	collection.valid("start index is ignored without HasStart", &Module{Start: 12})
}

func withExport(module *Module, export Export) *Module {
	module.Exports = append(module.Exports, export)
	return module
}

func segmentCases(collection *oracleCases) {
	element := func(segment Element) *Module {
		module := playgroundModule()
		module.Elements = append(module.Elements, segment)
		return module
	}
	nullOuter := [][]byte{referenceNull(ExternalReference)}
	collection.valid("active segment of function indices", element(Element{Mode: SegmentActive, Offset: constantI32(1), FunctionIndices: []uint32{0, 1, 2}}))
	collection.valid("active segment in the third table", element(Element{Mode: SegmentActive, TableIndex: playgroundSecondTable, Offset: constantI32(0), FunctionIndices: []uint32{2}}))
	collection.valid("active segment of expressions", element(Element{Mode: SegmentActive, Offset: constantI32(0), UsesExpressions: true, Expressions: [][]byte{referenceFunction(2), referenceNull(FunctionReference)}}))
	collection.valid("active externref segment", element(Element{Mode: SegmentActive, TableIndex: playgroundExternalTable, Type: ExternalReference, Offset: constantI32(0), UsesExpressions: true, Expressions: nullOuter}))
	collection.valid("active segment with an offset from an imported global", element(Element{Mode: SegmentActive, Offset: globalRead(playgroundBase), FunctionIndices: []uint32{1}}))
	collection.valid("empty declarative segment", element(Element{Mode: SegmentDeclarative, Type: FunctionReference}))
	collection.valid("declarative segment of expressions", element(Element{Mode: SegmentDeclarative, Type: FunctionReference, UsesExpressions: true, Expressions: [][]byte{referenceFunction(0)}}))
	collection.invalid("active segment in a table that does not exist", element(Element{Mode: SegmentActive, TableIndex: 3, Offset: constantI32(0), FunctionIndices: []uint32{1}}))
	collection.invalid("active funcref segment in an externref table", element(Element{Mode: SegmentActive, TableIndex: playgroundExternalTable, Offset: constantI32(0), FunctionIndices: []uint32{1}}))
	collection.invalid("active externref segment in a funcref table", element(Element{Mode: SegmentActive, TableIndex: playgroundSecondTable, Type: ExternalReference, Offset: constantI32(0), UsesExpressions: true, Expressions: nullOuter}))
	collection.invalid("active externref segment in table zero", element(Element{Mode: SegmentActive, Type: ExternalReference, Offset: constantI32(0), UsesExpressions: true, Expressions: nullOuter}))
	collection.invalid("active segment with an i64 offset", element(Element{Mode: SegmentActive, Offset: constantI64(0), FunctionIndices: []uint32{1}}))
	collection.invalid("active segment without an offset", element(Element{Mode: SegmentActive, FunctionIndices: []uint32{1}}))
	collection.invalid("active segment with an offset from a mutable global", element(Element{Mode: SegmentActive, Offset: globalRead(playgroundLimit), FunctionIndices: []uint32{1}}))
	collection.invalid("active segment with two offsets", element(Element{Mode: SegmentActive, Offset: twoConstants(), FunctionIndices: []uint32{1}}))
	collection.invalid("segment naming a function that does not exist", element(Element{Mode: SegmentPassive, Type: FunctionReference, FunctionIndices: []uint32{1, 3}}))
	collection.invalid("declarative segment naming a function that does not exist", element(Element{Mode: SegmentDeclarative, Type: FunctionReference, FunctionIndices: []uint32{3}}))
	collection.invalid("funcref segment with a null externref", element(Element{Mode: SegmentPassive, Type: FunctionReference, UsesExpressions: true, Expressions: nullOuter}))
	collection.invalid("externref segment with a function reference", element(Element{Mode: SegmentPassive, Type: ExternalReference, UsesExpressions: true, Expressions: [][]byte{referenceFunction(1)}}))
	collection.invalid("segment with a number item", element(Element{Mode: SegmentPassive, Type: FunctionReference, UsesExpressions: true, Expressions: [][]byte{constantI32(1)}}))
	collection.invalid("segment with an expression naming a function that does not exist", element(Element{Mode: SegmentPassive, Type: FunctionReference, UsesExpressions: true, Expressions: [][]byte{referenceFunction(3)}}))
	collection.invalid("segment with an empty expression", element(Element{Mode: SegmentPassive, Type: FunctionReference, UsesExpressions: true, Expressions: [][]byte{nil}}))
	withoutTables := &Module{Elements: []Element{{Mode: SegmentActive, Offset: constantI32(0)}}}
	collection.invalid("active segment in a module without tables", withoutTables)
	collection.valid("passive segment in a module without tables", &Module{Elements: []Element{{Mode: SegmentPassive, Type: FunctionReference}}})

	data := func(segment DataSegment) *Module {
		module := playgroundModule()
		module.Data = append(module.Data, segment)
		return module
	}
	collection.valid("active data", data(DataSegment{Mode: SegmentActive, Offset: constantI32(8), Bytes: []byte("text")}))
	collection.valid("active data with an offset from an imported global", data(DataSegment{Mode: SegmentActive, Offset: globalRead(playgroundBase)}))
	collection.invalid("active data in a memory that does not exist", data(DataSegment{Mode: SegmentActive, MemoryIndex: 1, Offset: constantI32(8)}))
	collection.invalid("active data with an i64 offset", data(DataSegment{Mode: SegmentActive, Offset: constantI64(8)}))
	collection.invalid("active data without an offset", data(DataSegment{Mode: SegmentActive}))
	collection.invalid("active data with an offset from a mutable global", data(DataSegment{Mode: SegmentActive, Offset: globalRead(playgroundLimit)}))
	collection.invalid("active data with an offset from a global that does not exist", data(DataSegment{Mode: SegmentActive, Offset: globalRead(77)}))
	collection.invalid("active data with a reference offset", data(DataSegment{Mode: SegmentActive, Offset: referenceNull(FunctionReference)}))
	collection.invalid("active data in a module without a memory", &Module{Data: []DataSegment{{Mode: SegmentActive, Offset: constantI32(0)}}})
	collection.valid("passive data in a module without a memory", &Module{Data: []DataSegment{{Mode: SegmentPassive, Bytes: []byte{1}}}})
}

func moduleCases(collection *oracleCases) {
	typeAndLimitCases(collection)
	globalCases(collection)
	exportAndStartCases(collection)
	segmentCases(collection)
}

// stricterThanEngineCases lists modules that WebAssembly 2.0 rejects although current engines,
// which implement later proposals (multiple memories, extended constant expressions, reading
// module globals in constant expressions, element segments of any value type), accept them; and
// modules whose in-memory form is
// inconsistent in a way the binary format cannot express.
func stricterThanEngineCases() []oracleCase {
	var collection oracleCases
	collection.invalid("two memories", &Module{Memories: []Memory{{Limits: Limits{Minimum: 1}}, {Limits: Limits{Minimum: 1}}}})
	collection.invalid("imported and defined memory", &Module{
		Imports:  []Import{{Module: "env", Name: "memory", Kind: ExternalMemory, Memory: Limits{Minimum: 1}}},
		Memories: []Memory{{Limits: Limits{Minimum: 1}}},
	})
	var sum Body
	sum.OpI32(OpI32Const, 1)
	sum.OpI32(OpI32Const, 2)
	sum.Op(OpI32Add)
	collection.invalid("arithmetic in a global initializer", &Module{Globals: []Global{{Type: GlobalType{Type: I32}, Initializer: sum.Bytes()}}})
	collection.invalid("global initializer reading a global of the module", &Module{Globals: []Global{
		{Type: GlobalType{Type: I32}, Initializer: constantI32(1)},
		{Type: GlobalType{Type: I32}, Initializer: globalRead(0)},
	}})
	collection.invalid("data offset reading a global of the module", &Module{
		Memories: []Memory{{Limits: Limits{Minimum: 1}}},
		Globals:  []Global{{Type: GlobalType{Type: I32}, Initializer: constantI32(1)}},
		Data:     []DataSegment{{Mode: SegmentActive, Offset: globalRead(0)}},
	})
	collection.invalid("externref segment that lists function indices", &Module{
		Types:     []FunctionType{{}},
		Functions: []Function{{}},
		Elements:  []Element{{Mode: SegmentPassive, Type: ExternalReference, FunctionIndices: []uint32{0}}},
	})
	collection.invalid("element segment of numbers", &Module{Elements: []Element{{Mode: SegmentPassive, Type: I32, UsesExpressions: true, Expressions: [][]byte{constantI32(1)}}}})
	collection.invalid("declarative data segment", &Module{Data: []DataSegment{{Mode: SegmentDeclarative}}})
	collection.invalid("element segment of an unknown mode", &Module{Elements: []Element{{Mode: 3, Type: FunctionReference}}})
	return collection.cases
}
