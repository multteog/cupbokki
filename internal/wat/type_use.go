package wat

import (
	"github.com/multteog/cupbokki/internal/wasm"
)

const unnamed = -1

// signatureClauses is what a run of (param ...) and (result ...) clauses says.
type signatureClauses struct {
	signature  wasm.FunctionType
	hasClauses bool
	next       int
	valid      bool
}

// declaredTypes reads the inside of one (param ...) or (local ...) clause, which is either one
// $name with its type or any number of types. When namePositions is not nil it receives, for
// every type read, the token position of its $name or unnamed.
func (text *sourceText) declaredTypes(inner int, limit int, types []wasm.ValueType, namePositions *[]int) ([]wasm.ValueType, bool) {
	if text.kindAt(inner) == tokenIdentifier {
		valueType, valid := text.valueType(inner + 1)
		if !valid || !text.expectClose(inner+2, limit) {
			return types, false
		}
		if namePositions != nil {
			if *namePositions == nil {
				*namePositions = make([]int, 0, 4)
			}
			*namePositions = append(*namePositions, inner)
		}
		return append(types, valueType), true
	}
	countBefore := len(types)
	types, valid := text.valueTypes(inner, limit, types)
	if !valid {
		return types, false
	}
	for added := countBefore; namePositions != nil && added < len(types); added++ {
		*namePositions = append(*namePositions, unnamed)
	}
	return types, true
}

// readSignature reads (param ...)* (result ...)* starting at position.
// When namePositions is not nil it receives, for every parameter, the token position of its
// $name or unnamed.
func readSignature(text *sourceText, position int, namePositions *[]int, namesAllowed bool) signatureClauses {
	clauses := signatureClauses{}
	for text.opens(position, "param") {
		limit := text.partnerOf(position)
		inner := position + 2
		clauses.hasClauses = true
		isNamed := text.kindAt(inner) == tokenIdentifier
		if isNamed && !namesAllowed {
			text.reportWithHelp(CodeUnexpectedToken, inner, "a parameter cannot have a name here", "remove the name")
			return clauses
		}
		var valid bool
		clauses.signature.Parameters, valid = text.declaredTypes(inner, limit, clauses.signature.Parameters, namePositions)
		if !valid {
			return clauses
		}
		position = limit + 1
	}
	for text.opens(position, "result") {
		limit := text.partnerOf(position)
		clauses.hasClauses = true
		var valid bool
		clauses.signature.Results, valid = text.valueTypes(position+2, limit, clauses.signature.Results)
		if !valid {
			return clauses
		}
		position = limit + 1
	}
	if text.opens(position, "param") {
		text.reportWithHelp(CodeUnexpectedToken, position+1, "parameters must come before results", "move every (param ...) before the first (result ...)")
		return clauses
	}
	clauses.next = position
	clauses.valid = true
	return clauses
}

// typeUse is a reference to a function type: (type $t)? (param ...)* (result ...)*.
// When resolved is false the signature matches no explicit type, so the index is fixed later,
// in source order, by the sequential stage.
type typeUse struct {
	signature wasm.FunctionType
	index     uint32
	resolved  bool
	hasIndex  bool
	deferred  bool
	next      int
	valid     bool
}

func (scope *moduleScope) typeUse(text *sourceText, position int, namePositions *[]int, namesAllowed bool) typeUse {
	use := typeUse{}
	if text.opens(position, "type") {
		limit := text.partnerOf(position)
		index, valid := text.index(position+2, scope.typeNames, "type")
		if !valid || !text.expectClose(position+3, limit) {
			return use
		}
		knownCount := scope.explicitTypeCount
		if scope.acceptsImplicitTypesByNumber {
			knownCount = len(scope.types)
		}
		if int64(index) >= int64(knownCount) {
			if !scope.acceptsImplicitTypesByNumber {
				// The number may name an implicit type, which only the sequential stage knows.
				use.deferred = true
				return use
			}
			text.report(CodeUnknownType, position+2, "unknown type "+string(text.bytesAt(position+2)))
			return use
		}
		use.index = index
		use.hasIndex = true
		use.resolved = true
		position = limit + 1
	}
	clauses := readSignature(text, position, namePositions, namesAllowed)
	if !clauses.valid {
		return use
	}
	use.next = clauses.next
	use.signature = clauses.signature
	if !use.hasIndex {
		use.index, use.resolved = scope.typeIndexBySignature[signatureKey(use.signature)]
		use.valid = true
		return use
	}
	declared := scope.types[use.index]
	if !clauses.hasClauses {
		use.signature = declared
		for added := 0; namePositions != nil && added < len(declared.Parameters); added++ {
			*namePositions = append(*namePositions, unnamed)
		}
		use.valid = true
		return use
	}
	if !declared.Equal(clauses.signature) {
		text.reportWithHelp(CodeInlineTypeMismatch, position+1, "the parameters and results written here differ from the type the use names",
			"leave the parameters and results out, or write them as the type has them")
		return use
	}
	use.valid = true
	return use
}

// pendingType marks a place in encoded instructions where the index of an implicit function
// type still has to be inserted.
type pendingType struct {
	codeOffset     int
	signature      wasm.FunctionType
	signedEncoding bool
}
