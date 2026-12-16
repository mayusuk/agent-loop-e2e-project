package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestWordCount checks WordCount counts whitespace-separated words.
func TestWordCount(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"", 0},
		{"one", 1},
		{"one two three", 3},
		{"  spaced   out\nwords ", 3},
		{" \t\n ", 0},
		{"tab\tseparated\twords\n", 3},
	} {
		if got := WordCount(c.in); got != c.want {
			t.Errorf("WordCount(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestRunWordcount checks the wordcount subcommand prints the true count.
func TestRunWordcount(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"wordcount"}, strings.NewReader("one two three\n"), &out, &errOut)
	if code != 0 {
		t.Fatalf("run wordcount exit = %d, want 0 (stderr %q)", code, errOut.String())
	}
	if got := out.String(); got != "3\n" {
		t.Errorf("run wordcount output = %q, want %q", got, "3\n")
	}
}
