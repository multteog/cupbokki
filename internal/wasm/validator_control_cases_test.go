package wasm

func controlCases(collection *oracleCases) {
	collection.valid("empty body", withBody(procedure, nil, func(body *Body) {}))
	collection.invalid("empty body that must produce i32", withBody(producesI32, nil, func(body *Body) {}))
	collection.invalid("value left at the end", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
	}))
	collection.invalid("two values for one result", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2)
	}))
	collection.valid("two results", withBody(producesPair, nil, func(body *Body) {
		pushI32(body, 1)
		pushI64(body, 2)
	}))
	collection.invalid("two results in the wrong order", withBody(producesPair, nil, func(body *Body) {
		pushI64(body, 2)
		pushI32(body, 1)
	}))
	collection.valid("nop in an empty block", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		body.Op(OpNop)
		body.Op(OpEnd)
	}))
	collection.valid("value block", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		pushI32(body, 1)
		body.Op(OpEnd)
	}))
	collection.invalid("value block without a value", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		body.Op(OpEnd)
	}))
	collection.invalid("value block with the wrong value", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		pushI64(body, 1)
		body.Op(OpEnd)
	}))
	collection.invalid("empty block that leaves a value", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		pushI32(body, 1)
		body.Op(OpEnd)
	}))
	collection.invalid("block cannot use operands below it", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpBlock(OpBlock, blockOfI32)
		body.Op(OpI32Eqz)
		body.Op(OpEnd)
	}))
	collection.valid("block with a parameter", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpBlock(OpBlock, blockOfType(typeUnary))
		body.Op(OpI32Eqz)
		body.Op(OpEnd)
	}))
	collection.invalid("block with a parameter that is missing", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfType(typeUnary))
		body.Op(OpI32Eqz)
		body.Op(OpEnd)
	}))
	collection.invalid("block with a parameter of the wrong type", withBody(producesI32, nil, func(body *Body) {
		pushI64(body, 1)
		body.OpBlock(OpBlock, blockOfType(typeUnary))
		body.Op(OpI32Eqz)
		body.Op(OpEnd)
	}))
	collection.invalid("block type index out of range", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfType(99))
		body.Op(OpEnd)
	}))
	collection.valid("block with two results", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfType(typePair))
		pushI32(body, 1, 2)
		body.Op(OpEnd)
		body.Op(OpI32Add)
	}))
	collection.valid("block turning one value into two", withBody(producesPair, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpBlock(OpBlock, blockOfType(typeUnaryToPair))
		pushI64(body, 7)
		body.Op(OpEnd)
	}))
	collection.valid("loop with a parameter and a branch back", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpBlock(OpLoop, blockOfType(typeUnary))
		body.OpIndex(OpBr, 0)
		body.Op(OpEnd)
	}))
	collection.invalid("branch back to a loop without its parameter", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpBlock(OpLoop, blockOfType(typeUnary))
		body.Op(OpDrop)
		body.OpIndex(OpBr, 0)
		body.Op(OpEnd)
	}))
	collection.valid("branch back to a value loop needs no value", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpLoop, blockOfI32)
		body.OpIndex(OpBr, 0)
		body.Op(OpEnd)
	}))
	collection.invalid("branch out of a value block without a value", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		body.OpIndex(OpBr, 0)
		body.Op(OpEnd)
	}))
	collection.valid("if with else", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, blockOfI32)
		pushI32(body, 1)
		body.Op(OpElse)
		pushI32(body, 2)
		body.Op(OpEnd)
	}))
	collection.invalid("if with else of the wrong type", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, blockOfI32)
		pushI32(body, 1)
		body.Op(OpElse)
		pushI64(body, 2)
		body.Op(OpEnd)
	}))
	collection.invalid("if whose first part leaves the wrong type", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, blockOfI32)
		pushI64(body, 1)
		body.Op(OpElse)
		pushI32(body, 2)
		body.Op(OpEnd)
	}))
	collection.invalid("value if without else", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, blockOfI32)
		pushI32(body, 1)
		body.Op(OpEnd)
	}))
	collection.valid("empty if without else", withBody(consumesI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, emptyBlock)
		body.Op(OpNop)
		body.Op(OpEnd)
	}))
	collection.valid("if without else that keeps its parameter", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, blockOfType(typeUnary))
		body.Op(OpI32Eqz)
		body.Op(OpEnd)
	}))
	collection.invalid("if without else whose results differ from its parameters", withBody(producesPair, nil, func(body *Body) {
		pushI32(body, 1, 1)
		body.OpBlock(OpIf, blockOfType(typeUnaryToPair))
		pushI64(body, 1)
		body.Op(OpEnd)
	}))
	collection.valid("if with else and a parameter", withBody(producesPair, nil, func(body *Body) {
		pushI32(body, 1, 1)
		body.OpBlock(OpIf, blockOfType(typeUnaryToPair))
		pushI64(body, 1)
		body.Op(OpElse)
		pushI64(body, 2)
		body.Op(OpEnd)
	}))
	collection.invalid("else does not see the values of the first part", withBody(producesPair, nil, func(body *Body) {
		pushI32(body, 1, 1)
		body.OpBlock(OpIf, blockOfType(typeUnaryToPair))
		pushI64(body, 1)
		body.Op(OpElse)
		body.Op(OpEnd)
	}))
	collection.invalid("if without a condition", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpIf, emptyBlock)
		body.Op(OpEnd)
	}))
	collection.invalid("if with an i64 condition", withBody(procedure, nil, func(body *Body) {
		pushI64(body, 1)
		body.OpBlock(OpIf, emptyBlock)
		body.Op(OpEnd)
	}))
	collection.invalid("else at function level", withBody(procedure, nil, func(body *Body) {
		body.Op(OpElse)
	}))
	collection.invalid("else inside a block", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		body.Op(OpElse)
		body.Op(OpEnd)
	}))
	collection.invalid("else inside a loop", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpLoop, emptyBlock)
		body.Op(OpElse)
		body.Op(OpEnd)
	}))
	collection.invalid("two else parts", withBody(consumesI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, emptyBlock)
		body.Op(OpElse)
		body.Op(OpElse)
		body.Op(OpEnd)
	}))
	collection.invalid("end without a block", withBody(procedure, nil, func(body *Body) {
		body.Op(OpEnd)
	}))
	collection.invalid("end without a block followed by code", withBody(procedure, nil, func(body *Body) {
		body.Op(OpEnd)
		body.Op(OpNop)
	}))
	collection.invalid("block that is never closed", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
	}))
	collection.invalid("two blocks, one closed", withBody(procedure, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		body.OpBlock(OpLoop, emptyBlock)
		body.Op(OpEnd)
	}))
}

