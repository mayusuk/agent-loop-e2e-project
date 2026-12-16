package main

import (
	"bytes"
	"strings"
	"testing"
)

// The seed's tests pass, so its main is green like a real project's.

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

func TestRunVersionPrintsTheVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Errorf("exit %d, want 0", code)
	}
	if got, want := out.String(), "e2e-project 0.1.0\n"; got != want {
		t.Errorf("stdout %q, want %q", got, want)
	}
	if errOut.Len() != 0 {
		t.Errorf("stderr %q, want empty", errOut.String())
	}
}

func TestWordCountOfEmptyInputIsZero(t *testing.T) {
	for _, in := range []string{"", "  \n\t"} {
		if got := WordCount(in); got != 0 {
			t.Errorf("WordCount(%q) = %d, want 0", in, got)
		}
	}
}

func TestWordCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"only whitespace", " \t\n\r\v\f ", 0},
		{"one word", "hello", 1},
		{"one word with surrounding whitespace", "  hello\n", 1},
		{"several words, single spaces", "the quick brown fox", 4},
		{"several words, mixed whitespace", "the\tquick  brown\n\nfox \r\n jumps\v over\f", 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WordCount(tt.in); got != tt.want {
				t.Errorf("WordCount(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestRunWordcountPrintsTheCount(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"wordcount"}, strings.NewReader("one two\tthree\n"), &out, &errOut)
	if code != 0 {
		t.Errorf("exit %d, want 0", code)
	}
	if got, want := out.String(), "3\n"; got != want {
		t.Errorf("stdout %q, want %q", got, want)
	}
	if errOut.Len() != 0 {
		t.Errorf("stderr %q, want empty", errOut.String())
	}
}

func TestStats(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "lines=0 words=0 bytes=0"},
		{"one line", "hello world\n", "lines=1 words=2 bytes=12"},
		{"one line without trailing newline", "hello world", "lines=1 words=2 bytes=11"},
		{"several lines", "one two\nthree\n\nfour five six\n", "lines=4 words=6 bytes=29"},
		{"several lines without trailing newline", "a\nb c", "lines=2 words=3 bytes=5"},
		{"multibyte runes count bytes", "héllo\n", "lines=1 words=1 bytes=7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Stats(tt.in); got != tt.want {
				t.Errorf("Stats(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRunStatsPrintsTheCounts(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty input", "", "lines=0 words=0 bytes=0\n"},
		{"one line", "one two\tthree\n", "lines=1 words=3 bytes=14\n"},
		{"several lines", "one\ntwo three\nfour\n", "lines=3 words=4 bytes=19\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run([]string{"stats"}, strings.NewReader(tt.in), &out, &errOut)
			if code != 0 {
				t.Errorf("exit %d, want 0", code)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("stdout %q, want %q", got, tt.want)
			}
			if errOut.Len() != 0 {
				t.Errorf("stderr %q, want empty", errOut.String())
			}
		})
	}
}
