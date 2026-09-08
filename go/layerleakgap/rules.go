package main

import (
	"fmt"
	"regexp"
	"strings"
)

type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one layer-leak candidate.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Key      string   `json:"key"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
}

// secretKeyMarkers are case-insensitive substrings that make a name "look
// secret-ish". Substring match (not exact), so it also catches
// DB_PASSWORD, STRIPE_SECRET_KEY, GITHUB_TOKEN, AWS_ACCESS_KEY_ID, etc.
var secretKeyMarkers = []string{
	"PASSWORD",
	"PASSWD",
	"SECRET",
	"TOKEN",
	"API_KEY",
	"APIKEY",
	"PRIVATE_KEY",
	"ACCESS_KEY",
	"AUTH",
	"CREDENTIAL",
	"PASSPHRASE",
}

func looksSecretKey(key string) bool {
	upper := strings.ToUpper(key)
	for _, marker := range secretKeyMarkers {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	return false
}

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
// another variable, e.g. `${OTHER_VAR}`, `$OTHER_VAR`, or
// `${OTHER_VAR:-default}` — resolved elsewhere, not a literal here.
var buildTimeRefPattern = regexp.MustCompile(`^\$\{?[A-Za-z_][A-Za-z0-9_]*\}?$|^\$\{[A-Za-z_][A-Za-z0-9_]*(:-[^}]*)?\}$`)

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

// secretShapedLiteral matches a value that "looks like" a raw secret by
// shape alone, independent of the key name: a long hex string, a long
// base64-ish string, or a typical token prefix (gh_, sk_, AKIA...).
var secretShapedLiteral = regexp.MustCompile(`^[A-Za-z0-9_\-]{20,}$`)
var knownTokenPrefix = regexp.MustCompile(`^(ghp_|gho_|ghu_|ghs_|ghr_|sk_live_|sk_test_|AKIA|ASIA|xox[baprs]-)`)

func looksSecretShaped(value string) bool {
	trimmed := strings.TrimSpace(unquote(value))
	if knownTokenPrefix.MatchString(trimmed) {
		return true
	}
	if len(trimmed) >= 20 && secretShapedLiteral.MatchString(trimmed) {
		// Require some digit/mixed-case variety so plain long words like
		// "this-is-a-long-placeholder-value" don't false-positive as often;
		// still a heuristic, documented in DETAILS.md as such.
		hasDigit := strings.ContainsAny(trimmed, "0123456789")
		hasUpper := strings.ContainsAny(trimmed, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
		hasLower := strings.ContainsAny(trimmed, "abcdefghijklmnopqrstuvwxyz")
		variety := 0
		for _, ok := range []bool{hasDigit, hasUpper, hasLower} {
			if ok {
				variety++
			}
		}
		return variety >= 2
	}
	return false
}

// hasSecretMount reports whether a RUN command's raw text uses Docker
// BuildKit's real secret-mount feature (`--mount=type=secret,...`), which
// does NOT persist the secret into the built layer — the correct, safe
// pattern that must never be flagged.
var secretMountPattern = regexp.MustCompile(`--mount=type=secret`)

func hasSecretMount(raw string) bool {
	return secretMountPattern.MatchString(raw)
}

// varRefPattern finds every `$NAME` / `${NAME}` reference in a shell
// command string.
var varRefPattern = regexp.MustCompile(`\$\{?([A-Za-z_][A-Za-z0-9_]*)\}?`)

func referencedVars(raw string) []string {
	matches := varRefPattern.FindAllStringSubmatch(raw, -1)
	var out []string
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// writeSinkPattern matches a RUN command that writes/sends its value
// somewhere durable or over the network: redirection to a file, or a
// curl/wget invocation with the value inline on the command line.
var writeSinkPattern = regexp.MustCompile(`>\s*\S+|curl\s|wget\s`)

// Evaluate turns parsed Instructions (already grouped by ParseFile, in
// source order) into Findings.
func Evaluate(instructions []Instruction) []Finding {
	var findings []Finding

	// Collect ARG keys (secret-shaped only) per stage, keyed by stage index.
	type argInfo struct {
		key  string
		line int
		file string
	}
	argsByStage := map[int][]argInfo{}

	for _, ins := range instructions {
		if ins.Kind != "ARG" {
			continue
		}
		for _, p := range ExpandAssignments(ins.Raw) {
			if looksSecretKey(p.key) {
				argsByStage[ins.Stage] = append(argsByStage[ins.Stage], argInfo{key: p.key, line: ins.Line, file: ins.File})
			}
		}
	}

	for _, ins := range instructions {
		switch ins.Kind {
		case "ENV":
			for _, p := range ExpandAssignments(ins.Raw) {
				secretName := looksSecretKey(p.key)
				if !looksLikeRealValue(p.value) {
					continue
				}
				if secretName || looksSecretShaped(p.value) {
					findings = append(findings, Finding{
						Code:     "LL002",
						Severity: Blocker,
						Key:      p.key,
						File:     ins.File,
						Line:     ins.Line,
						Message: fmt.Sprintf(
							"ENV %s bakes a literal secret-looking value directly into the image's layer "+
								"history — recoverable forever via `docker history --no-trunc <image>`, "+
								"regardless of any later instruction. Use a build secret "+
								"(`RUN --mount=type=secret`) or an orchestrator-level secret instead.",
							p.key,
						),
					})
				}
			}

		case "RUN":
			if hasSecretMount(ins.Raw) {
				continue // safe pattern: secret does not persist into the layer
			}

			refs := referencedVars(ins.Raw)
			refSet := map[string]bool{}
			for _, r := range refs {
				refSet[r] = true
			}

			for _, arg := range argsByStage[ins.Stage] {
				if !refSet[arg.key] {
					continue
				}
				findings = append(findings, Finding{
					Code:     "LL001",
					Severity: Blocker,
					Key:      arg.key,
					File:     ins.File,
					Line:     ins.Line,
					Message: fmt.Sprintf(
						"ARG %s (declared at line %d) is referenced inside this RUN instruction, which "+
							"bakes its resolved value into this layer's history permanently — recoverable "+
							"via `docker history --no-trunc <image>` or by extracting this layer, even if a "+
							"later instruction deletes the file it was written to or a later stage never "+
							"copies from this one. Use `RUN --mount=type=secret,id=%s` to consume it without "+
							"persisting it into the layer.",
						arg.key, arg.line, strings.ToLower(arg.key),
					),
				})
			}

			// LL003: lower-confidence — echoing/writing any secret-shaped
			// variable name to a file or a curl/wget command line, even
			// when the variable isn't a same-stage ARG we already tracked
			// (e.g. an ENV var, or a shell-local var from an earlier RUN).
			if writeSinkPattern.MatchString(ins.Raw) {
				for _, name := range refs {
					if !looksSecretKey(name) {
						continue
					}
					// Skip names already reported as LL001 for this exact
					// line to avoid double-reporting the same instruction.
					alreadyReported := false
					for _, arg := range argsByStage[ins.Stage] {
						if arg.key == name && refSet[name] {
							alreadyReported = true
							break
						}
					}
					if alreadyReported {
						continue
					}
					findings = append(findings, Finding{
						Code:     "LL003",
						Severity: Warning,
						Key:      name,
						File:     ins.File,
						Line:     ins.Line,
						Message: fmt.Sprintf(
							"RUN references $%s and appears to write it to a file or pass it to curl/wget — "+
								"double-check this value isn't a secret being written into the layer's "+
								"filesystem diff, which persists even if a later instruction deletes the "+
								"file.",
							name,
						),
					})
				}
			}
		}
	}

	return findings
}
