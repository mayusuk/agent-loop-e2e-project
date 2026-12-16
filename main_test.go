package main

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, c := range []struct {
		name               string
		args               []string
		in                 string
		wantCode           int
		wantOut, wantErrIn string
	}{
		{"version", []string{"--version"}, "", 0, "e2e-project 0.1.0\n", ""},
		{"wordcount", []string{"wordcount"}, "a b c", 0, "3\n", ""},
		{"no args", nil, "", 2, "", "usage"},
		{"unknown", []string{"--bogus"}, "", 2, "", `unknown command "--bogus"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut strings.Builder
			code := run(c.args, strings.NewReader(c.in), &out, &errOut)
			if code != c.wantCode {
				t.Errorf("exit code = %d, want %d", code, c.wantCode)
			}
			if out.String() != c.wantOut {
				t.Errorf("stdout = %q, want %q", out.String(), c.wantOut)
			}
			if !strings.Contains(errOut.String(), c.wantErrIn) {
				t.Errorf("stderr = %q, want it to contain %q", errOut.String(), c.wantErrIn)
			}
		})
	}
}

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
