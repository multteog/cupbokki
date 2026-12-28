package tests

import "testing"

const textMoreProgram = `
import text "text.bokki";
export u8* heapStart() { return memory.heap(); }
export text.ParsedReal parseReal(u8[] source) { return text.parseReal(source); }
export text.ParsedReal32 parseReal32(u8[] source) { return text.parseReal32(source); }
export u8[] formatReal32(f32 value, u8[] buffer) { return text.formatReal32(value, buffer); }
export u8[] copy(u8[] source, u8[] buffer) { return text.copy(source, buffer); }
export u8[] concatenate(u8[] left, u8[] right, u8[] buffer) { return text.concatenate(left, right, buffer); }
export u32 zeroTerminatedLength(u8* pointer) { return text.zeroTerminatedLength(pointer); }
export u8[] fromZeroTerminated(u8* pointer) { return text.fromZeroTerminated(pointer); }
export u8* toZeroTerminated(u8[] source, u8[] buffer) { return text.toZeroTerminated(source, buffer); }
export i32 isDigit(u32 character) { return text.isDigit(character); }
export i32 isLetter(u32 character) { return text.isLetter(character); }
export i32 isWhiteSpace(u32 character) { return text.isWhiteSpace(character); }
export u8[] toLowerCase(u8[] source, u8[] buffer) { return text.toLowerCase(source, buffer); }
export u8[] toUpperCase(u8[] source, u8[] buffer) { return text.toUpperCase(source, buffer); }
export i32 equalIgnoringCase(u8[] left, u8[] right) { return text.equalIgnoringCase(left, right); }
export u8[] trim(u8[] source) { return text.trim(source); }
export u8[] trimStart(u8[] source) { return text.trimStart(source); }
export u8[] trimEnd(u8[] source) { return text.trimEnd(source); }
export i32 findByteFrom(u8[] source, u32 value, u32 start) { return text.findByteFrom(source, value, start); }
export i32 findFrom(u8[] source, u8[] pattern, u32 start) { return text.findFrom(source, pattern, start); }
export u32 countOccurrences(u8[] source, u8[] pattern) { return text.countOccurrences(source, pattern); }
export u8[] replace(u8[] source, u8[] pattern, u8[] replacement, u8[] buffer) { return text.replace(source, pattern, replacement, buffer); }
export text.Token nextToken(u8[] source, u32 start, u32 separator) { return text.nextToken(source, start, separator); }
export text.Token nextTokenBy(u8[] source, u32 start, u8[] separator) { return text.nextTokenBy(source, start, separator); }
export text.CodePoint decodeCodePoint(u8[] source, u32 position) { return text.decodeCodePoint(source, position); }
export u32 codePointCount(u8[] source) { return text.codePointCount(source); }
export i32 isValidUtf8(u8[] source) { return text.isValidUtf8(source); }
export u8[] encodeCodePoint(u32 codePoint, u8[] buffer) { return text.encodeCodePoint(codePoint, buffer); }
export u8[] formatHexadecimal(u64 value, u8[] buffer) { return text.formatHexadecimal(value, buffer); }
export u8[] formatHexadecimalPadded(u64 value, u32 digitCount, u8[] buffer) { return text.formatHexadecimalPadded(value, digitCount, buffer); }
export text.ParsedUnsigned parseHexadecimal(u8[] source) { return text.parseHexadecimal(source); }
export u32 countFields(u8[] line) {
    u32 fields = 0;
    u32 position = 0;
    while (position <= line.length) {
        text.Token token = text.nextToken(line, position, ',');
        fields += 1;
        position = token.next;
    }
    return fields;
}
`

// textMoreHelpers is JavaScript shared by the scripts of this file: more places in the memory
// and texts of bytes that are not all ASCII.
const textMoreHelpers = `
const thirdAddress = outputAddress + 4096;
const bufferAddress = thirdAddress + 4096;
const latin = (bytes) => Buffer.from(bytes).toString('latin1');
const bytesOf = ([address, length]) => memoryBytes().slice(address >>> 0, (address >>> 0) + length);
const alphabet = ['a', 'b', 'A', 'Z', 'z', ' ', '\t', '\n', '\v', '\f', '\r', ',', ';', '@', '[', '\u0060', '{', '0', '9', 'ab', ', ', '\u0000', '\u00e9', '\u00c9', '\u00a0', 'x'];
const randomText = (most) => { let joined = ''; const count = below(most); for (let index = 0; index < count; index += 1) joined += alphabet[below(alphabet.length)]; return joined; };
const randomBytes = (most) => { const count = below(most); const made = new Uint8Array(count); for (let index = 0; index < count; index += 1) made[index] = below(4) === 0 ? below(256) : alphabet[below(alphabet.length)].charCodeAt(0) & 0xFF; return made; };

`

