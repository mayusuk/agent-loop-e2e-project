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

func TestRunVersionFlagPrintsVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut); code != 0 || out.String() != "e2e-project 0.1.0\n" {
		t.Errorf("exit %d, stdout %q", code, out.String())
	}
}

func TestWordCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"one word", "hello", 1},
		{"several words", "a b  c", 3},
		{"mixed whitespace", " one\ttwo\nthree \r\n four ", 4},
	}
	for _, tt := range tests {
		if got := WordCount(tt.in); got != tt.want {
			t.Errorf("%s: WordCount(%q) = %d, want %d", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestStats(t *testing.T) {
	cases := map[string]string{
		"":              "lines=0 words=0 bytes=0",
		"hello world\n": "lines=1 words=2 bytes=12",
		"a b\nc\nd e f": "lines=3 words=6 bytes=11",
	}
	for in, want := range cases {
		var out, errOut bytes.Buffer
		if code := run([]string{"stats"}, strings.NewReader(in), &out, &errOut); code != 0 {
			t.Fatalf("code %d", code)
		}
		if got := strings.TrimSpace(out.String()); got != want {
			t.Errorf("stats(%q) = %q, want %q", in, got, want)
		}
	}
}
