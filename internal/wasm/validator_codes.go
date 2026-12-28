package wasm

// Diagnostic codes of the module validator. V01xx concern the module as a whole,
// V02xx concern one function body.
const (
	CodeTypeIndexOutOfRange      = "V0101"
	CodeInvalidValueType         = "V0102"
	CodeInvalidImport            = "V0103"
	CodeInvalidTableType         = "V0104"
	CodeInvalidMemoryLimits      = "V0105"
	CodeMultipleMemories         = "V0106"
	CodeInvalidGlobalInitializer = "V0107"
	CodeInvalidExport            = "V0108"
	CodeDuplicateExportName      = "V0109"
	CodeInvalidStartFunction     = "V0110"
	CodeInvalidElementSegment    = "V0111"
	CodeInvalidDataSegment       = "V0112"
	CodeNameNotUnicode           = "V0113"
	CodeReferenceEdit            = "V0114"

	CodeMalformedInstruction         = "V0201"
	CodeOperandTypeMismatch          = "V0202"
	CodeUnbalancedControl            = "V0203"
	CodeValuesLeftOnStack            = "V0204"
	CodeInvalidLabel                 = "V0205"
	CodeIndexOutOfRange              = "V0206"
	CodeImmutableGlobal              = "V0207"
	CodeMissingMemory                = "V0208"
	CodeInvalidAlignment             = "V0209"
	CodeInvalidLane                  = "V0210"
	CodeUndeclaredFunctionReference  = "V0211"
	CodeInvalidSelect                = "V0212"
	CodeInvalidBlockType             = "V0213"
	CodeTableTypeMismatch            = "V0214"
	CodeInvalidLocalType             = "V0215"
	CodeFunctionTypeUnknownToCallers = "V0216"
)
