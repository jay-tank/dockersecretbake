package main

import "testing"

func occ(name, file string, line int) Occurrence {
	return Occurrence{Name: name, File: file, Line: line, Lang: LangGo}
}

func TestAnalyzeEV001SingleOccurrenceTypo(t *testing.T) {
	occs := []Occurrence{
		occ("JWT_SECRET", "a.go", 1),
		occ("JWT_SECRET", "a.go", 2),
		occ("JWT_SECRET", "a.go", 3),
		occ("JWT_SECERT", "b.go", 1),
	}
	findings := Analyze(occs)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	f := findings[0]
	if f.Code != "EV001" || f.Severity != SeverityBlocker {
		t.Errorf("expected EV001 blocker, got %s/%s", f.Code, f.Severity)
	}
	if f.Distance != 2 {
		t.Errorf("expected distance 2, got %d", f.Distance)
	}
}

func TestAnalyzeEV002BothMultiUse(t *testing.T) {
	occs := []Occurrence{
		occ("API_KEY", "a.go", 1),
		occ("API_KEY", "a.go", 2),
		occ("API_KEYS", "b.go", 1),
		occ("API_KEYS", "b.go", 2),
	}
	findings := Analyze(occs)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	f := findings[0]
	if f.Code != "EV002" || f.Severity != SeverityWarning {
		t.Errorf("expected EV002 warning, got %s/%s", f.Code, f.Severity)
	}
}

func TestAnalyzeNoNearMiss(t *testing.T) {
	occs := []Occurrence{
		occ("DATABASE_HOST", "a.go", 1),
		occ("LOG_LEVEL", "a.go", 2),
		occ("AWS_REGION", "a.go", 3),
	}
	findings := Analyze(occs)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %d: %+v", len(findings), findings)
	}
}

func TestAnalyzeDistanceTooLargeNotFlagged(t *testing.T) {
	occs := []Occurrence{
		occ("DB_HOST", "a.go", 1),
		occ("CACHE_TTL", "a.go", 2),
	}
	findings := Analyze(occs)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings for unrelated names, got %d: %+v", len(findings), findings)
	}
}

func TestAnalyzeExclusionList(t *testing.T) {
	occs := []Occurrence{
		occ("HTTP_PROXY", "a.go", 1),
		occ("HTTPS_PROXY", "a.go", 2),
	}
	findings := Analyze(occs)
	if len(findings) != 0 {
		t.Fatalf("expected HTTP_PROXY/HTTPS_PROXY to be excluded, got %+v", findings)
	}
}

func TestAnalyzeIdenticalNamesNotFlagged(t *testing.T) {
	occs := []Occurrence{
		occ("JWT_SECRET", "a.go", 1),
		occ("JWT_SECRET", "b.go", 2),
	}
	findings := Analyze(occs)
	if len(findings) != 0 {
		t.Fatalf("identical names should never be flagged against themselves, got %+v", findings)
	}
}
