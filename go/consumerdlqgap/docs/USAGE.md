# Usage

## CLI

```sh
consumerdlqgap check <dir> [--json] [--strict]
```

- `<dir>` — directory to scan, recursively.
- `--json` — emit findings as a JSON array instead of human-readable text.
- `--strict` — exit `1` if any warning (CD002) is found too, not just
  blockers.

## Exit codes

| Code | Meaning |
| :--- | :--- |
| `0` | Clean — no findings, or only CD002 warnings without `--strict` |
| `1` | At least one blocker finding (CD001/CD003/CD004), or a warning with `--strict` |
| `2` | Usage error (bad arguments, directory not found, not a directory) |

## Rules

| Rule | Severity | Scope | Trigger |
| :--- | :--- | :--- | :--- |
| CD001 | blocker | `*.tf`, `*.yaml`/`*.yml` | `aws_sqs_queue` (Terraform) or `AWS::SQS::Queue` (CloudFormation) with no `redrive_policy`/`RedrivePolicy` |
| CD002 | warn | `*.py`, `*.go`, `*.js`, `*.ts` | A file with a Kafka consume/poll call (`confluent_kafka`/`kafka-python`/`segmentio/kafka-go`/`confluent-kafka-go`/`kafkajs`) and no retry-count tracking and no dlq/dead-letter/retry topic evidence anywhere in the file |
| CD003 | blocker | `*.py`, `*.go`, `*.js`, `*.ts` | `channel.queue_declare(...)` / `.QueueDeclare(...)` with no `x-dead-letter-exchange` argument |
| CD004 | blocker | `*.tf` | `google_pubsub_subscription` with no `dead_letter_policy` block |

A queue/resource whose own name looks like a dead-letter queue itself
(matches `dlq` or `dead[-_]letter`, case-insensitive) is never flagged —
a DLQ is a redrive *target*, not required to have a redrive policy of its
own.

## Ignoring findings

**Whole file or glob** — add a `.consumerdlqgapignore` file at the root of
`<dir>`, one glob pattern per line (matched against both the path relative
to `<dir>` and the bare filename):

```
# .consumerdlqgapignore
legacy/**/*.tf
scratch_consumer.py
```

**One construct** — add a `consumerdlqgap:ignore` comment on the
declaration line itself, or on the line immediately above it:

```hcl
resource "aws_sqs_queue" "orders" { # consumerdlqgap:ignore
  name = "orders"
}
```

```python
# consumerdlqgap:ignore
channel.queue_declare(queue='orders')
```

## CD002 confidence caveat

CD002 (the Kafka source-code heuristic) is fundamentally lower-confidence
than CD001/CD003/CD004. Those three are hard facts about declared
infrastructure config: either the attribute/block is present or it is not.
CD002 instead pattern-matches a whole source file for consume/poll calls,
retry-count-shaped identifiers, and dlq/dead-letter/retry-named topics —
it cannot see cross-file error handling, a retry wrapper imported from
elsewhere, or a framework's built-in dead-letter handling (e.g. Spring
Kafka's `DefaultErrorHandler` + `DeadLetterPublishingRecoverer`). Treat a
CD002 finding as "worth a human look", not as a certain gap — see
[`DETAILS.md`](../DETAILS.md) for the full rationale.
