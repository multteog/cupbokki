package bokki

import "testing"

// Operands, arguments and the two sides of an assignment are evaluated from left to right,
// also where the compiler moves code (a literal on the left, a negation, a constant index).
func TestEvaluationOrder(test *testing.T) {
	test.Parallel()
	runProgram(test, `
struct Vec2 { f32 x; f32 y; }
struct Pair { Vec2 first; Vec2 second; }
u32 trace;
u32[8] values;
Vec2[4] points;
u32 step(u32 digit) { trace = trace * 10 + digit; return digit; }
i32 signedStep(u32 digit) { trace = trace * 10 + digit; return cast(i32, digit); }
f32 realStep(u32 digit) { trace = trace * 10 + digit; return cast(f32, digit); }
u32* pointerStep(u32 digit) { trace = trace * 10 + digit; return values; }
u32 three(u32 a, u32 b, u32 c) { return a * 100 + b * 10 + c; }
u32 taken() { u32 seen = trace; trace = 0; return seen; }
f32 cross(Vec2 a, Vec2 b) { return a.x * b.y - a.y * b.x; }

export u32 operands() { u32 result = step(1) - step(2) * step(3) + step(4); return taken() * 100 + result; }
export u32 arguments() { u32 result = three(step(1), step(2), step(3)); return taken() * 1000 + result; }
export u32 literalLeft() { u32 result = 10 - step(1) + (100 - step(2)); return taken() * 1000 + result; }
export i32 negation() { i32 result = -signedStep(1) - -signedStep(2); return cast(i32, taken()) * 100 + result; }
export u32 assignment() { values[step(1)] = step(2); return taken() * 10 + values[1]; }
export u32 compound() { values[step(3)] = 5; values[step(3)] += step(4); return taken() * 10 + values[3]; }
export u32 throughPointer() { pointerStep(1)[step(2)] = step(3); *pointerStep(4) = step(5); return taken(); }
export u32 comparison() { i32 result = step(2) < step(1); return taken() * 10 + cast(u32, result); }
export u32 logical() {
    i32 result = (step(1) == 1 || step(2) == 2) && (step(3) == 0 && step(4) == 4) || step(5) == 5;
    return taken() * 10 + cast(u32, result);
}
export u32 make() { Vec2 v = Vec2.make(realStep(1), realStep(2)); return taken() * 100 + cast(u32, v.x * 10.0 + v.y); }
export u32 nested() { u32 result = three(step(1), three(step(2), step(3), step(4)), step(5)); return taken(); }
export f32 structureArguments(Pair* pair) { return cross(pair.second, pair.first) + cross(*&pair.first, points[1]); }
export Vec2 frameAndValues(f32 x, u32 turns) {
    Vec2 result = Vec2.make(x, x);
    u32[2] counts;
    while (true) {
        counts[0] += 1;
        result.x += 1.0;
        if (counts[0] == turns) { return result; }
        if (counts[0] > 100) { break; }
    }
    return Vec2.make(0.0, 0.0);
}
export u32 slices() { u32[] part = slice(pointerStep(1) + step(2), step(3)); return taken() * 10 + part.length; }
`, memoryView+`
assert.strictEqual(exports.operands(), 123400 + (1 - 6 + 4 >>> 0) % 100 + 4294967200 >>> 0);
assert.strictEqual(exports.arguments(), 123123);
assert.strictEqual(exports.literalLeft(), 12000 + 9 + 98);
assert.strictEqual(exports.negation(), 1200 + 1);
assert.strictEqual(exports.assignment(), 122);
assert.strictEqual(exports.compound(), 3340 + 9);
assert.strictEqual(exports.throughPointer(), 12345);
assert.strictEqual(exports.comparison(), 210);
assert.strictEqual(exports.logical(), 1351);
assert.strictEqual(exports.make(), 1212);
assert.strictEqual(exports.nested(), 12345);
[1, 2, 3, 4].forEach((value, index) => view().setFloat32(70000 + index * 4, value, true));
assert.strictEqual(exports.structureArguments(70000), (3 * 2 - 4 * 1) + 0);
assert.deepStrictEqual(exports.frameAndValues(5, 3), [8, 5]);
assert.deepStrictEqual(exports.frameAndValues(5, 3), [8, 5], 'the frame is zero again on the next call');
assert.deepStrictEqual(exports.frameAndValues(5, 1000), [0, 0]);
assert.strictEqual(exports.slices(), 1233);
`)
}
