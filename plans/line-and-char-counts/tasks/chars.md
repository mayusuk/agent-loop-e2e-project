Add `e2e-project chars`, which reads standard input and prints the number of characters: runes, not bytes (`MINT-SPEC.md`, item 2). It is built after `lines` and in the same style.

## What to build

- In `main.go`, add `CharCount(s string) int`, using `utf8.RuneCountInString`, and a `chars` case in `run`, in the style of `lines`.
- Add `chars` to the usage message printed when no command is given.
- Every rune counts, including newlines. Each invalid UTF-8 byte counts as one character.

## Acceptance criteria

- `chars` prints the count followed by a newline and exits 0.
- A table test in `main_test.go` covers `CharCount` (inputs are Go string literals):

  | Input | Count |
  | --- | --- |
  | `""` | 0 |
  | `"abc"` | 3 |
  | `"a\nb\n"` | 4 |
  | `"h\u00e9llo"` | 5 |
  | `"\u65e5\u672c\u8a9e"` | 3 |
  | `"e\u0301"` | 2 |
  | `"a\xffb"` | 3 |

- A test runs `chars` through `run` with non-ASCII input and checks its output and exit code.
- If reading standard input fails, `chars` prints the error to standard error and exits 1, as `lines` does.
- The usage message names `chars`, and other commands behave as before.
- `gofmt -l .` lists nothing, and `go vet ./...`, `go build ./...` and `go test ./...` pass.
