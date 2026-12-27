# Line and character counts

Source: `MINT-SPEC.md`, items 1 and 2 (the whole spec).

## Goal

Add two subcommands to the CLI: `e2e-project lines` prints the number of lines on standard input, and
`e2e-project chars` prints the number of characters (runes, not bytes).

## Approach

Both follow the existing `wordcount` command: a `case` in `run` in `main.go` that reads all of standard
input and prints the result of a small exported function, with table tests in `main_test.go`.

1. `lines`: add `LineCount` and the `lines` subcommand.
2. `chars`: add `CharCount` and the `chars` subcommand. It depends on `lines`, because the spec
   builds it afterwards and in the same style.

Only the standard library is needed. The `wordcount` off-by-one is outside this spec and stays as it is.

## Decisions the spec leaves open

- **Line endings:** only `\n` ends a line. `\r\n` therefore counts once, and a lone `\r` does not end a line.
- **Newlines are characters:** `chars` counts every rune, including `\n` and `\r`.
- **Combining marks:** `chars` counts runes, so `e` followed by a combining accent is 2.
- **Invalid UTF-8:** each invalid byte counts as one character, as `utf8.RuneCountInString` does; it is not an error.
- **Usage text:** each task adds its command to the usage line.
