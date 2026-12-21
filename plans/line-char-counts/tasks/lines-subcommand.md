# Add a `lines` subcommand

Spec: `MINT-SPEC.md` item 1. Plan: `plans/line-char-counts/plan.md`.

`e2e-project lines` reads standard input and prints the number of lines. A last
line without a trailing newline still counts; empty input prints 0.

## What to build

- In `main.go`, add `LineCount(s string) int` next to `WordCount`. Only `\n`
  ends a line: the result is the number of `\n` in `s`, plus one when `s` is
  non-empty and does not end in `\n`.
- Add a `case "lines":` to the `switch` in `run`, in the same style as
  `wordcount`: read all of `in` with `io.ReadAll`; on a read error print it to
  `errOut` and return 1; otherwise print `LineCount` of the input and a newline
  to `out` and return 0.
- Leave the other subcommands, the usage message and `WordCount` as they are.

## Acceptance criteria

- `printf '' | e2e-project lines` prints `0` and exits 0.
- `printf 'a\nb\n' | e2e-project lines` prints `2`; `printf 'a\nb' | e2e-project lines`
  also prints `2`.
- `main_test.go` has a table test `TestLineCount` covering at least:
  `""` → 0, `"\n"` → 1, `"a"` → 1, `"a\n"` → 1, `"a\nb"` → 2, `"a\nb\n"` → 2,
  `"\n\n"` → 2 and `"a\r\nb\r\n"` → 2.
- A test runs `run([]string{"lines"}, ...)` on a multi-line input and checks the
  printed output (`"<n>\n"`) and exit code 0.
- Existing tests still pass, and `gofmt -l .`, `go vet ./...`, `go build ./...`
  and `go test ./...` are clean.
