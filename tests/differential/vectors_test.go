package differential

import "strings"

// vectorRuntime is the part of the model runtime for vectors. A vector is a Uint8Array of 16
// bytes that no function changes in place; the lane type is given by name with every call.
const vectorRuntime = `
function installVectors(R, sizes) {
  const shapes = {
    i8x16: ['i8', 16, 1], u8x16: ['u8', 16, 1], i16x8: ['i16', 8, 2], u16x8: ['u16', 8, 2],
    i32x4: ['i32', 4, 4], u32x4: ['u32', 4, 4], f32x4: ['f32', 4, 4],
    i64x2: ['i64', 2, 8], u64x2: ['u64', 2, 8], f64x2: ['f64', 2, 8],
  };
  const masks = { i8x16: 'i8x16', u8x16: 'i8x16', i16x8: 'i16x8', u16x8: 'i16x8', i32x4: 'i32x4', u32x4: 'i32x4', f32x4: 'i32x4', i64x2: 'i64x2', u64x2: 'i64x2', f64x2: 'i64x2' };
  const halves = { i16x8: 'i8x16', u16x8: 'u8x16', i32x4: 'i16x8', u32x4: 'u16x8', i64x2: 'i32x4', u64x2: 'u32x4' };
  const ranges = { i8: [-128, 127], u8: [0, 255], i16: [-32768, 32767], u16: [0, 65535] };
  const readLane = (lane, view, offset) => {
    switch (lane) {
      case 'i8': return view.getInt8(offset);
      case 'u8': return view.getUint8(offset);
      case 'i16': return view.getInt16(offset, true);
      case 'u16': return view.getUint16(offset, true);
      case 'i32': return view.getInt32(offset, true);
      case 'u32': return view.getUint32(offset, true);
      case 'i64': return view.getBigInt64(offset, true);
      case 'u64': return view.getBigUint64(offset, true);
      case 'f32': return view.getFloat32(offset, true);
    }
    return view.getFloat64(offset, true);
  };
  const writeLane = (lane, view, offset, value) => {
    switch (lane) {
      case 'i8': view.setInt8(offset, value); return;
      case 'u8': view.setUint8(offset, value); return;
      case 'i16': view.setInt16(offset, value, true); return;
      case 'u16': view.setUint16(offset, value, true); return;
      case 'i32': view.setInt32(offset, value, true); return;
      case 'u32': view.setUint32(offset, value, true); return;
      case 'i64': view.setBigInt64(offset, value, true); return;
      case 'u64': view.setBigUint64(offset, value, true); return;
      case 'f32': view.setFloat32(offset, value, true); return;
    }
    view.setFloat64(offset, value, true);
  };
  const get = (type, vector, index) => {
    const [lane, , width] = shapes[type];
    return readLane(lane, new DataView(vector.buffer, vector.byteOffset, 16), index * width);
  };
  const build = (type, compute) => {
    const [lane, count, width] = shapes[type];
    const result = new Uint8Array(16);
    const view = new DataView(result.buffer);
    for (let index = 0; index < count; index++) writeLane(lane, view, index * width, compute(index));
    return result;
  };
  const isWide = (type) => shapes[type][2] === 8 && shapes[type][0] !== 'f64';
  const isReal = (type) => shapes[type][0] === 'f32' || shapes[type][0] === 'f64';
  const isSigned = (type) => shapes[type][0].startsWith('i');
  const bytewise = (compute) => (a, b) => { const result = new Uint8Array(16); for (let index = 0; index < 16; index++) result[index] = compute(a[index], b[index]); return result; };
  const and = bytewise((a, b) => a & b);
  const or = bytewise((a, b) => a | b);
  const xor = bytewise((a, b) => a ^ b);

  R.v_lane = get;
  R.v_replace = (type, vector, lane, value) => build(type, (index) => (index === lane ? value : get(type, vector, index)));
  R.v_splat = (type, value) => build(type, () => value);
  R.v_make = (type, ...values) => build(type, (index) => values[index]);
  R.v_binary = (type, operator, a, b) => {
    switch (operator) {
      case 'and': return and(a, b);
      case 'or': return or(a, b);
      case 'xor': return xor(a, b);
      case 'add': return build(type, (index) => get(type, a, index) + get(type, b, index));
      case 'sub': return build(type, (index) => get(type, a, index) - get(type, b, index));
      case 'div': return build(type, (index) => get(type, a, index) / get(type, b, index));
      case 'mul':
        if (shapes[type][2] === 4 && !isReal(type)) return build(type, (index) => Math.imul(get(type, a, index), get(type, b, index)));
        return build(type, (index) => get(type, a, index) * get(type, b, index));
    }
    throw new ModelError('unknown vector operator ' + operator);
  };
  R.v_shift = (type, operator, vector, count) => {
    const bits = shapes[type][2] * 8;
    const steps = count & (bits - 1);
    if (isWide(type)) {
      if (operator === 'shl') return build(type, (index) => get(type, vector, index) << BigInt(steps));
      return build(type, (index) => get(type, vector, index) >> BigInt(steps));
    }
    if (operator === 'shl') return build(type, (index) => get(type, vector, index) << steps);
    if (isSigned(type)) return build(type, (index) => get(type, vector, index) >> steps);
    return build(type, (index) => get(type, vector, index) >>> steps);
  };
  R.v_neg = (type, vector) => {
    if (isReal(type)) return build(type, (index) => -get(type, vector, index));
    if (isWide(type)) return build(type, (index) => -get(type, vector, index));
    return build(type, (index) => -get(type, vector, index) | 0);
  };
  R.v_not = (vector) => vector.map((byte) => ~byte & 0xFF);
  const comparisons = { eq: (a, b) => a === b, ne: (a, b) => a !== b, lt: (a, b) => a < b, le: (a, b) => a <= b, gt: (a, b) => a > b, ge: (a, b) => a >= b };
  R.v_compare = (type, name, a, b) => {
    const mask = masks[type];
    const yes = isWide(mask) ? -1n : -1;
    const no = isWide(mask) ? 0n : 0;
    return build(mask, (index) => (comparisons[name](get(type, a, index), get(type, b, index)) ? yes : no));
  };
  R.v_cast = (source, target, vector) => {
    if (source === 'f32x4' && target === 'i32x4') return build(target, (index) => R.cast_f32_i32(get(source, vector, index)));
    if (source === 'f32x4' && target === 'u32x4') return build(target, (index) => R.cast_f32_u32(get(source, vector, index)));
    if (target === 'f32x4' && source !== 'f32x4') return build(target, (index) => get(source, vector, index));
    return vector;
  };
  R.v_reinterpret = (type, vector) => vector;
  R.v_load = (type, pointer) => R.load(pointer, 'v128');
  R.v_store = (type, pointer, vector) => { R.store(pointer, 'v128', vector); };
  R.v_load_splat = (type, pointer) => { const value = R.load(pointer, shapes[type][0]); return build(type, () => value); };
  R.v_load_zero = (type, pointer) => {
    const value = R.load(pointer, shapes[type][0]);
    const zero = isWide(type) ? 0n : 0;
    return build(type, (index) => (index === 0 ? value : zero));
  };
  R.v_load_extend = (type, pointer) => {
    const half = shapes[halves[type]];
    return build(type, (index) => {
      const value = R.load(R.offset(pointer, index * half[2]), half[0]);
      return isWide(type) ? BigInt(value) : value;
    });
  };
  R.v_load8x8 = R.v_load_extend;
  R.v_load16x4 = R.v_load_extend;
  R.v_load32x2 = R.v_load_extend;
  R.v_load_lane = (type, pointer, vector, lanes) => { const value = R.load(pointer, shapes[type][0]); return R.v_replace(type, vector, lanes[0], value); };
  R.v_store_lane = (type, pointer, vector, lanes) => { R.store(pointer, shapes[type][0], get(type, vector, lanes[0])); };
  R.v_shuffle = (type, a, b, lanes) => {
    const count = shapes[type][1];
    return build(type, (index) => (lanes[index] < count ? get(type, a, lanes[index]) : get(type, b, lanes[index] - count)));
  };
  R.v_bitselect = (type, a, b, mask) => or(and(a, mask), and(b, R.v_not(mask)));
  R.v_andnot = (type, a, b) => and(a, R.v_not(b));
  R.v_any_true = (type, vector) => (vector.some((byte) => byte !== 0) ? 1 : 0);
  R.v_all_true = (type, vector) => {
    for (let index = 0; index < shapes[type][1]; index++) { const lane = get(type, vector, index); if (lane === 0 || lane === 0n) return 0; }
    return 1;
  };
  R.v_bitmask = (type, vector) => {
    const width = shapes[type][2];
    let bits = 0;
    for (let index = 0; index < shapes[type][1]; index++) if (vector[index * width + width - 1] & 0x80) bits |= 1 << index;
    return bits >>> 0;
  };
  const lanewise = (compute) => (type, a, b) => build(type, (index) => compute(get(type, a, index), b === undefined ? undefined : get(type, b, index), type));
  R.v_min = lanewise((a, b, type) => (isReal(type) ? Math.min(a, b) : (a < b ? a : b)));
  R.v_max = lanewise((a, b, type) => (isReal(type) ? Math.max(a, b) : (a > b ? a : b)));
  R.v_pmin = lanewise((a, b) => (b < a ? b : a));
  R.v_pmax = lanewise((a, b) => (a < b ? b : a));
  R.v_abs = lanewise((a, b, type) => (isReal(type) ? Math.abs(a) : (a < 0 ? -a : a)));
  R.v_sqrt = lanewise((a) => Math.sqrt(a));
  R.v_ceil = lanewise((a) => Math.ceil(a));
  R.v_floor = lanewise((a) => Math.floor(a));
  R.v_trunc = lanewise((a) => Math.trunc(a));
  R.v_nearest = lanewise((a) => R.nearest_f64(a));
  const clamp = (type, value) => { const [low, high] = ranges[shapes[type][0]]; return value < low ? low : value > high ? high : value; };
  R.v_add_sat = lanewise((a, b, type) => clamp(type, a + b));
  R.v_sub_sat = lanewise((a, b, type) => clamp(type, a - b));
  R.v_avgr = lanewise((a, b) => (a + b + 1) >> 1);
  R.v_popcnt = lanewise((a) => R.popcnt_u32(a & 0xFF));
  R.v_q15mulr_sat = lanewise((a, b, type) => clamp(type, (a * b + 0x4000) >> 15));
  R.v_swizzle = (type, a, selector) => build(type, (index) => (selector[index] < 16 ? get(type, a, selector[index]) : 0));
  const widen = (type, value) => (isWide(type) ? BigInt(value) : value);
  R.v_extend_low = (type, vector) => build(type, (index) => widen(type, get(halves[type], vector, index)));
  R.v_extend_high = (type, vector) => build(type, (index) => widen(type, get(halves[type], vector, index + shapes[type][1])));
  const multiply = (type, a, b) => (isWide(type) ? BigInt(a) * BigInt(b) : shapes[type][2] === 4 ? Math.imul(a, b) : a * b);
  R.v_extmul_low = (type, a, b) => build(type, (index) => multiply(type, get(halves[type], a, index), get(halves[type], b, index)));
  R.v_extmul_high = (type, a, b) => build(type, (index) => multiply(type, get(halves[type], a, index + shapes[type][1]), get(halves[type], b, index + shapes[type][1])));
  R.v_extadd_pairwise = (type, vector) => build(type, (index) => get(halves[type], vector, 2 * index) + get(halves[type], vector, 2 * index + 1));
  R.v_narrow = (type, a, b) => {
    const wide = type.endsWith('x16') ? 'i16x8' : 'i32x4';
    const half = shapes[type][1] / 2;
    return build(type, (index) => clamp(type, index < half ? get(wide, a, index) : get(wide, b, index - half)));
  };
  R.v_dot = (type, a, b) => build(type, (index) => get('i16x8', a, 2 * index) * get('i16x8', b, 2 * index) + get('i16x8', a, 2 * index + 1) * get('i16x8', b, 2 * index + 1));
  R.v_convert_low = (type, vector, source) => build(type, (index) => get(source, vector, index));
  R.v_promote_low = (type, vector) => build(type, (index) => get('f32x4', vector, index));
  R.v_demote_zero = (type, vector) => build(type, (index) => (index < 2 ? get('f64x2', vector, index) : 0));
  R.v_trunc_sat_zero = (type, vector) => build(type, (index) => (index < 2 ? R['cast_f64_' + shapes[type][0]](get('f64x2', vector, index)) : 0));
}
`

