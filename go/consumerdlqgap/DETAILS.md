# DETAILS

## The gap

Dead-letter-queue (DLQ) configuration is universally recommended best
practice — every major broker's own docs tell you to set one up:

- AWS SQS: [Amazon SQS dead-letter queues](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html)
- Google Pub/Sub: dead-letter topics via `dead_letter_policy`
- RabbitMQ: dead lettering via `x-dead-letter-exchange`
- Kafka: no broker-native DLQ — it is an application-level pattern
  ([Confluent: Kafka Dead Letter Queue](https://www.confluent.io/learn/kafka-dead-letter-queue/))

But "everyone recommends it" and "someone actually checks your repo for it
before you deploy" are two different things. A poison message — one that
always throws on processing, regardless of retry — left with no DLQ:

- On SQS/RabbitMQ: gets redelivered up to a receive-count/TTL limit and
  then is either stuck cycling or dropped, with nowhere for a human to see
  it.
- On Pub/Sub: redelivered until the subscription's message retention
  deadline (7 days max), then silently gone.
- On Kafka: broker has no concept of a DLQ at all — it is entirely on the
  consumer's own retry/produce-elsewhere logic, which is easy to skip
  under deadline pressure and easy to miss in review since nothing forces
  it.

## Research pass (cheap: 2 searches, per the workspace's build-a-package
process)

1. **"static analyzer missing dead letter queue configuration detector"** —
   results were all *what a DLQ is* / *how to monitor one at runtime*
   (Microsoft Learn WCF docs, GeeksforGeeks system-design article, AWS SQS
   docs, Datadog's DLQ *monitoring* product, a MassTransit GitHub issue
   about the infinite-redelivery-loop symptom itself). Nothing that greps
   source/IaC for a missing DLQ *before* deploy.
2. **"kafka consumer no DLQ linter static analysis tool"** — surfaced
   `kafka-dlq-inspector` (a Kotlin/Spring Boot tool for inspecting,
   replaying, and alerting on DLQ topics *that already exist and are
   receiving messages* — a runtime/operational tool, not a static gate)
   and Confluent's own DLQ guide. One article explicitly noted: "there are
   no tools that automate this triage process end to end."

**Conclusion: genuine gap, not crowded.** Every hit found is either (a) a
broker's own docs telling you DLQs are good practice, or (b) a
runtime/operational tool for inspecting an *existing* DLQ's contents after
messages have already landed there. Nothing statically scans consumer
code/IaC and tells you, at CI time, "this consumer has no DLQ path
configured at all." That is exactly the check this package runs.

## Per-rule rationale

### CD001 — SQS: `aws_sqs_queue` / `AWS::SQS::Queue` with no redrive policy (blocker)

A hard config fact: SQS redrive is enabled by an explicit
`redrive_policy` (Terraform) / `RedrivePolicy` (CloudFormation) attribute
naming a target queue ARN and a `maxReceiveCount`. No attribute present
means no dead-letter path exists at all — verifiable by presence/absence
alone, no ambiguity. [AWS docs](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html)
confirm the redrive policy is what turns this on; it is opt-in, never a
queue default.

A queue whose own name looks like a DLQ (matches `dlq`/`dead-letter`,
case-insensitive) is never flagged: the DLQ itself is the redrive
*target* and is not expected to have a redrive policy of its own — flagging
it would be a straightforward false positive against the very DLQ pattern
this tool is trying to encourage.

### CD002 — Kafka consumer source: no retry tracking, no DLQ topic evidence (warn)

**Explicitly lower confidence than CD001/CD003/CD004.** Kafka has no
broker-native dead-letter mechanism — dead-lettering is entirely an
application-level pattern built on top of consume/produce calls
([Confluent](https://www.confluent.io/learn/kafka-dead-letter-queue/),
[Factor House: consumer-side Kafka DLQ](https://factorhouse.io/articles/kafka-dlq-consumer-side/)).
That means there is no single config attribute to check for presence —
only a source-code heuristic: does this file's consume/poll loop show any
sign of retry-count tracking (`retry_count`, `max_retries`, `attempt`,
etc.) or produce to a differently-named dlq/dead-letter/retry topic?

This heuristic **cannot see**:
- Retry/DLQ logic implemented in a different file or a shared library the
  consumer imports.
- Framework-native dead-letter handling that never appears as source text
  in the consumer file itself (e.g. Spring Kafka's
  `DefaultErrorHandler` + `DeadLetterPublishingRecoverer` configured via
  Spring beans/XML elsewhere).
- A message broker/connector-level dead-letter config (e.g. Kafka Connect
  `errors.deadletterqueue.topic.name`) that lives in connector config, not
  consumer source.

For this reason CD002 is `warn`, not `blocker`, and the CLI's own output
and this doc both say so explicitly — treat it as "worth a second look",
never as a certain finding. CD001/CD003/CD004 are hard facts about
declared infrastructure and do not carry this caveat.

### CD003 — RabbitMQ: `queue_declare`/`QueueDeclare` with no `x-dead-letter-exchange` (blocker)

A hard config fact, same shape as CD001: dead lettering in RabbitMQ is
enabled by the `x-dead-letter-exchange` argument passed at queue
declaration time — no argument, no dead-letter path, full stop (there is
no broker-side default). This is standard, well-documented RabbitMQ
behavior; presence/absence of the argument is unambiguous.

### CD004 — Google Pub/Sub: `google_pubsub_subscription` with no `dead_letter_policy` (blocker)

A hard config fact, same shape as CD001: a Pub/Sub subscription only gets
a dead-letter topic if a `dead_letter_policy` block is present, naming a
`dead_letter_topic` and `max_delivery_attempts`. No block, no dead-letter
path — a message that keeps failing acknowledgement is redelivered until
the subscription's retention deadline and then dropped.

## Detection approach

Matching this catalog's no-heavy-dependencies convention (see
`terraformstatelockgap`, which uses a line/regex-based scan rather than a
full HCL AST library), `consumerdlqgap` uses the same lightweight
regex/brace-matching approach for Terraform, a line-and-indentation-based
scan for YAML/CloudFormation (no YAML library), and straightforward regex
matching for source-code rules (RabbitMQ, Kafka). This keeps the binary
dependency-free and the detection logic auditable, at the cost of being a
heuristic rather than a full parse for the YAML and source-code rules —
disclosed above per rule.

## Out of scope for v0.1

- Runtime/operational monitoring of an existing DLQ's depth or contents
  (that space already has tools, e.g. `kafka-dlq-inspector`, Datadog DLQ
  monitoring — this package is deliberately upstream of that, at the
  static-gate stage).
- AWS SNS, Azure Service Bus, and other brokers not listed in the v0.1
  scope.
- Kafka Connect connector-level dead-letter config (separate from
  consumer application source).
- A full HCL/YAML AST parse (see Detection approach above).
