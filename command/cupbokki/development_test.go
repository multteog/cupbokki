package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/multteog/cupbokki"
)

func TestIncrementalRebuild(t *testing.T) {
	dir := t.TempDir()
	a, b, lib := filepath.Join(dir, "a.bokki"), filepath.Join(dir, "b.bokki"), filepath.Join(dir, "lib")
	dep := filepath.Join(lib, "dep.bokki")
	writeFile(t, a, "import dep \"dep.bokki\"; export i32 f(){return dep.f();}")
	writeFile(t, b, "export i32 g(){return 9;}")
	writeFile(t, dep, "export i32 f(){return 1;}")
	cmd, err := parseArguments([]string{a, b, "--watch", "--library", lib, "--typescript", "--debug"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planOutputs(cmd, false)
	if err != nil {
		t.Fatal(err)
	}
	cmd.changes = &watchState{byInput: make(map[string]map[string]string)}
	check := func(count, want int) {
		t.Helper()
		sub := cmd.changes.dirty(plan)
		if len(sub.inputs) != count {
			t.Fatalf("wanted %d builds: %+v", count, sub.inputs)
		}
		if count == 0 {
			return
		}
		var out bytes.Buffer
		code := buildPlan(toolchain{compileBokki: cupbokki.CompileBokki}, sub, cmd, &out, &errorReporter{output: &out}, 0)
		if code != want {
			t.Fatalf("status %d want %d: %s", code, want, out.String())
		}
	}
	check(2, 0)
	check(0, 0)
	for _, p := range plan.inputs {
		for _, path := range outputsOf(p) {
			if !fileExists(path) {
				t.Fatal(path)
			}
		}
	}
	old := readFile(t, plan.inputs[0].wasmPath)
	writeFile(t, dep, "invalid")
	check(1, 1)
	check(0, 0)
	if readFile(t, plan.inputs[0].wasmPath) != old {
		t.Fatal("failed build replaced previous module")
	}
	writeFile(t, dep, "export i32 f(){return 2;}")
	check(1, 0)
	if readFile(t, plan.inputs[0].wasmPath) == old {
		t.Fatal("edits to imports were ignored")
	}
	// A previously absent local candidate takes priority over the library.
	writeFile(t, filepath.Join(dir, "dep.bokki"), "export i32 f(){return 3;}")
	check(1, 0)
	writeFile(t, dep, "export i32 f(){return 4;}")
	check(0, 0)
	if err := os.Remove(plan.inputs[1].jsPath); err != nil {
		t.Fatal(err)
	}
	check(1, 0)
	check(0, 0)

	// A failed companion must leave the previous build intact. Removing
	// just the obstruction should cause a retry without touching the input.
	p := plan.inputs[1]
	old = readFile(t, p.wasmPath)
	if err := os.Remove(p.jsPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(p.jsPath, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, b, "export i32 g(){return 42;}")
	check(1, exitInputOutputError)
	check(0, 0)
	if readFile(t, p.wasmPath) != old {
		t.Fatal("failed companion replaced previous module")
	}
	if leftovers, err := filepath.Glob(filepath.Join(dir, ".cupbokki-*")); err != nil || len(leftovers) != 0 {
		t.Fatalf("staging files left behind: %v, %v", leftovers, err)
	}
	if err := os.Remove(p.jsPath); err != nil {
		t.Fatal(err)
	}
	check(1, 0)
	check(0, 0)
	if readFile(t, p.wasmPath) == old || !fileExists(p.jsPath) {
		t.Fatal("watch did not recover after the output path was repaired")
	}
}

func TestCompanionOutputRules(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "bar.bokki")
	writeFile(t, src, "export i32 f(){return 1;}")
	for _, args := range [][]string{
		{src, "--js", "--check"}, {src, "--typescript", "--wat"},
		{src, "--debug", "--optimize", "2"}, {src, "--debug", "--profile-generate"},
		{src, "--js", "--output", filepath.Join(dir, "bad.mjs")},
		{"x.wat", "--js"}, {src, "--watch", "--diagnostics", "json"},
	} {
		if result := runTool(args...); result.exitCode != exitUsageError {
			t.Fatalf("%v: %+v", args, result)
		}
	}
	dst := filepath.Join(dir, "new.wasm")
	result := runTool(src, "--output", dst, "--typescript", "--validate")
	if result.exitCode != 0 {
		t.Fatal(result.standardError)
	}
	for _, suffix := range []string{"wasm", "mjs", "d.ts", "d.mts"} {
		if !fileExists(filepath.Join(dir, "new."+suffix)) {
			t.Fatal(suffix)
		}
	}
}
