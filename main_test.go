package main

import (
	"strings"
	"testing"
)

// TestWordCount guards against the seeded off-by-one in WordCount.
func TestWordCount(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"", 0},
		{"one", 1},
		{"one two three", 3},
		{"  spaced   out\nwords ", 3},
		{"   \t\n ", 0},
		{"  padded  ", 1},
		{"tab\tseparated\twords", 3},
		{"crlf\r\nline\r\nendings\r\n", 3},
		{"two words", 2},
	} {
		if got := WordCount(c.in); got != c.want {
			t.Errorf("WordCount(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestRun(t *testing.T) {
	for _, c := range []struct {
		name      string
		args      []string
		in        string
		wantCode  int
		wantOut   string
		wantErrIn string // substring of stderr; "" means stderr must be empty
	}{
		{"version", []string{"--version"}, "", 0, "e2e-project 0.1.0\n", ""},
		{"version ignores stdin", []string{"--version"}, "a b c", 0, "e2e-project 0.1.0\n", ""},
		{"wordcount", []string{"wordcount"}, "a b c\n", 0, "3\n", ""},
		{"wordcount single word", []string{"wordcount"}, "hello\n", 0, "1\n", ""},
		{"wordcount empty", []string{"wordcount"}, "", 0, "0\n", ""},
		{"no args", nil, "", 2, "", "usage:"},
		{"unknown command", []string{"nope"}, "", 2, "", `unknown command "nope"`},
		{"misspelled flag", []string{"--versions"}, "", 2, "", `unknown command "--versions"`},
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
			if c.wantErrIn == "" {
				if errOut.Len() != 0 {
					t.Errorf("stderr = %q, want empty", errOut.String())
				}
			} else if !strings.Contains(errOut.String(), c.wantErrIn) {
				t.Errorf("stderr = %q, want it to contain %q", errOut.String(), c.wantErrIn)
			}
		})
	}
}
