package bokki

import (
	"bytes"
	"testing"

	"github.com/multteog/cupbokki/internal/wasm"
)

func TestRepeatedFieldAddress(t *testing.T) {
	addr := []byte{byte(wasm.OpLocalGet), 0, byte(wasm.OpLocalGet), 1, byte(wasm.OpI32Const), 4, byte(wasm.OpI32Shl), byte(wasm.OpI32Add)}
	field := append(bytes.Clone(addr), byte(wasm.OpI32Load), 2, 0, byte(wasm.OpDrop))
	for _, barrier := range [][]byte{nil, {byte(wasm.OpLocalSet), 0}, {byte(wasm.OpLocalTee), 1}, {byte(wasm.OpElse)}, {byte(wasm.OpBrIf), 0}} {
		code := append(bytes.Repeat(field, 2), barrier...)
		code = append(code, field...)
		f := generatedFunction{localNames: []string{"base", "index"}}
		got := shareAddresses(code, &f, 2)
		if len(barrier) > 0 {
			if !bytes.Equal(got, code) || len(f.locals) > 0 {
				t.Fatalf("crossed %x", barrier)
			}
		} else if bytes.Count(got, addr) != 1 || bytes.Count(got, field[len(addr):]) != 3 || len(f.locals) != 1 {
			t.Fatalf("field loads or scratch slot changed: %x", got)
		}
	}
}

func TestRotateBodyBudget(t *testing.T) {
	for _, n := range []int{0, 200} {
		b := []byte{byte(wasm.OpLoop), 0x40, byte(wasm.OpLocalGet), 0, byte(wasm.OpLocalGet), 1, byte(wasm.OpI32LtU), byte(wasm.OpIf), 0x40}
		b = append(b, bytes.Repeat([]byte{byte(wasm.OpNop)}, n)...)
		b = append(b, byte(wasm.OpLocalGet), 0, byte(wasm.OpI32Const), 1, byte(wasm.OpI32Add), byte(wasm.OpLocalSet), 0, byte(wasm.OpBr), 1, byte(wasm.OpEnd), byte(wasm.OpEnd))
		if n == 0 {
			pair := bytes.Repeat(b, 2)
			hot, cold := loopVisit{10, 300}, loopVisit{100, 300}
			got := rotateProfiled(pair, []loopVisit{cold, hot})
			if !bytes.Equal(got, append(bytes.Clone(b), rotateProfiled(b, nil)...)) {
				t.Fatal("sibling heat leaked")
			}
			if !bytes.Equal(rotateProfiled(pair, []loopVisit{hot, {10, 40000}}), got) {
				t.Fatal("rotated an infrequent setup loop")
			}
			for _, v := range [][]loopVisit{{hot}, {hot, hot, hot}} {
				if !bytes.Equal(rotateProfiled(pair, v), pair) {
					t.Fatal("used unmatched loop ordinals")
				}
			}
		}
		if bytes.Equal(rotateProfiled(b, nil), b) != (n > 0) {
			t.Fatalf("padding %d", n)
		}
	}
}

func TestStridePressure(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want int
	}{
		{"p[n+(a<<2)]+p[n+(b<<2)]+p[n+(c<<2)]", 3},
		{"p[n+(a<<2)]+p[n+(b<<2)]+p[n+(c<<2)]+p[n+(d<<2)]", 0},
	} {
		src := "export u32 read(u32* p,u32 a,u32 b,u32 c,u32 d,u32 n){u32 sum=0;while(n>0){sum+=" + tc.expr + ";n-=1;}return sum;}"
		got := -1
		compileBytes(t, src, Options{OptimizeLoops: true, ReportLoop: func(d LoopDecision) { got = d.Hoisted }})
		if got != tc.want {
			t.Errorf("%s: hoisted %d, want %d", tc.expr, got, tc.want)
		}
	}
}

func TestProfileSitesGuideProfitability(t *testing.T) {
	c := compilation{options: Options{InlineLimit: 100}, functions: []*functionInformation{
		{name: "caller", isLive: true}, {name: "helper", isLive: true, wasmIndex: 1}, {name: "peak", isLive: true, wasmIndex: 2},
	}}
	keys := c.profileKeys()
	a := keys[0]
	counts := map[string]uint64{
		a: 100, keys[1]: 150, keys[2]: 1000, loopKey(a): 1000,
		a + "#test:0:4": 1000, a + "#taken:1:4": 500,
		a + "#call.1:2:4": 75, a + "#call.1:3:4": 75,
	}
	c.options.Profile = counts
	generated := []generatedFunction{{containsWhile: true}, {}, {}}
	heat, err := c.profileHeat(generated)
	if err != nil || heat[1] == hotFunction || c.functions[0].hotLoops {
		t.Fatal(err, heat)
	}
	counts[a+"#taken:1:4"] = 950
	counts[a+"#call.1:2:4"] = 150
	counts[a+"#call.1:3:4"] = 0
	heat, err = c.profileHeat(generated)
	if err != nil || heat[1] != hotFunction || !c.functions[0].hotLoops {
		t.Fatal(err, heat)
	}
}
