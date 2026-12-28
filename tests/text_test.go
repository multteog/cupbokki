package tests

import "testing"

const textProgram = `
import text "text.bokki";
export u8* heapStart() { return memory.heap(); }
export i32 equal(u8[] left, u8[] right) { return text.equal(left, right); }
export i32 compare(u8[] left, u8[] right) { return text.compare(left, right); }
export i32 startsWith(u8[] source, u8[] prefix) { return text.startsWith(source, prefix); }
export i32 endsWith(u8[] source, u8[] suffix) { return text.endsWith(source, suffix); }
export i32 find(u8[] source, u8[] pattern) { return text.find(source, pattern); }
export i32 findLast(u8[] source, u8[] pattern) { return text.findLast(source, pattern); }
export i32 findByte(u8[] source, u32 value) { return text.findByte(source, value); }
export text.ParsedInteger parseInteger(u8[] source) { return text.parseInteger(source); }
export text.ParsedUnsigned parseUnsigned(u8[] source) { return text.parseUnsigned(source); }
export text.ParsedReal parseReal(u8[] source) { return text.parseReal(source); }
export u8[] formatInteger(i64 value, u8[] buffer) { return text.formatInteger(value, buffer); }
export u8[] formatUnsigned(u64 value, u8[] buffer) { return text.formatUnsigned(value, buffer); }
export u8[] formatReal(f64 value, u8[] buffer) { return text.formatReal(value, buffer); }
export u8[] formatReal32(f32 value, u8[] buffer) { return text.formatReal32(value, buffer); }
export u8[] literal() { return "안녕, wasm"; }
export i32 literalStartsWith(u8[] prefix) { return text.startsWith("안녕, wasm", prefix); }
`

// textAccess is JavaScript that puts strings into the memory of the module and reads slices back.
const textAccess = `
const firstAddress = (exports.heapStart() >>> 0) + 64;
const secondAddress = firstAddress + 8192;
const outputAddress = secondAddress + 8192;
const memoryBytes = () => new Uint8Array(exports.memory.buffer);
const encoder = new TextEncoder();
const decoder = new TextDecoder();
const place = (content, address) => {
  const encoded = typeof content === 'string' ? encoder.encode(content) : content;
  memoryBytes().set(encoded, address);
  return [address, encoded.length];
};
const withTwo = (name, left, right) => exports[name](...place(left, firstAddress), ...place(right, secondAddress));
const withOne = (name, content) => exports[name](...place(content, firstAddress));
const textOf = ([address, length]) => decoder.decode(memoryBytes().subarray(address >>> 0, (address >>> 0) + length));
const formatted = (name, value, capacity = 64) => textOf(exports[name](value, outputAddress, capacity));
`

