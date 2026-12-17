// Command e2e-project is the seed project of agent-loop's release gate.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// version is the CLI's version, printed by --version.
const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, "usage: e2e-project wordcount|stats")
		return 2
	}
	switch args[0] {
	case "--version":
		fmt.Fprintf(out, "e2e-project %s\n", version)
		return 0
	case "wordcount":
		b, err := io.ReadAll(in)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		fmt.Fprintln(out, WordCount(string(b)))
		return 0
	case "stats":
		b, err := io.ReadAll(in)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		fmt.Fprintln(out, Stats(string(b)))
		return 0
	default:
		fmt.Fprintf(errOut, "unknown command %q\n", args[0])
		return 2
	}
}

// WordCount returns the number of words in s.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

// Stats returns the line, word and byte counts of s as
// "lines=<n> words=<n> bytes=<n>". A line is a run of text ended by a
// newline; a final line without a trailing newline still counts. Words
// are counted with WordCount.
func Stats(s string) string {
	lines := strings.Count(s, "\n")
	if s != "" && !strings.HasSuffix(s, "\n") {
		lines++
	}
	return fmt.Sprintf("lines=%d words=%d bytes=%d", lines, WordCount(s), len(s))
}
