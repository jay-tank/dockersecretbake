package main

import "testing"

func TestRenderTextZeroRoutesFound(t *testing.T) {
	out := RenderText(nil, 0)
	if out != "No sensitive routes found (0 login/password-reset/signup/OTP endpoints matched)." {
		t.Errorf("got %q", out)
	}
}

func TestRenderTextCleanScan(t *testing.T) {
	out := RenderText(nil, 3)
	if out != "Scanned 3 sensitive route(s); all have rate limiting applied. No findings." {
		t.Errorf("got %q", out)
	}
}

func TestRenderTextWithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "RL001", Severity: Blocker, File: "app.js", Line: 4, Message: "no rate limit on login"},
	}
	out := RenderText(findings, 1)
	if !contains(out, "RL001") || !contains(out, "app.js:4") {
		t.Errorf("got %q", out)
	}
}

func TestRenderJSONEmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if out != "[]" {
		t.Errorf("got %q, want []", out)
	}
}

func TestRenderJSONWithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "RL002", Severity: Warning, File: "a.py", Line: 1, Message: "no limiter on signup"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if !contains(out, "RL002") {
		t.Errorf("got %q", out)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || (len(sub) > 0 && stringContains(s, sub)))
}

func stringContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
