package bokki

import (
	"strings"
	"testing"
)

var castTypes = []string{"i32", "u32", "i64", "u64", "f32", "f64"}

var castConstants = map[string][]string{
	"i32": {"0", "1", "-1", "2147483647", "-2147483648", "16777217", "-123456789"},
	"u32": {"0", "1", "4294967295", "2147483648", "16777217", "3000000000"},
	"i64": {"0", "-1", "9223372036854775807", "-9223372036854775808", "4294967296", "1311768467463790321", "-36028797018963969"},
	"u64": {"0", "18446744073709551615", "9223372036854775808", "4294967295", "1311768467463790321", "18446744073709549568"},
	"f32": {"0.0", "1.5", "-1.5", "3.99", "-3.99", "2147483648.0", "-2147483904.0", "4294967296.0", "1.0e20", "-1.0e20", "0.1", "16777216.0"},
	"f64": {"0.0", "1.5", "-1.5", "3.99", "-3.99", "2147483647.5", "-2147483648.9", "4294967295.9", "1.0e20", "-1.0e20", "0.1", "9007199254740993.0", "1.0e300", "3.5e38"},
}

const castReference = `
const isReal = (type) => type[0] === 'f';
const widthOf = (type) => Number(type.slice(1));
const toF32 = (value) => {
  const negative = value < 0n;
  const magnitude = negative ? -value : value;
  const bits = magnitude.toString(2).length;
  if (bits <= 24) return Number(value);
  const shift = BigInt(bits - 24);
  let top = magnitude >> shift;
  const rest = magnitude & ((1n << shift) - 1n);
  const half = 1n << (shift - 1n);
  if (rest > half || (rest === half && (top & 1n))) top += 1n;
  const result = Number(top) * 2 ** Number(shift);
  return negative ? -result : result;
};
const normalize = (type, value) => {
  if (type === 'f32') return Math.fround(value);
  if (type === 'f64') return value;
  return type[0] === 'i' ? BigInt.asIntN(widthOf(type), BigInt(value)) : BigInt.asUintN(widthOf(type), BigInt(value));
};
const pass = (type, value) => {
  if (isReal(type)) return value;
  return widthOf(type) === 32 ? Number(BigInt.asIntN(32, value)) : BigInt.asIntN(64, value);
};
const convert = (from, to, value) => {
  if (!isReal(from) && !isReal(to)) return normalize(to, value);
  if (!isReal(from)) return to === 'f32' ? toF32(value) : Number(value);
  if (isReal(to)) return normalize(to, value);
  if (value !== value) return 0n;
  const width = BigInt(widthOf(to));
  const lowest = to[0] === 'i' ? -(1n << (width - 1n)) : 0n;
  const highest = to[0] === 'i' ? (1n << (width - 1n)) - 1n : (1n << width) - 1n;
  if (value === Infinity) return highest;
  if (value === -Infinity) return lowest;
  const whole = BigInt(Math.trunc(value));
  return whole < lowest ? lowest : whole > highest ? highest : whole;
};
const same = (found, wanted, message) => assert.ok(Object.is(found, wanted), message + ': found ' + found + ', wanted ' + wanted);
`

