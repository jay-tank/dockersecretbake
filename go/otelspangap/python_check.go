package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// pyDecoratorRe matches a Flask/FastAPI route decorator:
// @app.route(...), @app.get(...)/post/put/delete/patch, @router.get(...)/... .
var pyDecoratorRe = regexp.MustCompile(`^\s*@\w+\.(route|get|post|put|delete|patch)\s*\(`)

// pyDefRe captures a "def name(...):" line and its leading indentation.
var pyDefRe = regexp.MustCompile(`^(\s*)def\s+(\w+)\s*\(`)

// pyDjangoViewMethodRe matches a Django class-based view HTTP method:
// def get(self, request, ...): / post / put / delete / patch / head.
var pyDjangoViewMethodRe = regexp.MustCompile(`^(\s*)def\s+(get|post|put|delete|patch|head)\s*\(\s*self\s*,\s*request\b`)

const (
	pySpanStartAsCurrent = "start_as_current_span("
	pySpanStart          = "start_span("
)

// CheckPythonFile scans one Python source file for Flask/FastAPI view
// functions and Django class-based view HTTP methods with no visible
// tracer.start_as_current_span(...) / tracer.start_span(...) call anywhere
// in their body.
func CheckPythonFile(path string, ignores IgnoreSet) ([]Finding, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	lines := strings.Split(string(raw), "\n")

	var findings []Finding
	decoratedPending := false

	for i := 0; i < len(lines); i++ {
		line := lines[i]

		if pyDecoratorRe.MatchString(line) {
			decoratedPending = true
			continue
		}

		var name, indent string
		isEntrypoint := false

		if m := pyDefRe.FindStringSubmatch(line); m != nil && decoratedPending {
			indent, name = m[1], m[2]
			isEntrypoint = true
		} else if m := pyDjangoViewMethodRe.FindStringSubmatch(line); m != nil {
			indent, name = m[1], m[2]
			isEntrypoint = true
		}

		if !isEntrypoint {
			// A non-decorator, non-def line clears a pending decorator only
			// if it isn't another stacked decorator or a blank line.
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && !strings.HasPrefix(trimmed, "@") {
				decoratedPending = false
			}
			continue
		}
		decoratedPending = false

		defLineNo := i + 1
		bodyStart := i + 1
		bodyEnd := len(lines)
		for j := bodyStart; j < len(lines); j++ {
			trimmed := strings.TrimSpace(lines[j])
			if trimmed == "" {
				continue
			}
			curIndent := lines[j][:len(lines[j])-len(strings.TrimLeft(lines[j], " \t"))]
			if len(curIndent) <= len(indent) {
				bodyEnd = j
				break
			}
		}
		body := strings.Join(lines[bodyStart:bodyEnd], "\n")

		if HasInlineIgnore(line) || ignores.Ignored(path, defLineNo) {
			i = bodyEnd - 1
			continue
		}

		if !strings.Contains(body, pySpanStartAsCurrent) && !strings.Contains(body, pySpanStart) {
			findings = append(findings, Finding{
				Code:     "OS001",
				Severity: Blocker,
				File:     path,
				Line:     defLineNo,
				Object:   fmt.Sprintf("def %s", name),
				Message: fmt.Sprintf(
					"function %q looks like a Flask/FastAPI/Django view handler but has no "+
						"tracer.start_as_current_span(...)/tracer.start_span(...) call anywhere in its body",
					name,
				),
			})
		}

		i = bodyEnd - 1
	}

	sortFindings(findings)
	return findings, nil
}
