package main

import (
	"bufio"
	"regexp"
	"strings"
)

// HistoryFormat identifies which shell history file format a source was
// parsed as.
type HistoryFormat string

const (
	FormatBash    HistoryFormat = "bash"
	FormatZsh     HistoryFormat = "zsh"
	FormatFish    HistoryFormat = "fish"
	FormatUnknown HistoryFormat = "unknown"
)

// HistoryLine is one parsed command from a shell history file, with its
// 1-based line number in the source file it came from.
type HistoryLine struct {
	Command string
	Line    int
}

// zshExtendedPrefix matches zsh's "extended history" metadata block that
// prefixes each real command when `setopt EXTENDED_HISTORY` is enabled:
// ": <epoch>:<duration>;<command>". Plain zsh history (the default) has no
// such prefix and is just one command per line, identical to bash.
var zshExtendedPrefix = regexp.MustCompile(`^: *\d+:\d+;`)

// DetectFormat guesses a history file's format from its filename and, for
// ambiguous names, a peek at its content. This is a best-effort heuristic:
// callers may always override it explicitly (see main.go's --format flag).
func DetectFormat(filename, content string) HistoryFormat {
	lower := strings.ToLower(filename)
	switch {
	case strings.Contains(lower, "fish_history"):
		return FormatFish
	case strings.Contains(lower, "zsh_history"):
		return FormatZsh
	case strings.Contains(lower, "bash_history"):
		return FormatBash
	}
	// Fall back to sniffing content shape.
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "- cmd:") {
		return FormatFish
	}
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if zshExtendedPrefix.MatchString(line) {
			return FormatZsh
		}
		break
	}
	return FormatBash
}

// ParseBashOrZsh parses plain bash history and both plain and extended zsh
// history formats: one command per line, with zsh's extended format
// optionally prefixing each line with ": <epoch>:<duration>;" metadata that
// is stripped before the command text is returned. Blank lines are skipped;
// line numbers reflect the 1-based position in the raw source file (not the
// count of non-blank commands), so findings point at the exact source line.
func ParseBashOrZsh(content string) []HistoryLine {
	var out []HistoryLine
	scanner := bufio.NewScanner(strings.NewReader(content))
	// Command lines can be long (long curl commands, base64 blobs); raise
	// the scanner's max token size well above the 64KB default.
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 4*1024*1024)

	lineNo := 0
	for scanner.Scan() {
		lineNo++
		raw := scanner.Text()
		if strings.TrimSpace(raw) == "" {
			continue
		}
		cmd := zshExtendedPrefix.ReplaceAllString(raw, "")
		out = append(out, HistoryLine{Command: cmd, Line: lineNo})
	}
	return out
}

// fishCmdPrefix matches a fish_history entry's command line: "- cmd: <cmd>".
// Indentation is not fixed by the format spec across fish versions, so this
// matches leading whitespace loosely rather than anchoring to column 0.
var fishCmdPrefix = regexp.MustCompile(`^\s*-\s+cmd:\s?(.*)$`)

// ParseFish parses fish's fish_history format, which is YAML-like (but not
// strictly valid YAML in all fish versions) with one entry per command:
//
//   - cmd: echo hello
//     when: 1700000000
//
// Only the "- cmd:" line is meaningful for secret detection; "when:"/other
// metadata lines are ignored. This is a targeted line-oriented parser for
// this one specific, well-known field shape, not a general YAML parser.
func ParseFish(content string) []HistoryLine {
	var out []HistoryLine
	scanner := bufio.NewScanner(strings.NewReader(content))
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 4*1024*1024)

	lineNo := 0
	for scanner.Scan() {
		lineNo++
		raw := scanner.Text()
		m := fishCmdPrefix.FindStringSubmatch(raw)
		if m == nil {
			continue
		}
		cmd := fishUnescape(m[1])
		if strings.TrimSpace(cmd) == "" {
			continue
		}
		out = append(out, HistoryLine{Command: cmd, Line: lineNo})
	}
	return out
}

// fishUnescape undoes fish_history's escaping of literal backslash-n
// sequences fish writes for embedded newlines within a single logical
// command entry ("\\n" in the file representing a newline the user typed).
// It intentionally does not attempt full YAML unescaping beyond this one
// well-documented fish-specific case.
func fishUnescape(s string) string {
	return strings.ReplaceAll(s, `\n`, "\n")
}

// ParseHistory dispatches to the correct parser for format.
func ParseHistory(format HistoryFormat, content string) []HistoryLine {
	switch format {
	case FormatFish:
		return ParseFish(content)
	default:
		// Bash and (plain or extended) zsh share the same one-command-
		// per-line shape once the optional zsh metadata prefix is
		// stripped.
		return ParseBashOrZsh(content)
	}
}
