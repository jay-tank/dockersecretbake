package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Severity levels for findings.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding describes one detected log-sampling gap.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Message  string   `json:"message"`
}

// --- Zap (Go) detection -----------------------------------------------

var (
	zapConfigRe      = regexp.MustCompile(`zap\.Config\s*\{`)
	zapSamplingRe    = regexp.MustCompile(`Sampling\s*:\s*&?\s*zap\.SamplingConfig\s*\{`)
	zapSamplerFuncRe = regexp.MustCompile(`zapcore\.NewSamplerWithOptions\s*\(`)

	// Exemption indicators: an explicit level-gate or a Tee'd unsampled
	// error-level core sitting alongside the sampled one.
	zapLevelGateRe = regexp.MustCompile(`(>=|==)\s*zapcore\.(ErrorLevel|FatalLevel|PanicLevel|CriticalLevel)`)
	zapTeeRe       = regexp.MustCompile(`zapcore\.NewTee\s*\(`)
)

// checkZap scans a single .go file for a Zap sampling configuration with no
// visible error-level exemption logic anywhere else in the same file.
func checkZap(f SourceFile) []Finding {
	if filepath.Ext(f.Path) != ".go" {
		return nil
	}
	if !strings.Contains(f.Content, "zap") {
		return nil
	}

	loc := findFirstMatchLine(f.Content, zapConfigRe, zapSamplingRe, zapSamplerFuncRe)
	if loc == 0 {
		return nil
	}

	// An explicit level-gate (e.g. `if lvl >= zapcore.ErrorLevel`) or a
	// Tee'd unsampled error core is treated as an exemption, regardless of
	// where in the file it appears - this is a file-scoped, textual check,
	// not a control-flow analysis.
	hasLevelGate := zapLevelGateRe.MatchString(f.Content)
	hasTee := zapTeeRe.MatchString(f.Content) && strings.Contains(f.Content, "ErrorLevel")

	if hasLevelGate || hasTee {
		return nil
	}

	return []Finding{{
		Rule:     "LS001",
		Severity: Blocker,
		File:     f.Path,
		Line:     loc,
		Message:  "Zap sampling configuration found with no detected error-level exemption (no level-gate or Tee'd unsampled error core in this file); a fraction of ERROR/FATAL logs will be silently dropped.",
	}}
}

// --- Python logging.Filter detection -----------------------------------

var (
	pyClassRe   = regexp.MustCompile(`(?m)^class\s+\w+\s*\([^)]*Filter[^)]*\)\s*:`)
	pyDefFilter = regexp.MustCompile(`(?m)^(\s*)def\s+filter\s*\(\s*self\s*,\s*record`)
	pyRandomRe  = regexp.MustCompile(`random\.(random|randint|uniform)\s*\(`)
	pyBypassRe  = regexp.MustCompile(`record\.levelno\s*(>=|==)\s*logging\.(ERROR|CRITICAL|FATAL)`)
)

// checkPythonFilter scans a .py file for a custom logging.Filter subclass
// whose filter() method probabilistically drops records with no early
// bypass for ERROR/CRITICAL level records before the random check.
func checkPythonFilter(f SourceFile) []Finding {
	if filepath.Ext(f.Path) != ".py" {
		return nil
	}
	if !pyClassRe.MatchString(f.Content) {
		return nil
	}

	defLoc := pyDefFilter.FindStringSubmatchIndex(f.Content)
	if defLoc == nil {
		return nil
	}
	indent := f.Content[defLoc[2]:defLoc[3]]
	body, bodyStart := functionBody(f.Content, defLoc[1], indent)
	if body == "" {
		return nil
	}

	randLoc := pyRandomRe.FindStringIndex(body)
	if randLoc == nil {
		return nil
	}

	before := body[:randLoc[0]]
	if pyBypassRe.MatchString(before) {
		return nil // bypass present before the probabilistic check: clean
	}

	line := lineNumber(f.Content, bodyStart+randLoc[0])
	return []Finding{{
		Rule:     "LS002",
		Severity: Warning,
		File:     f.Path,
		Line:     line,
		Message:  "Custom logging.Filter uses probabilistic sampling with no detected early bypass for record.levelno >= logging.ERROR before the random check; ERROR/CRITICAL records may be dropped.",
	}}
}

