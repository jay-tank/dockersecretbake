# sqsvisibilitygap

Cross-reference an AWS SQS queue's declared `VisibilityTimeout` against your
own consumer code's processing-time budget, statically.

SQS's visibility-timeout gotcha is well documented but only ever addressed
as advice: if a consumer takes longer to process a message than the queue's
`VisibilityTimeout`, SQS makes the message visible to *another* consumer
before the first one finishes, causing duplicate processing. Nothing in the
usual IaC-scanning toolchain (tfsec, checkov) cross-references the queue's
declared timeout against what your application code actually does with it —
see [DETAILS.md](DETAILS.md) for the full comparison. sqsvisibilitygap
closes that gap as a small, offline, zero-dependency CLI.

## What it checks (v0.1)

- **SV001** (blocker) — a consumer's processing-time budget (an explicit
  `VisibilityTimeout` override on `ReceiveMessage`/`ReceiveMessageWithContext`,
  or a `context.WithTimeout` wrapping the handling logic) is **greater**
  than the queue's declared `VisibilityTimeout`. This is the genuine bug:
  processing can outlive the visibility window.
- **SV002** (warning) — a consumer reads from a queue with a **low**
  declared `VisibilityTimeout` (< 30s, SQS's own default) and no
  processing-time signal was found in the consumer code at all, so
  sqsvisibilitygap cannot confirm there's no risk either way.

## What it scans

- **Terraform**: `resource "aws_sqs_queue" "<name>" { visibility_timeout_seconds = <N> ... }`
  blocks, via a documented regex/line-based extraction (no
  `github.com/hashicorp/hcl/v2` dependency).
- **CloudFormation/SAM**: `"Type": "AWS::SQS::Queue"` resources with a
  `VisibilityTimeout` property, in JSON or YAML.
- **Go consumer code** (via `go/ast`, no code execution): a call to
  `ReceiveMessage`/`ReceiveMessageWithContext` (AWS SDK v1 or v2 call
  shapes) with an explicit `VisibilityTimeout` field, and/or a
  `context.WithTimeout` whose derived context is used again later in the
  same function.

Queues and consumers are cross-referenced by matching the queue's logical
name / literal queue name against the queue URL or name string resolved
from the Go code. See [DETAILS.md](DETAILS.md) for exactly how matching
works and its honest limits (e.g. a `QueueUrl` loaded from an environment
variable at runtime can't be resolved statically).

## Install

```sh
go install github.com/jay-tank/sqsvisibilitygap@latest
```

## Usage

```sh
sqsvisibilitygap --iac ./infra --go ./cmd/worker
sqsvisibilitygap --iac ./infra/queues.tf --go ./internal/consumer --json
sqsvisibilitygap --iac ./template.yaml --go ./worker.go --strict
```

Both `--iac` and `--go` are required — sqsvisibilitygap never silently
guesses a default path. `--iac` accepts a `.tf`, `.json`, `.yaml`/`.yml`
file, or a directory (both Terraform and CloudFormation/SAM files under it
are scanned). `--go` accepts a `.go` file or a directory of Go source.

If zero queue/consumer pairs can be cross-referenced, sqsvisibilitygap says
so explicitly ("0 queue/consumer pairs matched") rather than reporting false
"all clean" or failing as a usage error. See
[docs/USAGE.md](docs/USAGE.md) for the full flag reference, exit codes, and
worked examples.

## Try it against the bundled example

```sh
git clone https://github.com/jay-tank/sqsvisibilitygap
cd sqsvisibilitygap
go run . --iac examples/terraform --go examples/consumer
```

This reports one SV001 (a 90-second processing budget against a 30-second
`VisibilityTimeout`) and one clean match, matching the comments in
`examples/consumer/worker.go`.

## Exit codes

| Code | Meaning                                             |
|------|------------------------------------------------------|
| 0    | No SV001 findings (SV002 warnings and unmatched items do not affect this by default) |
| 1    | At least one SV001 finding, or (with `--strict`) at least one SV002 finding |
| 2    | Usage error (missing/invalid flags, unreadable path, parse error) |

## Scope

sqsvisibilitygap reads a single Terraform/CloudFormation/SAM path and a
single Go source path per run; it does not talk to the AWS API, does not
execute any code, and does not evaluate variables or expressions in either
the IaC or the Go source — only literal values. This is a deliberate,
documented v0.1 scope; see [DETAILS.md](DETAILS.md) for the full list of
known limits.

## License

MIT — see [LICENSE](LICENSE).
