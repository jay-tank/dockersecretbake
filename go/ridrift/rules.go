package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warn    Severity = "warn"
)

// Finding is one commitment-drift issue flagged for a single Commitment.
type Finding struct {
	Code           string   `json:"code"`
	Severity       Severity `json:"severity"`
	CommitmentID   string   `json:"commitmentId"`
	Message        string   `json:"message"`
	EstimatedWaste float64  `json:"estimatedMonthlyWasteUsd"`
}

// Thresholds configures the two v0.1 rules. Zero-value Thresholds is
// invalid; use DefaultThresholds().
type Thresholds struct {
	MinUtilizationPct float64 // below this, an RI/Savings Plan is underused (RD001)
	MinCoveragePct    float64 // below this, on-demand spend alongside the commitment is a coverage gap (RD002)
}

// DefaultThresholds returns ridrift's v0.1 defaults: 70% utilization floor,
// 80% coverage floor. These mirror commonly cited FinOps Foundation
// guidance for "healthy" commitment utilization/coverage bands.
func DefaultThresholds() Thresholds {
	return Thresholds{MinUtilizationPct: 70, MinCoveragePct: 80}
}

// ApplyRules evaluates ridrift's two v0.1 rules against every commitment and
// returns the resulting Findings, in input order.
//
// RD001 (blocker): utilization below the floor means part of the commitment
// is being paid for and never used — that unused share is a hard waste
// figure, not a modeled guess.
//
// RD002 (warn): coverage below the floor *while on-demand spend exists* for
// the same family/region means usage that could have been absorbed by the
// commitment is instead paying the (higher) on-demand rate — the commitment
// is mis-sized or mis-targeted, not simply idle.
func ApplyRules(commitments []Commitment, th Thresholds) []Finding {
	var findings []Finding

	for _, c := range commitments {
		if c.UtilizationPercent < th.MinUtilizationPct {
			unusedShare := (100 - c.UtilizationPercent) / 100
			waste := c.MonthlyCommitment * unusedShare
			findings = append(findings, Finding{
				Code:           "RD001",
				Severity:       Blocker,
				CommitmentID:   c.ID,
				EstimatedWaste: round2(waste),
				Message: fmt.Sprintf(
					"%s %s/%s is only %.1f%% utilized (floor %.0f%%) — an estimated $%.2f/month of the $%.2f commitment is unused.",
					c.Type, c.Family, c.Region, c.UtilizationPercent, th.MinUtilizationPct, round2(waste), c.MonthlyCommitment,
				),
			})
		}

		if c.CoveragePercent < th.MinCoveragePct && c.OnDemandSpend > 0 {
			findings = append(findings, Finding{
				Code:           "RD002",
				Severity:       Warn,
				CommitmentID:   c.ID,
				EstimatedWaste: round2(c.OnDemandSpend),
				Message: fmt.Sprintf(
					"%s %s/%s has only %.1f%% coverage (floor %.0f%%) while $%.2f/month is still spent on-demand for matching usage — the commitment is mis-sized or mis-targeted.",
					c.Type, c.Family, c.Region, c.CoveragePercent, th.MinCoveragePct, c.OnDemandSpend,
				),
			})
		}
	}

	return findings
}

func round2(f float64) float64 {
	return float64(int(f*100+0.5)) / 100
}
