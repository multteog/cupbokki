package bokki

import (
	"strconv"
	"strings"
)

// laneTypeNames lists the ten lane types.
var laneTypeNames = []string{"i8x16", "u8x16", "i16x8", "u16x8", "i32x4", "u32x4", "f32x4", "i64x2", "u64x2", "f64x2"}

func laneKind(name string) typeKind {
	return kindByName([]byte(name))
}

func laneCountOf(name string) int {
	return int(laneTable[laneKind(name)].count)
}

func elementNameOf(name string) string {
	return kindTable[laneTable[laneKind(name)].element].name
}

func laneValueNameOf(name string) string {
	return kindTable[laneTable[laneKind(name)].value].name
}

func maskNameOf(name string) string {
	return kindTable[laneTable[laneKind(name)].mask].name
}

func hasRealLanesNamed(name string) bool {
	return name[0] == 'f'
}

func isUnsignedNamed(name string) bool {
	return name[0] == 'u'
}

func laneBitsOf(name string) int {
	return 128 / laneCountOf(name)
}

func quoted(names []string) string {
	parts := make([]string, len(names))
	for index, name := range names {
		parts[index] = strconv.Quote(name)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// vectorScript is the JavaScript every vector test starts with. Vectors cannot be passed to
// JavaScript, so the tests hand them over in memory: put writes the lanes of a vector at an
// address and get reads them back. The addresses lie above the stack and the static data.
//
// samples gives vectors of a lane type that mix the edges of the range with random lanes; the
// random numbers come from a fixed seed, so every run tests the same values.
const vectorScript = `
const shapes = {
  i8x16: [Int8Array, 16], u8x16: [Uint8Array, 16], i16x8: [Int16Array, 8], u16x8: [Uint16Array, 8],
  i32x4: [Int32Array, 4], u32x4: [Uint32Array, 4], f32x4: [Float32Array, 4],
  i64x2: [BigInt64Array, 2], u64x2: [BigUint64Array, 2], f64x2: [Float64Array, 2],
};
const isReal = (type) => type[0] === 'f';
const isWide = (type) => type.endsWith('64x2') && !isReal(type);
const isSigned = (type) => type[0] === 'i';
const laneCount = (type) => shapes[type][1];
const laneBits = (type) => 128 / laneCount(type);
const maskOf = (type) => 'i' + type.slice(1);
const lanesAt = (type, address) => new shapes[type][0](exports.memory.buffer, address, shapes[type][1]);
const put = (type, address, lanes) => lanesAt(type, address).set(lanes);
const get = (type, address) => Array.from(lanesAt(type, address));
const wrap = (type, lanes) => Array.from(new shapes[type][0](lanes));
const A = 131072, B = 131088, C = 131104, OUT = 131120, SCRATCH = 131200;

let seed = 0x2545F491;
const random = () => { seed ^= seed << 13; seed ^= seed >>> 17; seed ^= seed << 5; seed >>>= 0; return seed; };
const edges = (type) => {
  if (type === 'f32x4') return [0, -0, 1, -1, 0.5, -2.5, 1.5, 2.5, 3.4028234663852886e38, -3.4028234663852886e38, 1e-45, Infinity, -Infinity, NaN, 16777216, 1e10, -1e10, 0.1];
  if (type === 'f64x2') return [0, -0, 1, -1, 0.5, -2.5, 1.5, 2.5, 1.7976931348623157e308, 5e-324, Infinity, -Infinity, NaN, 4294967296.5, -4294967296.5, 1e300, 0.1, 2147483648.75];
  const bits = BigInt(laneBits(type));
  const top = 1n << (bits - 1n);
  const list = [0n, 1n, 2n, 3n, 7n, top - 1n, top, top + 1n, (1n << bits) - 1n, (1n << bits) - 2n, top >> 1n, 0x55n, 0xAAn, 100n, 200n];
  return list.map((item) => isWide(type) ? (isSigned(type) ? BigInt.asIntN(64, item) : BigInt.asUintN(64, item)) : Number(BigInt.asIntN(64, item)));
};
const randomLane = (type) => {
  if (isReal(type)) return (random() / 4294967296 - 0.5) * [1, 1000, 1e9, 0.001][random() % 4];
  if (isWide(type)) return (BigInt(random()) << 32n) | BigInt(random());
  return random();
};
const sample = (type, round) => {
  const list = edges(type);
  const lanes = [];
  for (let lane = 0; lane < laneCount(type); lane++) {
    lanes.push(random() % 3 === 0 ? randomLane(type) : list[(round * 7 + lane * 3 + random()) % list.length]);
  }
  return wrap(type, lanes);
};
const same = (found, wanted, message) => assert.deepStrictEqual(found, wanted, message + ': found ' + String(found) + ', wanted ' + String(wanted));
const ROUNDS = 24;
`
