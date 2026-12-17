package main

import (
	"bytes"
	"strings"
	"testing"
)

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

func TestWordCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"only whitespace", "  \n\t ", 0},
		{"one word", "hello", 1},
		{"one word padded", "  hello\n", 1},
		{"several words mixed whitespace", "one two\tthree\nfour \r\n five\v\fsix", 6},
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
	code := run([]string{"wordcount"}, strings.NewReader("a b\tc\n"), &out, &errOut)
	if code != 0 || out.String() != "3\n" || errOut.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestRunVersionPrintsTheVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut)
	if code != 0 || out.String() != "e2e-project 0.1.0\n" || errOut.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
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
		{"multibyte counts bytes", "h\u00e9\n", "lines=1 words=1 bytes=4"},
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
		{"empty", "", "lines=0 words=0 bytes=0\n"},
		{"one line", "a b\tc\n", "lines=1 words=3 bytes=6\n"},
		{"several lines", "a\nb c\nd\n", "lines=3 words=4 bytes=8\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run([]string{"stats"}, strings.NewReader(tt.in), &out, &errOut)
			if code != 0 || out.String() != tt.want || errOut.Len() != 0 {
				t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
		})
	}
}
