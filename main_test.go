package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestWordCount checks WordCount against the true number of words.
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

// TestRunWordcount checks the wordcount command end to end.
func TestRunWordcount(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string
	}{
		{"", "0\n"},
		{"one", "1\n"},
		{"one two\nthree", "3\n"},
	} {
		var out, errOut bytes.Buffer
		code := run([]string{"wordcount"}, strings.NewReader(c.in), &out, &errOut)
		if code != 0 {
			t.Fatalf("run(wordcount, %q) exit code = %d, want 0 (stderr %q)", c.in, code, errOut.String())
		}
		if got := out.String(); got != c.want {
			t.Errorf("run(wordcount, %q) output = %q, want %q", c.in, got, c.want)
		}
	}
}
