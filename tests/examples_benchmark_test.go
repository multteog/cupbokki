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
	benchmarkCompileExamples(b, false, "")
}

func BenchmarkCompileExamplesLevel2(b *testing.B) {
	benchmarkCompileExamples(b, true, "")
}

func BenchmarkCompileExamplesPGO(b *testing.B) {
	dir := os.Getenv("CUPBOKKI_BENCH_PROFILES")
	if !filepath.IsAbs(dir) {
		b.Skip("set CUPBOKKI_BENCH_PROFILES to an absolute directory of training profiles")
	}
	benchmarkCompileExamples(b, true, dir)
}

func benchmarkCompileExamples(b *testing.B, level2 bool, profiles string) {
	root := filepath.Join("..", "examples")
	paths, err := filepath.Glob(filepath.Join(root, "example-*", "scene.bokki"))
	if err != nil || len(paths) == 0 {
		b.Fatalf("finding example sources: %v (%d paths)", err, len(paths))
	}
	files := make(map[string][]byte)
	options := cupbokki.DefaultOptions()
	options.Jobs = 1
	options.Validate = true
	options.OptimizeLoops = level2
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
			if err := json.Unmarshal(settings, &build); err != nil {
				b.Fatal(err)
			}
			for flags := build.Flags; len(flags) > 0; {
				switch {
				case len(flags) >= 2 && flags[0] == "--optimize" && flags[1] == "2":
					scene.OptimizeLoops = true
					flags = flags[2:]
				case flags[0] == "--shrink":
					// Profile-guided inlining and size mode are mutually exclusive.
					scene.Shrink = profiles == ""
					flags = flags[1:]
				case len(flags) >= 2 && flags[0] == "--inline-limit":
					limit, err := strconv.ParseUint(flags[1], 10, 32)
					if err != nil {
						b.Fatal(err)
					}
					scene.InlineLimit = uint32(limit)
					flags = flags[2:]
				default:
					b.Fatalf("%s: unsupported build settings %s", path, settings)
				}
			}
		} else if !os.IsNotExist(err) {
			b.Fatal(err)
		}
		if profiles != "" {
			profile := filepath.Join(profiles, filepath.Base(filepath.Dir(path))+".json")
			counts, err := os.ReadFile(profile)
			if err != nil {
				b.Fatal(err)
			}
			if err := json.Unmarshal(counts, &scene.Profile); err != nil || len(scene.Profile) == 0 {
				b.Fatalf("%s: invalid profile", profile)
			}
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
