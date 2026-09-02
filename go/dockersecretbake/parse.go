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

// Instruction is one ENV or ARG instruction found in a Dockerfile, already
// split into individual key/value assignments (a single line like
// `ENV FOO=1 BAR=2` yields two Instructions with the same line number).
type Instruction struct {
	Kind     string // "ENV" or "ARG"
	Key      string
	Value    string
	HasValue bool // for ARG: whether a default value was present at all
	File     string
	Line     int
}

// dockerfileNamePattern matches typical Dockerfile filenames: "Dockerfile",
// "Dockerfile.prod", "Dockerfile-dev", "app.dockerfile", etc. Deliberately
// permissive since there is no single naming convention in the wild.
var dockerfileNamePattern = regexp.MustCompile(`(?i)^dockerfile([._-].+)?$|^.+\.dockerfile$`)

// FindDockerfiles resolves a path to a sorted list of Dockerfile paths. If
// path is a file it is returned as-is (regardless of name — an explicit
// path is trusted). If path is a directory, it is walked non-recursively
// for files that look like Dockerfiles by name.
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

// ParseFile reads a Dockerfile and returns every ENV/ARG instruction in it.
// Parsing is a straightforward line-based scan: Dockerfile syntax is simple
// enough (one instruction keyword per logical line, backslash for
// continuation) that pulling in a full Dockerfile AST/parser library would
// be overkill for what this tool needs — it only ever looks at ENV and ARG
// instructions and does not need to understand build stages, COPY, RUN
// shell syntax, or anything else. This is a deliberate, pragmatic choice
// consistent with the other static-parsing packages in this workspace.
func ParseFile(path string) ([]Instruction, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var instructions []Instruction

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
		instructions = append(instructions, parseInstructionLine(line, path, pendingStartLine)...)
	}

	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()
		trimmed := strings.TrimRight(raw, " \t\r")

		// Skip blank lines and comments only when not in the middle of a
		// continuation (a continued line's trailing comment-looking text is
		// still part of the value, but that's rare enough in practice for
		// ENV/ARG that we don't special-case it further here).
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
	envPrefix = regexp.MustCompile(`(?i)^ENV\s+`)
	argPrefix = regexp.MustCompile(`(?i)^ARG\s+`)
)

// parseInstructionLine turns one fully-assembled logical Dockerfile line
// into zero or more Instructions. Only ENV and ARG are handled; every other
// instruction is ignored.
func parseInstructionLine(line, file string, lineNum int) []Instruction {
	switch {
	case envPrefix.MatchString(line):
		rest := envPrefix.ReplaceAllString(line, "")
		return parseEnv(rest, file, lineNum)
	case argPrefix.MatchString(line):
		rest := argPrefix.ReplaceAllString(line, "")
		return parseArg(rest, file, lineNum)
	default:
		return nil
	}
}

// parseEnv handles both ENV forms:
//
//	ENV key=value [key2=value2 ...]   (modern, one or more assignments)
//	ENV key value                     (legacy, exactly one assignment, no '=')
func parseEnv(rest, file string, lineNum int) []Instruction {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return nil
	}

	if strings.Contains(rest, "=") {
		pairs := splitAssignments(rest)
		var out []Instruction
		for _, p := range pairs {
			out = append(out, Instruction{
				Kind: "ENV", Key: p.key, Value: p.value, HasValue: true,
				File: file, Line: lineNum,
			})
		}
		return out
	}

	// Legacy form: ENV key value  (value is everything after the first
	// whitespace run, may itself contain spaces).
	fields := strings.SplitN(rest, " ", 2)
	if len(fields) != 2 {
		return nil
	}
	key := strings.TrimSpace(fields[0])
	value := strings.TrimSpace(fields[1])
	if key == "" {
		return nil
	}
	return []Instruction{{
		Kind: "ENV", Key: key, Value: value, HasValue: true,
		File: file, Line: lineNum,
	}}
}

// parseArg handles:
//
//	ARG key=default   (default value present — the case we care about)
//	ARG key           (no default — supplied via --build-arg, never baked
//	                    into the Dockerfile source; explicitly NOT flagged)
func parseArg(rest, file string, lineNum int) []Instruction {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return nil
	}

	if !strings.Contains(rest, "=") {
		return []Instruction{{
			Kind: "ARG", Key: rest, HasValue: false,
			File: file, Line: lineNum,
		}}
	}

	pairs := splitAssignments(rest)
	var out []Instruction
	for _, p := range pairs {
		out = append(out, Instruction{
			Kind: "ARG", Key: p.key, Value: p.value, HasValue: true,
			File: file, Line: lineNum,
		})
	}
	return out
}

type kv struct{ key, value string }

// splitAssignments splits a `key1=val1 key2="val 2" key3=val3` style
// sequence into individual key/value pairs, respecting single and double
// quoted values that may themselves contain spaces.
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
			// Trailing bare token with no '=' — not a valid assignment,
			// ignore the remainder.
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
				i++ // closing quote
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
