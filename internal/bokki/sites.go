package bokki

import (
	"errors"
	"strconv"
	"strings"
)

type siteHeat struct {
	entries  int
	hottest  map[uint32]uint64
	balanced map[string]uint64
}

func (c *compilation) readSites(keys []string, counts map[string]uint64) (siteHeat, error) {
	type counter struct {
		kind  string
		value uint64
	}
	groups := make(map[string][]counter)
	for _, k := range keys {
		if k != "" {
			groups[k] = nil
		}
	}
	h := siteHeat{hottest: make(map[uint32]uint64), balanced: make(map[string]uint64)}
	invalid := errors.New("invalid or incomplete profile sites")
	allocated := 0
	for name, v := range counts {
		k, field, ok := strings.Cut(name, "#")
		if !ok || field == "loops" {
			continue
		}
		group, known := groups[k]
		kind, rest, _ := strings.Cut(field, ":")
		pos, size, _ := strings.Cut(rest, ":")
		i, e1 := strconv.Atoi(pos)
		n, e2 := strconv.Atoi(size)
		if !known || kind == "" || e1 != nil || e2 != nil || i < 0 || i >= n || n > len(counts) {
			return h, invalid
		}
		if group == nil {
			allocated += n
			if allocated > len(counts) {
				return h, invalid
			}
			group = make([]counter, n)
			groups[k] = group
		}
		if n != len(group) || group[i].kind != "" {
			return h, invalid
		}
		group[i] = counter{kind, v}
		h.entries++
	}
	for k, g := range groups {
		for i := 0; i < len(g); i++ {
			a := g[i]
			if a.kind == "test" {
				i++
				if i == len(g) || g[i].kind != "taken" || g[i].value > a.value {
					return h, invalid
				}
				if min(g[i].value, a.value-g[i].value) > a.value/4 {
					h.balanced[k] = max(h.balanced[k], a.value)
				}
				continue
			}
			raw, ok := strings.CutPrefix(a.kind, "call.")
			id, err := strconv.ParseUint(raw, 10, 32)
			if !ok || err != nil || id >= uint64(len(c.functions)+len(c.hostFunctions)) {
				return h, invalid
			}
			h.hottest[uint32(id)] = max(h.hottest[uint32(id)], a.value)
		}
	}
	return h, nil
}
