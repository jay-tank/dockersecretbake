package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ScanDir walks root and returns every recognized sensitive Route found in
// files whose name/extension throttlewary recognizes. Results are sorted by
// file then line for deterministic output.
func ScanDir(root string) ([]Route, error) {
	var routes []Route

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

		base := filepath.Base(path)
		ext := filepath.Ext(path)

		var fileRoutes []Route
		var scanErr error
		switch ext {
		case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs":
			fileRoutes, scanErr = scanExpressFile(path)
		case ".py":
			if strings.EqualFold(base, "urls.py") {
				fileRoutes, scanErr = scanDjangoFile(path)
			} else {
				fileRoutes, scanErr = scanFlaskFile(path)
			}
		case ".rb":
			if strings.Contains(strings.ToLower(base), "routes") {
				fileRoutes, scanErr = scanRailsFile(path)
			}
		}
		if scanErr != nil {
			return scanErr
		}
		routes = append(routes, fileRoutes...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].File != routes[j].File {
			return routes[i].File < routes[j].File
		}
		return routes[i].Line < routes[j].Line
	})

	return routes, nil
}

func readLines(path string) ([]string, error) {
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
	return lines, scanner.Err()
}

// ---------------------------------------------------------------------------
// Express (Node/JS/TS)
// ---------------------------------------------------------------------------

var (
	expressRouteRe = regexp.MustCompile(
		`\b(?:app|router)\.(get|post|put|patch|delete)\s*\(\s*['"` + "`" + `]([^'"` + "`" + `]+)['"` + "`" + `]`,
	)
	expressLimiterAssignRe = regexp.MustCompile(`\b(\w+)\s*=\s*rateLimit\s*\(`)
	expressUseRe           = regexp.MustCompile(
		`\bapp\.use\s*\(\s*['"` + "`" + `]([^'"` + "`" + `]+)['"` + "`" + `]\s*,\s*(\w+)\s*\)`,
	)
)

// scanExpressFile recognizes Express-shaped route registrations
// (app.get/post/... and router.get/post/...) with a string-literal path, and
// checks whether an express-rate-limit `rateLimit(...)` instance is visibly
// applied to that route in the same file — either passed inline as
// route-specific middleware, or mounted via `app.use(path, limiterInstance)`
// covering a matching path prefix.
//
// Known limitation (documented in DETAILS.md): a path built dynamically
// (template literals with variables, string concatenation, a route imported
// from a constants file) is not recognized — only string literals are.
func scanExpressFile(path string) ([]Route, error) {
	lines, err := readLines(path)
	if err != nil {
		return nil, err
	}

	// First pass: collect every identifier assigned from rateLimit(...), the
	// express-rate-limit factory function.
	limiterVars := map[string]bool{}
	for _, line := range lines {
		if m := expressLimiterAssignRe.FindStringSubmatch(line); m != nil {
			limiterVars[m[1]] = true
		}
	}

	// Collect app.use(path, limiterVar) mounts referencing a known limiter.
	type usePrefix struct {
		path string
	}
	var usedPrefixes []usePrefix
	for _, line := range lines {
		if m := expressUseRe.FindStringSubmatch(line); m != nil {
			if limiterVars[m[2]] {
				usedPrefixes = append(usedPrefixes, usePrefix{path: m[1]})
			}
		}
	}

	var routes []Route
	for i, line := range lines {
		m := expressRouteRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		method, routePath := m[1], m[2]

		category := categorize(routePath)
		if category == CategoryNone {
			continue
		}

		// Capture the full statement (from this line to the line where the
		// call's parentheses balance back to zero) so a limiter identifier
		// passed as a later argument on a following line is still seen.
		statement := captureStatement(lines, i)

		rateLimited := false
		for v := range limiterVars {
			if containsWordBoundary(statement, v) {
				rateLimited = true
				break
			}
		}
		if !rateLimited {
			for _, up := range usedPrefixes {
				if strings.HasPrefix(routePath, up.path) {
					rateLimited = true
					break
				}
			}
		}

		routes = append(routes, Route{
			File:        path,
			Line:        i + 1,
			Framework:   FrameworkExpress,
			Method:      method,
			Path:        routePath,
			Category:    category,
			RateLimited: rateLimited,
			Confidence:  ConfidenceHigh,
		})
	}
	return routes, nil
}

