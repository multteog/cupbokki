package bokki

// Errors of the vector types. They continue the type errors B02xx.
const (
	// CodeVectorBoundary: a vector in the signature of a function the host sees.
	CodeVectorBoundary = "B0229"
	// CodeLaneNumber: a lane number that the vector does not have.
	CodeLaneNumber = "B0230"
	// CodeRelaxedSimdDisabled: a relaxed SIMD built-in without Options.RelaxedSimd.
	CodeRelaxedSimdDisabled = "B0231"
	// CodeInlineImpossible: a function marked inline whose body cannot stand in place of a call.
	CodeInlineImpossible = "B0232"
)
