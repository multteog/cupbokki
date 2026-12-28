// Package library holds the standard bokki script modules that ship inside the executable.
package library

import "embed"

//go:embed *.bokki
var files embed.FS

// Read returns a standard module by file name, such as "heap.bokki".
func Read(name string) ([]byte, bool) {
	content, failure := files.ReadFile(name)
	if failure != nil {
		return nil, false
	}
	return content, true
}
