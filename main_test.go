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

func TestWordCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"only whitespace", "  \n\t ", 0},
		{"one word", "hello", 1},
		{"one word padded", "\t hello \n", 1},
		{"several words, single spaces", "the quick brown fox", 4},
		{"several words, mixed whitespace", " the\tquick  brown\n\nfox \r\njumps\v", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WordCount(tt.in); got != tt.want {
				t.Errorf("WordCount(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestRunWordCountPrintsTheCount(t *testing.T) {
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
