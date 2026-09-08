package main

import (
	"bufio"
	"bytes"
	"strings"
)

// dockerfileHasUserInstruction does a line-oriented scan for a Dockerfile
// USER instruction (case-insensitive per the Dockerfile spec, and tolerant
// of a trailing backslash line-continuation on the preceding line, which is
// the only continuation shape that could plausibly precede an instruction
// keyword). It does not evaluate build stages or ARG/ENV-based conditionals
// — see DETAILS.md for the honest scope of this heuristic.
func dockerfileHasUserInstruction(data []byte) bool {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if strings.EqualFold(fields[0], "USER") {
			return true
		}
	}
	return false
}