func (g *generator) installVectorTypes() {
	names := []string{"i8x16", "u8x16", "i16x8", "u16x8", "i32x4", "u32x4", "f32x4", "i64x2", "u64x2", "f64x2"}
	lanes := []typeKind{kindI8, kindU8, kindI16, kindU16, kindI32, kindU32, kindF32, kindI64, kindU64, kindF64}
	for index, name := range names {
		lane := g.scalar(lanes[index])
		g.vectorTypes = append(g.vectorTypes, &dataType{kind: kindVector, name: name, size: 16, alignment: 16, lane: lane, laneCount: int(16 / lane.size)})
	}
	g.v128 = &dataType{kind: kindVector, name: "v128", size: 16, alignment: 16}
}

func (g *generator) vectorNamed(name string) *dataType {
	for _, item := range g.vectorTypes {
		if item.name == name {
			return item
		}
	}
	panic("differential: no vector type " + name)
}

func (g *generator) randomVectorType() *dataType {
	return g.vectorTypes[g.below(len(g.vectorTypes))]
}

// sameShape lists the lane types with the same number of lanes.
func (g *generator) sameShape(shape *dataType) []*dataType {
	var found []*dataType
	for _, item := range g.vectorTypes {
		if item.laneCount == shape.laneCount {
			found = append(found, item)
		}
	}
	return found
}

