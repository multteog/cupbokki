package wasm

func tableCases(collection *oracleCases) {
	collection.valid("table.get", withBody(producesOuter, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpIndex(OpTableGet, playgroundExternalTable)
	}))
	collection.invalid("table.get as the wrong reference type", withBody(producesFunctionReference, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpIndex(OpTableGet, playgroundExternalTable)
	}))
	collection.invalid("table.get with an i64 position", withBody(producesFunctionReference, nil, func(body *Body) {
		pushI64(body, 0)
		body.OpIndex(OpTableGet, playgroundFunctionTable)
	}))
	collection.invalid("table.get of a table that does not exist", withBody(producesFunctionReference, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpIndex(OpTableGet, 3)
	}))
	collection.valid("table.set", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpIndex(OpTableSet, playgroundSecondTable)
	}))
	collection.invalid("table.set with the wrong reference type", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpReferenceType(OpRefNull, ExternalReference)
		body.OpIndex(OpTableSet, playgroundFunctionTable)
	}))
	collection.invalid("table.set with swapped operands", withBody(procedure, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 0)
		body.OpIndex(OpTableSet, playgroundFunctionTable)
	}))
	collection.invalid("table.set of a table that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpIndex(OpTableSet, 3)
	}))
	collection.valid("table.size and table.grow", withBody(producesI32, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, ExternalReference)
		pushI32(body, 1)
		body.OpIndex(OpTableGrow, playgroundExternalTable)
		body.OpIndex(OpTableSize, playgroundSecondTable)
		body.Op(OpI32Add)
	}))
	collection.invalid("table.grow with swapped operands", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpReferenceType(OpRefNull, ExternalReference)
		body.OpIndex(OpTableGrow, playgroundExternalTable)
	}))
	collection.invalid("table.grow with the wrong reference type", withBody(producesI32, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 1)
		body.OpIndex(OpTableGrow, playgroundExternalTable)
	}))
	collection.invalid("table.grow of a table that does not exist", withBody(producesI32, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 1)
		body.OpIndex(OpTableGrow, 3)
	}))
	collection.invalid("table.size of a table that does not exist", withBody(producesI32, nil, func(body *Body) {
		body.OpIndex(OpTableSize, 3)
	}))
	collection.invalid("table.size result used as i64", withBody(producesI64, nil, func(body *Body) {
		body.OpIndex(OpTableSize, 0)
	}))
	collection.valid("table.fill", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 2)
		body.OpIndex(OpTableFill, playgroundFunctionTable)
	}))
	collection.invalid("table.fill with the wrong reference type", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 2)
		body.OpIndex(OpTableFill, playgroundExternalTable)
	}))
	collection.invalid("table.fill without a count", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpIndex(OpTableFill, playgroundFunctionTable)
	}))
	collection.invalid("table.fill of a table that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 2)
		body.OpIndex(OpTableFill, 3)
	}))
	collection.valid("table.copy between funcref tables", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableCopy, playgroundFunctionTable, playgroundSecondTable)
	}))
	collection.valid("table.copy within one table", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableCopy, playgroundExternalTable, playgroundExternalTable)
	}))
	collection.invalid("table.copy between tables of different types", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableCopy, playgroundFunctionTable, playgroundExternalTable)
	}))
	collection.invalid("table.copy from a table that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableCopy, playgroundFunctionTable, 3)
	}))
	collection.invalid("table.copy into a table that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableCopy, 3, playgroundFunctionTable)
	}))
	collection.invalid("table.copy with two operands", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0)
		body.OpIndexPair(OpTableCopy, playgroundFunctionTable, playgroundFunctionTable)
	}))
	collection.invalid("table.copy with an i64 operand", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		pushI64(body, 0)
		pushI32(body, 0)
		body.OpIndexPair(OpTableCopy, playgroundFunctionTable, playgroundFunctionTable)
	}))
	collection.valid("table.init and elem.drop", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableInit, playgroundFunctionElement, playgroundSecondTable)
		body.OpIndex(OpElemDrop, playgroundFunctionElement)
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableInit, playgroundExternalElement, playgroundExternalTable)
		body.OpIndex(OpElemDrop, playgroundExternalElement)
	}))
	collection.invalid("table.init of an externref segment into a funcref table", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableInit, playgroundExternalElement, playgroundFunctionTable)
	}))
	collection.invalid("table.init of a funcref segment into an externref table", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableInit, playgroundFunctionElement, playgroundExternalTable)
	}))
	collection.invalid("table.init of a segment that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableInit, 2, playgroundFunctionTable)
	}))
	collection.invalid("table.init into a table that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpTableInit, playgroundFunctionElement, 3)
	}))
	collection.invalid("table.init with two operands", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0)
		body.OpIndexPair(OpTableInit, playgroundFunctionElement, playgroundFunctionTable)
	}))
	collection.invalid("elem.drop of a segment that does not exist", withBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpElemDrop, 2)
	}))
}

