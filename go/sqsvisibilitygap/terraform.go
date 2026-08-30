package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Queue is a queue definition extracted from IaC (Terraform or CloudFormation).
type Queue struct {
	// Name is the logical resource name (Terraform resource label, or
	// CloudFormation logical resource id).
	Name string
	// QueueName, if present, is a literal AWS queue name string found in the
	// resource body (Terraform's `name` attribute, or CloudFormation's
	// `QueueName` property). May be empty if the queue name is computed.
	QueueName string
	// VisibilityTimeout is the declared VisibilityTimeout in seconds.
	VisibilityTimeout int
	// Source is the file the queue was declared in, for reporting.
	Source string
}

var tfResourceHeaderRe = regexp.MustCompile(`^\s*resource\s+"aws_sqs_queue"\s+"([A-Za-z0-9_-]+)"\s*\{`)
var tfVisibilityRe = regexp.MustCompile(`^\s*visibility_timeout_seconds\s*=\s*(\d+)\s*$`)
var tfNameRe = regexp.MustCompile(`^\s*name\s*=\s*"([^"]*)"\s*$`)

// ParseTerraformFile extracts aws_sqs_queue resources from a single .tf file
// using a line-based scan of resource blocks.
//
// This is deliberately NOT a full HCL parser (no github.com/hashicorp/hcl/v2
// dependency, per this workspace's dependency-free convention). It tracks
// brace depth to find the extent of each `resource "aws_sqs_queue" "x" { ... }`
// block, and within that block looks for `visibility_timeout_seconds = <N>`
// and `name = "<literal>"` lines matched against fixed regexes. See
// DETAILS.md for the exact limits of this approach (no variable/expression
// evaluation, no interpolation, no multi-line attribute values).
func ParseTerraformFile(path string) ([]Queue, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")

	var queues []Queue
	inBlock := false
	depth := 0
	var cur Queue

	for _, line := range lines {
		if !inBlock {
			if m := tfResourceHeaderRe.FindStringSubmatch(line); m != nil {
				inBlock = true
				depth = strings.Count(line, "{") - strings.Count(line, "}")
				cur = Queue{Name: m[1], VisibilityTimeout: -1, Source: path}
				continue
			}
			continue
		}

		// inside the resource block
		if m := tfVisibilityRe.FindStringSubmatch(line); m != nil {
			n, convErr := strconv.Atoi(m[1])
			if convErr == nil {
				cur.VisibilityTimeout = n
			}
		} else if m := tfNameRe.FindStringSubmatch(line); m != nil {
			cur.QueueName = m[1]
		}

		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			queues = append(queues, cur)
			inBlock = false
		}
	}

	return queues, nil
}

// ParseTerraformPath parses a single .tf file or, for a directory, every .tf
// file directly under it (non-recursive is not assumed — subdirectories are
// walked too) and returns all discovered aws_sqs_queue resources.
func ParseTerraformPath(path string) ([]Queue, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	var files []string
	if info.IsDir() {
		err = filepath.Walk(path, func(p string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if fi.IsDir() {
				return nil
			}
			if strings.HasSuffix(p, ".tf") {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		files = append(files, path)
	}

	var all []Queue
	for _, f := range files {
		qs, err := ParseTerraformFile(f)
		if err != nil {
			return nil, err
		}
		all = append(all, qs...)
	}
	return all, nil
}