func TestTextComparisonAndSearch(test *testing.T) {
	test.Parallel()
	runProgram(test, textProgram, sampling+textAccess+`
const pieces = ['a', 'b', 'ab', 'é', '한', '😀', '', 'aaa', 'x', '\u0000', 'ba', 'abcdefgh', 'abcdefgi'];
const randomText = () => { let joined = ''; const count = below(7); for (let index = 0; index < count; index += 1) joined += pieces[below(pieces.length)]; return joined; };
for (let round = 0; round < 30000; round += 1) {
  const left = randomText();
  const right = round % 5 === 0 ? left : randomText();
  const leftBytes = Buffer.from(left);
  const rightBytes = Buffer.from(right);
  const label = JSON.stringify([left, right]);
  assert.strictEqual(withTwo('equal', left, right), left === right ? 1 : 0, 'equal ' + label);
  assert.strictEqual(withTwo('compare', left, right), Math.sign(Buffer.compare(leftBytes, rightBytes)), 'compare ' + label);
  assert.strictEqual(withTwo('startsWith', left, right), leftBytes.subarray(0, rightBytes.length).equals(rightBytes) ? 1 : 0, 'startsWith ' + label);
  assert.strictEqual(withTwo('endsWith', left, right), rightBytes.length <= leftBytes.length && leftBytes.subarray(leftBytes.length - rightBytes.length).equals(rightBytes) ? 1 : 0, 'endsWith ' + label);
  assert.strictEqual(withTwo('find', left, right), leftBytes.indexOf(rightBytes), 'find ' + label);
  assert.strictEqual(withTwo('findLast', left, right), leftBytes.lastIndexOf(rightBytes), 'findLast ' + label);
  const byte = below(256);
  assert.strictEqual(exports.findByte(...place(left, firstAddress), byte), leftBytes.indexOf(byte), 'findByte ' + label + ' ' + byte);
}
assert.strictEqual(withTwo('compare', 'é', 'z'), 1, 'the order of bytes is the order of code points');
assert.strictEqual(withTwo('compare', '😀', '한'), [...'😀'][0].codePointAt(0) > '한'.codePointAt(0) ? 1 : -1);
assert.strictEqual(withTwo('compare', 'ab', 'abc'), -1, 'a prefix comes first');
assert.strictEqual(withTwo('find', '한국어 텍스트', '텍'), Buffer.from('한국어 ').length, 'positions count bytes');
for (const [left, right] of [['', ''], ['', 'a'], ['a', '']]) {
  assert.strictEqual(withTwo('equal', left, right), left === right ? 1 : 0);
  assert.strictEqual(withTwo('find', left, right), left.indexOf(right));
  assert.strictEqual(withTwo('findLast', left, right), left.lastIndexOf(right));
  assert.strictEqual(withTwo('startsWith', left, right), left.startsWith(right) ? 1 : 0);
  assert.strictEqual(withTwo('endsWith', left, right), left.endsWith(right) ? 1 : 0);
}
for (let length = 0; length < 40; length += 1) {
  const long = 'q'.repeat(length);
  assert.strictEqual(withTwo('equal', long, long), 1);
  for (let position = 0; position < length; position += 1) {
    const changed = long.slice(0, position) + 'r' + long.slice(position + 1);
    assert.strictEqual(withTwo('equal', long, changed), 0, 'a difference at byte ' + position + ' of ' + length);
    assert.strictEqual(withTwo('compare', long, changed), -1);
    assert.strictEqual(withTwo('find', changed, 'r'), position);
  }
}
const long = 'x'.repeat(5000) + 'needle' + 'y'.repeat(100);
assert.strictEqual(withTwo('find', long, 'needle'), 5000);
assert.strictEqual(withTwo('findLast', long + 'needle', 'needle'), 5106);
assert.strictEqual(withTwo('find', long, 'needles'), -1);
assert.strictEqual(textOf(exports.literal()), '안녕, wasm');
assert.strictEqual(withOne('literalStartsWith', '안녕'), 1);
assert.strictEqual(withOne('literalStartsWith', '안영'), 0);
`)
}

