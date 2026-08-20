# Examples

`coverage.out` is a sample Go coverage profile for a fictional
`internal/billing` package, matching the numbers shown in the top-level
[README.md](../README.md) quick-start output.

`churn.json` shows the churn counts (`git log --follow` commit counts) that
were combined with `coverage.out` to produce that example output. It's
illustrative only — the CLI always computes churn itself from a real git
repository via `--repo=`; there's no `--churn=<file>` flag. If you're using
`testfocus` as a library rather than the CLI, `RankFiles` takes exactly this
shape (`map[string]int`) as its churn argument, so you can feed it your own
data instead of shelling out to git.

Try it against the real repo:

```bash
export PATH=$PATH:/home/jay/.local/go/bin  # if not already on PATH
go build -o /tmp/testfocus .
/tmp/testfocus rank --coverage=examples/coverage.out --repo=. --top=5
```

Since `examples/coverage.out` references fictional file paths not tracked
by this repository's git history, churn for all three files will show as 0
when run against the real `--repo=.` — the scores above (2000 / 500 / 0)
are illustrative, computed with the `churn.json` values shown here rather
than live git data.
