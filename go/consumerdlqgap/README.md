# consumerdlqgap

A static analyzer for message-queue consumer code and infrastructure config
(Kafka, AWS SQS, RabbitMQ, Google Pub/Sub) that flags consumers with no
dead-letter-queue or bounded-retry mechanism anywhere nearby — meaning a
poison message (one that always fails processing) gets redelivered forever,
or silently dropped depending on broker defaults, instead of being routed
somewhere a human can inspect it.

This is a source/config-level static gate, not a runtime monitor: it does
not connect to a broker or inspect a running queue's depth or redelivery
count. It reads your Terraform/CloudFormation and consumer source code and
tells you, before deploy, which consumers have no dead-letter path
configured at all. See [`DETAILS.md`](DETAILS.md) for the full research
writeup, including an explicit confidence caveat on the one heuristic rule
(CD002).

## Install

```sh
go install github.com/jay-tank/consumerdlqgap@latest
```

Or build from source:

```sh
CGO_ENABLED=0 go build -o consumerdlqgap .
```

## Usage

```sh
consumerdlqgap check <dir> [--json] [--strict]
```

Recursively scans every file inside `<dir>` for:

| Rule | Severity | What it flags |
| :--- | :--- | :--- |
| CD001 | blocker | `aws_sqs_queue` (Terraform) / `AWS::SQS::Queue` (CloudFormation) with no redrive policy |
| CD002 | warn | Kafka consumer source with a consume/poll loop and no retry-count tracking and no dlq/dead-letter/retry topic evidence |
| CD003 | blocker | RabbitMQ `queue_declare`/`QueueDeclare` with no `x-dead-letter-exchange` argument |
| CD004 | blocker | `google_pubsub_subscription` (Terraform) with no `dead_letter_policy` block |

```sh
$ consumerdlqgap check ./infra
Found 1 finding(s):

  [CD001] (blocker) main.tf:1: sqs "orders"
      SQS queue "orders" has no redrive policy (redrive_policy/RedrivePolicy)
      pointing at a dead-letter queue. ...
```

### Ignoring a finding

- Whole file/glob: add it (one pattern per line) to a `.consumerdlqgapignore`
  file in `<dir>`.
- One construct: add a `consumerdlqgap:ignore` comment on the line, or the
  line immediately above it (`# consumerdlqgap:ignore` / `//
  consumerdlqgap:ignore`).

### Exit codes

| Code | Meaning |
| :--- | :--- |
| `0` | Clean — no findings, or only CD002 warnings without `--strict` |
| `1` | At least one blocker (CD001/CD003/CD004), or a warning with `--strict` |
| `2` | Usage error |

See [`docs/USAGE.md`](docs/USAGE.md) for full flag/rule detail and
[`DETAILS.md`](DETAILS.md) for the research behind each rule and the honest
confidence caveat on CD002.
