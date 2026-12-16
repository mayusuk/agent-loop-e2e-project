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
	} {
		if got := WordCount(c.in); got != c.want {
			t.Errorf("WordCount(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestStats(t *testing.T) {
	for _, c := range []struct {
		name, in, want string
	}{
		{"empty", "", "lines=0 words=0 bytes=0"},
		{"one line", "hello world\n", "lines=1 words=2 bytes=12"},
		{"one line without newline", "hello world", "lines=1 words=2 bytes=11"},
		{"several lines", "one two\nthree\n\nfour five six\n", "lines=4 words=6 bytes=29"},
		{"several lines without final newline", "a\nb c", "lines=2 words=3 bytes=5"},
		{"multibyte", "héllo\n", "lines=1 words=1 bytes=7"},
	} {
		if got := Stats(c.in); got != c.want {
			t.Errorf("%s: Stats(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestRunStats(t *testing.T) {
	for _, c := range []struct {
		in, want string
	}{
		{"", "lines=0 words=0 bytes=0\n"},
		{"one line\n", "lines=1 words=2 bytes=9\n"},
		{"a b\nc\nd e f\n", "lines=3 words=6 bytes=12\n"},
	} {
		var out, errOut bytes.Buffer
		if code := run([]string{"stats"}, strings.NewReader(c.in), &out, &errOut); code != 0 {
			t.Fatalf("run(stats, %q) exit = %d, stderr %q", c.in, code, errOut.String())
		}
		if out.String() != c.want {
			t.Errorf("run(stats, %q) = %q, want %q", c.in, out.String(), c.want)
		}
		if errOut.Len() != 0 {
			t.Errorf("run(stats, %q) wrote to stderr: %q", c.in, errOut.String())
		}
	}
}

func TestRunWordcountUnchanged(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"wordcount"}, strings.NewReader("a b c\n"), &out, &errOut)
	if code != 0 || out.String() != "3\n" {
		t.Errorf("run(wordcount) = %d, %q; want 0, %q", code, out.String(), "3\n")
	}
}