// maskType is the lane type a comparison of dataType gives.
func (g *generator) maskType(dataType *dataType) *dataType {
	return g.sameShape(dataType)[0]
}

// halfWidth is the lane type with lanes half as wide and the same sign, or nil.
func (g *generator) halfWidth(dataType *dataType) *dataType {
	if dataType.lane.isReal() || dataType.lane.size == 1 {
		return nil
	}
	for _, item := range g.vectorTypes {
		if item.lane.size*2 == dataType.lane.size && item.lane.isSigned() == dataType.lane.isSigned() && !item.lane.isReal() {
			return item
		}
	}
	return nil
}

func (g *generator) vectorBuiltin(namespace *dataType, result *dataType, name string, operands ...*node) *node {
	return &node{operation: operationVectorBuiltin, nodeType: result, typeArgument: namespace, text: name, operands: operands}
}

// laneValue generates a scalar for one lane. A constant is kept inside the range of the lane.
func (g *generator) laneValue(s *scope, dataType *dataType, depth int) *node {
	return g.storedValue(s, dataType.lane, depth)
}

func (g *generator) vectorLeaf(s *scope, dataType *dataType) *node {
	if g.chance(60) {
		if found := g.readable(s, dataType); found != nil {
			return found
		}
	}
	if g.chance(50) {
		return g.vectorBuiltin(dataType, dataType, "splat", g.laneValue(s, dataType, 0))
	}
	item := g.vectorBuiltin(dataType, dataType, "make")
	for lane := 0; lane < dataType.laneCount; lane++ {
		item.operands = append(item.operands, g.laneValue(s, dataType, 0))
	}
	return item
}

