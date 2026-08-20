package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Commitment is one row of a commitment-utilization export: a single
// Reserved Instance or Savings Plan commitment, its measured utilization and
// coverage over the reporting period, and the on-demand spend still incurred
// for matching usage.
type Commitment struct {
	ID                 string
	Type               string // "RI" or "SavingsPlan"
	Family             string
	Region             string
	MonthlyCommitment  float64 // USD committed per month, regardless of use
	UtilizationPercent float64 // 0-100: how much of the commitment was actually used
	CoveragePercent    float64 // 0-100: how much of matching usage the commitment covered
	OnDemandSpend      float64 // USD spent on-demand for usage matching this commitment's family/region
}

var requiredColumns = []string{
	"id", "type", "family", "region",
	"monthly_commitment_usd", "utilization_pct", "coverage_pct", "on_demand_spend_usd",
}

// ParseCommitments reads a commitment-utilization CSV export into
// Commitment records. The CSV must have a header row containing (at least)
// the columns in requiredColumns; column order is irrelevant.
func ParseCommitments(r io.Reader) ([]Commitment, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("reading header: %w", err)
	}

	col := make(map[string]int, len(header))
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, want := range requiredColumns {
		if _, ok := col[want]; !ok {
			return nil, fmt.Errorf("missing required column %q", want)
		}
	}

	var commitments []Commitment
	rowNum := 1
	for {
		rowNum++
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading row %d: %w", rowNum, err)
		}

		get := func(name string) string { return strings.TrimSpace(rec[col[name]]) }
		getFloat := func(name string) (float64, error) {
			v := get(name)
			f, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return 0, fmt.Errorf("row %d: column %q: invalid number %q", rowNum, name, v)
			}
			return f, nil
		}

		monthlyCommitment, err := getFloat("monthly_commitment_usd")
		if err != nil {
			return nil, err
		}
		utilization, err := getFloat("utilization_pct")
		if err != nil {
			return nil, err
		}
		coverage, err := getFloat("coverage_pct")
		if err != nil {
			return nil, err
		}
		onDemandSpend, err := getFloat("on_demand_spend_usd")
		if err != nil {
			return nil, err
		}

		commitments = append(commitments, Commitment{
			ID:                 get("id"),
			Type:               get("type"),
			Family:             get("family"),
			Region:             get("region"),
			MonthlyCommitment:  monthlyCommitment,
			UtilizationPercent: utilization,
			CoveragePercent:    coverage,
			OnDemandSpend:      onDemandSpend,
		})
	}

	return commitments, nil
}
