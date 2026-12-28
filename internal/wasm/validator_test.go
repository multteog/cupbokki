package wasm

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/diagnostic"
	"github.com/multteog/cupbokki/internal/parallel"
)

func differentType(valueType ValueType) ValueType {
	if valueType == I32 {
		return I64
	}
	return I32
}

// signatureRowCases builds, for every instruction with a fixed signature, the module that uses it
// exactly as the table says, and modules that get one operand type, the operand count or the
// result wrong.
func signatureRowCases(collection *oracleCases) {
	table := Instructions()
	for position := range table {
		instruction := &table[position]
		if !instruction.HasSignature {
			continue
		}
		build := func(parameters []ValueType, results []ValueType, operandCount int) *Module {
			var body Body
			for parameter := 0; parameter < operandCount; parameter++ {
				body.OpIndex(OpLocalGet, uint32(parameter))
			}
			writeWithDefaultImmediates(&body, instruction)
			return &Module{
				Types:     []FunctionType{{Parameters: parameters, Results: results}},
				Functions: []Function{{Code: body.Bytes()}},
				Memories:  []Memory{{Limits: Limits{Minimum: 1}}},
				Data:      []DataSegment{{Mode: SegmentPassive, Bytes: []byte{1}}},
			}
		}
		parameters := instruction.Parameters
		results := instruction.Results
		collection.valid(instruction.Name, build(parameters, results, len(parameters)))
		for changed := range parameters {
			wrongParameters := append([]ValueType(nil), parameters...)
			wrongParameters[changed] = differentType(parameters[changed])
			collection.invalid(instruction.Name+" with operand "+strconv.Itoa(changed)+" of the wrong type", build(wrongParameters, results, len(parameters)))
		}
		if len(parameters) > 0 {
			collection.invalid(instruction.Name+" with one operand missing", build(parameters, results, len(parameters)-1))
		}
		wrongResults := append([]ValueType(nil), results...)
		if len(wrongResults) == 0 {
			wrongResults = []ValueType{I32}
		} else {
			wrongResults[0] = differentType(results[0])
		}
		collection.invalid(instruction.Name+" with the wrong result", build(parameters, wrongResults, len(parameters)))
	}
}

func scalarOperatorsModule() *Module {
	module := &Module{}
	table := Instructions()
	for position := range table {
		instruction := &table[position]
		isPlainOperator := instruction.HasSignature && instruction.Immediate == ImmediateNone && instruction.Opcode.Prefix() == 0
		if !isPlainOperator || !hasOnlyScalarNumbers(instruction) || len(instruction.Results) != 1 {
			continue
		}
		functionType := FunctionType{Parameters: instruction.Parameters, Results: instruction.Results}
		addFunction(module, instruction.Name, functionType, nil, func(body *Body) {
			for parameter := range instruction.Parameters {
				body.OpIndex(OpLocalGet, uint32(parameter))
			}
			body.Op(instruction.Opcode)
		})
	}
	return module
}

func renameExportsByPosition(module *Module) {
	for position := range module.Exports {
		module.Exports[position].Name = "function_" + strconv.Itoa(position)
	}
}

// engineTestModuleCases repeats the modules that engine_test.go builds.
func engineTestModuleCases(collection *oracleCases) {
	collection.valid("kitchen sink", kitchenSinkModule())
	collection.valid("scalar operators", scalarOperatorsModule())
	large := largeModule(300)
	renameExportsByPosition(large)
	collection.valid("large module", large)
	collection.invalid("large module with repeated export names", largeModule(300))
	collection.valid("named module", namedModule())
	var wrong Body
	wrong.OpIndex(OpLocalGet, 0)
	wrong.Op(OpI64Eqz)
	collection.invalid("i64.eqz returned as i64", &Module{
		Types:     []FunctionType{{Parameters: []ValueType{I64}, Results: []ValueType{I64}}},
		Functions: []Function{{Code: wrong.Bytes()}},
	})
}

func TestValidatorAgreesWithEngine(test *testing.T) {
	var collection oracleCases
	bodyCases(&collection)
	moduleCases(&collection)
	engineTestModuleCases(&collection)
	compared := compareWithEngine(test, &collection)
	if compared < 380 {
		test.Fatalf("only %d modules were compared", compared)
	}
}

func TestValidatorAgreesWithEngineOnEveryFixedSignature(test *testing.T) {
	var collection oracleCases
	signatureRowCases(&collection)
	compared := compareWithEngine(test, &collection)
	if compared < 1500 {
		test.Fatalf("only %d modules were compared", compared)
	}
}