func (g *generator) vectorValue(s *scope, dataType *dataType, depth int) *node {
	if depth <= 0 {
		return g.vectorLeaf(s, dataType)
	}
	for attempt := 0; attempt < 4; attempt++ {
		if found := g.vectorChoice(s, dataType, depth); found != nil {
			return found
		}
	}
	return g.vectorLeaf(s, dataType)
}

func (g *generator) vectorOperator(dataType *dataType) string {
	lane := dataType.lane
	operators := []string{"+", "-"}
	if lane.size != 1 {
		operators = append(operators, "*")
	}
	if lane.isReal() {
		operators = append(operators, "/")
	} else {
		operators = append(operators, "&", "|", "^", "<<", ">>")
	}
	return operators[g.below(len(operators))]
}

func (g *generator) vectorChoice(s *scope, dataType *dataType, depth int) *node {
	lane := dataType.lane
	u32 := g.scalar(kindU32)
	operand := func() *node { return g.vectorValue(s, dataType, depth-1) }
	choice := g.below(100)
	switch {
	case choice < 12:
		return g.vectorLeaf(s, dataType)
	case choice < 30:
		operator := g.vectorOperator(dataType)
		if operator == "<<" || operator == ">>" {
			return &node{operation: operationBinary, nodeType: dataType, text: operator, operands: []*node{operand(), g.scalarValue(s, u32, depth-1)}}
		}
		return &node{operation: operationBinary, nodeType: dataType, text: operator, operands: []*node{operand(), operand()}}
	case choice < 35:
		if lane.isReal() || lane.isSigned() {
			return &node{operation: operationUnary, nodeType: dataType, text: "-", operands: []*node{operand()}}
		}
		return &node{operation: operationUnary, nodeType: dataType, text: "~", operands: []*node{operand()}}
	case choice < 40:
		found, _ := g.place(s, dataType, true, false, depth-1)
		return found
	case choice < 45:
		return g.callOf(s, dataType, depth)
	case choice < 52:
		return g.vectorLoad(s, dataType)
	case choice < 60:
		return g.vectorCast(s, dataType, depth)
	case choice < 68:
		// A comparison gives the signed integer lane type of the same shape.
		if dataType != g.maskType(dataType) {
			return nil
		}
		return g.vectorCompare(s, dataType, depth)
	case choice < 74:
		if lane.isReal() {
			// The bits of two reals are only mixed lane by lane, by the mask of a comparison.
			return g.vectorBuiltin(g.v128, dataType, "bitselect", operand(), operand(), g.vectorCompare(s, g.maskType(dataType), depth))
		}
		if g.chance(30) {
			return g.vectorBuiltin(g.v128, dataType, "andnot", operand(), operand())
		}
		return g.vectorBuiltin(g.v128, dataType, "bitselect", operand(), operand(), g.vectorValue(s, g.maskType(dataType), depth-1))
	case choice < 80:
		item := g.vectorBuiltin(dataType, dataType, "shuffle", operand(), operand())
		for index := 0; index < dataType.laneCount; index++ {
			item.lanes = append(item.lanes, g.below(2*dataType.laneCount))
		}
		return item
	}
	return g.vectorFunction(s, dataType, depth)
}

