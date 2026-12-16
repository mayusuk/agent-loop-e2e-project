package main

import (
	"bytes"
	"errors"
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
	for _, c := range []struct {
		name, in, want string
	}{
		{"empty", "", "lines=0 words=0 bytes=0"},
		{"one line", "hello world\n", "lines=1 words=2 bytes=12"},
		{"one line without newline", "hello world", "lines=1 words=2 bytes=11"},
		{"several lines", "one two\nthree\n\n  four five six \n", "lines=4 words=6 bytes=32"},
		{"several lines without final newline", "a\nb c", "lines=2 words=3 bytes=5"},
		{"multibyte", "héllo\n", "lines=1 words=1 bytes=7"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Stats(c.in); got != c.want {
				t.Errorf("Stats(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestRunStats(t *testing.T) {
	for _, c := range []struct {
		name, in, want string
	}{
		{"empty", "", "lines=0 words=0 bytes=0\n"},
		{"one line", "hello world\n", "lines=1 words=2 bytes=12\n"},
		{"several lines", "a b\nc\nd e f\n", "lines=3 words=6 bytes=12\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run([]string{"stats"}, strings.NewReader(c.in), &out, &errOut)
			if code != 0 {
				t.Fatalf("run stats exit = %d, stderr %q", code, errOut.String())
			}
			if out.String() != c.want {
				t.Errorf("run stats output = %q, want %q", out.String(), c.want)
			}
			if errOut.Len() != 0 {
				t.Errorf("run stats stderr = %q, want empty", errOut.String())
			}
		})
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestRunStatsReadError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"stats"}, errReader{}, &out, &errOut); code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "read failed") {
		t.Errorf("stderr = %q, want read error", errOut.String())
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want empty", out.String())
	}
}