func TestValidatorIsStricterThanEngineWhereVersionTwoIs(test *testing.T) {
	cases := stricterThanEngineCases()
	encodedModules := make([][]byte, len(cases))
	for position := range cases {
		findings := Validate(cases[position].module, validatedFileName, nil)
		if len(findings) == 0 {
			test.Errorf("%s: the validator accepts the module", cases[position].name)
		}
		encodedModules[position] = Encode(cases[position].module, EncodeOptions{}, nil)
	}
	verdicts := engineVerdicts(test, encodedModules)
	for position := range cases {
		test.Logf("%s: engine valid=%v, validator valid=false", cases[position].name, verdicts[position])
	}
}

func instructionOffsets(code []byte) []int {
	var offsets []int
	for offset := 0; offset < len(code); {
		_, next, wellFormed := Decode(code, offset)
		if !wellFormed {
			break
		}
		offsets = append(offsets, offset)
		offset = next
	}
	return offsets
}

func oneByteOpcodes() []byte {
	var opcodes []byte
	for _, instruction := range Instructions() {
		if instruction.Opcode.Prefix() == 0 {
			opcodes = append(opcodes, byte(instruction.Opcode))
		}
	}
	return opcodes
}

// mutateCode returns a changed copy of code. Every choice comes from generator.
func mutateCode(code []byte, generator *rand.Rand, opcodes []byte) []byte {
	mutated := append([]byte(nil), code...)
	offsets := instructionOffsets(code)
	position := generator.IntN(len(code))
	boundary := offsets[generator.IntN(len(offsets))]
	boundaryEnd := len(code)
	if _, next, wellFormed := Decode(code, boundary); wellFormed {
		boundaryEnd = next
	}
	switch generator.IntN(8) {
	case 0:
		mutated[position] ^= 1 << generator.IntN(8)
	case 1:
		mutated[position] = byte(generator.IntN(256))
	case 2:
		inserted := byte(generator.IntN(256))
		mutated = append(mutated[:position], append([]byte{inserted}, code[position:]...)...)
	case 3:
		mutated = append(mutated[:position], code[position+1:]...)
	case 4:
		mutated[boundary] = opcodes[generator.IntN(len(opcodes))]
	case 5:
		mutated = append(mutated[:boundary], code[boundaryEnd:]...)
	case 6:
		mutated = append(mutated[:boundaryEnd], code[boundary:]...)
	case 7:
		inserted := opcodes[generator.IntN(len(opcodes))]
		mutated = append(mutated[:boundary], append([]byte{inserted}, code[boundary:]...)...)
	}
	return mutated
}

type mutant struct {
	seedName         string
	module           *Module
	functionPosition int
}

func buildMutants(count int) []mutant {
	var seeds oracleCases
	bodyCases(&seeds)
	seeds.valid("kitchen sink", kitchenSinkModule())
	var validSeeds []oracleCase
	for _, seed := range seeds.cases {
		if seed.expectedValid {
			validSeeds = append(validSeeds, seed)
		}
	}
	generator := rand.New(rand.NewPCG(20261227, 77))
	opcodes := oneByteOpcodes()
	mutants := make([]mutant, 0, count)
	for len(mutants) < count {
		seed := validSeeds[generator.IntN(len(validSeeds))]
		functionPosition := generator.IntN(len(seed.module.Functions))
		original := seed.module.Functions[functionPosition]
		if len(original.Code) == 0 {
			continue
		}
		changed := *seed.module
		changed.Functions = append([]Function(nil), seed.module.Functions...)
		changed.Functions[functionPosition].Code = mutateCode(original.Code, generator, opcodes)
		mutants = append(mutants, mutant{seedName: seed.name, module: &changed, functionPosition: functionPosition})
	}
	return mutants
}

// findingOffset reads the byte offset out of a function-level message.
func findingOffset(message string) int {
	const marker = " at offset "
	start := strings.Index(message, marker)
	if start < 0 {
		return -1
	}
	rest := message[start+len(marker):]
	end := strings.IndexByte(rest, ':')
	if end < 0 {
		return -1
	}
	offset, failure := strconv.Atoi(rest[:end])
	if failure != nil {
		return -1
	}
	return offset
}

func isLaterProposalType(code byte) bool {
	switch code {
	case 0x63, 0x64, 0x69, 0x6A, 0x6B, 0x6C, 0x6D, 0x6E, 0x71, 0x72, 0x73, 0x74:
		return true
	}
	return false
}

