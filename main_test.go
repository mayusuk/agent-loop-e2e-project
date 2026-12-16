package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// TestWordCount checks WordCount counts every whitespace-separated word
// (regression test for the off-by-one in issue #26).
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

// TestRunWordCount checks the wordcount command reports the full count
// end to end, not one word too few.
func TestRunWordCount(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string
	}{
		{"", "0\n"},
		{"one", "1\n"},
		{"one two three\n", "3\n"},
		{"\tleading and trailing  \n\n", "3\n"},
	} {
		var out, errOut bytes.Buffer
		if code := run([]string{"wordcount"}, strings.NewReader(c.in), &out, &errOut); code != 0 {
			t.Fatalf("run(wordcount) on %q = %d, want 0; stderr %q", c.in, code, errOut.String())
		}
		if out.String() != c.want {
			t.Errorf("run(wordcount) on %q stdout = %q, want %q", c.in, out.String(), c.want)
		}
		if errOut.Len() != 0 {
			t.Errorf("run(wordcount) on %q stderr = %q, want empty", c.in, errOut.String())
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

func TestLineCount(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"", 0},
		{"one", 1},
		{"one\n", 1},
		{"a\nb\nc\n", 3},
		{"a\nb", 2},
		{"\n\n", 2},
	} {
		if got := LineCount(c.in); got != c.want {
			t.Errorf("LineCount(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestRunStats(t *testing.T) {
	for _, c := range []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "lines=0 words=0 bytes=0\n"},
		{"one line", "hello world\n", "lines=1 words=2 bytes=12\n"},
		{"one line no newline", "hello world", "lines=1 words=2 bytes=11\n"},
		{"several lines", "one two\nthree\n\nfour five six\n", "lines=4 words=6 bytes=29\n"},
		{"multibyte", "héllo\n", "lines=1 words=1 bytes=7\n"},
	} {
		var out, errOut bytes.Buffer
		if code := run([]string{"stats"}, strings.NewReader(c.in), &out, &errOut); code != 0 {
			t.Fatalf("%s: run(stats) = %d, want 0; stderr %q", c.name, code, errOut.String())
		}
		if out.String() != c.want {
			t.Errorf("%s: run(stats) stdout = %q, want %q", c.name, out.String(), c.want)
		}
		if errOut.Len() != 0 {
			t.Errorf("%s: run(stats) stderr = %q, want empty", c.name, errOut.String())
		}
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestRunStatsReadError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"stats"}, errReader{}, &out, &errOut); code != 1 {
		t.Fatalf("run(stats) with failing reader = %d, want 1", code)
	}
	if out.Len() != 0 || errOut.String() != "read failed\n" {
		t.Errorf("run(stats) with failing reader: stdout %q, stderr %q", out.String(), errOut.String())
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