func branchCases(collection *oracleCases) {
	collection.valid("branch to the function label", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpBr, 0)
	}))
	collection.invalid("branch to a label that does not exist", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpBr, 1)
	}))
	collection.invalid("branch with the wrong value", withBody(producesI32, nil, func(body *Body) {
		pushI64(body, 1)
		body.OpIndex(OpBr, 0)
	}))
	collection.valid("branch out of a nested block", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		pushI32(body, 1)
		body.OpIndex(OpBr, 1)
		body.Op(OpEnd)
		pushI32(body, 2)
	}))
	collection.valid("conditional branch", withBody(unaryI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		pushI32(body, 1)
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpBrIf, 0)
		body.Op(OpEnd)
	}))
	collection.invalid("conditional branch without a condition", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		body.OpIndex(OpBrIf, 0)
		body.Op(OpEnd)
		pushI32(body, 0)
	}))
	collection.invalid("conditional branch with the wrong value", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		pushI64(body, 1)
		pushI32(body, 1)
		body.OpIndex(OpBrIf, 0)
		body.Op(OpEnd)
	}))
	collection.invalid("conditional branch to a label that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpBrIf, 3)
	}))
	collection.invalid("conditional branch with an i64 condition", withBody(procedure, nil, func(body *Body) {
		pushI64(body, 1)
		body.OpIndex(OpBrIf, 0)
	}))
	collection.valid("branch table", withBody(unaryI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		body.OpBlock(OpBlock, blockOfI32)
		pushI32(body, 5)
		body.OpIndex(OpLocalGet, 0)
		body.OpBranchTable(OpBrTable, []uint32{0, 1, 2}, 1)
		body.Op(OpEnd)
		body.Op(OpEnd)
	}))
	collection.valid("branch table with only a default", withBody(consumesI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBranchTable(OpBrTable, nil, 0)
	}))
	collection.invalid("branch table whose labels take different counts", withBody(unaryI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		pushI32(body, 5)
		body.OpIndex(OpLocalGet, 0)
		body.OpBranchTable(OpBrTable, []uint32{0}, 1)
		body.Op(OpEnd)
		pushI32(body, 5)
	}))
	collection.invalid("branch table with a label that does not exist", withBody(consumesI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBranchTable(OpBrTable, []uint32{0, 4}, 0)
	}))
	collection.invalid("branch table with a default that does not exist", withBody(consumesI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBranchTable(OpBrTable, []uint32{0}, 9)
	}))
	collection.invalid("branch table with an i64 selector", withBody(procedure, nil, func(body *Body) {
		pushI64(body, 0)
		body.OpBranchTable(OpBrTable, []uint32{0}, 0)
	}))
	collection.invalid("branch table without a selector", withBody(procedure, nil, func(body *Body) {
		body.OpBranchTable(OpBrTable, []uint32{0}, 0)
	}))
	collection.invalid("branch table whose labels take different types", withBody(producesI64, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		pushI32(body, 5, 0)
		body.OpBranchTable(OpBrTable, []uint32{0}, 1)
		body.Op(OpEnd)
		body.Op(OpI64ExtendI32S)
	}))
	collection.valid("branch table in unreachable code with labels of different types", withBody(producesI64, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		body.Op(OpUnreachable)
		body.OpBranchTable(OpBrTable, []uint32{0}, 1)
		body.Op(OpEnd)
		body.Op(OpI64ExtendI32S)
	}))
	collection.invalid("branch table in unreachable code with labels of different counts", withBody(producesI64, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		body.Op(OpUnreachable)
		body.OpBranchTable(OpBrTable, []uint32{0}, 1)
		body.Op(OpEnd)
		pushI64(body, 1)
	}))
	collection.invalid("branch table in unreachable code with a known wrong value", withBody(producesI64, nil, func(body *Body) {
		body.OpBlock(OpBlock, blockOfI32)
		body.Op(OpUnreachable)
		pushI64(body, 1)
		pushI32(body, 0)
		body.OpBranchTable(OpBrTable, []uint32{0}, 0)
		body.Op(OpEnd)
		body.Op(OpI64ExtendI32S)
	}))
	collection.valid("branch table to a loop takes the loop parameters", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpBlock(OpLoop, blockOfType(typeUnary))
		pushI32(body, 0)
		body.OpBranchTable(OpBrTable, []uint32{0, 1}, 0)
		body.Op(OpEnd)
	}))
	collection.valid("return with its value", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.Op(OpReturn)
	}))
	collection.invalid("return without its value", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpReturn)
	}))
	collection.invalid("return with the wrong value", withBody(producesI32, nil, func(body *Body) {
		pushI64(body, 1)
		body.Op(OpReturn)
	}))
	collection.valid("return from a nested block with values below", withBody(producesI32, nil, func(body *Body) {
		pushI64(body, 1)
		body.OpBlock(OpBlock, emptyBlock)
		pushI32(body, 1)
		body.Op(OpReturn)
		body.Op(OpEnd)
		body.Op(OpDrop)
		pushI32(body, 2)
	}))
}

