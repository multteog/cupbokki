package bokki

import (
	"errors"
	"strconv"
	"strings"
)

type loopVisit struct{ entries, headers uint64 }

type siteHeat struct {
	visits   [][]loopVisit
	entries  int
	hottest  map[uint32]uint64
	balanced []uint64
}

func (c *compilation) readSites(keys []string, counts map[string]uint64) (siteHeat, error) {
	type counter struct {
		kind  string
		value uint64
	}
	// Group sites by declaration once. Avoid hashing long names again
	// for every branch or loop and allocate counter storage in one slab.
	groups := make([][]counter, len(keys))
	byName := make(map[string]int, len(keys))
	for index, k := range keys {
		if k != "" {
			byName[k] = index
		}
	}
	h := siteHeat{visits: make([][]loopVisit, len(keys)), hottest: make(map[uint32]uint64), balanced: make([]uint64, len(keys))}
	invalid := errors.New("invalid or incomplete profile sites")
	pool := make([]counter, len(counts))
	for name, v := range counts {
		k, field, ok := strings.Cut(name, "#")
		if !ok || field == "loops" {
			continue
		}
		index, known := byName[k]
		kind, rest, _ := strings.Cut(field, ":")
		pos, size, _ := strings.Cut(rest, ":")
		i, e1 := strconv.Atoi(pos)
		n, e2 := strconv.Atoi(size)
		if !known || kind == "" || e1 != nil || e2 != nil || i < 0 || i >= n || n > len(counts) {
			return h, invalid
		}
		group := groups[index]
		if group == nil {
			if n > len(pool) {
				return h, invalid
			}
			group, pool = pool[:n:n], pool[n:]
			groups[index] = group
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
			if a.kind == "entry" {
				i++
				if i == len(g) || g[i].kind != "header" || g[i].value < a.value {
					return h, invalid
				}
				h.visits[k] = append(h.visits[k], loopVisit{a.value, g[i].value})
				continue
			}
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
