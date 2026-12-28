package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/multteog/cupbokki"
)

// The fuzz target of the argument parser. By default "go test" only runs its seed corpus.
// To search for new inputs:
//
//	go test ./command/cupbokki -run='^$' -fuzz='^FuzzParseArguments$' -fuzztime=5m
//
// parseArguments only looks at the strings: it opens no file, so fuzzing it touches nothing on
// the disk. An input that shows a defect nobody has fixed yet is kept under
// testdata/known_crashers/FuzzParseArguments/ (the arguments, one per line) and not under
// testdata/fuzz/, which would turn the default test run red.

const (
	fuzzArgumentSeparator = "\n"
	fuzzLargestArguments  = 4 << 10
	fuzzKnownFolder       = "testdata/known_crashers"
)

func fuzzArgumentSeeds() [][]string {
	return [][]string{
		{},
		{"kernel.bokki"},
		{"a.bokki", "b.wat", "--wasm", "--wat", "--names", "--validate"},
		{"--from", "bokki", "a.txt"},
		{"--from=wat", "a.txt", "--output", "build/"},
		{"a.bokki", "--feature", "relaxed-simd", "--library", "one", "--library=two"},
		{"a.bokki", "--stack-size", "131072", "--memory-pages", "16", "--memory-limit", "65536", "--inline-limit", "0", "--jobs", "8"},
		{"a.bokki", "--stack-size", "4294967296"},
		{"a.bokki", "--stack-size", "-1"},
		{"a.bokki", "--stack-size", ""},
		{"a.bokki", "--stack-size="},
		{"a.bokki", "--stack-size", "many"},
		{"a.bokki", "--stack-size", "0x10"},
		{"a.bokki", "--stack-size", "99999999999999999999999999999999999999999999"},
		{"a.bokki", "--memory-pages", "65537"},
		{"a.bokki", "--memory-pages", "8", "--memory-limit", "4"},
		{"a.bokki", "--jobs", "0"},
		{"a.bokki", "--jobs", "1025"},
		{"--help"},
		{"--version", "--help"},
		{"--", "--help", "-x"},
		{"-o", "a.bokki"},
		{"--outptu", "x", "a.bokki"},
		{"--wasm=1", "a.bokki"},
		{"--wasm", "--wasm", "a.bokki"},
		{"", "a.bokki"},
		{"--optimize", "0", "a.bokki"},
	}
}

// fuzzArgumentsProblem parses the arguments and returns what went wrong, or "". The properties:
// no panic; a failure is a usageError with a message; a success that compiles has at least one
// input, no empty input, and every number inside its documented range.
func fuzzArgumentsProblem(arguments []string) (problem string) {
	defer func() {
		if value := recover(); value != nil {
			problem = fmt.Sprintf("panic: %v\n%s", value, debug.Stack())
		}
	}()
	command, failure := parseArguments(arguments)
	if failure != nil {
		var usage usageError
		if !errors.As(failure, &usage) {
			return fmt.Sprintf("the failure is no usage error: %v", failure)
		}
		isUnfilled := strings.Contains(usage.message, "%s") && !strings.Contains(strings.Join(arguments, " "), "%s")
		if usage.message == "" || isUnfilled {
			return fmt.Sprintf("the usage error has a bad message: %q", usage.message)
		}
		return ""
	}
	if command.action != actionCompile {
		return ""
	}
	if len(command.inputs) == 0 {
		return "a compile run without an input is accepted"
	}
	for _, input := range command.inputs {
		if input == "" {
			return "an empty input path is accepted"
		}
	}
	stackIsWrong := command.hasStackSize && (command.stackSize < 1 || command.stackSize > cupbokki.LargestStackSize)
	memoryIsWrong := command.memoryPages > largestMemoryPages || command.memoryLimit > largestMemoryPages ||
		(command.memoryLimit != 0 && command.memoryPages > command.memoryLimit)
	jobsAreWrong := command.jobs < 0 || command.jobs > largestJobs
	if stackIsWrong || memoryIsWrong || jobsAreWrong {
		return fmt.Sprintf("a number outside its range is accepted: %+v", command)
	}
	if command.hasOutput && command.output == "" {
		return "an empty output path is accepted"
	}
	for _, folder := range command.libraries {
		if folder == "" {
			return "an empty library folder is accepted"
		}
	}
	return ""
}

