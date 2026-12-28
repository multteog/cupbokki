package wasm

func parametricCases(collection *oracleCases) {
	collection.valid("drop", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
		body.Op(OpDrop)
	}))
	collection.valid("drop a reference", withBody(procedure, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, ExternalReference)
		body.Op(OpDrop)
	}))
	collection.invalid("drop from an empty stack", withBody(procedure, nil, func(body *Body) {
		body.Op(OpDrop)
	}))
	collection.invalid("drop cannot reach below its block", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpBlock(OpBlock, emptyBlock)
		body.Op(OpDrop)
		body.Op(OpEnd)
	}))
	collection.valid("select of i32", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2, 0)
		body.Op(OpSelect)
	}))
	collection.valid("select of v128", withBody(producesV128, nil, func(body *Body) {
		body.OpBytes16(OpV128Const, [16]byte{})
		body.OpBytes16(OpV128Const, [16]byte{1})
		pushI32(body, 0)
		body.Op(OpSelect)
	}))
	collection.invalid("select of different types", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1)
		pushI64(body, 2)
		pushI32(body, 0)
		body.Op(OpSelect)
	}))
	collection.invalid("select of references without a type", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 0)
		body.Op(OpSelect)
	}))
	collection.invalid("select with an i64 condition", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2)
		pushI64(body, 0)
		body.Op(OpSelect)
	}))
	collection.invalid("select with two operands only", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2)
		body.Op(OpSelect)
	}))
	collection.invalid("select result of the wrong type", withBody(producesI64, nil, func(body *Body) {
		pushI32(body, 1, 2, 0)
		body.Op(OpSelect)
	}))
	collection.valid("typed select of references", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpReferenceType(OpRefNull, FunctionReference)
		pushI32(body, 0)
		body.OpTypes(OpSelectTyped, []ValueType{FunctionReference})
	}))
	collection.valid("typed select of i64", withBody(producesI64, nil, func(body *Body) {
		pushI64(body, 1)
		pushI64(body, 2)
		pushI32(body, 0)
		body.OpTypes(OpSelectTyped, []ValueType{I64})
	}))
	collection.invalid("typed select with operands of another type", withBody(producesI64, nil, func(body *Body) {
		pushI32(body, 1, 2, 0)
		body.OpTypes(OpSelectTyped, []ValueType{I64})
	}))
	collection.invalid("typed select mixing reference types", withBody(producesFunctionReference, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpReferenceType(OpRefNull, ExternalReference)
		pushI32(body, 0)
		body.OpTypes(OpSelectTyped, []ValueType{FunctionReference})
	}))
	collection.invalid("typed select with two types", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2, 0)
		body.OpTypes(OpSelectTyped, []ValueType{I32, I32})
	}))
	collection.invalid("typed select without a type", withBody(producesI32, nil, func(body *Body) {
		pushI32(body, 1, 2, 0)
		body.OpTypes(OpSelectTyped, nil)
	}))
	collection.valid("typed select after unreachable", withBody(producesOuter, nil, func(body *Body) {
		body.Op(OpUnreachable)
		body.OpTypes(OpSelectTyped, []ValueType{ExternalReference})
	}))
}

