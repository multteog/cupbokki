// Command cupbokki turns bokki script and WebAssembly text into WebAssembly binaries.
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
