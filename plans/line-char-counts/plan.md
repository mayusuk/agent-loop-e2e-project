# Line and character counts

Source: `MINT-SPEC.md`, items 1 and 2 (the whole spec).

## Goal

Add two subcommands to the CLI, each reading standard input and printing one number:

- `e2e-project lines` prints the number of lines.
- `e2e-project chars` prints the number of characters (runes, not bytes).

## Approach

Both follow the shape `wordcount` already has in `main.go`: a `case` in `run` that reads all of
standard input, and a small exported function that does the counting (`LineCount`, `CharCount`).
Each comes with a table test in `main_test.go`. Only the standard library is needed.

| Task | What it builds | Depends on |
| --- | --- | --- |
| `lines` | Spec item 1, the `lines` subcommand | none |
| `chars` | Spec item 2, the `chars` subcommand | `lines` |

The order comes from the spec, which builds `chars` after `lines` and in the same style. It also
keeps the two changes, which touch the same lines of `run`, from conflicting.

## Decisions the spec leaves open

1. **Output format.** The bare number and a newline, as `wordcount` prints it.
2. **What ends a line.** Only `\n`. A `\r\n` ending therefore counts once, and a lone `\r` does not
   end a line.
3. **Which characters count.** Every rune, including spaces and newlines, so `a\n` has 2
   characters. A letter followed by a combining accent counts as 2 runes.
4. **Invalid UTF-8.** Each invalid byte counts as one character, which is what Go's
   `utf8.RuneCountInString` does. It is not an error.
5. **Usage message.** It names only `wordcount` today. Each task adds its own subcommand to it.

## Out of scope

- The `wordcount` off-by-one in `WordCount`. It is a seeded bug listed in `issues.yaml`, and neither
  task touches or relies on that function.
- The `--version` flag and the `stats` subcommand, which are also listed in `issues.yaml`.
