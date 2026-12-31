package bokki

import (
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/diagnostic"
)

// Diagnostic codes of the bokki script compiler. A code never changes its meaning once released.
//
//	B00xx  lexical errors      (tokenizer.go, text_literal.go)
//	B01xx  syntax errors       (parser.go)
//	B02xx  type errors         (the design fixes B0203 as "operands have different types")
//	B03xx  module loading      (module_loader.go)
//	B04xx  names and scopes
//	B05xx  memory layout and sizes
//	B06xx  warnings: code that compiles and is probably not what was meant (warnings.go);
//	       B0601 is kept for parts of the language that are not implemented
//	B09xx  faults of the compiler itself
const (
	CodeUnexpectedCharacter   = "B0001"
	CodeInvalidEncoding       = "B0002"
	CodeBlockComment          = "B0003"
	CodePreprocessorLine      = "B0004"
	CodeIncrementOperator     = "B0005"
	CodeArrowOperator         = "B0006"
	CodeConditionalOperator   = "B0007"
	CodeSourceTooLarge        = "B0008"
	CodeNumberDigitsMissing   = "B0010"
	CodeNumberLeadingZero     = "B0011"
	CodeNumberSuffix          = "B0012"
	CodeRealPointDigits       = "B0013"
	CodeRealExponentDigits    = "B0014"
	CodeIntegerTooLarge       = "B0015"
	CodeNumberUpperCaseMarker = "B0016"
	CodeUnterminatedString    = "B0020"
	CodeUnterminatedCharacter = "B0021"
	CodeUnknownEscape         = "B0022"
	CodeByteEscapeDigits      = "B0023"
	CodeUnicodeEscapeForm     = "B0024"
	CodeUnicodeEscapeRange    = "B0025"
	CodeEmptyCharacter        = "B0026"
	CodeCharacterTooLong      = "B0027"

	CodeExpectedToken         = "B0101"
	CodeExpectedDeclaration   = "B0102"
	CodeExpectedStatement     = "B0103"
	CodeExpectedExpression    = "B0104"
	CodeExpectedType          = "B0105"
	CodeExpectedName          = "B0106"
	CodeMissingSemicolon      = "B0107"
	CodeBodyNeedsBraces       = "B0108"
	CodeExportMisplaced       = "B0109"
	CodeDeclarationInFunction = "B0110"
	CodeNestingTooDeep        = "B0111"
	CodeStrayToken            = "B0112"
	CodeAssignmentInside      = "B0113"
	CodeSeveralDeclarations   = "B0114"
	CodeFunctionWithoutBody   = "B0115"
	CodeElseWithoutIf         = "B0116"
	CodeParenthesizedType     = "B0117"
	CodePrototypeWithBody     = "B0118"
	CodeFunctionTypeWithBody  = "B0119"
	CodeInlineMisplaced       = "B0120"

	CodeImportNotFound    = "B0301"
	CodeImportWithoutRead = "B0302"
	CodeImportPathEmpty   = "B0303"
	CodeImportOutside     = "B0304"
)

func reportError(diagnostics *diagnostic.List, file string, source []byte, code string, message string, help string, offset int, length int) {
	line, column := diagnostic.Locate(source, offset)
	diagnostics.Add(diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     code,
		Message:  message,
		Help:     help,
		File:     file,
		Line:     line,
		Column:   column,
		Length:   length,
		Offset:   offset,
	})
}

// reporter adds the errors of one file. It remembers the line and the column of the last place it
// located, so reporting many errors in rising order does not read the file from the start each time.
// The result is the same as diagnostic.Locate gives.
type reporter struct {
	diagnostics *diagnostic.List
	file        string
	source      []byte
	located     int
	lineBreaks  int
	lineStart   int
	codePoints  int
}