func (g *generator) vectorCompare(s *scope, mask *dataType, depth int) *node {
	shapes := g.sameShape(mask)
	operandType := shapes[g.below(len(shapes))]
	operator := g.compareOperator()
	if operandType.name == "u64x2" {
		operator = "=="
		if g.chance(50) {
			operator = "!="
		}
	}
	return &node{operation: operationCompare, nodeType: mask, text: operator, operands: []*node{g.vectorValue(s, operandType, depth-1), g.vectorValue(s, operandType, depth-1)}}
}

func (g *generator) vectorCast(s *scope, wanted *dataType, depth int) *node {
	lane := wanted.lane
	var sources []*dataType
	for _, item := range g.sameShape(wanted) {
		switch {
		case item == wanted:
		case !item.lane.isReal() && !lane.isReal():
			sources = append(sources, item)
		case wanted.laneCount == 4:
			// i32x4 and u32x4 convert to f32x4 and back lane by lane.
			sources = append(sources, item)
		}
	}
	if len(sources) == 0 {
		return nil
	}
	source := sources[g.below(len(sources))]
	if !lane.isReal() && g.chance(30) {
		// The bits of any integer vector. The bits of a real vector are never read as
		// integers, because the bits of a NaN are up to the engine.
		source = g.vectorTypes[g.below(len(g.vectorTypes))]
		if source.lane.isReal() {
			return nil
		}
		return g.vectorBuiltin(wanted, wanted, "reinterpret", g.vectorValue(s, source, depth-1))
	}
	return &node{operation: operationCast, nodeType: wanted, operands: []*node{g.vectorValue(s, source, depth-1)}}
}

