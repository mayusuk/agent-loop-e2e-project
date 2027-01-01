Add `e2e-project lines`, which reads standard input and prints the number of lines
(`MINT-SPEC.md`, item 1).

## What to build

- In `main.go`, an exported function `LineCount(s string) int` with a doc comment. It counts the
  `\n` characters in `s`, plus one when `s` is not empty and does not end in `\n`.
- In `run`, a `lines` case in the style of `wordcount`: read all of standard input, print the count
  followed by a newline and return 0. On a read error, print the error to standard error and
  return 1.
- Add `lines` to the usage message.

Only `\n` ends a line: `\r\n` counts once, and a lone `\r` does not end a line.

Do not change `WordCount`. Its off-by-one is a known bug outside this task.

## Acceptance criteria

- `lines` prints the number of lines as a bare number and a newline, and exits 0.
- Empty input prints `0`.
- A last line without a trailing newline counts: `a\nb` and `a\nb\n` both print `2`.
- Blank lines count: `\n` prints `1` and `a\n\nb\n` prints `3`.
- The usage message names `lines`, and the other commands behave as before.
- A table test in `main_test.go` runs `lines` through `run` and covers empty input, one line,
  several lines, blank lines, and a last line with and without a trailing newline.
- The `ci` checks pass: `gofmt -l .` lists nothing, and `go vet ./...`, `go build ./...` and
  `go test ./...` succeed.
