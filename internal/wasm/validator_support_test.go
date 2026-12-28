package wasm

import (
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/verify"
)

const validatedFileName = "checked.wasm"

// oracleCase is one module together with the verdict the specification gives it.
type oracleCase struct {
	name          string
	module        *Module
	expectedValid bool
}

type oracleCases struct {
	cases []oracleCase
}

func (collection *oracleCases) valid(name string, module *Module) {
	collection.cases = append(collection.cases, oracleCase{name: name, module: module, expectedValid: true})
}

func (collection *oracleCases) invalid(name string, module *Module) {
	collection.cases = append(collection.cases, oracleCase{name: name, module: module})
}

// engineVerdicts asks Node.js, in one run, whether each encoded module validates.
func engineVerdicts(test *testing.T, encodedModules [][]byte) []bool {
	test.Helper()
	var packed []byte
	for _, encoded := range encodedModules {
		length := uint32(len(encoded))
		packed = append(packed, byte(length), byte(length>>8), byte(length>>16), byte(length>>24))
		packed = append(packed, encoded...)
	}
	script := `
import { readFileSync } from 'node:fs';
const packed = readFileSync('modules.bin');
let offset = 0;
let verdicts = '';
while (offset < packed.length) {
  const length = packed.readUInt32LE(offset);
  offset += 4;
  verdicts += WebAssembly.validate(packed.subarray(offset, offset + length)) ? '1' : '0';
  offset += length;
}
console.log(verdicts);
`
	output := verify.Node(test, script, map[string][]byte{"modules.bin": packed})
	if len(output) != len(encodedModules) {
		test.Fatalf("the engine answered for %d modules, expected %d", len(output), len(encodedModules))
	}
	verdicts := make([]bool, len(output))
	for position := range output {
		verdicts[position] = output[position] == '1'
	}
	return verdicts
}

func firstMessage(findings []diagnostic.Diagnostic) string {
	if len(findings) == 0 {
		return "no finding"
	}
	return findings[0].Code + " " + findings[0].Message
}

// compareWithEngine checks that Validate, the engine and the expected verdict all agree.
// It returns the number of modules compared.
func compareWithEngine(test *testing.T, collection *oracleCases) int {
	test.Helper()
	encodedModules := make([][]byte, len(collection.cases))
	for position := range collection.cases {
		encodedModules[position] = Encode(collection.cases[position].module, EncodeOptions{}, nil)
	}
	verdicts := engineVerdicts(test, encodedModules)
	disagreements := 0
	for position := range collection.cases {
		current := &collection.cases[position]
		findings := Validate(current.module, validatedFileName, nil)
		validatorAccepts := len(findings) == 0
		engineAccepts := verdicts[position]
		if validatorAccepts != engineAccepts || validatorAccepts != current.expectedValid {
			disagreements++
			test.Errorf("%s: expected valid=%v, engine valid=%v, validator valid=%v (%s)\n  module bytes: % X",
				current.name, current.expectedValid, engineAccepts, validatorAccepts, firstMessage(findings), encodedModules[position])
		}
	}
	test.Logf("%d modules compared with the engine, %d disagreements", len(collection.cases), disagreements)
	return len(collection.cases)
}

const (
	playgroundLog    = 0
	playgroundHelper = 1
	playgroundHidden = 2

	playgroundBase     = 0
	playgroundLimit    = 1
	playgroundCounter  = 2
	playgroundWide     = 3
	playgroundCallback = 4
	playgroundHandle   = 5

	playgroundFunctionTable = 0
	playgroundExternalTable = 1
	playgroundSecondTable   = 2

	playgroundFunctionElement = 0
	playgroundExternalElement = 1

	typeProcedure   = 0
	typeUnary       = 1
	typeBinary      = 2
	typePair        = 3
	typeConsumer    = 4
	typeUnaryToPair = 5
	typeWideUnary   = 6
)