func (g *generator) vectorLoad(s *scope, dataType *dataType) *node {
	lane := dataType.lane
	choice := g.below(10)
	half := g.halfWidth(dataType)
	switch {
	case choice < 5:
		pointer, _ := g.pointer(s, lane, 16, false, false)
		if pointer == nil {
			return nil
		}
		return g.vectorBuiltin(dataType, dataType, "load", pointer)
	case choice < 7:
		pointer, _ := g.pointer(s, lane, lane.size, false, false)
		if pointer == nil {
			return nil
		}
		name := "load_splat"
		if lane.size >= 4 && g.chance(50) {
			name = "load_zero"
		}
		return g.vectorBuiltin(dataType, dataType, name, pointer)
	case choice < 9:
		if half == nil {
			return nil
		}
		pointer, _ := g.pointer(s, half.lane, 8, false, false)
		if pointer == nil {
			return nil
		}
		names := map[uint32]string{2: "load8x8", 4: "load16x4", 8: "load32x2"}
		return g.vectorBuiltin(dataType, dataType, names[lane.size], pointer)
	}
	pointer, _ := g.pointer(s, lane, lane.size, false, false)
	if pointer == nil {
		return nil
	}
	item := g.vectorBuiltin(dataType, dataType, "load_lane", pointer, g.vectorValue(s, dataType, 1))
	item.lanes = []int{g.below(dataType.laneCount)}
	return item
}

// vectorFunction generates one of the built-in functions that give dataType.
func (g *generator) vectorFunction(s *scope, dataType *dataType, depth int) *node {
	lane := dataType.lane
	one := func(name string) *node {
		return g.vectorBuiltin(dataType, dataType, name, g.vectorValue(s, dataType, depth-1))
	}
	two := func(name string) *node {
		return g.vectorBuiltin(dataType, dataType, name, g.vectorValue(s, dataType, depth-1), g.vectorValue(s, dataType, depth-1))
	}
	from := func(name string, source string, count int) *node {
		item := g.vectorBuiltin(dataType, dataType, name)
		for index := 0; index < count; index++ {
			item.operands = append(item.operands, g.vectorValue(s, g.vectorNamed(source), depth-1))
		}
		return item
	}
	var choices []func() *node
	add := func(choice func() *node) { choices = append(choices, choice) }
	if lane.isReal() {
		for _, name := range []string{"abs", "neg", "sqrt", "ceil", "floor", "trunc", "nearest"} {
			add(func() *node { return one(name) })
		}
		for _, name := range []string{"min", "max", "pmin", "pmax"} {
			add(func() *node { return two(name) })
		}
	} else {
		if lane.isSigned() {
			add(func() *node { return one("abs") })
			add(func() *node { return one("neg") })
		}
		if lane.size != 8 {
			add(func() *node { return two("min") })
			add(func() *node { return two("max") })
		}
		if lane.size <= 2 {
			add(func() *node { return two("add_sat") })
			add(func() *node { return two("sub_sat") })
			if !lane.isSigned() {
				add(func() *node { return two("avgr") })
			}
			wide := "i16x8"
			if lane.size == 2 {
				wide = "i32x4"
			}
			add(func() *node { return from("narrow", wide, 2) })
		}
		if lane.size == 1 {
			add(func() *node { return one("popcnt") })
			add(func() *node { return two("swizzle") })
		}
		if half := g.halfWidth(dataType); half != nil {
			add(func() *node { return from("extend_low", half.name, 1) })
			add(func() *node { return from("extend_high", half.name, 1) })
			add(func() *node { return from("extmul_low", half.name, 2) })
			add(func() *node { return from("extmul_high", half.name, 2) })
			if lane.size != 8 {
				add(func() *node { return from("extadd_pairwise", half.name, 1) })
			}
		}
	}
	switch dataType.name {
	case "i16x8":
		add(func() *node { return two("q15mulr_sat") })
	case "i32x4":
		add(func() *node { return from("dot", "i16x8", 2) })
		add(func() *node { return from("trunc_sat_zero", "f64x2", 1) })
	case "u32x4":
		add(func() *node { return from("trunc_sat_zero", "f64x2", 1) })
	case "f32x4":
		add(func() *node { return from("demote_zero", "f64x2", 1) })
	case "f64x2":
		add(func() *node { return from("promote_low", "f32x4", 1) })
		add(func() *node {
			source := "i32x4"
			if g.chance(50) {
				source = "u32x4"
			}
			return from("convert_low", source, 1)
		})
	}
	if len(choices) == 0 {
		return nil
	}
	return choices[g.below(len(choices))]()
}

