package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// FileCoverage holds aggregated statement-coverage counts for a single
// source file, derived from a Go coverage profile.
type FileCoverage struct {
	Statements        int
	CoveredStatements int
}

// Percent returns the statement-coverage percentage for the file, in the
// range [0, 100]. A file with zero statements reports 0.
func (f FileCoverage) Percent() float64 {
	if f.Statements == 0 {
		return 0
	}
	return 100 * float64(f.CoveredStatements) / float64(f.Statements)
}

// ParseProfile parses the Go coverage profile text format produced by
// `go test -coverprofile=coverage.out`:
//
//	mode: set
//	<file>:<startLine>.<startCol>,<endLine>.<endCol> <numStmt> <count>
//
// It aggregates statement counts per file. A block's statements count as
// covered if its count is greater than zero.
func ParseProfile(r io.Reader) (map[string]FileCoverage, error) {
	result := make(map[string]FileCoverage)
	scanner := bufio.NewScanner(r)

	first := true
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if first {
			first = false
			if strings.HasPrefix(line, "mode:") {
				continue
			}
			// No mode header; fall through and try to parse this line as data.
		}

		file, numStmt, count, err := parseProfileLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}

		fc := result[file]
		fc.Statements += numStmt
		if count > 0 {
			fc.CoveredStatements += numStmt
		}
		result[file] = fc
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// parseProfileLine parses one data line of a coverage profile, e.g.:
//
//	github.com/example/pkg/file.go:10.2,12.16 2 1
//
// returning the file path, statement count, and hit count.
func parseProfileLine(line string) (file string, numStmt, count int, err error) {
	// Split off the block spec, which starts at the last ':' before the
	// first ',' followed by digits/dots. File paths may themselves contain
	// ':' on some platforms, so we split from the right using the known
	// trailing structure: "<file>:<blockspec> <numStmt> <count>".
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return "", 0, 0, fmt.Errorf("malformed profile line %q", line)
	}

	fileAndBlock := fields[0]
	idx := strings.LastIndex(fileAndBlock, ":")
	if idx < 0 {
		return "", 0, 0, fmt.Errorf("malformed profile line %q: missing ':'", line)
	}
	file = fileAndBlock[:idx]

	numStmt, err = strconv.Atoi(fields[1])
	if err != nil {
		return "", 0, 0, fmt.Errorf("malformed profile line %q: bad numStmt: %w", line, err)
	}
	count, err = strconv.Atoi(fields[2])
	if err != nil {
		return "", 0, 0, fmt.Errorf("malformed profile line %q: bad count: %w", line, err)
	}
	return file, numStmt, count, nil
}
