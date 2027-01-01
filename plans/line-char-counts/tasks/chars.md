Add `e2e-project chars`, which reads standard input and prints the number of characters, counted as
runes and not bytes (`MINT-SPEC.md`, item 2). It is built after `lines` and in the same style.

## What to build

- In `main.go`, an exported function `CharCount(s string) int` with a doc comment. It returns
  `utf8.RuneCountInString(s)` from `unicode/utf8`.
- In `run`, a `chars` case in the style of `lines`: read all of standard input, print the count
  followed by a newline and return 0. On a read error, print the error to standard error and
  return 1.
- Add `chars` to the usage message.

Every rune counts, including spaces and newlines. Each invalid UTF-8 byte counts as one character
and is not an error.

Do not change `WordCount`. Its off-by-one is a known bug outside this task.

## Acceptance criteria

- `chars` prints the number of runes as a bare number and a newline, and exits 0.
- Empty input prints `0`.
- Newlines count: `abc\n` prints `4`.
- Multi-byte characters count once each: `héllo`, with a precomposed `é` (U+00E9), prints `5`, and
  `日本` prints `2`.
- An invalid byte counts as one: the Go string `"a\xffb"` prints `3`.
- The usage message names `chars`, and the other commands behave as before.
- A table test in `main_test.go` runs `chars` through `run` and covers empty input, ASCII with a
  newline, multi-byte characters and an invalid byte.
- The `ci` checks pass: `gofmt -l .` lists nothing, and `go vet ./...`, `go build ./...` and
  `go test ./...` succeed.
