# Line and character counts

Source of truth: `MINT-SPEC.md` (items 1 and 2). This plan covers the whole spec.

## Goal

Add two subcommands to `e2e-project`, both of which read all of standard input and print one
integer followed by a newline:

1. `lines`: the number of lines. A last line without a trailing newline still counts, and empty
   input prints `0`.
2. `chars`: the number of characters, counted as Unicode code points (runes), not bytes.

## Approach

Each change is a few lines of Go in `main.go` and a table test in `main_test.go`, following the
existing `wordcount` subcommand:

- an exported pure function (`LineCount(s string) int`, `CharCount(s string) int`) that holds the
  counting logic;
- a `case` in `run` that reads stdin with `io.ReadAll`, prints the function's result with
  `fmt.Fprintln`, and exits 1 with the error on stderr if reading fails;
- a table-driven test of the function plus a test through `run` that checks stdout, stderr and
  exit code 0.

`chars` is built after `lines` and in the same style, so its task depends on the `lines` task.
Both tasks edit the same `switch` and usage line, so building them in order also avoids merge
conflicts.

`WordCount` and the rest of `main.go` are out of scope: neither task touches them.

## Decisions the spec leaves open

These are the choices the tasks make. The owner should check them.

- **What a line is.** A line ends at `\n`. The count is the number of `\n` bytes, plus one if the
  input is non-empty and does not end in `\n`. So `"a"` → 1, `"a\n"` → 1, `"a\nb"` → 2,
  `"\n"` → 1, `"\n\n"` → 2. A `\r\n` ending counts as one line (the `\r` is part of the line);
  a lone `\r` is not a line break.
- **Invalid UTF-8 in `chars`.** Count with `utf8.RuneCountInString`, which counts each invalid byte
  as one character. The command does not reject invalid input.
- **Newlines are characters.** `chars` counts every rune, including `\n` and other whitespace, the
  way `wc -m` does. So `"héllo\n"` → 6.
- **Usage message.** The usage line becomes `usage: e2e-project wordcount|lines|chars` as each
  command lands (the `lines` task adds `lines`, the `chars` task adds `chars`). The existing test
  only checks for `usage:`, so this does not break it.
- **Read errors** exit 1 with the error on stderr, as `wordcount` does.