// usesLaterProposal reports whether the instruction the validator rejected is one that engines
// accept because they implement proposals newer than WebAssembly 2.0: tail calls, exception
// handling, typed function references, garbage collection, threads and multiple memories.
func usesLaterProposal(code []byte, offset int, findingCode string) bool {
	if offset < 0 || offset >= len(code) {
		return false
	}
	first := code[offset]
	if findingCode == CodeInvalidAlignment {
		decoded, _, wellFormed := Decode(code, offset)
		const memoryIndexFlag = 0x40
		return wellFormed && decoded.Alignment >= memoryIndexFlag
	}
	if findingCode != CodeMalformedInstruction {
		return false
	}
	switch first {
	case 0x06, 0x07, 0x08, 0x09, 0x0A, 0x12, 0x13, 0x14, 0x15, 0x18, 0x19, 0x1F, 0xD3, 0xD4, 0xD5, 0xD6, 0xFB, 0xFE:
		return true
	case byte(OpRefNull):
		return true
	case byte(OpBlock), byte(OpLoop), byte(OpIf):
		return offset+1 < len(code) && isLaterProposalType(code[offset+1])
	case byte(OpSelectTyped):
		return offset+2 < len(code) && isLaterProposalType(code[offset+2])
	}
	return false
}

// Single-byte and single-instruction changes to valid bodies must get the same verdict from the
// validator and the engine, except where the change produced an instruction of a later proposal.
func TestMutatedBodiesAgreeWithEngine(test *testing.T) {
	const mutantCount = 20000
	mutants := buildMutants(mutantCount)
	encodedModules := make([][]byte, len(mutants))
	for position := range mutants {
		encodedModules[position] = Encode(mutants[position].module, EncodeOptions{}, nil)
	}
	verdicts := engineVerdicts(test, encodedModules)
	disagreements, laterProposals, rejected := 0, 0, 0
	for position := range mutants {
		current := &mutants[position]
		findings := Validate(current.module, validatedFileName, nil)
		validatorAccepts := len(findings) == 0
		engineAccepts := verdicts[position]
		if !engineAccepts {
			rejected++
		}
		if validatorAccepts == engineAccepts {
			continue
		}
		code := current.module.Functions[current.functionPosition].Code
		if engineAccepts && usesLaterProposal(code, findingOffset(findings[0].Message), findings[0].Code) {
			laterProposals++
			continue
		}
		disagreements++
		test.Errorf("mutant %d of %q: engine valid=%v, validator valid=%v (%s)\n  code: % X",
			position, current.seedName, engineAccepts, validatorAccepts, firstMessage(findings), code)
	}
	test.Logf("%d mutants compared with the engine: %d rejected by the engine, %d disagreements, %d skipped because the mutation produced an instruction of a later proposal",
		len(mutants), rejected, disagreements, laterProposals)
	if rejected < mutantCount/4 || rejected > mutantCount-mutantCount/20 {
		test.Errorf("the mutants are one-sided: %d of %d are invalid", rejected, mutantCount)
	}
	if laterProposals > mutantCount/20 {
		test.Errorf("%d mutants were skipped, which is too many to trust the comparison", laterProposals)
	}
}

func moduleWithSomeInvalidFunctions(functionCount int) (*Module, int) {
	module := largeModule(functionCount)
	renameExportsByPosition(module)
	invalidCount := 0
	for position := range module.Functions {
		function := &module.Functions[position]
		switch position % 7 {
		case 3:
			function.Code = append(append([]byte(nil), function.Code...), byte(OpI64Eqz))
			invalidCount++
		case 5:
			function.Code = append(append([]byte(nil), function.Code...), byte(OpEnd))
			invalidCount++
		}
	}
	return module, invalidCount
}

