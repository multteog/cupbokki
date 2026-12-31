package bokki

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/multteog/cupbokki/internal/wasm"
)

// DebugInfo holds locations in code-section order. The normal pipeline
// never inserts markers and never retains source files after compilation.
type DebugInfo struct {
	SHA256    string          `json:"sha256"`
	Functions []debugFunction `json:"functions"`
	lines     map[string][]sourcePosition
}
type debugFunction struct {
	Index   uint32       `json:"index"`
	Name    string       `json:"name"`
	File    string       `json:"file"`
	End     int          `json:"end"`
	Entries []debugEntry `json:"entries"`
	length  int
}
type debugEntry struct {
	Offset int    `json:"offset"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Trap   string `json:"trap,omitempty"`
}

// Nop isn't otherwise emitted by the bokki generator. Keep markers in
// the instruction stream until indirect call type indices are finalized.
// Markers are stack neutral and removed before validation or encoding.
func (g *generator) markSource(offset uint32, kind int64) {
	g.body.Op(wasm.OpNop)
	g.body.OpI64(wasm.OpI64Const, kind<<32|int64(offset))
	g.body.Op(wasm.OpDrop)
}

// Checkpoints bound the cost of decoding columns even for generated sources
// that put thousands of statements on a single line.
type sourcePosition struct{ offset, line, column int }

func (d *DebugInfo) positions(path string, source []byte) []sourcePosition {
	if d.lines == nil {
		d.lines = make(map[string][]sourcePosition)
	}
	if cached := d.lines[path]; cached != nil {
		return cached
	}
	pos := sourcePosition{0, 1, 1}
	points := []sourcePosition{pos}
	for pos.offset < len(source) {
		r, width := utf8.DecodeRune(source[pos.offset:])
		pos.offset += width
		pos.column++
		if r == '\n' {
			pos.line++
			pos.column = 1
		}
		if pos.column == 1 || pos.offset-points[len(points)-1].offset >= 256 {
			points = append(points, pos)
		}
	}
	d.lines[path] = points
	return points
}

func debugLocation(points []sourcePosition, source []byte, at int) debugEntry {
	i := sort.Search(len(points), func(i int) bool { return points[i].offset > at })
	p := points[i-1]
	return debugEntry{Line: p.line, Column: p.column + utf8.RuneCount(source[p.offset:at])}
}

func (d *DebugInfo) extract(code []byte, name string, index uint32, path string, source []byte) []byte {
	f := debugFunction{Name: name, Index: index, File: path}
	points := d.positions(path, source)
	var loc debugEntry
	var reason string
	reasons := [...]string{"", "null-pointer", "negative-index", "index-out-of-bounds", "address-overflow", "stack-overflow"}
	out := code[:0]
	for pos := 0; pos < len(code); {
		op, next, ok := wasm.Decode(code, pos)
		if !ok {
			panic("invalid debug instruction")
		}
		if op.Opcode == wasm.OpNop {
			arg, end, ok := wasm.Decode(code, next)
			if !ok || arg.Opcode != wasm.OpI64Const || end >= len(code) || code[end] != byte(wasm.OpDrop) {
				panic("invalid debug marker")
			}
			kind := arg.I64 >> 32
			if kind != 0 {
				reason = reasons[kind]
			} else {
				at := int(uint32(arg.I64))
				loc = debugLocation(points, source, at)
			}
			pos = end + 1
			continue
		}
		if loc.Line > 0 {
			entry := loc
			if op.Opcode == wasm.OpUnreachable {
				entry.Trap = reason
				if entry.Trap == "" {
					entry.Trap = "unreachable"
				}
				reason = ""
			}
			n := len(f.Entries)
			if n == 0 || f.Entries[n-1].Line != entry.Line || f.Entries[n-1].Column != entry.Column || f.Entries[n-1].Trap != entry.Trap {
				entry.Offset = len(out)
				f.Entries = append(f.Entries, entry)
			}
		}
		out = append(out, code[pos:next]...)
		pos = next
	}
	f.length = len(out)
	d.Functions = append(d.Functions, f)
	return out
}

// Resolve instruction offsets from the final binary, including the LEB
// length fields and compressed local declarations for each function.
func (d *DebugInfo) Encode(module []byte) []byte {
	d.SHA256 = fmt.Sprintf("%x", sha256.Sum256(module))
	pos := 8
	read := func() int {
		n, k := binary.Uvarint(module[pos:])
		if k <= 0 {
			panic("bad debug offset")
		}
		pos += k
		return int(n)
	}
	for pos < len(module) {
		id := module[pos]
		pos++
		size := read()
		if id != 10 {
			pos += size
			continue
		}
		if read() != len(d.Functions) {
			panic("debug function count")
		}
		for i := range d.Functions {
			f := &d.Functions[i]
			n := read()
			pos += n
			f.End = pos - 1
			for j := range f.Entries {
				f.Entries[j].Offset += f.End - f.length
			}
		}
		break
	}
	b, err := json.Marshal(d)
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

//go:embed debug.mjs
var debugHooks []byte

func WithDebugHooks(js, sourceMap []byte) []byte {
	hooks := bytes.Replace(debugHooks, []byte("/*SOURCE_MAP*/"), sourceMap, 1)
	return bytes.Replace(js, []byte("\nconst debugHooks = null;"), append([]byte{'\n'}, hooks...), 1)
}
