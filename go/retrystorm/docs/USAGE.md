# Usage

```sh
retrystorm scan <source-dir> [--json] [--strict]
```

## Arguments

- `<source-dir>` — directory to scan recursively. `.go` and `.json` files are
  read; `.git`, `vendor`, and `node_modules` directories are skipped.

## Flags

- `--json` — emit findings as an indented JSON array instead of human-readable text.
- `--strict` — also fail (exit `1`) when only RS003 warnings are present. Without
  this flag, RS003 alone exits `0` (it's a lower-confidence heuristic — see
  DETAILS.md for why it's a warning, not a blocker).

## Exit codes

| Code | Meaning |
|------|---------|
| `0`  | Clean, or only RS003 warnings without `--strict` |
| `1`  | At least one RS001/RS002 blocker, or a warning present with `--strict` |
| `2`  | Usage error: bad arguments, missing source directory, or source path is not a directory |

## Examples

Scan a Go service tree, human-readable output:

```sh
retrystorm scan ./cmd/payments-service
```

Scan and emit JSON for CI tooling:

```sh
retrystorm scan ./cmd/payments-service --json
```

Fail CI on RS003 warnings too (stricter gate):

```sh
retrystorm scan ./cmd/payments-service --strict
```

## Output shape (`--json`)

```json
[
  {
    "code": "RS001",
    "severity": "blocker",
    "message": "retry.Do call has no exponential backoff configured ...",
    "construct": "retry-go",
    "file": "internal/client/payments.go",
    "line": 42
  }
]
```

`construct` is one of `retry-go`, `retryablehttp`, `handrolled-loop`, or
`grpc-retry-policy`.

## CI integration

```yaml
- name: retrystorm
  run: |
    go install github.com/jay-tank/retrystorm@latest
    retrystorm scan ./... --strict
```

(retrystorm takes a single directory, not a Go package pattern — pass your
repo root or the specific service directory, e.g. `retrystorm scan .`)
