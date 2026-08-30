# Usage

## CLI

```sh
sqsvisibilitygap --iac <path> --go <path> [--json] [--strict]
```

| Flag       | Required | Meaning                                                                 |
|------------|----------|--------------------------------------------------------------------------|
| `--iac`    | yes      | Terraform (`.tf`) or CloudFormation/SAM (`.json`/`.yaml`/`.yml`) file or directory. |
| `--go`     | yes      | Go source file or directory containing SQS consumer code.               |
| `--json`   | no       | Emit machine-readable JSON instead of human-readable text.              |
| `--strict` | no       | Treat SV002 (warning) findings as build-failing, exit code 1.           |

Both `--iac` and `--go` are required; sqsvisibilitygap never silently
defaults to a path in the current directory. Omitting either is a usage
error (exit code 2).

`--iac` given a directory scans **both** `.tf` files and CloudFormation/SAM
`.json`/`.yaml`/`.yml` files under it — a real infra repo commonly mixes
formats across services. `--go` given a directory scans every `.go` file
under it recursively (test files, `*_test.go`, are skipped, matching Go's
own convention that they're not part of the buildable package surface being
analyzed).

## Exit codes

| Code | Meaning                                                                    |
|------|-------------------------------------------------------------------------------|
| 0    | No SV001 findings. This is true regardless of SV002 warnings or unmatched queues/consumers — see below. |
| 1    | At least one SV001 finding, or (with `--strict`) at least one SV002 finding.  |
| 2    | Usage error: missing/invalid flags, unreadable path, unrecognized IaC file extension, or a parse error in the IaC/Go input. |

Exit code 0 does **not** mean "everything matched and is safe" — it means
"no SV001 blockers were found." SV002 warnings and unmatched
queues/consumers are always printed (in both text and `--json` output) so a
human or a CI log can see them, but by default only SV001 fails the build.
Use `--strict` if your team wants SV002 to fail CI as well.

## Interpreting findings

- **SV001** — the consumer's own processing-time budget (an explicit
  `VisibilityTimeout` override, or a `context.WithTimeout` duration) exceeds
  the queue's declared `VisibilityTimeout`. Fix by either raising the
  queue's `VisibilityTimeout` to comfortably exceed the consumer's worst-case
  processing time, or lowering/parallelizing the consumer's processing so it
  reliably finishes within the current `VisibilityTimeout`. A common rule of
  thumb (and AWS's own recommendation) is `VisibilityTimeout` >= 6x your
  expected processing time, to leave headroom for retries and
  `ReceiveMessageWaitTimeSeconds` batching.
- **SV002** — the queue's declared `VisibilityTimeout` is low (< 30s) and no
  processing-time signal was found in the matched consumer at all. This is
  not proof of a bug — it may be a consumer that reliably finishes in
  milliseconds — but confirm by either adding an explicit
  `VisibilityTimeout` override (documenting the real budget) or a
  `context.WithTimeout` around the handling logic, so a future SV001 check
  actually has something to compare against.
- **Unmatched queues/consumers, and "0 queue/consumer pairs matched"** —
  sqsvisibilitygap could not establish which consumer reads from which
  queue. Common causes: the `--go` path doesn't contain the consumer for
  that queue at all, the consumer resolves its `QueueUrl` from an
  environment variable or config value rather than a literal (see
  DETAILS.md), or the queue and consumer names simply don't share a
  recognizable substring. This is reported explicitly and does not affect
  the exit code — treat it as "review manually," not as a pass or a
  failure.

## CI wiring (GitHub Actions)

```yaml
- name: Check SQS visibility-timeout vs consumer budget
  run: |
    go install github.com/jay-tank/sqsvisibilitygap@latest
    sqsvisibilitygap --iac ./infra --go ./cmd/worker
```

Add `--strict` once your team is ready to fail builds on SV002 warnings too.
`--json` output is a stable shape you can archive as a build artifact or
feed into another tool without re-parsing human-readable text:

```json
{
  "pairs": [
    {
      "queue": {"Name": "orders", "QueueName": "orders-queue", "VisibilityTimeout": 30, "Source": "infra/queues.tf"},
      "consumer": {"FuncName": "worker", "QueueRef": "...", "HasVisibilityOverride": true, "VisibilityOverrideSeconds": 60, "Source": "cmd/worker/main.go", "Position": 42},
      "findings": [{"code": "SV001", "severity": "blocker", "message": "..."}]
    }
  ],
  "unmatched_queues": [],
  "unmatched_consumers": []
}
```

## Try it against the bundled example

```sh
git clone https://github.com/jay-tank/sqsvisibilitygap
cd sqsvisibilitygap
go run . --iac examples/terraform --go examples/consumer
```

This reports one SV001 (`image_resize` queue: 30s VisibilityTimeout vs. a
90-second `context.WithTimeout` budget in `processImage`) and one clean
match (`webhook_events` queue: 120s VisibilityTimeout comfortably covers
`processWebhook`'s 60-second budget) — matching the comments in
`examples/consumer/worker.go`.

## Known limitation: literal values only

Both the IaC parsers and the Go AST parser only resolve **literal** values —
a plain integer, a plain string, or one of the small set of documented
wrapper shapes (`aws.Int64(30)`, `aws.String("...")`, `<N> * time.Second`).
Anything computed — a Terraform variable, a CloudFormation intrinsic
function, a Go variable assigned from a function call or environment lookup
— is not resolved and is treated as "no value found," which surfaces as an
unmatched item or a queue/consumer missing the relevant signal, never as a
silently wrong number. See DETAILS.md for the complete, per-parser list of
known limits.
