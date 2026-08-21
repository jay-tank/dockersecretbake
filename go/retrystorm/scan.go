package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Construct is one retry-configuration call site found by the text scanner,
// already reduced to the three properties retrystorm's rules care about:
// does the wait grow between attempts (backoff), is randomness applied on
// top of that growth (jitter), and is there a visible cap on attempts.
//
// This is a heuristic, text/regex-based extraction — see DETAILS.md for the
// exact call shapes recognized and their documented false-positive/negative
// limits.
type Construct struct {
	File    string
	Line    int
	Kind    string
	Snippet string

	HasBackoff bool // wait duration grows across attempts

	JitterApplicable bool // does this construct even have a jitter knob to check
	HasJitter        bool // randomness applied on top of the backoff

	HasCap        bool // an explicit, finite max-attempts value is visible
	CapUnbounded  bool // an explicit value was given AND it means "unlimited"
	CapDefaultSafe bool // if no cap is visible at all, is the library default safe
}

const (
	KindRetryGo       = "retry-go"
	KindRetryableHTTP = "retryablehttp"
	KindHandRolled    = "handrolled-loop"
	KindGRPCPolicy    = "grpc-retry-policy"
)

var scannableExt = map[string]bool{
	".go":   true,
	".json": true,
}

// ScanDir walks root and returns every retry construct found in files whose
// extension retrystorm recognizes, sorted by file then line for
// deterministic output.
func ScanDir(root string) ([]Construct, error) {
	var out []Construct

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name != "." && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !scannableExt[filepath.Ext(path)] {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out = append(out, scanContent(path, string(data))...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out, nil
}

func scanContent(path, content string) []Construct {
	var out []Construct
	out = append(out, findRetryGo(path, content)...)
	out = append(out, findRetryableHTTP(path, content)...)
	out = append(out, findHandRolledLoops(path, content)...)
	out = append(out, findGRPCPolicy(path, content)...)
	return out
}

// lineOf returns the 1-based line number containing byte offset idx.
func lineOf(content string, idx int) int {
	return strings.Count(content[:idx], "\n") + 1
}

// extractBalanced returns the substring of content starting at openIdx
// (which must point at an opening delimiter) through and including its
// matching closing delimiter, tracking nested depth. It does not attempt to
// skip delimiters inside string literals — a documented limitation of the
// text-based approach (see DETAILS.md).
func extractBalanced(content string, openIdx int, open, close byte) string {
	depth := 0
	for i := openIdx; i < len(content); i++ {
		switch content[i] {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return content[openIdx : i+1]
			}
		}
	}
	return content[openIdx:]
}

// ---- avast/retry-go: retry.Do(...) / retry.DoWithData(...) ----

var retryGoAnchor = regexp.MustCompile(`\bretry\.(?:Do|DoWithData)\(`)
var retryGoAttempts = regexp.MustCompile(`retry\.Attempts\(\s*(\d+)\s*\)`)
var retryGoDelayType = regexp.MustCompile(`retry\.DelayType\(`)
var retryGoBackoffDelay = regexp.MustCompile(`retry\.BackoffDelay\b`)
var retryGoRandomDelay = regexp.MustCompile(`retry\.RandomDelay\b`)
var retryGoCombineDelay = regexp.MustCompile(`retry\.CombineDelay\(`)

func findRetryGo(path, content string) []Construct {
	var out []Construct
	for _, m := range retryGoAnchor.FindAllStringIndex(content, -1) {
		openIdx := m[1] - 1 // the trailing '(' captured by the anchor
		block := extractBalanced(content, openIdx, '(', ')')

		c := Construct{
			File:             path,
			Line:             lineOf(content, m[0]),
			Kind:             KindRetryGo,
			Snippet:          firstLine(block),
			JitterApplicable: true,
			CapDefaultSafe:   true, // retry-go defaults Attempts to 10 when unset
		}

		// Backoff / jitter: retry-go's own default DelayType is FixedDelay,
		// so backoff only exists if DelayType(...) is explicitly given, and
		// only counts as real growth if BackoffDelay appears inside it.
		if retryGoDelayType.MatchString(block) && retryGoBackoffDelay.MatchString(block) {
			c.HasBackoff = true
			// Jitter exists only if RandomDelay is combined alongside
			// BackoffDelay, i.e. via retry.CombineDelay(BackoffDelay, RandomDelay, ...).
			if retryGoCombineDelay.MatchString(block) && retryGoRandomDelay.MatchString(block) {
				c.HasJitter = true
			}
		}

		if am := retryGoAttempts.FindStringSubmatch(block); am != nil {
			n, _ := strconv.Atoi(am[1])
			if n == 0 {
				// retry-go treats Attempts(0) as unlimited retries.
				c.CapUnbounded = true
			} else {
				c.HasCap = true
			}
		}

		out = append(out, c)
	}
	return out
}

// ---- hashicorp/go-retryablehttp: retryablehttp.NewClient() / retryablehttp.Client{} ----

var retryableHTTPNewClient = regexp.MustCompile(`(\w+)\s*(?::)?=\s*retryablehttp\.NewClient\(\)`)
var retryableHTTPLiteral = regexp.MustCompile(`retryablehttp\.Client\{`)
var retryWaitMinRe = regexp.MustCompile(`RetryWaitMin\s*[:=]\s*([A-Za-z0-9_.*+\-\s]+?)[,\n}]`)
var retryWaitMaxRe = regexp.MustCompile(`RetryWaitMax\s*[:=]\s*([A-Za-z0-9_.*+\-\s]+?)[,\n}]`)
var retryMaxRe = regexp.MustCompile(`RetryMax\s*[:=]\s*(-?\d+)`)

// lookaheadWindow is how many characters after a retryablehttp.NewClient()
// call retrystorm scans for field assignments on the returned variable. This
// is a documented heuristic bound, not real data-flow analysis.
const lookaheadWindow = 2000

func findRetryableHTTP(path, content string) []Construct {
	var out []Construct

	for _, m := range retryableHTTPNewClient.FindAllStringSubmatchIndex(content, -1) {
		varName := content[m[2]:m[3]]
		start := m[1]
		end := start + lookaheadWindow
		if end > len(content) {
			end = len(content)
		}
		window := content[start:end]
		// Restrict matches to assignments on the same variable, e.g.
		// "client.RetryWaitMin = ...".
		fieldRe := regexp.MustCompile(regexp.QuoteMeta(varName) + `\.(RetryWaitMin|RetryWaitMax|RetryMax)\s*=\s*([^\n]+)`)
		out = append(out, buildRetryableHTTPConstruct(path, lineOf(content, m[0]), firstLine(content[m[0]:]), extractFieldAssignments(fieldRe, window)))
	}

	for _, idx := range retryableHTTPLiteral.FindAllStringIndex(content, -1) {
		block := extractBalanced(content, idx[1]-1, '{', '}')
		fields := map[string]string{}
		if wm := retryWaitMinRe.FindStringSubmatch(block); wm != nil {
			fields["RetryWaitMin"] = strings.TrimSpace(wm[1])
		}
		if wm := retryWaitMaxRe.FindStringSubmatch(block); wm != nil {
			fields["RetryWaitMax"] = strings.TrimSpace(wm[1])
		}
		if rm := retryMaxRe.FindStringSubmatch(block); rm != nil {
			fields["RetryMax"] = strings.TrimSpace(rm[1])
		}
		out = append(out, buildRetryableHTTPConstruct(path, lineOf(content, idx[0]), firstLine(content[idx[0]:]), fields))
	}

	return out
}

func extractFieldAssignments(re *regexp.Regexp, window string) map[string]string {
	fields := map[string]string{}
	for _, fm := range re.FindAllStringSubmatch(window, -1) {
		fields[fm[1]] = strings.TrimSpace(fm[2])
	}
	return fields
}

func buildRetryableHTTPConstruct(path string, line int, snippet string, fields map[string]string) Construct {
	c := Construct{
		File:             path,
		Line:             line,
		Kind:             KindRetryableHTTP,
		Snippet:          snippet,
		JitterApplicable: false, // go-retryablehttp's default Backoff never applies jitter regardless of config; a text scanner cannot tell whether a custom Backoff func adds it, so retrystorm does not claim to check RS002 here (see DETAILS.md).
		CapDefaultSafe:   true,  // default RetryMax is 4, a finite, sane cap
	}

	min, hasMin := fields["RetryWaitMin"]
	max, hasMax := fields["RetryWaitMax"]
	switch {
	case hasMin && hasMax && min == max:
		// Explicitly pinned to the same duration on every attempt: no growth.
		c.HasBackoff = false
	case hasMin && hasMax:
		c.HasBackoff = true
	default:
		// Neither/only one field set: falls back to the library's own
		// min..max default range, which does grow (it's a real range).
		c.HasBackoff = true
	}

	if rm, ok := fields["RetryMax"]; ok {
		n, err := strconv.Atoi(rm)
		if err == nil {
			if n <= 0 {
				c.CapUnbounded = true
			} else {
				c.HasCap = true
			}
		}
	}

	return c
}

// ---- hand-rolled retry loop: for i := 0; i < N; i++ { ... time.Sleep(x) ... } ----

var handRolledForRe = regexp.MustCompile(`for\s+(\w+)\s*:=\s*0\s*;\s*\w+\s*<\s*[\w.]+\s*;\s*\w+\+\+\s*\{`)
var timeSleepRe = regexp.MustCompile(`time\.Sleep\(([^)]*)\)`)

func findHandRolledLoops(path, content string) []Construct {
	var out []Construct
	for _, m := range handRolledForRe.FindAllStringSubmatchIndex(content, -1) {
		loopVar := content[m[2]:m[3]]
		body := extractBalanced(content, indexOfByte(content, '{', m[1]-1), '{', '}')

		sleeps := timeSleepRe.FindAllStringSubmatch(body, -1)
		if len(sleeps) == 0 {
			continue
		}
		// If every Sleep argument is identical text and none references the
		// loop variable, the wait is the same fixed duration every attempt:
		// no exponential growth at all.
		loopVarRe := regexp.MustCompile(`\b` + regexp.QuoteMeta(loopVar) + `\b`)
		fixed := true
		first := strings.TrimSpace(sleeps[0][1])
		for _, s := range sleeps {
			arg := strings.TrimSpace(s[1])
			if arg != first || loopVarRe.MatchString(arg) {
				fixed = false
				break
			}
		}
		if !fixed {
			continue
		}

		out = append(out, Construct{
			File:             path,
			Line:             lineOf(content, m[0]),
			Kind:             KindHandRolled,
			Snippet:          firstLine(content[m[0]:]),
			HasBackoff:       false,
			JitterApplicable: false, // a fixed-duration loop is already RS001; jitter is moot until backoff exists
			CapDefaultSafe:   false, // hand-rolled loops have no "library default" to fall back on
			HasCap:           true,  // the loop bound N is itself the cap; RS003 doesn't apply here
		})
	}
	return out
}

func indexOfByte(s string, b byte, from int) int {
	for i := from; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return len(s)
}

// ---- gRPC-Go retry policy service config: "retryPolicy": { ... } ----

var grpcRetryPolicyAnchor = regexp.MustCompile(`"retryPolicy"\s*:\s*\{`)
var grpcBackoffMultiplier = regexp.MustCompile(`"BackoffMultiplier"\s*:\s*([0-9.]+)`)
var grpcMaxAttempts = regexp.MustCompile(`"MaxAttempts"\s*:\s*(\d+)`)

func findGRPCPolicy(path, content string) []Construct {
	var out []Construct
	for _, idx := range grpcRetryPolicyAnchor.FindAllStringIndex(content, -1) {
		openIdx := idx[1] - 1
		block := extractBalanced(content, openIdx, '{', '}')

		c := Construct{
			File:             path,
			Line:             lineOf(content, idx[0]),
			Kind:             KindGRPCPolicy,
			Snippet:          firstLine(content[idx[0]:]),
			JitterApplicable: false, // gRPC's retry policy has no jitter knob to misconfigure — the spec (gRFC A6) mandates randomized backoff internally, so RS002 doesn't apply (see DETAILS.md)
			CapDefaultSafe:   false, // the gRPC service config spec has no library-side default; MaxAttempts is required by the spec to be meaningful
		}

		if bm := grpcBackoffMultiplier.FindStringSubmatch(block); bm != nil {
			v, _ := strconv.ParseFloat(bm[1], 64)
			c.HasBackoff = v > 1.0
		}
		if ma := grpcMaxAttempts.FindStringSubmatch(block); ma != nil {
			n, _ := strconv.Atoi(ma[1])
			if n > 0 {
				c.HasCap = true
			}
		}

		out = append(out, c)
	}
	return out
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