// functionBody returns the source text of a Python function body starting
// right after the `def ...:` line, up to (but not including) the next line
// at the same or lesser indentation than the def itself. bodyStart is the
// byte offset in the original content where the returned body begins.
func functionBody(content string, defEnd int, defIndent string) (string, int) {
	// advance to the start of the line after the def statement
	nl := strings.IndexByte(content[defEnd:], '\n')
	if nl == -1 {
		return "", 0
	}
	bodyStart := defEnd + nl + 1

	lines := strings.Split(content[bodyStart:], "\n")
	var out []string
	for _, l := range lines {
		trimmed := strings.TrimLeft(l, " \t")
		if trimmed == "" {
			out = append(out, l)
			continue
		}
		curIndent := l[:len(l)-len(trimmed)]
		if len(curIndent) <= len(defIndent) {
			break
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n"), bodyStart
}

// --- Generic OpenTelemetry-shaped sampling config detection ------------

var (
	otelSampleKeyRe = regexp.MustCompile(`(?i)(sampler|sampling_ratio|sample_rate)\s*[:=]\s*"?(\d*\.?\d+)"?`)
	otelOverrideRe  = regexp.MustCompile(`(?i)(error|critical|fatal)[a-z_]*(sampl|exempt|drop_rate)|(sampl|exempt)[a-z_]*(error|critical|fatal)`)
)

// checkOtelConfig scans .go/.py/.yaml/.yml files for a generic
// OpenTelemetry-shaped log processor/exporter sampling config set below
// 1.0 (100%) with no accompanying error-level override visible in the file.
func checkOtelConfig(f SourceFile) []Finding {
	ext := filepath.Ext(f.Path)
	if ext != ".go" && ext != ".py" && ext != ".yaml" && ext != ".yml" {
		return nil
	}

	matches := otelSampleKeyRe.FindAllStringSubmatchIndex(f.Content, -1)
	for _, m := range matches {
		valStr := f.Content[m[4]:m[5]]
		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}
		if val <= 0 || val >= 1.0 {
			continue // 0 disables sampling entirely; >=1.0 keeps everything
		}
		if otelOverrideRe.MatchString(f.Content) {
			continue
		}
		line := lineNumber(f.Content, m[0])
		return []Finding{{
			Rule:     "LS002",
			Severity: Warning,
			File:     f.Path,
			Line:     line,
			Message:  "OpenTelemetry-shaped log sampling config found (ratio below 1.0) with no detected error-level override in this file; ERROR/CRITICAL records may be sampled out.",
		}}
	}
	return nil
}

// --- shared helpers ------------------------------------------------------

func findFirstMatchLine(content string, res ...*regexp.Regexp) int {
	best := -1
	for _, re := range res {
		loc := re.FindStringIndex(content)
		if loc == nil {
			continue
		}
		if best == -1 || loc[0] < best {
			best = loc[0]
		}
	}
	if best == -1 {
		return 0
	}
	return lineNumber(content, best)
}

func lineNumber(content string, offset int) int {
	if offset > len(content) {
		offset = len(content)
	}
	return strings.Count(content[:offset], "\n") + 1
}

// CheckAll runs every rule against every scanned file and returns findings
// in file order.
func CheckAll(files []SourceFile) []Finding {
	var findings []Finding
	for _, f := range files {
		findings = append(findings, checkZap(f)...)
		findings = append(findings, checkPythonFilter(f)...)
		findings = append(findings, checkOtelConfig(f)...)
	}
	return findings
}
