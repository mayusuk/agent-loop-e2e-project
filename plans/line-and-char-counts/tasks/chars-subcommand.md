# Add a `chars` subcommand

Source: `MINT-SPEC.md` item 2. Plan: `plans/line-and-char-counts/plan.md`.
Build this after `lines` (task `lines-subcommand`) and in the same style.

## What to build

`e2e-project chars` reads all of standard input and prints the number of characters, counted
as Unicode code points (runes) rather than bytes, followed by a newline.

- Add an exported pure function `CharCount(s string) int` to `main.go` that returns
  `utf8.RuneCountInString(s)`. Every rune counts, including newlines and other whitespace.
  Each byte of invalid UTF-8 counts as one character.
- Add a `case "chars":` to the `switch` in `run`, in the same shape as the `lines` and
  `wordcount` cases: `io.ReadAll`, print the error to `errOut` and return 1 on failure, otherwise
  `fmt.Fprintln(out, CharCount(string(b)))` and return 0.
- Keep the change small: a few lines of Go, and no dependencies outside the standard library.

## Acceptance criteria

- `printf '' | e2e-project chars` prints `0` and exits 0.
- `printf 'abc' | e2e-project chars` prints `3`.
- `printf 'héllo' | e2e-project chars` prints `5`, although the input is 6 bytes.
- `printf 'a\nb\n' | e2e-project chars` prints `4`, because newlines count.
- Multi-byte input gives the rune count, not the byte count: `"日本語"` (9 bytes) gives 3, and a
  4-byte rune such as U+1F44D gives 1.
- `main_test.go` has a table test `TestCharCount` covering at least empty input, ASCII,
  multi-byte runes (2-, 3- and 4-byte), input with newlines, and one invalid UTF-8 byte (for
  example `"\xff"` gives 1).
- A test runs `run([]string{"chars"}, ...)` and checks the output and the exit code 0.
- `lines`, `wordcount` and the existing tests behave as before.
- `gofmt -l .` prints nothing, and `go vet ./...` and `go test ./...` pass.