func TestTextIntegers(test *testing.T) {
	test.Parallel()
	runProgram(test, textProgram, sampling+textAccess+`
const integers = [0n, 1n, -1n, 9n, 10n, -10n, 99n, 100n, 123456789n, 2n ** 63n - 1n, -(2n ** 63n), 2n ** 31n, -(2n ** 31n), 2n ** 32n];
for (let round = 0; round < 20000; round += 1) integers.push(BigInt.asIntN(64, nextBits()) >> BigInt(below(64)));
for (const value of integers) {
  const written = value.toString();
  const unsigned = BigInt.asUintN(64, value);
  assert.strictEqual(formatted('formatInteger', value), written);
  assert.strictEqual(formatted('formatUnsigned', unsigned), unsigned.toString());
  assert.deepStrictEqual(withOne('parseInteger', written), [value, written.length]);
  assert.deepStrictEqual(withOne('parseUnsigned', unsigned.toString()), [value, unsigned.toString().length]);
}
const nothing = [0n, 0];
assert.deepStrictEqual(withOne('parseInteger', '9223372036854775807'), [2n ** 63n - 1n, 19]);
assert.deepStrictEqual(withOne('parseInteger', '9223372036854775808'), nothing, 'one more than the largest i64');
assert.deepStrictEqual(withOne('parseInteger', '-9223372036854775809'), nothing, 'one less than the smallest i64');
assert.deepStrictEqual(withOne('parseInteger', '99999999999999999999999'), nothing);
assert.deepStrictEqual(withOne('parseUnsigned', '18446744073709551615'), [-1n, 20]);
assert.deepStrictEqual(withOne('parseUnsigned', '18446744073709551616'), nothing, 'one more than the largest u64');
assert.deepStrictEqual(withOne('parseInteger', '+42abc'), [42n, 3], 'reading stops at the first byte that is not a digit');
assert.deepStrictEqual(withOne('parseInteger', '-17 '), [-17n, 3]);
assert.deepStrictEqual(withOne('parseInteger', '007'), [7n, 3]);
assert.deepStrictEqual(withOne('parseInteger', '-0'), [0n, 2]);
for (const written of ['', '-', '+', ' 1', 'x', '--1', '+-1', '٣']) assert.deepStrictEqual(withOne('parseInteger', written), nothing, JSON.stringify(written));
for (const written of ['', '-5', '+5', ' 1', 'x']) assert.deepStrictEqual(withOne('parseUnsigned', written), nothing, JSON.stringify(written));
assert.deepStrictEqual(exports.formatInteger(-123n, outputAddress, 3), [outputAddress | 0, 0], 'a buffer that is too short gives an empty slice');
assert.strictEqual(textOf(exports.formatInteger(-123n, outputAddress, 4)), '-123');
assert.deepStrictEqual(exports.formatUnsigned(0n, outputAddress, 0), [outputAddress | 0, 0]);
assert.strictEqual(textOf(exports.formatUnsigned(0n, outputAddress, 1)), '0');
assert.strictEqual(textOf(exports.formatInteger(-(2n ** 63n), outputAddress, 20)), '-9223372036854775808');
assert.strictEqual(textOf(exports.formatUnsigned(BigInt.asIntN(64, 2n ** 64n - 1n), outputAddress, 20)), '18446744073709551615');
`)
}

// formatReal writes exactly what JavaScript writes for a number.
func TestTextFormatReal(test *testing.T) {
	test.Parallel()
	runProgram(test, textProgram, sampling+textAccess+`
const chosen = [0, -0, 1, -1, 0.1, 0.5, 1.5, 123456789, 1e21, 1e22, 1e-6, 1e-7, 123456789012345680000, 1234567890123456800000, 1.2345e-5, 5e-324, 1.5e-323, 2.2250738585072014e-308,
  2.225073858507201e-308, 1.7976931348623157e308, NaN, Infinity, -Infinity, 9007199254740993, 4.35, 0.3, 2 ** 52, 2 ** 53, 2 ** -1022, 2 ** 1023, 1 / 3, 100, 1e5, 123.456,
  0.000001234, 2 ** 60, 1e23, 8.41e21, 9.5e-7, 1e300, 1.0000000000000002, 0.30000000000000004, 5e-7, 999999999999999900000, 1e-5, 0.1 + 0.2, 1e100, 2e-100, -2.5e-9, 4.9e-324];
for (const value of chosen) assert.strictEqual(formatted('formatReal', value), String(value), 'formatReal of ' + value);
let longest = 0;
const checkReal = (value) => {
  const written = formatted('formatReal', value);
  if (written !== String(value)) assert.fail('formatReal of ' + String(value) + ' is ' + written);
  longest = Math.max(longest, written.length);
};
for (let round = 0; round < 100000; round += 1) checkReal(randomDouble());
for (let round = 0; round < 30000; round += 1) checkReal((below(2000000) - 1000000) / 10 ** below(9));
for (let round = 0; round < 30000; round += 1) checkReal(eitherSign() * magnitudeBetween(1e-9, 1e24));
for (let exponent = 0; exponent < 2047; exponent += 1) {
  checkReal(doubleOfBits(BigInt(exponent) << 52n));
  checkReal(doubleOfBits((BigInt(exponent) << 52n) | 1n));
  checkReal(doubleOfBits((BigInt(exponent) << 52n) | 0xFFFFFFFFFFFFFn));
}
for (let power = -330; power <= 310; power += 1) checkReal(Number('1e' + power));
assert.ok(longest <= 25, 'the longest text has ' + longest + ' bytes');
assert.deepStrictEqual(exports.formatReal(0.1, outputAddress, 2), [outputAddress | 0, 0], 'a buffer that is too short gives an empty slice');
assert.strictEqual(textOf(exports.formatReal(0.1, outputAddress, 3)), '0.1');
assert.deepStrictEqual(exports.formatReal(-Infinity, outputAddress, 8), [outputAddress | 0, 0]);
assert.strictEqual(textOf(exports.formatReal(-Infinity, outputAddress, 9)), '-Infinity');
assert.strictEqual(textOf(exports.formatReal(-1.2345678901234567e-300, outputAddress, 24)), String(-1.2345678901234567e-300));
assert.strictEqual(textOf(exports.formatReal(-0.0000012345678901234567, outputAddress, 25)), '-0.0000012345678901234567');
console.log('formatReal: the longest text has ' + longest + ' bytes');
`)
}

