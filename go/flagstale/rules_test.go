package main

import "testing"

func TestCheckFlagsFullyRolledOut(t *testing.T) {
	checks := []FlagCheck{
		{File: "a.go", Line: 5, FlagKey: "new-checkout", IsIfCond: true, HasElse: true},
	}
	state := FlagState{"new-checkout": FullyRolledOut}

	findings := CheckFlags(checks, state)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(findings))
	}
	f := findings[0]
	if f.Code != "FS001" {
		t.Errorf("code: got %q, want FS001", f.Code)
	}
	if f.Severity != Blocker {
		t.Errorf("severity: got %q, want blocker", f.Severity)
	}
}

func TestCheckFlagsKilled(t *testing.T) {
	checks := []FlagCheck{
		{File: "a.go", Line: 5, FlagKey: "legacy-cart", IsIfCond: true, HasElse: false},
	}
	state := FlagState{"legacy-cart": Killed}

	findings := CheckFlags(checks, state)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(findings))
	}
	if findings[0].Code != "FS002" {
		t.Errorf("code: got %q, want FS002", findings[0].Code)
	}
	if findings[0].Severity != Blocker {
		t.Errorf("severity: got %q, want blocker", findings[0].Severity)
	}
}

func TestCheckFlagsActiveIsClean(t *testing.T) {
	checks := []FlagCheck{
		{File: "a.go", Line: 5, FlagKey: "dark-mode", IsIfCond: true},
	}
	state := FlagState{"dark-mode": Active}

	findings := CheckFlags(checks, state)
	if len(findings) != 0 {
		t.Fatalf("got %d findings, want 0: %+v", len(findings), findings)
	}
}

func TestCheckFlagsUnknownKey(t *testing.T) {
	checks := []FlagCheck{
		{File: "a.go", Line: 5, FlagKey: "ghost-flag", IsIfCond: true},
	}
	state := FlagState{"dark-mode": Active}

	findings := CheckFlags(checks, state)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(findings))
	}
	f := findings[0]
	if f.Code != "FS003" {
		t.Errorf("code: got %q, want FS003", f.Code)
	}
	if f.Severity != Warning {
		t.Errorf("severity: got %q, want warning", f.Severity)
	}
}

func TestCheckFlagsSortedByFileThenLine(t *testing.T) {
	checks := []FlagCheck{
		{File: "b.go", Line: 1, FlagKey: "f1"},
		{File: "a.go", Line: 20, FlagKey: "f2"},
		{File: "a.go", Line: 5, FlagKey: "f3"},
	}
	state := FlagState{"f1": Killed, "f2": Killed, "f3": Killed}

	findings := CheckFlags(checks, state)
	if len(findings) != 3 {
		t.Fatalf("got %d findings, want 3", len(findings))
	}
	if findings[0].File != "a.go" || findings[0].Line != 5 {
		t.Errorf("findings[0]: got %+v", findings[0])
	}
	if findings[1].File != "a.go" || findings[1].Line != 20 {
		t.Errorf("findings[1]: got %+v", findings[1])
	}
	if findings[2].File != "b.go" {
		t.Errorf("findings[2]: got %+v", findings[2])
	}
}

func TestFullyRolledOutMessageNonIfCond(t *testing.T) {
	c := FlagCheck{FlagKey: "x", IsIfCond: false}
	msg := fullyRolledOutMessage(c)
	if msg == "" {
		t.Fatal("expected non-empty message")
	}
}

func TestKilledMessageNonIfCond(t *testing.T) {
	c := FlagCheck{FlagKey: "x", IsIfCond: false}
	msg := killedMessage(c)
	if msg == "" {
		t.Fatal("expected non-empty message")
	}
}
