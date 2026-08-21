package main

import "testing"

func findCode(findings []Finding, code string) *Finding {
	for i := range findings {
		if findings[i].Code == code {
			return &findings[i]
		}
	}
	return nil
}

func TestEvaluateRS001FixedDelay(t *testing.T) {
	findings := Evaluate([]Construct{{
		File: "a.go", Line: 1, Kind: KindRetryGo,
		HasBackoff: false, JitterApplicable: true, CapDefaultSafe: true,
	}})
	if f := findCode(findings, "RS001"); f == nil || f.Severity != Blocker {
		t.Fatalf("expected RS001 blocker, got %+v", findings)
	}
	if findCode(findings, "RS002") != nil {
		t.Error("RS002 should not fire when there's no backoff to begin with")
	}
}

func TestEvaluateRS002BackoffNoJitter(t *testing.T) {
	findings := Evaluate([]Construct{{
		File: "a.go", Line: 1, Kind: KindRetryGo,
		HasBackoff: true, JitterApplicable: true, HasJitter: false, CapDefaultSafe: true,
	}})
	if f := findCode(findings, "RS002"); f == nil || f.Severity != Blocker {
		t.Fatalf("expected RS002 blocker, got %+v", findings)
	}
	if findCode(findings, "RS001") != nil {
		t.Error("RS001 should not fire when backoff is present")
	}
}

func TestEvaluateSafeConstructNoFindings(t *testing.T) {
	findings := Evaluate([]Construct{{
		File: "a.go", Line: 1, Kind: KindRetryGo,
		HasBackoff: true, JitterApplicable: true, HasJitter: true, HasCap: true,
	}})
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestEvaluateRS003Unbounded(t *testing.T) {
	findings := Evaluate([]Construct{{
		File: "a.go", Line: 1, Kind: KindRetryGo,
		HasBackoff: true, JitterApplicable: true, HasJitter: true, CapUnbounded: true,
	}})
	if f := findCode(findings, "RS003"); f == nil || f.Severity != Warning {
		t.Fatalf("expected RS003 warning, got %+v", findings)
	}
}

func TestEvaluateRS003MissingCapNoSafeDefault(t *testing.T) {
	findings := Evaluate([]Construct{{
		File: "a.go", Line: 1, Kind: KindGRPCPolicy,
		HasBackoff: true, JitterApplicable: false, CapDefaultSafe: false, HasCap: false,
	}})
	if f := findCode(findings, "RS003"); f == nil || f.Severity != Warning {
		t.Fatalf("expected RS003 warning, got %+v", findings)
	}
}

func TestEvaluateMissingCapWithSafeDefaultNoFinding(t *testing.T) {
	findings := Evaluate([]Construct{{
		File: "a.go", Line: 1, Kind: KindRetryGo,
		HasBackoff: true, JitterApplicable: true, HasJitter: true, CapDefaultSafe: true, HasCap: false,
	}})
	if len(findings) != 0 {
		t.Fatalf("expected no findings (safe library default covers the missing cap), got %+v", findings)
	}
}

func TestEvaluateSortsFindings(t *testing.T) {
	findings := Evaluate([]Construct{
		{File: "z.go", Line: 5, Kind: KindRetryGo, HasBackoff: false, CapDefaultSafe: true},
		{File: "a.go", Line: 10, Kind: KindRetryGo, HasBackoff: false, CapDefaultSafe: true},
		{File: "a.go", Line: 1, Kind: KindRetryGo, HasBackoff: false, CapDefaultSafe: true},
	})
	if findings[0].File != "a.go" || findings[0].Line != 1 {
		t.Errorf("expected a.go:1 first, got %+v", findings[0])
	}
	if findings[1].File != "a.go" || findings[1].Line != 10 {
		t.Errorf("expected a.go:10 second, got %+v", findings[1])
	}
	if findings[2].File != "z.go" {
		t.Errorf("expected z.go last, got %+v", findings[2])
	}
}
