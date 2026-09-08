package main

import "testing"

func TestCheckPoolsFlagsMissingSetting(t *testing.T) {
	pools := []PoolConstruction{
		{File: "a.go", Line: 5, Language: LangGo, VarName: "db", HasMaxLife: false},
	}
	findings := CheckPools(pools)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}
	f := findings[0]
	if f.Code != "DP001" {
		t.Errorf("got code %s, want DP001", f.Code)
	}
	if f.Severity != Blocker {
		t.Errorf("got severity %s, want blocker", f.Severity)
	}
	if f.Message == "" {
		t.Error("expected a non-empty message")
	}
}

func TestCheckPoolsSilentWhenSettingPresent(t *testing.T) {
	pools := []PoolConstruction{
		{File: "a.go", Line: 5, Language: LangGo, VarName: "db", HasMaxLife: true},
	}
	findings := CheckPools(pools)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %d", len(findings))
	}
}

func TestDP001MessageNamesExactSetting(t *testing.T) {
	cases := []struct {
		lang Language
		want string
	}{
		{LangGo, "SetConnMaxLifetime"},
		{LangPython, "pool_recycle"},
		{LangJava, "maxLifetime"},
		{LangNodePG, "maxLifetimeSeconds"},
	}
	for _, c := range cases {
		p := PoolConstruction{File: "a", Line: 1, Language: c.lang, VarName: "x"}
		msg := dp001Message(p)
		if !contains(msg, c.want) {
			t.Errorf("language %s: expected message to mention %q, got %q", c.lang, c.want, msg)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (func() bool {
		for i := 0; i+len(substr) <= len(s); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
		return false
	})()
}
