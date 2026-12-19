# Add a `lines` subcommand

Source: `MINT-SPEC.md` item 1. Plan: `plans/line-and-char-counts/plan.md`.

## What to build

`e2e-project lines` reads all of standard input and prints the number of lines, followed by a
newline.

- Add an exported pure function `LineCount(s string) int` to `main.go`. It returns the number of
  `\n` characters in `s`, plus 1 when `s` is not empty and does not end in `\n`.
- Add a `case "lines":` to the `switch` in `run`, in the style of the `wordcount` case: read with
  `io.ReadAll(in)`, print the error to `errOut` and return 1 on failure, otherwise
  `fmt.Fprintln(out, LineCount(string(b)))` and return 0.
- Keep the change small: a few lines of Go and no new dependencies.

## Acceptance criteria

- `printf '' | e2e-project lines` prints `0` and exits 0.
- `printf 'a' | e2e-project lines` prints `1`, because a last line without a trailing newline
  still counts.
- `printf 'a\n' | e2e-project lines` prints `1`.
- `printf 'a\nb' | e2e-project lines` prints `2`, and `printf 'a\nb\n'` also prints `2`.
- `printf '\n\n' | e2e-project lines` prints `2`.
- `main_test.go` has a table test `TestLineCount` that covers at least empty input, one line
  without a trailing newline, one line with one, several lines with and without a trailing
  newline, and blank lines only.
- A test runs `run([]string{"lines"}, ...)` and checks the output (for example `"2\n"`) and the
  exit code 0.
- The other commands and the existing tests behave as before.
- `gofmt -l .` prints nothing, and `go vet ./...` and `go test ./...` pass.