func unreachableCases(collection *oracleCases) {
	collection.valid("unreachable satisfies any result", withBody(producesPair, nil, func(body *Body) {
		body.Op(OpUnreachable)
	}))
	collection.valid("operands appear from nothing after unreachable", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.Op(OpI32Add)
	}))
	collection.valid("operands appear from nothing after return", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.Op(OpReturn)
		body.Op(OpI32Add)
	}))
	collection.valid("operands appear from nothing after a branch", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpBr, 0)
		body.Op(OpI64Eqz)
	}))
	collection.invalid("a known operand after unreachable is still checked", withBody(producesI64, nil, func(body *Body) {
		body.Op(OpUnreachable)
		pushI32(body, 1)
		body.Op(OpI64Add)
	}))
	collection.valid("one known and one unknown operand after unreachable", withBody(producesI64, nil, func(body *Body) {
		body.Op(OpUnreachable)
		pushI64(body, 1)
		body.Op(OpI64Add)
	}))
	collection.invalid("the result type is still checked after unreachable", withBody(producesI64, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.Op(OpI32Add)
	}))
	collection.invalid("too many values after unreachable", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		pushI32(body, 1, 2)
	}))
	collection.valid("drop after unreachable", withBody(procedure, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.Op(OpDrop)
	}))
	collection.valid("select of unknown operands", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.Op(OpSelect)
	}))
	collection.valid("select of unknown operands used as i64", withBody(producesI64, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.Op(OpSelect)
		body.Op(OpI64Eqz)
		body.Op(OpDrop)
		body.Op(OpUnreachable)
	}))
	collection.valid("select of one known operand after unreachable", withBody(producesI64, nil, func(body *Body) {
		body.Op(OpUnreachable)
		pushI64(body, 1)
		pushI32(body, 1)
		body.Op(OpSelect)
	}))
	collection.invalid("select of different known operands after unreachable", withBody(producesI64, nil, func(body *Body) {
		body.Op(OpUnreachable)
		pushI32(body, 1)
		pushI64(body, 1)
		pushI32(body, 1)
		body.Op(OpSelect)
	}))
	collection.invalid("select of a known reference after unreachable", withBody(producesFunctionReference, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 1)
		body.Op(OpSelect)
	}))
	collection.invalid("a block after unreachable is reachable inside", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.OpBlock(OpBlock, blockOfI32)
		body.Op(OpEnd)
	}))
	collection.valid("a block after unreachable takes unknown parameters", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.OpBlock(OpBlock, blockOfType(typeUnary))
		body.Op(OpEnd)
	}))
	collection.invalid("unreachable in a block does not reach outside", withBody(producesI32, nil, func(body *Body) {
		body.OpBlock(OpBlock, emptyBlock)
		body.Op(OpUnreachable)
		body.Op(OpEnd)
	}))
	collection.valid("else part starts reachable again", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, blockOfI32)
		body.Op(OpUnreachable)
		body.Op(OpElse)
		pushI32(body, 1)
		body.Op(OpEnd)
	}))
	collection.invalid("else part after an unreachable first part still needs its value", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpBlock(OpIf, blockOfI32)
		body.Op(OpUnreachable)
		body.Op(OpElse)
		body.Op(OpEnd)
	}))
	collection.valid("ref.is_null of an unknown operand", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.Op(OpRefIsNull)
	}))
	collection.valid("conditional branch after unreachable", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.OpIndex(OpBrIf, 0)
	}))
	collection.invalid("conditional branch after unreachable with a known wrong value", withBody(producesI32, nil, func(body *Body) {
		body.Op(OpUnreachable)
		pushI64(body, 1)
		pushI32(body, 1)
		body.OpIndex(OpBrIf, 0)
	}))
	collection.invalid("index checks still apply in unreachable code", withBody(procedure, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.OpIndex(OpLocalGet, 7)
		body.Op(OpDrop)
	}))
	collection.invalid("label checks still apply in unreachable code", withBody(procedure, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.OpIndex(OpBr, 5)
	}))
}

