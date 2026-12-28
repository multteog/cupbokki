package diagnostic

import (
	"strings"
	"testing"
)

func TestLocatorMatchesLocate(test *testing.T) {
	for _, text := range []string{
		"", strings.Repeat("a", 1024),
		strings.Repeat("한", 85) + "🌊" + strings.Repeat("字\r\nあ\xff\x80", 110),
		strings.Repeat("한글\n", 300),
	} {
		source := []byte(text)
		var locator Locator
		for offset := len(source) + 1; offset >= -1; offset-- {
			line, column := locator.Locate(source, offset)
			wantedLine, wantedColumn := Locate(source, offset)
			if line != wantedLine || column != wantedColumn {
				test.Fatalf("offset %d: got %d:%d, want %d:%d", offset, line, column, wantedLine, wantedColumn)
			}
		}
	}
}
