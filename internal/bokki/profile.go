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

func (c *compilation) profileHeat() ([]profileHeat, error) {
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
	for _, k := range keys {
		if k == "" {
			continue
		}
		v, ok := counts[k]
		if !ok {
			return nil, errors.New("profile does not match this program")
		}
		peak = max(peak, v)
		total++
	}
	if len(counts) != total || peak == 0 {
		return nil, errors.New("profile contains unknown functions or has no observations")
	}
	heat := make([]profileHeat, len(keys))
	for i, k := range keys {
		if k == "" {
			continue
		}
		switch v := counts[k]; {
		case v <= peak/100:
			heat[i] = coldFunction
		case v >= 64 && v >= peak/10:
			heat[i] = hotFunction
		}
	}
	return heat, nil
}

// Profiling skips inlining. Appending globals keeps all original indices,
// including the stack pointer, unchanged. No host calls or memory are needed.
func (c *compilation) instrument(module *wasm.Module) {
	for i, k := range c.profileKeys() {
		if k == "" {
			continue
		}
		idx := uint32(len(module.Globals))
		var init, body wasm.Body
		init.OpI64(wasm.OpI64Const, 0)
		module.Globals = append(module.Globals, wasm.Global{Type: wasm.GlobalType{Type: wasm.I64, Mutable: true}, Initializer: init.Bytes()})
		module.Exports = append(module.Exports, wasm.Export{Name: k, Kind: wasm.ExternalGlobal, Index: idx})
		fn := &module.Functions[int(c.functions[i].wasmIndex)-len(module.Imports)]
		body.OpIndex(wasm.OpGlobalGet, idx)
		body.OpI64(wasm.OpI64Const, 1)
		body.Op(wasm.OpI64Add)
		body.OpIndex(wasm.OpGlobalSet, idx)
		body.Raw(fn.Code)
		fn.Code = body.Bytes()
	}
}
