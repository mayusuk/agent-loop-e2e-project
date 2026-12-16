package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Errorf("run(--version) exit code = %d, want 0", code)
	}
	if got, want := out.String(), "e2e-project 0.1.0\n"; got != want {
		t.Errorf("run(--version) stdout = %q, want %q", got, want)
	}
	if errOut.Len() != 0 {
		t.Errorf("run(--version) stderr = %q, want empty", errOut.String())
	}
}

func TestRunOtherCommandsUnchanged(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
	}{
		{nil, 2},
		{[]string{"bogus"}, 2},
		{[]string{"-version"}, 2},
		{[]string{"wordcount"}, 0},
	} {
		var out, errOut bytes.Buffer
		if got := run(c.args, strings.NewReader(""), &out, &errOut); got != c.code {
			t.Errorf("run(%q) exit code = %d, want %d", c.args, got, c.code)
		}
		if strings.Contains(out.String(), "e2e-project 0.1.0") {
			t.Errorf("run(%q) printed the version unexpectedly", c.args)
		}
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
