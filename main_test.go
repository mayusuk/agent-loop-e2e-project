package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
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

func TestWordCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"only whitespace", "  \n\t", 0},
		{"one word", "hello", 1},
		{"one word with surrounding whitespace", " \thello\n", 1},
		{"several words with mixed whitespace", "one two\tthree\nfour \t\r\n five\n", 5},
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
	if code := run([]string{"wordcount"}, strings.NewReader("one two\nthree\n"), &out, &errOut); code != 0 {
		t.Errorf("exit %d, want 0; stderr %q", code, errOut.String())
	}
	if got, want := out.String(), "3\n"; got != want {
		t.Errorf("stdout %q, want %q", got, want)
	}
}

func TestRunStatsPrintsTheCounts(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "lines=0 words=0 bytes=0\n"},
		{"one line", "one two\n", "lines=1 words=2 bytes=8\n"},
		{"one line without a trailing newline", "one two", "lines=1 words=2 bytes=7\n"},
		{"several lines", "one two\nthree\n", "lines=2 words=3 bytes=14\n"},
		{"several lines without a trailing newline", "one two\nthree", "lines=2 words=3 bytes=13\n"},
		{"blank lines", "\n\n", "lines=2 words=0 bytes=2\n"},
		{"multibyte characters count as bytes", "hé\n", "lines=1 words=1 bytes=4\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run([]string{"stats"}, strings.NewReader(tt.in), &out, &errOut); code != 0 {
				t.Errorf("exit %d, want 0; stderr %q", code, errOut.String())
			}
			if got := out.String(); got != tt.want {
				t.Errorf("stdout %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunStatsReportsAReadError(t *testing.T) {
	var out, errOut bytes.Buffer
	in := iotest.ErrReader(errors.New("read failed"))
	if code := run([]string{"stats"}, in, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "read failed") {
		t.Errorf("exit %d, stderr %q", code, errOut.String())
	}
	if out.Len() != 0 {
		t.Errorf("stdout %q, want empty", out.String())
	}
}
