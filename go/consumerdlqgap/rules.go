package main

import "sort"

// Severity of a finding.
type Severity string

const (
	Blocker Severity = "blocker"
	Warn    Severity = "warn"
)

// Finding is one reported issue.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Kind     string   `json:"kind"`
	Name     string   `json:"name"`
	Message  string   `json:"message"`
}

// Check runs the v0.1 rules against every resource found:
//
//	CD001 (blocker) - aws_sqs_queue (Terraform) or AWS::SQS::Queue (CFN)
//	                   with no redrive_policy/RedrivePolicy pointing at a
//	                   dead-letter queue. Hard config fact.
//	CD002 (warn)     - Kafka consumer source code with a consume/poll loop
//	                   and no retry-count tracking and no dlq/dead-letter/
//	                   retry topic evidence anywhere in the file. Source-
//	                   code heuristic, fundamentally lower-confidence than
//	                   CD001/CD003/CD004 -- see DETAILS.md.
//	CD003 (blocker) - RabbitMQ queue_declare/QueueDeclare with no
//	                   x-dead-letter-exchange argument. Hard config fact.
//	CD004 (blocker) - google_pubsub_subscription (Terraform) with no
//	                   dead_letter_policy block. Hard config fact.
func Check(resources []Resource) []Finding {
	var findings []Finding
	for _, r := range resources {
		if r.Ignored || r.HasDLQ {
			continue
		}
		f, ok := findingFor(r)
		if ok {
			findings = append(findings, f)
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Code < findings[j].Code
	})
	return findings
}

func findingFor(r Resource) (Finding, bool) {
	switch r.Kind {
	case "sqs":
		return Finding{
			Code:     "CD001",
			Severity: Blocker,
			File:     r.File,
			Line:     r.Line,
			Kind:     r.Kind,
			Name:     r.Name,
			Message: "SQS queue \"" + r.Name + "\" has no redrive policy (redrive_policy/RedrivePolicy) pointing " +
				"at a dead-letter queue. A message that always fails processing (a poison message) will be " +
				"redelivered up to the queue's maxReceiveCount default (or forever, depending on visibility " +
				"timeout/retention) with no dead-letter destination to catch it for inspection. Add a " +
				"redrive_policy referencing a dead-letter queue ARN and a maxReceiveCount.",
		}, true
	case "pubsub":
		return Finding{
			Code:     "CD004",
			Severity: Blocker,
			File:     r.File,
			Line:     r.Line,
			Kind:     r.Kind,
			Name:     r.Name,
			Message: "Pub/Sub subscription \"" + r.Name + "\" has no dead_letter_policy block. A message that " +
				"always fails delivery will be redelivered until its retention deadline (default/max 7 days) and " +
				"then silently dropped, with no dead-letter topic to catch it for inspection. Add a " +
				"dead_letter_policy block referencing a dead-letter topic and max_delivery_attempts.",
		}, true
	case "rabbitmq":
		return Finding{
			Code:     "CD003",
			Severity: Blocker,
			File:     r.File,
			Line:     r.Line,
			Kind:     r.Kind,
			Name:     r.Name,
			Message: "RabbitMQ queue \"" + r.Name + "\" is declared with no \"x-dead-letter-exchange\" argument. A " +
				"message that always fails processing (rejected/nacked without requeue, or that expires) has " +
				"nowhere configured to go -- it is dropped instead of being routed somewhere inspectable. Add " +
				"\"x-dead-letter-exchange\" (and optionally \"x-dead-letter-routing-key\") to the queue's arguments.",
		}, true
	case "kafka":
		return Finding{
			Code:     "CD002",
			Severity: Warn,
			File:     r.File,
			Line:     r.Line,
			Kind:     r.Kind,
			Name:     r.Name,
			Message: "Kafka consumer in this file has a consume/poll loop but no evidence of retry-count " +
				"tracking or a differently-named dlq/dead-letter/retry topic anywhere in the file. A message " +
				"that always fails processing may be redelivered forever (at-least-once, no offset commit on " +
				"failure) or silently skipped (offset committed regardless), with no dead-letter destination. " +
				"This is a source-code heuristic (lower confidence than the SQS/RabbitMQ/Pub-Sub config checks " +
				"-- see DETAILS.md): verify manually before treating this as a hard finding, or add a " +
				"'consumerdlqgap:ignore' comment if this consumer's error handling lives elsewhere.",
		}, true
	}
	return Finding{}, false
}
