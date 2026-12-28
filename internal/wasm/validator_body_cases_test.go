package wasm

var (
	procedure                 = FunctionType{}
	producesI32               = FunctionType{Results: []ValueType{I32}}
	producesI64               = FunctionType{Results: []ValueType{I64}}
	producesPair              = FunctionType{Results: []ValueType{I32, I64}}
	consumesI32               = FunctionType{Parameters: []ValueType{I32}}
	unaryI32                  = FunctionType{Parameters: []ValueType{I32}, Results: []ValueType{I32}}
	producesV128              = FunctionType{Results: []ValueType{V128}}
	producesFunctionReference = FunctionType{Results: []ValueType{FunctionReference}}
	producesOuter             = FunctionType{Results: []ValueType{ExternalReference}}
	emptyBlock                = BlockType{Kind: BlockEmpty}
	blockOfI32                = BlockType{Kind: BlockValue, Value: I32}
	blockOfI64                = BlockType{Kind: BlockValue, Value: I64}
)

func blockOfType(typeIndex uint32) BlockType {
	return BlockType{Kind: BlockTypeIndex, Index: typeIndex}
}

func pushI32(body *Body, values ...int32) {
	for _, value := range values {
		body.OpI32(OpI32Const, value)
	}
}

func pushI64(body *Body, value int64) {
	body.OpI64(OpI64Const, value)
}

func bodyCases(collection *oracleCases) {
	controlCases(collection)
	branchCases(collection)
	unreachableCases(collection)
	callCases(collection)
	parametricCases(collection)
	variableCases(collection)
	memoryCases(collection)
	vectorCases(collection)
	tableCases(collection)
	referenceCases(collection)
	malformedCases(collection)
}
