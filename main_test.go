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

func TestRunWordcountStillWorksAlongsideVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"wordcount"}, strings.NewReader(""), &out, &errOut); code != 0 || out.String() != "0\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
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
		{"only whitespace", " \t\n\r ", 0},
		{"one word", "hello", 1},
		{"one word with surrounding whitespace", "  hello\n", 1},
		{"several words, single spaces", "the quick brown fox", 4},
		{"several words, mixed whitespace", " one\ttwo \n three\r\n\vfour\f five  ", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WordCount(tt.in); got != tt.want {
				t.Errorf("WordCount(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestRunWordcountCountsStdin(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"wordcount"}, strings.NewReader("alpha beta\tgamma\n"), &out, &errOut)
	if code != 0 || out.String() != "3\n" || errOut.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestLineCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"one line with newline", "hello\n", 1},
		{"one line without newline", "hello", 1},
		{"several lines", "a\nb\nc\n", 3},
		{"several lines, last without newline", "a\nb\nc", 3},
		{"blank lines", "\n\n", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LineCount(tt.in); got != tt.want {
				t.Errorf("LineCount(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestRunStats(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty input", "", "lines=0 words=0 bytes=0\n"},
		{"one line", "hello world\n", "lines=1 words=2 bytes=12\n"},
		{"one line without trailing newline", "hello world", "lines=1 words=2 bytes=11\n"},
		{"several lines", "the quick\nbrown fox\n\njumps\n", "lines=4 words=5 bytes=27\n"},
		{"multibyte runes count as bytes", "héllo\n", "lines=1 words=1 bytes=7\n"},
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