// laneRead generates a scalar that is one lane of a vector, or the bit mask of a vector.
func (g *generator) laneRead(s *scope, wanted *dataType, depth int) *node {
	var candidates []*dataType
	for _, item := range g.vectorTypes {
		if g.registerType(item.lane) == wanted {
			candidates = append(candidates, item)
		}
	}
	if wanted.kind == kindU32 && g.chance(30) {
		source := g.randomVectorType()
		if source.lane.isReal() {
			return nil
		}
		return g.vectorBuiltin(source, wanted, "bitmask", g.vectorValue(s, source, depth-1))
	}
	if len(candidates) == 0 {
		return nil
	}
	source := candidates[g.below(len(candidates))]
	return g.laneNode(g.vectorValue(s, source, depth-1), g.below(source.laneCount))
}

func (g *generator) laneNode(vector *node, lane int) *node {
	source := vector.nodeType
	item := &node{operation: operationLane, nodeType: g.registerType(source.lane), operands: []*node{vector}, integer: uint64(lane)}
	if item.nodeType != source.lane {
		item.storedType = source.lane
	}
	return item
}

// vectorTest generates an i32 that reduces a vector to a truth value.
func (g *generator) vectorTest(s *scope, depth int) *node {
	i32 := g.scalar(kindI32)
	source := g.randomVectorType()
	if g.chance(50) {
		return g.vectorBuiltin(g.v128, i32, "any_true", g.vectorValue(s, source, depth-1))
	}
	if source.lane.isReal() {
		return nil
	}
	return g.vectorBuiltin(source, i32, "all_true", g.vectorValue(s, source, depth-1))
}

// vectorStatement stores a vector or one lane into memory.
func (g *generator) vectorStatement(s *scope) []*statement {
	dataType := g.randomVectorType()
	lane := dataType.lane
	if g.chance(60) {
		pointer, _ := g.pointer(s, lane, 16, false, false)
		if pointer == nil {
			return nil
		}
		return []*statement{{kind: statementCall, value: g.vectorBuiltin(dataType, nil, "store", pointer, g.vectorValue(s, dataType, 3))}}
	}
	pointer, _ := g.pointer(s, lane, lane.size, false, false)
	if pointer == nil {
		return nil
	}
	item := g.vectorBuiltin(dataType, nil, "store_lane", pointer, g.vectorValue(s, dataType, 3))
	item.lanes = []int{g.below(dataType.laneCount)}
	return []*statement{{kind: statementCall, value: item}}
}

