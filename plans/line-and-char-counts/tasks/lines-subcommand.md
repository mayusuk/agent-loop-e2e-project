# Add a `lines` subcommand

Spec: `MINT-SPEC.md` item 1. Plan: `plans/line-and-char-counts/plan.md`.

`e2e-project lines` reads standard input and prints the number of lines, followed by a newline.

## What to build

- In `main.go`, add `LineCount(s string) int`: the number of `\n` in `s`, plus one if `s` is
  non-empty and does not end in `\n`.
- Add a `case "lines":` to `run`, in the same style as `wordcount`: read all of `in` with
  `io.ReadAll`, on error print it to `errOut` and return 1, otherwise
  `fmt.Fprintln(out, LineCount(string(b)))` and return 0.
- Change the usage line to `usage: e2e-project wordcount|lines`.
- Do not change `WordCount`.

## Acceptance criteria

- `TestLineCount` in `main_test.go` is a table test that covers at least:
  - `""` → 0
  - `"a"` → 1 (last line without a trailing newline)
  - `"a\n"` → 1
  - `"a\nb"` → 2
  - `"a\nb\n"` → 2
  - `"\n"` → 1 and `"\n\n"` → 2 (empty lines count)
  - `"a\r\nb\r\n"` → 2
- A test runs `run([]string{"lines"}, ...)` with input `"one\ntwo\nthree"` and checks that stdout
  is `"3\n"`, stderr is empty, and the exit code is 0; and with empty input, that stdout is `"0\n"`.
- The existing tests still pass; `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...`
  pass.
