package specification

import (
	"strconv"
	"strings"
	"testing"
)

type expression struct {
	raw      string
	line     int
	children []expression
}

func (value expression) head() string { return value.children[0].raw }
func (value expression) terms() []any {
	result := make([]any, len(value.children))
	for index, child := range value.children {
		switch {
		case child.children != nil:
			result[index] = child.terms()
		case strings.HasPrefix(child.raw, "\""):
			result[index] = decode(child.raw)
		default:
			result[index] = child.raw
		}
	}
	return result
}

func decode(quoted string) string {
	var output strings.Builder
	for rest := quoted[1 : len(quoted)-1]; len(rest) > 0; {
		if rest[0] != '\\' {
			output.WriteByte(rest[0])
			rest = rest[1:]
			continue
		}
		rest = rest[1:]
		switch rest[0] {
		case 'u':
			end := strings.IndexByte(rest, '}')
			code, failure := strconv.ParseUint(strings.ReplaceAll(rest[2:end], "_", ""), 16, 32)
			if failure != nil {
				panic(failure)
			}
			output.WriteRune(rune(code))
			rest = rest[end+1:]
		case 't', 'r', 'n', '\\', '"', '\'':
			output.WriteByte(map[byte]byte{'t': '\t', 'r': '\r', 'n': '\n', '\\': '\\', '"': '"', '\'': '\''}[rest[0]])
			rest = rest[1:]
		default:
			number, failure := strconv.ParseUint(rest[:2], 16, 8)
			if failure != nil {
				panic(failure)
			}
			output.WriteByte(byte(number))
			rest = rest[2:]
		}
	}
	return output.String()
}

type reader struct {
	source         string
	position, line int
	test           *testing.T
}

func (input *reader) advance() {
	if input.position >= len(input.source) {
		input.test.Fatalf("unexpected end at line %d", input.line)
	}
	if input.starts("\n") || (input.starts("\r") && !input.starts("\r\n")) {
		input.line++
	}
	input.position++
}

func (input *reader) starts(prefix string) bool {
	return strings.HasPrefix(input.source[input.position:], prefix)
}

func (input *reader) read(nested bool) []expression {
	var values []expression
	for input.position < len(input.source) {
		start := input.position
		line := input.line
		var children []expression
		switch {
		case input.starts(";;"):
			for input.position < len(input.source) && !input.starts("\n") && !input.starts("\r") {
				input.advance()
			}
			continue
		case input.starts("(;"):
			input.position += 2
			for depth := 1; depth > 0; {
				switch {
				case input.starts("(;"):
					depth++
					input.position += 2
				case input.starts(";)"):
					depth--
					input.position += 2
				default:
					input.advance()
				}
			}
			continue
		case input.starts(")"):
			if !nested {
				input.test.Fatalf("unexpected ) at %d", line)
			}
			input.advance()
			return values
		case input.starts("("):
			input.advance()
			children = input.read(true)
		case input.starts("\""):
			input.advance()
			for !input.starts("\"") {
				if input.starts("\\") {
					input.advance()
				}
				input.advance()
			}
			input.advance()
		case strings.ContainsRune(" \t\r\n", rune(input.source[start])):
			input.advance()
			continue
		default:
			for input.position < len(input.source) && !strings.ContainsRune("()\"; \t\n\r", rune(input.source[input.position])) {
				input.advance()
			}
			if input.position == start {
				input.test.Fatalf("unexpected delimiter at %d", line)
			}
		}
		values = append(values, expression{input.source[start:input.position], line, children})
	}
	if nested {
		input.test.Fatalf("missing ) at line %d", input.line)
	}
	return values
}