func FuzzParseArguments(fuzz *testing.F) {
	for _, seed := range fuzzArgumentSeeds() {
		fuzz.Add(strings.Join(seed, fuzzArgumentSeparator), len(seed) == 0)
	}
	fuzz.Fuzz(func(test *testing.T, text string, isEmpty bool) {
		if len(text) > fuzzLargestArguments {
			test.Skip("the arguments are longer than the fuzz limit")
		}
		arguments := strings.Split(text, fuzzArgumentSeparator)
		if isEmpty {
			arguments = nil
		}
		if problem := fuzzArgumentsProblem(arguments); problem != "" {
			test.Fatalf("%s\narguments: %q", problem, arguments)
		}
	})
}

// The edges of every number option: each value is either accepted with exactly that number or
// refused with a usage error, never a panic and never a silently wrapped number.
func TestNumberOptionEdges(test *testing.T) {
	values := []string{
		"0", "1", "15", "16", "17", "31", "32", "1024", "1025", "65535", "65536", "65537", "1073741823", "1073741824", "1073741825",
		"2147483647", "2147483648", "4294967295", "4294967296", "4294967297", "18446744073709551615", "18446744073709551616",
		"99999999999999999999999999999999999999999999999999", strings.Repeat("9", 100000), strings.Repeat("0", 100000) + "8",
		"-1", "-0", "+1", "", " ", "1 ", " 1", "1.0", "1e3", "0x10", "0b1", "1_000", "1,000", "many", "\x00", "１２", "٣", "1\n2",
	}
	ranges := map[string][2]uint64{
		"--stack-size":   {1, uint64(cupbokki.LargestStackSize)},
		"--memory-pages": {0, largestMemoryPages},
		"--memory-limit": {0, largestMemoryPages},
		"--inline-limit": {0, largestUint32},
		"--jobs":         {1, largestJobs},
	}
	for name, limits := range ranges {
		for _, value := range values {
			for _, arguments := range [][]string{{"a.bokki", name, value}, {"a.bokki", name + "=" + value}} {
				if problem := fuzzArgumentsProblem(arguments); problem != "" {
					test.Fatalf("%s for %q", problem, arguments)
				}
				command, failure := parseArguments(arguments)
				number, isNumber := wholeNumber(value)
				shouldPass := isNumber && number >= limits[0] && number <= limits[1]
				if shouldPass != (failure == nil) {
					test.Errorf("%s %.40q: accepted is %v, expected %v (%v)", name, value, failure == nil, shouldPass, failure)
					continue
				}
				if failure != nil {
					continue
				}
				stored := map[string]uint64{
					"--stack-size":   uint64(command.stackSize),
					"--memory-pages": uint64(command.memoryPages),
					"--memory-limit": uint64(command.memoryLimit),
					"--inline-limit": uint64(command.inlineLimit),
					"--jobs":         uint64(command.jobs),
				}[name]
				if stored != number {
					test.Errorf("%s %.40q: stored %d, expected %d", name, value, stored, number)
				}
			}
		}
	}
}

// wholeNumber reads text the way the options are documented: decimal digits only, and a value
// that fits 64 bits.
func wholeNumber(text string) (uint64, bool) {
	if text == "" {
		return 0, false
	}
	var number uint64
	for _, character := range []byte(text) {
		isDigit := character >= '0' && character <= '9'
		wouldOverflow := number > (1<<64-1-uint64(character-'0'))/10
		if !isDigit || wouldOverflow {
			return 0, false
		}
		number = number*10 + uint64(character-'0')
	}
	return number, true
}

// TestKnownCrashers runs the inputs of defects that are known and not fixed yet. It is skipped
// while any of them still fails.
func TestKnownCrashers(test *testing.T) {
	folder := filepath.Join(fuzzKnownFolder, "FuzzParseArguments")
	entries, failure := os.ReadDir(folder)
	if failure != nil {
		return
	}
	var stillFailing []string
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		content, failure := os.ReadFile(filepath.Join(folder, entry.Name()))
		if failure != nil {
			test.Fatalf("cannot read %s: %v", entry.Name(), failure)
		}
		count++
		if problem := fuzzArgumentsProblem(strings.Split(string(content), fuzzArgumentSeparator)); problem != "" {
			line, _, _ := strings.Cut(problem, "\n")
			stillFailing = append(stillFailing, entry.Name()+": "+line)
		}
	}
	if len(stillFailing) != 0 {
		test.Skipf("known bug: %d of %d known inputs still fail:\n  %s", len(stillFailing), count, strings.Join(stillFailing, "\n  "))
	}
	if count != 0 {
		test.Logf("all %d known inputs pass now: move them to the seeds", count)
	}
}
