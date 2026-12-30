package bokki

import "github.com/multteog/cupbokki/internal/wasm"

// typeKind is what the name of a type stands for, before any "*" or "[ ]".
type typeKind uint8

const (
	kindInvalid typeKind = iota
	kindVoid
	kindI8
	kindU8
	kindI16
	kindU16
	kindI32
	kindU32
	kindI64
	kindU64
	kindF32
	kindF64
	// The vector kinds: v128 and the ten lane types, which are all one WebAssembly v128 (vector.go).
	kindV128
	kindI8x16
	kindU8x16
	kindI16x8
	kindU16x8
	kindI32x4
	kindU32x4
	kindF32x4
	kindI64x2
	kindU64x2
	kindF64x2
	kindStructure
	// kindFunction is a function type: structure selects compilation.functionTypes. A value of
	// it is the number of a function in the table of the module, or 0 for null.
	kindFunction
	// kindMemory is not a type. It is the name space of the memory.… built-in functions.
	kindMemory
)

type typeShape uint8

const (
	shapePlain typeShape = iota
	shapeSlice
	shapeArray
)

// Type is a bokki script type. The grammar allows one name, any number of "*" and at most one
// pair of brackets, so every type fits this flat value and two types are equal exactly when
// the two values are equal (==). The zero value is the invalid type: the result of a reported
// error, which suppresses every further complaint about the same expression.
type Type struct {
	kind  typeKind
	shape typeShape
	// pointers counts the "*" after the name.
	pointers uint8
	// structure selects compilation.structures when kind is kindStructure, and
	// compilation.functionTypes when kind is kindFunction.
	structure int32
	// count is the number of elements of an array.
	count uint32
}

type kindInformation struct {
	name     string
	size     uint32
	wasmType wasm.ValueType
	isSigned bool
}

// kindTable is read only. A scalar is aligned to its size.
var kindTable = [...]kindInformation{
	kindInvalid:   {name: "<invalid>"},
	kindVoid:      {name: "void"},
	kindI8:        {name: "i8", size: 1, wasmType: wasm.I32, isSigned: true},
	kindU8:        {name: "u8", size: 1, wasmType: wasm.I32},
	kindI16:       {name: "i16", size: 2, wasmType: wasm.I32, isSigned: true},
	kindU16:       {name: "u16", size: 2, wasmType: wasm.I32},
	kindI32:       {name: "i32", size: 4, wasmType: wasm.I32, isSigned: true},
	kindU32:       {name: "u32", size: 4, wasmType: wasm.I32},
	kindI64:       {name: "i64", size: 8, wasmType: wasm.I64, isSigned: true},
	kindU64:       {name: "u64", size: 8, wasmType: wasm.I64},
	kindF32:       {name: "f32", size: 4, wasmType: wasm.F32, isSigned: true},
	kindF64:       {name: "f64", size: 8, wasmType: wasm.F64, isSigned: true},
	kindV128:      {name: "v128", size: 16, wasmType: wasm.V128},
	kindI8x16:     {name: "i8x16", size: 16, wasmType: wasm.V128, isSigned: true},
	kindU8x16:     {name: "u8x16", size: 16, wasmType: wasm.V128},
	kindI16x8:     {name: "i16x8", size: 16, wasmType: wasm.V128, isSigned: true},
	kindU16x8:     {name: "u16x8", size: 16, wasmType: wasm.V128},
	kindI32x4:     {name: "i32x4", size: 16, wasmType: wasm.V128, isSigned: true},
	kindU32x4:     {name: "u32x4", size: 16, wasmType: wasm.V128},
	kindF32x4:     {name: "f32x4", size: 16, wasmType: wasm.V128, isSigned: true},
	kindI64x2:     {name: "i64x2", size: 16, wasmType: wasm.V128, isSigned: true},
	kindU64x2:     {name: "u64x2", size: 16, wasmType: wasm.V128},
	kindF64x2:     {name: "f64x2", size: 16, wasmType: wasm.V128, isSigned: true},
	kindStructure: {name: "struct"},
	kindFunction:  {name: "function", size: 4, wasmType: wasm.I32},
	kindMemory:    {name: "memory"},
}

// Derive the lookup from the type table. The zero value is kindInvalid.
var builtinKinds = func() map[string]typeKind {
	names := make(map[string]typeKind, kindStructure-1)
	for k := kindVoid; k < kindStructure; k++ {
		names[kindTable[k].name] = k
	}
	return names
}()

func kindByName(name []byte) typeKind {
	if len(name) < 2 || len(name) > 5 {
		return kindInvalid
	}
	switch name[0] {
	case 'i', 'u', 'f', 'v':
		return builtinKinds[string(name)]
	}
	return kindInvalid
}

func plainType(kind typeKind) Type {
	return Type{kind: kind}
}

