# Add a `chars` subcommand

Spec: `MINT-SPEC.md` item 2. Plan: `plans/line-and-char-counts/plan.md`.
Depends on the `lines` subcommand task: build it after `lines` lands, in the same style.

`e2e-project chars` reads standard input and prints the number of characters, counted as Unicode
code points (runes), not bytes, followed by a newline.

## What to build

- In `main.go`, add `CharCount(s string) int`, which returns `utf8.RuneCountInString(s)`. Every
  rune counts, including newlines and other whitespace. Each byte of invalid UTF-8 counts as one
  character; the command does not reject such input.
- Add a `case "chars":` to `run`, in the same style as `wordcount` and `lines`: read all of `in`
  with `io.ReadAll`, on error print it to `errOut` and return 1, otherwise
  `fmt.Fprintln(out, CharCount(string(b)))` and return 0.
- Change the usage line to `usage: e2e-project wordcount|lines|chars`.

## Acceptance criteria

- `TestCharCount` in `main_test.go` is a table test that covers at least:
  - `""` → 0
  - `"abc"` → 3
  - `"héllo"` → 5 (6 bytes)
  - `"日本語"` → 3 (9 bytes)
  - an emoji such as `"👍"` → 1 (4 bytes)
  - `"a\nb\n"` → 4 (newlines count)
  - `"\xff"` → 1 (invalid UTF-8 counts per byte)
- A test runs `run([]string{"chars"}, ...)` with input `"héllo\n"` and checks that stdout is
  `"6\n"`, stderr is empty, and the exit code is 0; and with empty input, that stdout is `"0\n"`.
- The `lines` subcommand and its tests still work; `gofmt -l .` prints nothing; `go vet ./...` and
  `go test ./...` pass.