func callCases(collection *oracleCases) {
	collection.valid("call an import", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpCall, playgroundLog)
	}))
	collection.valid("call a function of the module", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2)
		body.OpIndex(OpCall, playgroundHelper)
	}))
	collection.valid("call itself", withBody(producesI32, nil, func(body *Body) {
		body.OpIndex(OpCall, 3)
	}))
	collection.invalid("call without an argument", withBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpCall, playgroundLog)
	}))
	collection.invalid("call with a wrong argument", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		pushI64(body, 2)
		body.OpIndex(OpCall, playgroundHelper)
	}))
	collection.invalid("call a function that does not exist", withBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpCall, 40)
	}))
	collection.invalid("call result of the wrong type", withBody(producesI64, nil, func(body *Body) {
		pushI32(body, 1, 2)
		body.OpIndex(OpCall, playgroundHelper)
	}))
	collection.valid("indirect call", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2, 0)
		body.OpIndexPair(OpCallIndirect, typeBinary, playgroundFunctionTable)
	}))
	collection.valid("indirect call through the second funcref table", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2, 0)
		body.OpIndexPair(OpCallIndirect, typeBinary, playgroundSecondTable)
	}))
	collection.invalid("indirect call with a type that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpIndexPair(OpCallIndirect, 77, playgroundFunctionTable)
	}))
	collection.invalid("indirect call with a table that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpIndexPair(OpCallIndirect, typeProcedure, 9)
	}))
	collection.invalid("indirect call through an externref table", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpIndexPair(OpCallIndirect, typeProcedure, playgroundExternalTable)
	}))
	collection.invalid("indirect call without a table position", withBody(procedure, nil, func(body *Body) {
		body.OpIndexPair(OpCallIndirect, typeProcedure, playgroundFunctionTable)
	}))
	collection.invalid("indirect call with an i64 table position", withBody(procedure, nil, func(body *Body) {
		pushI64(body, 0)
		body.OpIndexPair(OpCallIndirect, typeProcedure, playgroundFunctionTable)
	}))
	collection.invalid("indirect call with a missing argument", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 0)
		body.OpIndexPair(OpCallIndirect, typeBinary, playgroundFunctionTable)
	}))
	collection.invalid("indirect call in a module without tables", bareBody(procedure, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpIndexPair(OpCallIndirect, 0, 0)
	}))
}
