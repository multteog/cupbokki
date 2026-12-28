package verify

import "testing"

func TestNodeRunsScriptAndReadsFiles(test *testing.T) {
	output := Node(test, `import { readFileSync } from 'node:fs';
console.log(readFileSync('greeting.txt', 'utf8') + '!')`, map[string][]byte{
		"greeting.txt": []byte("hello"),
	})
	if output != "hello!" {
		test.Fatalf("unexpected output %q", output)
	}
}

func TestModuleInstantiatesEmptyModule(test *testing.T) {
	emptyModule := []byte{0x00, 0x61, 0x73, 0x6D, 0x01, 0x00, 0x00, 0x00}
	output := Module(test, emptyModule, "", `console.log(Object.keys(exports).length)`)
	if output != "0" {
		test.Fatalf("unexpected output %q", output)
	}
}
