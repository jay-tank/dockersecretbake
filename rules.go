package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one secret-shaped ENV/ARG instruction flagged in a Dockerfile.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Key      string   `json:"key"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
}

// secretKeyMarkers are case-insensitive substrings that make a key name
// "look secret-ish". This is deliberately a substring list, not an exact
// match list, so it also catches keys like DB_PASSWORD, STRIPE_SECRET_KEY,
// GITHUB_TOKEN, AWS_ACCESS_KEY_ID, X_API_KEY, and so on.
var secretKeyMarkers = []string{
	"PASSWORD",
	"SECRET",
	"TOKEN",
	"API_KEY",
	"APIKEY",
	"PRIVATE_KEY",
	"ACCESS_KEY",
	"AUTH",
	"CREDENTIAL",
}

// looksSecretKey reports whether key contains any of the secret-ish
// substrings above, case-insensitively.
func looksSecretKey(key string) bool {
	upper := strings.ToUpper(key)
	for _, marker := range secretKeyMarkers {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	return false
}

// placeholderValues are values that are clearly stand-ins, not real
// secrets. Matched case-insensitively against the whole (trimmed, unquoted)
// value.
var placeholderValues = map[string]bool{
	"xxx":              true,
	"xxxx":             true,
	"changeme":         true,
	"change_me":        true,
	"change-me":        true,
	"placeholder":      true,
	"todo":             true,
	"example":          true,
	"your_secret_here": true,
	"your-secret-here": true,
	"redacted":         true,
	"":                 true,
}

// buildTimeRefPattern matches a value that is entirely a reference to
// another build-time variable, e.g. `${OTHER_VAR}`, `$OTHER_VAR`, or
// `${OTHER_VAR:-default}`. Such values do not embed a literal secret in
// this line — whatever they resolve to is controlled elsewhere (usually via
// --build-arg), so they are excluded from findings here. A value that only
// *contains* a reference alongside literal text (e.g. `prefix-${VAR}`) is
// NOT treated as a pure reference, since the literal portion could still be
// a real value.
var buildTimeRefPattern = regexp.MustCompile(`^\$\{?[A-Za-z_][A-Za-z0-9_]*\}?$|^\$\{[A-Za-z_][A-Za-z0-9_]*(:-[^}]*)?\}$`)

// looksLikeRealValue reports whether value is non-trivial: not empty, not a
// known placeholder, and not purely a reference to another build-time
// variable.
func looksLikeRealValue(value string) bool {
	trimmed := strings.TrimSpace(unquote(value))
	if trimmed == "" {
		return false
	}
	if placeholderValues[strings.ToLower(trimmed)] {
		return false
	}
	if buildTimeRefPattern.MatchString(trimmed) {
		return false
	}
	return true
}

// unquote strips a single layer of matching surrounding quotes, if present.
func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// Evaluate turns parsed Instructions into Findings for every ENV/ARG whose
// key looks secret-ish and whose value looks like a real, non-placeholder,
// non-reference value.
//
// ENV always bakes its value into every layer from that instruction
// onward, and into `docker history --no-trunc` output, permanently and
// unconditionally — hence DB001, a blocker. ARG only bakes its DEFAULT
// value in if the build doesn't override it via --build-arg, and even then
// only into the build history / intermediate layer for that ARG's stage —
// a real, but lower-confidence and lower-severity, risk — hence DB002, a
// warning. An ARG with no default at all (`ARG KEY`, no `=`) is the safe,
// intended way to receive a secret at build time and is never flagged.
func Evaluate(instructions []Instruction) []Finding {
	var findings []Finding

	for _, ins := range instructions {
		if !ins.HasValue {
			continue // bare ARG with no default: safe, not flagged
		}
		if !looksSecretKey(ins.Key) {
			continue
		}
		if !looksLikeRealValue(ins.Value) {
			continue
		}

		switch ins.Kind {
		case "ENV":
			findings = append(findings, Finding{
				Code:     "DB001",
				Severity: Blocker,
				Key:      ins.Key,
				File:     ins.File,
				Line:     ins.Line,
				Message: fmt.Sprintf(
					"ENV %s bakes a secret-shaped value directly into the image's layer history — "+
						"it WILL be recoverable via `docker history --no-trunc <image>` (and from any "+
						"intermediate layer via `docker save`/`docker export`) forever, even if a later "+
						"instruction unsets it, removes a file that held it, or a later multi-stage FROM "+
						"never copies it forward. Use a build secret (`RUN --mount=type=secret`) or an "+
						"orchestrator-level secret instead.",
					ins.Key,
				),
			})
		case "ARG":
			findings = append(findings, Finding{
				Code:     "DB002",
				Severity: Warning,
				Key:      ins.Key,
				File:     ins.File,
				Line:     ins.Line,
				Message: fmt.Sprintf(
					"ARG %s has a secret-shaped default value in the Dockerfile source. This default "+
						"is visible in plain text wherever the Dockerfile is visible (e.g. a public GitHub "+
						"repo), even before any image is built, and if a build does not override it via "+
						"`--build-arg`, the default gets baked into that build stage's layer history the "+
						"same way ENV does. Prefer no default (`ARG %s` alone) and always pass the real "+
						"value with `--build-arg` at build time.",
					ins.Key, ins.Key,
				),
			})
		}
	}

	return findings
}