// captureStatement joins lines[startIdx:] until the parenthesis depth opened
// on the start line returns to zero, or end of file. This is a heuristic
// (it does not understand string/comment context) but is adequate for the
// well-formatted route-registration statements this tool targets.
func captureStatement(lines []string, startIdx int) string {
	depth := 0
	var b strings.Builder
	for i := startIdx; i < len(lines) && i < startIdx+25; i++ {
		line := lines[i]
		b.WriteString(line)
		b.WriteString("\n")
		for _, c := range line {
			switch c {
			case '(':
				depth++
			case ')':
				depth--
			}
		}
		if depth <= 0 && i > startIdx {
			break
		}
		if depth <= 0 && strings.Contains(line, ")") {
			break
		}
	}
	return b.String()
}

var identBoundary = regexp.MustCompile(`[A-Za-z0-9_]`)

// containsWordBoundary reports whether ident appears in s as a standalone
// identifier (not as a substring of a longer identifier).
func containsWordBoundary(s, ident string) bool {
	idx := 0
	for {
		pos := strings.Index(s[idx:], ident)
		if pos < 0 {
			return false
		}
		pos += idx
		before := pos == 0 || !identBoundary.MatchString(string(s[pos-1]))
		afterPos := pos + len(ident)
		after := afterPos >= len(s) || !identBoundary.MatchString(string(s[afterPos]))
		if before && after {
			return true
		}
		idx = pos + 1
	}
}

// ---------------------------------------------------------------------------
// Flask (Python)
// ---------------------------------------------------------------------------

var (
	flaskRouteRe  = regexp.MustCompile(`@(?:\w+)\.route\s*\(\s*['"]([^'"]+)['"]`)
	flaskLimitRe  = regexp.MustCompile(`@\w*limiter\w*\.limit\s*\(`)
	flaskDefRe    = regexp.MustCompile(`^\s*(?:async\s+)?def\s+(\w+)\s*\(`)
	decoratorLine = regexp.MustCompile(`^\s*@`)
)

