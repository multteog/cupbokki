package bokki

import (
	"strings"
	"testing"
)

func TestDebugUnicodeColumns(t *testing.T) {
	d := new(DebugInfo)
	source := []byte(strings.Repeat("가", 1000) + "\r\n山a\n")
	points := d.positions("test.bokki", source)
	for _, c := range []struct{ offset, line, column int }{{0, 1, 1}, {255, 1, 86}, {258, 1, 87}, {3000, 1, 1001}, {3002, 2, 1}, {3005, 2, 2}, {3007, 3, 1}} {
		got := debugLocation(points, source, c.offset)
		if got.Line != c.line || got.Column != c.column {
			t.Errorf("offset %d: got %d,%d, want %d,%d", c.offset, got.Line, got.Column, c.line, c.column)
		}
	}
}