// Every pair of the six numeric types, converted at run time and folded at compile time.
func TestCastPairs(test *testing.T) {
	test.Parallel()
	var source strings.Builder
	var folded strings.Builder
	for _, from := range castTypes {
		for _, to := range castTypes {
			source.WriteString("export " + to + " " + from + "_" + to + "(" + from + " a) { return cast(" + to + ", a); }\n")
			for index, constant := range castConstants[from] {
				name := "c_" + from + "_" + to + "_" + unsignedText(uint64(index))
				source.WriteString("const " + from + " V_" + name + " = " + constant + ";\n")
				source.WriteString("export " + to + " " + name + "() { return cast(" + to + ", V_" + name + "); }\n")
				literal := constant
				if from[0] != 'f' {
					literal += "n"
				}
				folded.WriteString("['" + name + "','" + from + "','" + to + "'," + literal + "],")
			}
		}
	}
	source.WriteString(`
export f32 literalToReal() { return cast(f32, 3); }
export u32 literalRealToInteger() { return cast(u32, 3.99); }
export i64 literalWide() { return cast(i64, -5); }
export u32 same(u32 a) { return cast(u32, a); }
struct Pair { u32 first; u32 second; }
export u32 pointerToNumber(Pair* p) { return cast(u32, p); }
export Pair* numberToPointer(u32 a) { return cast(Pair*, a); }
export u8* pointerToPointer(Pair* p) { return cast(u8*, p) + 1; }
export f32* literalPointer() { return cast(f32*, 4096) + 1; }
export u8* nullPointer() { return cast(u8*, null); }
`)
	runProgram(test, source.String(), castReference+`
const integers = [0n, 1n, -1n, 2n, 127n, 128n, 255n, 65535n, 16777217n, 2147483647n, -2147483648n, 2147483648n, 4294967295n, 4294967296n,
  9223372036854775807n, -9223372036854775808n, 1311768467463790321n, -36028797018963969n, 18446744073709549568n, 9007199254740993n];
const reals = [0, -0, 0.5, -0.5, 1.5, -1.5, 3.99, -3.99, 255.9, 2147483647, 2147483648, -2147483648, -2147483649, 4294967295, 4294967296,
  9223372036854775807, 1.8446744073709552e19, 1e20, -1e20, 1e300, -1e300, Infinity, -Infinity, NaN, 0.1, 16777217, 3.5e38];
const types = ['i32', 'u32', 'i64', 'u64', 'f32', 'f64'];
let checked = 0;
for (const from of types) for (const to of types) {
  const samples = isReal(from) ? reals : integers;
  for (const sample of samples) {
    const value = normalize(from, sample);
    const found = exports[from + '_' + to](pass(from, value));
    const wanted = convert(from, to, value);
    if (isReal(to)) same(found, wanted, from + ' to ' + to + ' of ' + value);
    else assert.strictEqual(normalize(to, found), wanted, from + ' to ' + to + ' of ' + value);
    checked++;
  }
}
for (const [name, from, to, literal] of [`+folded.String()+`]) {
  const value = normalize(from, literal);
  const found = exports[name]();
  const wanted = convert(from, to, value);
  if (isReal(to)) same(found, wanted, name + ' of ' + value);
  else assert.strictEqual(normalize(to, found), wanted, name + ' of ' + value);
  assert.ok(Object.is(found, exports[from + '_' + to](pass(from, value))), name + ' folded and computed differ');
  checked++;
}
assert.strictEqual(exports.literalToReal(), 3);
assert.strictEqual(exports.literalRealToInteger(), 3);
assert.strictEqual(exports.literalWide(), -5n);
assert.strictEqual(exports.same(7), 7);
assert.strictEqual(exports.pointerToNumber(1234), 1234);
assert.strictEqual(exports.numberToPointer(-8) >>> 0, 0xFFFFFFF8);
assert.strictEqual(exports.pointerToPointer(100), 101);
assert.strictEqual(exports.literalPointer(), 4100);
assert.strictEqual(exports.nullPointer(), 0);
console.log(checked);
`)
}

