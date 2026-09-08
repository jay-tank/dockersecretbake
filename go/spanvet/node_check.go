package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// nodeRouteRe matches an Express/Fastify route registration:
// app.get(/post/put/delete/patch(, router.get(..., fastify.get(...
// The receiver name is deliberately unconstrained (app/router/fastify/api/...)
// since these are just local variable names.
var nodeRouteRe = regexp.MustCompile(`\b\w+\.(get|post|put|delete|patch)\s*\(`)

const (
	nodeSpanStart       = "startSpan("
	nodeSpanStartActive = "startActiveSpan("
)

// CheckNodeFile scans one JS/TS source file for Express/Fastify route
// handlers with no visible tracer.startSpan(...)/startActiveSpan(...) call
// anywhere in the handler function body.
//
// Detection is a brace-matched heuristic scan, not a real JS/TS parser: it
// finds a route-registration call, then locates the last function/arrow
// literal passed as an argument to it and extracts that literal's body by
// counting braces from its first "{" to the matching "}". See DETAILS.md
// for the named limitations of this approach.
func CheckNodeFile(path string, ignores IgnoreSet) ([]Finding, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	src := string(raw)
	lines := strings.Split(src, "\n")

	var findings []Finding

	for i, line := range lines {
		matches := nodeRouteRe.FindAllStringIndex(line, -1)
		for _, m := range matches {
			lineNo := i + 1

			// Find the opening "{" of the handler body: scan forward from
			// the match, across lines if the call is multi-line, for the
			// first "{" that belongs to a function/arrow literal.
			bodyStartLine, bodyStartCol, ok := findHandlerBraceStart(lines, i, m[1])
			if !ok {
				continue
			}

			bodyText, ok := extractBracedBody(lines, bodyStartLine, bodyStartCol)
			if !ok {
				continue
			}

			if HasInlineIgnore(line) || ignores.Ignored(path, lineNo) {
				continue
			}

			if !strings.Contains(bodyText, nodeSpanStart) && !strings.Contains(bodyText, nodeSpanStartActive) {
				findings = append(findings, Finding{
					Code:     "OS001",
					Severity: Blocker,
					File:     path,
					Line:     lineNo,
					Object:   "route handler",
					Message: "route handler registered here looks like an Express/Fastify entrypoint " +
						"but has no tracer.startSpan(...)/startActiveSpan(...) call anywhere in its body",
				})
			}
		}
	}

	sortFindings(findings)
	return findings, nil
}

// findHandlerBraceStart looks, starting at (line, col) just after a route
// registration call's opening paren region, for the first "{" that opens a
// function body — i.e. the first "{" encountered before the matching ")"
// that closes the outer route-registration call reaches depth 0, OR (more
// commonly, since the handler is usually the last argument) simply the
// first "{" found within a few lines. It returns false if none is found
// within a short lookahead window, treating the route call as not having
// an inline handler this tool can analyze (e.g. a named function reference
// passed by identifier — a named limitation, see DETAILS.md).
func findHandlerBraceStart(lines []string, startLine, startCol int) (int, int, bool) {
	const maxLookaheadLines = 5
	for li := startLine; li < len(lines) && li < startLine+maxLookaheadLines; li++ {
		line := lines[li]
		col := 0
		if li == startLine {
			col = startCol
		}
		idx := strings.IndexByte(line[col:], '{')
		if idx >= 0 {
			return li, col + idx, true
		}
	}
	return 0, 0, false
}

// extractBracedBody returns the text between the "{" at (line, col)
// (exclusive) and its matching "}" (exclusive), by counting brace depth
// across the file's lines starting from that position.
func extractBracedBody(lines []string, line, col int) (string, bool) {
	depth := 0
	var b strings.Builder
	started := false

	for li := line; li < len(lines); li++ {
		start := 0
		if li == line {
			start = col
		}
		for ci := start; ci < len(lines[li]); ci++ {
			ch := lines[li][ci]
			switch ch {
			case '{':
				depth++
				if depth == 1 && !started {
					started = true
					continue
				}
			case '}':
				depth--
				if depth == 0 {
					return b.String(), true
				}
			}
			b.WriteByte(ch)
		}
		b.WriteByte('\n')
	}
	return "", false
}
