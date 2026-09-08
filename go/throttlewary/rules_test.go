package main

import "testing"

func TestCategorize(t *testing.T) {
	cases := []struct {
		haystack string
		want     Category
	}{
		{"/login", CategoryLogin},
		{"/api/v1/login", CategoryLogin},
		{"/password-reset", CategoryPasswordReset},
		{"/forgot-password", CategoryPasswordReset},
		{"/reset-password", CategoryPasswordReset},
		{"/otp/verify", CategoryOTPVerify},
		{"/verify-otp", CategoryOTPVerify},
		{"/2fa", CategoryOTPVerify},
		{"/2fa-verify", CategoryOTPVerify},
		{"/verify", CategoryOTPVerify},
		{"/signup", CategorySignup},
		{"/register", CategorySignup},
		{"/registration", CategorySignup},
		{"/otp/send", CategoryOTPSend},
		{"/otp", CategoryOTPSend},
		{"/dashboard", CategoryNone},
		{"/health", CategoryNone},
	}
	for _, c := range cases {
		got := categorize(c.haystack)
		if got != c.want {
			t.Errorf("categorize(%q) = %q, want %q", c.haystack, got, c.want)
		}
	}
}

func TestCategoryHighRisk(t *testing.T) {
	high := []Category{CategoryLogin, CategoryPasswordReset, CategoryOTPVerify}
	low := []Category{CategorySignup, CategoryOTPSend}
	for _, c := range high {
		if !c.HighRisk() {
			t.Errorf("%q should be high risk", c)
		}
	}
	for _, c := range low {
		if c.HighRisk() {
			t.Errorf("%q should not be high risk", c)
		}
	}
}

func TestCheckRoutesProducesRL001ForUnprotectedHighRisk(t *testing.T) {
	routes := []Route{
		{File: "a.js", Line: 1, Framework: FrameworkExpress, Path: "/login", Category: CategoryLogin, RateLimited: false},
	}
	findings := CheckRoutes(routes)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(findings))
	}
	if findings[0].Code != "RL001" || findings[0].Severity != Blocker {
		t.Errorf("got %+v, want RL001/blocker", findings[0])
	}
}

func TestCheckRoutesProducesRL002ForUnprotectedLowRisk(t *testing.T) {
	routes := []Route{
		{File: "a.js", Line: 1, Framework: FrameworkExpress, Path: "/signup", Category: CategorySignup, RateLimited: false},
	}
	findings := CheckRoutes(routes)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(findings))
	}
	if findings[0].Code != "RL002" || findings[0].Severity != Warning {
		t.Errorf("got %+v, want RL002/warning", findings[0])
	}
}

func TestCheckRoutesSkipsRateLimited(t *testing.T) {
	routes := []Route{
		{File: "a.js", Line: 1, Framework: FrameworkExpress, Path: "/login", Category: CategoryLogin, RateLimited: true},
	}
	findings := CheckRoutes(routes)
	if len(findings) != 0 {
		t.Fatalf("got %d findings, want 0", len(findings))
	}
}

func TestCheckRoutesSortedDeterministically(t *testing.T) {
	routes := []Route{
		{File: "b.js", Line: 5, Category: CategoryLogin, RateLimited: false},
		{File: "a.js", Line: 10, Category: CategoryLogin, RateLimited: false},
		{File: "a.js", Line: 2, Category: CategorySignup, RateLimited: false},
	}
	findings := CheckRoutes(routes)
	if len(findings) != 3 {
		t.Fatalf("got %d findings, want 3", len(findings))
	}
	if findings[0].File != "a.js" || findings[0].Line != 2 {
		t.Errorf("expected a.js:2 first, got %s:%d", findings[0].File, findings[0].Line)
	}
	if findings[1].File != "a.js" || findings[1].Line != 10 {
		t.Errorf("expected a.js:10 second, got %s:%d", findings[1].File, findings[1].Line)
	}
	if findings[2].File != "b.js" {
		t.Errorf("expected b.js third, got %s", findings[2].File)
	}
}
