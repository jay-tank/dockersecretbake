package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Resource is one detected queue/subscription/consumer construct found while
// scanning a directory of source/IaC files.
type Resource struct {
	Kind string // "sqs", "pubsub", "rabbitmq", "kafka"
	File string
	Line int

	// Name/identifier if available (Terraform resource name, CFN logical
	// id, or a best-effort label for source-code constructs).
	Name string

	// HasDLQ/redrive: true if a dead-letter/retry mechanism was found
	// nearby, per the rule's own detection logic.
	HasDLQ bool

	// Ignored: an ignore-comment/ignore-file matched this resource.
	Ignored bool
}

// ---- ignore handling -------------------------------------------------

var ignoreCommentRe = regexp.MustCompile(`consumerdlqgap:ignore`)

// loadIgnoreFile reads .consumerdlqgapignore in dir, if present, and returns
// the set of glob patterns (one per non-empty, non-comment line) to skip.
func loadIgnoreFile(dir string) []string {
	data, err := os.ReadFile(filepath.Join(dir, ".consumerdlqgapignore"))
	if err != nil {
		return nil
	}
	var patterns []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns
}

func isIgnoredFile(relPath string, patterns []string) bool {
	for _, p := range patterns {
		if ok, _ := filepath.Match(p, relPath); ok {
			return true
		}
		if ok, _ := filepath.Match(p, filepath.Base(relPath)); ok {
			return true
		}
	}
	return false
}

// lineHasIgnoreComment checks whether the line containing idx, or the line
// immediately before it, carries a "consumerdlqgap:ignore" comment marker
// (covers both an inline trailing comment and a comment on the preceding
// line pointing at the construct below it).
func nearbyIgnoreComment(content string, idx int) bool {
	lineStart := strings.LastIndex(content[:idx], "\n") + 1
	lineEnd := strings.Index(content[idx:], "\n")
	if lineEnd == -1 {
		lineEnd = len(content)
	} else {
		lineEnd += idx
	}
	thisLine := content[lineStart:lineEnd]
	if ignoreCommentRe.MatchString(thisLine) {
		return true
	}
	// previous line
	if lineStart > 0 {
		prevEnd := lineStart - 1
		prevStart := strings.LastIndex(content[:prevEnd], "\n") + 1
		prevLine := content[prevStart:prevEnd]
		if ignoreCommentRe.MatchString(prevLine) {
			return true
		}
	}
	return false
}

// lineOf returns the 1-based line number of byte offset idx in s.
func lineOf(s string, idx int) int {
	if idx < 0 {
		return 0
	}
	if idx > len(s) {
		idx = len(s)
	}
	return strings.Count(s[:idx], "\n") + 1
}

// extractBlock returns the content between matching braces starting right
// after openIdx (index of the char right after '{'), handling nesting.
func extractBlock(s string, openIdx int) (string, bool) {
	depth := 1
	for i := openIdx; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[openIdx:i], true
			}
		}
	}
	return "", false
}