func variableCases(collection *oracleCases) {
	localTypes := []ValueType{I64, F32, V128, FunctionReference}
	collection.valid("read a parameter", withBody(unaryI32, localTypes, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
	}))
	collection.valid("read the last local", withBody(producesFunctionReference, localTypes, func(body *Body) {
		body.OpIndex(OpLocalGet, 3)
	}))
	collection.valid("read the last local after a parameter", withBody(FunctionType{Parameters: []ValueType{I32}, Results: []ValueType{FunctionReference}}, localTypes, func(body *Body) {
		body.OpIndex(OpLocalGet, 4)
	}))
	collection.invalid("read a local that does not exist", withBody(unaryI32, localTypes, func(body *Body) {
		body.OpIndex(OpLocalGet, 5)
	}))
	collection.invalid("read a local of the wrong type", withBody(unaryI32, localTypes, func(body *Body) {
		body.OpIndex(OpLocalGet, 1)
	}))
	collection.valid("write a local", withBody(procedure, localTypes, func(body *Body) {
		pushI64(body, 1)
		body.OpIndex(OpLocalSet, 0)
	}))
	collection.invalid("write a local with the wrong type", withBody(procedure, localTypes, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpLocalSet, 0)
	}))
	collection.invalid("write a local without a value", withBody(procedure, localTypes, func(body *Body) {
		body.OpIndex(OpLocalSet, 0)
	}))
	collection.invalid("write a local that does not exist", withBody(procedure, localTypes, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpLocalSet, 4)
	}))
	collection.valid("tee a local", withBody(producesI64, localTypes, func(body *Body) {
		pushI64(body, 1)
		body.OpIndex(OpLocalTee, 0)
	}))
	collection.invalid("tee a local with the wrong type", withBody(producesI64, localTypes, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpLocalTee, 0)
	}))
	collection.invalid("tee a local that does not exist", withBody(producesI64, localTypes, func(body *Body) {
		pushI64(body, 1)
		body.OpIndex(OpLocalTee, 400)
	}))
	collection.valid("read globals", withBody(producesI64, nil, func(body *Body) {
		body.OpIndex(OpGlobalGet, playgroundBase)
		body.Op(OpDrop)
		body.OpIndex(OpGlobalGet, playgroundHandle)
		body.Op(OpDrop)
		body.OpIndex(OpGlobalGet, playgroundWide)
	}))
	collection.invalid("read a global that does not exist", withBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpGlobalGet, 6)
		body.Op(OpDrop)
	}))
	collection.invalid("read a global as the wrong type", withBody(producesI32, nil, func(body *Body) {
		body.OpIndex(OpGlobalGet, playgroundWide)
	}))
	collection.valid("write mutable globals", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpGlobalSet, playgroundCounter)
		pushI32(body, 1)
		body.OpIndex(OpGlobalSet, playgroundLimit)
		body.OpReferenceType(OpRefNull, FunctionReference)
		body.OpIndex(OpGlobalSet, playgroundCallback)
	}))
	collection.invalid("write an immutable global", withBody(procedure, nil, func(body *Body) {
		pushI64(body, 1)
		body.OpIndex(OpGlobalSet, playgroundWide)
	}))
	collection.invalid("write an imported immutable global", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpGlobalSet, playgroundBase)
	}))
	collection.invalid("write a global with the wrong type", withBody(procedure, nil, func(body *Body) {
		pushI64(body, 1)
		body.OpIndex(OpGlobalSet, playgroundCounter)
	}))
	collection.invalid("write a global without a value", withBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpGlobalSet, playgroundCounter)
	}))
	collection.invalid("write a global that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 1)
		body.OpIndex(OpGlobalSet, 6)
	}))
	collection.invalid("write a funcref global with an externref", withBody(procedure, nil, func(body *Body) {
		body.OpReferenceType(OpRefNull, ExternalReference)
		body.OpIndex(OpGlobalSet, playgroundCallback)
	}))
}

