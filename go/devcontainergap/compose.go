package main

import (
	"bufio"
	"bytes"
	"regexp"
	"strings"
)

// composePrivilegedPattern matches a Compose service's "privileged: true"
// line. This is a deliberately lightweight line-oriented regex scan, not a
// full YAML parse with service-boundary awareness — see DETAILS.md for the
// documented scope limit (v0.1 does not resolve *which* service a match
// belongs to, only that the compose file referenced by dockerComposeFile
// contains a privileged: true somewhere in it).
var composePrivilegedPattern = regexp.MustCompile(`(?i)^\s*privileged\s*:\s*true\s*(#.*)?$`)

// composeHasPrivileged does a best-effort line scan of a docker-compose
// file's raw bytes for "privileged: true". It returns the 1-based line
// number of the first match, or 0 if none is found.
func composeHasPrivileged(data []byte) int {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimRight(line, " \t\r")
		if composePrivilegedPattern.MatchString(trimmed) {
			return lineNum
		}
	}
	return 0
}