// scanFlaskFile recognizes Flask-shaped `@app.route(...)`/`@bp.route(...)`
// decorators with a sensitive path, and checks whether a Flask-Limiter
// `@limiter.limit(...)` decorator is stacked on the same function (above or
// below the route decorator, as both orderings are common in real code).
func scanFlaskFile(path string) ([]Route, error) {
	lines, err := readLines(path)
	if err != nil {
		return nil, err
	}

	var routes []Route
	for i, line := range lines {
		m := flaskRouteRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		routePath := m[1]

		// Walk the contiguous decorator block this route decorator belongs
		// to: scan upward while lines are decorators, then downward
		// (skipping the route line itself) until the `def` line.
		start := i
		for start > 0 && decoratorLine.MatchString(lines[start-1]) {
			start--
		}
		end := i
		handlerName := ""
		for end < len(lines) {
			if dm := flaskDefRe.FindStringSubmatch(lines[end]); dm != nil {
				handlerName = dm[1]
				break
			}
			end++
			if end-i > 20 {
				break
			}
		}

		block := strings.Join(lines[start:min(end+1, len(lines))], "\n")
		category := categorize(routePath + " " + handlerName)
		if category == CategoryNone {
			continue
		}

		rateLimited := flaskLimitRe.MatchString(block)

		routes = append(routes, Route{
			File:        path,
			Line:        i + 1,
			Framework:   FrameworkFlask,
			Path:        routePath,
			HandlerName: handlerName,
			Category:    category,
			RateLimited: rateLimited,
			Confidence:  ConfidenceHigh,
		})
	}
	return routes, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Django (Python)
// ---------------------------------------------------------------------------

var (
	djangoPathRe      = regexp.MustCompile(`\b(?:path|re_path)\s*\(\s*['"]([^'"]*)['"]\s*,\s*([\w.]+)`)
	djangoRatelimitRe = regexp.MustCompile(`@ratelimit\s*\(`)
)

// scanDjangoFile recognizes Django `path(...)`/`re_path(...)` URL patterns
// with a sensitive path string in a urls.py-shaped file, and checks whether
// a django-ratelimit `@ratelimit(...)` decorator appears anywhere in the
// same file.
//
// Honest limitation (see DETAILS.md): in idiomatic Django projects the view
// function (and its `@ratelimit` decorator) lives in views.py, a completely
// different file from urls.py. Because throttlewary only cross-references
// within a single file, most real Django projects will report RL001/RL002
// on every sensitive route here even when the view is in fact rate limited
// elsewhere — this is a scope boundary, not a bug. Confidence is marked low
// for this reason.
func scanDjangoFile(path string) ([]Route, error) {
	lines, err := readLines(path)
	if err != nil {
		return nil, err
	}

	fileHasRatelimit := false
	for _, line := range lines {
		if djangoRatelimitRe.MatchString(line) {
			fileHasRatelimit = true
			break
		}
	}

	var routes []Route
	for i, line := range lines {
		m := djangoPathRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		routePath, viewRef := m[1], m[2]

		category := categorize(routePath + " " + viewRef)
		if category == CategoryNone {
			continue
		}

		routes = append(routes, Route{
			File:        path,
			Line:        i + 1,
			Framework:   FrameworkDjango,
			Path:        routePath,
			HandlerName: viewRef,
			Category:    category,
			RateLimited: fileHasRatelimit,
			Confidence:  ConfidenceLow,
		})
	}
	return routes, nil
}

// ---------------------------------------------------------------------------
// Rails (Ruby)
// ---------------------------------------------------------------------------

var railsRouteRe = regexp.MustCompile(`\b(get|post|put|patch|delete)\s+['"]([^'"]+)['"]`)
var railsThrottleRe = regexp.MustCompile(`\bthrottle\s*\(\s*['"]([^'"]+)['"]`)

// scanRailsFile recognizes Rails routes.rb-shaped `post '/login'`-style DSL
// calls with a sensitive path, and does a best-effort, lower-confidence
// check for a rack-attack-shaped `throttle(...)` block in the same file
// whose throttle name or body mentions a matching path fragment.
//
// Honest limitation (see DETAILS.md): rack-attack throttles are almost
// always configured in `config/initializers/rack_attack.rb`, a completely
// separate file from `config/routes.rb`. This same-file check will rarely
// find anything in real Rails apps; confidence is marked low and this is
// documented as a known cross-file gap, not a bug.
func scanRailsFile(path string) ([]Route, error) {
	lines, err := readLines(path)
	if err != nil {
		return nil, err
	}

	var throttleFragments []string
	for _, line := range lines {
		if m := railsThrottleRe.FindStringSubmatch(line); m != nil {
			throttleFragments = append(throttleFragments, strings.ToLower(m[1]))
		}
	}
	fullText := strings.ToLower(strings.Join(lines, "\n"))
	hasBeforeActionThrottle := strings.Contains(fullText, "before_action") &&
		(strings.Contains(fullText, "rate_limit") || strings.Contains(fullText, "throttle"))

	var routes []Route
	for i, line := range lines {
		m := railsRouteRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		method, routePath := m[1], m[2]

		category := categorize(routePath)
		if category == CategoryNone {
			continue
		}

		rateLimited := hasBeforeActionThrottle
		if !rateLimited {
			lowerPath := strings.ToLower(routePath)
			for _, frag := range throttleFragments {
				if strings.Contains(lowerPath, frag) || strings.Contains(frag, strings.Trim(lowerPath, "/")) {
					rateLimited = true
					break
				}
			}
		}

		routes = append(routes, Route{
			File:        path,
			Line:        i + 1,
			Framework:   FrameworkRails,
			Method:      method,
			Path:        routePath,
			Category:    category,
			RateLimited: rateLimited,
			Confidence:  ConfidenceLow,
		})
	}
	return routes, nil
}