// Copying, C strings, case, trimming, searching, replacing and splitting against the methods of
// JavaScript strings and buffers; hexadecimal digits against BigInt.
func TestTextMoreSlicesAndHexadecimal(test *testing.T) {
	test.Parallel()
	runProgram(test, textMoreProgram, sampling+textAccess+textMoreHelpers+`
// copy, concatenate, C strings, case, trimming, searching, splitting.
const isSpace = (code) => code === 32 || (code >= 9 && code <= 13);
for (let code = 0; code < 1024; code += 1) {
  const character = String.fromCharCode(code);
  assert.strictEqual(exports.isDigit(code), /^[0-9]$/.test(character) ? 1 : 0, 'isDigit ' + code);
  assert.strictEqual(exports.isLetter(code), /^[A-Za-z]$/.test(character) ? 1 : 0, 'isLetter ' + code);
  assert.strictEqual(exports.isWhiteSpace(code), isSpace(code) ? 1 : 0, 'isWhiteSpace ' + code);
}
for (const code of [0x80000030, 0xFFFFFFFF, 0x141, 0x80000009]) {
  assert.strictEqual(exports.isDigit(code) + exports.isLetter(code) + exports.isWhiteSpace(code), 0, 'no class for ' + code);
}
for (let round = 0; round < 20000; round += 1) {
  const left = randomBytes(24);
  const right = round % 7 === 0 ? left.map((value) => (below(2) === 0 && /[A-Za-z]/.test(String.fromCharCode(value)) ? value ^ 0x20 : value)) : randomBytes(8);
  const leftText = latin(left);
  const rightText = latin(right);
  const label = JSON.stringify([leftText, rightText]);
  const [leftAddress, leftLength] = place(left, firstAddress);
  const [rightAddress, rightLength] = place(right, secondAddress);
  const capacity = below(4) === 0 ? below(40) : 64;

  memoryBytes().fill(0xEE, bufferAddress - 8, bufferAddress + 80);
  let written = exports.copy(leftAddress, leftLength, bufferAddress, capacity);
  assert.strictEqual(written[0] >>> 0, bufferAddress, 'copy writes at the start of the buffer');
  assert.strictEqual(latin(bytesOf(written)), leftLength <= capacity ? leftText : '', 'copy ' + label + ' into ' + capacity);
  written = exports.concatenate(leftAddress, leftLength, rightAddress, rightLength, bufferAddress, capacity);
  assert.strictEqual(latin(bytesOf(written)), leftLength + rightLength <= capacity ? leftText + rightText : '', 'concatenate ' + label + ' into ' + capacity);
  const terminated = exports.toZeroTerminated(leftAddress, leftLength, bufferAddress, capacity) >>> 0;
  if (leftLength + 1 > capacity) {
    assert.strictEqual(terminated, 0, 'toZeroTerminated of ' + label + ' does not fit into ' + capacity);
  } else {
    assert.strictEqual(terminated, bufferAddress);
    assert.strictEqual(memoryBytes()[bufferAddress + leftLength], 0, 'the 0 byte is appended');
    const wanted = left.indexOf(0) < 0 ? leftLength : left.indexOf(0);
    assert.strictEqual(exports.zeroTerminatedLength(terminated), wanted, 'zeroTerminatedLength ' + label);
    const [backAddress, backLength] = exports.fromZeroTerminated(terminated);
    assert.strictEqual(backAddress >>> 0, terminated);
    assert.strictEqual(backLength, wanted, 'fromZeroTerminated ' + label);
  }
  for (const guard of [bufferAddress - 1, bufferAddress + Math.max(capacity, 0)]) assert.strictEqual(memoryBytes()[guard], 0xEE, 'nothing is written outside the buffer for ' + label + ' into ' + capacity);

  const lower = leftText.replace(/[A-Z]/g, (letter) => String.fromCharCode(letter.charCodeAt(0) + 32));
  const upper = leftText.replace(/[a-z]/g, (letter) => String.fromCharCode(letter.charCodeAt(0) - 32));
  assert.strictEqual(latin(bytesOf(exports.toLowerCase(leftAddress, leftLength, bufferAddress, capacity))), leftLength <= capacity ? lower : '', 'toLowerCase ' + label);
  assert.strictEqual(latin(bytesOf(exports.toUpperCase(leftAddress, leftLength, bufferAddress, capacity))), leftLength <= capacity ? upper : '', 'toUpperCase ' + label);
  if (/^[\u0000-\u007f]*$/.test(leftText)) {
    assert.strictEqual(lower, leftText.toLowerCase());
    assert.strictEqual(upper, leftText.toUpperCase());
  }
  assert.strictEqual(exports.equalIgnoringCase(leftAddress, leftLength, rightAddress, rightLength), lower === rightText.replace(/[A-Z]/g, (letter) => String.fromCharCode(letter.charCodeAt(0) + 32)) ? 1 : 0, 'equalIgnoringCase ' + label);

  const trimmedStart = leftText.replace(/^[ \t\n\v\f\r]+/, '');
  const trimmedEnd = leftText.replace(/[ \t\n\v\f\r]+$/, '');
  const trimmedBoth = trimmedStart.replace(/[ \t\n\v\f\r]+$/, '');
  let part = exports.trimStart(leftAddress, leftLength);
  assert.strictEqual(latin(bytesOf(part)), trimmedStart, 'trimStart ' + label);
  assert.strictEqual(part[0] >>> 0, leftAddress + leftLength - trimmedStart.length, 'trimStart gives a part of the text');
  part = exports.trimEnd(leftAddress, leftLength);
  assert.strictEqual(latin(bytesOf(part)), trimmedEnd, 'trimEnd ' + label);
  assert.strictEqual(part[0] >>> 0, leftAddress);
  part = exports.trim(leftAddress, leftLength);
  assert.strictEqual(latin(bytesOf(part)), trimmedBoth, 'trim ' + label);
  assert.strictEqual(part[0] >>> 0, leftAddress + leftLength - trimmedStart.length);
  if (/^[\u0000-\u007f]*$/.test(leftText) && !/[\u0000-\u0008\u000e-\u001f]/.test(leftText)) assert.strictEqual(trimmedBoth, leftText.trim(), 'trim against JavaScript ' + label);

  const start = below(leftLength + 3);
  const value = right.length > 0 ? right[0] : 44;
  assert.strictEqual(exports.findByteFrom(leftAddress, leftLength, value, start), left.indexOf(value, start), 'findByteFrom ' + label + ' from ' + start);
  assert.strictEqual(exports.findFrom(leftAddress, leftLength, rightAddress, rightLength, start), start > leftLength ? -1 : leftText.indexOf(rightText, start), 'findFrom ' + label + ' from ' + start);
  const pattern = right.subarray(0, Math.min(rightLength, 1 + below(2)));
  const patternText = latin(pattern);
  assert.strictEqual(exports.countOccurrences(leftAddress, leftLength, secondAddress, pattern.length), patternText === '' ? 0 : leftText.split(patternText).length - 1, 'countOccurrences ' + label);
  const replacementText = ['', 'X', '$&$1', 'long replacement'][below(4)];
  const [replacementAddress, replacementLength] = place(Buffer.from(replacementText, 'latin1'), thirdAddress);
  const replaced = patternText === '' ? leftText : leftText.split(patternText).join(replacementText);
  written = exports.replace(leftAddress, leftLength, secondAddress, pattern.length, replacementAddress, replacementLength, bufferAddress, capacity);
  assert.strictEqual(latin(bytesOf(written)), replaced.length <= capacity ? replaced : '', 'replace ' + JSON.stringify([leftText, patternText, replacementText]) + ' into ' + capacity);
  assert.strictEqual(memoryBytes()[bufferAddress + capacity], 0xEE, 'replace stays inside the buffer');

  // The loop that the module documents, against split.
  const separator = [44, 59, 32, 0][below(4)];
  const fields = [];
  let position = 0;
  while (position <= leftLength) {
    const [tokenStart, tokenLength, next] = exports.nextToken(leftAddress, leftLength, position, separator);
    assert.ok(next > position, 'the position moves on');
    fields.push(leftText.substring(tokenStart, tokenStart + tokenLength));
    position = next;
  }
  assert.deepStrictEqual(fields, leftText.split(String.fromCharCode(separator)), 'nextToken ' + label);
  assert.strictEqual(position, leftLength + 1, 'after the last field the position is one beyond the end');
  if (separator === 44) assert.strictEqual(exports.countFields(leftAddress, leftLength), fields.length, 'the loop in bokki script ' + label);
  const wide = [', ', 'ab', '\r\n', 'aa', ''][below(5)];
  const [wideAddress, wideLength] = place(Buffer.from(wide, 'latin1'), secondAddress);
  const wideFields = [];
  position = 0;
  while (position <= leftLength) {
    const [tokenStart, tokenLength, next] = exports.nextTokenBy(leftAddress, leftLength, position, wideAddress, wideLength);
    assert.ok(next > position);
    wideFields.push(leftText.substring(tokenStart, tokenStart + tokenLength));
    position = next;
  }
  assert.deepStrictEqual(wideFields, wide === '' ? [leftText] : leftText.split(wide), 'nextTokenBy ' + JSON.stringify([leftText, wide]));
}
assert.strictEqual(exports.zeroTerminatedLength(0), 0, 'the length of null');
assert.deepStrictEqual([...exports.fromZeroTerminated(0)], [0, 0]);
// Every alignment of a C string and every length up to 40, with bytes that have the high bit.
for (let offset = 0; offset < 8; offset += 1) {
  for (let length = 0; length < 40; length += 1) {
    const bytes = memoryBytes();
    bytes.fill(0x80, firstAddress, firstAddress + 64);
    bytes[firstAddress + offset + length] = 0;
    bytes[firstAddress + offset + length + 1] = 0x01;
    assert.strictEqual(exports.zeroTerminatedLength(firstAddress + offset), length, 'a C string of ' + length + ' bytes at offset ' + offset);
    bytes.fill(0x01, firstAddress, firstAddress + 64);
    bytes[firstAddress + offset + length] = 0;
    assert.strictEqual(exports.zeroTerminatedLength(firstAddress + offset), length);
  }
}
// A C string that ends at the very last byte of the memory.
{
  const end = exports.memory.buffer.byteLength;
  memoryBytes().fill(0x41, end - 13, end - 1);
  memoryBytes()[end - 1] = 0;
  for (let length = 0; length <= 12; length += 1) assert.strictEqual(exports.zeroTerminatedLength(end - 1 - length), length, 'at the end of the memory');
  memoryBytes().fill(0, end - 13, end);
}
assert.deepStrictEqual(['a,,b,', '', ',', 'abc'].map((line) => exports.countFields(...place(line, firstAddress))), [4, 1, 2, 1]);
// Appending in place: the buffer starts where the left text starts.
{
  place('left', firstAddress);
  place('+right', secondAddress);
  assert.strictEqual(textOf(exports.concatenate(firstAddress, 4, secondAddress, 6, firstAddress, 32)), 'left+right');
  place('MiXed 123 \u00c9', firstAddress);
  const length = Buffer.byteLength('MiXed 123 \u00c9');
  assert.strictEqual(textOf(exports.toLowerCase(firstAddress, length, firstAddress, length)), 'mixed 123 \u00c9', 'in place, and UTF-8 beyond ASCII is kept');
}

// Hexadecimal.
for (let round = 0; round < 20000; round += 1) {
  const value = round < 70 ? (round < 65 ? (1n << BigInt(round)) - 1n : BigInt(round - 65) * 0x1111111111111111n) : nextBits() >> BigInt(below(64));
  const digits = value.toString(16);
  assert.strictEqual(formatted('formatHexadecimal', value), digits);
  assert.strictEqual(formatted('formatHexadecimal', value, digits.length), digits);
  assert.strictEqual(formatted('formatHexadecimal', value, digits.length - 1), '', 'a buffer that is too short');
  const digitCount = below(21);
  assert.strictEqual(textOf(exports.formatHexadecimalPadded(value, digitCount, outputAddress, 64)), digits.padStart(digitCount, '0').slice(digits.length > digitCount ? digits.length - digitCount : 0), 'padded ' + digits + ' to ' + digitCount);
  assert.strictEqual(exports.formatHexadecimalPadded(value, digitCount, outputAddress, digitCount - 1)[1], 0);
  const cased = [...digits].map((digit) => (below(2) === 0 ? digit.toUpperCase() : digit)).join('');
  const tail = ['', 'g', ' ', 'x1', '-', 'G', '/', ':', '@', '\u0060'][below(10)];
  const zeros = '0'.repeat(below(4));
  const hexadecimal = withOne('parseHexadecimal', zeros + cased + tail);
  assert.deepStrictEqual([BigInt.asUintN(64, hexadecimal[0]), hexadecimal[1]], [value, zeros.length + cased.length], 'parseHexadecimal ' + zeros + cased + tail);
}
for (const [source, value, length] of [['', 0n, 0], ['x', 0n, 0], ['0x10', 0n, 1], ['-1', 0n, 0], ['+1', 0n, 0], ['ffffffffffffffff', 0xFFFFFFFFFFFFFFFFn, 16], ['FFFFFFFFFFFFFFFFg', 0xFFFFFFFFFFFFFFFFn, 16],
  ['10000000000000000', 0n, 0], ['fffffffffffffffff', 0n, 0], ['0000000000000000000001', 1n, 22], ['dead beef', 0xDEADn, 4]]) {
  const found = withOne('parseHexadecimal', source);
  assert.deepStrictEqual([BigInt.asUintN(64, found[0]), found[1]], [value, length], 'parseHexadecimal ' + source);
}

`)
}