func (reporter *reporter) report(code string, message string, help string, offset int, length int) {
	source := reporter.source
	if offset > len(source) {
		offset = len(source)
	}
	if offset < reporter.located {
		reporter.located, reporter.lineBreaks, reporter.lineStart, reporter.codePoints = 0, 0, 0, 0
	}
	columnStart := reporter.located
	splitsCodePoint := columnStart < len(source) && !utf8.RuneStart(source[columnStart])
	if splitsCodePoint {
		columnStart = reporter.lineStart
		reporter.codePoints = 0
	}
	for index := reporter.located; index < offset; index++ {
		if source[index] == '\n' {
			reporter.lineBreaks++
			reporter.lineStart = index + 1
			columnStart = index + 1
			reporter.codePoints = 0
		}
	}
	reporter.codePoints += utf8.RuneCount(source[columnStart:offset])
	reporter.located = offset
	reporter.diagnostics.Add(diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     code,
		Message:  message,
		Help:     help,
		File:     reporter.file,
		Line:     reporter.lineBreaks + 1,
		Column:   reporter.codePoints + 1,
		Length:   length,
		Offset:   offset,
	})
}

// Type errors (type_checker.go, expressions.go, operators.go, statements.go, calls.go).
const (
	CodeUnknownType        = "B0201"
	CodeTypeMisuse         = "B0202"
	CodeOperandTypesDiffer = "B0203"
	CodeTypeMismatch       = "B0204"
	CodeOperatorType       = "B0205"
	CodeConditionType      = "B0206"
	CodeInvalidCast        = "B0207"
	CodeLiteralRange       = "B0208"
	CodeLiteralKind        = "B0209"
	CodeNotAssignable      = "B0210"
	CodeNotAddressable     = "B0211"
	CodeNotPointer         = "B0212"
	CodeNotIndexable       = "B0213"
	CodeIndexType          = "B0214"
	CodeUnknownField       = "B0215"
	CodeArgumentCount      = "B0216"
	CodeNotCallable        = "B0217"
	CodeUnknownBuiltin     = "B0218"
	CodeVoidValue          = "B0219"
	CodeReturnValue        = "B0220"
	CodeMissingReturn      = "B0221"
	CodeNotConstant        = "B0222"
	CodeConstantArithmetic = "B0223"
	CodeJumpOutsideLoop    = "B0224"
	CodeListInitializer    = "B0225"
	CodeArrayLength        = "B0226"
	CodeNullWithoutPointer = "B0227"
	CodeNotAValue          = "B0228"
	// CodeFunctionSignature: a function used as a value of a function type it does not fit.
	// (B0229 to B0232 are in vector_diagnostic_codes.go.)
	CodeFunctionSignature = "B0233"
	// CodeLocalAddressReturned: a returned pointer or slice that leads into the frame.
	CodeLocalAddressReturned = "B0234"
)

// Names and declarations (declarations.go).
const (
	CodeDuplicateName      = "B0401"
	CodeReservedName       = "B0402"
	CodeUndefinedName      = "B0403"
	CodeNotExported        = "B0404"
	CodeUnknownMember      = "B0405"
	CodeRecursiveStructure = "B0406"
	CodeRecursiveConstant  = "B0407"
	CodeOutOfScope         = "B0408"
	CodeAbsentConstruct    = "B0409"
	CodeShadowedName       = "B0410"
	CodeExportNameTaken    = "B0411"
)

// Memory and limits (memory_layout.go).
const (
	CodeMemoryOptions = "B0501"
	CodeTooLarge      = "B0502"
	CodeFrameTooLarge = "B0503"
	CodeTooManyErrors = "B0504"
	CodeProfile       = "B0505"
	CodeDebugOptions  = "B0506"
)

// CodeNotSupportedYet marks a part of the language that this version of the compiler does not
// implement. It was reported for the vector types until they were implemented; nothing reports
// it now, and the code keeps its meaning.
const CodeNotSupportedYet = "B0601"

// CodeInternalFrame and CodeInternalInline report a defect of the compiler itself.
const (
	CodeInternalFrame  = "B0900"
	CodeInternalInline = "B0901"
)
