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

func TestRunVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("run(--version) = %d, want 0; stderr %q", code, errOut.String())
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
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"no args", nil, 2, "", "usage: e2e-project wordcount\n"},
		{"unknown", []string{"nope"}, 2, "", "unknown command \"nope\"\n"},
		{"version without dashes", []string{"version"}, 2, "", "unknown command \"version\"\n"},
	} {
		var out, errOut bytes.Buffer
		code := run(c.args, strings.NewReader(""), &out, &errOut)
		if code != c.wantCode || out.String() != c.wantOut || errOut.String() != c.wantErr {
			t.Errorf("%s: run(%q) = %d, %q, %q; want %d, %q, %q", c.name, c.args,
				code, out.String(), errOut.String(), c.wantCode, c.wantOut, c.wantErr)
		}
	}
}
