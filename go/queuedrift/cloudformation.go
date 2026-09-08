package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// cfnJSON is a minimal decode target for a CloudFormation/SAM template's
// Resources section, enough to pull out AWS::SQS::Queue resources and their
// literal properties. Property values that are not plain strings/numbers
// (e.g. Fn::Sub, Ref) are left as opaque JSON and skipped.
type cfnJSON struct {
	Resources map[string]struct {
		Type       string          `json:"Type"`
		Properties json.RawMessage `json:"Properties"`
	} `json:"Resources"`
}

type cfnQueueProps struct {
	QueueName         json.RawMessage `json:"QueueName"`
	VisibilityTimeout json.RawMessage `json:"VisibilityTimeout"`
}

// ParseCloudFormationJSON extracts AWS::SQS::Queue resources from a
// CloudFormation/SAM template in JSON form.
func ParseCloudFormationJSON(path string) ([]Queue, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var tpl cfnJSON
	if err := json.Unmarshal(data, &tpl); err != nil {
		return nil, err
	}

	var queues []Queue
	for name, res := range tpl.Resources {
		if res.Type != "AWS::SQS::Queue" {
			continue
		}
		q := Queue{Name: name, VisibilityTimeout: -1, Source: path}
		if len(res.Properties) > 0 {
			var props cfnQueueProps
			if err := json.Unmarshal(res.Properties, &props); err == nil {
				if s, ok := literalString(props.QueueName); ok {
					q.QueueName = s
				}
				if n, ok := literalInt(props.VisibilityTimeout); ok {
					q.VisibilityTimeout = n
				}
			}
		}
		queues = append(queues, q)
	}
	return queues, nil
}

func literalString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, true
	}
	return "", false
}

func literalInt(raw json.RawMessage) (int, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	var n int
	if err := json.Unmarshal(raw, &n); err == nil {
		return n, true
	}
	// CloudFormation also permits numeric properties as strings, e.g. "30".
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if v, convErr := strconv.Atoi(strings.TrimSpace(s)); convErr == nil {
			return v, true
		}
	}
	return 0, false
}

// YAML parsing: CloudFormation YAML templates have a fairly regular,
// predictable structure for resource blocks (2-space indentation per
// nesting level, no flow-style collections in practice). Rather than take a
// YAML library dependency, this uses a minimal line-based/indentation-aware
// scanner tailored to that regularity. See DETAILS.md for why this choice
// was made and its documented limits (no support for YAML anchors/aliases,
// flow-style `{...}`/`[...]` properties, or CloudFormation intrinsic
// function shorthand like `!Sub`/`!Ref` resolving to a literal value).
var (
	yamlResourceNameRe = regexp.MustCompile(`^  ([A-Za-z0-9]+):\s*$`)
	yamlTypeLineRe     = regexp.MustCompile(`^\s*Type:\s*(\S+)\s*$`)
	yamlPropertiesRe   = regexp.MustCompile(`^\s*Properties:\s*$`)
	yamlQueueNameRe    = regexp.MustCompile(`^\s*QueueName:\s*"?([^"\s]+)"?\s*$`)
	yamlVisTimeoutRe   = regexp.MustCompile(`^\s*VisibilityTimeout:\s*"?(\d+)"?\s*$`)
	yamlKeyAtIndentRe  = regexp.MustCompile(`^(\s*)\S`)
)

// ParseCloudFormationYAML extracts AWS::SQS::Queue resources from a
// CloudFormation/SAM template in YAML form using a line-based scan.
func ParseCloudFormationYAML(path string) ([]Queue, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")

	var queues []Queue
	inResources := false
	var cur *Queue

	flush := func() {
		if cur != nil {
			queues = append(queues, *cur)
			cur = nil
		}
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(line, "Resources:") {
			inResources = true
			continue
		}
		if !inResources {
			continue
		}
		// A top-level (0-indent) key other than Resources ends the section.
		if m := yamlKeyAtIndentRe.FindStringSubmatch(line); m != nil && len(m[1]) == 0 {
			flush()
			inResources = false
			continue
		}

		if m := yamlResourceNameRe.FindStringSubmatch(line); m != nil {
			flush()
			cur = &Queue{Name: m[1], VisibilityTimeout: -1, Source: path}
			continue
		}

		if cur == nil {
			continue
		}

		if m := yamlTypeLineRe.FindStringSubmatch(line); m != nil {
			if m[1] != "AWS::SQS::Queue" {
				// Not a queue; drop it so we don't record a false positive.
				cur = nil
			}
			continue
		}
		if yamlPropertiesRe.MatchString(line) {
			continue
		}
		if m := yamlQueueNameRe.FindStringSubmatch(line); m != nil {
			cur.QueueName = m[1]
			continue
		}
		if m := yamlVisTimeoutRe.FindStringSubmatch(line); m != nil {
			n, convErr := strconv.Atoi(m[1])
			if convErr == nil {
				cur.VisibilityTimeout = n
			}
			continue
		}
	}
	flush()

	return queues, nil
}

// ParseCloudFormationPath parses a single CFN/SAM file (.json/.yaml/.yml) or,
// for a directory, every such file within it, returning all discovered
// AWS::SQS::Queue resources.
func ParseCloudFormationPath(path string) ([]Queue, error) {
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
			ext := strings.ToLower(filepath.Ext(p))
			if ext == ".json" || ext == ".yaml" || ext == ".yml" {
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
		ext := strings.ToLower(filepath.Ext(f))
		var qs []Queue
		var err error
		if ext == ".json" {
			qs, err = ParseCloudFormationJSON(f)
		} else {
			qs, err = ParseCloudFormationYAML(f)
		}
		if err != nil {
			return nil, err
		}
		all = append(all, qs...)
	}
	return all, nil
}
