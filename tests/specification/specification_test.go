package specification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/multteog/cupbokki/internal/verify"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
)

type command struct {
	binaryInput bool
	Kind, Name  string
	Bytes       []byte
	Original    []byte
	Terms       []any
	Bridges     map[string]bridge
}

func prepareBinary(action command, content []byte, path string) (command, string) {
	action.binaryInput = true
	module, failure := wasm.DecodeModule(content)
	if failure != nil {
		if _, limited := failure.(wasm.LocalLimitError); !limited && action.Kind == "assert_malformed" {
			return action, "binary-malformed"
		}
		return action, failure.Error()
	}
	if action.Kind == "assert_malformed" {
		return action, "decoder accepted malformed binary"
	}
	encoded := wasm.Encode(module, wasm.EncodeOptions{}, nil)
	if !bytes.Equal(content, encoded) {
		offset := 0
		for offset < len(content) && offset < len(encoded) && content[offset] == encoded[offset] {
			offset++
		}
		return action, fmt.Sprintf("binary round trip differs at byte %d (length %d -> %d)", offset, len(content), len(encoded))
	}
	problems := wasm.Validate(module, path, nil)
	if action.Kind == "assert_invalid" {
		if len(problems) == 0 {
			return action, "validator accepted invalid binary"
		}
		return action, "binary-invalid"
	}
	if len(problems) > 0 {
		return action, problems[0].Code + " " + problems[0].Message
	}
	action.Original = content
	action.Bytes = encoded
	action.Bridges = bridges(module)
	return action, "binary-valid"
}

func prepare(value expression, path string) (command, string) {
	action := command{Kind: value.head()}
	module := value
	switch action.Kind {
	case "assert_invalid", "assert_malformed", "assert_trap", "assert_unlinkable":
		module = value.children[1]
		if module.head() != "module" {
			action.Terms = value.terms()
			return action, ""
		}
	case "module":
	case "invoke", "register", "assert_return", "assert_exhaustion":
		action.Terms = value.terms()
		return action, ""
	default:
		return action, "unknown command"
	}
	fields := module.children[1:]
	if len(fields) > 0 && strings.HasPrefix(fields[0].raw, "$") {
		action.Name = fields[0].raw
		fields = fields[1:]
	}
	source := module.raw
	if len(fields) > 0 && (fields[0].raw == "quote" || fields[0].raw == "binary") {
		var content strings.Builder
		for _, field := range fields[1:] {
			content.WriteString(decode(field.raw))
		}
		if fields[0].raw == "binary" {
			return prepareBinary(action, []byte(content.String()), path)
		}
		source = content.String()
	}
	assembled, messages := wat.Assemble([]byte(source), path, nil)
	if assembled == nil {
		if action.Kind == "assert_invalid" || action.Kind == "assert_malformed" {
			return action, "assembly"
		}
		return action, messages[0].Code + " " + messages[0].Message
	}
	if problems := wasm.Validate(assembled, path, nil); len(problems) > 0 {
		if action.Kind == "assert_invalid" {
			return action, "validation"
		}
		if action.Kind == "assert_malformed" {
			return action, "late"
		}
		return action, problems[0].Code + " " + problems[0].Message
	}
	if action.Kind == "assert_invalid" || action.Kind == "assert_malformed" {
		return action, "unexpected acceptance"
	}
	action.Bytes = wasm.Encode(assembled, wasm.EncodeOptions{}, nil)
	decoded, failure := wasm.DecodeModule(action.Bytes)
	if failure != nil {
		return action, failure.Error()
	}
	if !bytes.Equal(action.Bytes, wasm.Encode(decoded, wasm.EncodeOptions{}, nil)) {
		return action, "binary round trip changed bytes"
	}
	printed := wat.Print(assembled, nil)
	restored, messages := wat.Assemble(printed, path, nil)
	if restored == nil {
		return action, "print " + messages[0].Code + " " + messages[0].Message
	}
	if !bytes.Equal(action.Bytes, wasm.Encode(restored, wasm.EncodeOptions{}, nil)) {
		return action, "round trip changed bytes"
	}
	action.Bridges = bridges(assembled)
	return action, ""
}

func TestSpecification(test *testing.T) {
	runner, failure := os.ReadFile("runner.mjs")
	if failure != nil {
		test.Fatal(failure)
	}
	root := "testdata/testsuite"
	if _, failure := os.Stat(root); os.IsNotExist(failure) {
		test.Skip("WebAssembly testsuite absent")
	}
	coverage, failure := os.ReadFile("coverage.txt")
	if failure != nil {
		test.Fatal(failure)
	}
	expected := map[string]string{}
	for row := range strings.Lines(string(coverage)) {
		name, _, _ := strings.Cut(row, " ")
		expected[name] = strings.TrimSpace(row)
	}
	for _, directory := range []string{root, root + "/proposals/relaxed-simd"} {
		paths, failure := filepath.Glob(directory + "/*.wast")
		if failure != nil || (directory == root && len(paths) != 148) || (directory != root && len(paths) != 7) {
			test.Fatalf("missing scripts in %s", directory)
		}
		for _, path := range paths {
			test.Run(filepath.Base(path), func(test *testing.T) {
				test.Parallel()
				source, failure := os.ReadFile(path)
				if failure != nil {
					test.Fatal(failure)
				}
				input := reader{string(source), 0, 1, test}
				values := input.read(false)
				if filepath.Base(path) == "inline-module.wast" {
					values = []expression{{string(source), 1, []expression{{raw: "module"}}}}
				}
				var observed strings.Builder
				fmt.Fprintf(&observed, "%s %d", filepath.Base(path), len(values))
				commands := make([]command, len(values))
				statuses := make([]string, len(values))
				for index, value := range values {
					commands[index], statuses[index] = prepare(value, path)
					if commands[index].binaryInput {
						fmt.Fprintf(&observed, " %d", value.line)
					}
				}
				if observed.String() != expected[filepath.Base(path)] {
					test.Errorf("command count or binary coverage changed: %s", observed.String())
				}
				data, failure := json.Marshal(commands)
				if failure != nil {
					test.Fatal(failure)
				}
				output := verify.Node(test, string(runner), map[string][]byte{"commands.json": data})
				var errors map[int]string
				if failure := json.Unmarshal([]byte(output), &errors); failure != nil {
					test.Fatal(failure)
				}
				counts := map[string]int{}
				for index, value := range values {
					status := statuses[index]
					if message, found := errors[index]; found && (status == "" || status == "binary-valid") {
						status = message
					}
					switch status {
					case "":
						status = "pass"
					case "assembly", "validation", "binary-malformed", "binary-invalid", "binary-valid":
					default:
						first, _, _ := strings.Cut(value.raw, "\n")
						test.Errorf("%s:%d %.140s => %s", filepath.Base(path), value.line, strings.TrimSpace(first), status)
						status = "fail"
					}
					counts[fmt.Sprintf("%s/%s", value.head(), status)]++
				}
				test.Logf("counts %s %v", filepath.Base(path), counts)
			})
		}
	}
}
