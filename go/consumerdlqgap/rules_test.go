package main

import "testing"

func TestCheck_FlagsMissingDLQ(t *testing.T) {
	resources := []Resource{
		{Kind: "sqs", File: "a.tf", Line: 1, Name: "orders", HasDLQ: false},
		{Kind: "sqs", File: "b.tf", Line: 1, Name: "orders", HasDLQ: true},
		{Kind: "pubsub", File: "c.tf", Line: 1, Name: "orders-sub", HasDLQ: false},
		{Kind: "rabbitmq", File: "d.py", Line: 1, Name: "orders", HasDLQ: false},
		{Kind: "kafka", File: "e.py", Line: 1, Name: "consumer", HasDLQ: false},
	}
	findings := Check(resources)
	if len(findings) != 4 {
		t.Fatalf("expected 4 findings, got %d: %+v", len(findings), findings)
	}
	codes := map[string]Severity{}
	for _, f := range findings {
		codes[f.Code] = f.Severity
	}
	if codes["CD001"] != Blocker {
		t.Errorf("expected CD001 blocker, got %+v", codes)
	}
	if codes["CD004"] != Blocker {
		t.Errorf("expected CD004 blocker, got %+v", codes)
	}
	if codes["CD003"] != Blocker {
		t.Errorf("expected CD003 blocker, got %+v", codes)
	}
	if codes["CD002"] != Warn {
		t.Errorf("expected CD002 warn, got %+v", codes)
	}
}

func TestCheck_SkipsIgnoredAndHasDLQ(t *testing.T) {
	resources := []Resource{
		{Kind: "sqs", File: "a.tf", Line: 1, Name: "orders", HasDLQ: false, Ignored: true},
		{Kind: "sqs", File: "b.tf", Line: 1, Name: "orders", HasDLQ: true},
	}
	findings := Check(resources)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %+v", findings)
	}
}

func TestCheck_SortedByFileThenLine(t *testing.T) {
	resources := []Resource{
		{Kind: "sqs", File: "z.tf", Line: 5, Name: "a"},
		{Kind: "sqs", File: "a.tf", Line: 10, Name: "b"},
		{Kind: "sqs", File: "a.tf", Line: 1, Name: "c"},
	}
	findings := Check(resources)
	if len(findings) != 3 {
		t.Fatalf("expected 3 findings, got %d", len(findings))
	}
	if findings[0].File != "a.tf" || findings[0].Line != 1 {
		t.Errorf("expected first finding a.tf:1, got %s:%d", findings[0].File, findings[0].Line)
	}
	if findings[1].File != "a.tf" || findings[1].Line != 10 {
		t.Errorf("expected second finding a.tf:10, got %s:%d", findings[1].File, findings[1].Line)
	}
	if findings[2].File != "z.tf" {
		t.Errorf("expected third finding z.tf, got %s", findings[2].File)
	}
}
