package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Instruction is one logical Dockerfile instruction (continuation lines
// already joined). Only the fields relevant to secret-layer detection are
// populated for each Kind:
//
//	FROM: Stage is the new stage index this instruction starts.
//	ARG:  Key/Value/HasValue as in dockersecretbake.
//	ENV:  Key/Value/HasValue as in dockersecretbake.
//	RUN:  Raw holds the full command text (shell or exec form, unparsed).
type Instruction struct {
	Kind     string // "FROM", "ARG", "ENV", "RUN"
	Key      string
	Value    string
	HasValue bool
	Raw      string
	Stage    int
	File     string
	Line     int
}

var dockerfileNamePattern = regexp.MustCompile(`(?i)^dockerfile([._-].+)?$|^.+\.dockerfile$`)

// FindDockerfiles resolves a path to a sorted list of Dockerfile paths.
func FindDockerfiles(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		return []string{path}, nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var found []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if dockerfileNamePattern.MatchString(e.Name()) {
			found = append(found, filepath.Join(path, e.Name()))
		}
	}
	sort.Strings(found)

	if len(found) == 0 {
		return nil, fmt.Errorf("no Dockerfile found in %s", path)
	}
	return found, nil
}

// ParseFile reads a Dockerfile and returns every FROM/ARG/ENV/RUN
// instruction in it, in source order, with continuation lines already
// joined into a single logical line. This is a deliberate line-based scan
// (no full Dockerfile AST library) consistent with the other Dockerfile
// parsers in this workspace (see dockersecretbake) — the instruction set
// this tool needs to reason about (FROM stage boundaries, ARG/ENV
// assignments, RUN command text) does not require anything heavier.
func ParseFile(path string) ([]Instruction, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var instructions []Instruction
	stage := -1

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	lineNum := 0
	var pending strings.Builder
	pendingStartLine := 0

	flush := func() {
		if pending.Len() == 0 {
			return
		}
		line := strings.TrimSpace(pending.String())
		pending.Reset()
		ins := parseInstructionLine(line, path, pendingStartLine, stage)
		if ins != nil {
			if ins.Kind == "FROM" {
				stage++
				ins.Stage = stage
			}
			instructions = append(instructions, *ins)
		}
	}

	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()
		trimmed := strings.TrimRight(raw, " \t\r")

		if pending.Len() == 0 {
			trimmedLeading := strings.TrimSpace(trimmed)
			if trimmedLeading == "" || strings.HasPrefix(trimmedLeading, "#") {
				continue
			}
			pendingStartLine = lineNum
		}

		if strings.HasSuffix(trimmed, "\\") {
			pending.WriteString(strings.TrimSuffix(trimmed, "\\"))
			pending.WriteString(" ")
			continue
		}

		pending.WriteString(trimmed)
		flush()
	}
	flush()

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	return instructions, nil
}

var (
	fromPrefix = regexp.MustCompile(`(?i)^FROM\s+`)
	envPrefix  = regexp.MustCompile(`(?i)^ENV\s+`)
	argPrefix  = regexp.MustCompile(`(?i)^ARG\s+`)
	runPrefix  = regexp.MustCompile(`(?i)^RUN\s+`)
)

// parseInstructionLine turns one fully-assembled logical Dockerfile line
// into at most one Instruction (ARG/ENV lines with multiple assignments on
// one line are handled by expandAssignments downstream via Value holding
// the raw remainder — kept single-instruction-per-line here since RUN/FROM
// never have multiple assignments and ARG/ENV commonly only set one key per
// line in practice; multi-assignment ENV/ARG lines are still scanned
// correctly because ExtractKV below splits them).
func parseInstructionLine(line, file string, lineNum, stage int) *Instruction {
	switch {
	case fromPrefix.MatchString(line):
		return &Instruction{Kind: "FROM", Raw: strings.TrimSpace(fromPrefix.ReplaceAllString(line, "")), File: file, Line: lineNum}
	case envPrefix.MatchString(line):
		rest := strings.TrimSpace(envPrefix.ReplaceAllString(line, ""))
		return &Instruction{Kind: "ENV", Raw: rest, File: file, Line: lineNum, Stage: stage}
	case argPrefix.MatchString(line):
		rest := strings.TrimSpace(argPrefix.ReplaceAllString(line, ""))
		return &Instruction{Kind: "ARG", Raw: rest, File: file, Line: lineNum, Stage: stage}
	case runPrefix.MatchString(line):
		rest := strings.TrimSpace(runPrefix.ReplaceAllString(line, ""))
		return &Instruction{Kind: "RUN", Raw: rest, File: file, Line: lineNum, Stage: stage}
	default:
		return nil
	}
}

type kv struct{ key, value string }

// ExpandAssignments splits an ENV/ARG remainder into individual key/value
// pairs. Handles both:
//
//	key=value [key2=value2 ...]   (modern, one or more, possibly quoted)
//	key value                     (legacy ENV-only form, one assignment)
func ExpandAssignments(rest string) []kv {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return nil
	}

	if strings.Contains(rest, "=") {
		return splitAssignments(rest)
	}

	fields := strings.SplitN(rest, " ", 2)
	if len(fields) != 2 {
		return []kv{{key: strings.TrimSpace(fields[0]), value: ""}}
	}
	return []kv{{key: strings.TrimSpace(fields[0]), value: strings.TrimSpace(fields[1])}}
}

func splitAssignments(s string) []kv {
	var out []kv
	i := 0
	n := len(s)

	for i < n {
		for i < n && s[i] == ' ' {
			i++
		}
		if i >= n {
			break
		}

		eq := strings.IndexByte(s[i:], '=')
		if eq == -1 {
			break
		}
		key := s[i : i+eq]
		i += eq + 1

		var value strings.Builder
		if i < n && (s[i] == '"' || s[i] == '\'') {
			quote := s[i]
			i++
			for i < n && s[i] != quote {
				if s[i] == '\\' && i+1 < n {
					value.WriteByte(s[i+1])
					i += 2
					continue
				}
				value.WriteByte(s[i])
				i++
			}
			if i < n {
				i++
			}
		} else {
			for i < n && s[i] != ' ' {
				value.WriteByte(s[i])
				i++
			}
		}

		out = append(out, kv{key: strings.TrimSpace(key), value: value.String()})
	}

	return out
}

func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
