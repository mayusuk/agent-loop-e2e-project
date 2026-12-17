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

func TestVersionFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got, want := out.String(), "e2e-project 0.1.0\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWordCount(t *testing.T) {
	cases := map[string]int{
		"":                 0,
		"   \n\t":          0,
		"one":              1,
		"a b  c":           3,
		"a\tb\nc \r\n d\t": 4,
	}
	for in, want := range cases {
		if got := WordCount(in); got != want {
			t.Errorf("WordCount(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestStatsSubcommand(t *testing.T) {
	cases := map[string]string{
		"":                  "lines=0 words=0 bytes=0",
		"hello world\n":     "lines=1 words=2 bytes=12",
		"a b\nc\n\nd e f\n": "lines=4 words=6 bytes=14",
		"no newline":        "lines=1 words=2 bytes=10",
	}
	for in, want := range cases {
		var out, errOut bytes.Buffer
		if code := run([]string{"stats"}, strings.NewReader(in), &out, &errOut); code != 0 {
			t.Fatalf("code %d", code)
		}
		if got := strings.TrimSpace(out.String()); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}