func TestValidateDoesNotDependOnWorkerCount(test *testing.T) {
	module, invalidCount := moduleWithSomeInvalidFunctions(700)
	module.Start = 5
	module.HasStart = true
	module.Exports = append(module.Exports, Export{Name: "missing", Kind: ExternalMemory})
	sequential := Validate(module, "large.wasm", parallel.NewPool(1))
	const moduleLevelCount = 2
	if len(sequential) != invalidCount+moduleLevelCount {
		test.Fatalf("%d findings, expected %d", len(sequential), invalidCount+moduleLevelCount)
	}
	if sequential[0].Code != CodeInvalidExport || sequential[1].Code != CodeInvalidStartFunction {
		test.Fatalf("module-level findings do not come first: %s, %s", sequential[0].Code, sequential[1].Code)
	}
	previousFunction := -1
	for _, finding := range sequential[moduleLevelCount:] {
		rest := strings.TrimPrefix(finding.Message, "function ")
		digits := rest[:strings.IndexAny(rest, " ")]
		functionIndex, failure := strconv.Atoi(digits)
		if failure != nil || functionIndex <= previousFunction {
			test.Fatalf("findings are not in function order: %q after function %d", finding.Message, previousFunction)
		}
		previousFunction = functionIndex
	}
	for _, workerCount := range []int{2, 8, 0} {
		for repeat := 0; repeat < 5; repeat++ {
			parallelFindings := Validate(module, "large.wasm", parallel.NewPool(workerCount))
			if len(parallelFindings) != len(sequential) {
				test.Fatalf("%d workers: %d findings, expected %d", workerCount, len(parallelFindings), len(sequential))
			}
			for position := range sequential {
				if parallelFindings[position] != sequential[position] {
					test.Fatalf("%d workers: finding %d is %+v, expected %+v", workerCount, position, parallelFindings[position], sequential[position])
				}
			}
		}
	}
	withoutPool := Validate(module, "large.wasm", nil)
	for position := range sequential {
		if withoutPool[position] != sequential[position] {
			test.Fatalf("nil pool: finding %d differs", position)
		}
	}
}

func TestValidateMessages(test *testing.T) {
	module := &Module{
		Types: []FunctionType{{}, {Parameters: []ValueType{I32}, Results: []ValueType{I32}}},
		Imports: []Import{
			{Module: "env", Name: "first", Kind: ExternalFunction},
			{Module: "env", Name: "second", Kind: ExternalFunction},
			{Module: "env", Name: "third", Kind: ExternalFunction},
		},
	}
	var add Body
	add.OpIndex(OpLocalGet, 0)
	add.OpF32(OpF32Const, 0)
	add.Op(OpI32Add)
	var leftover Body
	leftover.OpIndex(OpLocalGet, 0)
	leftover.OpIndex(OpLocalGet, 0)
	var early Body
	early.Op(OpUnreachable)
	early.OpI64(OpI64Const, 1)
	early.Op(OpI32Eqz)
	var twoProblems Body
	twoProblems.Op(OpI32Add)
	twoProblems.OpIndex(OpLocalGet, 9)
	module.Functions = []Function{
		{TypeIndex: 1, Code: add.Bytes(), Identifier: "add"},
		{TypeIndex: 1, Code: leftover.Bytes()},
		{TypeIndex: 1, Code: early.Bytes(), Identifier: "early"},
		{TypeIndex: 1, Code: []byte{0x20, 0x00, 0x12}},
		{TypeIndex: 1, Code: twoProblems.Bytes()},
		{TypeIndex: 1, Code: []byte{0x20, 0x00}},
	}
	module.Globals = []Global{{Type: GlobalType{Type: I64}, Initializer: constantI32(1), Identifier: "wide"}}
	expected := []diagnostic.Diagnostic{
		{Code: CodeInvalidGlobalInitializer, Message: "global 0 ($wide): the initializer produces i32 but i64 is expected"},
		{Code: CodeOperandTypeMismatch, Message: "function 3 ($add) at offset 7: i32.add expects [i32 i32] but the stack holds [i32 f32]"},
		{Code: CodeValuesLeftOnStack, Message: "function 4 at offset 4: the end of the function expects exactly [i32] but the stack holds [i32 i32]"},
		{Code: CodeOperandTypeMismatch, Message: "function 5 ($early) at offset 3: i32.eqz expects [i32] but the stack holds [... i64]"},
		{Code: CodeMalformedInstruction, Message: "function 6 at offset 2: malformed or unknown instruction starting with the byte 0x12"},
		{Code: CodeOperandTypeMismatch, Message: "function 7 at offset 0: i32.add expects [i32 i32] but the stack holds []"},
	}
	findings := Validate(module, "messages.wasm", parallel.NewPool(4))
	if len(findings) != len(expected) {
		test.Fatalf("%d findings, expected %d: %+v", len(findings), len(expected), findings)
	}
	for position, finding := range findings {
		wanted := expected[position]
		wanted.Severity, wanted.File, wanted.Line, wanted.Column = diagnostic.Error, "messages.wasm", 1, 1
		if finding != wanted {
			test.Errorf("finding %d:\n  actual   %+v\n  expected %+v", position, finding, wanted)
		}
		startsLowerCase := finding.Message[0] >= 'a' && finding.Message[0] <= 'z'
		if !startsLowerCase || strings.HasSuffix(finding.Message, ".") {
			test.Errorf("finding %d has a badly formed message: %q", position, finding.Message)
		}
	}
}

