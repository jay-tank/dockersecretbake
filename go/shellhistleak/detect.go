package main

import (
	"regexp"
	"strings"
)

// DetectorID names which pattern matched a command line.
type DetectorID string

const (
	DetAuthHeader   DetectorID = "auth-header"   // -H/--header Authorization/X-Api-Key
	DetConnString   DetectorID = "conn-string"   // scheme://user:pass@host
	DetGitCredURL   DetectorID = "git-cred-url"  // git clone/remote add with embedded creds
	DetSecretExport DetectorID = "secret-export" // export VAR=value / VAR=value, secret-ish name
	DetPasswordFlag DetectorID = "password-flag" // -p/--password <literal>
)

// Detection is one secret-shaped match found within a single command line.
type Detection struct {
	ID     DetectorID
	Secret string // the raw captured secret text (never printed un-redacted)
}

// placeholderValues are exact (case-insensitive) values treated as obvious
// placeholders rather than real secrets, mirroring this workspace's
// dotenvleak convention for the same judgment call.
var placeholderValues = map[string]bool{
	"xxx":           true,
	"changeme":      true,
	"change_me":     true,
	"change-me":     true,
	"your-key-here": true,
	"your_key_here": true,
	"placeholder":   true,
	"todo":          true,
	"tbd":           true,
	"n/a":           true,
	"na":            true,
	"password":      true,
	"secret":        true,
	"test":          true,
	"redacted":      true,
}

func looksLikePlaceholder(value string) bool {
	trimmed := strings.TrimSpace(value)
	trimmed = strings.Trim(trimmed, `"'`)
	if trimmed == "" {
		return true
	}
	// A shell variable reference as the "value" (e.g. VAR=$OTHER,
	// VAR=${OTHER}) is not a literal secret being persisted verbatim.
	if strings.HasPrefix(trimmed, "$") {
		return true
	}
	if strings.HasPrefix(trimmed, "<") && strings.HasSuffix(trimmed, ">") {
		return true
	}
	lower := strings.ToLower(trimmed)
	if placeholderValues[lower] {
		return true
	}
	if strings.Count(lower, "x") == len(lower) && len(lower) > 0 {
		return true
	}
	return false
}

// secretKeyMarkers are case-insensitive substrings that make an
// export/assignment VAR name "secret-shaped".
var secretKeyMarkers = []string{
	"PASSWORD",
	"SECRET",
	"TOKEN",
	"API_KEY",
	"APIKEY",
	"PRIVATE_KEY",
	"ACCESS_KEY",
	"AUTH",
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

// --- High-confidence (SH001) patterns ---

// authHeaderRe matches curl/wget-style -H/--header flags carrying an
// Authorization: Bearer/Basic value or an X-Api-Key-shaped header value.
// Handles both `-H "Authorization: Bearer xyz"` and `-H Authorization:\ Bearer\ xyz`
// shell-escaped forms by matching on the header text regardless of the
// quoting the shell recorded.
var authHeaderRe = regexp.MustCompile(`(?i)(?:-H|--header)[= ]+['"]?(Authorization:\s*(?:Bearer|Basic)\s+(\S+)|X-Api-Key:\s*(\S+))`)

// connStringRe matches scheme://user:password@host connection strings for
// common data-store/message-broker schemes with embedded credentials.
var connStringRe = regexp.MustCompile(`(?i)\b(?:postgres|postgresql|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps)://([^:/\s@]+):([^@/\s]+)@[^\s'"]+`)

// gitCredURLRe matches `git clone`/`git remote add` invocations whose URL
// embeds user:token@host credentials.
var gitCredURLRe = regexp.MustCompile(`(?i)\bgit\s+(?:clone|remote\s+add\s+\S+)\s+.*https?://([^:/\s@]+):([^@/\s]+)@\S+`)

// --- Lower-confidence (SH002) patterns ---

// exportAssignRe matches `export VAR=value` or a bare `VAR=value` shell
// assignment at (or near) the start of a command.
var exportAssignRe = regexp.MustCompile(`(?:^|\s)(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)=(\S+)`)

// passwordFlagRe matches -p/--password followed immediately by a literal
// value (not a bare trailing -p that would prompt interactively).
var passwordFlagRe = regexp.MustCompile(`(?:--password[= ]|(?:^|\s)-p)(\S+)`)

// bareDashPRe recognizes an isolated "-p" with nothing attached (mysql's
// interactive-prompt idiom) so passwordFlagRe's "-p<value>" form (mysql's
// -pMyPassword idiom, no space) isn't confused with a bare, safe "-p".
var bareTrailingDashP = regexp.MustCompile(`(?:^|\s)-p(?:\s|$)`)

// DetectLine runs all detectors against one command line and returns every
// match found. A single line may produce multiple detections (e.g. an
// export followed by a curl call using it).
func DetectLine(cmd string) []Detection {
	var out []Detection

	if m := authHeaderRe.FindStringSubmatch(cmd); m != nil {
		secret := m[2]
		if secret == "" {
			secret = m[3]
		}
		// The header-value capture is greedy up to whitespace, which can
		// swallow a trailing quote character left over from the shell
		// quoting in the recorded history line (e.g. `Bearer xyz"`);
		// strip it so redaction reflects the actual token, not the quote.
		secret = strings.TrimRight(secret, `"'`)
		if secret != "" && !looksLikePlaceholder(secret) {
			out = append(out, Detection{ID: DetAuthHeader, Secret: secret})
		}
	}

	if m := connStringRe.FindStringSubmatch(cmd); m != nil {
		pass := m[2]
		if !looksLikePlaceholder(pass) {
			out = append(out, Detection{ID: DetConnString, Secret: pass})
		}
	}

	if m := gitCredURLRe.FindStringSubmatch(cmd); m != nil {
		tok := m[2]
		if !looksLikePlaceholder(tok) {
			out = append(out, Detection{ID: DetGitCredURL, Secret: tok})
		}
	}

	for _, m := range exportAssignRe.FindAllStringSubmatch(cmd, -1) {
		key, val := m[1], m[2]
		val = strings.Trim(val, `"'`)
		if looksSecretKey(key) && !looksLikePlaceholder(val) {
			out = append(out, Detection{ID: DetSecretExport, Secret: val})
		}
	}

	// mysql/psql-style password flags: "-pSECRET" (no space, mysql idiom)
	// or "--password=SECRET" / "--password SECRET" / "-p SECRET". A lone
	// trailing "-p" (interactive prompt) must NOT match.
	if m := passwordFlagRe.FindStringSubmatch(cmd); m != nil {
		val := strings.Trim(m[1], `"'`)
		// Guard against the bare "-p" (no attached value) case: the regex
		// group requires at least one non-space char, but if that whole
		// match is just from a "-p" immediately followed by another flag
		// like "-p -v", skip it as non-literal.
		if val != "" && !strings.HasPrefix(val, "-") && !looksLikePlaceholder(val) {
			out = append(out, Detection{ID: DetPasswordFlag, Secret: val})
		}
	}
	_ = bareTrailingDashP

	return out
}

// Redact returns a safe-to-print representation of a secret: the detector
// type plus at most the last 4 characters, never the full value. Mirrors
// this workspace's finetuneleak redaction discipline (show shape, not
// substance).
func Redact(secret string) string {
	const keep = 4
	if len(secret) <= keep {
		return strings.Repeat("*", len(secret))
	}
	return strings.Repeat("*", len(secret)-keep) + secret[len(secret)-keep:]
}