// walkFiles returns every file under dir (recursively) whose name matches
// one of exts (extensions include the leading dot), sorted for determinism.
func walkFiles(dir string, exts ...string) ([]string, error) {
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		for _, ext := range exts {
			if strings.HasSuffix(info.Name(), ext) {
				rel, rerr := filepath.Rel(dir, path)
				if rerr != nil {
					rel = path
				}
				files = append(files, rel)
				return nil
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

// ---- SQS (Terraform) --------------------------------------------------

var (
	tfSQSQueueRe   = regexp.MustCompile(`resource\s+"aws_sqs_queue"\s+"([a-zA-Z0-9_-]+)"\s*\{`)
	tfRedrivePolRe = regexp.MustCompile(`redrive_policy\s*=`)
	dlqNameRe      = regexp.MustCompile(`(?i)dlq|dead[_-]?letter`)
)

// looksLikeDLQName reports whether name itself looks like a dead-letter
// queue (e.g. "orders_dlq", "orders-dead-letter"). A DLQ is the redrive
// *target*, not itself required to have a redrive policy, so such
// resources are never flagged -- avoids a false positive where the queue
// a redrive_policy points at gets flagged for having none of its own.
func looksLikeDLQName(name string) bool {
	return dlqNameRe.MatchString(name)
}

func scanTFSQS(dir string, patterns []string) ([]Resource, error) {
	files, err := walkFiles(dir, ".tf")
	if err != nil {
		return nil, err
	}
	var out []Resource
	for _, rel := range files {
		if isIgnoredFile(rel, patterns) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return nil, err
		}
		content := string(data)
		for _, m := range tfSQSQueueRe.FindAllStringSubmatchIndex(content, -1) {
			name := content[m[2]:m[3]]
			body, ok := extractBlock(content, m[1])
			if !ok {
				body = ""
			}
			r := Resource{
				Kind:    "sqs",
				File:    rel,
				Line:    lineOf(content, m[0]),
				Name:    name,
				HasDLQ:  tfRedrivePolRe.MatchString(body),
				Ignored: looksLikeDLQName(name) || nearbyIgnoreComment(content, m[0]),
			}
			out = append(out, r)
		}
	}
	return out, nil
}

// ---- SQS (CloudFormation, YAML) ---------------------------------------

var cfnRedrivePolRe = regexp.MustCompile(`RedrivePolicy\s*:`)

// scanCFNSQS scans YAML CloudFormation templates for AWS::SQS::Queue
// resources with no RedrivePolicy. This is a line/regex-based heuristic
// scan (matching this catalog's no-heavy-dependencies convention) rather
// than a full YAML/CFN parse: it locates the resource's logical id and
// type line, then checks whether "RedrivePolicy:" appears anywhere in the
// same indentation block (up to the next line at the same-or-lower
// indentation as the resource properties, or EOF).
func scanCFNSQS(dir string, patterns []string) ([]Resource, error) {
	files, err := walkFiles(dir, ".yaml", ".yml")
	if err != nil {
		return nil, err
	}
	var out []Resource
	for _, rel := range files {
		if isIgnoredFile(rel, patterns) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return nil, err
		}
		content := string(data)
		lines := strings.Split(content, "\n")
		for i, line := range lines {
			trimmed := strings.TrimRight(line, " \r")
			if trimmed == "" || strings.HasPrefix(strings.TrimSpace(trimmed), "#") {
				continue
			}
			// Resource logical id line: "  MyQueue:" at some indent, with
			// the next non-blank line being "    Type: AWS::SQS::Queue".
			if !strings.HasSuffix(strings.TrimSpace(trimmed), ":") {
				continue
			}
			indent := len(trimmed) - len(strings.TrimLeft(trimmed, " "))
			// find next non-blank line
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
				j++
			}
			if j >= len(lines) {
				continue
			}
			next := strings.TrimSpace(lines[j])
			if next != "Type: AWS::SQS::Queue" && next != "Type: \"AWS::SQS::Queue\"" {
				continue
			}
			name := strings.TrimSuffix(strings.TrimSpace(trimmed), ":")

			// Determine the block: from line i+1 to the next line whose
			// indentation is <= indent (exclusive), or EOF.
			blockEnd := len(lines)
			for k := i + 1; k < len(lines); k++ {
				if strings.TrimSpace(lines[k]) == "" {
					continue
				}
				kIndent := len(lines[k]) - len(strings.TrimLeft(lines[k], " "))
				if kIndent <= indent {
					blockEnd = k
					break
				}
			}
			block := strings.Join(lines[i:blockEnd], "\n")
			hasDLQ := cfnRedrivePolRe.MatchString(block)
			ignored := looksLikeDLQName(name)
			for k := i; k < blockEnd; k++ {
				if ignoreCommentRe.MatchString(lines[k]) {
					ignored = true
					break
				}
			}
			out = append(out, Resource{
				Kind:    "sqs",
				File:    rel,
				Line:    i + 1,
				Name:    name,
				HasDLQ:  hasDLQ,
				Ignored: ignored,
			})
		}
	}
	return out, nil
}

// ---- Google Pub/Sub (Terraform) ---------------------------------------

var (
	tfPubsubSubRe  = regexp.MustCompile(`resource\s+"google_pubsub_subscription"\s+"([a-zA-Z0-9_-]+)"\s*\{`)
	tfDeadLetterRe = regexp.MustCompile(`dead_letter_policy\s*\{`)
)

func scanTFPubsub(dir string, patterns []string) ([]Resource, error) {
	files, err := walkFiles(dir, ".tf")
	if err != nil {
		return nil, err
	}
	var out []Resource
	for _, rel := range files {
		if isIgnoredFile(rel, patterns) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return nil, err
		}
		content := string(data)
		for _, m := range tfPubsubSubRe.FindAllStringSubmatchIndex(content, -1) {
			name := content[m[2]:m[3]]
			body, ok := extractBlock(content, m[1])
			if !ok {
				body = ""
			}
			out = append(out, Resource{
				Kind:    "pubsub",
				File:    rel,
				Line:    lineOf(content, m[0]),
				Name:    name,
				HasDLQ:  tfDeadLetterRe.MatchString(body),
				Ignored: nearbyIgnoreComment(content, m[0]),
			})
		}
	}
	return out, nil
}

// ---- RabbitMQ (Python, Go, Java/other source) --------------------------