// UTF-8 against TextEncoder and TextDecoder: every sequence of one and two bytes, the edges of
// three and four bytes, valid texts, and valid texts that were cut or damaged.
func TestTextMoreUtf8(test *testing.T) {
	test.Parallel()
	runProgram(test, textMoreProgram, sampling+textAccess+`
// UTF-8. The reference of the stated policy: at a byte of 0x80 or more, the shortest piece of 2
// to 4 bytes that a strict decoder accepts is one code point; otherwise the byte is U+FFFD.
const strict = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true });
const lenient = new TextDecoder('utf-8', { ignoreBOM: true });
// Well-formed bytes are those that come back from decoding and encoding; the strict decoder,
// which is slow to refuse, confirms it for every short sequence and a part of the others.
const isAccepted = (bytes) => { try { strict.decode(bytes); return true; } catch (failure) { return false; } };
const isStrictlyValid = (bytes) => Buffer.from(lenient.decode(bytes)).equals(Buffer.from(bytes.buffer, bytes.byteOffset, bytes.length));
const referenceDecode = (bytes, position) => {
  if (position >= bytes.length) return [0, 0];
  if (bytes[position] < 0x80) return [bytes[position], 1];
  for (let count = 2; count <= 4 && position + count <= bytes.length; count += 1) {
    const piece = bytes.subarray(position, position + count);
    if (isStrictlyValid(piece)) return [strict.decode(piece).codePointAt(0), count];
  }
  return [0xFFFD, 1];
};
let checkedSequences = 0;
let invalidSequences = 0;
const checkBytes = (bytes, isFull) => {
  const [address, length] = place(bytes, firstAddress);
  const isValid = isStrictlyValid(bytes);
  checkedSequences += 1;
  if (bytes.length <= 2 || checkedSequences % 16 === 0) assert.strictEqual(isAccepted(bytes), isValid, 'the two references agree on ' + Buffer.from(bytes).toString('hex'));
  if (!isValid) invalidSequences += 1;
  assert.strictEqual(exports.isValidUtf8(address, length), isValid ? 1 : 0, 'isValidUtf8 of ' + Buffer.from(bytes).toString('hex'));
  if (!isFull) return;
  let position = 0;
  let count = 0;
  while (position < length) {
    const found = exports.decodeCodePoint(address, length, position);
    assert.deepStrictEqual([...found], referenceDecode(bytes, position), 'decodeCodePoint of ' + Buffer.from(bytes).toString('hex') + ' at ' + position);
    position += found[1];
    count += 1;
  }
  assert.strictEqual(exports.codePointCount(address, length), count, 'codePointCount of ' + Buffer.from(bytes).toString('hex'));
  const decoded = [...lenient.decode(bytes)];
  if (isValid) assert.strictEqual(count, decoded.length);
  assert.ok(count >= decoded.length, 'never fewer code points than TextDecoder gives');
  assert.deepStrictEqual([...exports.decodeCodePoint(address, length, length)], [0, 0], 'nothing at the end');
  assert.deepStrictEqual([...exports.decodeCodePoint(address, length, length + 5)], [0, 0], 'nothing beyond the end');
};
checkBytes(new Uint8Array(0), true);
for (let first = 0; first < 256; first += 1) {
  checkBytes(Uint8Array.of(first), true);
  for (let second = 0; second < 256; second += 1) checkBytes(Uint8Array.of(first, second), true);
}
const edges = [0x00, 0x7F, 0x80, 0x8F, 0x90, 0x9F, 0xA0, 0xBF, 0xC0, 0xFF];
for (let first = 0xC0; first < 256; first += 1) {
  for (let second = 0; second < 256; second += first >= 0xE0 ? 1 : 17) {
    for (const third of edges) {
      checkBytes(Uint8Array.of(first, second, third), true);
      if (first >= 0xF0) for (const fourth of edges) checkBytes(Uint8Array.of(first, second, third, fourth), fourth === 0x80 || fourth === 0xC0);
    }
  }
}
const samples = ['a', '\u00e9', '\u07ff', '\u0800', '\ud55c', '\uffff', '\ufffd', '\ufeff', '\u{10000}', '\u{1f600}', '\u{10ffff}', '\u0000', '\ud7ff', '\ue000'];
for (let round = 0; round < 20000; round += 1) {
  let bytes;
  if (round % 2 === 0) {
    let joined = '';
    const count = below(12);
    for (let index = 0; index < count; index += 1) joined += below(3) === 0 ? String.fromCodePoint(below(4) === 0 ? 0xE000 + below(0x10FFFF - 0xE000 + 1) : below(0xD800)) : samples[below(samples.length)];
    bytes = encoder.encode(joined);
    const [address, length] = place(bytes, firstAddress);
    assert.strictEqual(exports.isValidUtf8(address, length), 1);
    assert.strictEqual(exports.codePointCount(address, length), [...joined].length, 'codePointCount of ' + JSON.stringify(joined));
    let position = 0;
    for (const character of joined) {
      const [codePoint, length8] = exports.decodeCodePoint(address, length, position);
      assert.strictEqual(codePoint, character.codePointAt(0));
      assert.strictEqual(length8, Buffer.byteLength(character));
      position += length8;
    }
    assert.strictEqual(position, length);
    // Cut anywhere or damaged anywhere.
    if (length > 0) {
      checkBytes(bytes.slice(0, below(length)), true);
      const damaged = bytes.slice();
      damaged[below(length)] = [0x80, 0xBF, 0xC0, 0xC1, 0xE0, 0xED, 0xF0, 0xF4, 0xF5, 0xFF, 0x41][below(11)];
      checkBytes(damaged, true);
    }
  } else {
    const count = below(10);
    bytes = new Uint8Array(count);
    for (let index = 0; index < count; index += 1) bytes[index] = [0x41, 0x80, 0x9F, 0xA0, 0xBF, 0xC2, 0xDF, 0xE0, 0xE1, 0xED, 0xEE, 0xEF, 0xF0, 0xF1, 0xF4, below(256), below(256)][below(17)];
    checkBytes(bytes, true);
  }
}
assert.ok(invalidSequences > 100000 && checkedSequences - invalidSequences > 10000, 'both kinds of byte sequences are covered');
for (const [hex, wanted] of [['c080', [0xFFFD, 1]], ['e08080', [0xFFFD, 1]], ['f0808080', [0xFFFD, 1]], ['eda080', [0xFFFD, 1]], ['edbfbf', [0xFFFD, 1]], ['f4908080', [0xFFFD, 1]], ['e282', [0xFFFD, 1]], ['80', [0xFFFD, 1]],
  ['efbfbd', [0xFFFD, 3]], ['f48fbfbf', [0x10FFFF, 4]], ['ed9fbf', [0xD7FF, 3]], ['ee8080', [0xE000, 3]], ['c280', [0x80, 2]], ['e0a080', [0x800, 3]], ['f0908080', [0x10000, 4]], ['00', [0, 1]]]) {
  assert.deepStrictEqual([...exports.decodeCodePoint(...place(Buffer.from(hex, 'hex'), firstAddress), 0)], wanted, 'decodeCodePoint of ' + hex);
}
for (let codePoint = 0; codePoint <= 0x110000 + 64; codePoint += 1) {
  const isScalar = codePoint <= 0x10FFFF && (codePoint < 0xD800 || codePoint > 0xDFFF);
  const wanted = isScalar ? Buffer.from(String.fromCodePoint(codePoint)) : Buffer.alloc(0);
  const [address, length] = exports.encodeCodePoint(codePoint, outputAddress, 4);
  if (length !== wanted.length || !wanted.equals(memoryBytes().subarray(address >>> 0, (address >>> 0) + length))) assert.fail('encodeCodePoint of ' + codePoint.toString(16));
  if (codePoint % 257 === 0 || length !== (codePoint < 0x80 ? 1 : 2)) {
    if (isScalar) {
      assert.strictEqual(exports.encodeCodePoint(codePoint, outputAddress, wanted.length - 1)[1], 0, 'a buffer one byte too short for ' + codePoint.toString(16));
      assert.deepStrictEqual([...exports.decodeCodePoint(outputAddress, length, 0)], [codePoint, length], 'decode of encode of ' + codePoint.toString(16));
    }
  }
}
for (const codePoint of [0x80000041, 0xFFFFFFFF, 0x7FFFFFFF]) assert.strictEqual(exports.encodeCodePoint(codePoint, outputAddress, 4)[1], 0);

console.log('UTF-8: ' + checkedSequences + ' byte sequences, ' + invalidSequences + ' of them ill-formed');
`)
}

