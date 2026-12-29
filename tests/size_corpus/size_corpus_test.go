// Package size_corpus keeps a set of realistic programs whose output size and behaviour are pinned.
package size_corpus

import (
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/verify"
)

// mostBytes is the largest module each program of the corpus may compile to with the default
// options. The programs that import a standard module have room for changes of that module.
var mostBytes = map[string]int{
	"hashing":    1150,
	"image":      1430,
	"lib_heap":   370,
	"lib_math":   2850,
	"lib_math64": 6900,
	"lib_text":   6800,
	"one":        50,
	"particles":  1260,
	"physics":    1360,
	"simd":       1260,
	"textapp":    6800,
	"tilemap":    1600,
	"vecmath":    1980,
}

// mostBytesInTotal bounds the sum over the corpus.
const mostBytesInTotal = 33000

type configuration struct {
	prefix        string
	unoptimized   bool
	shrink        bool
	optimizeLoops bool
	inlineLimit   uint32
}

func compileCorpusProgram(test *testing.T, name string, chosen configuration) []byte {
	test.Helper()
	source, readFailure := os.ReadFile(name + ".bokki")
	if readFailure != nil {
		test.Fatal(readFailure)
	}
	options := cupbokki.DefaultOptions()
	options.Path = name + ".bokki"
	options.Validate = true
	options.Unoptimized = chosen.unoptimized
	options.Shrink = chosen.shrink
	options.OptimizeLoops = chosen.optimizeLoops
	options.InlineLimit = chosen.inlineLimit
	result := cupbokki.CompileBokki(source, options)
	if !result.Ok || len(result.Diagnostics) != 0 {
		test.Fatalf("%s does not compile: %v", name, result.Diagnostics)
	}
	return result.Wasm
}

func corpusNames() []string {
	names := make([]string, 0, len(mostBytes))
	for name := range mostBytes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func TestCorpusStaysSmall(test *testing.T) {
	test.Parallel()
	total := 0
	for _, name := range corpusNames() {
		size := len(compileCorpusProgram(test, name, configuration{inlineLimit: cupbokki.DefaultOptions().InlineLimit}))
		total += size
		test.Log(name + ": " + strconv.Itoa(size) + " bytes")
		if size > mostBytes[name] {
			test.Errorf("%s has %d bytes, more than %d", name, size, mostBytes[name])
		}
	}
	plainTotal := 0
	for _, name := range corpusNames() {
		plainTotal += len(compileCorpusProgram(test, name, configuration{unoptimized: true, inlineLimit: cupbokki.DefaultOptions().InlineLimit}))
	}
	test.Log("total: " + strconv.Itoa(total) + " bytes, without the size optimizations " + strconv.Itoa(plainTotal))
	if total >= plainTotal {
		test.Errorf("the size optimizations do not make the corpus smaller: %d bytes with them, %d without", total, plainTotal)
	}
	if total > mostBytesInTotal {
		test.Errorf("the corpus has %d bytes, more than %d", total, mostBytesInTotal)
	}
}

// Every program of the corpus gives the same results and leaves the same linear memory behind
// with and without the size optimizations and with and without inlining.
func TestCorpusBehavesTheSameInEveryConfiguration(test *testing.T) {
	test.Parallel()
	script, readFailure := os.ReadFile("fingerprint.mjs")
	if readFailure != nil {
		test.Fatal(readFailure)
	}
	configurations := []configuration{
		{prefix: "default_", inlineLimit: cupbokki.DefaultOptions().InlineLimit},
		{prefix: "unoptimized_", unoptimized: true, inlineLimit: cupbokki.DefaultOptions().InlineLimit},
		{prefix: "shrink_", shrink: true, inlineLimit: cupbokki.DefaultOptions().InlineLimit},
		{prefix: "loops_", optimizeLoops: true, inlineLimit: cupbokki.DefaultOptions().InlineLimit},
		{prefix: "calls_", inlineLimit: 0},
		{prefix: "plain_", unoptimized: true, inlineLimit: 0},
	}
	files := make(map[string][]byte)
	prefixes := make([]string, 0, len(configurations))
	for _, chosen := range configurations {
		prefixes = append(prefixes, `"`+chosen.prefix+`"`)
		for _, name := range corpusNames() {
			files[chosen.prefix+name+".wasm"] = compileCorpusProgram(test, name, chosen)
		}
	}
	output := verify.Node(test, "const prefixes=["+strings.Join(prefixes, ",")+"];\n"+string(script), files)
	fingerprints := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			test.Fatalf("unexpected line of the fingerprint script: %q", line)
		}
		fingerprints[fields[0]] = fields[1] + " " + fields[2]
	}
	for _, name := range corpusNames() {
		wanted, exists := fingerprints[configurations[0].prefix+name]
		if !exists {
			test.Fatalf("the fingerprint script printed nothing for %s", name)
		}
		test.Log(name + " " + wanted)
		for _, chosen := range configurations[1:] {
			if found := fingerprints[chosen.prefix+name]; found != wanted {
				test.Errorf("%s behaves differently in the configuration %q: %s, not %s", name, chosen.prefix, found, wanted)
			}
		}
	}
}
