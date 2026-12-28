package differential

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// TestDump writes the programs named by CUPBOKKI_DIFFERENTIAL_DUMP (a folder) for reading:
// CUPBOKKI_DIFFERENTIAL_PROGRAMS programs from CUPBOKKI_DIFFERENTIAL_FIRST on.
func TestDump(test *testing.T) {
	directory := os.Getenv("CUPBOKKI_DIFFERENTIAL_DUMP")
	if directory == "" {
		test.Skip("CUPBOKKI_DIFFERENTIAL_DUMP is not set")
	}
	total := environmentNumber(test, "CUPBOKKI_DIFFERENTIAL_PROGRAMS", 1)
	seed := environmentNumber(test, "CUPBOKKI_DIFFERENTIAL_SEED", defaultSeed)
	first := environmentNumber(test, "CUPBOKKI_DIFFERENTIAL_FIRST", 0)
	for index := first; index < first+total; index++ {
		item := generateProgram(seed, index)
		folder := filepath.Join(directory, strconv.FormatUint(index, 10))
		if failure := os.MkdirAll(folder, 0o755); failure != nil {
			test.Fatal(failure)
		}
		for name, text := range printBokki(item) {
			os.WriteFile(filepath.Join(folder, name), []byte(text), 0o644)
		}
		os.WriteFile(filepath.Join(folder, "model.js"), []byte(printJavascript(item)), 0o644)
	}
}
