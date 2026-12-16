package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestWordCount fails on the seed: WordCount has an off-by-one.
func TestWordCount(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"", 0},
		{"one", 1},
		{"one two three", 3},
		{"  spaced   out\nwords ", 3},
	} {
		if got := WordCount(c.in); got != c.want {
			t.Errorf("WordCount(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestVersionFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "e2e-project 0.1.0\n" {
		t.Fatalf("output = %q", got)
	}
}
