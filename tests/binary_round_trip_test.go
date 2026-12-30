package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/multteog/cupbokki/internal/parallel"
	"github.com/multteog/cupbokki/internal/wasm"
)

func TestExampleBinaryRoundTrip(test *testing.T) {
	pool := parallel.NewPool(4)
	count, total := 0, 0
	for _, pattern := range []string{
		"../examples/example-*/scene.wasm",
		"../examples/tools/fixtures/*/scene.wasm",
		"../examples/common/tests/build/*.wasm",
	} {
		paths, failure := filepath.Glob(pattern)
		if failure != nil {
			test.Fatal(failure)
		}
		for _, path := range paths {
			content, failure := os.ReadFile(path)
			if failure != nil {
				test.Fatal(failure)
			}
			module, failure := wasm.DecodeModule(content)
			if failure != nil {
				test.Fatalf("%s: %v", path, failure)
			}
			for _, workers := range []*parallel.Pool{nil, pool} {
				if !bytes.Equal(content, wasm.Encode(module, wasm.EncodeOptions{}, workers)) {
					test.Errorf("%s: binary changed with %d workers", path, workers.Jobs())
				}
			}
			count++
			total += len(content)
		}
	}
	if count == 0 {
		test.Skip("no compiled examples available")
	}
	test.Logf("compared %d modules (%d bytes) with 1 and 4 workers", count, total)
}