func memoryCases(collection *oracleCases) {
	collection.valid("load", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpMemory(OpI32Load, 2, 8)
	}))
	collection.valid("load with a smaller alignment and a large offset", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpMemory(OpI32Load, 0, 0xFFFFFFFF)
	}))
	collection.invalid("load with too large an alignment", withBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpMemory(OpI32Load, 3, 0)
	}))
	collection.invalid("byte load with an alignment of two", withBody(producesI64, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpMemory(OpI64Load8U, 1, 0)
	}))
	collection.invalid("store with too large an alignment", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0)
		body.OpMemory(OpI32Store16, 2, 0)
	}))
	collection.invalid("vector load with too large an alignment", withBody(producesV128, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpMemory(OpV128Load, 5, 0)
	}))
	collection.invalid("vector lane load with too large an alignment", withBody(producesV128, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpBytes16(OpV128Const, [16]byte{})
		body.OpMemoryLane(OpV128Load32Lane, 3, 0, 0)
	}))
	collection.invalid("load without a memory", bareBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpMemory(OpI32Load, 2, 0)
	}))
	collection.invalid("store without a memory", bareBody(consumesI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpLocalGet, 0)
		body.OpMemory(OpI32Store8, 0, 0)
	}))
	collection.invalid("vector load without a memory", bareBody(producesV128, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpMemory(OpV128Load64Splat, 0, 0)
	}))
	collection.invalid("memory.size without a memory", bareBody(producesI32, nil, func(body *Body) {
		body.OpIndex(OpMemorySize, 0)
	}))
	collection.invalid("memory.grow without a memory", bareBody(unaryI32, nil, func(body *Body) {
		body.OpIndex(OpLocalGet, 0)
		body.OpIndex(OpMemoryGrow, 0)
	}))
	collection.invalid("memory.fill without a memory", bareBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 0)
		body.OpIndex(OpMemoryFill, 0)
	}))
	collection.invalid("memory.copy without a memory", bareBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 0)
		body.OpIndexPair(OpMemoryCopy, 0, 0)
	}))
	collection.invalid("memory.size of a second memory", withBody(producesI32, nil, func(body *Body) {
		body.OpIndex(OpMemorySize, 1)
	}))
	collection.invalid("memory.copy from a second memory", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 0)
		body.OpIndexPair(OpMemoryCopy, 0, 1)
	}))
	collection.invalid("memory.copy into a second memory", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 0)
		body.OpIndexPair(OpMemoryCopy, 1, 0)
	}))
	collection.valid("memory.init and data.drop", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 3)
		body.OpIndexPair(OpMemoryInit, 0, 0)
		body.OpIndex(OpDataDrop, 0)
	}))
	collection.invalid("memory.init of a data segment that does not exist", withBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 3)
		body.OpIndexPair(OpMemoryInit, 1, 0)
	}))
	collection.invalid("data.drop of a data segment that does not exist", withBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpDataDrop, 1)
	}))
	collection.invalid("data.drop in a module without data", bareBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpDataDrop, 0)
	}))
	passiveDataOnly := bareBody(procedure, nil, func(body *Body) {
		body.OpIndex(OpDataDrop, 0)
	})
	passiveDataOnly.Data = []DataSegment{{Mode: SegmentPassive, Bytes: []byte{9}}}
	collection.valid("data.drop needs no memory", passiveDataOnly)
	initWithoutMemory := bareBody(procedure, nil, func(body *Body) {
		pushI32(body, 0, 0, 1)
		body.OpIndexPair(OpMemoryInit, 0, 0)
	})
	initWithoutMemory.Data = []DataSegment{{Mode: SegmentPassive, Bytes: []byte{9}}}
	collection.invalid("memory.init without a memory", initWithoutMemory)
	importedMemory := bareBody(producesI32, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpMemory(OpI32Load16S, 1, 0)
	})
	importedMemory.Imports = []Import{{Module: "env", Name: "memory", Kind: ExternalMemory, Memory: Limits{Minimum: 1}}}
	collection.valid("load from an imported memory", importedMemory)
}

