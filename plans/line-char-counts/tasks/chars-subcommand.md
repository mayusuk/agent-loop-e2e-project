# Add a `chars` subcommand

Spec: `MINT-SPEC.md` item 2. Plan: `plans/line-char-counts/plan.md`.

`e2e-project chars` reads standard input and prints the number of characters
(runes, not bytes). It is built after `lines` and in the same style.

## What to build

- In `main.go`, add `CharCount(s string) int` next to `LineCount`, returning
  `utf8.RuneCountInString(s)`. Every rune counts, including newlines and other
  whitespace; each byte of invalid UTF-8 counts as one rune.
- Add a `case "chars":` to the `switch` in `run`, in the same style as `lines`:
  read all of `in` with `io.ReadAll`; on a read error print it to `errOut` and
  return 1; otherwise print `CharCount` of the input and a newline to `out` and
  return 0.
- Leave the other subcommands, the usage message and `WordCount` as they are.

## Acceptance criteria

- `printf '' | e2e-project chars` prints `0` and exits 0.
- `printf 'héllo' | e2e-project chars` prints `5` (the input is 6 bytes).
- `main_test.go` has a table test `TestCharCount` covering at least:
  `""` → 0, `"a"` → 1, `"héllo"` → 5, `"héllo\n"` → 6, `"日本語"` → 3,
  `"a b\tc\n"` → 6, and one invalid UTF-8 input such as `"\xff"` → 1.
- A test runs `run([]string{"chars"}, ...)` on a multi-byte input and checks
  the printed output (`"<n>\n"`) and exit code 0.
- Existing tests, including those for `lines`, still pass, and `gofmt -l .`,
  `go vet ./...`, `go build ./...` and `go test ./...` are clean.