// Every rule must produce a message that starts in lower case and does not end with a period.
func TestEveryFindingIsWellFormed(test *testing.T) {
	var collection oracleCases
	bodyCases(&collection)
	moduleCases(&collection)
	collection.cases = append(collection.cases, stricterThanEngineCases()...)
	seenCodes := map[string]int{}
	for _, current := range collection.cases {
		findings := Validate(current.module, validatedFileName, nil)
		if (len(findings) == 0) != current.expectedValid {
			test.Errorf("%s: expected valid=%v but got %d findings", current.name, current.expectedValid, len(findings))
		}
		for _, finding := range findings {
			seenCodes[finding.Code]++
			message := finding.Message
			startsLowerCase := message != "" && message[0] >= 'a' && message[0] <= 'z'
			placedRight := finding.File == validatedFileName && finding.Line == 1 && finding.Column == 1 && finding.Severity == diagnostic.Error
			codeFits := len(finding.Code) == 5 && (strings.HasPrefix(finding.Code, "V01") || strings.HasPrefix(finding.Code, "V02"))
			isFunctionLevel := strings.HasPrefix(finding.Code, "V02")
			namesFunction := strings.HasPrefix(message, "function ") && strings.Contains(message, " at offset ")
			if !startsLowerCase || strings.HasSuffix(message, ".") || !placedRight || !codeFits || isFunctionLevel != namesFunction {
				test.Errorf("%s: badly formed finding %+v", current.name, finding)
			}
		}
	}
	everyCode := []string{
		CodeTypeIndexOutOfRange, CodeInvalidValueType, CodeInvalidImport, CodeInvalidTableType, CodeInvalidMemoryLimits,
		CodeMultipleMemories, CodeInvalidGlobalInitializer, CodeInvalidExport, CodeDuplicateExportName,
		CodeInvalidStartFunction, CodeInvalidElementSegment, CodeInvalidDataSegment,
		CodeMalformedInstruction, CodeOperandTypeMismatch, CodeUnbalancedControl, CodeValuesLeftOnStack, CodeInvalidLabel,
		CodeIndexOutOfRange, CodeImmutableGlobal, CodeMissingMemory, CodeInvalidAlignment, CodeInvalidLane,
		CodeUndeclaredFunctionReference, CodeInvalidSelect, CodeInvalidBlockType, CodeTableTypeMismatch, CodeInvalidLocalType,
	}
	for _, code := range everyCode {
		if seenCodes[code] == 0 {
			test.Errorf("no test module produces %s", code)
		}
	}
}

func TestCallOfFunctionWithMissingTypeIsReportedOnce(test *testing.T) {
	var caller Body
	caller.OpIndex(OpCall, 0)
	module := &Module{
		Types:     []FunctionType{{}},
		Functions: []Function{{TypeIndex: 4, Code: []byte{0x00}}, {TypeIndex: 0, Code: caller.Bytes()}},
	}
	findings := Validate(module, validatedFileName, nil)
	if len(findings) != 2 || findings[0].Code != CodeTypeIndexOutOfRange || findings[1].Code != CodeFunctionTypeUnknownToCallers {
		test.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestValidateDoesNotAllocatePerInstruction(test *testing.T) {
	module := kitchenSinkModule()
	large := largeModule(300)
	renameExportsByPosition(large)
	for _, current := range []*Module{module, large} {
		instructionCount := 0
		for position := range current.Functions {
			instructionCount += len(instructionOffsets(current.Functions[position].Code))
		}
		allocations := testing.AllocsPerRun(20, func() {
			if findings := Validate(current, validatedFileName, nil); len(findings) != 0 {
				test.Fatalf("unexpected finding: %s", firstMessage(findings))
			}
		})
		if allocations > 40 {
			test.Errorf("%v allocations for %d instructions in %d functions", allocations, instructionCount, len(current.Functions))
		}
	}
}

func BenchmarkValidate(benchmark *testing.B) {
	module := largeModule(2000)
	renameExportsByPosition(module)
	for _, workerCount := range []int{1, 8} {
		pool := parallel.NewPool(workerCount)
		benchmark.Run(strconv.Itoa(workerCount)+"_workers", func(benchmark *testing.B) {
			codeLength := 0
			for position := range module.Functions {
				codeLength += len(module.Functions[position].Code)
			}
			benchmark.SetBytes(int64(codeLength))
			benchmark.ReportAllocs()
			for benchmark.Loop() {
				if findings := Validate(module, validatedFileName, pool); len(findings) != 0 {
					benchmark.Fatal(firstMessage(findings))
				}
			}
		})
	}
}