func vectorCases(collection *oracleCases) {
	lane := func(opcode Opcode, laneNumber byte, operand ValueType) *Module {
		return withBody(procedure, nil, func(body *Body) {
			body.OpBytes16(OpV128Const, [16]byte{})
			switch operand {
			case I32:
				pushI32(body, 0)
			case I64:
				pushI64(body, 0)
			case F32:
				body.OpF32(OpF32Const, 0)
			case F64:
				body.OpF64(OpF64Const, 0)
			}
			body.OpLane(opcode, laneNumber)
			body.Op(OpDrop)
		})
	}
	const noOperand ValueType = 0
	collection.valid("i8x16 lane 15", lane(OpI8x16ExtractLaneS, 15, noOperand))
	collection.invalid("i8x16 lane 16", lane(OpI8x16ExtractLaneU, 16, noOperand))
	collection.valid("i8x16 replace lane 15", lane(OpI8x16ReplaceLane, 15, I32))
	collection.invalid("i8x16 replace lane 16", lane(OpI8x16ReplaceLane, 16, I32))
	collection.valid("i16x8 lane 7", lane(OpI16x8ExtractLaneU, 7, noOperand))
	collection.invalid("i16x8 lane 8", lane(OpI16x8ExtractLaneS, 8, noOperand))
	collection.invalid("i16x8 replace lane 8", lane(OpI16x8ReplaceLane, 8, I32))
	collection.valid("i32x4 lane 3", lane(OpI32x4ExtractLane, 3, noOperand))
	collection.invalid("i32x4 lane 4", lane(OpI32x4ExtractLane, 4, noOperand))
	collection.invalid("i32x4 replace lane 255", lane(OpI32x4ReplaceLane, 255, I32))
	collection.valid("i64x2 lane 1", lane(OpI64x2ExtractLane, 1, noOperand))
	collection.invalid("i64x2 lane 2", lane(OpI64x2ExtractLane, 2, noOperand))
	collection.invalid("i64x2 replace lane 2", lane(OpI64x2ReplaceLane, 2, I64))
	collection.valid("f32x4 replace lane 3", lane(OpF32x4ReplaceLane, 3, F32))
	collection.invalid("f32x4 lane 4", lane(OpF32x4ExtractLane, 4, noOperand))
	collection.invalid("f32x4 replace lane 4", lane(OpF32x4ReplaceLane, 4, F32))
	collection.valid("f64x2 replace lane 1", lane(OpF64x2ReplaceLane, 1, F64))
	collection.invalid("f64x2 lane 2", lane(OpF64x2ExtractLane, 2, noOperand))
	collection.invalid("f64x2 replace lane 2", lane(OpF64x2ReplaceLane, 2, F64))

	shuffle := func(lanes [16]byte) *Module {
		return withBody(producesV128, nil, func(body *Body) {
			body.OpBytes16(OpV128Const, [16]byte{})
			body.OpBytes16(OpV128Const, [16]byte{})
			body.OpBytes16(OpI8x16Shuffle, lanes)
		})
	}
	collection.valid("shuffle lane 31", shuffle([16]byte{31, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 31}))
	collection.invalid("shuffle lane 32 first", shuffle([16]byte{32}))
	collection.invalid("shuffle lane 32 last", shuffle([16]byte{15: 32}))
	collection.invalid("shuffle lane 255 in the middle", shuffle([16]byte{7: 255}))

	memoryLane := func(opcode Opcode, alignment uint32, laneNumber byte, isStore bool) *Module {
		return withBody(procedure, nil, func(body *Body) {
			pushI32(body, 0)
			body.OpBytes16(OpV128Const, [16]byte{})
			body.OpMemoryLane(opcode, alignment, 0, laneNumber)
			if !isStore {
				body.Op(OpDrop)
			}
		})
	}
	collection.valid("load8_lane lane 15", memoryLane(OpV128Load8Lane, 0, 15, false))
	collection.invalid("load8_lane lane 16", memoryLane(OpV128Load8Lane, 0, 16, false))
	collection.invalid("load8_lane alignment 1", memoryLane(OpV128Load8Lane, 1, 0, false))
	collection.valid("load16_lane lane 7", memoryLane(OpV128Load16Lane, 1, 7, false))
	collection.invalid("load16_lane lane 8", memoryLane(OpV128Load16Lane, 1, 8, false))
	collection.invalid("load32_lane lane 4", memoryLane(OpV128Load32Lane, 2, 4, false))
	collection.valid("load64_lane lane 1", memoryLane(OpV128Load64Lane, 3, 1, false))
	collection.invalid("load64_lane lane 2", memoryLane(OpV128Load64Lane, 3, 2, false))
	collection.invalid("load64_lane alignment 4", memoryLane(OpV128Load64Lane, 4, 0, false))
	collection.valid("store8_lane lane 15", memoryLane(OpV128Store8Lane, 0, 15, true))
	collection.invalid("store8_lane lane 16", memoryLane(OpV128Store8Lane, 0, 16, true))
	collection.invalid("store16_lane lane 8", memoryLane(OpV128Store16Lane, 0, 8, true))
	collection.valid("store32_lane lane 3", memoryLane(OpV128Store32Lane, 2, 3, true))
	collection.invalid("store32_lane lane 4", memoryLane(OpV128Store32Lane, 2, 4, true))
	collection.invalid("store64_lane lane 2", memoryLane(OpV128Store64Lane, 0, 2, true))
	collection.invalid("store64_lane alignment 4", memoryLane(OpV128Store64Lane, 4, 1, true))
	collection.invalid("lane load without a memory", bareBody(producesV128, nil, func(body *Body) {
		pushI32(body, 0)
		body.OpBytes16(OpV128Const, [16]byte{})
		body.OpMemoryLane(OpV128Load8Lane, 0, 0, 0)
	}))
}
