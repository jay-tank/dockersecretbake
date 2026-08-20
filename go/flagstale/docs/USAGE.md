# Usage

## CLI

```sh
flagstale scan <source-dir> <flag-state.json|yaml> [--json]
```

`<source-dir>` is walked recursively; `.git`, `node_modules`, `vendor`, and
`__pycache__` directories are skipped automatically. `<flag-state.json|yaml>`
is a flat mapping of flag key to status:

```json
{
  "new-checkout": "fully_rolled_out",
  "legacy-cart": "killed",
  "dark-mode": "active"
}
```

or equivalently as YAML:

```yaml
new-checkout: fully_rolled_out
legacy-cart: killed
dark-mode: active
```

Every flag-platform export format is different, so flagstale expects you to
produce this flat file yourself — typically a small script against your
platform's export/API, run once per CI job or checked in and refreshed
periodically. See `examples/flags.json` for a worked example.

## Exit codes

| Code | Meaning                                                |
|------|----------------------------------------------------------|
| 0    | No findings, or warnings only (FS003)                     |
| 1    | At least one blocker finding (FS001 and/or FS002)          |
| 2    | Usage error, missing/unreadable file, or invalid flag state |

## CI wiring (GitHub Actions)

```yaml
- name: Check for stale feature flags
  run: |
    go install github.com/jay-tank/flagstale@latest
    flagstale scan ./src flags.json
```

A non-zero exit fails the job on any blocker finding (FS001/FS002), while
FS003 warnings print but never block — keep `--json` output as a build
artifact if you want to track warnings over time without gating merges on
them.

## Interpreting findings

- **FS001** (`fully_rolled_out`) — delete the `if` check and keep the
  branch body unconditionally; delete the `else` branch entirely if one
  exists.
- **FS002** (`killed`) — delete the `if` branch body and the check itself;
  if an `else` branch exists, keep its body unconditionally and delete the
  `if`/`else` wrapper.
- **FS003** (unknown key) — confirm with your flag platform whether the key
  was deleted (delete the dead code the same way as FS001/FS002, once you
  know which way it resolved) or whether it's a typo (fix the key). This
  never blocks the build by itself — see the exit-code table above.

## Try it against the bundled example

```sh
git clone https://github.com/jay-tank/flagstale
cd flagstale
go run . scan examples/src examples/flags.json
```

This reports one FS001 (Go), one FS002 (Python), and one FS003 (Go) —
matching the comments in `examples/src/checkout.go` and
`examples/src/app.py`.

## Known limitation: line-local matching

flagstale's regex matching and if/else pairing both work line by line (see
DETAILS.md for the full list of cases). A flag call split across multiple
lines, or hidden behind a helper function, will not be recognized as an
if-condition even when it functionally is one. Workaround: keep flag checks
as direct, single-line calls in the `if` condition itself, or treat findings
on such code as needing manual confirmation.
