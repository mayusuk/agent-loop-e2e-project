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
	if code != 0 || out.String() != "e2e-project 0.1.0\n" || errOut.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestRunWordcountPrintsTheCount(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"wordcount"}, strings.NewReader("one two\nthree\n"), &out, &errOut)
	if code != 0 || out.String() != "3\n" || errOut.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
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
		{"several lines", "one two\n\nthree\n", "lines=3 words=3 bytes=15\n"},
		{"several lines without a trailing newline", "one\ntwo", "lines=2 words=2 bytes=7\n"},
		{"multibyte character", "h\u00e9llo\n", "lines=1 words=1 bytes=7\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run([]string{"stats"}, strings.NewReader(tt.in), &out, &errOut)
			if code != 0 || out.String() != tt.want || errOut.Len() != 0 {
				t.Errorf("exit %d, stdout %q, stderr %q, want stdout %q", code, out.String(), errOut.String(), tt.want)
			}
		})
	}
}

func TestRunStatsReportsAReadError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"stats"}, iotest.ErrReader(errors.New("read failed")), &out, &errOut)
	if code != 1 || out.Len() != 0 || errOut.String() != "read failed\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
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
		{"several words with mixed whitespace", "one  two\tthree\nfour \r\n\t five\n", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WordCount(tt.in); got != tt.want {
				t.Errorf("WordCount(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
