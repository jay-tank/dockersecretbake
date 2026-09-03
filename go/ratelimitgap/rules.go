package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Framework identifies which routing DSL a Route was recognized from.
type Framework string

const (
	FrameworkExpress Framework = "express"
	FrameworkFlask   Framework = "flask"
	FrameworkDjango  Framework = "django"
	FrameworkRails   Framework = "rails"
)

// Category is the sensitive-endpoint bucket a Route matched.
type Category string

const (
	CategoryLogin         Category = "login"
	CategoryPasswordReset Category = "password-reset"
	CategoryOTPVerify     Category = "otp-verify"
	CategorySignup        Category = "signup"
	CategoryOTPSend       Category = "otp-send"
	CategoryNone          Category = ""
)

// Confidence flags how reliable a Route's rate-limit determination is, given
// that some frameworks (Rails/rack-attack, Django/django-ratelimit) commonly
// apply rate limiting from a completely separate file that ratelimitgap
// never looks at. See DETAILS.md for the full honest scope boundary.
type Confidence string

const (
	ConfidenceHigh Confidence = "high"
	ConfidenceLow  Confidence = "low"
)

// Route is one sensitive route/endpoint registration found by a
// framework-specific scanner.
type Route struct {
	File        string
	Line        int
	Framework   Framework
	Method      string
	Path        string
	HandlerName string
	Category    Category
	RateLimited bool
	Confidence  Confidence
}

var (
	passwordResetRe = regexp.MustCompile(`password-?reset|forgot-?password|reset-?password`)
	loginRe         = regexp.MustCompile(`\blogin\b|\blogin`)
	signupRe        = regexp.MustCompile(`\bsignup\b|\bsign-up\b|\bregister\b|\bregistration\b`)
	otpRe           = regexp.MustCompile(`\botp\b`)
	twoFARe         = regexp.MustCompile(`\b2fa\b|two-?factor`)
	verifyRe        = regexp.MustCompile(`\bverify\b`)
)

// categorize inspects the lowercased combination of a route's path and
// handler/view name and decides whether it is one of ratelimitgap's
// recognized sensitive categories.
//
// Order matters: the highest-risk, most-specific categories are checked
// first so e.g. "otp-verify" (which also contains "otp") isn't mistakenly
// bucketed as the lower-risk "otp-send".
func categorize(haystack string) Category {
	h := strings.ToLower(haystack)

	switch {
	case loginRe.MatchString(h):
		return CategoryLogin
	case passwordResetRe.MatchString(h):
		return CategoryPasswordReset
	case otpRe.MatchString(h) && (verifyRe.MatchString(h) || twoFARe.MatchString(h)):
		return CategoryOTPVerify
	case twoFARe.MatchString(h):
		// A bare "2fa" endpoint (e.g. /2fa, /2fa-check) is treated as a
		// verification step, not an OTP-send step, per the workspace spec.
		return CategoryOTPVerify
	case verifyRe.MatchString(h):
		// A bare "verify" endpoint with no other signal is assumed to be an
		// OTP/2FA verification step, the highest-risk grouping documented
		// for ratelimitgap. This is a deliberate, documented assumption —
		// see DETAILS.md.
		return CategoryOTPVerify
	case signupRe.MatchString(h):
		return CategorySignup
	case otpRe.MatchString(h):
		return CategoryOTPSend
	default:
		return CategoryNone
	}
}

// HighRisk reports whether a category is in the RL001 (blocker) bracket:
// brute-forceable secrets, the highest-risk category.
func (c Category) HighRisk() bool {
	switch c {
	case CategoryLogin, CategoryPasswordReset, CategoryOTPVerify:
		return true
	default:
		return false
	}
}

// Label is the human-readable name for a category, used in report output.
func (c Category) Label() string {
	switch c {
	case CategoryLogin:
		return "login"
	case CategoryPasswordReset:
		return "password-reset"
	case CategoryOTPVerify:
		return "otp-verify/2fa-verify"
	case CategorySignup:
		return "signup/registration"
	case CategoryOTPSend:
		return "otp-send"
	default:
		return "unknown"
	}
}

// Severity mirrors flagstale's convention for how a Finding affects the
// CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one missing-rate-limit issue flagged on a specific route.
type Finding struct {
	Code       string     `json:"code"`
	Severity   Severity   `json:"severity"`
	Message    string     `json:"message"`
	Framework  Framework  `json:"framework"`
	Method     string     `json:"method,omitempty"`
	Path       string     `json:"path"`
	Category   Category   `json:"category"`
	File       string     `json:"file"`
	Line       int        `json:"line"`
	Confidence Confidence `json:"confidence"`
}

// CheckRoutes evaluates every recognized sensitive Route and returns a
// Finding for each one with no rate-limiting construct detected in the same
// file. Routes that are rate limited produce no finding.
func CheckRoutes(routes []Route) []Finding {
	var findings []Finding

	for _, r := range routes {
		if r.RateLimited {
			continue
		}

		if r.Category.HighRisk() {
			findings = append(findings, Finding{
				Code:       "RL001",
				Severity:   Blocker,
				Framework:  r.Framework,
				Method:     r.Method,
				Path:       r.Path,
				Category:   r.Category,
				File:       r.File,
				Line:       r.Line,
				Confidence: r.Confidence,
				Message:    highRiskMessage(r),
			})
		} else {
			findings = append(findings, Finding{
				Code:       "RL002",
				Severity:   Warning,
				Framework:  r.Framework,
				Method:     r.Method,
				Path:       r.Path,
				Category:   r.Category,
				File:       r.File,
				Line:       r.Line,
				Confidence: r.Confidence,
				Message:    lowRiskMessage(r),
			})
		}
	}

	sortFindings(findings)
	return findings
}

func highRiskMessage(r Route) string {
	base := fmt.Sprintf(
		"%s route %q (%s, category: %s) has no rate-limiting construct detected in this file — unlimited attempts are possible (brute-force/credential-stuffing/OTP-bombing risk)",
		r.Framework, r.Path, methodOrDash(r.Method), r.Category.Label(),
	)
	if r.Confidence == ConfidenceLow {
		base += "; note: detection confidence is low for this framework because rate-limiting is commonly configured in a separate file this scan does not follow — verify manually"
	}
	return base
}

func lowRiskMessage(r Route) string {
	base := fmt.Sprintf(
		"%s route %q (%s, category: %s) has no rate-limiting construct detected in this file — unlimited requests risk cost/spam abuse (e.g. SMS/email bombing)",
		r.Framework, r.Path, methodOrDash(r.Method), r.Category.Label(),
	)
	if r.Confidence == ConfidenceLow {
		base += "; note: detection confidence is low for this framework because rate-limiting is commonly configured in a separate file this scan does not follow — verify manually"
	}
	return base
}

func methodOrDash(m string) string {
	if m == "" {
		return "route"
	}
	return strings.ToUpper(m)
}
