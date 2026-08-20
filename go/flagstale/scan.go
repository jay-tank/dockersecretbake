package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Language identifies which family of syntax rules (brace-delimited vs.
// indentation-delimited) governs a matched file, which controls how
// flagstale looks for a paired else-branch.
type Language string

const (
	LangGo         Language = "go"
	LangJavaScript Language = "javascript"
	LangPython     Language = "python"
)

// FlagCheck is one flag-check call site found by the text scanner.
type FlagCheck struct {
	File      string   `json:"file"`
	Line      int      `json:"line"`
	FlagKey   string   `json:"flag_key"`
	Language  Language `json:"language"`
	IsIfCond  bool     `json:"is_if_condition"`
	HasElse   bool     `json:"has_else"`
	SourceRaw string   `json:"source_line"`
}

// flagCallPattern is one documented SDK call shape flagstale recognizes.
// Group 1 must capture the literal flag key. See README.md / DETAILS.md for
// the full documented list and its known gaps (e.g. keys built via string
// concatenation or variables are never matched — this is a deliberate,
// honest limitation of text-pattern matching, not a bug).
type flagCallPattern struct {
	lang Language
	re   *regexp.Regexp
}

var flagCallPatterns = []flagCallPattern{
	// Go: flags.IsEnabled("key"), featureflags.IsEnabled("key")
	{LangGo, regexp.MustCompile(`\b\w+\.IsEnabled\(\s*"([^"]+)"\s*\)`)},

	// JavaScript/TypeScript: featureFlag('key'), flags.isEnabled('key'),
	// ldClient.variation('key', ...)
	{LangJavaScript, regexp.MustCompile(`\bfeatureFlag\(\s*['"]([^'"]+)['"]\s*\)`)},
	{LangJavaScript, regexp.MustCompile(`\b\w+\.isEnabled\(\s*['"]([^'"]+)['"]\s*\)`)},
	{LangJavaScript, regexp.MustCompile(`\b\w+\.variation\(\s*['"]([^'"]+)['"]\s*,`)},

	// Python: is_enabled("key"), ld_client.variation("key", ...)
	{LangPython, regexp.MustCompile(`\bis_enabled\(\s*['"]([^'"]+)['"]\s*\)`)},
	{LangPython, regexp.MustCompile(`\b\w+\.variation\(\s*['"]([^'"]+)['"]\s*,`)},
}

var extLanguage = map[string]Language{
	".go":  LangGo,
	".js":  LangJavaScript,
	".jsx": LangJavaScript,
	".ts":  LangJavaScript,
	".tsx": LangJavaScript,
	".py":  LangPython,
}

// ScanDir walks root and returns every flag-check call site found in files
// whose extension flagstale recognizes. Results are sorted by file then
// line for deterministic output.
func ScanDir(root string) ([]FlagCheck, error) {
	var checks []FlagCheck

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name != "." && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if name == "node_modules" || name == "vendor" || name == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}

		lang, ok := extLanguage[filepath.Ext(path)]
		if !ok {
			return nil
		}

		fileChecks, err := scanFile(path, lang)
		if err != nil {
			return err
		}
		checks = append(checks, fileChecks...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(checks, func(i, j int) bool {
		if checks[i].File != checks[j].File {
			return checks[i].File < checks[j].File
		}
		return checks[i].Line < checks[j].Line
	})

	return checks, nil
}

func scanFile(path string, lang Language) ([]FlagCheck, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	var checks []FlagCheck
	for i, line := range lines {
		for _, p := range flagCallPatterns {
			if p.lang != lang {
				continue
			}
			m := p.re.FindStringSubmatch(line)
			if m == nil {
				continue
			}

			isIf := isIfConditionLine(line, lang)
			hasElse := false
			if isIf {
				switch lang {
				case LangPython:
					hasElse = hasElsePython(lines, i)
				default:
					hasElse = hasElseBrace(lines, i)
				}
			}

			checks = append(checks, FlagCheck{
				File:      path,
				Line:      i + 1,
				FlagKey:   m[1],
				Language:  lang,
				IsIfCond:  isIf,
				HasElse:   hasElse,
				SourceRaw: strings.TrimSpace(line),
			})
		}
	}
	return checks, nil
}

var (
	// goIfRe matches Go's unparenthesized if-condition syntax: `if <expr> {`.
	goIfRe = regexp.MustCompile(`^\s*(?:\}\s*)?else\s+if\s|^\s*if\s`)
	// cLikeIfRe matches JS/TS's parenthesized if-condition syntax: `if (<expr>) {`.
	cLikeIfRe  = regexp.MustCompile(`^\s*(?:\}\s*)?else\s+if\s*\(|^\s*if\s*\(`)
	pythonIfRe = regexp.MustCompile(`^\s*(?:el)?if\b.*:\s*(#.*)?$`)
)

// isIfConditionLine reports whether line itself is the `if`/`elif` statement
// that the flag call is the (sole or partial) condition of. This is a
// line-local heuristic: a flag call used as one term of a boolean expression
// spanning multiple lines, or wrapped in a helper function before the `if`,
// will not be recognized as an if-condition — see DETAILS.md.
func isIfConditionLine(line string, lang Language) bool {
	switch lang {
	case LangPython:
		return pythonIfRe.MatchString(line)
	case LangGo:
		return goIfRe.MatchString(line)
	default:
		return cLikeIfRe.MatchString(line)
	}
}

// hasElseBrace looks for a matching `else` after the `if` block opened on
// lines[startIdx], for brace-delimited languages (Go, JS/TS). It tracks
// brace depth line-by-line starting at the `if` line and, once depth returns
// to zero, checks whether the closing line (or the next non-blank line)
// begins an else clause.
func hasElseBrace(lines []string, startIdx int) bool {
	depth := 0
	opened := false
	for i := startIdx; i < len(lines); i++ {
		line := lines[i]
		for pos, c := range line {
			switch c {
			case '{':
				depth++
				opened = true
			case '}':
				depth--
				if opened && depth == 0 {
					// The if-block just closed at this character. An else
					// can appear immediately after on the same line
					// ("} else {") or start the next non-blank line.
					rest := strings.TrimSpace(line[pos+1:])
					if rest == "" {
						for j := i + 1; j < len(lines); j++ {
							trimmed := strings.TrimSpace(lines[j])
							if trimmed == "" {
								continue
							}
							return strings.HasPrefix(trimmed, "else")
						}
						return false
					}
					return strings.HasPrefix(rest, "else")
				}
			}
		}
	}
	return false
}

// hasElsePython looks for a matching `elif`/`else:` after the `if` block
// starting at lines[startIdx], for indentation-delimited Python. It finds
// the if-line's indentation and scans forward past the (more-indented)
// block body to the next line at the same indentation.
func hasElsePython(lines []string, startIdx int) bool {
	indent := leadingWhitespace(lines[startIdx])
	for i := startIdx + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		lineIndent := leadingWhitespace(lines[i])
		if len(lineIndent) > len(indent) {
			continue // still inside the if-block body
		}
		if len(lineIndent) < len(indent) {
			return false // dedented past the if-statement's own scope
		}
		return strings.HasPrefix(trimmed, "elif") || strings.HasPrefix(trimmed, "else:") || trimmed == "else"
	}
	return false
}

func leadingWhitespace(s string) string {
	return s[:len(s)-len(strings.TrimLeft(s, " \t"))]
}