func (valueType Type) isValid() bool {
	return valueType.kind != kindInvalid
}

func (valueType Type) isVoid() bool {
	return valueType.kind == kindVoid && valueType.isPlainKind()
}

func (valueType Type) isPlainKind() bool {
	// shapePlain and a zero pointer depth are both encoded as zero.
	return uint8(valueType.shape)|valueType.pointers == 0
}

func (valueType Type) isPointer() bool {
	return valueType.shape == shapePlain && valueType.pointers > 0
}

func (valueType Type) isSlice() bool {
	return valueType.shape == shapeSlice
}

func (valueType Type) isArray() bool {
	return valueType.shape == shapeArray
}

func (valueType Type) isStructure() bool {
	return valueType.isPlainKind() && valueType.kind == kindStructure
}

// isFunction reports whether values of the type stand for functions.
func (valueType Type) isFunction() bool {
	return valueType.isPlainKind() && valueType.kind == kindFunction
}

// isInteger reports whether the type is one of the four integers a value can have.
func (valueType Type) isInteger() bool {
	return valueType.isPlainKind() && valueType.kind >= kindI32 && valueType.kind <= kindU64
}

// isSmallInteger reports whether the type is an integer that exists in memory only.
func (valueType Type) isSmallInteger() bool {
	return valueType.isPlainKind() && valueType.kind >= kindI8 && valueType.kind <= kindU16
}

func (valueType Type) isReal() bool {
	return valueType.isPlainKind() && (valueType.kind == kindF32 || valueType.kind == kindF64)
}

func (valueType Type) isVector() bool {
	return valueType.isPlainKind() && valueType.kind >= kindV128 && valueType.kind <= kindF64x2
}

func (valueType Type) isSigned() bool {
	return valueType.isPlainKind() && kindTable[valueType.kind].isSigned
}

// isNumber reports whether arithmetic operators apply: an integer or a real.
func (valueType Type) isNumber() bool {
	return valueType.isPlainKind() && valueType.kind >= kindI32 && valueType.kind <= kindF64
}

// element returns the type of one element of a slice or an array.
func (valueType Type) element() Type {
	valueType.shape = shapePlain
	valueType.count = 0
	return valueType
}

// pointee returns the type a pointer leads to.
func (valueType Type) pointee() Type {
	valueType.pointers--
	return valueType
}

const maximumPointerDepth = 255

func (valueType Type) pointerTo() Type {
	valueType.pointers++
	return valueType
}

func (valueType Type) sliceOf() Type {
	valueType.shape = shapeSlice
	return valueType
}

// valueTypeOf returns the type a value read from a place of this type has:
// a small integer widens to the 32 bit integer of the same sign.
func (valueType Type) valueTypeOf() Type {
	if !valueType.isSmallInteger() {
		return valueType
	}
	if kindTable[valueType.kind].isSigned {
		return plainType(kindI32)
	}
	return plainType(kindU32)
}

// arithmeticKind returns the kind whose instructions compute on values of the type:
// a pointer and a function value compute as u32. kindInvalid means the type has no scalar
// arithmetic.
func (valueType Type) arithmeticKind() typeKind {
	if valueType.isPointer() || valueType.isFunction() {
		return kindU32
	}
	if valueType.isNumber() {
		return valueType.kind
	}
	return kindInvalid
}

func isWideKind(kind typeKind) bool {
	return kind == kindI64 || kind == kindU64 || kind == kindF64
}

// leaf is one WebAssembly value of a flattened type: where it lies when the type is in memory
// and which kind decides its load and store instructions.
type leaf struct {
	offset  uint32
	storage typeKind
}

// scalarLeaves and sliceLeaves are read only.
var scalarLeaves = [...]leaf{
	kindI8: {storage: kindI8}, kindU8: {storage: kindU8}, kindI16: {storage: kindI16}, kindU16: {storage: kindU16},
	kindI32: {storage: kindI32}, kindU32: {storage: kindU32}, kindI64: {storage: kindI64}, kindU64: {storage: kindU64},
	kindF32: {storage: kindF32}, kindF64: {storage: kindF64},
	kindV128: {storage: kindV128}, kindI8x16: {storage: kindV128}, kindU8x16: {storage: kindV128},
	kindI16x8: {storage: kindV128}, kindU16x8: {storage: kindV128}, kindI32x4: {storage: kindV128},
	kindU32x4: {storage: kindV128}, kindF32x4: {storage: kindV128}, kindI64x2: {storage: kindV128},
	kindU64x2: {storage: kindV128}, kindF64x2: {storage: kindV128},
}

const (
	sliceAddressOffset = 0
	sliceLengthOffset  = 4
	sliceSize          = 8
	pointerSize        = 4
)

var sliceLeaves = [...]leaf{
	{offset: sliceAddressOffset, storage: kindU32},
	{offset: sliceLengthOffset, storage: kindU32},
}

