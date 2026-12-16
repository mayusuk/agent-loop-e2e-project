package main

import (
	"bytes"
	"strings"
	"testing"
)

// The seed's tests pass, so its main is green like a real project's. The
// wordcount off-by-one (release-gate issue 2) has no test yet: the issue asks
// for the fix and its regression test.

func TestRunWithoutACommandPrintsUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, strings.NewReader(""), &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "usage:") {
		t.Errorf("exit %d, stderr %q", code, errOut.String())
	}
}

func TestRunRejectsAnUnknownCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"nope"}, strings.NewReader(""), &out, &errOut); code != 2 || !strings.Contains(errOut.String(), `unknown command "nope"`) {
		t.Errorf("exit %d, stderr %q", code, errOut.String())
	}
}

func TestWordCountOfEmptyInputIsZero(t *testing.T) {
	for _, in := range []string{"", "  \n\t"} {
		if got := WordCount(in); got != 0 {
			t.Errorf("WordCount(%q) = %d, want 0", in, got)
		}
	}
}

func TestRunVersionFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut); code != 0 || out.String() != "e2e-project 0.1.0\n" {
		t.Errorf("exit %d, stdout %q", code, out.String())
	}
}

func TestWordCount(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"   \n\t", 0},
		{"one", 1},
		{"one two  three\nfour\tfive ", 5},
	}
	for _, c := range cases {
		if got := WordCount(c.in); got != c.want {
			t.Errorf("WordCount(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestStats(t *testing.T) {
	cases := map[string]string{
		"":                  "lines=0 words=0 bytes=0\n",
		"hello world\n":     "lines=1 words=2 bytes=12\n",
		"a b\nc\n\nd e f\n": "lines=4 words=6 bytes=13\n",
		"no newline":        "lines=1 words=2 bytes=10\n",
	}
	for in, want := range cases {
		var out, errOut bytes.Buffer
		if code := run([]string{"stats"}, strings.NewReader(in), &out, &errOut); code != 0 || out.String() != want {
			t.Errorf("stats(%q) = %d %q, want %q", in, code, out.String(), want)
		}
	}
}