func referenceCases(collection *oracleCases) {
	collection.valid("ref.null of both types", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, ExternalReference)
		body.Op(OpDrop)
		body.OpReferenceType(OpRefNull, FunctionReference)
	}))
	collection.invalid("ref.null of the wrong type", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, ExternalReference)
	}))
	collection.valid("ref.is_null of both types", withBody(producesI32, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, ExternalReference)
		body.Op(OpRefIsNull)
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.Op(OpRefIsNull)
		body.Op(OpI32Add)
	}))
	collection.invalid("ref.is_null of a number", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 0)
		body.Op(OpRefIsNull)
	}))
	collection.invalid("ref.is_null without an operand", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpRefIsNull)
	}))
	collection.valid("ref.func of an exported function", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpIndex(OpRefFunc, playgroundHelper)
	}))
	collection.invalid("ref.func of a function nothing declares", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpIndex(OpRefFunc, playgroundHidden)
	}))
	collection.invalid("ref.func of an import nothing declares", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpIndex(OpRefFunc, playgroundLog)
	}))
	collection.invalid("ref.func of a function that does not exist", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpIndex(OpRefFunc, 50)
	}))
	collection.invalid("ref.func used as externref", withBody(producesOuter, nil, func(body *Body) {
		body.OpIndex(OpRefFunc, playgroundHelper)
	}))
	readHidden := func() *Module {
		return withBody(producesFunctionReference, nil, func(body *Body) {
			body.OpIndex(OpRefFunc, playgroundHidden)
		})
	}
	declaredByDeclarativeSegment := readHidden()
	declaredByDeclarativeSegment.Elements = append(declaredByDeclarativeSegment.Elements,
		Element{Mode: SegmentDeclarative, Type: FunctionReference, FunctionIndices: []uint32{playgroundHidden}})
	collection.valid("ref.func declared by a declarative segment", declaredByDeclarativeSegment)
	declaredByPassiveExpression := readHidden()
	declaredByPassiveExpression.Elements = append(declaredByPassiveExpression.Elements,
		Element{Mode: SegmentPassive, Type: FunctionReference, UsesExpressions: true, Expressions: [][]byte{referenceNull(FunctionReference), referenceFunction(playgroundHidden)}})
	collection.valid("ref.func declared by a passive segment of expressions", declaredByPassiveExpression)
	declaredByActiveSegment := readHidden()
	declaredByActiveSegment.Elements = append(declaredByActiveSegment.Elements,
		Element{Mode: SegmentActive, Offset: constantI32(0), FunctionIndices: []uint32{playgroundHidden}})
	collection.valid("ref.func declared by an active segment", declaredByActiveSegment)
	declaredByGlobal := readHidden()
	declaredByGlobal.Globals = append(declaredByGlobal.Globals,
		Global{Type: GlobalType{Type: FunctionReference}, Initializer: referenceFunction(playgroundHidden)})
	collection.valid("ref.func declared by a global initializer", declaredByGlobal)
	onlyStarted := readHidden()
	onlyStarted.Start = playgroundHidden
	onlyStarted.HasStart = true
	collection.invalid("the start function does not declare a function", onlyStarted)
	selfReference := withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpIndex(OpRefFunc, 3)
	})
	collection.valid("ref.func of the exported function itself", selfReference)
	unexportedSelfReference := withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpIndex(OpRefFunc, 3)
	})
	unexportedSelfReference.Exports = unexportedSelfReference.Exports[:1]
	collection.invalid("ref.func of the function itself when nothing declares it", unexportedSelfReference)
}

