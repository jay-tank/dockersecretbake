package main

import (
	"os"
	"strings"
	"testing"
)

func TestParseCommitments_Clean(t *testing.T) {
	f, err := os.Open("testdata/clean.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	commitments, err := ParseCommitments(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(commitments) != 2 {
		t.Fatalf("expected 2 commitments, got %d", len(commitments))
	}

	got := commitments[0]
	want := Commitment{
		ID: "ri-clean-1", Type: "RI", Family: "m5", Region: "us-east-1",
		MonthlyCommitment: 1000, UtilizationPercent: 95.0, CoveragePercent: 90.0, OnDemandSpend: 20.00,
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseCommitments_MissingColumn(t *testing.T) {
	f, err := os.Open("testdata/missing-column.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	_, err = ParseCommitments(f)
	if err == nil {
		t.Fatal("expected an error for a missing required column, got nil")
	}
}

func TestParseCommitments_InvalidNumber(t *testing.T) {
	r := strings.NewReader("id,type,family,region,monthly_commitment_usd,utilization_pct,coverage_pct,on_demand_spend_usd\nri-1,RI,m5,us-east-1,notanumber,50,50,0\n")
	_, err := ParseCommitments(r)
	if err == nil {
		t.Fatal("expected an error for an invalid number, got nil")
	}
}
