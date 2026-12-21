# Line and character counts

Source of truth: `MINT-SPEC.md` (the whole spec: items 1 and 2).

## Goal

Add two subcommands to the `e2e-project` CLI:

1. `e2e-project lines` reads standard input and prints the number of lines.
2. `e2e-project chars` reads standard input and prints the number of characters
   (runes, not bytes).

## Approach

Follow the existing `wordcount` subcommand in `main.go`:

- Add an exported pure function per count (`LineCount(s string) int`,
  `CharCount(s string) int`) next to `WordCount`.
- Add a `case` to the `switch` in `run` that reads all of `in` with
  `io.ReadAll`, reports a read error on `errOut` with exit code 1, and otherwise
  prints the count followed by a newline on `out` and returns 0.
- Cover each function with a table test in `main_test.go`, and cover the
  subcommand once through `run`.

The spec says each change is "a few lines of Go and a table test", so the plan
is two small tasks. `chars` is built after `lines` and in the same style, so the
`chars` task depends on the `lines` task.

CI (`.github/workflows/ci.yml`) runs `gofmt`, `go vet`, `go build` and
`go test`; each task must keep all four green.

## Decisions the spec leaves open

These are the defaults the tasks use. The owner should check them.

- **What ends a line.** Only `\n` ends a line. `\r\n` therefore counts as one
  line ending, and a lone `\r` is not a line ending. The count is the number of
  `\n` bytes, plus one when the input is non-empty and does not end in `\n`
  (the spec's "a last line without a trailing newline still counts").
  So `""` → 0, `"\n"` → 1, `"a"` → 1, `"a\nb"` → 2, `"a\nb\n"` → 2.
- **Which characters `chars` counts.** Every rune, including newlines, tabs and
  spaces (so `"héllo\n"` → 6). It is `utf8.RuneCountInString`, which counts each
  byte of invalid UTF-8 as one rune; `chars` does not reject invalid input.
- **Output format.** The bare number and a newline, exactly like `wordcount`.
- **Usage message.** The usage line printed with no arguments currently names
  only `wordcount`. The tasks leave it unchanged (the existing test only checks
  for `usage:`); updating it to list all subcommands is left to the owner.
- **Out of scope.** The `WordCount` off-by-one currently on `main` is not part
  of this spec and is not touched by these tasks.

## Tasks

| Key | Title | Depends on |
| --- | --- | --- |
| `lines-subcommand` | Add a `lines` subcommand | — |
| `chars-subcommand` | Add a `chars` subcommand | `lines-subcommand` |