// formatReal32 writes the shortest decimal that reads back as the same f32 and, among those, the
// one closest to the number; at an exact tie either neighbor is accepted.
func TestTextFormatReal32(test *testing.T) {
	test.Parallel()
	runProgram(test, textProgram, sampling+textAccess+`
const shortestDecimals = (value) => {
  const [mantissa, exponent] = Math.abs(value).toExponential(40).split('e');
  const digits = mantissa.replace('.', '');
  for (let precision = 1; precision <= 9; precision += 1) {
    const lower = BigInt(digits.slice(0, precision));
    const found = [];
    for (const candidate of [lower, lower + 1n]) {
      const written = (value < 0 ? '-' : '') + candidate + 'e' + (Number(exponent) - precision + 1);
      if (Math.fround(Number(written)) === value) found.push(Number(written));
    }
    if (found.length === 0) continue;
    const closest = Math.min(...found.map((decimal) => Math.abs(decimal - value)));
    return found.filter((decimal) => Math.abs(decimal - value) <= closest * (1 + 1e-6)).map(String);
  }
  throw new Error('no decimal with 9 digits reads back as ' + value);
};
let longest = 0;
const checkSingle = (value) => {
  const written = formatted('formatReal32', value);
  longest = Math.max(longest, written.length);
  if (!Number.isFinite(value) || value === 0) { assert.strictEqual(written, String(value)); return; }
  const wanted = shortestDecimals(value);
  if (!wanted.includes(written)) assert.fail('formatReal32 of ' + value + ' is ' + written + ', wanted ' + wanted.join(' or '));
};
for (const value of [0, -0, NaN, Infinity, -Infinity, 0.1, 0.3, 1, -1, 16777216, 16777217, 3.4028234663852886e38, 1.401298464324817e-45, 1.1754943508222875e-38, 0.5, 1e10, 1e-5, 1e21, 1e22, 1e-7, 1 / 3, 123.456]) checkSingle(Math.fround(value));
for (let round = 0; round < 100000; round += 1) checkSingle(randomSingle());
for (let round = 0; round < 30000; round += 1) checkSingle(Math.fround(eitherSign() * magnitudeBetween(1e-9, 1e24)));
for (let exponent = 0; exponent < 255; exponent += 1) {
  checkSingle(singleOfBits(exponent << 23));
  checkSingle(singleOfBits((exponent << 23) | 1));
  checkSingle(singleOfBits((exponent << 23) | 0x7FFFFF));
}
assert.strictEqual(formatted('formatReal32', Math.fround(0.1)), '0.1');
assert.strictEqual(formatted('formatReal32', Math.fround(16777216)), '16777216');
assert.strictEqual(formatted('formatReal32', Math.fround(3.4028234663852886e38)), '3.4028235e+38');
assert.strictEqual(formatted('formatReal32', Math.fround(1.401298464324817e-45)), '1e-45');
assert.ok(longest <= 22, 'the longest text has ' + longest + ' bytes');
console.log('formatReal32: the longest text has ' + longest + ' bytes');
`)
}

