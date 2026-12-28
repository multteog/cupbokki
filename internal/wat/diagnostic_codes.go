package wat

// Diagnostic codes of the WebAssembly text format assembler. A code never changes its meaning once released.
//
//	W01xx  lexical errors                 (tokenizer.go)
//	W02xx  syntax errors                  (module_scanner.go, assembler.go, type_use.go, instruction_encoder.go, unfolder.go)
//	W03xx  names, indices and semantics   (the same files)
const (
	CodeUnexpectedCharacter      = "W0101"
	CodeUnterminatedString       = "W0102"
	CodeInvalidEscape            = "W0103"
	CodeUnterminatedComment      = "W0104"
	CodeMalformedToken           = "W0105"
	CodeAnnotationUnsupported    = "W0106"
	CodeControlCharacterInString = "W0107"
	CodeMalformedNumber          = "W0108"
	CodeSourceTooLarge           = "W0109"
	CodeUnclosedParenthesis      = "W0201"
	CodeUnexpectedClosing        = "W0202"
	CodeUnknownField             = "W0203"
	CodeUnexpectedToken          = "W0204"
	CodeUnknownInstruction       = "W0205"
	CodeNestingTooDeep           = "W0206"
	CodeUnexpectedEnd            = "W0207"
	CodeMissingEnd               = "W0208"
	CodeUnknownName              = "W0301"
	CodeDuplicateName            = "W0302"
	CodeImportAfterDefinition    = "W0303"
	CodeUnknownType              = "W0304"
	CodeInlineTypeMismatch       = "W0305"
	CodeLabelMismatch            = "W0306"
	CodeConstantOutOfRange       = "W0307"
	CodeInvalidAlignment         = "W0308"
	CodeMultipleStart            = "W0309"
	CodeInvalidName              = "W0310"
)
