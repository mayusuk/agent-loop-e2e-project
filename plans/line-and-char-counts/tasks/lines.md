Add `e2e-project lines`, which reads standard input and prints the number of lines (`MINT-SPEC.md`, item 1).

## What to build

- In `main.go`, add `LineCount(s string) int` and a `lines` case in `run`, in the style of `wordcount`.
- Add `lines` to the usage message printed when no command is given.
- Only `\n` ends a line. A non-empty last line without a trailing newline still counts.

## Acceptance criteria

- `lines` prints the count followed by a newline and exits 0.
- A table test in `main_test.go` covers `LineCount`:

  | Input | Count |
  | --- | --- |
  | `""` | 0 |
  | `"a"` | 1 |
  | `"a\n"` | 1 |
  | `"a\nb"` | 2 |
  | `"a\nb\n"` | 2 |
  | `"\n"` | 1 |
  | `"a\n\nb\n"` | 3 |
  | `"a\r\nb\r\n"` | 2 |

- A test runs `lines` through `run` and checks its output and exit code.
- If reading standard input fails, `lines` prints the error to standard error and exits 1, as `wordcount` does.
- The usage message names `lines`, and other commands behave as before.
- `gofmt -l .` lists nothing, and `go vet ./...`, `go build ./...` and `go test ./...` pass.