type storageInformation struct {
	load      wasm.Opcode
	store     wasm.Opcode
	alignment uint32
}

// storageTable gives the instructions that read and write one leaf. alignment is the base-2
// logarithm written into the instruction.
var storageTable = [...]storageInformation{
	kindI8:  {load: wasm.OpI32Load8S, store: wasm.OpI32Store8, alignment: 0},
	kindU8:  {load: wasm.OpI32Load8U, store: wasm.OpI32Store8, alignment: 0},
	kindI16: {load: wasm.OpI32Load16S, store: wasm.OpI32Store16, alignment: 1},
	kindU16: {load: wasm.OpI32Load16U, store: wasm.OpI32Store16, alignment: 1},
	kindI32: {load: wasm.OpI32Load, store: wasm.OpI32Store, alignment: 2},
	kindU32: {load: wasm.OpI32Load, store: wasm.OpI32Store, alignment: 2},
	kindI64: {load: wasm.OpI64Load, store: wasm.OpI64Store, alignment: 3},
	kindU64: {load: wasm.OpI64Load, store: wasm.OpI64Store, alignment: 3},
	kindF32: {load: wasm.OpF32Load, store: wasm.OpF32Store, alignment: 2},
	kindF64: {load: wasm.OpF64Load, store: wasm.OpF64Store, alignment: 3},
	// A vector may be loaded through any pointer, so its instructions promise no alignment.
	kindV128: {load: wasm.OpV128Load, store: wasm.OpV128Store, alignment: 0},
}

func alignUp(value uint32, alignment uint32) uint32 {
	return (value + alignment - 1) / alignment * alignment
}

// ───────────────────────────── types that need the structure table ─────────────────────────────

// sizeOf returns the bytes a value of the type takes in memory.
func (compilation *compilation) sizeOf(valueType Type) uint32 {
	switch {
	case valueType.isArray():
		return valueType.count * compilation.sizeOf(valueType.element())
	case valueType.isSlice():
		return sliceSize
	case valueType.pointers > 0:
		return pointerSize
	case valueType.kind == kindStructure:
		return compilation.structure(valueType.structure).size
	}
	return kindTable[valueType.kind].size
}

func (compilation *compilation) alignmentOf(valueType Type) uint32 {
	switch {
	case valueType.isSlice() || valueType.pointers > 0:
		return pointerSize
	case valueType.kind == kindStructure:
		return compilation.structure(valueType.structure).alignment
	}
	alignment := kindTable[valueType.kind].size
	if alignment == 0 {
		return 1
	}
	return alignment
}

// isValueType reports whether values of the type can be held in WebAssembly values:
// the integers, the reals, vectors, pointers, slices and structures without array fields.
func (compilation *compilation) isValueType(valueType Type) bool {
	switch {
	case !valueType.isValid() || valueType.isArray() || valueType.isVoid():
		return false
	case valueType.isSlice() || valueType.pointers > 0:
		return true
	case valueType.kind == kindStructure:
		return compilation.structure(valueType.structure).isValue
	}
	return !valueType.isSmallInteger()
}

// leavesOf returns the WebAssembly values a value type is flattened into, in order.
// The result is shared and must not be changed.
func (compilation *compilation) leavesOf(valueType Type) []leaf {
	switch {
	case valueType.isSlice():
		return sliceLeaves[:]
	case valueType.pointers > 0:
		return scalarLeaves[kindU32 : kindU32+1]
	case valueType.kind == kindStructure:
		return compilation.structure(valueType.structure).leaves
	case valueType.kind == kindFunction:
		return scalarLeaves[kindU32 : kindU32+1]
	case valueType.kind >= kindI8 && valueType.kind <= kindF64x2:
		return scalarLeaves[valueType.kind : valueType.kind+1]
	}
	return nil
}

func (compilation *compilation) appendWasmTypes(destination []wasm.ValueType, valueType Type) []wasm.ValueType {
	for _, part := range compilation.leavesOf(valueType) {
		destination = append(destination, kindTable[part.storage].wasmType)
	}
	return destination
}

func (compilation *compilation) typeName(valueType Type) string {
	if !valueType.isValid() {
		return "<invalid>"
	}
	name := kindTable[valueType.kind].name
	switch valueType.kind {
	case kindStructure:
		name = compilation.structures[valueType.structure].name
	case kindFunction:
		name = compilation.functionTypes[valueType.structure].name
	}
	for depth := uint8(0); depth < valueType.pointers; depth++ {
		name += "*"
	}
	switch valueType.shape {
	case shapeSlice:
		name += "[]"
	case shapeArray:
		name += "[" + unsignedText(uint64(valueType.count)) + "]"
	}
	return name
}

func unsignedText(value uint64) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	position := len(digits)
	for value > 0 {
		position--
		digits[position] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[position:])
}
