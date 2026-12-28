package differential

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const (
	defaultPrograms = 3000
	defaultSeed     = 20261227
	batchSize       = 100
	// reductionLimit bounds the trials spent on making one failing program smaller.
	reductionLimit = 700
	// reductionsPerRun bounds how many failing programs one run reduces; the others are
	// saved as they were generated.
	reductionsPerRun = 6
)

func environmentNumber(test testing.TB, name string, fallback uint64) uint64 {
	text := os.Getenv(name)
	if text == "" {
		return fallback
	}
	value, failure := strconv.ParseUint(text, 10, 64)
	if failure != nil {
		test.Fatalf("%s must be a number, not %q", name, text)
	}
	return value
}

// TestDifferential generates programs, compiles each in every configuration and compares
// what the modules do in Node.js with the JavaScript model of the same program.
//
// CUPBOKKI_DIFFERENTIAL_PROGRAMS sets how many programs run, CUPBOKKI_DIFFERENTIAL_SEED the
// seed, CUPBOKKI_DIFFERENTIAL_FIRST the index of the first program and
// CUPBOKKI_DIFFERENTIAL_REDUCTIONS how many failing programs are reduced at most. A failing program is
// reduced and saved below failures/ with what the model expected.
func TestDifferential(test *testing.T) {
	nodePath, lookupFailure := exec.LookPath("node")
	if lookupFailure != nil {
		test.Skip("node is not on PATH; skipping the comparison against a real WebAssembly engine")
	}
	total := environmentNumber(test, "CUPBOKKI_DIFFERENTIAL_PROGRAMS", defaultPrograms)
	seed := environmentNumber(test, "CUPBOKKI_DIFFERENTIAL_SEED", defaultSeed)
	first := environmentNumber(test, "CUPBOKKI_DIFFERENTIAL_FIRST", 0)
	reductionsAllowed := int(environmentNumber(test, "CUPBOKKI_DIFFERENTIAL_REDUCTIONS", reductionsPerRun))
	var lock sync.Mutex
	reductions := 0
	traps := 0
	failures := 0
	test.Run("programs", func(group *testing.T) {
		for start := first; start < first+total; start += batchSize {
			end := min(start+batchSize, first+total)
			group.Run(strconv.FormatUint(start, 10), func(batch *testing.T) {
				batch.Parallel()
				candidates := make([]*candidate, 0, end-start)
				for index := start; index < end; index++ {
					name := "seed" + strconv.FormatUint(seed, 10) + "_" + strconv.FormatUint(index, 10)
					candidates = append(candidates, prepare(name, generateProgram(seed, index)))
				}
				runCandidates(batch, nodePath, candidates)
				for offset, item := range candidates {
					if strings.HasPrefix(item.outcome, "trap:") {
						lock.Lock()
						traps++
						lock.Unlock()
					}
					if item.kind == "" {
						continue
					}
					lock.Lock()
					failures++
					mayReduce := reductions < reductionsAllowed
					if mayReduce {
						reductions++
					}
					lock.Unlock()
					note := "as generated"
					saved := item
					if mayReduce {
						shrinker := &reducer{test: batch, nodePath: nodePath, name: item.name, signature: signatureOf(item), limit: reductionLimit}
						reduced := shrinker.reduce(generateProgram(seed, start+uint64(offset)))
						if signatureOf(reduced) == shrinker.signature {
							saved = reduced
							note = "reduced in " + strconv.Itoa(shrinker.trials) + " trials"
						}
					}
					directory := writeFailure(batch, saved, note)
					batch.Errorf("program %s fails (%s), saved in %s (%s):\n%s", item.name, item.kind, directory, note, strings.Join(item.problems, "\n"))
				}
			})
		}
	})
	test.Logf("%d programs with seed %d from index %d: %d failures, %d programs end in a trap", total, seed, first, failures, traps)
}
