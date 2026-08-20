# testfocus — Design Details

## Why this exists

`go test -cover` reports coverage percentage. `git log` reports commit
history. Both are one-dimensional and widely available already — plenty of
tools report each in isolation. What's missing is the combination: which
files are simultaneously under-tested *and* actively changing, since those
are where regressions are most likely to land and least likely to be
caught. `testfocus` exists purely to compute and rank that combined signal;
it deliberately does not try to be a better coverage reporter or a better
`git log` viewer on its own.

## Architecture — four files, pipeline order

1. **`parse.go`** — hand-rolled parser for the Go coverage profile text
   format (`mode: set` header, then `<file>:<startLine>.<startCol>,<endLine>.<endCol>
   <numStmt> <count>` lines), aggregated to per-file statement totals and
   covered-statement totals. Hand-rolled rather than depending on
   `golang.org/x/tools/cover` to keep the module dependency-free — the
   format is simple and stable.
2. **`churn.go`** — `LoadChurnFromGit(repoPath, files)` shells out to
   `git log --follow --format=%H -- <file>` per file and counts the lines
   returned. This is the only file that touches an external process; it's a
   thin, mostly-untested wrapper by design. All the interesting logic
   consumes a plain `map[string]int`, so it's easy to unit test with fake
   data and easy to swap for a different churn source later (e.g. a
   different VCS, or a time-decayed churn metric).
3. **`rank.go`** — the actual differentiator. `Score(coveragePercent,
   churn)` combines the two signals into `churn * (100 - coveragePercent)`,
   and `RankFiles` sorts every file in the union of the coverage and churn
   maps by descending score, breaking ties alphabetically for deterministic
   output. Missing data on either side defaults to zero for that axis
   rather than erroring, since a file untracked by git (generated code) or
   absent from a coverage run (never executed) is common and shouldn't
   crash the tool.
4. **`report.go`** / **`main.go`** — text/JSON rendering and the CLI:
   `testfocus rank --coverage=coverage.out --repo=. [--top=10] [--json]`.

## Why this score formula

`churn * (100 - coverage)` is a simple product, not a weighted sum, on
purpose: either signal being zero should zero out the priority. A file with
100% coverage genuinely doesn't need more tests regardless of how often it
changes; a file that's never touched carries no regression-risk signal here
regardless of how thin its tests are. A weighted-sum formula would let a
very high value on one axis dominate even when the other axis is zero,
which doesn't match the intent (test *effort* aimed at *changing,
under-tested* code).

## Differentiator vs. existing tools

- `go test -cover` / `go tool cover -func`: reports coverage only, no
  churn, no ranking.
- `git log --stat` / churn-analysis scripts: reports change frequency only,
  no coverage awareness.
- Nothing in the common Go tooling ecosystem combines the two into a single
  ranked, actionable worklist — verified via research at design time.

## Exit-code philosophy

`testfocus` exits `0` whenever it ran successfully, *including* when the
worklist contains files at 0% coverage with heavy churn. This is
deliberately different from most static-analysis gates in this portfolio
(e.g. crdshift, which exits `1` on any finding): testfocus is an
informational ranking tool meant to guide human attention, not a pass/fail
CI gate. Wiring its output into a hard gate would require a policy
threshold this tool doesn't try to prescribe. See
[docs/USAGE.md](docs/USAGE.md) for the full exit-code table.

## Testing

Pure-function unit tests for `parse.go`/`rank.go`/`report.go` using Go's
standard `testing` package and `testdata/coverage.out`. `churn.go`'s
`LoadChurnFromGit` is tested against a real throwaway git repo created in
`t.TempDir()` (fast, hermetic, no network) rather than mocked, since it's
a thin wrapper with little logic of its own to fake. `main.go`'s `run()`
function is tested directly with injected stdout/stderr buffers, not via
a subprocess.
