package main

import "testing"

func TestParseFlagStateJSON(t *testing.T) {
	data := []byte(`{"new-checkout": "fully_rolled_out", "legacy-cart": "killed", "dark-mode": "active"}`)
	state, err := ParseFlagState(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state["new-checkout"] != FullyRolledOut {
		t.Errorf("new-checkout: got %q, want %q", state["new-checkout"], FullyRolledOut)
	}
	if state["legacy-cart"] != Killed {
		t.Errorf("legacy-cart: got %q, want %q", state["legacy-cart"], Killed)
	}
	if state["dark-mode"] != Active {
		t.Errorf("dark-mode: got %q, want %q", state["dark-mode"], Active)
	}
}

func TestParseFlagStateYAML(t *testing.T) {
	data := []byte("new-checkout: fully_rolled_out\nlegacy-cart: killed\ndark-mode: active\n")
	state, err := ParseFlagState(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(state) != 3 {
		t.Fatalf("got %d flags, want 3", len(state))
	}
}

func TestParseFlagStateUnknownStatus(t *testing.T) {
	data := []byte(`{"weird-flag": "half_baked"}`)
	_, err := ParseFlagState(data)
	if err == nil {
		t.Fatal("expected error for unknown status, got nil")
	}
}

func TestParseFlagStateInvalid(t *testing.T) {
	data := []byte(`not: [valid: yaml: at: all`)
	_, err := ParseFlagState(data)
	if err == nil {
		t.Fatal("expected error for invalid input, got nil")
	}
}

func TestParseFlagStateEmpty(t *testing.T) {
	state, err := ParseFlagState([]byte(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(state) != 0 {
		t.Errorf("got %d flags, want 0", len(state))
	}
}
