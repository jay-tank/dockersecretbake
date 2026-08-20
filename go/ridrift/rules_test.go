package main

import "testing"

func TestApplyRules_Clean(t *testing.T) {
	commitments := []Commitment{
		{ID: "ri-clean-1", Type: "RI", Family: "m5", Region: "us-east-1", MonthlyCommitment: 1000, UtilizationPercent: 95, CoveragePercent: 90, OnDemandSpend: 20},
		{ID: "sp-clean-1", Type: "SavingsPlan", Family: "c6i", Region: "us-west-2", MonthlyCommitment: 2000, UtilizationPercent: 88, CoveragePercent: 85, OnDemandSpend: 0},
	}
	findings := ApplyRules(commitments, DefaultThresholds())
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestApplyRules_UnderUtilized(t *testing.T) {
	commitments := []Commitment{
		{ID: "ri-under-1", Type: "RI", Family: "m5", Region: "us-east-1", MonthlyCommitment: 1000, UtilizationPercent: 40, CoveragePercent: 50, OnDemandSpend: 300},
	}
	findings := ApplyRules(commitments, DefaultThresholds())
	if len(findings) != 2 {
		t.Fatalf("expected 2 findings (RD001 + RD002), got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "RD001" || findings[0].Severity != Blocker {
		t.Fatalf("expected RD001 blocker first, got %+v", findings[0])
	}
	// 60% of $1000 unused.
	if findings[0].EstimatedWaste != 600 {
		t.Fatalf("expected estimated waste 600, got %v", findings[0].EstimatedWaste)
	}
	if findings[1].Code != "RD002" || findings[1].Severity != Warn {
		t.Fatalf("expected RD002 warn second, got %+v", findings[1])
	}
	if findings[1].EstimatedWaste != 300 {
		t.Fatalf("expected exposed on-demand spend 300, got %v", findings[1].EstimatedWaste)
	}
}

func TestApplyRules_CoverageGapOnly(t *testing.T) {
	// Utilization is healthy but coverage is low and on-demand spend exists:
	// only RD002 should fire, not RD001.
	commitments := []Commitment{
		{ID: "ri-gap-only", Type: "RI", Family: "r6g", Region: "eu-west-1", MonthlyCommitment: 500, UtilizationPercent: 90, CoveragePercent: 50, OnDemandSpend: 150},
	}
	findings := ApplyRules(commitments, DefaultThresholds())
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "RD002" {
		t.Fatalf("expected RD002, got %+v", findings[0])
	}
}

func TestApplyRules_NoCoverageGapWithoutOnDemandSpend(t *testing.T) {
	// Low coverage but zero on-demand spend means nothing is actually being
	// overpaid for — RD002 must not fire.
	commitments := []Commitment{
		{ID: "sp-under-1", Type: "SavingsPlan", Family: "c6i", Region: "us-west-2", MonthlyCommitment: 2000, UtilizationPercent: 55, CoveragePercent: 60, OnDemandSpend: 0},
	}
	findings := ApplyRules(commitments, DefaultThresholds())
	if len(findings) != 1 {
		t.Fatalf("expected exactly 1 finding (RD001 only), got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "RD001" {
		t.Fatalf("expected RD001, got %+v", findings[0])
	}
}

func TestApplyRules_CustomThresholds(t *testing.T) {
	commitments := []Commitment{
		{ID: "ri-1", Type: "RI", Family: "m5", Region: "us-east-1", MonthlyCommitment: 1000, UtilizationPercent: 60, CoveragePercent: 70, OnDemandSpend: 0},
	}
	// Default thresholds (70/80) would flag utilization; a lowered floor
	// should not.
	findings := ApplyRules(commitments, Thresholds{MinUtilizationPct: 50, MinCoveragePct: 60})
	if len(findings) != 0 {
		t.Fatalf("expected no findings with lowered thresholds, got %+v", findings)
	}
}