func malformedCases(collection *oracleCases) {
	collection.invalid("i32.const without its value", rawBody(procedure, 0x41))
	collection.invalid("i32.const with six bytes", rawBody(procedure, 0x41, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00, 0x1A))
	collection.invalid("i32.const with unused bits set", rawBody(procedure, 0x41, 0x80, 0x80, 0x80, 0x80, 0x10, 0x1A))
	collection.valid("i32.const with five bytes", rawBody(procedure, 0x41, 0x80, 0x80, 0x80, 0x80, 0x78, 0x1A))
	collection.valid("i64.const with ten bytes", rawBody(procedure, 0x42, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x7F, 0x1A))
	collection.valid("i64.const with ten bytes and a zero end", rawBody(procedure, 0x42, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00, 0x1A))
	collection.invalid("i64.const with unused bits set", rawBody(procedure, 0x42, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02, 0x1A))
	collection.invalid("i64.const with unused bits not matching the sign", rawBody(procedure, 0x42, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x7E, 0x1A))
	collection.invalid("i64.const with eleven bytes", rawBody(procedure, 0x42, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00, 0x1A))
	collection.invalid("f32.const with three bytes", rawBody(procedure, 0x43, 0x00, 0x00, 0x00))
	collection.invalid("f64.const with seven bytes", rawBody(procedure, 0x44, 0, 0, 0, 0, 0, 0, 0))
	collection.invalid("v128.const with fifteen bytes", rawBody(procedure, 0xFD, 0x0C, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0))
	collection.invalid("unknown one-byte instruction", rawBody(procedure, 0xC5))
	collection.invalid("unknown instruction 0x27", rawBody(procedure, 0x27))
	collection.invalid("unknown 0xFC instruction", rawBody(procedure, 0xFC, 0x7F))
	collection.invalid("unknown 0xFD instruction", rawBody(procedure, 0xFD, 0x9A, 0x01))
	collection.invalid("prefix without a number", rawBody(procedure, 0xFC))
	collection.invalid("ref.null of a number type", rawBody(procedure, 0xD0, 0x7F, 0x1A))
	collection.invalid("local.get with six index bytes", rawBody(consumesI32, 0x20, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00, 0x1A))
	collection.valid("local.get with a padded index", rawBody(consumesI32, 0x20, 0x80, 0x80, 0x80, 0x80, 0x00, 0x1A))
	collection.invalid("block with an unknown block type", rawBody(procedure, 0x02, 0x50, 0x0B))
	collection.invalid("block without a block type", rawBody(procedure, 0x02))
	collection.invalid("typed select with an unknown type", rawBody(procedure, 0x00, 0x1C, 0x01, 0x50))
	collection.invalid("typed select with a missing type", rawBody(procedure, 0x00, 0x1C, 0x01))
	collection.invalid("typed select with a count beyond the body", rawBody(procedure, 0x00, 0x1C, 0x05, 0x7F))
	collection.invalid("branch table without a default", rawBody(consumesI32, 0x20, 0x00, 0x0E, 0x01, 0x00))
	collection.invalid("branch table with a count beyond the body", rawBody(consumesI32, 0x20, 0x00, 0x0E, 0xFF, 0xFF, 0xFF, 0xFF, 0x0F, 0x00, 0x00))
	collection.invalid("branch table with a malformed label", rawBody(consumesI32, 0x20, 0x00, 0x0E, 0x01, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00, 0x00))
	collection.invalid("load without an offset", rawBody(procedure, 0x41, 0x00, 0x28, 0x02))
	collection.invalid("call_indirect without a table", rawBody(procedure, 0x41, 0x00, 0x11, 0x00))
	collection.invalid("lane instruction without a lane", rawBody(procedure, 0xFD, 0x0C, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xFD, 0x15))
	collection.invalid("local of an unknown type", bareBody(procedure, []ValueType{I32, 0x12}, func(body *Body) {}))
	collection.valid("v128.const with a padded instruction number", rawBody(producesV128, 0xFD, 0x8C, 0x80, 0x00, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0))
}