func TestVectorStoreConversions(t *testing.T) {
	const source = `
 export void pack(u32* d,f32* s,u32 n,f32 hi){
  u32 i=0;while(i<n){d[i]=cast(u32,f32.min(f32.max(s[i],0.0),hi));i+=1;}
 }
 export void keep(u32* d,f32* s,u32 n){
  u32 i=0;while(i<n){d[i]=cast(u32,f32.max(s[i],0.0)+4.0);i+=1;}
 }
 export void signedPack(i32* d,f32* s,u32 n){
  u32 i=0;while(i<n){d[i]=cast(i32,s[i]);i+=1;}
 }
 export void unpack(f32* d,u32* s,u32 n){
  u32 i=0;while(i<n){d[i]=cast(f32,s[i]);i+=1;}
 }
 export void signedUnpack(f32* d,i32* s,u32 n){
  u32 i=0;while(i<n){d[i]=cast(f32,s[i]);i+=1;}
 }
 `
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	if strings.Contains(code["pack"], "f32x4.max") || !strings.Contains(code["keep"], "f32x4.max") {
		t.Fatal("unexpected zero clamp elimination")
	}
	for name, op := range map[string]string{"pack": "i32x4.trunc_sat_f32x4_u", "signedPack": "i32x4.trunc_sat_f32x4_s", "unpack": "f32x4.convert_i32x4_u", "signedUnpack": "f32x4.convert_i32x4_s"} {
		if !strings.Contains(code[name], op) {
			t.Errorf("%s: %s", name, code[name])
		}
	}
	runProgramWith(t, source, opts, "", `
const mem=exports.memory.buffer;
const f=new Float32Array(mem,1024,20), u=new Uint32Array(mem,1024,20);
const d=new Uint32Array(mem,2048,20),out=new Float32Array(mem,2048,20);
for(const n of [0,1,3,4,5,8,11,16,17]){
 f.set([NaN,Infinity,-Infinity,0,-0,7.75,-1.25,2**31,2**32,-(2**31),1e20,-1e20,2**24+2,-6.5,0.9,22.5,-15.2]);
 for(const hi of [NaN,-1,13.5,Infinity]){
  exports.pack(2048,1024,n,hi);
  for(let i=0;i<n;i++)assert.equal(d[i],Math.min(4294967295,Math.max(0,Math.min(f[i],hi)))>>>0);
 }
 exports.keep(2048,1024,n);
 for(let i=0;i<n;i++)assert.equal(d[i],Math.min(4294967295,Math.fround(Math.max(0,f[i])+4))>>>0);
 exports.signedPack(2048,1024,n);
 for(let i=0;i<n;i++)assert.equal(d[i]|0,Math.max(-2147483648,Math.min(2147483647,f[i]))|0);
 exports.unpack(2048,1024,n);
 for(let i=0;i<n;i++)assert.equal(out[i],Math.fround(u[i]));
 exports.signedUnpack(2048,1024,n);
 for(let i=0;i<n;i++)assert.equal(out[i],Math.fround(u[i]|0));
}
u[0]=12;
exports.unpack(1028,1024,16);
for(let i=1;i<=16;i++)assert.equal(f[i],Math.fround(u[i-1]));
const end=mem.byteLength;
new Float32Array(mem,end-12,3).set([3.2,-5.25,7.5]);
d.fill(99);
assert.throws(()=>exports.signedPack(2048,end-12,8),WebAssembly.RuntimeError);
assert.deepEqual([...d.slice(0,4)],[3,(-5)>>>0,7,99]);
`)
}

func TestUnsignedSaturatingClamp(t *testing.T) {
	const source = `
export u32 cell(f32 x, f32 hi){return cast(u32,f32.min(f32.max(x,0.0),hi));}
export u64 wide(f64 x, f64 hi){return cast(u64,f64.min(f64.max(x,-0.0),hi));}
export u32 loaded(f64* x){return cast(u32,f64.max(*x,0.0));}
export u64 widen(f32 x){return cast(u64,f32.max(x,0.0));}
export i32 signedCell(f32 x){return cast(i32,f32.max(x,0.0));}
export u32 shifted(f32 x){return cast(u32,f32.max(x,0.0)+7.0);}
export u32 floorCell(f32 x){return cast(u32,f32.max(x,2.0));}
`
	opts := Options{OptimizeLoops: true, MemoryPages: testMemoryPages}
	code := listingsOf(t, source, opts)
	for _, name := range []string{"cell", "wide", "loaded", "widen"} {
		if strings.Contains(code[name], ".max") {
			t.Errorf("redundant clamp in %s: %s", name, code[name])
		}
	}
	for _, name := range []string{"signedCell", "shifted", "floorCell"} {
		if !strings.Contains(code[name], ".max") {
			t.Errorf("missing clamp in %s: %s", name, code[name])
		}
	}
	runProgramWith(t, source, opts, "", `
const values=[-Infinity,-5,-0,0,0.75,7.5,2**32,2**64,Infinity,NaN];
function sat(x,bits) {
 if(!(x>0))return 0n;
 if(x>=2**bits)return (1n<<BigInt(bits))-1n;
 return BigInt(Math.trunc(x));
}
for(const x of values){
 for(const hi of values){
  const y=Math.min(Math.max(Math.fround(x),0),Math.fround(hi));
  assert.equal(exports.cell(x,hi)>>>0,Number(sat(y,32)));
  assert.equal(BigInt.asUintN(64,exports.wide(x,hi)),sat(Math.min(Math.max(x,0),hi),64));
 }
 assert.equal(BigInt.asUintN(64,exports.widen(x)),sat(Math.fround(x),64));
 new Float64Array(exports.memory.buffer,1024,1)[0]=x;
 assert.equal(exports.loaded(1024)>>>0,Number(sat(x,32)));
}
assert.throws(()=>exports.loaded(exports.memory.buffer.byteLength-4),WebAssembly.RuntimeError);
assert.equal(exports.signedCell(-3),0);
assert.equal(exports.shifted(-3),7);
assert.equal(exports.floorCell(-3),2);
`)
}
