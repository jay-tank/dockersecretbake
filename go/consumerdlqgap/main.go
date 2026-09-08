package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `usage: consumerdlqgap check <dir> [--json] [--strict]

check: scan every file recursively inside <dir> for message-queue
  consumer/config constructs missing a dead-letter-queue or bounded-retry
  mechanism:

    - aws_sqs_queue (Terraform) / AWS::SQS::Queue (CloudFormation) with no
      redrive policy                                          (CD001, blocker)
    - Kafka consumer source (confluent_kafka, kafka-python, segmentio/
      kafka-go, confluent-kafka-go, kafkajs) with no retry-count tracking
      and no dlq/dead-letter/retry topic evidence              (CD002, warn)
    - RabbitMQ queue_declare/QueueDeclare with no
      x-dead-letter-exchange argument                          (CD003, blocker)
    - google_pubsub_subscription (Terraform) with no
      dead_letter_policy block                                 (CD004, blocker)

  Ignore a specific construct with a "consumerdlqgap:ignore" comment on or
  immediately above the line, or ignore whole files/globs via a
  ".consumerdlqgapignore" file (one glob pattern per line) in <dir>.

flags:
  --json    emit findings as a JSON array instead of human-readable text
  --strict  exit 1 on warnings too (default: only blockers affect exit code)

exit codes:
  0  clean (no findings, or only warnings without --strict)
  1  at least one blocker finding (or a warning finding with --strict)
  2  usage error (directory not found, bad arguments)
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprint(stderr, usage)
		return 2
	}

	dir := args[1]
	jsonOut := false
	strict := false
	for _, a := range args[2:] {
		switch a {
		case "--json":
			jsonOut = true
		case "--strict":
			strict = true
		default:
			fmt.Fprint(stderr, usage)
			return 2
		}
	}

	info, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !info.IsDir() {
		fmt.Fprintf(stderr, "consumerdlqgap: %q is not a directory\n", dir)
		return 2
	}

	resources, err := ScanAll(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := Check(resources)

	if jsonOut {
		out, err := RenderJSON(findings)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprint(stdout, RenderText(findings))
	}

	for _, f := range findings {
		if f.Severity == Blocker {
			return 1
		}
		if strict && f.Severity == Warn {
			return 1
		}
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
