package bokki

import (
	"strings"
	"testing"
)

func TestShrinkAggregateInlining(t *testing.T) {
	const pairs = `
struct Vec { f32 x; f32 y; }
Vec steer(Vec a, Vec b, f32 k) {
    return Vec.make(a.x + b.x*k, a.y + b.y*k);
}
`
	const once = pairs + `
export Vec run(Vec a, Vec b) { return steer(a,b,2.0); }
`
	opts := Options{InlineLimit: 64, Shrink: true}
	small := compileBytes(t, once, opts)
	plain := compileBytes(t, once, Options{})
	if len(small) >= len(plain) || strings.Contains(listingsOf(t, once, opts)["run"], "call ") {
		t.Fatalf("one-use helper was not eliminated: %d vs %d bytes", len(small), len(plain))
	}
	runProgramWith(t, once, opts, "", `assert.deepEqual(exports.run(1,2,3,4), [7,10]);`)
	const twice = pairs + `
export Vec run(Vec a, Vec b) { return steer(steer(a,b,2.0),b,3.0); }
`
	if calls := strings.Count(listingsOf(t, twice, opts)["run"], "call "); calls != 2 {
		t.Errorf("expected two calls to shared helper, got %d", calls)
	}
	exported := strings.Replace(once, "Vec steer(", "export Vec steer(", 1)
	if !strings.Contains(listingsOf(t, exported, opts)["run"], "call ") {
		t.Error("exported helper must retain its own body")
	}
}
