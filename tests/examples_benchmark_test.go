package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/multteog/cupbokki"
)

// BenchmarkCompileExamples measures one complete set of validated modules.
// Resolve imports before timing so filesystem caches do not affect the result.
func BenchmarkCompileExamples(b *testing.B) {
	root := filepath.Join("..", "examples")
	paths, err := filepath.Glob(filepath.Join(root, "example-*", "scene.bokki"))
	if err != nil || len(paths) == 0 {
		b.Fatalf("finding example sources: %v (%d paths)", err, len(paths))
	}
	files := make(map[string][]byte)
	options := cupbokki.DefaultOptions()
	options.Jobs = 1
	options.Validate = true
	options.Libraries = []string{filepath.Join(root, "common"), filepath.Join(root, "engine")}
	options.ReadFile = func(path string) ([]byte, bool) {
		data, cached := files[path]
		if !cached {
			data, _ = os.ReadFile(path)
			files[path] = data
		}
		return data, data != nil
	}
	var scenes []cupbokki.Options
	for _, path := range paths {
		scene := options
		scene.Path = path
		settings, err := os.ReadFile(filepath.Join(filepath.Dir(path), "build.json"))
		if err == nil {
			var build struct{ Flags []string }
			if json.Unmarshal(settings, &build) != nil || len(build.Flags) != 2 || build.Flags[0] != "--inline-limit" {
				b.Fatalf("%s: unsupported build settings %s", path, settings)
			}
			limit, err := strconv.ParseUint(build.Flags[1], 10, 32)
			if err != nil {
				b.Fatal(err)
			}
			scene.InlineLimit = uint32(limit)
		} else if !os.IsNotExist(err) {
			b.Fatal(err)
		}
		scenes = append(scenes, scene)
	}
	compile := func() int {
		total := 0
		for _, scene := range scenes {
			source, ok := scene.ReadFile(scene.Path)
			if !ok {
				b.Fatal(scene.Path)
			}
			result := cupbokki.CompileBokki(source, scene)
			if !result.Ok {
				b.Fatalf("%s: %v", scene.Path, result.Diagnostics)
			}
			total += len(result.Wasm)
		}
		return total
	}
	size := compile()
	b.ReportAllocs()
	for b.Loop() {
		if compile() != size {
			b.Fatal("inconsistent module size")
		}
	}
	b.ReportMetric(float64(size), "wasm-B/op")
}