// vectorAssignment completes an assignment whose target is a vector: the whole vector, with
// or without an operator, or one of its lanes.
func (g *generator) vectorAssignment(s *scope, item *statement) []*statement {
	dataType := item.target.nodeType
	lane := dataType.lane
	if g.chance(40) {
		item.target = g.laneNode(item.target, g.below(dataType.laneCount))
		register := item.target.nodeType
		if g.chance(50) {
			item.value = g.laneValue(s, dataType, 3)
			return []*statement{item}
		}
		operator := g.realOperator()
		if register.isInteger() {
			operator = g.integerOperator()
		}
		item.operator = operator + "="
		if operator == "/" || operator == "%" {
			item.value = g.divisor(s, register, 2)
			if isConstantExpression(item.value) {
				item.value = g.integerLiteral(register, uint64(g.between(1, 100)))
			}
		} else {
			item.value = g.laneValue(s, dataType, 3)
		}
		_ = lane
		return []*statement{item}
	}
	if g.chance(50) {
		item.value = g.vectorValue(s, dataType, 3)
		return []*statement{item}
	}
	operator := g.vectorOperator(dataType)
	item.operator = operator + "="
	if operator == "<<" || operator == ">>" {
		item.value = g.scalarValue(s, g.scalar(kindU32), 3)
	} else {
		item.value = g.vectorValue(s, dataType, 3)
	}
	return []*statement{item}
}

// observeVector folds a vector into the checksum: an integer vector as two 64-bit halves or
// lane by lane, a real vector lane by lane through the helpers that hide the bits of a NaN.
func (g *generator) observeVector(s *scope, value *node) []*statement {
	dataType := value.nodeType
	var found []*statement
	if !dataType.lane.isReal() && g.chance(70) {
		halves := g.vectorNamed("u64x2")
		for lane := 0; lane < 2; lane++ {
			bits := value
			if dataType != halves {
				bits = g.vectorBuiltin(halves, halves, "reinterpret", value)
			}
			found = append(found, g.observe(s, g.laneNode(bits, lane))...)
		}
		return found
	}
	for lane := 0; lane < dataType.laneCount; lane++ {
		found = append(found, g.observe(s, g.laneNode(value, lane))...)
	}
	return found
}

// laneAssignment prints an assignment to one lane of a vector.
func (printer *javascriptPrinter) laneAssignment(item *statement) string {
	target := item.target
	vector := target.operands[0]
	name := "'" + vector.nodeType.name + "'"
	lane := decimal(target.integer)
	operator := strings.TrimSuffix(item.operator, "=")
	value := printer.expression(item.value)
	read := printer.registerPlaceOrLoad(vector)
	text := "{ "
	if isMemoryPlace(vector) {
		text += "const place = " + printer.address(vector) + "; "
		read = "R.load(place, 'v128')"
	}
	if operator != "" {
		text += "const current = R.v_lane(" + name + ", " + read + ", " + lane + "); const value = " + value + "; "
		value = printer.combine(target.nodeType, operator, "current", "value")
	} else {
		text += "const value = " + value + "; "
		value = "value"
	}
	replaced := "R.v_replace(" + name + ", " + read + ", " + lane + ", " + value + ")"
	if isMemoryPlace(vector) {
		return text + "R.store(place, 'v128', " + replaced + "); }"
	}
	return text + printer.registerPlace(vector) + " = " + replaced + "; }"
}

func (printer *javascriptPrinter) registerPlaceOrLoad(item *node) string {
	if isMemoryPlace(item) {
		return ""
	}
	return printer.registerPlace(item)
}

func vectorOperatorCall(dataType *dataType, operator string, left string, right string) string {
	name := "'" + dataType.name + "'"
	if operator == "<<" || operator == ">>" {
		return "R.v_shift(" + name + ", '" + binaryName(operator) + "', " + left + ", " + right + ")"
	}
	return "R.v_binary(" + name + ", '" + binaryName(operator) + "', " + left + ", " + right + ")"
}
