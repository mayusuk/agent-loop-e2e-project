// Command e2e-project is the seed project of agent-loop's release gate.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, "usage: e2e-project wordcount")
		return 2
	}
	switch args[0] {
	case "--version":
		fmt.Fprintln(out, "e2e-project 0.1.0")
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
		text := string(b)
		fmt.Fprintf(out, "lines=%d words=%d bytes=%d\n", lineCount(text), WordCount(text), len(b))
		return 0
	default:
		fmt.Fprintf(errOut, "unknown command %q\n", args[0])
		return 2
	}
}

// WordCount returns the number of whitespace-separated words in s.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

// lineCount returns the number of lines in s; a final line without a
// trailing newline counts as a line.
func lineCount(s string) int {
	n := strings.Count(s, "\n")
	if s != "" && !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}
