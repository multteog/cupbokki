package bokki

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/multteog/cupbokki/internal/wasm"
)

type profileHeat uint8

const (
	normalFunction profileHeat = iota
	coldFunction
	hotFunction
)

// Hash the source closure, excluding absolute paths so profiles can travel
// between workspaces. The declaration index disambiguates duplicate names.
func (c *compilation) profileKeys() []string {
	h := sha256.New()
	var size [8]byte
	for _, f := range c.files {
		binary.LittleEndian.PutUint64(size[:], uint64(len(f.source)))
		h.Write(size[:])
		h.Write(f.source)
	}
	prefix := fmt.Sprintf("cupbokki.profile.v1.%x.", h.Sum(nil)[:16])
	keys := make([]string, len(c.functions))
	for i, fn := range c.functions {
		if !fn.isLive {
			continue
		}
		name := fn.name
		if fn.file != 0 {
			name = c.files[fn.file].moduleName + "." + name
		}
		keys[i] = fmt.Sprintf("%s%d.%s", prefix, i, name)
	}
	return keys
}

func (c *compilation) profileHeat(generated []generatedFunction) ([]profileHeat, error) {
	counts := c.options.Profile
	if counts == nil {
		return nil, nil
	}
	if c.options.ProfileGenerate || c.options.Unoptimized || c.options.Shrink || c.options.InlineLimit == 0 {
		return nil, errors.New("profile use requires automatic inlining without instrumentation or size-only mode")
	}
	keys := c.profileKeys()
	total := 0
	var peak uint64
	var peakLoops uint64
	var expectedLoops, seenLoops int
	for i, k := range keys {
		if k == "" {
			continue
		}
		v, ok := counts[k]
		if !ok {
			return nil, errors.New("profile does not match this program")
		}
		peak = max(peak, v)
		total++
		if generated[i].containsWhile {
			expectedLoops++
			if n, ok := counts[loopKey(k)]; ok {
				total++
				seenLoops++
				peakLoops = max(n, peakLoops)
			}
		}
	}
	if seenLoops != 0 && seenLoops != expectedLoops {
		return nil, errors.New("profile has incomplete loop counts")
	}
	sites, err := c.readSites(keys, counts)
	if err != nil {
		return nil, err
	}
	if len(counts) != total+sites.entries || peak == 0 {
		return nil, errors.New("profile contains unknown functions or has no observations")
	}
	heat := make([]profileHeat, len(keys))
	for i, k := range keys {
		if k == "" {
			continue
		}
		n := counts[loopKey(k)]
		c.functions[i].loopVisits = sites.visits[i]
		c.functions[i].hotLoops = counts[k] > 0 && n >= 256 && n >= peakLoops/100 && n/4 >= counts[k]
		// Balanced, frequently executed branches compete with the loop
		// guard. Keep this function-wide veto for single loops and old
		// profiles. With siblings, use their individual visit counts.
		hot := c.functions[i].hotLoops
		if len(sites.visits[i]) <= 1 && sites.balanced[i] >= 256 && sites.balanced[i] >= n-n/4 {
			c.functions[i].hotLoops = false
		}
		v := counts[k]
		edge, direct := sites.hottest[c.functions[i].wasmIndex]
		switch {
		case hot:
			heat[i] = hotFunction
		case v <= peak/100:
			heat[i] = coldFunction
		case v >= 64 && v >= peak/10 && (!direct || edge >= peak/10):
			heat[i] = hotFunction
		}
	}
	return heat, nil
}

// Profiling skips inlining. Appending globals keeps all original indices,
// including the stack pointer, unchanged. No host calls or memory are needed.
func (c *compilation) instrument(module *wasm.Module, generated []generatedFunction) {
	for i, k := range c.profileKeys() {
		if k == "" {
			continue
		}
		fn := &module.Functions[int(c.functions[i].wasmIndex)-len(module.Imports)]
		var body wasm.Body
		body.Raw(profileIncrement(module, k))
		var inc []byte
		code := fn.Code
		if generated[i].containsWhile {
			inc = profileIncrement(module, loopKey(k))
		}
		base := len(module.Exports)
		start := 0
		for at := 0; at < len(code); {
			op, next, ok := scanLocal(code, at)
			if !ok {
				break
			}
			switch op.Opcode {
			case wasm.OpCall:
				body.Raw(code[start:at])
				body.Raw(profileIncrement(module, fmt.Sprintf("%s#call.%d", k, op.Index)))
				start = at
			case wasm.OpIf:
				body.Raw(code[start:at])
				body.Raw(profileIncrement(module, k+"#test"))
				body.Raw(code[at:next])
				body.Raw(profileIncrement(module, k+"#taken"))
				start = next
			case wasm.OpLoop:
				body.Raw(code[start:at])
				body.Raw(profileIncrement(module, k+"#entry"))
				body.Raw(code[at:next])
				body.Raw(profileIncrement(module, k+"#header"))
				body.Raw(inc)
				start = next
			}
			at = next
		}
		code = code[start:]
		// Tag each counter with the complete group size. Profiles
		// remain usable across optimization levels without mapping
		// offsets in one optimized instruction stream into another.
		group := module.Exports[base:]
		for j := range group {
			group[j].Name += fmt.Sprintf(":%d:%d", j, len(group))
		}
		body.Raw(code)
		fn.Code = body.Bytes()
	}
}

// The suffix cannot collide with a function identifier. A profile without
// loop keys still provides the original invocation-only feedback.
func loopKey(k string) string { return k + "#loops" }

func profileIncrement(module *wasm.Module, k string) []byte {
	idx := uint32(len(module.Globals))
	var init, body wasm.Body
	init.OpI64(wasm.OpI64Const, 0)
	module.Globals = append(module.Globals, wasm.Global{Type: wasm.GlobalType{Type: wasm.I64, Mutable: true}, Initializer: init.Bytes()})
	module.Exports = append(module.Exports, wasm.Export{Name: k, Kind: wasm.ExternalGlobal, Index: idx})
	body.OpIndex(wasm.OpGlobalGet, idx)
	body.OpI64(wasm.OpI64Const, 1)
	body.Op(wasm.OpI64Add)
	body.OpIndex(wasm.OpGlobalSet, idx)
	return body.Bytes()
}