func referenceNull(referenceType ValueType) []byte {
	var body Body
	body.OpReferenceType(OpRefNull, referenceType)
	return body.Bytes()
}

func referenceFunction(functionIndex uint32) []byte {
	var body Body
	body.OpIndex(OpRefFunc, functionIndex)
	return body.Bytes()
}

func constantI64(value int64) []byte {
	var body Body
	body.OpI64(OpI64Const, value)
	return body.Bytes()
}

func globalRead(globalIndex uint32) []byte {
	var body Body
	body.OpIndex(OpGlobalGet, globalIndex)
	return body.Bytes()
}

// playgroundModule has one of everything, so that a test body can use any instruction.
func playgroundModule() *Module {
	var helper Body
	helper.OpIndex(OpLocalGet, 0)
	helper.OpIndex(OpLocalGet, 1)
	helper.Op(OpI32Add)
	return &Module{
		Types: []FunctionType{
			{},
			{Parameters: []ValueType{I32}, Results: []ValueType{I32}},
			{Parameters: []ValueType{I32, I32}, Results: []ValueType{I32}},
			{Results: []ValueType{I32, I32}},
			{Parameters: []ValueType{I32}},
			{Parameters: []ValueType{I32}, Results: []ValueType{I32, I64}},
			{Parameters: []ValueType{I64}, Results: []ValueType{I64}},
		},
		Imports: []Import{
			{Module: "env", Name: "log", Kind: ExternalFunction, TypeIndex: typeConsumer},
			{Module: "env", Name: "base", Kind: ExternalGlobal, Global: GlobalType{Type: I32}},
			{Module: "env", Name: "limit", Kind: ExternalGlobal, Global: GlobalType{Type: I32, Mutable: true}},
		},
		Functions: []Function{
			{TypeIndex: typeBinary, Code: helper.Bytes(), Identifier: "helper"},
			{TypeIndex: typeProcedure, Identifier: "hidden"},
		},
		Tables: []Table{
			{Type: TableType{Element: FunctionReference, Limits: Limits{Minimum: 4}}},
			{Type: TableType{Element: ExternalReference, Limits: Limits{Minimum: 2}}},
			{Type: TableType{Element: FunctionReference, Limits: Limits{Minimum: 2, Maximum: 9, HasMaximum: true}}},
		},
		Memories: []Memory{{Limits: Limits{Minimum: 1}}},
		Globals: []Global{
			{Type: GlobalType{Type: I32, Mutable: true}, Initializer: constantI32(0)},
			{Type: GlobalType{Type: I64}, Initializer: constantI64(5)},
			{Type: GlobalType{Type: FunctionReference, Mutable: true}, Initializer: referenceNull(FunctionReference)},
			{Type: GlobalType{Type: ExternalReference, Mutable: true}, Initializer: referenceNull(ExternalReference)},
		},
		Exports: []Export{{Name: "helper", Kind: ExternalFunction, Index: playgroundHelper}},
		Elements: []Element{
			{Mode: SegmentPassive, Type: FunctionReference, FunctionIndices: []uint32{playgroundHelper}},
			{Mode: SegmentPassive, Type: ExternalReference, UsesExpressions: true, Expressions: [][]byte{referenceNull(ExternalReference)}},
		},
		Data: []DataSegment{{Mode: SegmentPassive, Bytes: []byte{1, 2, 3}}},
	}
}

// withBody returns the playground module with one more function, "subject", that has the given body.
func withBody(functionType FunctionType, locals []ValueType, build func(body *Body)) *Module {
	module := playgroundModule()
	addFunction(module, "subject", functionType, locals, build)
	return module
}

// bareBody returns a module that holds nothing but one function.
func bareBody(functionType FunctionType, locals []ValueType, build func(body *Body)) *Module {
	module := &Module{}
	addFunction(module, "subject", functionType, locals, build)
	return module
}

func rawBody(functionType FunctionType, code ...byte) *Module {
	return withBody(functionType, nil, func(body *Body) {
		body.Raw(code)
	})
}
