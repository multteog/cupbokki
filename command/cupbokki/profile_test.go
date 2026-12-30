package main

import (
	"math"
	"testing"
)

func TestProfileJSON(t *testing.T) {
	if v := readProfile([]byte(`{"f":18446744073709551615}`)); v["f"] != math.MaxUint64 {
		t.Fatal(v)
	}
	for _, bad := range []string{"", "null", "[]", "{}", `{"a":2}{}`, `{"a":2,"a":0}`, `{"":1}`, `{"x":null}`, `{"x":1.2}`, `{"x":-1}`, `{"x":18446744073709551616}`} {
		if readProfile([]byte(bad)) != nil {
			t.Error(bad)
		}
	}
}
func TestProfileConflicts(t *testing.T) {
	for _, args := range [][]string{{"--profile-generate"}, {"--shrink"}, {"--inline-limit", "0"}, {"--optimize", "0"}} {
		if _, err := parseArguments(append([]string{"x.bokki", "--profile-use", "p.json"}, args...)); err == nil {
			t.Error(args)
		}
	}
	cmd, err := parseArguments([]string{"x.bokki", "--profile-use", "counts.json", "--output", "counts.json"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := planOutputs(cmd, false); err == nil {
		t.Fatal("overwrote profile input")
	}
}