// parseReal reads what JavaScript's parseFloat reads (without leading white space) and gives the
// same number, which is the f64 closest to the decimal that was written.
func TestTextParseReal(test *testing.T) {
	test.Parallel()
	runProgram(test, textProgram, sampling+textAccess+`
const acceptedLength = (written) => { const match = /^[+-]?(Infinity|(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?)/.exec(written); return match ? match[0].length : 0; };
const checkParse = (written) => {
  const [value, length] = withOne('parseReal', written);
  const label = written.length > 60 ? written.slice(0, 60) + '... (' + written.length + ' bytes)' : JSON.stringify(written);
  assert.strictEqual(length, acceptedLength(written), 'the length parseReal reads of ' + label);
  if (length !== 0 && !Object.is(value, parseFloat(written))) assert.fail('parseReal of ' + label + ' is ' + value + ', wanted ' + parseFloat(written));
  if (length === 0) same(value, 0, 'the value when nothing is read');
};
const smallestNormal = '2.225073858507201136057409796709131975934819546351645648023426109724822222021076945516529523908135087914149158913039621106870086438694594645527657207407820621743379988141063267329253552286881372149012981122451451889849057222307285255133155755015914397476397983411801999323962548289017107081850690630666655994938275772572015763062690663332647565300009245888316433037779791869612049497390377829704905051080609940730262937128958950003583799967207254304360284078895771796150945516748243471030702609144621572289880258182545180325707018860872113128079512233426288368622321503775666622503982534335974568884423900265498198385487948292206894721689831099698365846814022854243330660339850886445804001034933970427567186443383770486037861622771738545623065874679014086723327636718751234567890123456789012345678901234567890e-308';
const largestBoundary = '179769313486231580793728971405303415079934132710037826936173778980444968292764750946649017977587207096330286416692887910946555547851940402630657488671505820681908902000708383676273854845817711531764475730270069855571366959622842914819860834936475292719074168444365510704342711559699508093042880177904174497791';
for (const written of ['0', '-0', '1', '+1', '-1.5', '.5', '5.', '1e5', '1E5', '1e+5', '1e-5', '1.e5', '.e5', 'e5', '', '-', '+', '.', '-.', '1e', '1e+', '1e-', '1x', '0x10', ' 1', 'Infinity', '-Infinity',
  '+Infinity', 'Infinit', 'infinity', 'Infinityx', '1.7976931348623157e308', '1.7976931348623158e308', '1.7976931348623159e308', '1.8e308', '2e308', '5e-324', '2.4703282292062327e-324',
  '2.4703282292062328e-324', '2.47e-324', '2.48e-324', '1e-400', '1e400', '-1e400', '-1e-400', '0.1', '0.30000000000000004', '9007199254740993', '9007199254740992.5', '9007199254740993.0000000000000000000001',
  '9007199254740993.0000000000000000000000', '123456789012345678901234567890', '0.000000000000000000000000000000000000001', '1e22', '1e23', '8.5e22', '4.35', '2.2250738585072011e-308',
  '2.2250738585072012e-308', '2.2250738585072014e-308', '1.5e', '00012.5000', '0.0e99999999999', '0e-99999999999', '1e99999999999999999999', '1e-99999999999999999999', '12.34.56', '1ee5', '-.5e-3xyz',
  '1.2e3.4', '3.14159265358979323846264338327950288419716939937510', '0.000001', '100000000000000000000000', '1e0', '1e-0', '6.0221409e+23', '-0.0', '-0e5', '.0', '0.', '1.0000000000000000000000000000000000000000000000001',
  '4.9406564584124654e-324', '4.9406564584124653e-325', '7.4109846876186981626485318930233205854758970392148714663837852375101326090531312779794975454245398856969484704316857659638998506553390969459816219401617281718945106978546710679176872575177347315553307795408549809608457500958111373034747658096871009590975442271004757307809711118935784838675653998783503015228055934046593739791790738723868299395818481660169122019456499931289798411362062484498678713572180352209017023903285791732520220528974020802906854021606612375549983402671300035812486479041385743401875520901590172592547146296175134159774938718574737870961645638908718119841271673056017045493004705269590165763776884908267986972573366521765567941072508764337560846003984904972149117463085539556354188641513168478436313080237596295773983001708984374999e-324',
  smallestNormal, largestBoundary, largestBoundary + '.9999999999999999999999999999999999999999', largestBoundary.slice(0, -1) + '2', largestBoundary.slice(0, -1) + '2.0000001']) checkParse(written);
const notNumber = withOne('parseReal', 'NaN');
assert.ok(Number.isNaN(notNumber[0]) && notNumber[1] === 3, 'NaN is read');
assert.deepStrictEqual(withOne('parseReal', '-Infinity and beyond'), [-Infinity, 9]);
for (let round = 0; round < 100000; round += 1) {
  const value = randomDouble();
  if (Number.isNaN(value)) continue;
  let written = String(value);
  const style = below(5);
  if (style === 1) written = value.toExponential(below(40));
  if (style === 2) written = value.toPrecision(1 + below(60));
  if (style === 3 && Math.abs(value) < 1e21) written = value.toFixed(below(40));
  if (style === 4) written = written.replace('e', 'E');
  checkParse(written);
}
for (let round = 0; round < 30000; round += 1) {
  const digits = 1 + below(25);
  let written = eitherSign() < 0 ? '-' : '';
  for (let index = 0; index < digits; index += 1) written += below(10);
  const point = below(digits + 2);
  if (point <= digits) written = written.slice(0, written.length - point) + '.' + written.slice(written.length - point);
  if (below(2) === 0) written += 'e' + (below(700) - 350);
  checkParse(written);
}
// The decimal exactly between two neighboring numbers, and decimals a little beside it.
const exactHalfway = (value) => {
  const bits = bitsOfDouble(value);
  const biased = Number((bits >> 52n) & 0x7FFn);
  const significand = biased === 0 ? bits & 0xFFFFFFFFFFFFFn : (bits & 0xFFFFFFFFFFFFFn) | (1n << 52n);
  const exponent = (biased === 0 ? -1074 : biased - 1075) - 1;
  const doubled = significand * 2n + 1n;
  if (exponent >= 0) return (doubled << BigInt(exponent)).toString();
  const scaled = (doubled * 5n ** BigInt(-exponent)).toString().padStart(1 - exponent, '0');
  return scaled.slice(0, scaled.length + exponent) + '.' + scaled.slice(scaled.length + exponent);
};
for (let round = 0; round < 3000; round += 1) {
  let value = Math.abs(randomDouble());
  if (round % 3 === 0) value = doubleOfBits(BigInt(1 + below(1 << 30)));
  if (round % 3 === 1) value = doubleOfBits((BigInt(below(2046)) << 52n) | (nextBits() & 0xFFFFFFFFFFFFFn));
  if (!Number.isFinite(value) || value === 0) continue;
  const halfway = exactHalfway(value);
  const lastDigit = Number(halfway[halfway.length - 1]);
  const justBelow = lastDigit === 0 ? halfway : halfway.slice(0, -1) + (lastDigit - 1);
  for (const written of [halfway, halfway + '1', halfway + '0000000000000000000000001', justBelow, halfway.slice(0, -1), '-' + halfway]) checkParse(written);
}
`)
}
