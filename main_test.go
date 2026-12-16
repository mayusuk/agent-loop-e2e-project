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

func TestStats(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", "lines=0 words=0 bytes=0\n"},
		{"hello world\n", "lines=1 words=2 bytes=12\n"},
		{"a b\nc\n\nd e f\n", "lines=4 words=6 bytes=13\n"},
		{"no newline", "lines=1 words=2 bytes=10\n"},
	} {
		var out, errOut bytes.Buffer
		if code := run([]string{"stats"}, strings.NewReader(c.in), &out, &errOut); code != 0 {
			t.Fatalf("stats(%q) exit %d", c.in, code)
		}
		if out.String() != c.want {
			t.Errorf("stats(%q) = %q, want %q", c.in, out.String(), c.want)
		}
	}
}
