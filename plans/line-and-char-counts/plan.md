# Line and character counts

Source of truth: `MINT-SPEC.md` (the whole spec, items 1 and 2).

## Goal

Add two subcommands to the `e2e-project` CLI:

1. `e2e-project lines` reads standard input and prints the number of lines.
2. `e2e-project chars` reads standard input and prints the number of characters, counted as
   runes rather than bytes.

## Approach

Each subcommand follows the pattern `wordcount` already uses in `main.go`:

- a new `case` in `run` reads all of `in` with `io.ReadAll`. On a read error it prints the error
  to `errOut` and returns 1. Otherwise it prints the count with `fmt.Fprintln(out, n)` and
  returns 0.
- the count comes from a small exported pure function (`LineCount(s string) int`,
  `CharCount(s string) int`), so it can be tested on its own.
- `main_test.go` gets a table test for each function and a test that runs the subcommand through
  `run`.

Each change is a few lines of Go, as the spec asks. The two tasks touch the same `switch` and the
same test file, so `chars` depends on `lines`. That ordering matches the spec ("built after
`lines` and in the same style") and avoids merge conflicts.

No new dependencies. `unicode/utf8` from the standard library covers rune counting. CI
(`gofmt`, `go vet`, `go build`, `go test`) must pass.

## Decisions the spec leaves open (the owner should check these)

1. **What counts as a line.** The plan counts newline (`\n`) characters, plus one more when the
   input is not empty and does not end in `\n`. So `""` gives 0, `"a"` gives 1, `"a\n"` gives 1,
   `"a\nb"` gives 2 and `"\n\n"` gives 2. A lone `\r` is not a line break, and `\r\n` counts
   once, through its `\n`.
2. **Newlines count as characters.** `chars` counts every rune in the input, including newlines
   and other whitespace, the way `wc -m` does. For example, `"héllo\n"` gives 6.
3. **Invalid UTF-8.** `chars` uses `utf8.RuneCountInString`, so each invalid byte counts as one
   character (U+FFFD) instead of causing an error. The exit status stays 0.
4. **Usage message.** The usage line printed when no command is given currently names only
   `wordcount`. The plan leaves it unchanged, so the existing test that checks for `usage:`
   still passes. Listing the new commands in it is optional and does not block these tasks.