// parseReal32 against the exact value of the text rounded once to f32, computed in whole
// numbers. The texts beside a halfway point between two f32 are those that rounding to f64
// first gets wrong.
func TestTextMoreParseReal32(test *testing.T) {
	test.Parallel()
	runProgram(test, textMoreProgram, sampling+textAccess+`
// parseReal32. The reference rounds the exact value of the text once, in whole numbers.
const largestSingle = 3.4028234663852886e38;
const exactSingle = (source) => {
  const match = /^([+-]?)(\d*)\.?(\d*)(?:[eE]([+-]?\d+))?$/.exec(source);
  const sign = match[1] === '-' ? -1 : 1;
  const digits = BigInt(match[2] + match[3] || '0');
  const power = Number(match[4] || 0) - match[3].length;
  if (digits === 0n) return sign * 0;
  if (power > 400) return sign * Infinity;
  if (power < -1500) return sign * 0;
  const numerator = digits * 10n ** BigInt(Math.max(power, 0));
  const denominator = 10n ** BigInt(Math.max(-power, 0));
  let top = numerator.toString(2).length - denominator.toString(2).length;
  const isBelow = top >= 0 ? numerator < denominator << BigInt(top) : numerator << BigInt(-top) < denominator;
  if (isBelow) top -= 1;
  const unit = Math.max(top - 23, -149);
  const scaledNumerator = unit < 0 ? numerator << BigInt(-unit) : numerator;
  const scaledDenominator = unit > 0 ? denominator << BigInt(unit) : denominator;
  let quotient = scaledNumerator / scaledDenominator;
  const twice = 2n * (scaledNumerator % scaledDenominator);
  if (twice > scaledDenominator || (twice === scaledDenominator && (quotient & 1n) === 1n)) quotient += 1n;
  const rounded = Number(quotient) * 2 ** unit;
  return sign * (rounded > largestSingle ? Infinity : rounded);
};
let parsed = 0;
const checkReal = (source, tail = '') => {
  const wanted = exactSingle(source);
  const [value, length] = withOne('parseReal32', source + tail);
  parsed += 1;
  if (!Object.is(value, wanted) || length !== Buffer.byteLength(source)) assert.fail('parseReal32 of ' + source + tail + ' is ' + value + ' after ' + length + ' bytes, wanted ' + wanted);
  assert.strictEqual(withOne('parseReal', source + tail)[1], length, 'parseReal reads as many bytes of ' + source + tail);
  return wanted;
};
// The exact decimal digits of a number that f64 holds: [digits, power of ten].
const exactDecimal = (value) => {
  const bits = bitsOfDouble(value);
  const biased = Number((bits >> 52n) & 0x7FFn);
  const fraction = bits & 0xFFFFFFFFFFFFFn;
  const significand = biased === 0 ? fraction : fraction | (1n << 52n);
  const exponent = (biased === 0 ? 1 : biased) - 1075;
  return exponent >= 0 ? [significand << BigInt(exponent), 0] : [significand * 5n ** BigInt(-exponent), exponent];
};
// Halfway between two neighbouring f32, and a hair to either side: rounding to f64 first lands
// on the halfway point and then goes to the even neighbour, which is wrong on one side.
let twiceRoundedWrong = 0;
let longTexts = 0;
for (let round = 0; round < 3000; round += 1) {
  const lowerBits = round < 40 ? [0, 1, 2, 0x007FFFFE, 0x007FFFFF, 0x00800000, 0x00800001, 0x7F7FFFFE, 0x7F7FFFFF, 0x3F800000, 0x3F7FFFFF][round % 11] : (round % 3 === 0 ? below(0x00800000) : below(0x7F800000));
  const lower = singleOfBits(lowerBits);
  const upper = lowerBits === 0x7F7FFFFF ? 2 ** 128 : singleOfBits(lowerBits + 1);
  const [digits, power] = exactDecimal((lower + upper) / 2);
  const even = lowerBits % 2 === 0 ? lower : (lowerBits === 0x7F7FFFFF ? Infinity : upper);
  const zeros = round % 50 === 0 ? 800 : 20 + below(30);
  const shifted = digits * 10n ** BigInt(zeros);
  const cases = [
    [digits + 'e' + power, even],
    [(shifted + 1n) + 'e' + (power - zeros), lowerBits === 0x7F7FFFFF ? Infinity : upper],
    [(shifted - 1n) + 'e' + (power - zeros), lower],
  ];
  for (const [source, wanted] of cases) {
    const text = below(2) === 0 ? source : (() => { const [mantissa, exponent] = source.split('e'); return mantissa[0] + '.' + mantissa.slice(1) + 'e' + (Number(exponent) + mantissa.length - 1); })();
    same(checkReal(text), wanted, 'the reference at ' + text);
    same(checkReal('-' + text), -wanted, 'the reference at -' + text);
    if (text.length > 780) longTexts += 1;
    if (!Object.is(Math.fround(parseFloat(text)), wanted)) twiceRoundedWrong += 1;
  }
}
assert.ok(twiceRoundedWrong > 500, 'rounding twice is wrong for many of these texts: ' + twiceRoundedWrong);
assert.ok(longTexts > 100, 'texts of more than 770 digits are covered');
// Known cases of double rounding, and the two ends of the range.
for (const [source, wanted] of [
  ['1.00000017881393432617187499', 1.0000001192092896], ['1.000000178813934326171875', 1.000000238418579], ['1.00000017881393432617187501', 1.000000238418579],
  ['1.00000005960464477539062500000000000000000000000001', 1.0000001192092896], ['1.000000059604644775390625', 1], ['7.038531e-26', null],
  ['340282356779733661637539395458142568447', largestSingle], ['340282356779733661637539395458142568448', Infinity], ['3.4028235677973366e38', largestSingle], ['3.4028235677973367e38', Infinity], ['3.4028235677973362e38', largestSingle],
  ['3.4028235e38', largestSingle], ['3.4028236e38', Infinity], ['1e39', Infinity], ['1e40', Infinity], ['1e41', Infinity], ['1e400', Infinity], ['1e99999999999', Infinity], ['0.' + '0'.repeat(60) + '1e100', Infinity],
  ['7.006492321624085e-46', 0], ['7.0064923216240853546186479164495806564013097093825788587853e-46', 0], ['7.0064923216240853546186479164495806564013097093825788587854e-46', 1.401298464324817e-45],
  ['7.006492321624086e-46', 1.401298464324817e-45], ['1.401298464324817e-45', 1.401298464324817e-45], ['1e-45', 1.401298464324817e-45], ['7e-46', 0], ['1e-46', 0], ['1e-60', 0], ['1e-61', 0], ['1e-400', 0], ['1e-99999999999', 0],
  ['1.1754943508222875e-38', 1.1754943508222875e-38], ['1.1754942e-38', null], ['1.17549429e-38', null], ['1.17549432e-38', null],
  ['16777216', 16777216], ['16777217', 16777216], ['16777217.0000001', 16777218], ['16777219', 16777220], ['9007199791611905', null], ['0.1', 0.10000000149011612], ['1e10', 1e10], ['1e-10', null],
  ['123456789e-10', null], ['16777215e10', null], ['16777215e-10', null], ['1e11', 99999997952], ['1e23', null],
  ['0', 0], ['0.0', 0], ['.5', 0.5], ['5.', 5], ['0e999999', 0], ['0.000e-999999', 0], ['1' + '0'.repeat(38), null], ['0.' + '0'.repeat(44) + '1', 1.401298464324817e-45],
]) {
  const reference = checkReal(source);
  if (wanted !== null) same(reference, wanted, 'the reference at ' + source);
  same(checkReal('-' + source), -reference, 'the reference at -' + source);
  same(checkReal('+' + source, 'x'), reference, 'the reference at +' + source);
}
same(Math.fround(parseFloat('1.00000017881393432617187499')), 1.000000238418579, 'rounding twice goes up where the f32 below is closer');
for (const [source, value, length] of [['Infinity', Infinity, 8], ['-Infinity', -Infinity, 9], ['+Infinity!', Infinity, 9], ['NaN', NaN, 3], ['-NaN', NaN, 4], ['NaNs', NaN, 3], ['', 0, 0], ['-', 0, 0], ['+', 0, 0], ['.', 0, 0], ['-.', 0, 0], ['e5', 0, 0],
  ['abc', 0, 0], ['infinity', 0, 0], ['nan', 0, 0], ['Infinit', 0, 0], ['1e', 1, 1], ['1e+', 1, 1], ['1e-x', 1, 1], ['1.5.2', 1.5, 3], ['1..2', 1, 2], ['-0', -0, 2], ['-0.0e5', -0, 6], ['2E3', 2000, 3], ['1e5e5', 100000, 3], [' 1', 0, 0], ['0x10', 0, 1], ['1,5', 1, 1], ['--1', 0, 0]]) {
  const found = withOne('parseReal32', source);
  same(found[0], value, 'parseReal32 of ' + JSON.stringify(source));
  assert.strictEqual(found[1], length, 'the bytes read of ' + JSON.stringify(source));
  assert.deepStrictEqual([...withOne('parseReal', source)].map(String), [String(value), String(length)], 'parseReal agrees on ' + JSON.stringify(source));
}
// Any text of digits, and what formatReal32 and JavaScript write for any f32.
const randomDigits = (most) => { let digits = ''; const count = 1 + below(most); for (let index = 0; index < count; index += 1) digits += below(10); return digits; };
let twiceRoundedSame = 0;
for (let round = 0; round < 40000; round += 1) {
  const kind = round % 4;
  if (kind === 0) {
    const whole = below(3) === 0 ? '' : randomDigits(below(4) === 0 ? 45 : 12);
    const fraction = whole === '' || below(2) === 0 ? '.' + randomDigits(below(4) === 0 ? 60 : 12) : (below(3) === 0 ? '.' : '');
    const exponent = below(3) === 0 ? '' : (below(2) === 0 ? 'e' : 'E') + ['', '+', '-'][below(3)] + below(below(4) === 0 ? 400 : 50);
    const source = whole + fraction + exponent;
    const wanted = checkReal(source, ['', ' ', 'f', 'e', '-', 'x'][below(6)]);
    if (Object.is(Math.fround(parseFloat(source)), wanted)) twiceRoundedSame += 1;
  } else {
    const value = kind === 1 ? randomSingle() : kind === 2 ? Math.fround(eitherSign() * magnitudeBetween(1e-46, 4e38)) : Math.fround(between(-1000, 1000) * 10 ** (below(21) - 10));
    if (Number.isNaN(value) || !Number.isFinite(value) || value === 0) continue;
    const shortest = formatted('formatReal32', value);
    same(withOne('parseReal32', shortest)[0], value, 'parseReal32 of what formatReal32 wrote, ' + shortest);
    same(checkReal(String(value)), value, 'the digits of f64 for ' + value);
    checkReal(value.toExponential(below(30)));
    checkReal(value.toPrecision(1 + below(12)));
  }
}
assert.ok(twiceRoundedSame > 9000, 'for ordinary texts rounding twice agrees');
console.log('parseReal32: ' + parsed + ' texts, rounding twice is wrong for ' + twiceRoundedWrong + ' of the ' + 3 * 3000 + ' texts at or beside a halfway point');
`)
}