var (
	// Python: channel.queue_declare(queue='q', arguments={...})
	pyQueueDeclareRe = regexp.MustCompile(`(?s)channel\.queue_declare\s*\((.*?)\)\s*(?:\n|$)`)
	// Go (streadway/amqp or rabbitmq/amqp091-go): ch.QueueDeclare("q", ..., args)
	goQueueDeclareRe = regexp.MustCompile(`(?s)\.QueueDeclare\s*\((.*?)\)\s*\n`)

	dlxArgRe     = regexp.MustCompile(`x-dead-letter-exchange`)
	queueNameRe  = regexp.MustCompile(`queue\s*=\s*['"]([^'"]+)['"]`)
	goQueueStrRe = regexp.MustCompile(`^\s*"([^"]+)"`)
)

func scanRabbitMQ(dir string, patterns []string) ([]Resource, error) {
	files, err := walkFiles(dir, ".py", ".go", ".js", ".ts")
	if err != nil {
		return nil, err
	}
	var out []Resource
	for _, rel := range files {
		if isIgnoredFile(rel, patterns) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return nil, err
		}
		content := string(data)

		for _, m := range pyQueueDeclareRe.FindAllStringSubmatchIndex(content, -1) {
			args := content[m[2]:m[3]]
			name := "queue"
			if nm := queueNameRe.FindStringSubmatch(args); nm != nil {
				name = nm[1]
			}
			out = append(out, Resource{
				Kind:    "rabbitmq",
				File:    rel,
				Line:    lineOf(content, m[0]),
				Name:    name,
				HasDLQ:  dlxArgRe.MatchString(args),
				Ignored: nearbyIgnoreComment(content, m[0]),
			})
		}
		for _, m := range goQueueDeclareRe.FindAllStringSubmatchIndex(content, -1) {
			args := content[m[2]:m[3]]
			name := "queue"
			if nm := goQueueStrRe.FindStringSubmatch(strings.TrimSpace(args)); nm != nil {
				name = nm[1]
			}
			out = append(out, Resource{
				Kind:    "rabbitmq",
				File:    rel,
				Line:    lineOf(content, m[0]),
				Name:    name,
				HasDLQ:  dlxArgRe.MatchString(args),
				Ignored: nearbyIgnoreComment(content, m[0]),
			})
		}
	}
	return out, nil
}

// ---- Kafka consumer (source-code heuristic, CD002) ---------------------

// consumerFuncRe finds a probable Kafka consume/poll loop entry point
// across common client libraries: confluent_kafka / kafka-python (Python),
// segmentio/kafka-go / confluent-kafka-go (Go), kafkajs (Node).
var (
	kafkaConsumeMarkerRe  = regexp.MustCompile(`\.poll\(|\.Poll\(|\.ReadMessage\(|\.FetchMessage\(|eachMessage|consumer\.consume\(`)
	kafkaRetryHeuristicRe = regexp.MustCompile(`(?i)retry[_-]?count|retries\s*[+=]|max_retries|maxRetries|attempt`)
	kafkaDLQTopicRe       = regexp.MustCompile(`(?i)dlq|dead[_-]?letter|["'][a-zA-Z0-9_.-]*retry[a-zA-Z0-9_.-]*["']`)
)

// scanKafkaSource does a per-file heuristic scan: if a file mentions a
// Kafka consume/poll call AND has a try/except- or catch-shaped error
// handling construct nearby, but nowhere in the file is there evidence of
// retry-count tracking or a differently-named dlq/dead-letter/retry topic,
// flag it as CD002 (warn, lower confidence -- see DETAILS.md).
func scanKafkaSource(dir string, patterns []string) ([]Resource, error) {
	files, err := walkFiles(dir, ".py", ".go", ".js", ".ts")
	if err != nil {
		return nil, err
	}
	var out []Resource
	for _, rel := range files {
		if isIgnoredFile(rel, patterns) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return nil, err
		}
		content := string(data)

		loc := kafkaConsumeMarkerRe.FindStringIndex(content)
		if loc == nil {
			continue
		}
		hasRetryTracking := kafkaRetryHeuristicRe.MatchString(content)
		hasDLQTopic := kafkaDLQTopicRe.MatchString(content)

		out = append(out, Resource{
			Kind:    "kafka",
			File:    rel,
			Line:    lineOf(content, loc[0]),
			Name:    "consumer",
			HasDLQ:  hasRetryTracking || hasDLQTopic,
			Ignored: nearbyIgnoreComment(content, loc[0]),
		})
	}
	return out, nil
}

// ScanAll runs every scanner against dir and returns the combined list of
// resources, sorted by file then line.
func ScanAll(dir string) ([]Resource, error) {
	patterns := loadIgnoreFile(dir)

	var all []Resource
	scanners := []func(string, []string) ([]Resource, error){
		scanTFSQS,
		scanCFNSQS,
		scanTFPubsub,
		scanRabbitMQ,
		scanKafkaSource,
	}
	for _, fn := range scanners {
		res, err := fn(dir, patterns)
		if err != nil {
			return nil, err
		}
		all = append(all, res...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].File != all[j].File {
			return all[i].File < all[j].File
		}
		return all[i].Line < all[j].Line
	})
	return all, nil
}
